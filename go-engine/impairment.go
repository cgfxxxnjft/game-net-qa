package main

import (
	"container/heap"
	"encoding/binary"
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
	UdpOnly           bool    `json:"udpOnly"`           // Only impair UDP gameplay traffic (keeps TCP heartbeats & DNS clean)
	LatencyMs         int     `json:"latencyMs"`         // Base delay in ms (Upload delay in asymmetric mode)
	JitterMs          int     `json:"jitterMs"`          // Random +/- variation in ms (Upload jitter in asymmetric mode)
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
	AsymmetricMode    bool    `json:"asymmetricMode"`    // Independent upload vs download latency/jitter/loss
	DownLatencyMs     int     `json:"downLatencyMs"`
	DownJitterMs      int     `json:"downJitterMs"`
	DownLossPercent   float64 `json:"downLossPercent"`
	DownBurstCorr     float64 `json:"downBurstCorr"`
	PresetId          string  `json:"presetId"`
	PresetName        string  `json:"presetName"`
}

// Stats is streamed back to Android for live counters and ms countdown.
type Stats struct {
	Running            bool    `json:"running"`
	ImpairmentActive   bool    `json:"impairmentActive"`
	BlackoutActive     bool    `json:"blackoutActive"`
	BufferStallActive  bool    `json:"bufferStallActive"`
	PulsePhaseOn       bool    `json:"pulsePhaseOn"`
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
}

