package main

import (
	"container/heap"
	"encoding/binary"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// Config holds live network impairment parameters updated over control.sock.
type Config struct {
	Enabled           bool    `json:"enabled"`
	Blackout          bool    `json:"blackout"`
	BufferStall       bool    `json:"bufferStall"`       // Hold packets during stall, then dump them in a burst
	StallKeepLatest   int     `json:"stallKeepLatest"`   // 0 = dump all held packets; >0 = drop stale middle steps and emit only newest N packets
	FlushReverse      bool    `json:"flushReverse"`      // When true, BufferStall dumps newest-first (0% loss, prevents server smooth oldest-first replay)
	UdpOnly           bool    `json:"udpOnly"`           // Only impair UDP gameplay traffic (keeps TCP heartbeats & DNS clean)
	MinPacketBytes    int     `json:"minPacketBytes"`    // >0: bypass impairment at +0ms for IP packets smaller than this (keeps tiny ping/ACKs fast)
	MaxPacketBytes    int     `json:"maxPacketBytes"`    // >0: bypass impairment at +0ms for IP packets larger than this (keeps big gunfire bursts fast)
	LatencyMs         int     `json:"latencyMs"`         // Base delay in ms (Upload delay in asymmetric mode)
	JitterMs          int     `json:"jitterMs"`          // Random +/- variation in ms (or spike amplitude in bimodal mode)
	BimodalJitter     bool    `json:"bimodalJitter"`     // 2-speed fast-vs-spike jitter (eliminates boring bell-curve middle)
	SpikeProbPercent  float64 `json:"spikeProbPercent"`  // Probability (0..95%) of hitting a spike in bimodal mode (default 35%)
	WavePeriodMs      int     `json:"wavePeriodMs"`      // >0: continuous oscillating delay wave period in ms (breaks 60Hz velocity prediction at low avg MS)
	WavePeakMs        int     `json:"wavePeakMs"`        // Peak delay amplitude of oscillating wave in ms
	WaveShape         string  `json:"waveShape"`         // "sawtooth" (ramp up, sharp drop to 0ms) or "triangle" (smooth up/down)
	MaxAddedDelayMs   int     `json:"maxAddedDelayMs"`   // 0 = uncapped; >0 = hard cap preventing PreserveOrder ping-ratchet bloat
	LossPercent       float64 `json:"lossPercent"`       // Packet loss 0..100 (Upload loss in asymmetric mode)
	BurstCorrelation  float64 `json:"burstCorrelation"`  // Burstiness 0..85 (Gilbert-Elliott correlation)
	DupPercent        float64 `json:"dupPercent"`        // Packet duplication 0..25%
	DownBandwidthKbps int     `json:"downBandwidthKbps"` // 0 = unlimited
	UpBandwidthKbps   int     `json:"upBandwidthKbps"`   // 0 = unlimited
	QueueBacklogMs    int     `json:"queueBacklogMs"`    // 0 = default 900ms tail-drop cap for bandwidth queue
	Direction         string  `json:"direction"`         // "both", "upload", "download"
	PreserveOrder     bool    `json:"preserveOrder"`     // Keep packets in order (clumping) vs allow out-of-order arrival
	AutoRecoverMs     int64   `json:"autoRecoverMs"`     // 0 = manual, >0 = auto turn off after X ms
	PulseOnMs         int64   `json:"pulseOnMs"`         // >0 = repeating pulse ON duration in ms (hands-free mini-hitch loop)
	PulseOffMs        int64   `json:"pulseOffMs"`        // >0 = repeating pulse OFF gap duration in ms
	PulseJitterMs     int64   `json:"pulseJitterMs"`     // >0 = random +/- ms applied to each pulse ON/OFF duration (defeats adaptive smoothers)
	LayerPulseOnBase       bool    `json:"layerPulseOnBase"`       // Keep base jitter/loss active during pulse OFF gaps (zero clean spray windows)
	MorphMode              bool    `json:"morphMode"`              // Continuously morphs across 4 distinct low-MS anti-adapt regimes every 12-18s (zero 0% cooling!)
	AutoGuardMaxLoss60s    float64 `json:"autoGuardMaxLoss60s"`    // >0 = auto-cool at 0% drops when real 60s rolling loss reaches this %
	AutoGuardResumeLoss60s float64 `json:"autoGuardResumeLoss60s"` // Resume full power once 60s rolling loss cools down to this %
	AsymmetricMode         bool    `json:"asymmetricMode"`         // Independent upload vs download latency/jitter/loss
	DownLatencyMs          int     `json:"downLatencyMs"`
	DownJitterMs           int     `json:"downJitterMs"`
	DownLossPercent        float64 `json:"downLossPercent"`
	DownBurstCorr          float64 `json:"downBurstCorr"`
	PresetId               string  `json:"presetId"`
	PresetName             string  `json:"presetName"`
}

// Stats is streamed back to Android for live counters, ms countdown, and Packet-Size/Port/Server X-Ray.
type Stats struct {
	Running            bool    `json:"running"`
	ImpairmentActive   bool    `json:"impairmentActive"`
	BlackoutActive     bool    `json:"blackoutActive"`
	BufferStallActive  bool    `json:"bufferStallActive"`
	PulsePhaseOn       bool    `json:"pulsePhaseOn"`
	AutoGuardCooling   bool    `json:"autoGuardCooling"`
	MorphPhase         int     `json:"morphPhase"` // 0 = off, 1..4 = active continuous morph regime
	PresetId           string  `json:"presetId"`
	PresetName         string  `json:"presetName"`
	RemainingRecoverMs int64   `json:"remainingRecoverMs"`
	TotalRecoverMs     int64   `json:"totalRecoverMs"`
	PacketsUp          uint64  `json:"packetsUp"`
	PacketsDown        uint64  `json:"packetsDown"`
	PacketsDroppedUp   uint64  `json:"packetsDroppedUp"`
	PacketsDroppedDown uint64  `json:"packetsDroppedDown"`
	BytesUp            uint64  `json:"bytesUp"`
	BytesDown          uint64  `json:"bytesDown"`
	UpKbps             float64 `json:"upKbps"`
	DownKbps           float64 `json:"downKbps"`
	ActiveTcpConns     int64   `json:"activeTcpConns"`
	ActiveUdpSessions  int64   `json:"activeUdpSessions"`
	UdpUpPps           float64 `json:"udpUpPps"`
	DownUdpPps         float64 `json:"downUdpPps"`
	TcpUpPps           float64 `json:"tcpUpPps"`
	AvgUpPacketBytes   int     `json:"avgUpPacketBytes"`
	AvgTcpPacketBytes  int     `json:"avgTcpPacketBytes"`
	AddedDelayAvgMs    int     `json:"addedDelayAvgMs"`
	AddedDelayPeakMs   int     `json:"addedDelayPeakMs"`
	RollingLoss30s     float64 `json:"rollingLoss30s"`
	RollingLoss60s     float64 `json:"rollingLoss60s"`
	UdpSizeTiny        uint64  `json:"udpSizeTiny"`    // <60B IP packets
	UdpSizeSmall       uint64  `json:"udpSizeSmall"`   // 60..84B IP packets
	UdpSizeMed         uint64  `json:"udpSizeMed"`     // 85..130B IP packets
	UdpSizeLarge       uint64  `json:"udpSizeLarge"`   // >130B IP packets
	TopUdpPort         int     `json:"topUdpPort"`     // Most active outgoing game UDP dst port (live window)
	TopUdpPortPkts     uint64  `json:"topUdpPortPkts"` // Packets seen on TopUdpPort
	TopUdpServer       string  `json:"topUdpServer"`   // Most active live game UDP server ip:port
}

type scheduledPacket struct {
	data       []byte
	enqueuedAt time.Time
	releaseAt  time.Time
	seq        uint64
	isDup      bool
}

type heldPacket struct {
	data       []byte
	enqueuedAt time.Time
	isDup      bool
}

type packetHeap []scheduledPacket

func (h packetHeap) Len() int { return len(h) }
func (h packetHeap) Less(i, j int) bool {
	if h[i].releaseAt.Equal(h[j].releaseAt) {
		return h[i].seq < h[j].seq
	}
	return h[i].releaseAt.Before(h[j].releaseAt)
}
func (h packetHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *packetHeap) Push(x interface{}) { *h = append(*h, x.(scheduledPacket)) }
func (h *packetHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

const (
	maxQueuedPackets         = 512
	defaultMaxQueueBacklogMs = 900 * time.Millisecond
)

type udpEndpointKey struct {
	ip    [4]byte
	hasV4 bool
	port  uint16
}

func (k udpEndpointKey) String() string {
	if k.port == 0 {
		return ""
	}
	if k.hasV4 {
		return fmt.Sprintf("%d.%d.%d.%d:%d", k.ip[0], k.ip[1], k.ip[2], k.ip[3], k.port)
	}
	return fmt.Sprintf(":%d", k.port)
}

// parseGameUdpEndpoint returns (endpoint, true) if pkt is an IPv4 or IPv6 UDP datagram
// excluding DNS (port 53), so TCP match heartbeats/login and DNS stay healthy.
func parseGameUdpEndpoint(pkt []byte) (udpEndpointKey, bool) {
	if len(pkt) < 20 {
		return udpEndpointKey{}, false
	}
	ver := pkt[0] >> 4
	switch ver {
	case 4:
		ihl := int(pkt[0]&0x0f) * 4
		if ihl < 20 || len(pkt) < ihl+8 {
			return udpEndpointKey{}, false
		}
		if pkt[9] != 17 { // IPPROTO_UDP
			return udpEndpointKey{}, false
		}
		srcPort := binary.BigEndian.Uint16(pkt[ihl : ihl+2])
		dstPort := binary.BigEndian.Uint16(pkt[ihl+2 : ihl+4])
		if srcPort == 53 || dstPort == 53 {
			return udpEndpointKey{}, false
		}
		var ep udpEndpointKey
		copy(ep.ip[:], pkt[16:20])
		ep.hasV4 = true
		ep.port = dstPort
		return ep, true
	case 6:
		if len(pkt) < 48 {
			return udpEndpointKey{}, false
		}
		if pkt[6] != 17 { // IPPROTO_UDP (base header)
			return udpEndpointKey{}, false
		}
		srcPort := binary.BigEndian.Uint16(pkt[40:42])
		dstPort := binary.BigEndian.Uint16(pkt[42:44])
		if srcPort == 53 || dstPort == 53 {
			return udpEndpointKey{}, false
		}
		return udpEndpointKey{port: dstPort}, true
	default:
		return udpEndpointKey{}, false
	}
}

func parseGameUdpDstPort(pkt []byte) (uint16, bool) {
	ep, ok := parseGameUdpEndpoint(pkt)
	return ep.port, ok
}

func isGameUdpPacket(pkt []byte) bool {
	_, ok := parseGameUdpEndpoint(pkt)
	return ok
}

// isTcpPacket returns true if pkt is an IPv4 or IPv6 TCP packet.
func isTcpPacket(pkt []byte) bool {
	if len(pkt) < 20 {
		return false
	}
	switch pkt[0] >> 4 {
	case 4:
		return pkt[9] == 6 // IPPROTO_TCP
	case 6:
		return len(pkt) >= 40 && pkt[6] == 6
	default:
		return false
	}
}

// ShaperPipe handles one direction (upload or download) with fast zero-overhead passthrough
// when impairment is OFF, and realistic drop/hold-dump/reverse-flush/wave/loss/bandwidth/latency/jitter when ON.
type ShaperPipe struct {
	isUpload bool
	emit     func([]byte)

	mu            sync.Mutex
	heap          packetHeap
	heldPackets   []heldPacket // Packets buffered during Hold-and-Dump / Keep-Latest stall phase
	seq           uint64
	nextWireFree  time.Time
	lastReleaseAt time.Time
	waveAnchor    time.Time
	waveCycleIdx  int64
	waveCycleFuzz float64
	inBurstLoss   bool
	rng           *rand.Rand
	wakeCh        chan struct{}
	stopCh        chan struct{}
	stopped       bool

	packetsPassed  atomic.Uint64
	packetsDropped atomic.Uint64
	bytesPassed    atomic.Uint64

	// Live traffic, X-Ray size histogram, top UDP port/server & real added-delay diagnostics
	udpSeenPkts  atomic.Uint64
	udpSeenBytes atomic.Uint64
	tcpSeenPkts  atomic.Uint64
	tcpSeenBytes atomic.Uint64
	udpSizeTiny  atomic.Uint64 // <60B IP
	udpSizeSmall atomic.Uint64 // 60..84B IP
	udpSizeMed   atomic.Uint64 // 85..130B IP
	udpSizeLarge atomic.Uint64 // >130B IP

	portMu            sync.Mutex
	portCounts        map[uint16]uint64
	recentEndpoints   map[udpEndpointKey]uint64
	lastTopEndpoint   udpEndpointKey
	lastTopPortTotal  uint64

	delaySumUs  atomic.Int64
	delayCount  atomic.Int64
	delayPeakUs atomic.Int64
}

func NewShaperPipe(isUpload bool, emit func([]byte)) *ShaperPipe {
	now := time.Now()
	p := &ShaperPipe{
		isUpload:        isUpload,
		emit:            emit,
		waveAnchor:      now,
		waveCycleIdx:    -1,
		waveCycleFuzz:   1.0,
		portCounts:      make(map[uint16]uint64, 16),
		recentEndpoints: make(map[udpEndpointKey]uint64, 16),
		rng: rand.New(rand.NewSource(now.UnixNano() ^ func() int64 {
			if isUpload {
				return 0x51a3f2
			}
			return 0x9b7c11
		}())),
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}
	heap.Init(&p.heap)
	go p.drainLoop()
	return p
}

func (p *ShaperPipe) Stop() {
	p.mu.Lock()
	if !p.stopped {
		p.stopped = true
		close(p.stopCh)
	}
	p.mu.Unlock()
}

func (p *ShaperPipe) ResetDelayDiag() {
	p.delaySumUs.Store(0)
	p.delayCount.Store(0)
	p.delayPeakUs.Store(0)
}

func (p *ShaperPipe) recordUdpEndpoint(ep udpEndpointKey) {
	if ep.port == 0 {
		return
	}
	p.portMu.Lock()
	if len(p.portCounts) < 256 || p.portCounts[ep.port] > 0 {
		p.portCounts[ep.port]++
	}
	if len(p.recentEndpoints) < 64 || p.recentEndpoints[ep] > 0 {
		p.recentEndpoints[ep]++
	}
	p.portMu.Unlock()
}

// consumeLiveTopEndpoint returns the most active UDP game server in the current diag window
// (switching instantly when the user joins a new match on a different EU server!).
func (p *ShaperPipe) consumeLiveTopEndpoint() (int, uint64, string) {
	p.portMu.Lock()
	defer p.portMu.Unlock()
	var bestEp udpEndpointKey
	var bestRecent uint64
	for ep, cnt := range p.recentEndpoints {
		if cnt > bestRecent {
			bestRecent = cnt
			bestEp = ep
		}
	}
	if bestRecent > 0 {
		p.lastTopEndpoint = bestEp
		p.lastTopPortTotal = p.portCounts[bestEp.port]
		for k := range p.recentEndpoints {
			delete(p.recentEndpoints, k)
		}
	}
	return int(p.lastTopEndpoint.port), p.lastTopPortTotal, p.lastTopEndpoint.String()
}

func (p *ShaperPipe) recordEmitDelay(enqueuedAt time.Time) {
	if enqueuedAt.IsZero() {
		p.delayCount.Add(1)
		return
	}
	us := time.Since(enqueuedAt).Microseconds()
	if us < 0 {
		us = 0
	}
	p.delaySumUs.Add(us)
	p.delayCount.Add(1)
	for {
		cur := p.delayPeakUs.Load()
		if us <= cur {
			break
		}
		if p.delayPeakUs.CompareAndSwap(cur, us) {
			break
		}
	}
}

// FlushHeld releases packets held in Hold-and-Dump stall mode.
// When keepLatest > 0, stale middle steps are dropped and only the newest keepLatest packets fire immediately!
// When reverse == true, packets fire newest-first (0% loss, stops servers from smoothly replaying old steps in order).
func (p *ShaperPipe) FlushHeld(keepLatest int, reverse bool) {
	p.mu.Lock()
	if len(p.heldPackets) == 0 {
		p.mu.Unlock()
		return
	}
	flushed := p.heldPackets
	p.heldPackets = nil
	p.mu.Unlock()

	if keepLatest > 0 && len(flushed) > keepLatest {
		dropped := uint64(len(flushed) - keepLatest)
		p.packetsDropped.Add(dropped)
		flushed = flushed[len(flushed)-keepLatest:]
	}

	if reverse && len(flushed) > 1 {
		for i, j := 0, len(flushed)-1; i < j; i, j = i+1, j-1 {
			flushed[i], flushed[j] = flushed[j], flushed[i]
		}
	}

	for _, hp := range flushed {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(hp.data)))
		p.recordEmitDelay(hp.enqueuedAt)
		p.emit(hp.data)
	}
}

