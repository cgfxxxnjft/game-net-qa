package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func assertPrivateStats(t *testing.T, s Stats) {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"topudp", "endpoint", "port\"", "192.0.2.8"} {
		if strings.Contains(strings.ToLower(string(data)), bad) {
			t.Fatalf("unexpected metadata %q in stats", bad)
		}
	}
}

func TestTelemetryGapsAndAccounting(t *testing.T) {
	c := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer c.Stop()
	pkt := makeFakeIPv4Packet(17, 4567, 9876, 18)
	copy(pkt[16:], []byte{192, 0, 2, 8})
	c.Upload.Submit(pkt, Config{}, false)
	c.Upload.Submit(pkt, Config{Enabled: true, Blackout: true}, true)
	c.Upload.Submit(pkt, Config{Enabled: true, BufferStall: true}, true)
	c.Download.Submit(pkt, Config{}, false)
	c.Download.Submit(makeFakeIPv4Packet(6, 123, 123, 18), Config{}, false)
	s := c.SnapshotStats(true)
	assertPrivateStats(t, s)
	u, d := s.UploadTelemetry, s.DownloadTelemetry
	if u.Inputs != 3 || u.Dropped != 1 || u.Pending != 1 || u.Originals != 1 || u.PreGap.Samples != 2 || u.PostGap.Samples != 0 || d.Inputs != 2 || d.Originals != 2 || d.PreGap.Samples != 0 {
		t.Fatalf("up %+v down %+v", u, d)
	}
	c.Upload.FlushHeld(0, false, 0)
	u = c.SnapshotStats(true).UploadTelemetry
	if u.Pending != 0 || u.Originals != 2 || u.PostGap.Samples != 1 || u.ReleaseLag.Samples != 0 {
		t.Fatal(u)
	}
}

func TestTelemetryLagAndDuplicates(t *testing.T) {
	done := make(chan struct{}, 2)
	p := NewShaperPipe(true, func([]byte) { done <- struct{}{} })
	defer p.Stop()
	p.Submit(makeFakeIPv4Packet(17, 123, 321, 20), Config{Enabled: true, LatencyMs: 5, DupPercent: 100}, true)
	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("release timeout")
		}
	}
	s := p.telemetry.snapshot()
	if s.Inputs != 1 || s.Originals != 1 || s.Duplicates != 1 || s.ReleaseLag.Samples != 2 || s.Pending != 0 || s.PostGap.Samples != 1 {
		t.Fatal(s)
	}
}

func TestTelemetryWindow(t *testing.T) {
	var w sampleWindow
	for i := 1; i <= 100; i++ {
		w.add(time.Duration(i) * time.Millisecond)
	}
	if got := w.stats(); got != (TimingStats{100, 50000, 95000, 99000, 100000}) {
		t.Fatal(got)
	}
	for range 512 {
		w.add(time.Second)
	}
	if got := w.stats(); got.Samples != 512 || got.P50Us != 1000000 {
		t.Fatal(got)
	}
}

func TestTelemetryOverflowAndFlush(t *testing.T) {
	p := NewShaperPipe(true, func([]byte) {})
	defer p.Stop()
	pkt := makeFakeIPv4Packet(17, 123, 456, 1)
	for range maxQueuedPackets + 1 {
		p.Submit(pkt, Config{Enabled: true, BufferStall: true}, true)
	}
	p.FlushHeld(1, false, 0)
	s := p.telemetry.snapshot()
	if s.Overflow != 1 || s.Dropped != maxQueuedPackets-1 || s.Originals != 1 || s.Pending != 0 {
		t.Fatal(s)
	}
}

func TestTelemetryDeadlineErrorAndWriteFailure(t *testing.T) {
	p := NewShaperPipe(false, func([]byte) {})
	defer p.Stop()
	p.telemetry.input(true)
	p.dispatch(makeFakeIPv4Packet(17, 123, 321, 20), false, time.Now().Add(-3*time.Millisecond))
	s := p.telemetry.snapshot()
	if s.ReleaseLag.Samples != 1 || s.ReleaseLag.P50Us < 3000 {
		t.Fatal(s)
	}
	file, err := os.CreateTemp(t.TempDir(), "tun")
	if err != nil {
		t.Fatal(err)
	}
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}
	e := NetStackEngine{tunFile: file, ctrl: &ImpairmentController{Download: p}}
	e.writeToTun([]byte{1})
	if s = p.telemetry.snapshot(); s.WriteErrors != 1 || s.Pending != 0 {
		t.Fatal(s)
	}
}
