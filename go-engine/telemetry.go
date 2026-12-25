package main

import (
	"slices"
	"sync"
	"time"
)

// A fixed sample window avoids clipping long gaps or retaining packet traces.
type sampleWindow struct {
	us          [512]int64
	next, count int
}

func (w *sampleWindow) add(d time.Duration) {
	w.us[w.next] = max(0, d.Microseconds())
	w.next = (w.next + 1) % len(w.us)
	w.count = min(w.count+1, len(w.us))
}

type TimingStats struct {
	Samples int   `json:"samples"`
	P50Us   int64 `json:"p50Us"`
	P95Us   int64 `json:"p95Us"`
	P99Us   int64 `json:"p99Us"`
	MaxUs   int64 `json:"maxUs"`
}

// Sort a copy so readers cannot change the ring's eviction order.
func (w sampleWindow) stats() TimingStats {
	n := w.count
	if n == 0 {
		return TimingStats{}
	}
	slices.Sort(w.us[:n])
	percentile := func(p int) int64 { return w.us[(p*n-1)/100] }
	return TimingStats{n, percentile(50), percentile(95), percentile(99), w.us[n-1]}
}

// Counts span all shaper traffic for the lifetime of this pipe. Emission
// means handoff to the callback. Write errors are a separate downstream signal.
type DirectionStats struct {
	PreGap      TimingStats `json:"preGap"`
	PostGap     TimingStats `json:"postGap"`
	ReleaseLag  TimingStats `json:"releaseLag"`
	Inputs      uint64      `json:"inputs"`
	Originals   uint64      `json:"originals"`
	Duplicates  uint64      `json:"duplicates"`
	Dropped     uint64      `json:"dropped"`
	Overflow    uint64      `json:"overflow"`
	Pending     uint64      `json:"pending"`
	WriteErrors uint64      `json:"writeErrors"`
}

type pipeTelemetry struct {
	mu              sync.Mutex
	lastIn, lastOut time.Time
	pre, post, lag  sampleWindow
	counts          DirectionStats
}

func gap(w *sampleWindow, last *time.Time, now time.Time) {
	if !last.IsZero() {
		w.add(now.Sub(*last))
	}
	*last = now
}

func (t *pipeTelemetry) input(udp bool) {
	t.mu.Lock()
	t.counts.Inputs++
	if udp {
		gap(&t.pre, &t.lastIn, time.Now())
	}
	t.mu.Unlock()
}

func (p *ShaperPipe) drop(n uint64, overflow bool) {
	p.packetsDropped.Add(n)
	t := &p.telemetry
	t.mu.Lock()
	if overflow {
		t.counts.Overflow += n
	} else {
		t.counts.Dropped += n
	}
	t.mu.Unlock()
}

func (t *pipeTelemetry) writeError() {
	t.mu.Lock()
	t.counts.WriteErrors++
	t.mu.Unlock()
}

// Measure immediately before each callback, including individual members of a
// due batch. Forced flushes and direct sends have no scheduled deadline.
func (p *ShaperPipe) dispatch(pkt []byte, dup bool, deadline time.Time) {
	t := &p.telemetry
	udp := isGameUdpPacket(pkt)
	t.mu.Lock()
	now := time.Now()
	if udp {
		gap(&t.post, &t.lastOut, now)
	}
	if !deadline.IsZero() {
		t.lag.add(now.Sub(deadline))
	}
	if dup {
		t.counts.Duplicates++
	} else {
		t.counts.Originals++
	}
	t.mu.Unlock()
	p.emit(pkt)
}

func (t *pipeTelemetry) snapshot() DirectionStats {
	t.mu.Lock()
	s, pre, post, lag := t.counts, t.pre, t.post, t.lag
	t.mu.Unlock()
	s.Pending = s.Inputs - s.Originals - s.Dropped - s.Overflow
	s.PreGap, s.PostGap, s.ReleaseLag = pre.stats(), post.stats(), lag.stats()
	return s
}