// FlushNow releases all held and queued packets immediately and resets virtual wire timers
// so recovering back to NORMAL or switching presets feels instant with zero lingering backlog.
func (p *ShaperPipe) FlushNow() {
	p.mu.Lock()
	p.nextWireFree = time.Time{}
	p.lastReleaseAt = time.Time{}
	p.waveAnchor = time.Now()
	p.waveCycleIdx = -1
	p.waveCycleFuzz = 1.0
	p.inBurstLoss = false

	var flushed []heldPacket
	if len(p.heldPackets) > 0 {
		flushed = append(flushed, p.heldPackets...)
		p.heldPackets = nil
	}
	for len(p.heap) > 0 {
		item := heap.Pop(&p.heap).(scheduledPacket)
		flushed = append(flushed, heldPacket{data: item.data, enqueuedAt: item.enqueuedAt})
	}
	p.mu.Unlock()

	for _, hp := range flushed {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(hp.data)))
		p.emit(hp.data)
	}
}

func (p *ShaperPipe) Submit(pkt []byte, cfg Config, pulsePhaseOn bool) {
	pktLen := len(pkt)
	if pktLen == 0 {
		return
	}

	// Lightweight protocol, packet-size X-Ray & destination server/port telemetry.
	udpEp, isUdpGame := parseGameUdpEndpoint(pkt)
	if isUdpGame {
		p.udpSeenPkts.Add(1)
		p.udpSeenBytes.Add(uint64(pktLen))
		switch {
		case pktLen < 60:
			p.udpSizeTiny.Add(1)
		case pktLen <= 84:
			p.udpSizeSmall.Add(1)
		case pktLen <= 130:
			p.udpSizeMed.Add(1)
		default:
			p.udpSizeLarge.Add(1)
		}
		if p.isUpload && udpEp.port > 0 {
			p.recordUdpEndpoint(udpEp)
		}
	} else if isTcpPacket(pkt) {
		p.tcpSeenPkts.Add(1)
		p.tcpSeenBytes.Add(uint64(pktLen))
	}

	// Fast path: impairment disabled, wrong direction, or non-layered pulse in OFF gap.
	if !cfg.Enabled || !p.appliesToDirection(cfg) || (!pulsePhaseOn && !cfg.LayerPulseOnBase) {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		// Only record 0ms delay for relevant packets (never dilute UDP averages with untouched TCP!).
		if !cfg.Enabled || !cfg.UdpOnly || isUdpGame {
			p.delayCount.Add(1)
		}
		p.emit(pkt)
		return
	}

	// Optional Game-Only (UDP) filter: keep TCP match heartbeats & DNS completely clean!
	// Fix v1.3.0: Do NOT increment delayCount for untouched TCP packets so UDP Added Ping Avg stays accurate!
	if cfg.UdpOnly && !isUdpGame {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		p.emit(pkt)
		return
	}

	// Optional Smart Packet-Size Filter: pass tiny ping/ACKs (<MinPacketBytes) or big bursts (>MaxPacketBytes) at +0ms!
	if (cfg.MinPacketBytes > 0 && pktLen < cfg.MinPacketBytes) ||
		(cfg.MaxPacketBytes > 0 && pktLen > cfg.MaxPacketBytes) {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		p.delayCount.Add(1)
		p.emit(pkt)
		return
	}

	now := time.Now()

	// Stage 1A: Hold-and-Dump / Keep-Latest / Reverse-Flush Stall (only active during pulsePhaseOn).
	if cfg.BufferStall && pulsePhaseOn {
		p.mu.Lock()
		if len(p.heldPackets) >= maxQueuedPackets {
			p.mu.Unlock()
			p.packetsDropped.Add(1)
			return
		}
		pktCopy := make([]byte, pktLen)
		copy(pktCopy, pkt)
		p.heldPackets = append(p.heldPackets, heldPacket{data: pktCopy, enqueuedAt: now})
		p.mu.Unlock()
		return
	}

	// Stage 1B: Silent Blackout (only active during pulsePhaseOn; TUN stays UP so OS stays connected).
	if cfg.Blackout && pulsePhaseOn {
		p.packetsDropped.Add(1)
		return
	}

	// Resolve effective parameters for this pipe (symmetric vs independent asymmetric).
	latMs, jitMs, lossPct, burstCorr, bwKbps := p.effectiveParams(cfg)

	p.mu.Lock()

	// Stage 2: Packet Loss (independent or Gilbert-Elliott burst model).
	if p.shouldDropLocked(lossPct, burstCorr) {
		p.mu.Unlock()
		p.packetsDropped.Add(1)
		return
	}

	// Stage 3: Bandwidth Cap (virtual wire serialization + bounded tail-drop queue).
	baseDeparture := now
	if bwKbps > 0 {
		maxBacklog := defaultMaxQueueBacklogMs
		if cfg.QueueBacklogMs > 0 {
			maxBacklog = time.Duration(cfg.QueueBacklogMs) * time.Millisecond
		}
		txDur := time.Duration(float64(pktLen*8) / (float64(bwKbps) * 1000.0) * float64(time.Second))
		if p.nextWireFree.After(now) {
			backlog := p.nextWireFree.Sub(now)
			if backlog > maxBacklog || len(p.heap) >= maxQueuedPackets {
				p.mu.Unlock()
				p.packetsDropped.Add(1)
				return
			}
			baseDeparture = p.nextWireFree
		}
		p.nextWireFree = baseDeparture.Add(txDur)
	} else {
		p.nextWireFree = time.Time{}
	}

	// Stage 4: Latency + Oscillating Velocity Wave + Jitter (Standard Triangular or 2-Speed Bimodal).
	delayMs := latMs

	// New v1.3.0: Continuous Sawtooth/Triangle Wave Pacing (warps 100% of packets smoothly at low average MS).
	if cfg.WavePeriodMs > 0 && cfg.WavePeakMs > 0 {
		elapsedMs := now.Sub(p.waveAnchor).Milliseconds()
		if elapsedMs < 0 {
			elapsedMs = 0
		}
		period := int64(cfg.WavePeriodMs)
		cycleIdx := elapsedMs / period
		if cycleIdx != p.waveCycleIdx {
			p.waveCycleIdx = cycleIdx
			// Light organic +/-12% peak variation per cycle so adaptive smoothers cannot lock on.
			p.waveCycleFuzz = 0.88 + p.rng.Float64()*0.24
		}
		phase := float64(elapsedMs%period) / float64(period)
		waveFrac := phase
		if cfg.WaveShape == "triangle" {
			if phase < 0.5 {
				waveFrac = phase * 2.0
			} else {
				waveFrac = (1.0 - phase) * 2.0
			}
		}
		delayMs += float64(cfg.WavePeakMs) * waveFrac * p.waveCycleFuzz
	}

	if cfg.BimodalJitter && jitMs > 0 {
		spikeProb := cfg.SpikeProbPercent
		if spikeProb <= 0 {
			spikeProb = 35.0
		} else if spikeProb > 95.0 {
			spikeProb = 95.0
		}
		if p.rng.Float64() < (spikeProb / 100.0) {
			// Sharp micro-spike with light +/-15% organic fuzz (no smooth boring middle).
			fuzz := 0.85 + p.rng.Float64()*0.30
			delayMs += jitMs * fuzz
		} else {
			// Fast packet stays near current base/wave with tiny 0..4ms organic variance.
			delayMs += p.rng.Float64() * 4.0
		}
	} else if jitMs > 0 {
		// Triangular distribution in [-jitMs, +jitMs] feels natural like real wireless jitter.
		u := (p.rng.Float64() + p.rng.Float64()) - 1.0 // range [-1, +1]
		delayMs += u * jitMs
		if delayMs < 0 {
			delayMs = 0
		}
	}

	releaseAt := baseDeparture.Add(time.Duration(delayMs * float64(time.Millisecond)))
	if cfg.PreserveOrder && releaseAt.Before(p.lastReleaseAt) {
		releaseAt = p.lastReleaseAt
	}
	// Optional hard ceiling stops PreserveOrder/queue ratchet from inflating ping into dying-behind-cover levels.
	var maxRel time.Time
	if cfg.MaxAddedDelayMs > 0 {
		maxRel = now.Add(time.Duration(cfg.MaxAddedDelayMs) * time.Millisecond)
		if releaseAt.After(maxRel) {
			releaseAt = maxRel
		}
	}
	p.lastReleaseAt = releaseAt

	// Optional Packet Duplication (clones packet with a tiny 3-15ms offset).
	shouldDup := cfg.DupPercent > 0 && p.rng.Float64() < (cfg.DupPercent/100.0)

	// If effectively immediate and queue is empty and no dup, emit directly without heap overhead.
	if !releaseAt.After(now) && len(p.heap) == 0 && !shouldDup {
		p.mu.Unlock()
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		p.delayCount.Add(1)
		p.emit(pkt)
		return
	}

	if len(p.heap) >= maxQueuedPackets {
		p.mu.Unlock()
		p.packetsDropped.Add(1)
		return
	}

	// Copy packet slice so caller buffer can be reused safely.
	pktCopy := make([]byte, pktLen)
	copy(pktCopy, pkt)
	p.seq++
	heap.Push(&p.heap, scheduledPacket{
		data:       pktCopy,
		enqueuedAt: now,
		releaseAt:  releaseAt,
		seq:        p.seq,
	})

	if shouldDup && len(p.heap) < maxQueuedPackets {
		dupCopy := make([]byte, pktLen)
		copy(dupCopy, pkt)
		// When out-of-order is enabled, offset ghost clones by 18-36ms so they land AFTER 1-2 newer packets
		// while the original packet still flies immediately at +0ms!
		var dupOffset time.Duration
		if !cfg.PreserveOrder {
			dupOffset = time.Duration(18+p.rng.Intn(19)) * time.Millisecond
		} else {
			dupOffset = time.Duration(3+p.rng.Intn(13)) * time.Millisecond
		}
		dupRelease := releaseAt.Add(dupOffset)
		if !maxRel.IsZero() && dupRelease.After(maxRel) {
			dupRelease = maxRel
		}
		p.seq++
		heap.Push(&p.heap, scheduledPacket{
			data:       dupCopy,
			enqueuedAt: now,
			releaseAt:  dupRelease,
			seq:        p.seq,
			isDup:      true,
		})
	}
	p.mu.Unlock()

	select {
	case p.wakeCh <- struct{}{}:
	default:
	}
}