type scheduledPacket struct {
	data      []byte
	releaseAt time.Time
	seq       uint64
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

// isGameUdpPacket returns true if pkt is an IPv4 or IPv6 UDP datagram
// excluding DNS (port 53), so TCP match heartbeats/login and DNS stay healthy.
func isGameUdpPacket(pkt []byte) bool {
	if len(pkt) < 20 {
		return false
	}
	ver := pkt[0] >> 4
	switch ver {
	case 4:
		ihl := int(pkt[0]&0x0f) * 4
		if ihl < 20 || len(pkt) < ihl+8 {
			return false
		}
		if pkt[9] != 17 { // IPPROTO_UDP
			return false
		}
		srcPort := binary.BigEndian.Uint16(pkt[ihl : ihl+2])
		dstPort := binary.BigEndian.Uint16(pkt[ihl+2 : ihl+4])
		if srcPort == 53 || dstPort == 53 {
			return false
		}
		return true
	case 6:
		if len(pkt) < 48 {
			return false
		}
		if pkt[6] != 17 { // IPPROTO_UDP (base header)
			return false
		}
		srcPort := binary.BigEndian.Uint16(pkt[40:42])
		dstPort := binary.BigEndian.Uint16(pkt[42:44])
		if srcPort == 53 || dstPort == 53 {
			return false
		}
		return true
	default:
		return false
	}
}

// ShaperPipe handles one direction (upload or download) with fast zero-overhead passthrough
// when impairment is OFF, and realistic drop/hold-dump/loss/bandwidth/latency/jitter when ON.
type ShaperPipe struct {
	isUpload bool
	emit     func([]byte)

	mu            sync.Mutex
	heap          packetHeap
	heldPackets   [][]byte // Packets buffered during Hold-and-Dump stall phase
	seq           uint64
	nextWireFree  time.Time
	lastReleaseAt time.Time
	inBurstLoss   bool
	rng           *rand.Rand
	wakeCh        chan struct{}
	stopCh        chan struct{}
	stopped       bool

	packetsPassed  atomic.Uint64
	packetsDropped atomic.Uint64
	bytesPassed    atomic.Uint64
}

func NewShaperPipe(isUpload bool, emit func([]byte)) *ShaperPipe {
	p := &ShaperPipe{
		isUpload: isUpload,
		emit:     emit,
		rng: rand.New(rand.NewSource(time.Now().UnixNano() ^ func() int64 {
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

// FlushHeld releases any packets held in Hold-and-Dump stall mode as a realistic clump.
func (p *ShaperPipe) FlushHeld() {
	p.mu.Lock()
	if len(p.heldPackets) == 0 {
		p.mu.Unlock()
		return
	}
	flushed := p.heldPackets
	p.heldPackets = nil
	p.mu.Unlock()

	for _, pkt := range flushed {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(pkt)))
		p.emit(pkt)
	}
}

// FlushNow releases all held and queued packets immediately and resets virtual wire timers
// so recovering back to NORMAL feels instant with zero lingering backlog.
func (p *ShaperPipe) FlushNow() {
	p.mu.Lock()
	p.nextWireFree = time.Time{}
	p.lastReleaseAt = time.Time{}
	p.inBurstLoss = false

	var flushed [][]byte
	if len(p.heldPackets) > 0 {
		flushed = append(flushed, p.heldPackets...)
		p.heldPackets = nil
	}
	for len(p.heap) > 0 {
		item := heap.Pop(&p.heap).(scheduledPacket)
		flushed = append(flushed, item.data)
	}
	p.mu.Unlock()

	for _, pkt := range flushed {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(pkt)))
		p.emit(pkt)
	}
}

func (p *ShaperPipe) Submit(pkt []byte, cfg Config, pulsePhaseOn bool) {
	if len(pkt) == 0 {
		return
	}

	// Fast path: impairment disabled, pulse in OFF gap, or does not apply to this direction.
	if !cfg.Enabled || !pulsePhaseOn || !p.appliesToDirection(cfg) {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(pkt)))
		p.emit(pkt)
		return
	}

	// Optional Game-Only (UDP) filter: keep TCP match heartbeats & DNS completely clean!
	if cfg.UdpOnly && !isGameUdpPacket(pkt) {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(pkt)))
		p.emit(pkt)
		return
	}

	// Stage 1A: Hold-and-Dump Stall (buffer packets until stall ends, then burst-release!).
	if cfg.BufferStall {
		p.mu.Lock()
		if len(p.heldPackets) >= maxQueuedPackets {
			p.mu.Unlock()
			p.packetsDropped.Add(1)
			return
		}
		pktCopy := make([]byte, len(pkt))
		copy(pktCopy, pkt)
		p.heldPackets = append(p.heldPackets, pktCopy)
		p.mu.Unlock()
		return
	}

	// Stage 1B: Silent Blackout (drop 100% silently; TUN stays UP so OS stays connected).
	if cfg.Blackout {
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

	now := time.Now()

	// Stage 3: Bandwidth Cap (virtual wire serialization + bounded tail-drop queue).
	baseDeparture := now
	if bwKbps > 0 {
		maxBacklog := defaultMaxQueueBacklogMs
		if cfg.QueueBacklogMs > 0 {
			maxBacklog = time.Duration(cfg.QueueBacklogMs) * time.Millisecond
		}
		txDur := time.Duration(float64(len(pkt)*8) / (float64(bwKbps) * 1000.0) * float64(time.Second))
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

	// Stage 4: Latency + Jitter.
	delayMs := latMs
	if jitMs > 0 {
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
	p.lastReleaseAt = releaseAt

	// Optional Packet Duplication (clones packet with a tiny 3-15ms offset).
	shouldDup := cfg.DupPercent > 0 && p.rng.Float64() < (cfg.DupPercent/100.0)

	// If effectively immediate and queue is empty and no dup, emit directly without heap overhead.
	if !releaseAt.After(now) && len(p.heap) == 0 && !shouldDup {
		p.mu.Unlock()
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(pkt)))
		p.emit(pkt)
		return
	}

	if len(p.heap) >= maxQueuedPackets {
		p.mu.Unlock()
		p.packetsDropped.Add(1)
		return
	}

	// Copy packet slice so caller buffer can be reused safely.
	pktCopy := make([]byte, len(pkt))
	copy(pktCopy, pkt)
	p.seq++
	heap.Push(&p.heap, scheduledPacket{
		data:      pktCopy,
		releaseAt: releaseAt,
		seq:       p.seq,
	})

	if shouldDup && len(p.heap) < maxQueuedPackets {
		dupCopy := make([]byte, len(pkt))
		copy(dupCopy, pkt)
		dupOffset := time.Duration(3+p.rng.Intn(13)) * time.Millisecond
		p.seq++
		heap.Push(&p.heap, scheduledPacket{
			data:      dupCopy,
			releaseAt: releaseAt.Add(dupOffset),
			seq:       p.seq,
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
		var due [][]byte
		var waitDur time.Duration
		hasNext := false

		p.mu.Lock()
		now := time.Now()
		for len(p.heap) > 0 && !p.heap[0].releaseAt.After(now) {
			item := heap.Pop(&p.heap).(scheduledPacket)
			due = append(due, item.data)
		}
		if len(p.heap) > 0 {
			hasNext = true
			waitDur = time.Until(p.heap[0].releaseAt)
			if waitDur < 0 {
				waitDur = 0
			}
		}
		p.mu.Unlock()

		for _, pkt := range due {
			p.packetsPassed.Add(1)
			p.bytesPassed.Add(uint64(len(pkt)))
			p.emit(pkt)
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
// repeating periodic micro-stall pulses, and live throughput calculation.
type ImpairmentController struct {
	mu              sync.RWMutex
	cfg             Config
	recoverTimer    *time.Timer
	recoverDeadline time.Time
	totalRecoverMs  int64
	pulseTimer      *time.Timer
	pulsePhaseOn    bool
	timerGen        uint64
	onStateChange   func()

	Upload   *ShaperPipe
	Download *ShaperPipe

	activeTcp atomic.Int64
	activeUdp atomic.Int64

	rateMu        sync.Mutex
	lastSampleAt  time.Time
	lastBytesUp   uint64
	lastBytesDown uint64
	upKbps        float64
	downKbps      float64
}

func NewImpairmentController(emitUp, emitDown func([]byte), onStateChange func()) *ImpairmentController {
	c := &ImpairmentController{
		cfg: Config{
			Enabled:       false,
			Direction:     "both",
			PreserveOrder: true,
			PresetId:      "normal",
			PresetName:    "Normal",
		},
		pulsePhaseOn:  true,
		onStateChange: onStateChange,
		lastSampleAt:  time.Now(),
	}
	c.Upload = NewShaperPipe(true, emitUp)
	c.Download = NewShaperPipe(false, emitDown)
	return c
}

func (c *ImpairmentController) Stop() {
	c.mu.Lock()
	if c.recoverTimer != nil {
		c.recoverTimer.Stop()
		c.recoverTimer = nil
	}
	if c.pulseTimer != nil {
		c.pulseTimer.Stop()
		c.pulseTimer = nil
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
	defer c.mu.RUnlock()
	return c.cfg, c.pulsePhaseOn
}

// ApplyConfig updates active impairment parameters immediately and arms/cancels
// both the exact millisecond auto-recovery timer and any repeating pulse loop.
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
	if cfg.DupPercent > 25 {
		cfg.DupPercent = 25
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

	c.mu.Lock()
	wasEnabled := c.cfg.Enabled
	c.cfg = cfg
	c.timerGen++
	gen := c.timerGen

	if c.recoverTimer != nil {
		c.recoverTimer.Stop()
		c.recoverTimer = nil
	}
	if c.pulseTimer != nil {
		c.pulseTimer.Stop()
		c.pulseTimer = nil
	}
	c.recoverDeadline = time.Time{}
	c.totalRecoverMs = 0
	c.pulsePhaseOn = true

	if cfg.Enabled && cfg.AutoRecoverMs > 0 {
		dur := time.Duration(cfg.AutoRecoverMs) * time.Millisecond
		c.recoverDeadline = time.Now().Add(dur)
		c.totalRecoverMs = cfg.AutoRecoverMs
		c.recoverTimer = time.AfterFunc(dur, func() {
			c.autoRecover(gen)
		})
	}

	if cfg.Enabled && cfg.PulseOnMs > 0 && cfg.PulseOffMs > 0 {
		c.pulsePhaseOn = true
		dur := time.Duration(cfg.PulseOnMs) * time.Millisecond
		c.pulseTimer = time.AfterFunc(dur, func() {
			c.togglePulse(gen)
		})
	}

	cb := c.onStateChange
	c.mu.Unlock()

	// If turning OFF, flush held & queued packets immediately for crisp recovery.
	if wasEnabled && !cfg.Enabled {
		c.Upload.FlushNow()
		c.Download.FlushNow()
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
	nextMs := c.cfg.PulseOffMs
	if nowOn {
		nextMs = c.cfg.PulseOnMs
	}
	c.pulseTimer = time.AfterFunc(time.Duration(nextMs)*time.Millisecond, func() {
		c.togglePulse(gen)
	})
	cb := c.onStateChange
	c.mu.Unlock()

	// When exiting a Hold-and-Dump stall pulse into the normal gap, dump all held packets as a burst!
	if !nowOn {
		c.Upload.FlushHeld()
		c.Download.FlushHeld()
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
	c.cfg.Enabled = false
	c.cfg.Blackout = false
	c.cfg.BufferStall = false
	c.pulsePhaseOn = true
	c.recoverTimer = nil
	if c.pulseTimer != nil {
		c.pulseTimer.Stop()
		c.pulseTimer = nil
	}
	c.recoverDeadline = time.Time{}
	c.totalRecoverMs = 0
	cb := c.onStateChange
	c.mu.Unlock()

	c.Upload.FlushNow()
	c.Download.FlushNow()

	if cb != nil {
		cb()
	}
}

func (c *ImpairmentController) SnapshotStats(running bool) Stats {
	c.mu.RLock()
	cfg := c.cfg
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
	upKbps := c.upKbps
	downKbps := c.downKbps
	c.rateMu.Unlock()

	return Stats{
		Running:            running,
		ImpairmentActive:   cfg.Enabled,
		BlackoutActive:     cfg.Enabled && cfg.Blackout && pulseOn,
		BufferStallActive:  cfg.Enabled && cfg.BufferStall && pulseOn,
		PulsePhaseOn:       cfg.Enabled && pulseOn,
		PresetId:           cfg.PresetId,
		PresetName:         cfg.PresetName,
		RemainingRecoverMs: remMs,
		TotalRecoverMs:     totalMs,
		PacketsUp:          c.Upload.packetsPassed.Load(),
		PacketsDown:        c.Download.packetsPassed.Load(),
		PacketsDroppedUp:   c.Upload.packetsDropped.Load(),
		PacketsDroppedDown: c.Download.packetsDropped.Load(),
		BytesUp:            bytesUp,
		BytesDown:          bytesDown,
		UpKbps:             upKbps,
		DownKbps:           downKbps,
		ActiveTcpConns:     c.activeTcp.Load(),
		ActiveUdpSessions:  c.activeUdp.Load(),
	}
}