func (p *ShaperPipe) appliesToDirection(cfg Config) bool {
	if cfg.AsymmetricMode {
		return true
	}
	switch cfg.Direction {
	case "upload":
		return p.isUpload
	case "download":
		return !p.isUpload
	default:
		return true
	}
}

func (p *ShaperPipe) effectiveParams(cfg Config) (latMs, jitMs, lossPct, burstCorr float64, bwKbps int) {
	if cfg.AsymmetricMode {
		if p.isUpload {
			return float64(cfg.LatencyMs), float64(cfg.JitterMs), cfg.LossPercent, cfg.BurstCorrelation, cfg.UpBandwidthKbps
		}
		return float64(cfg.DownLatencyMs), float64(cfg.DownJitterMs), cfg.DownLossPercent, cfg.DownBurstCorr, cfg.DownBandwidthKbps
	}

	latMs = float64(cfg.LatencyMs)
	jitMs = float64(cfg.JitterMs)
	if cfg.Direction == "" || cfg.Direction == "both" {
		latMs *= 0.5
		jitMs *= 0.5
	}
	bwKbps = cfg.DownBandwidthKbps
	if p.isUpload {
		bwKbps = cfg.UpBandwidthKbps
	}
	return latMs, jitMs, cfg.LossPercent, cfg.BurstCorrelation, bwKbps
}

func (p *ShaperPipe) shouldDropLocked(lossPercent, burstCorr float64) bool {
	if lossPercent <= 0 {
		p.inBurstLoss = false
		return false
	}
	if lossPercent >= 100 {
		p.inBurstLoss = true
		return true
	}
	prob := lossPercent / 100.0
	if burstCorr <= 0 {
		return p.rng.Float64() < prob
	}
	// Gilbert-Elliott 2-state Markov chain preserving steady-state loss probability `prob`.
	r := burstCorr / 100.0
	if r > 0.85 {
		r = 0.85
	}
	if p.inBurstLoss {
		stayBad := prob + r*(1.0-prob)
		p.inBurstLoss = p.rng.Float64() < stayBad
	} else {
		enterBad := prob * (1.0 - r)
		p.inBurstLoss = p.rng.Float64() < enterBad
	}
	return p.inBurstLoss
}

func (p *ShaperPipe) drainLoop() {
	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	defer timer.Stop()

	for {
		var due []heldPacket
		var waitDur time.Duration
		hasNext := false

		p.mu.Lock()
		now := time.Now()
		for len(p.heap) > 0 && !p.heap[0].releaseAt.After(now) {
			item := heap.Pop(&p.heap).(scheduledPacket)
			due = append(due, heldPacket{data: item.data, enqueuedAt: item.enqueuedAt, isDup: item.isDup})
		}
		if len(p.heap) > 0 {
			hasNext = true
			waitDur = time.Until(p.heap[0].releaseAt)
			if waitDur < 0 {
				waitDur = 0
			}
		}
		p.mu.Unlock()

		for _, hp := range due {
			p.packetsPassed.Add(1)
			p.bytesPassed.Add(uint64(len(hp.data)))
			if !hp.isDup {
				p.recordEmitDelay(hp.enqueuedAt)
			}
			p.emit(hp.data)
		}

		if hasNext {
			timer.Reset(waitDur)
			select {
			case <-timer.C:
			case <-p.wakeCh:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
			case <-p.stopCh:
				return
			}
		} else {
			select {
			case <-p.wakeCh:
			case <-p.stopCh:
				return
			}
		}
	}
}

// ImpairmentController coordinates upload/download shapers, exact millisecond auto-recovery,
// randomized periodic micro-stall pulses, and live throughput + latency telemetry.
type ImpairmentController struct {
	mu              sync.RWMutex
	baseCfg         Config
	cfg             Config
	recoverTimer    *time.Timer
	recoverDeadline time.Time
	totalRecoverMs  int64
	pulseTimer      *time.Timer
	pulsePhaseOn    bool
	morphTimer      *time.Timer
	morphPhase      int
	pulseRng        *rand.Rand
	timerGen        uint64
	onStateChange   func()

	Upload   *ShaperPipe
	Download *ShaperPipe

	activeTcp atomic.Int64
	activeUdp atomic.Int64

	rateMu            sync.Mutex
	lastSampleAt      time.Time
	lastBytesUp       uint64
	lastBytesDown     uint64
	upKbps            float64
	downKbps          float64
	lastDiagAt        time.Time
	lastUdpUpPkts     uint64
	lastUdpDownPkts   uint64
	lastUdpUpBytes    uint64
	lastTcpUpPkts     uint64
	lastTcpUpBytes    uint64
	udpUpPps          float64
	downUdpPps        float64
	tcpUpPps          float64
	avgUpPacketBytes  int
	avgTcpPacketBytes int
	addedDelayAvgMs   int
	addedDelayPeakMs  int
	topUdpPort        int
	topUdpPortPkts    uint64
	topUdpServer      string

	// Real 30s/60s rolling upload loss tracker (1-second buckets, zero hot-path lock overhead)
	ringSec           [60]int64
	ringUdpSeen       [60]uint64
	ringUdpDrop       [60]uint64
	ringLastUdpSeen   uint64
	ringLastUdpDrop   uint64
	rollingLoss30s    float64
	rollingLoss60s    float64
	autoGuardHeatCool bool
	autoGuardCooling  atomic.Bool
}

func NewImpairmentController(emitUp, emitDown func([]byte), onStateChange func()) *ImpairmentController {
	now := time.Now()
	c := &ImpairmentController{
		cfg: Config{
			Enabled:       false,
			Direction:     "both",
			PreserveOrder: true,
			PresetId:      "normal",
			PresetName:    "Normal",
		},
		pulsePhaseOn:  true,
		pulseRng:      rand.New(rand.NewSource(now.UnixNano() ^ 0x7f4a7c15)),
		onStateChange: onStateChange,
		lastSampleAt:  now,
		lastDiagAt:    now,
	}
	c.Upload = NewShaperPipe(true, emitUp)
	c.Download = NewShaperPipe(false, emitDown)
	return c
}

func (c *ImpairmentController) resetDelayWindow() {
	c.Upload.ResetDelayDiag()
	c.Download.ResetDelayDiag()
	c.rateMu.Lock()
	c.addedDelayAvgMs = 0
	c.addedDelayPeakMs = 0
	c.lastDiagAt = time.Now()
	c.rateMu.Unlock()
}

func (c *ImpairmentController) nextPulseDurLocked(baseMs, jitterMs int64) time.Duration {
	durMs := baseMs
	if jitterMs > 0 {
		span := jitterMs*2 + 1
		durMs += c.pulseRng.Int63n(span) - jitterMs
	}
	if durMs < 25 {
		durMs = 25
	}
	return time.Duration(durMs) * time.Millisecond
}

// nextPulseOnDurLocked uses ASYMMETRIC wild-top jitter (v1.3.3):
// Downward shrink is capped at -20% (never weak 25-45ms duds!), while upward punches get FULL +jitterMs
// (e.g. 75ms +/-30ms swings wildly across 60..105ms — restores Pack v8 #7's unpredictable aim-break punches!).
func (c *ImpairmentController) nextPulseOnDurLocked(baseMs, jitterMs int64) time.Duration {
	if baseMs <= 0 {
		return 25 * time.Millisecond
	}
	if jitterMs <= 0 {
		if baseMs < 25 {
			return 25 * time.Millisecond
		}
		return time.Duration(baseMs) * time.Millisecond
	}
	maxShrink := baseMs / 5 // floor at 80% of baseMs (e.g. 75ms -> 60ms min)
	downJit := jitterMs
	if downJit > maxShrink {
		downJit = maxShrink
	}
	minMs := baseMs - downJit
	if minMs < 25 {
		minMs = 25
	}
	maxMs := baseMs + jitterMs // FULL upward punch (e.g. 75ms + 30ms = 105ms!)
	if maxMs < minMs {
		maxMs = minMs
	}
	durMs := minMs + c.pulseRng.Int63n(maxMs-minMs+1)
	return time.Duration(durMs) * time.Millisecond
}

// morphPhaseConfig builds one of 4 distinct continuous low-MS anti-adaptation regimes (v1.3.3).
// ZERO 0% cooling pauses, ALL phases stay <= 32% loss and <= +9ms avg ping!
func morphPhaseConfig(base Config, phase int) Config {
	eff := base
	eff.MorphMode = true
	eff.AutoGuardMaxLoss60s = 0
	eff.AutoGuardResumeLoss60s = 0
	eff.LatencyMs = 0
	eff.WavePeriodMs = 0
	eff.WavePeakMs = 0
	eff.UpBandwidthKbps = 0
	eff.DownBandwidthKbps = 0
	eff.PreserveOrder = false
	eff.StallKeepLatest = 0
	eff.AsymmetricMode = false

	switch phase % 4 {
	case 0:
		// Phase 1: Wild Pack v8 #7 Punches (60..105ms ON / 150..210ms OFF, ~31% loss, +0ms ping)
		eff.Blackout = true
		eff.BufferStall = false
		eff.FlushReverse = false
		eff.PulseOnMs = 75
		eff.PulseOffMs = 180
		eff.PulseJitterMs = 30
		eff.LayerPulseOnBase = false
		eff.BimodalJitter = false
		eff.JitterMs = 0
		eff.MaxAddedDelayMs = 0
		eff.LossPercent = 0
		eff.BurstCorrelation = 0
		eff.DupPercent = 0
	case 1:
		// Phase 2: Micro-OOO Velocity Scramble + Clump (56..95ms ON + 26ms bimodal OOO in gap, ~29% loss, +6ms avg ping)
		eff.Blackout = true
		eff.BufferStall = false
		eff.FlushReverse = false
		eff.PulseOnMs = 70
		eff.PulseOffMs = 185
		eff.PulseJitterMs = 25
		eff.LayerPulseOnBase = true
		eff.BimodalJitter = true
		eff.JitterMs = 26
		eff.SpikeProbPercent = 32
		eff.MaxAddedDelayMs = 30
		eff.LossPercent = 0
		eff.BurstCorrelation = 0
		eff.DupPercent = 0
	case 2:
		// Phase 3: Rapid Wild Clump + 25% Out-of-Order Ghost-Echo Clones (~30% loss, +0ms original ping)
		eff.Blackout = true
		eff.BufferStall = false
		eff.FlushReverse = false
		eff.PulseOnMs = 65
		eff.PulseOffMs = 155
		eff.PulseJitterMs = 20
		eff.LayerPulseOnBase = true
		eff.BimodalJitter = false
		eff.JitterMs = 0
		eff.MaxAddedDelayMs = 0
		eff.LossPercent = 0
		eff.BurstCorrelation = 0
		eff.DupPercent = 25
	default:
		// Phase 4: Rapid 5.5x/sec Backwards Micro-Reverse Snap + 18% Drops + 15% Ghost Dup (~13% loss, +8ms avg ping)
		eff.Blackout = false
		eff.BufferStall = true
		eff.FlushReverse = true
		eff.PulseOnMs = 50
		eff.PulseOffMs = 130
		eff.PulseJitterMs = 20
		eff.LayerPulseOnBase = true
		eff.BimodalJitter = false
		eff.JitterMs = 0
		eff.MaxAddedDelayMs = 0
		eff.LossPercent = 18
		eff.BurstCorrelation = 25
		eff.DupPercent = 15
	}
	return eff
}

func (c *ImpairmentController) nextMorphDurLocked() time.Duration {
	// Random 12..18 seconds per regime so adaptive smoothers never settle on one signature!
	return time.Duration(12000+c.pulseRng.Int63n(6001)) * time.Millisecond
}

func (c *ImpairmentController) Stop() {
	c.mu.Lock()
	c.timerGen++
	if c.recoverTimer != nil {
		c.recoverTimer.Stop()
		c.recoverTimer = nil
	}
	if c.pulseTimer != nil {
		c.pulseTimer.Stop()
		c.pulseTimer = nil
	}
	if c.morphTimer != nil {
		c.morphTimer.Stop()
		c.morphTimer = nil
	}
	c.mu.Unlock()
	c.Upload.Stop()
	c.Download.Stop()
}

func (c *ImpairmentController) GetConfig() Config {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cfg
}

func (c *ImpairmentController) GetConfigAndPulse() (Config, bool) {
	c.mu.RLock()
	cfg := c.cfg
	pulseOn := c.pulsePhaseOn
	c.mu.RUnlock()
	if cfg.Enabled && cfg.AutoGuardMaxLoss60s > 0 && c.autoGuardCooling.Load() {
		cfg.Enabled = false
	}
	return cfg, pulseOn
}

// ApplyConfig updates active impairment parameters immediately and arms/cancels
// both the exact millisecond auto-recovery timer and any repeating pulse/morph loop.
func (c *ImpairmentController) ApplyConfig(cfg Config) {
	if cfg.Direction == "" {
		cfg.Direction = "both"
	}
	if cfg.LatencyMs < 0 {
		cfg.LatencyMs = 0
	}
	if cfg.JitterMs < 0 {
		cfg.JitterMs = 0
	}
	if cfg.WavePeriodMs < 0 {
		cfg.WavePeriodMs = 0
	}
	if cfg.WavePeakMs < 0 {
		cfg.WavePeakMs = 0
	}
	if cfg.MinPacketBytes < 0 {
		cfg.MinPacketBytes = 0
	}
	if cfg.MaxPacketBytes < 0 {
		cfg.MaxPacketBytes = 0
	}
	if cfg.MaxAddedDelayMs < 0 {
		cfg.MaxAddedDelayMs = 0
	}
	if cfg.StallKeepLatest < 0 {
		cfg.StallKeepLatest = 0
	}
	if cfg.SpikeProbPercent < 0 {
		cfg.SpikeProbPercent = 0
	}
	if cfg.SpikeProbPercent > 95 {
		cfg.SpikeProbPercent = 95
	}
	if cfg.DownLatencyMs < 0 {
		cfg.DownLatencyMs = 0
	}
	if cfg.DownJitterMs < 0 {
		cfg.DownJitterMs = 0
	}
	if cfg.LossPercent < 0 {
		cfg.LossPercent = 0
	}
	if cfg.LossPercent > 100 {
		cfg.LossPercent = 100
	}
	if cfg.DownLossPercent < 0 {
		cfg.DownLossPercent = 0
	}
	if cfg.DownLossPercent > 100 {
		cfg.DownLossPercent = 100
	}
	if cfg.DupPercent < 0 {
		cfg.DupPercent = 0
	}
	if cfg.DupPercent > 40 {
		cfg.DupPercent = 40
	}
	if cfg.AutoRecoverMs < 0 {
		cfg.AutoRecoverMs = 0
	}
	if cfg.PulseOnMs < 0 {
		cfg.PulseOnMs = 0
	}
	if cfg.PulseOffMs < 0 {
		cfg.PulseOffMs = 0
	}
	if cfg.PulseJitterMs < 0 {
		cfg.PulseJitterMs = 0
	}
	if cfg.AutoGuardMaxLoss60s < 0 {
		cfg.AutoGuardMaxLoss60s = 0
	}
	if cfg.AutoGuardMaxLoss60s > 90 {
		cfg.AutoGuardMaxLoss60s = 90
	}
	if cfg.AutoGuardResumeLoss60s < 0 {
		cfg.AutoGuardResumeLoss60s = 0
	}
	if cfg.AutoGuardResumeLoss60s > 90 {
		cfg.AutoGuardResumeLoss60s = 90
	}

	c.mu.Lock()
	wasEnabled := c.cfg.Enabled
	prevPresetId := c.cfg.PresetId
	prevBufferStall := c.cfg.BufferStall
	prevBlackout := c.cfg.Blackout
	prevMorph := c.baseCfg.MorphMode

	c.baseCfg = cfg
	c.morphPhase = 0
	effectiveCfg := cfg
	if cfg.Enabled && cfg.MorphMode {
		effectiveCfg = morphPhaseConfig(cfg, 0)
	}
	c.cfg = effectiveCfg
	c.timerGen++
	gen := c.timerGen

	if !effectiveCfg.Enabled || effectiveCfg.AutoGuardMaxLoss60s <= 0 {
		c.autoGuardCooling.Store(false)
	}

	if c.recoverTimer != nil {
		c.recoverTimer.Stop()
		c.recoverTimer = nil
	}
	if c.pulseTimer != nil {
		c.pulseTimer.Stop()
		c.pulseTimer = nil
	}
	if c.morphTimer != nil {
		c.morphTimer.Stop()
		c.morphTimer = nil
	}
	c.recoverDeadline = time.Time{}
	c.totalRecoverMs = 0
	c.pulsePhaseOn = true

	if effectiveCfg.Enabled && effectiveCfg.AutoRecoverMs > 0 {
		dur := time.Duration(effectiveCfg.AutoRecoverMs) * time.Millisecond
		c.recoverDeadline = time.Now().Add(dur)
		c.totalRecoverMs = effectiveCfg.AutoRecoverMs
		c.recoverTimer = time.AfterFunc(dur, func() {
			c.autoRecover(gen)
		})
	}

	if effectiveCfg.Enabled && effectiveCfg.PulseOnMs > 0 && effectiveCfg.PulseOffMs > 0 {
		c.pulsePhaseOn = true
		dur := c.nextPulseOnDurLocked(effectiveCfg.PulseOnMs, effectiveCfg.PulseJitterMs)
		c.pulseTimer = time.AfterFunc(dur, func() {
			c.togglePulse(gen)
		})
	}

	if cfg.Enabled && cfg.MorphMode {
		dur := c.nextMorphDurLocked()
		c.morphTimer = time.AfterFunc(dur, func() {
			c.rotateMorphPhase(gen)
		})
	}

	cb := c.onStateChange
	c.mu.Unlock()

	presetChanged := (wasEnabled != effectiveCfg.Enabled) || (effectiveCfg.PresetId != prevPresetId) ||
		(effectiveCfg.BufferStall != prevBufferStall) || (effectiveCfg.Blackout != prevBlackout) || (cfg.MorphMode != prevMorph)

	// Flush held & queued packets both on turning OFF and when switching presets/modes live!
	if wasEnabled && presetChanged {
		c.Upload.FlushNow()
		c.Download.FlushNow()
	}
	// Fix v1.3.0: immediately clear stale 450ms delay stats so old peaks never bleed into Normal or the next preset!
	if presetChanged {
		c.resetDelayWindow()
	}

	if cb != nil {
		cb()
	}
}

func (c *ImpairmentController) rotateMorphPhase(gen uint64) {
	c.mu.Lock()
	if c.timerGen != gen || !c.baseCfg.Enabled || !c.baseCfg.MorphMode {
		c.mu.Unlock()
		return
	}
	prevWasStall := c.cfg.BufferStall
	prevReverse := c.cfg.FlushReverse
	c.morphPhase = (c.morphPhase + 1) % 4
	nextCfg := morphPhaseConfig(c.baseCfg, c.morphPhase)
	c.cfg = nextCfg

	if c.pulseTimer != nil {
		c.pulseTimer.Stop()
		c.pulseTimer = nil
	}
	c.pulsePhaseOn = true
	if nextCfg.PulseOnMs > 0 && nextCfg.PulseOffMs > 0 {
		dur := c.nextPulseOnDurLocked(nextCfg.PulseOnMs, nextCfg.PulseJitterMs)
		c.pulseTimer = time.AfterFunc(dur, func() {
			c.togglePulse(gen)
		})
	}
	morphDur := c.nextMorphDurLocked()
	c.morphTimer = time.AfterFunc(morphDur, func() {
		c.rotateMorphPhase(gen)
	})
	cb := c.onStateChange
	c.mu.Unlock()

	if prevWasStall {
		c.Upload.FlushHeld(0, prevReverse)
		c.Download.FlushHeld(0, prevReverse)
	}
	if cb != nil {
		cb()
	}
}

func (c *ImpairmentController) togglePulse(gen uint64) {
	c.mu.Lock()
	if c.timerGen != gen || !c.cfg.Enabled || c.cfg.PulseOnMs <= 0 || c.cfg.PulseOffMs <= 0 {
		c.mu.Unlock()
		return
	}
	c.pulsePhaseOn = !c.pulsePhaseOn
	nowOn := c.pulsePhaseOn
	keepLatest := c.cfg.StallKeepLatest
	flushReverse := c.cfg.FlushReverse
	var nextDur time.Duration
	if nowOn {
		nextDur = c.nextPulseOnDurLocked(c.cfg.PulseOnMs, c.cfg.PulseJitterMs)
	} else {
		nextDur = c.nextPulseDurLocked(c.cfg.PulseOffMs, c.cfg.PulseJitterMs)
	}
	c.pulseTimer = time.AfterFunc(nextDur, func() {
		c.togglePulse(gen)
	})
	cb := c.onStateChange
	c.mu.Unlock()

	// When exiting a Hold-and-Dump / Keep-Latest / Reverse-Flush stall pulse, release held packets!
	if !nowOn {
		c.Upload.FlushHeld(keepLatest, flushReverse)
		c.Download.FlushHeld(keepLatest, flushReverse)
	}

	if cb != nil {
		cb()
	}
}

func (c *ImpairmentController) autoRecover(gen uint64) {
	c.mu.Lock()
	if c.timerGen != gen {
		c.mu.Unlock()
		return
	}
	c.baseCfg.Enabled = false
	c.cfg.Enabled = false
	c.cfg.Blackout = false
	c.cfg.BufferStall = false
	c.pulsePhaseOn = true
	c.autoGuardCooling.Store(false)
	c.recoverTimer = nil
	if c.pulseTimer != nil {
		c.pulseTimer.Stop()
		c.pulseTimer = nil
	}
	if c.morphTimer != nil {
		c.morphTimer.Stop()
		c.morphTimer = nil
	}
	c.recoverDeadline = time.Time{}
	c.totalRecoverMs = 0
	cb := c.onStateChange
	c.mu.Unlock()

	c.Upload.FlushNow()
	c.Download.FlushNow()
	c.resetDelayWindow()

	if cb != nil {
		cb()
	}
}

func (c *ImpairmentController) SnapshotStats(running bool) Stats {
	c.mu.RLock()
	cfg := c.cfg
	baseMorph := c.baseCfg.Enabled && c.baseCfg.MorphMode
	morphPhase := 0
	if baseMorph {
		morphPhase = (c.morphPhase % 4) + 1
	}
	deadline := c.recoverDeadline
	totalMs := c.totalRecoverMs
	pulseOn := c.pulsePhaseOn
	c.mu.RUnlock()

	var remMs int64
	if cfg.Enabled && !deadline.IsZero() {
		rem := time.Until(deadline).Milliseconds()
		if rem > 0 {
			remMs = rem
		}
	}

	bytesUp := c.Upload.bytesPassed.Load()
	bytesDown := c.Download.bytesPassed.Load()
	udpUpPkts := c.Upload.udpSeenPkts.Load()
	udpDownPkts := c.Download.udpSeenPkts.Load()
	udpUpBytes := c.Upload.udpSeenBytes.Load()
	tcpUpPkts := c.Upload.tcpSeenPkts.Load()
	tcpUpBytes := c.Upload.tcpSeenBytes.Load()
	droppedUp := c.Upload.packetsDropped.Load()

	c.rateMu.Lock()
	now := time.Now()
	dt := now.Sub(c.lastSampleAt).Seconds()
	if dt >= 0.12 {
		c.upKbps = float64(bytesUp-c.lastBytesUp) * 8.0 / 1000.0 / dt
		c.downKbps = float64(bytesDown-c.lastBytesDown) * 8.0 / 1000.0 / dt
		c.lastBytesUp = bytesUp
		c.lastBytesDown = bytesDown
		c.lastSampleAt = now
	}

	// Update real 1-second 60-slot rolling upload loss ring buffer (tracks BOTH active and Normal rest!)
	sec := now.Unix()
	slot := int(sec % 60)
	if slot < 0 {
		slot += 60
	}
	if c.ringSec[slot] != sec {
		c.ringSec[slot] = sec
		c.ringUdpSeen[slot] = 0
		c.ringUdpDrop[slot] = 0
	}
	if udpUpPkts >= c.ringLastUdpSeen {
		c.ringUdpSeen[slot] += udpUpPkts - c.ringLastUdpSeen
	}
	if droppedUp >= c.ringLastUdpDrop {
		c.ringUdpDrop[slot] += droppedUp - c.ringLastUdpDrop
	}
	c.ringLastUdpSeen = udpUpPkts
	c.ringLastUdpDrop = droppedUp

	var seen30, drop30, seen60, drop60 uint64
	for i := 0; i < 60; i++ {
		age := sec - c.ringSec[i]
		if c.ringSec[i] == 0 || age < 0 || age >= 60 {
			continue
		}
		seen60 += c.ringUdpSeen[i]
		drop60 += c.ringUdpDrop[i]
		if age < 30 {
			seen30 += c.ringUdpSeen[i]
			drop30 += c.ringUdpDrop[i]
		}
	}
	if seen30 >= 15 {
		v := float64(drop30) * 100.0 / float64(seen30)
		if v > 100.0 {
			v = 100.0
		}
		c.rollingLoss30s = float64(int(v*10.0+0.5)) / 10.0
	} else {
		c.rollingLoss30s = 0.0
	}
	if seen60 >= 15 {
		v := float64(drop60) * 100.0 / float64(seen60)
		if v > 100.0 {
			v = 100.0
		}
		c.rollingLoss60s = float64(int(v*10.0+0.5)) / 10.0
	} else {
		c.rollingLoss60s = 0.0
	}

	diagDt := now.Sub(c.lastDiagAt).Seconds()
	if diagDt >= 0.45 {
		dUdp := udpUpPkts - c.lastUdpUpPkts
		dDownUdp := udpDownPkts - c.lastUdpDownPkts
		dUdpBytes := udpUpBytes - c.lastUdpUpBytes
		dTcp := tcpUpPkts - c.lastTcpUpPkts
		dTcpBytes := tcpUpBytes - c.lastTcpUpBytes
		c.udpUpPps = float64(dUdp) / diagDt
		c.downUdpPps = float64(dDownUdp) / diagDt
		c.tcpUpPps = float64(dTcp) / diagDt
		if dUdp > 0 {
			c.avgUpPacketBytes = int(dUdpBytes / dUdp)
		} else {
			c.avgUpPacketBytes = 0
		}
		if dTcp > 0 {
			c.avgTcpPacketBytes = int(dTcpBytes / dTcp)
		} else {
			c.avgTcpPacketBytes = 0
		}
		c.lastUdpUpPkts = udpUpPkts
		c.lastUdpDownPkts = udpDownPkts
		c.lastUdpUpBytes = udpUpBytes
		c.lastTcpUpPkts = tcpUpPkts
		c.lastTcpUpBytes = tcpUpBytes

		port, portPkts, srv := c.Upload.consumeLiveTopEndpoint()
		if port > 0 {
			c.topUdpPort = port
			c.topUdpPortPkts = portPkts
			c.topUdpServer = srv
		}

		dSumUs := c.Upload.delaySumUs.Swap(0)
		dCount := c.Upload.delayCount.Swap(0)
		dPeakUs := c.Upload.delayPeakUs.Swap(0)
		if dCount > 0 {
			c.addedDelayAvgMs = int((dSumUs / dCount) / 1000)
			c.addedDelayPeakMs = int(dPeakUs / 1000)
		} else {
			c.addedDelayAvgMs = 0
			c.addedDelayPeakMs = 0
		}
		c.lastDiagAt = now
	}

	// Evaluate Auto-Guard Anti-Adapt Hysteresis (hands-free 0%-drop cooling before hitting the red wall!)
	if cfg.Enabled && cfg.AutoGuardMaxLoss60s > 0 {
		resumeCap := cfg.AutoGuardResumeLoss60s
		if resumeCap <= 0 || resumeCap >= cfg.AutoGuardMaxLoss60s {
			resumeCap = cfg.AutoGuardMaxLoss60s * 0.6
		}
		if !c.autoGuardHeatCool && seen60 >= 60 && c.rollingLoss60s >= cfg.AutoGuardMaxLoss60s {
			c.autoGuardHeatCool = true
		} else if c.autoGuardHeatCool && c.rollingLoss60s <= resumeCap {
			c.autoGuardHeatCool = false
		}
		// Pause drops during lobby / respawn / idle (<25 pps) so rolling budget is never wasted out of combat.
		idleCool := c.udpUpPps > 0 && c.udpUpPps < 25.0
		c.autoGuardCooling.Store(c.autoGuardHeatCool || idleCool)
	} else {
		c.autoGuardHeatCool = false
		c.autoGuardCooling.Store(false)
	}

	upKbps := c.upKbps
	downKbps := c.downKbps
	udpUpPps := c.udpUpPps
	downUdpPps := c.downUdpPps
	tcpUpPps := c.tcpUpPps
	avgUpBytes := c.avgUpPacketBytes
	avgTcpBytes := c.avgTcpPacketBytes
	delayAvgMs := c.addedDelayAvgMs
	delayPeakMs := c.addedDelayPeakMs
	topUdpPort := c.topUdpPort
	topUdpPortPkts := c.topUdpPortPkts
	topUdpServer := c.topUdpServer
	rolling30 := c.rollingLoss30s
	rolling60 := c.rollingLoss60s
	cooling := c.autoGuardCooling.Load()
	c.rateMu.Unlock()

	return Stats{
		Running:            running,
		ImpairmentActive:   cfg.Enabled,
		BlackoutActive:     cfg.Enabled && !cooling && cfg.Blackout && pulseOn,
		BufferStallActive:  cfg.Enabled && !cooling && cfg.BufferStall && pulseOn,
		PulsePhaseOn:       cfg.Enabled && !cooling && pulseOn,
		AutoGuardCooling:   cfg.Enabled && cooling,
		MorphPhase:         morphPhase,
		PresetId:           cfg.PresetId,
		PresetName:         cfg.PresetName,
		RemainingRecoverMs: remMs,
		TotalRecoverMs:     totalMs,
		PacketsUp:          c.Upload.packetsPassed.Load(),
		PacketsDown:        c.Download.packetsPassed.Load(),
		PacketsDroppedUp:   droppedUp,
		PacketsDroppedDown: c.Download.packetsDropped.Load(),
		BytesUp:            bytesUp,
		BytesDown:          bytesDown,
		UpKbps:             upKbps,
		DownKbps:           downKbps,
		ActiveTcpConns:     c.activeTcp.Load(),
		ActiveUdpSessions:  c.activeUdp.Load(),
		UdpUpPps:           udpUpPps,
		DownUdpPps:         downUdpPps,
		TcpUpPps:           tcpUpPps,
		AvgUpPacketBytes:   avgUpBytes,
		AvgTcpPacketBytes:  avgTcpBytes,
		AddedDelayAvgMs:    delayAvgMs,
		AddedDelayPeakMs:   delayPeakMs,
		RollingLoss30s:     rolling30,
		RollingLoss60s:     rolling60,
		UdpSizeTiny:        c.Upload.udpSizeTiny.Load(),
		UdpSizeSmall:       c.Upload.udpSizeSmall.Load(),
		UdpSizeMed:         c.Upload.udpSizeMed.Load(),
		UdpSizeLarge:       c.Upload.udpSizeLarge.Load(),
		TopUdpPort:         topUdpPort,
		TopUdpPortPkts:     topUdpPortPkts,
		TopUdpServer:       topUdpServer,
	}
}
