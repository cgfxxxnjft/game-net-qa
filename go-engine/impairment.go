package main

import (
	"container/heap"
	"encoding/binary"
	"fmt"
	"math/rand"
	"strings"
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
	FlushTailDelayMs  int     `json:"flushTailDelayMs"`  // >0 with FlushReverse: emit newest immediately on Tick N, delay older held packets by X ms to Tick N+1 (prevents same-tick server re-sort!)
	SplitHoldMinBytes int     `json:"splitHoldMinBytes"` // >0 with Blackout: drop <SplitHoldMinBytes, HOLD+ReverseFlush SplitHoldMinBytes..MaxPacketBytes (0% loss on shooting packets!)
	SplitFirstFast    bool    `json:"splitFirstFast"`    // With SplitHoldMinBytes > 0: fast-pass the VERY FIRST >=SplitHoldMinBytes packet in each ON pulse at +0ms (first-bullet protection!), then hold+reverse follow-up packets
	SplitOooDelayMs   int     `json:"splitOooDelayMs"`   // v1.3.10: >0 with SplitHoldMinBytes > 0: NEVER hold shooting packets for 135ms! Instead 0% drop + alternating packets get +SplitOooDelayMs (cap 60ms) OOO micro-swap!
	UdpOnly           bool    `json:"udpOnly"`           // Only impair UDP gameplay traffic (keeps TCP heartbeats & DNS clean)
	MinPacketBytes     int     `json:"minPacketBytes"`     // >0: bypass impairment at +0ms for IP packets smaller than this (keeps tiny ping/ACKs fast)
	MaxPacketBytes     int     `json:"maxPacketBytes"`     // >0: bypass impairment at +0ms for IP packets larger than this (keeps big gunfire bursts fast)
	BypassMinBytes     int     `json:"bypassMinBytes"`     // v1.3.11: >0 with BypassMaxBytes>=BypassMinBytes: fast-pass Upload packets in [BypassMin..BypassMax] at +0ms (e.g. 73..77B ping echoes!)
	BypassMaxBytes     int     `json:"bypassMaxBytes"`     // v1.3.11: upper byte bound of mid-band +0ms fast-lane bypass
	DownMinPacketBytes int     `json:"downMinPacketBytes"` // v1.3.11: >0 in AsymmetricMode: Download pipe only shapes packets >= DownMinPacketBytes (e.g. 32..55B ACKs!)
	DownMaxPacketBytes int     `json:"downMaxPacketBytes"` // v1.3.11: >0 in AsymmetricMode: Download pipe fast-passes > DownMaxPacketBytes (e.g. >55B pings & 256+B snapshots at +0ms!)
	LatencyMs          int     `json:"latencyMs"`          // Base delay in ms (Upload delay in asymmetric mode)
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
	SymmetricOnJitter bool    `json:"symmetricOnJitter"` // When true, ON pulses use true original v1.3.0 symmetric +/-jitterMs (e.g. 75+/-30 = 45..105ms) instead of v1.3.3 asymmetric 80% floor
	LayerPulseOnBase  bool    `json:"layerPulseOnBase"`  // Keep base jitter/loss active during pulse OFF gaps (zero clean spray windows)
	DoubleTapOn2Ms         int64   `json:"doubleTapOn2Ms"`         // >0: fires a 2nd asymmetric drop clump right after DoubleTapGapMs (1-2 aim-assist break!)
	DoubleTapGapMs         int64   `json:"doubleTapGapMs"`         // Tiny glimpse (e.g. 45-55ms) between 1st and 2nd drop clumps in Double-Tap mode
	CombatSurgeMode        bool    `json:"combatSurgeMode"`        // 2-Gear Auto-Adaptive engine: stealth ~15% cruise walking -> instant full Double-Tap Surge in gunfights!
	CruiseOnMs             int64   `json:"cruiseOnMs"`             // Gear 1 (walking) clump duration in ms (default 72ms)
	CruiseOffMs            int64   `json:"cruiseOffMs"`            // Gear 1 (walking) spaced gap in ms (default 430ms -> ~15% stealth loss, never 0% naked!)
	SurgeHoldMs            int64   `json:"surgeHoldMs"`            // Gear 2 hold duration after a combat trigger in ms (default 3200ms)
	MorphMode              bool    `json:"morphMode"`              // Continuously morphs across 3 distinct low-MS anti-adapt regimes (zero 0% cooling!)
	MorphStyle             string  `json:"morphStyle"`             // "bidir_drift", "v8_v15_fusion", "anti_fade_morph", "anti_fade_pulse", "split_morph", "pure0ms_fixed", "pure0ms_max", "pure0ms", "hybrid", or "classic"
	MorphOnScalePct        int     `json:"morphOnScalePct"`        // 0/100 = default; 60..150 = cloud-tunable ON clump % scale for Morph presets (zero APK rebuild!)
	MorphOffScalePct       int     `json:"morphOffScalePct"`       // 0/100 = default; 60..150 = cloud-tunable OFF gap % scale for Morph presets
	MorphMinSec            int     `json:"morphMinSec"`            // 0 = default (8s, or 12s classic); 3..30 = min seconds before random morph switch
	MorphMaxSec            int     `json:"morphMaxSec"`            // 0 = default (13s, or 18s classic); 3..45 = max seconds before random morph switch
	RenewalChaos           bool    `json:"renewalChaos"`           // v1.3.12: Wall-clock millisecond bounded renewal chaos (FPS-independent, hard-capped <=150ms burst, zero clean droughts, zero notification flap!)
	RenewalBurstMinMs      int64   `json:"renewalBurstMinMs"`      // v1.3.12: Min drop burst ms (default 68ms)
	RenewalBurstMaxMs      int64   `json:"renewalBurstMaxMs"`      // v1.3.12: Max drop burst ms (hard-capped <=150ms so zero 300ms+ aim-lag freezes!)
	RenewalCleanMinMs      int64   `json:"renewalCleanMinMs"`      // v1.3.12: Min clean gap ms (default 155ms, stays well above A15 45-51ms Gap U95 so zero gluing!)
	RenewalCleanMaxMs      int64   `json:"renewalCleanMaxMs"`      // v1.3.12: Max clean gap ms (default 275ms, eliminates 385-440ms open gaps & 1-2s droughts!)
	VelocityWhipMode       bool    `json:"velocityWhipMode"`       // v1.3.13: 0%-loss packet-count strafe-stretch & whip-snap (OOO jump when !PreserveOrder, in-order hold-whip when PreserveOrder)
	WhipStretchPkts        int     `json:"whipStretchPkts"`        // v1.3.13: Consecutive <=MaxPacketBytes movement packets stretched per whip cycle (default 8)
	WhipStepMs             int     `json:"whipStepMs"`             // v1.3.13: Incremental delay step per stretched packet in ms (default 18ms)
	WhipCleanMs            int     `json:"whipCleanMs"`            // v1.3.13: Clean +0ms snap/recovery window after each stretch cycle in ms (default 220ms)
	FightBurstMode         bool    `json:"fightBurstMode"`         // v1.3.13: Clean 0%-loss walking -> instant heavy displacement burst on >130B gunfight spike -> mandatory clean cooldown
	FightTriggerGt130      int     `json:"fightTriggerGt130"`      // v1.3.13: >130B Upload packets needed inside 400ms to arm a FightBurst (default 4)
	FightBurstOnMs         int     `json:"fightBurstOnMs"`         // v1.3.13: Displacement burst duration in ms (default 190ms, capped <=250ms)
	FightCooldownMs        int     `json:"fightCooldownMs"`        // v1.3.13: Mandatory 0%-loss clean cooldown after each FightBurst in ms (default 950ms)
	HardMaxHoleMs          int     `json:"hardMaxHoleMs"`          // v1.3.13: >0: packet-aware outgoing silence cap — force-pass at +0ms if real wire silence >= HardMaxHoleMs
	ServerAdaptive         bool    `json:"serverAdaptive"`         // Auto-scales ON/OFF proportionally on slow 27-35/s EU servers so clumps still wipe 3 ticks at the same loss % & +0ms!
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
	Running              bool    `json:"running"`
	ImpairmentActive     bool    `json:"impairmentActive"`
	BlackoutActive       bool    `json:"blackoutActive"`
	BufferStallActive    bool    `json:"bufferStallActive"`
	PulsePhaseOn         bool    `json:"pulsePhaseOn"`
	AutoGuardCooling     bool    `json:"autoGuardCooling"`
	MorphPhase           int     `json:"morphPhase"`     // 0 = off, 1..3 = active continuous morph regime
	CombatGear           int     `json:"combatGear"`     // 0 = static preset, 1 = Gear 1 (Stealth Cruise), 2 = Gear 2 (COMBAT SURGE!)
	ServerScalePct       int     `json:"serverScalePct"` // 100 = normal 36-45/s server, 101..125 = auto slow-server tick boost (27-35/s EU server)
	SchedLagPeakMs       int     `json:"schedLagPeakMs"` // Peak Go scheduler wakeup lag in ms (exposes A15 CPU thermal throttling!)
	PresetId             string  `json:"presetId"`
	PresetName           string  `json:"presetName"`
	RemainingRecoverMs   int64   `json:"remainingRecoverMs"`
	TotalRecoverMs       int64   `json:"totalRecoverMs"`
	PacketsUp            uint64  `json:"packetsUp"`
	PacketsDown          uint64  `json:"packetsDown"`
	PacketsDroppedUp     uint64  `json:"packetsDroppedUp"`
	PacketsDroppedDown   uint64  `json:"packetsDroppedDown"`
	BytesUp              uint64  `json:"bytesUp"`
	BytesDown            uint64  `json:"bytesDown"`
	UpKbps               float64 `json:"upKbps"`
	DownKbps             float64 `json:"downKbps"`
	ActiveTcpConns       int64   `json:"activeTcpConns"`
	ActiveUdpSessions    int64   `json:"activeUdpSessions"`
	UdpUpPps             float64 `json:"udpUpPps"`
	DownUdpPps           float64 `json:"downUdpPps"`
	TcpUpPps             float64 `json:"tcpUpPps"`
	AvgUpPacketBytes     int     `json:"avgUpPacketBytes"`
	AvgTcpPacketBytes    int     `json:"avgTcpPacketBytes"`
	AddedDelayAvgMs      int     `json:"addedDelayAvgMs"`
	AddedDelayPeakMs     int     `json:"addedDelayPeakMs"`
	RollingLoss30s       float64 `json:"rollingLoss30s"`
	RollingLoss60s       float64 `json:"rollingLoss60s"`
	UdpSizeMicro         uint64  `json:"udpSizeMicro"`         // <42B IP packets (blind count — helps spot ping/ACK sizes)
	UdpSizeSub52         uint64  `json:"udpSizeSub52"`         // 42..51B IP packets
	UdpSizeSub60         uint64  `json:"udpSizeSub60"`         // 52..59B IP packets
	UdpSizeTiny          uint64  `json:"udpSizeTiny"`          // <60B IP packets (sum of Micro+Sub52+Sub60)
	UdpSizeSmall         uint64  `json:"udpSizeSmall"`         // 60..84B IP packets
	UdpSizeMed           uint64  `json:"udpSizeMed"`           // 85..130B IP packets
	UdpSizeLarge         uint64  `json:"udpSizeLarge"`         // >130B IP packets
	TopUpByteSizes       string  `json:"topUpByteSizes"`       // Privacy-safe exact top upload UDP IP byte sizes (zero IPs/ports/payloads!)
	TopDownByteSizes     string  `json:"topDownByteSizes"`     // Privacy-safe exact top download UDP IP byte sizes (zero IPs/ports/payloads!)
	TopUpBytesQuiet      string  `json:"topUpBytesQuiet"`      // v1.3.10 Sensor #1: Exact top upload byte sizes during quiet/walking movement
	TopUpBytesFight      string  `json:"topUpBytesFight"`      // v1.3.10 Sensor #1: Exact top upload byte sizes during active gunfights/shooting
	TopUpBytes10s        string  `json:"topUpBytes10s"`        // v1.3.10 Sensor #1: Exact top 4 upload byte sizes in the latest 10s slice
	Recent5sFight        string  `json:"recent5sFight"`        // v1.3.10 Sensor #2: Last 5 seconds 1s-resolution fight replay (for Worked/Melted taps!)
	UpGapP50Ms           int     `json:"upGapP50Ms"`           // v1.3.10 Sensor #3: Median ms gap between outgoing UDP packets
	UpGapP95Ms           int     `json:"upGapP95Ms"`           // v1.3.10 Sensor #3: 95th-percentile ms gap between outgoing UDP packets
	DownGapP50Ms         int     `json:"downGapP50Ms"`         // v1.3.10 Sensor #3: Median ms gap between incoming EU server UDP snapshots
	DownGapP95Ms         int     `json:"downGapP95Ms"`         // v1.3.10 Sensor #3: 95th-percentile ms gap between incoming EU server UDP snapshots
	OutUpGapP50Ms        int     `json:"outUpGapP50Ms"`        // v1.3.11 Sensor #4: Post-shaping wire-output median ms gap (Upload)
	OutUpGapP95Ms        int     `json:"outUpGapP95Ms"`        // v1.3.11 Sensor #4: Post-shaping wire-output p95 ms gap (Upload, cap 600ms)
	OutUpMaxHoleMs       int     `json:"outUpMaxHoleMs"`       // v1.3.11 Sensor #4: Longest real post-shaping all-UDP silence hole in 10s window (cap 1500ms)
	OutUpClumpPerSec     float64 `json:"outUpClumpPerSec"`     // v1.3.11 Sensor #7: Post-shaping multi-packet burst rate (packets emitted <=4ms after prior packet)
	TopDownBytes10s      string  `json:"topDownBytes10s"`      // v1.3.11 Sensor #5: Rolling 10s exact top 4 Download UDP byte sizes
	TopEchoBytes         string  `json:"topEchoBytes"`         // v1.3.11 Sensor #6: Lock-free Down->Up (<=8ms, +/-2B, 32..128B) ping-echo byte size spotter
	FightStrip3s         string  `json:"fightStrip3s"`         // v1.3.12 Sensor #8: Last-3s 100ms-resolution Upload drop & maxGap strip (30 buckets)
	FightStripMaxCleanMs int     `json:"fightStripMaxCleanMs"` // v1.3.12 Sensor #8: Longest consecutive 0-drop clean stretch in last 3s (ms)
	DownDropPerSec       float64 `json:"downDropPerSec"`       // v1.3.12 Sensor #9: Live 10s Download drop rate (pkts/s)
	OutDownGapP95Ms      int     `json:"outDownGapP95Ms"`      // v1.3.12 Sensor #9: Post-shaping Download p95 gap (ms)
	OutDownMaxHoleMs     int     `json:"outDownMaxHoleMs"`     // v1.3.12 Sensor #9: Post-shaping Download max hole (ms)
	DownSizeBands10s     string  `json:"downSizeBands10s"`     // v1.3.12 Sensor #9: 10s Download 4-band split "<56/56-84/85-255/256+%"
	UpDropMovPerSec      float64 `json:"upDropMovPerSec"`      // v1.3.12 Sensor #10: 10s Upload <=130B movement drops/s
	UpDropActPerSec      float64 `json:"upDropActPerSec"`      // v1.3.12 Sensor #10: 10s Upload >130B action/gunfire drops/s
	ActivePhaseTag       string  `json:"activePhaseTag"`       // v1.3.12 Sensor #10: Active engine state/phase tag (Renewal/M1-Renew/M2-DblTap/M3-Saw/DblTap/Sawtooth/Normal)
	EchoRttMs            int     `json:"echoRttMs"`            // v1.3.12 Sensor #11: Payload-free sparse 50B Up->Down echo turnaround RTT (ms, 0 if ambiguous)
	SrvReactDeltaPct     int     `json:"srvReactDeltaPct"`     // v1.3.12 Sensor #11: Download burst % delta [120..370ms] after >=75ms Upload hole vs baseline
	TopUdpPort           int     `json:"topUdpPort"`           // Most active outgoing game UDP dst port (live window)
	TopUdpPortPkts       uint64  `json:"topUdpPortPkts"`       // Packets seen on TopUdpPort
	TopUdpServer         string  `json:"topUdpServer"`         // Privacy-safe anonymized server tag ("#1", "#2"...) — zero raw IPs over control.sock!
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
	epoch      uint64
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
		// v1.3.12 fix: skip ALL IPv4 fragments (both MF=1 Frag 0 and non-zero offset Frag 1+)
		// so >MTU fragmented packets are NEVER split-shaped!
		if (binary.BigEndian.Uint16(pkt[6:8]) & 0x3fff) != 0 {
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

type pingEchoTracker struct {
	lastDownPacked  atomic.Uint64      // (uint64(rxUnixNano) << 8) | uint64(pktLen) for 32..128B download game UDP
	echoExactSizes  [257]atomic.Uint64 // histogram of upload byte sizes echoed within <=8ms and +/-2B of download packet
	lastUp50Ns      atomic.Int64       // v1.3.12: timestamp of last sparse 50B Upload packet for payload-free RTT estimate
	echo50RttSumMs  atomic.Int64       // v1.3.12: sum of unambiguous sparse 50B Up->Down turnaround ms (40..300ms)
	echo50RttCount  atomic.Int64       // v1.3.12: sample count
	lastHoleEmitNs  atomic.Int64       // v1.3.12: timestamp of last Upload post-hole (>=75ms) recovery emit
	reactInWinPkts  atomic.Uint64      // v1.3.12: Download packets arriving [120..370ms] after a >=75ms Upload hole
	reactInWinNs    atomic.Int64       // v1.3.12: cumulative post-hole observation window time (approx via hole count * 250ms)
	reactHoleEvents atomic.Uint64      // v1.3.12: count of >=75ms Upload holes tracked in current 10s window
}

// ShaperPipe handles one direction (upload or download) with fast zero-overhead passthrough
// when impairment is OFF, and realistic drop/hold-dump/reverse-flush/wave/loss/bandwidth/latency/jitter when ON.
type ShaperPipe struct {
	isUpload bool
	emit     func([]byte)

	mu              sync.Mutex
	heap            packetHeap
	heldPackets     []heldPacket // Packets buffered during Hold-and-Dump / Keep-Latest / Split-Size Shield stall phase
	heldKeepLatest  int
	heldReverse     bool
	heldTailMs      int
	flushedEpoch    uint64       // Highest pulseEpoch already flushed; prevents TOCTOU trapping of late-entering packets
	firstShotEpoch  uint64       // Pulse epoch in which SplitFirstFast already passed the first >=SplitHoldMinBytes packet
	firstShotPassed bool         // Legacy epoch==0 fallback flag for SplitFirstFast
	seq             uint64
	nextWireFree    time.Time
	lastReleaseAt   time.Time
	waveAnchor      time.Time
	waveCycleIdx    int64
	waveCycleFuzz   float64
	inBurstLoss       bool
	renewalDropping   bool      // v1.3.12: Wall-clock bounded renewal chaos state
	renewalUntil      time.Time // v1.3.12: Next wall-clock state transition time
	whipInClean       bool      // v1.3.13: VelocityWhip clean snap/recovery phase
	whipPktIdx        int       // v1.3.13: Packet index inside current VelocityWhip stretch batch
	whipCleanUntil    time.Time // v1.3.13: End of current VelocityWhip clean window
	whipHoldReleaseAt time.Time // v1.3.13: Shared in-order burst release timestamp for PreserveOrder VelocityWhip
	fightGt130Ns      [16]int64 // v1.3.13: Ring buffer of recent >130B Upload combat packet timestamps (ns)
	fightGt130Head    int       // v1.3.13: Next write slot in fightGt130Ns
	fightBurstUntil   time.Time // v1.3.13: Active FightBurst end timestamp
	fightCoolUntil    time.Time // v1.3.13: Mandatory clean cooldown end timestamp after FightBurst
	rng               *rand.Rand
	wakeCh            chan struct{}
	stopCh            chan struct{}
	stopped           bool

	hasHeld         atomic.Bool
	fightBurstState atomic.Int32 // v1.3.13: 0=Walk, 1=Punch, 2=Cool (read lock-free by activePhaseTagLocked)
	pulseOnStartNs  atomic.Int64
	packetsPassed  atomic.Uint64
	packetsDropped atomic.Uint64
	bytesPassed    atomic.Uint64

	// Live traffic, X-Ray size histogram, top UDP port/server & real added-delay diagnostics
	udpSeenPkts  atomic.Uint64
	udpSeenBytes atomic.Uint64
	tcpSeenPkts  atomic.Uint64
	tcpSeenBytes atomic.Uint64
	udpSizeMicro atomic.Uint64 // <42B IP
	udpSizeSub52 atomic.Uint64 // 42..51B IP
	udpSizeSub60 atomic.Uint64 // 52..59B IP
	udpSizeTiny        atomic.Uint64      // <60B IP (sum of Micro+Sub52+Sub60)
	udpSizeSmall       atomic.Uint64      // 60..84B IP
	udpSizeMed         atomic.Uint64      // 85..130B IP
	udpSizeLarge       atomic.Uint64      // >130B IP
	udpExactSizes      [257]atomic.Uint64 // Privacy-safe exact UDP IP byte sizes (0..255B, index 256 = >=256B)
	udpExactSizesWin   [257]atomic.Uint64 // v1.3.10 Sensor #1: rolling 10s window exact byte sizes
	udpExactSizesQuiet [257]atomic.Uint64 // v1.3.10 Sensor #1: active match quiet/walking exact byte sizes
	udpExactSizesFight [257]atomic.Uint64 // v1.3.10 Sensor #1: active match gunfight/shooting exact byte sizes
	inMatch            atomic.Bool        // true when upload >= 25 pps (excludes lobby from Quiet/Fight split!)
	inGunfight         atomic.Bool        // true when active gunfight (>=62 pps or >=36% >=85B packets!)
	lastUdpRxNs        atomic.Int64       // v1.3.10 Sensor #3: timestamp of prior UDP packet for inter-packet gap
	gapHistMs          [121]atomic.Uint64 // v1.3.10 Sensor #3: 0..119ms + 120ms+ inter-packet gap buckets
	lastUdpOutNs       atomic.Int64       // v1.3.11 Sensor #4: post-shaping wire-output timestamp of prior emitted UDP packet
	outGapHistMs       [601]atomic.Uint64 // v1.3.12 Sensor #4: 0..599ms + 600ms+ post-shaping inter-emit gap buckets (<=1500ms)
	outMaxHoleMs       atomic.Int64       // v1.3.12 Sensor #4: max post-shaping inter-emit gap ms in current 10s window (<=1500ms)
	outClumpPkts       atomic.Uint64      // v1.3.11 Sensor #7: cumulative upload game UDP packets emitted <=4ms after prior emitted packet
	outClumpPktsWin    atomic.Uint64      // v1.3.11 Sensor #7: rolling 10s window clump packets
	droppedWin         atomic.Uint64      // v1.3.12 Sensor #9: rolling 10s window total drops on this pipe
	droppedLe130Win    atomic.Uint64      // v1.3.12 Sensor #10: rolling 10s window <=130B Upload movement drops
	droppedGt130Win    atomic.Uint64      // v1.3.12 Sensor #10: rolling 10s window >130B Upload action/gunfire drops
	dnBandWin          [4]atomic.Uint64   // v1.3.12 Sensor #9: rolling 10s Download 4-band counts (<56B, 56-84B, 85-255B, 256+B)
	stripTick          [30]atomic.Int64   // v1.3.12 Sensor #8: lock-free 3s x 100ms ring bucket tick id (nowMs/100)
	stripDrop          [30]atomic.Uint32  // v1.3.12 Sensor #8: drops in that 100ms bucket
	stripMaxGap        [30]atomic.Int32   // v1.3.12 Sensor #8: max post-shaping gap (ms) emitted in that 100ms bucket
	echoTracker        *pingEchoTracker   // v1.3.11/v1.3.12 Sensor #6/#11: lock-free Down->Up echo & server reaction tracker
	splitOooToggle     atomic.Uint64      // v1.3.10: alternates +0ms vs +SplitOooDelayMs for >=SplitHoldMinBytes

	portMu            sync.Mutex
	portCounts        map[uint16]uint64
	recentEndpoints   map[udpEndpointKey]uint64
	endpointAliases   map[udpEndpointKey]string // v1.3.12 Privacy lock: maps raw endpoints to "#1", "#2" inside Go!
	nextEndpointAlias int
	lastTopEndpoint   udpEndpointKey
	lastTopAlias      string
	lastTopPortTotal  uint64

	delaySumUs  atomic.Int64
	delayCount  atomic.Int64
	delayPeakUs atomic.Int64
}

func NewShaperPipe(isUpload bool, emit func([]byte)) *ShaperPipe {
	now := time.Now()
	p := &ShaperPipe{
		isUpload:          isUpload,
		emit:              emit,
		waveAnchor:        now,
		waveCycleIdx:      -1,
		waveCycleFuzz:     1.0,
		portCounts:        make(map[uint16]uint64, 16),
		recentEndpoints:   make(map[udpEndpointKey]uint64, 16),
		endpointAliases:   make(map[udpEndpointKey]string, 16),
		nextEndpointAlias: 1,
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

func (p *ShaperPipe) resetV1313Locked() {
	p.whipInClean = false
	p.whipPktIdx = 0
	p.whipCleanUntil = time.Time{}
	p.whipHoldReleaseAt = time.Time{}
	for i := range p.fightGt130Ns {
		p.fightGt130Ns[i] = 0
	}
	p.fightGt130Head = 0
	p.fightBurstUntil = time.Time{}
	p.fightCoolUntil = time.Time{}
	p.fightBurstState.Store(0)
}

func (p *ShaperPipe) ResetRenewal() {
	p.mu.Lock()
	p.renewalDropping = false
	p.renewalUntil = time.Time{}
	p.resetV1313Locked()
	p.mu.Unlock()
}

func (p *ShaperPipe) ResetDelayDiag() {
	p.delaySumUs.Store(0)
	p.delayCount.Store(0)
	p.delayPeakUs.Store(0)
}

func (p *ShaperPipe) ResetWireOutDiag() {
	p.lastUdpOutNs.Store(0)
	p.outMaxHoleMs.Store(0)
	p.outClumpPktsWin.Store(0)
	p.droppedWin.Store(0)
	p.droppedLe130Win.Store(0)
	p.droppedGt130Win.Store(0)
	for i := range p.dnBandWin {
		p.dnBandWin[i].Store(0)
	}
	for i := range p.outGapHistMs {
		p.outGapHistMs[i].Store(0)
	}
}

func (p *ShaperPipe) recordStripDrop(nowMs int64) {
	tick := nowMs / 100
	slot := int(tick % 30)
	if slot < 0 {
		slot += 30
	}
	if p.stripTick[slot].Load() != tick {
		p.stripTick[slot].Store(tick)
		p.stripDrop[slot].Store(0)
		p.stripMaxGap[slot].Store(0)
	}
	p.stripDrop[slot].Add(1)
}

func (p *ShaperPipe) recordStripEmit(nowMs int64, gapMs int64) {
	if gapMs < 0 {
		return
	}
	if gapMs > 1500 {
		gapMs = 1500
	}
	tick := nowMs / 100
	slot := int(tick % 30)
	if slot < 0 {
		slot += 30
	}
	if p.stripTick[slot].Load() != tick {
		p.stripTick[slot].Store(tick)
		p.stripDrop[slot].Store(0)
		p.stripMaxGap[slot].Store(0)
	}
	g32 := int32(gapMs)
	for {
		cur := p.stripMaxGap[slot].Load()
		if g32 <= cur || p.stripMaxGap[slot].CompareAndSwap(cur, g32) {
			break
		}
	}
}

// formatFightStrip3s builds a compact 30-bucket (3.0s x 100ms) Upload drop & gap strip
// plus exact longest consecutive 0-drop clean run (ms) in the last 3 seconds.
func (p *ShaperPipe) formatFightStrip3s(nowMs int64) (string, int) {
	curTick := nowMs / 100
	var sb strings.Builder
	curClean := 0
	maxClean := 0
	anyActivity := false
	for age := 29; age >= 0; age-- {
		t := curTick - int64(age)
		slot := int(t % 30)
		if slot < 0 {
			slot += 30
		}
		var dr uint32
		var mg int32
		active := p.stripTick[slot].Load() == t
		if active {
			dr = p.stripDrop[slot].Load()
			mg = p.stripMaxGap[slot].Load()
			if dr > 0 || mg > 0 {
				anyActivity = true
			}
		}
		if active && dr == 0 {
			curClean += 100
			if curClean > maxClean {
				maxClean = curClean
			}
		} else {
			curClean = 0
		}
		if age < 29 {
			sb.WriteByte(',')
		}
		if !active {
			sb.WriteByte('.')
		} else if mg >= 60 {
			fmt.Fprintf(&sb, "%d(%d)", dr, mg)
		} else {
			fmt.Fprintf(&sb, "%d", dr)
		}
	}
	if !anyActivity {
		return "", 0
	}
	return sb.String(), maxClean
}

func (p *ShaperPipe) recordDrop(pktLen int, now time.Time) {
	p.packetsDropped.Add(1)
	p.droppedWin.Add(1)
	if p.isUpload {
		if pktLen <= 130 {
			p.droppedLe130Win.Add(1)
		} else {
			p.droppedGt130Win.Add(1)
		}
		p.recordStripDrop(now.UnixMilli())
	}
}

func (p *ShaperPipe) formatDownSizeBands10s(reset bool) string {
	var c [4]uint64
	var tot uint64
	for i := 0; i < 4; i++ {
		if reset {
			c[i] = p.dnBandWin[i].Swap(0)
		} else {
			c[i] = p.dnBandWin[i].Load()
		}
		tot += c[i]
	}
	if tot == 0 {
		return ""
	}
	return fmt.Sprintf("%d/%d/%d/%d%%",
		(c[0]*100+tot/2)/tot,
		(c[1]*100+tot/2)/tot,
		(c[2]*100+tot/2)/tot,
		(c[3]*100+tot/2)/tot,
	)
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
// using a privacy-safe anonymous alias ("#1", "#2"...) so raw server IPs never cross control.sock!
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
		alias, ok := p.endpointAliases[bestEp]
		if !ok {
			alias = fmt.Sprintf("#%d", p.nextEndpointAlias)
			p.nextEndpointAlias++
			p.endpointAliases[bestEp] = alias
		}
		p.lastTopAlias = alias
		for k := range p.recentEndpoints {
			delete(p.recentEndpoints, k)
		}
	}
	return int(p.lastTopEndpoint.port), p.lastTopPortTotal, p.lastTopAlias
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

func (p *ShaperPipe) emitPacket(pkt []byte) {
	if isGameUdpPacket(pkt) {
		now := time.Now()
		outNs := now.UnixNano()
		prevOut := p.lastUdpOutNs.Swap(outNs)
		if prevOut > 0 && outNs >= prevOut {
			gapMs := (outNs - prevOut) / 1_000_000
			if gapMs <= 1500 {
				for {
					cur := p.outMaxHoleMs.Load()
					if gapMs <= cur || p.outMaxHoleMs.CompareAndSwap(cur, gapMs) {
						break
					}
				}
				b := gapMs
				if b > 600 {
					b = 600
				}
				p.outGapHistMs[b].Add(1)
				if p.isUpload {
					p.recordStripEmit(now.UnixMilli(), gapMs)
					if gapMs <= 4 {
						p.outClumpPkts.Add(1)
						p.outClumpPktsWin.Add(1)
					}
					if gapMs >= 75 && p.echoTracker != nil {
						// Record post-hole recovery emit so Download can measure server reaction [120..370ms] later.
						prevHole := p.echoTracker.lastHoleEmitNs.Load()
						if prevHole == 0 || outNs-prevHole >= 350_000_000 {
							if p.echoTracker.lastHoleEmitNs.CompareAndSwap(prevHole, outNs) {
								p.echoTracker.reactHoleEvents.Add(1)
							}
						}
					}
				}
			}
		}
		if p.isUpload && p.echoTracker != nil && len(pkt) == 50 {
			// Sparse 50B probe stamp for payload-free EchoRttMs.
			p.echoTracker.lastUp50Ns.Store(outNs)
		}
		if !p.isUpload && p.echoTracker != nil {
			if len(pkt) >= 32 && len(pkt) <= 128 {
				p.echoTracker.lastDownPacked.Store((uint64(outNs) << 8) | uint64(len(pkt)))
			}
			if len(pkt) == 50 {
				up50 := p.echoTracker.lastUp50Ns.Swap(0)
				if up50 > 0 && outNs > up50 {
					rttMs := (outNs - up50) / 1_000_000
					if rttMs >= 40 && rttMs <= 300 {
						p.echoTracker.echo50RttSumMs.Add(rttMs)
						p.echoTracker.echo50RttCount.Add(1)
					}
				}
			}
			holeNs := p.echoTracker.lastHoleEmitNs.Load()
			if holeNs > 0 && outNs > holeNs {
				dtMs := (outNs - holeNs) / 1_000_000
				if dtMs >= 120 && dtMs <= 370 {
					p.echoTracker.reactInWinPkts.Add(1)
				}
			}
		}
	}
	p.emit(pkt)
}

// FlushHeld releases packets held in Hold-and-Dump / Keep-Latest / Reverse-Flush / Split-Size Shield mode.
func (p *ShaperPipe) FlushHeld(keepLatest int, reverse bool, tailDelayMs int) {
	p.FlushHeldEpoch(keepLatest, reverse, tailDelayMs, 0)
}

// FlushHeldEpoch releases held packets belonging to pulse epochs <= maxEpoch (or all held packets when maxEpoch == 0),
// and advances flushedEpoch so late-entering packets from an already-ended ON pulse can NEVER be trapped across cycles!
func (p *ShaperPipe) FlushHeldEpoch(keepLatest int, reverse bool, tailDelayMs int, maxEpoch uint64) {
	p.mu.Lock()
	if maxEpoch > p.flushedEpoch {
		p.flushedEpoch = maxEpoch
	}
	p.firstShotPassed = false
	if len(p.heldPackets) == 0 {
		p.hasHeld.Store(false)
		p.mu.Unlock()
		return
	}

	var flushed []heldPacket
	if maxEpoch == 0 {
		flushed = p.heldPackets
		p.heldPackets = nil
	} else {
		var remaining []heldPacket
		for _, hp := range p.heldPackets {
			if hp.epoch == 0 || hp.epoch <= maxEpoch {
				flushed = append(flushed, hp)
			} else {
				remaining = append(remaining, hp)
			}
		}
		p.heldPackets = remaining
	}
	p.hasHeld.Store(len(p.heldPackets) > 0)
	if len(flushed) == 0 {
		p.mu.Unlock()
		return
	}

	if keepLatest > 0 && len(flushed) > keepLatest {
		nowDrop := time.Now()
		for _, hp := range flushed[:len(flushed)-keepLatest] {
			p.recordDrop(len(hp.data), nowDrop)
		}
		flushed = flushed[len(flushed)-keepLatest:]
	}

	if reverse && len(flushed) > 1 {
		for i, j := 0, len(flushed)-1; i < j; i, j = i+1, j-1 {
			flushed[i], flushed[j] = flushed[j], flushed[i]
		}
	}

	// Split-Tick Reverse-Flush: emit newest immediately outside lock; optionally schedule older packets onto next server tick!
	var immediate []heldPacket
	wakeHeap := false
	if reverse && tailDelayMs > 0 && len(flushed) > 1 {
		immediate = flushed[:1]
		nowTail := time.Now()
		tailRel := nowTail.Add(time.Duration(tailDelayMs) * time.Millisecond)
		for _, hp := range flushed[1:] {
			if len(p.heap) >= maxQueuedPackets {
				p.recordDrop(len(hp.data), nowTail)
				continue
			}
			p.seq++
			heap.Push(&p.heap, scheduledPacket{
				data:       hp.data,
				enqueuedAt: hp.enqueuedAt,
				releaseAt:  tailRel,
				seq:        p.seq,
				isDup:      hp.isDup,
			})
			wakeHeap = true
		}
	} else {
		immediate = flushed
	}
	p.mu.Unlock()

	for _, hp := range immediate {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(hp.data)))
		p.recordEmitDelay(hp.enqueuedAt)
		p.emitPacket(hp.data)
	}
	if wakeHeap {
		select {
		case p.wakeCh <- struct{}{}:
		default:
		}
	}
}

// FlushHeldOrphanEpoch releases any orphaned held packets from epochs <= maxEpoch using the flush flags
// saved by the phase that held them (so morph-phase switches never lose reverse/tail flags during a race!).
func (p *ShaperPipe) FlushHeldOrphanEpoch(maxEpoch uint64) {
	p.mu.Lock()
	keepLatest := p.heldKeepLatest
	reverse := p.heldReverse
	tailDelayMs := p.heldTailMs
	p.mu.Unlock()
	p.FlushHeldEpoch(keepLatest, reverse, tailDelayMs, maxEpoch)
}

// FlushNow releases all held and queued packets immediately and resets virtual wire timers
// so recovering back to NORMAL or switching presets feels instant with zero lingering backlog.
func (p *ShaperPipe) FlushNow() {
	p.FlushNowEpoch(0)
}

// FlushNowEpoch flushes held packets (epoch <= maxEpoch, or all if maxEpoch == 0) and queued heap packets,
// and advances flushedEpoch so an in-flight Submit from the previous preset can NEVER get permanently trapped!
func (p *ShaperPipe) FlushNowEpoch(maxEpoch uint64) {
	p.mu.Lock()
	if maxEpoch > p.flushedEpoch {
		p.flushedEpoch = maxEpoch
	}
	p.firstShotPassed = false
	p.nextWireFree = time.Time{}
	p.lastReleaseAt = time.Time{}
	p.waveAnchor = time.Now()
	p.waveCycleIdx = -1
	p.waveCycleFuzz = 1.0
	p.inBurstLoss = false
	p.renewalDropping = false
	p.renewalUntil = time.Time{}
	p.resetV1313Locked()

	var flushed []heldPacket
	if len(p.heldPackets) > 0 {
		if maxEpoch == 0 {
			flushed = append(flushed, p.heldPackets...)
			p.heldPackets = nil
		} else {
			var remaining []heldPacket
			for _, hp := range p.heldPackets {
				if hp.epoch == 0 || hp.epoch <= maxEpoch {
					flushed = append(flushed, hp)
				} else {
					remaining = append(remaining, hp)
				}
			}
			p.heldPackets = remaining
		}
	}
	p.hasHeld.Store(len(p.heldPackets) > 0)
	for len(p.heap) > 0 {
		item := heap.Pop(&p.heap).(scheduledPacket)
		flushed = append(flushed, heldPacket{data: item.data, enqueuedAt: item.enqueuedAt})
	}
	p.mu.Unlock()

	for _, hp := range flushed {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(len(hp.data)))
		p.emitPacket(hp.data)
	}
}

func (p *ShaperPipe) submitSplitOoo(pkt []byte, pktLen int, splitOooMs int, now time.Time) {
	if p.splitOooToggle.Add(1)%2 == 1 {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		p.delayCount.Add(1)
		p.emitPacket(pkt)
		return
	}
	dMs := splitOooMs
	if dMs > 60 {
		dMs = 60
	}
	pktCopy := make([]byte, pktLen)
	copy(pktCopy, pkt)
	p.mu.Lock()
	if len(p.heap) >= maxQueuedPackets {
		p.mu.Unlock()
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		p.delayCount.Add(1)
		p.emitPacket(pkt)
		return
	}
	p.seq++
	heap.Push(&p.heap, scheduledPacket{
		data:       pktCopy,
		enqueuedAt: now,
		releaseAt:  now.Add(time.Duration(dMs) * time.Millisecond),
		seq:        p.seq,
	})
	p.mu.Unlock()
	select {
	case p.wakeCh <- struct{}{}:
	default:
	}
}

// shouldForcePassHardMaxHole returns true when real post-shaping Upload silence has already reached
// cfg.HardMaxHoleMs, forcing the current packet through at +0ms so A15 frame hitches never glue into freezes.
func (p *ShaperPipe) shouldForcePassHardMaxHole(cfg Config, now time.Time) bool {
	if !p.isUpload || cfg.HardMaxHoleMs <= 0 {
		return false
	}
	lastOut := p.lastUdpOutNs.Load()
	if lastOut <= 0 {
		return false
	}
	gapMs := (now.UnixNano() - lastOut) / 1_000_000
	return gapMs >= int64(cfg.HardMaxHoleMs)
}

func (p *ShaperPipe) passImmediate(pkt []byte, pktLen int) {
	p.packetsPassed.Add(1)
	p.bytesPassed.Add(uint64(pktLen))
	p.delayCount.Add(1)
	p.emitPacket(pkt)
}

// recordFightTriggerPacket tracks >130B Upload combat burst arrivals in a fast 400ms ring window
// BEFORE the MaxPacketBytes fast-lane so >130B gunfire/reloads still fly out at +0ms / 0% loss
// while arming a bounded FightBurst displacement window with mandatory clean cooldown.
func (p *ShaperPipe) recordFightTriggerPacket(cfg Config, now time.Time) {
	nowNs := now.UnixNano()
	p.mu.Lock()
	p.fightGt130Ns[p.fightGt130Head] = nowNs
	p.fightGt130Head = (p.fightGt130Head + 1) % len(p.fightGt130Ns)

	if now.Before(p.fightBurstUntil) {
		p.fightBurstState.Store(1)
		p.mu.Unlock()
		return
	}
	if now.Before(p.fightCoolUntil) {
		p.fightBurstState.Store(2)
		p.mu.Unlock()
		return
	}

	const winNs = int64(400_000_000) // 400ms combat-spike window
	recent := 0
	for _, ts := range p.fightGt130Ns {
		if ts > 0 && nowNs-ts >= 0 && nowNs-ts <= winNs {
			recent++
		}
	}
	thresh := cfg.FightTriggerGt130
	if thresh < 2 {
		thresh = 4
	} else if thresh > 12 {
		thresh = 12
	}
	if recent >= thresh {
		onMs := cfg.FightBurstOnMs
		if onMs <= 0 {
			onMs = 190
		}
		if onMs < 80 {
			onMs = 80
		} else if onMs > 250 {
			onMs = 250
		}
		coolMs := cfg.FightCooldownMs
		if coolMs <= 0 {
			coolMs = 950
		}
		if coolMs < 350 {
			coolMs = 350
		} else if coolMs > 3000 {
			coolMs = 3000
		}
		// Light organic +/-12% variation so smoothers cannot lock onto a rigid cadence.
		onFuzzed := int(float64(onMs)*(0.88+p.rng.Float64()*0.24) + 0.5)
		if onFuzzed > 250 {
			onFuzzed = 250
		}
		if onFuzzed < 80 {
			onFuzzed = 80
		}
		coolFuzzed := int(float64(coolMs)*(0.85+p.rng.Float64()*0.30) + 0.5)
		if coolFuzzed < 350 {
			coolFuzzed = 350
		}
		p.fightBurstUntil = now.Add(time.Duration(onFuzzed) * time.Millisecond)
		p.fightCoolUntil = p.fightBurstUntil.Add(time.Duration(coolFuzzed) * time.Millisecond)
		p.fightBurstState.Store(1)
		for i := range p.fightGt130Ns {
			p.fightGt130Ns[i] = 0
		}
	} else {
		p.fightBurstState.Store(0)
	}
	p.mu.Unlock()
}

// submitFightBurst handles <=MaxPacketBytes Upload packets when FightBurstMode is active:
// 0% loss / +0ms while walking or cooling; heavy drop OR 0%-loss in-order hold-snap (when VelocityWhipMode=true) during the brief fight burst.
func (p *ShaperPipe) submitFightBurst(pkt []byte, pktLen int, cfg Config, now time.Time) {
	p.mu.Lock()
	if now.Before(p.fightBurstUntil) {
		p.fightBurstState.Store(1)
		if cfg.VelocityWhipMode {
			if len(p.heap) >= maxQueuedPackets {
				p.mu.Unlock()
				p.passImmediate(pkt, pktLen)
				return
			}
			releaseAt := p.fightBurstUntil
			if releaseAt.Before(now) {
				releaseAt = now
			}
			pktCopy := make([]byte, pktLen)
			copy(pktCopy, pkt)
			p.seq++
			heap.Push(&p.heap, scheduledPacket{
				data:       pktCopy,
				enqueuedAt: now,
				releaseAt:  releaseAt,
				seq:        p.seq,
			})
			p.mu.Unlock()
			select {
			case p.wakeCh <- struct{}{}:
			default:
			}
			return
		}
		p.mu.Unlock()
		if p.shouldForcePassHardMaxHole(cfg, now) {
			p.passImmediate(pkt, pktLen)
			return
		}
		p.recordDrop(pktLen, now)
		return
	}
	if now.Before(p.fightCoolUntil) {
		p.fightBurstState.Store(2)
	} else {
		p.fightBurstState.Store(0)
	}
	if cfg.VelocityWhipMode && len(p.heap) > 0 && len(p.heap) < maxQueuedPackets {
		pktCopy := make([]byte, pktLen)
		copy(pktCopy, pkt)
		p.seq++
		heap.Push(&p.heap, scheduledPacket{
			data:       pktCopy,
			enqueuedAt: now,
			releaseAt:  now,
			seq:        p.seq,
		})
		p.mu.Unlock()
		select {
		case p.wakeCh <- struct{}{}:
		default:
		}
		return
	}
	p.mu.Unlock()
	p.passImmediate(pkt, pktLen)
}

// submitVelocityWhip executes 0%-loss packet-count Strafe-Stretch & Whip-Snap on Upload movement packets.
// - When !cfg.PreserveOrder (OOO Jump-Snap): stretches N consecutive packets (+step..+N*step ms) so Team B lags behind
//   at half-speed, then packet N+1 fires IMMEDIATELY at +0ms (instant 1-frame jump off Team A's crosshair, 0% loss).
// - When cfg.PreserveOrder (In-Order Hold-Whip): queues N packets into p.heap for a single shared releaseAt so all N
//   SavedMove frames burst-dump in-order inside 1 server tick (0% loss, auto-flushed by drainLoop with zero trap risk).
func (p *ShaperPipe) submitVelocityWhip(pkt []byte, pktLen int, cfg Config, now time.Time) {
	stretchPkts := cfg.WhipStretchPkts
	if stretchPkts <= 0 {
		stretchPkts = 8
	}
	if stretchPkts < 3 {
		stretchPkts = 3
	} else if stretchPkts > 16 {
		stretchPkts = 16
	}
	stepMs := cfg.WhipStepMs
	if stepMs <= 0 {
		stepMs = 18
	}
	if stepMs < 5 {
		stepMs = 5
	} else if stepMs > 35 {
		stepMs = 35
	}
	cleanMs := cfg.WhipCleanMs
	if cleanMs <= 0 {
		cleanMs = 220
	}
	if cleanMs < 80 {
		cleanMs = 80
	} else if cleanMs > 500 {
		cleanMs = 500
	}
	maxCapMs := cfg.MaxAddedDelayMs
	if maxCapMs <= 0 {
		maxCapMs = 180
	} else if maxCapMs > 220 {
		maxCapMs = 220
	}

	p.mu.Lock()
	if p.whipInClean {
		if cfg.PreserveOrder && (len(p.heap) > 0 || (!p.whipHoldReleaseAt.IsZero() && now.Before(p.whipHoldReleaseAt))) {
			// Strictly preserve FIFO order: wait for the pending hold-whip batch to finish draining first!
			if len(p.heap) >= maxQueuedPackets {
				p.mu.Unlock()
				p.passImmediate(pkt, pktLen)
				return
			}
			releaseAt := p.whipHoldReleaseAt
			if releaseAt.Before(now) {
				releaseAt = now
			}
			pktCopy := make([]byte, pktLen)
			copy(pktCopy, pkt)
			p.seq++
			heap.Push(&p.heap, scheduledPacket{
				data:       pktCopy,
				enqueuedAt: now,
				releaseAt:  releaseAt,
				seq:        p.seq,
			})
			p.mu.Unlock()
			select {
			case p.wakeCh <- struct{}{}:
			default:
			}
			return
		}
		if now.Before(p.whipCleanUntil) {
			p.mu.Unlock()
			p.passImmediate(pkt, pktLen)
			return
		}
		p.whipInClean = false
		p.whipPktIdx = 0
		p.whipHoldReleaseAt = time.Time{}
	}

	p.whipPktIdx++
	idx := p.whipPktIdx
	cleanFuzzed := int(float64(cleanMs)*(0.85+p.rng.Float64()*0.30) + 0.5)
	if cleanFuzzed < 80 {
		cleanFuzzed = 80
	}

	var releaseAt time.Time
	if cfg.PreserveOrder {
		if idx == 1 || p.whipHoldReleaseAt.IsZero() {
			holdMs := stretchPkts * stepMs
			if holdMs > maxCapMs {
				holdMs = maxCapMs
			}
			holdFuzzed := int(float64(holdMs)*(0.88+p.rng.Float64()*0.24) + 0.5)
			if holdFuzzed > maxCapMs {
				holdFuzzed = maxCapMs
			}
			if holdFuzzed < 60 {
				holdFuzzed = 60
			}
			p.whipHoldReleaseAt = now.Add(time.Duration(holdFuzzed) * time.Millisecond)
		}
		releaseAt = p.whipHoldReleaseAt
		if releaseAt.Before(now) {
			releaseAt = now
		}
		if idx >= stretchPkts || !now.Before(p.whipHoldReleaseAt) {
			p.whipInClean = true
			p.whipCleanUntil = releaseAt.Add(time.Duration(cleanFuzzed) * time.Millisecond)
		}
	} else {
		dMs := idx * stepMs
		if dMs > maxCapMs {
			dMs = maxCapMs
		}
		dFuzzed := int(float64(dMs)*(0.92+p.rng.Float64()*0.16) + 0.5)
		if dFuzzed > maxCapMs {
			dFuzzed = maxCapMs
		}
		if dFuzzed < 5 {
			dFuzzed = 5
		}
		releaseAt = now.Add(time.Duration(dFuzzed) * time.Millisecond)
		if idx >= stretchPkts {
			p.whipInClean = true
			p.whipCleanUntil = now.Add(time.Duration(cleanFuzzed) * time.Millisecond)
		}
	}

	if (!releaseAt.After(now) && (!cfg.PreserveOrder || len(p.heap) == 0)) || len(p.heap) >= maxQueuedPackets {
		p.mu.Unlock()
		p.passImmediate(pkt, pktLen)
		return
	}

	pktCopy := make([]byte, pktLen)
	copy(pktCopy, pkt)
	p.seq++
	heap.Push(&p.heap, scheduledPacket{
		data:       pktCopy,
		enqueuedAt: now,
		releaseAt:  releaseAt,
		seq:        p.seq,
	})
	p.mu.Unlock()
	select {
	case p.wakeCh <- struct{}{}:
	default:
	}
}

func (p *ShaperPipe) Submit(pkt []byte, cfg Config, pulsePhaseOn bool) {
	p.SubmitWithEpoch(pkt, cfg, pulsePhaseOn, 0)
}

func (p *ShaperPipe) SubmitWithEpoch(pkt []byte, cfg Config, pulsePhaseOn bool, epoch uint64) {
	pktLen := len(pkt)
	if pktLen == 0 {
		return
	}

	// Zero-cost orphan safety net: if a pulse just ended (or impairment turned OFF) and any held packet
	// from an earlier epoch still sits in heldPackets, drain ONLY those earlier-epoch held packets safely
	// (never clobbering a newly active preset's heap or overriding the held phase's reverse/tail settings!).
	if p.hasHeld.Load() {
		if !cfg.Enabled && epoch > 0 {
			p.FlushHeldEpoch(0, false, 0, epoch)
		} else if !pulsePhaseOn && epoch > 1 {
			p.FlushHeldOrphanEpoch(epoch - 1)
		}
	}

	// Lightweight protocol, packet-size X-Ray & destination server/port telemetry.
	now := time.Now()
	udpEp, isUdpGame := parseGameUdpEndpoint(pkt)
	if isUdpGame {
		p.udpSeenPkts.Add(1)
		p.udpSeenBytes.Add(uint64(pktLen))
		switch {
		case pktLen < 60:
			p.udpSizeTiny.Add(1)
			if pktLen < 42 {
				p.udpSizeMicro.Add(1)
			} else if pktLen <= 51 {
				p.udpSizeSub52.Add(1)
			} else {
				p.udpSizeSub60.Add(1)
			}
		case pktLen <= 84:
			p.udpSizeSmall.Add(1)
		case pktLen <= 130:
			p.udpSizeMed.Add(1)
		default:
			p.udpSizeLarge.Add(1)
		}
		if !p.isUpload {
			// v1.3.12 Sensor #2: 10s Download size-band distribution (<56B / 56-84B / 85-255B / 256+B).
			switch {
			case pktLen < 56:
				p.dnBandWin[0].Add(1)
			case pktLen <= 84:
				p.dnBandWin[1].Add(1)
			case pktLen <= 255:
				p.dnBandWin[2].Add(1)
			default:
				p.dnBandWin[3].Add(1)
			}
		}
		szIdx := pktLen
		if szIdx > 255 {
			szIdx = 256
		}
		p.udpExactSizes[szIdx].Add(1)
		p.udpExactSizesWin[szIdx].Add(1)
		if p.isUpload {
			if p.inGunfight.Load() {
				p.udpExactSizesFight[szIdx].Add(1)
			} else if p.inMatch.Load() {
				p.udpExactSizesQuiet[szIdx].Add(1)
			}
		}
		// v1.3.10 Sensor #3: Lock-free inter-packet gap histogram (ignores >500ms lobby pauses).
		nowNs := now.UnixNano()
		prevNs := p.lastUdpRxNs.Swap(nowNs)
		if prevNs > 0 && nowNs >= prevNs {
			gapMs := (nowNs - prevNs) / 1_000_000
			if gapMs <= 500 {
				if gapMs > 120 {
					gapMs = 120
				}
				p.gapHistMs[gapMs].Add(1)
			}
		}
		// v1.3.11 Sensor #6: Lock-free Down->Up (<=8ms, +/-2B, 32..128B) ping-echo byte size spotter.
		// Download timestamp is stamped post-shaper inside emitPacket so AsymmetricMode Download shaping never skews game reaction time!
		if p.isUpload && p.echoTracker != nil && pktLen >= 32 && pktLen <= 128 {
			packed := p.echoTracker.lastDownPacked.Load()
			dnLen := int(packed & 0xff)
			if dnLen >= 32 {
				const mask56 = (uint64(1) << 56) - 1
				dnNs := packed >> 8
				now56 := uint64(nowNs) & mask56
				diffNs := (now56 - dnNs) & mask56
				if diffNs <= 8_000_000 && pktLen-dnLen >= -2 && pktLen-dnLen <= 2 {
					p.echoTracker.echoExactSizes[pktLen].Add(1)
				}
			}
		}
		if p.isUpload && udpEp.port > 0 {
			p.recordUdpEndpoint(udpEp)
		}
	} else if isTcpPacket(pkt) {
		p.tcpSeenPkts.Add(1)
		p.tcpSeenBytes.Add(uint64(pktLen))
	}

	isAsymDown := cfg.AsymmetricMode && !p.isUpload

	// Fast path: impairment disabled, wrong direction, idle asymmetric download, or non-layered Upload pulse in OFF gap
	// (unless v1.3.10 SplitOoo, v1.3.12 RenewalChaos, or v1.3.13 VelocityWhip/FightBurst is armed).
	hasSplitOoo := cfg.SplitHoldMinBytes > 0 && cfg.SplitOooDelayMs > 0 && !isAsymDown
	hasV1313Mode := !isAsymDown && (cfg.VelocityWhipMode || cfg.FightBurstMode)
	if !cfg.Enabled || !p.appliesToDirection(cfg) ||
		(isAsymDown && cfg.DownLatencyMs == 0 && cfg.DownJitterMs == 0 && cfg.DownLossPercent <= 0 && cfg.DownBandwidthKbps == 0) ||
		(!isAsymDown && !cfg.RenewalChaos && !hasV1313Mode && !pulsePhaseOn && !cfg.LayerPulseOnBase && !hasSplitOoo) {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		// Only record 0ms delay for relevant packets (never dilute UDP averages with untouched TCP!).
		if !cfg.Enabled || !cfg.UdpOnly || isUdpGame {
			p.delayCount.Add(1)
		}
		p.emitPacket(pkt)
		return
	}

	// Optional Game-Only (UDP) filter: keep TCP match heartbeats & DNS completely clean!
	// Fix v1.3.0: Do NOT increment delayCount for untouched TCP packets so UDP Added Ping Avg stays accurate!
	if cfg.UdpOnly && !isUdpGame {
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		p.emitPacket(pkt)
		return
	}

	if isAsymDown {
		// v1.3.11 Asymmetric Download size filter: isolate Download shaping (e.g. 32..55B ACKs)
		// while fast-passing >DownMaxPacketBytes (e.g. 75B pings & 256+B enemy snapshots) at +0ms!
		if (cfg.DownMinPacketBytes > 0 && pktLen < cfg.DownMinPacketBytes) ||
			(cfg.DownMaxPacketBytes > 0 && pktLen > cfg.DownMaxPacketBytes) {
			p.passImmediate(pkt, pktLen)
			return
		}
	} else {
		// v1.3.13 FightBurst trigger: observe >130B Upload combat bursts BEFORE MaxPacketBytes fast-lane
		// so >130B gunfire/reloads still leave at +0ms / 0% loss while arming the fight displacement burst!
		if cfg.FightBurstMode && pktLen > 130 {
			p.recordFightTriggerPacket(cfg, now)
		}

		// Optional Smart Packet-Size Filter: pass tiny ping/ACKs (<MinPacketBytes) or big bursts (>MaxPacketBytes) at +0ms!
		if (cfg.MinPacketBytes > 0 && pktLen < cfg.MinPacketBytes) ||
			(cfg.MaxPacketBytes > 0 && pktLen > cfg.MaxPacketBytes) {
			p.passImmediate(pkt, pktLen)
			return
		}

		// v1.3.11 Upload Mid-Band Ping-Echo Fast-Lane: pass [BypassMinBytes..BypassMaxBytes] (e.g. 73..77B ping echoes) at +0ms!
		if cfg.BypassMinBytes > 0 && cfg.BypassMaxBytes >= cfg.BypassMinBytes &&
			pktLen >= cfg.BypassMinBytes && pktLen <= cfg.BypassMaxBytes {
			p.passImmediate(pkt, pktLen)
			return
		}

		// v1.3.13 Engine Weapon #1: Clean-Walk -> Gunfight-Triggered Displacement Burst (0% walk, heavy fight punch, hard cooldown).
		if cfg.FightBurstMode {
			p.submitFightBurst(pkt, pktLen, cfg, now)
			return
		}

		// v1.3.13 Engine Weapon #2: 0%-Loss Packet-Count Velocity-Stretch & Whip-Snap.
		if cfg.VelocityWhipMode {
			p.submitVelocityWhip(pkt, pktLen, cfg, now)
			return
		}

		// v1.3.10 Always-On Zero-Hold Split OOO Micro-Swap for >= SplitHoldMinBytes (e.g. 85-130B scoped-in shooting):
		// Runs continuously (both ON and OFF) with 0% drop and zero 135ms hold jail so scoped-in fights NEVER hit a clean OFF gap,
		// while < SplitHoldMinBytes (42-84B movement) follows normal pulse ON/OFF rules below.
		if hasSplitOoo && pktLen >= cfg.SplitHoldMinBytes {
			p.submitSplitOoo(pkt, pktLen, cfg.SplitOooDelayMs, now)
			return
		}
		if !cfg.RenewalChaos && !pulsePhaseOn && !cfg.LayerPulseOnBase {
			p.passImmediate(pkt, pktLen)
			return
		}

		// Stage 1A: Hold-and-Dump / Keep-Latest / Reverse-Flush Stall (only active during pulsePhaseOn).
		if cfg.BufferStall && pulsePhaseOn {
			p.mu.Lock()
			// Epoch guard (v1.3.8): if this pulse ALREADY ended & flushed, NEVER trap this packet!
			if epoch > 0 && epoch <= p.flushedEpoch {
				p.mu.Unlock()
				if !cfg.LayerPulseOnBase {
					p.passImmediate(pkt, pktLen)
					return
				}
				pulsePhaseOn = false
			} else {
				if len(p.heldPackets) >= maxQueuedPackets {
					p.mu.Unlock()
					p.recordDrop(pktLen, now)
					return
				}
				pktCopy := make([]byte, pktLen)
				copy(pktCopy, pkt)
				p.heldKeepLatest = cfg.StallKeepLatest
				p.heldReverse = cfg.FlushReverse
				p.heldTailMs = cfg.FlushTailDelayMs
				p.heldPackets = append(p.heldPackets, heldPacket{data: pktCopy, enqueuedAt: now, epoch: epoch})
				p.hasHeld.Store(true)
				p.mu.Unlock()
				return
			}
		}

		// Stage 1B: Silent Blackout OR Split-Size Shield (only active during pulsePhaseOn).
		if cfg.Blackout && pulsePhaseOn {
			if cfg.SplitHoldMinBytes > 0 && cfg.PulseOnMs > 0 && cfg.PulseOffMs > 0 && pktLen >= cfg.SplitHoldMinBytes {
				p.mu.Lock()
				// Epoch guard (v1.3.8): if ON pulse ALREADY ended & flushed, pass immediately at +0ms (kills +265ms trap bug!).
				if epoch > 0 && epoch <= p.flushedEpoch {
					p.mu.Unlock()
					p.passImmediate(pkt, pktLen)
					return
				}
				// v1.3.8 First-Shot Fast-Pass: let the trigger-pull 85-130B bullet fly immediately at +0ms!
				if cfg.SplitFirstFast && ((epoch > 0 && p.firstShotEpoch != epoch) || (epoch == 0 && !p.firstShotPassed)) {
					p.firstShotEpoch = epoch
					p.firstShotPassed = true
					p.mu.Unlock()
					p.passImmediate(pkt, pktLen)
					return
				}
				if len(p.heldPackets) >= maxQueuedPackets {
					p.mu.Unlock()
					p.recordDrop(pktLen, now)
					return
				}
				pktCopy := make([]byte, pktLen)
				copy(pktCopy, pkt)
				p.heldKeepLatest = 0
				p.heldReverse = cfg.FlushReverse
				p.heldTailMs = cfg.FlushTailDelayMs
				p.heldPackets = append(p.heldPackets, heldPacket{data: pktCopy, enqueuedAt: now, epoch: epoch})
				p.hasHeld.Store(true)
				p.mu.Unlock()
				return
			}
			if p.shouldForcePassHardMaxHole(cfg, now) {
				p.passImmediate(pkt, pktLen)
				return
			}
			p.recordDrop(pktLen, now)
			return
		}

		// Split-Size Shield OFF-gap protection: during OFF gaps with LayerPulseOnBase,
		// NEVER drop >= SplitHoldMinBytes shooting packets (0% loss on 85-130B even in layered gaps!).
		if !pulsePhaseOn && cfg.Blackout && cfg.SplitHoldMinBytes > 0 && pktLen >= cfg.SplitHoldMinBytes {
			p.passImmediate(pkt, pktLen)
			return
		}
	}

	// Resolve effective parameters for this pipe (symmetric vs independent asymmetric).
	latMs, jitMs, lossPct, burstCorr, bwKbps := p.effectiveParams(cfg)

	p.mu.Lock()

	// Stage 1C (v1.3.12): Bounded Millisecond Renewal Chaos (FPS-independent wall-clock aperiodic ON/OFF).
	// Hard-bounded burst [burstMin..burstMax <= 150ms] kills Gilbert-Elliott 200-486ms aim-lag stalls,
	// while bounded clean [cleanMin..cleanMax] kills 385-440ms open gaps and 1-2s droughts with ZERO periodic rhythm!
	if !isAsymDown && cfg.RenewalChaos {
		if p.renewalUntil.IsZero() || !now.Before(p.renewalUntil) {
			if p.renewalUntil.IsZero() {
				// Start on a clean window so enabling or morphing into Renewal never glues onto an immediately prior drop.
				p.renewalDropping = false
			} else {
				p.renewalDropping = !p.renewalDropping
			}
			var minMs, maxMs int64
			if p.renewalDropping {
				minMs = cfg.RenewalBurstMinMs
				maxMs = cfg.RenewalBurstMaxMs
				if minMs <= 0 {
					minMs = 68
				}
				if maxMs < minMs {
					maxMs = minMs
				}
				if maxMs > 150 {
					maxMs = 150
				}
			} else {
				minMs = cfg.RenewalCleanMinMs
				maxMs = cfg.RenewalCleanMaxMs
				if minMs <= 0 {
					minMs = 155
				}
				if maxMs < minMs {
					maxMs = minMs
				}
			}
			durMs := minMs
			if maxMs > minMs {
				durMs += p.rng.Int63n(maxMs - minMs + 1)
			}
			p.renewalUntil = now.Add(time.Duration(durMs) * time.Millisecond)
		}
		if p.renewalDropping {
			p.mu.Unlock()
			if p.shouldForcePassHardMaxHole(cfg, now) {
				p.passImmediate(pkt, pktLen)
				return
			}
			p.recordDrop(pktLen, now)
			return
		}
	}

	// Stage 2: Packet Loss (independent or Gilbert-Elliott burst model).
	if p.shouldDropLocked(lossPct, burstCorr) {
		p.mu.Unlock()
		if p.shouldForcePassHardMaxHole(cfg, now) {
			p.passImmediate(pkt, pktLen)
			return
		}
		p.recordDrop(pktLen, now)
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
				p.recordDrop(pktLen, now)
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
	if !isAsymDown && cfg.WavePeriodMs > 0 && cfg.WavePeakMs > 0 {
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

	// v1.3.4 Fast-Lane Fix: If the original packet has +0ms delay AND out-of-order is allowed (or heap is empty),
	// emit the original packet immediately at true +0ms without waiting for drainLoop goroutine scheduling!
	if !releaseAt.After(now) && (!cfg.PreserveOrder || len(p.heap) == 0) {
		wakeDup := false
		if shouldDup && len(p.heap) < maxQueuedPackets {
			dupCopy := make([]byte, pktLen)
			copy(dupCopy, pkt)
			var dupOffset time.Duration
			if !cfg.PreserveOrder {
				dupOffset = time.Duration(18+p.rng.Intn(19)) * time.Millisecond
			} else {
				dupOffset = time.Duration(3+p.rng.Intn(13)) * time.Millisecond
			}
			dupRelease := now.Add(dupOffset)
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
			wakeDup = true
		}
		p.mu.Unlock()
		p.packetsPassed.Add(1)
		p.bytesPassed.Add(uint64(pktLen))
		p.delayCount.Add(1)
		p.emitPacket(pkt)
		if wakeDup {
			select {
			case p.wakeCh <- struct{}{}:
			default:
			}
		}
		return
	}

	if len(p.heap) >= maxQueuedPackets {
		p.mu.Unlock()
		p.recordDrop(pktLen, now)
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
			p.emitPacket(hp.data)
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
// Double-Tap asymmetric stutter pulses, 2-Gear Combat-Surge adaptation, bug-free 3-Phase Morph,
// and live throughput + latency telemetry.
type ImpairmentController struct {
	mu                 sync.RWMutex
	baseCfg            Config
	cfg                Config
	recoverTimer       *time.Timer
	recoverDeadline    time.Time
	totalRecoverMs     int64
	pulseTimer         *time.Timer
	pulsePhaseOn       bool
	pulseStep          int // 0..1 (standard) or 0..3 (Double-Tap: ON1 -> Glimpse -> ON2 -> Gap)
	pulseGen           uint64
	pulseEpoch         uint64 // Monotonically incremented on every pulse/preset transition to guarantee zero trapped packets!
	lastPulseOnEndedAt time.Time
	morphTimer         *time.Timer
	morphPhase         int
	combatTimer        *time.Timer
	combatGear         int // 0 = off, 1 = Gear 1 (Stealth Cruise), 2 = Gear 2 (COMBAT SURGE)
	combatSurgeUntil   time.Time
	combatSurgeStart   time.Time
	combatRestUntil    time.Time
	combatSoftCapCool  bool
	pulseRng           *rand.Rand
	timerGen           uint64
	onStateChange      func()

	// 100ms x 3 (300ms) self-calibrating combat traffic detector (protected by combatMu, NEVER nested with mu/rateMu)
	combatMu       sync.Mutex
	cWinIdx        int
	cWinFilled     int
	cSampleTicks   int
	cWinUp         [3]uint64
	cWinUpMed      [3]uint64
	cWinUpLarge    [3]uint64
	cWinDownBytes  [3]uint64
	cLastUp        uint64
	cLastUpMed     uint64
	cLastUpLarge   uint64
	cLastDownBytes uint64
	cBaseUpPps     float64
	cBaseDownBps   float64
	cBaseSeeded    bool

	echoTracker pingEchoTracker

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
	topUpByteSizes    string
	topDownByteSizes  string
	topUpBytesQuiet   string
	topUpBytesFight   string
	topUpBytes10s     string
	recent5sFight     string
	upGapP50Ms        int
	upGapP95Ms        int
	downGapP50Ms      int
	downGapP95Ms      int
	outUpGapP50Ms     int
	outUpGapP95Ms     int
	outUpMaxHoleMs    int
	outUpClumpPerSec  float64
	topDownBytes10s   string
	topEchoBytes      string
	downDropPerSec    float64
	outDownGapP95Ms   int
	outDownMaxHoleMs  int
	downSizeBands10s  string
	upDropMovPerSec   float64
	upDropActPerSec   float64
	echoRttMs         int
	srvReactDeltaPct  int
	hasCompletedWin   bool
	lastWinResetAt    time.Time
	lastMedSeen       uint64
	lastLargeSeen     uint64

	// Real 30s/60s rolling upload loss tracker + 5s fight replay ring (1-second buckets, zero hot-path lock overhead)
	ringSec           [60]int64
	ringUdpSeen       [60]uint64
	ringUdpDrop       [60]uint64
	ringSub52         [60]uint64
	ringMid84         [60]uint64
	ringShoot130      [60]uint64
	ringLarge         [60]uint64
	ringDownSeen      [60]uint64
	ringClump         [60]uint64
	ringLastUdpSeen   uint64
	ringLastUdpDrop   uint64
	ringLastSub52     uint64
	ringLastMid84     uint64
	ringLastShoot130  uint64
	ringLastLarge     uint64
	ringLastDownSeen  uint64
	ringLastClump     uint64
	rollingLoss30s    float64
	rollingLoss60s    float64
	autoGuardHeatCool bool
	autoGuardCooling  atomic.Bool

	// v1.3.5 Server-Tick-Adaptive scaling (100..125% for slow 27-35/s EU servers) & Go CPU scheduler lag watchdog
	downPpsEma     float64
	downEmaSeeded  bool
	serverScalePct atomic.Int32
	schedLagPeakUs atomic.Int64
	schedLagPeakMs int
	schedStopCh    chan struct{}
	schedStopOnce  sync.Once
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
		pulsePhaseOn:   true,
		pulseEpoch:     1,
		pulseRng:       rand.New(rand.NewSource(now.UnixNano() ^ 0x7f4a7c15)),
		onStateChange:  onStateChange,
		lastSampleAt:   now,
		lastDiagAt:     now,
		lastWinResetAt: now,
		schedStopCh:    make(chan struct{}),
	}
	c.serverScalePct.Store(100)
	c.Upload = NewShaperPipe(true, emitUp)
	c.Download = NewShaperPipe(false, emitDown)
	c.Upload.echoTracker = &c.echoTracker
	c.Download.echoTracker = &c.echoTracker
	go c.schedWatchdogLoop()
	return c
}

// schedWatchdogLoop sleeps 100ms at a time (<0.01% CPU) and records the worst scheduling wakeup delay.
// Uses time.Now().Sub(expected) so goroutine scheduling stalls AFTER timer fire are actually captured!
func (c *ImpairmentController) schedWatchdogLoop() {
	const interval = 100 * time.Millisecond
	timer := time.NewTimer(interval)
	defer timer.Stop()
	expected := time.Now().Add(interval)
	for {
		select {
		case <-timer.C:
			now := time.Now()
			lagUs := now.Sub(expected).Microseconds()
			if lagUs > 0 {
				for {
					cur := c.schedLagPeakUs.Load()
					if lagUs <= cur || c.schedLagPeakUs.CompareAndSwap(cur, lagUs) {
						break
					}
				}
			}
			expected = now.Add(interval)
			timer.Reset(interval)
		case <-c.schedStopCh:
			return
		}
	}
}

func (c *ImpairmentController) resetDelayWindow() {
	c.Upload.ResetDelayDiag()
	c.Download.ResetDelayDiag()
	c.Upload.ResetWireOutDiag()
	c.Download.ResetWireOutDiag()
	c.echoTracker.lastUp50Ns.Store(0)
	c.echoTracker.echo50RttSumMs.Store(0)
	c.echoTracker.echo50RttCount.Store(0)
	c.echoTracker.lastHoleEmitNs.Store(0)
	c.echoTracker.reactInWinPkts.Store(0)
	c.echoTracker.reactHoleEvents.Store(0)
	c.rateMu.Lock()
	c.addedDelayAvgMs = 0
	c.addedDelayPeakMs = 0
	c.outUpGapP50Ms = 0
	c.outUpGapP95Ms = 0
	c.outUpMaxHoleMs = 0
	c.outUpClumpPerSec = 0
	c.topDownBytes10s = ""
	c.downDropPerSec = 0
	c.outDownGapP95Ms = 0
	c.outDownMaxHoleMs = 0
	c.downSizeBands10s = ""
	c.upDropMovPerSec = 0
	c.upDropActPerSec = 0
	c.echoRttMs = 0
	c.srvReactDeltaPct = 0
	c.hasCompletedWin = false
	c.lastWinResetAt = time.Now()
	c.rateMu.Unlock()
}

func (c *ImpairmentController) resetCombatDetector() {
	c.combatMu.Lock()
	c.cWinIdx = 0
	c.cWinFilled = 0
	c.cSampleTicks = 0
	c.cWinUp = [3]uint64{}
	c.cWinUpMed = [3]uint64{}
	c.cWinUpLarge = [3]uint64{}
	c.cWinDownBytes = [3]uint64{}
	c.cLastUp = c.Upload.udpSeenPkts.Load()
	c.cLastUpMed = c.Upload.udpSizeMed.Load()
	c.cLastUpLarge = c.Upload.udpSizeLarge.Load()
	c.cLastDownBytes = c.Download.udpSeenBytes.Load()
	c.cBaseUpPps = 0
	c.cBaseDownBps = 0
	c.cBaseSeeded = false
	c.combatMu.Unlock()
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

// formatTopFromHistogram builds a privacy-safe exact UDP IP byte-size fingerprint (e.g. "45B:48% 81B:4% 93B:3%").
// Contains ZERO IPs, ZERO ports, and ZERO payloads — pure byte counts only.
func formatTopFromHistogram(hist *[257]atomic.Uint64, maxItems int, reset bool) string {
	var counts [257]uint64
	var total uint64
	for i := 0; i < 257; i++ {
		var c uint64
		if reset {
			c = hist[i].Swap(0)
		} else {
			c = hist[i].Load()
		}
		counts[i] = c
		total += c
	}
	if total == 0 || maxItems <= 0 {
		return ""
	}
	var sb strings.Builder
	for k := 0; k < maxItems; k++ {
		bestIdx := -1
		var bestCnt uint64
		for i := 0; i < 257; i++ {
			if counts[i] > bestCnt {
				bestCnt = counts[i]
				bestIdx = i
			}
		}
		if bestIdx < 0 || bestCnt == 0 {
			break
		}
		pct := (bestCnt*100 + total/2) / total
		if pct == 0 && k > 0 {
			break
		}
		if sb.Len() > 0 {
			sb.WriteByte(' ')
		}
		if bestIdx == 256 {
			fmt.Fprintf(&sb, "256+B:%d%%", pct)
		} else {
			fmt.Fprintf(&sb, "%dB:%d%%", bestIdx, pct)
		}
		counts[bestIdx] = 0
	}
	return sb.String()
}

func (p *ShaperPipe) formatTopExactSizes(maxItems int) string {
	return formatTopFromHistogram(&p.udpExactSizes, maxItems, false)
}

func (p *ShaperPipe) formatTopQuietSizes(maxItems int) string {
	return formatTopFromHistogram(&p.udpExactSizesQuiet, maxItems, false)
}

func (p *ShaperPipe) formatTopFightSizes(maxItems int) string {
	return formatTopFromHistogram(&p.udpExactSizesFight, maxItems, false)
}

func (p *ShaperPipe) formatTopWinSizes(maxItems int, reset bool) string {
	return formatTopFromHistogram(&p.udpExactSizesWin, maxItems, reset)
}

// consumeGapPercentiles computes privacy-safe p50 (median) and p95 (peak burst) inter-packet ms gaps.
func (p *ShaperPipe) consumeGapPercentiles(reset bool) (int, int, uint64) {
	var counts [121]uint64
	var total uint64
	for i := 0; i < 121; i++ {
		var c uint64
		if reset {
			c = p.gapHistMs[i].Swap(0)
		} else {
			c = p.gapHistMs[i].Load()
		}
		counts[i] = c
		total += c
	}
	if total == 0 {
		return 0, 0, 0
	}
	target50 := (total + 1) / 2
	target95 := (total*95 + 99) / 100
	var acc uint64
	p50, p95 := -1, -1
	for i := 0; i < 121; i++ {
		acc += counts[i]
		if p50 < 0 && acc >= target50 {
			p50 = i
		}
		if p95 < 0 && acc >= target95 {
			p95 = i
			break
		}
	}
	if p50 < 0 {
		p50 = 0
	}
	if p95 < 0 {
		p95 = p50
	}
	return p50, p95, total
}

// consumeOutGapPercentiles computes privacy-safe post-shaping wire-output p50, p95 (0..600ms), and longest silence hole ms (<=1500ms).
func (p *ShaperPipe) consumeOutGapPercentiles(reset bool) (p50 int, p95 int, maxHole int, n uint64) {
	var counts [601]uint64
	var total uint64
	for i := 0; i < 601; i++ {
		var c uint64
		if reset {
			c = p.outGapHistMs[i].Swap(0)
		} else {
			c = p.outGapHistMs[i].Load()
		}
		counts[i] = c
		total += c
	}
	var mh int64
	if reset {
		mh = p.outMaxHoleMs.Swap(0)
	} else {
		mh = p.outMaxHoleMs.Load()
	}
	if total == 0 {
		return 0, 0, int(mh), 0
	}
	target50 := (total + 1) / 2
	target95 := (total*95 + 99) / 100
	var acc uint64
	p50, p95 = -1, -1
	for i := 0; i < 601; i++ {
		acc += counts[i]
		if p50 < 0 && acc >= target50 {
			p50 = i
		}
		if p95 < 0 && acc >= target95 {
			p95 = i
			break
		}
	}
	if p50 < 0 {
		p50 = 0
	}
	if p95 < 0 {
		p95 = p50
	}
	return p50, p95, int(mh), total
}

// nextPulseOnDurLocked uses ASYMMETRIC wild-top jitter (v1.3.3+) by default, OR true original v1.3.0
// SYMMETRIC +/-jitterMs when cfg.SymmetricOnJitter is true (exact 1-to-1 Pack v8 #7 math: 75+/-30 = 45..105ms!).
func (c *ImpairmentController) nextPulseOnDurLocked(baseMs, jitterMs int64) time.Duration {
	if c.cfg.SymmetricOnJitter {
		return c.nextPulseDurLocked(baseMs, jitterMs)
	}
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

// nextGlimpseDurLocked generates the short glimpse between Double-Tap ON #1 and ON #2 (+/-20%, min 25ms).
func (c *ImpairmentController) nextGlimpseDurLocked(baseMs int64) time.Duration {
	if baseMs <= 25 {
		return 25 * time.Millisecond
	}
	jit := baseMs / 5
	if jit < 4 {
		jit = 4
	}
	return c.nextPulseDurLocked(baseMs, jit)
}

// combatGearConfig returns Gear 1 (Stealth ~15% Cruise, never 0% naked!) or Gear 2 (Full Double-Tap Surge!).
func combatGearConfig(base Config, gear int) Config {
	eff := base
	eff.CombatSurgeMode = true
	eff.MorphMode = false
	eff.AutoGuardMaxLoss60s = 0
	eff.AutoGuardResumeLoss60s = 0
	if gear == 2 {
		// Gear 2 (COMBAT SURGE): full preset Double-Tap / wild punches!
		return eff
	}
	// Gear 1 (STEALTH CRUISE): light spaced punches (~14-16% loss, +0ms ping, keeps 60s server loss low!)
	cruiseOn := base.CruiseOnMs
	if cruiseOn <= 0 {
		cruiseOn = 72
	}
	cruiseOff := base.CruiseOffMs
	if cruiseOff <= 0 {
		cruiseOff = 430
	}
	eff.Blackout = true
	eff.BufferStall = false
	eff.FlushReverse = false
	eff.FlushTailDelayMs = 0
	eff.SplitHoldMinBytes = 0
	eff.SplitFirstFast = false
	eff.StallKeepLatest = 0
	eff.PulseOnMs = cruiseOn
	eff.PulseOffMs = cruiseOff
	eff.PulseJitterMs = 22
	eff.DoubleTapOn2Ms = 0
	eff.DoubleTapGapMs = 0
	eff.LayerPulseOnBase = false
	eff.LatencyMs = 0
	eff.JitterMs = 0
	eff.BimodalJitter = false
	eff.MaxAddedDelayMs = 0
	eff.LossPercent = 0
	eff.BurstCorrelation = 0
	eff.DupPercent = 0
	eff.WavePeriodMs = 0
	eff.WavePeakMs = 0
	return eff
}

// morphPhaseConfig builds one of 3 sharp, bug-free continuous low-MS anti-adaptation regimes (v1.3.8).
// Supports 8 styles:
//   - "anti_fade_morph": v1.3.8 3-Signature Anti-Fade Morph (Fast-First Split Shield <-> Strict +0ms/0ms Zero-Jitter Reset <-> Fast-First Split Double-Tap)
//   - "anti_fade_pulse": v1.3.8 Varying-Density Anti-Fade Morph (Heavy Split ~30% <-> Light Sharp Breaker ~19% <-> Strict +0ms Wild ~30%)
//   - "split_morph": Split-Size Shield Morph (honors SplitFirstFast & explicit FlushTailDelayMs including 0ms!)
//   - "pure0ms_fixed": Fixed Heavy Pure-0ms Morph (strict +0ms, zero weak M3, zero 330ms gap, zero Auto-Boost!)
//   - "pure0ms_max": v1.3.6 High-Power Pure-0ms Morph
//   - "pure0ms": v1.3.5 Pure-0ms Morph control
//   - "hybrid": Evolved Pack v14 #4
//   - "classic": Untouched Pack v14 #4 control benchmark
func isBufferTrapStyle(style string) bool {
	return style == "buffer_trap_hybrid" || style == "buffer_trap_clump"
}

func morphPhaseConfig(base Config, phase int) Config {
	eff := base
	eff.MorphMode = true
	eff.CombatSurgeMode = false
	eff.AutoGuardMaxLoss60s = 0
	eff.AutoGuardResumeLoss60s = 0
	eff.LatencyMs = 0
	eff.WavePeriodMs = 0
	eff.WavePeakMs = 0
	eff.UpBandwidthKbps = 0
	if !base.AsymmetricMode {
		eff.DownBandwidthKbps = 0
	}
	eff.PreserveOrder = false
	eff.StallKeepLatest = 0
	// v1.3.12 Fix: preserve AsymmetricMode + Download BiDir shaping (32-55B) across all Morph phases!
	eff.AsymmetricMode = base.AsymmetricMode
	eff.BufferStall = false
	eff.FlushReverse = false
	eff.FlushTailDelayMs = 0
	eff.SplitHoldMinBytes = 0
	eff.SplitFirstFast = false
	eff.SplitOooDelayMs = 0
	eff.RenewalChaos = false
	eff.Blackout = true
	eff.LossPercent = 0
	eff.BurstCorrelation = 0
	eff.DupPercent = 0

	style := base.MorphStyle
	if style == "" {
		style = "hybrid"
	}

	switch style {
	case "bidir_drift":
		// v1.3.12 Fixed Morph + BiDir (ALL-UDP Upload rotates 6-10s across 3 genuinely different weapons
		// while preserving strict 32-55B Asymmetric Download shaping on ALL 3 phases, ZERO 0% naked windows!):
		//   Phase 0 (M1-Renew): Bounded Renewal Chaos 70-130ms burst / 155-275ms clean (~31.7%, +0ms Up)
		//   Phase 1 (M2-DblTap): Pack v32 safe-glimpse Double-Tap 78/54/82/345 +/-20ms (~28.6%, +0ms Up, 54ms > A15 Gap U95!)
		//   Phase 2 (M3-Saw): Light Sawtooth Velocity-Warp (280ms/28ms OOO) + 82/195 +/-24ms (~29.6%, ~+13ms avg Up)
		eff.SymmetricOnJitter = true
		eff.BimodalJitter = base.BimodalJitter
		eff.SpikeProbPercent = base.SpikeProbPercent
		eff.JitterMs = 0
		eff.LatencyMs = 0
		eff.MaxAddedDelayMs = 0
		eff.PreserveOrder = false
		switch phase % 3 {
		case 0:
			// M1-Renew: Bounded Millisecond Renewal Chaos (+0ms Up)
			eff.Blackout = false
			eff.RenewalChaos = true
			eff.RenewalBurstMinMs = base.RenewalBurstMinMs
			eff.RenewalBurstMaxMs = base.RenewalBurstMaxMs
			eff.RenewalCleanMinMs = base.RenewalCleanMinMs
			eff.RenewalCleanMaxMs = base.RenewalCleanMaxMs
			if eff.RenewalBurstMinMs <= 0 {
				eff.RenewalBurstMinMs = 70
			}
			if eff.RenewalBurstMaxMs <= 0 {
				eff.RenewalBurstMaxMs = 130
			}
			if eff.RenewalCleanMinMs <= 0 {
				eff.RenewalCleanMinMs = 155
			}
			if eff.RenewalCleanMaxMs <= 0 {
				eff.RenewalCleanMaxMs = 275
			}
			eff.PulseOnMs = 0
			eff.PulseOffMs = 0
			eff.PulseJitterMs = 0
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.LayerPulseOnBase = false
		case 1:
			// M2-DblTap: Safe-Glimpse Double-Tap (+0ms Up, 54ms glimpse avoids A15 45-51ms Gap U95 gluing!)
			eff.Blackout = true
			eff.RenewalChaos = false
			eff.PulseOnMs = 78
			eff.DoubleTapGapMs = 54
			eff.DoubleTapOn2Ms = 82
			eff.PulseOffMs = 345
			eff.PulseJitterMs = 20
			eff.LayerPulseOnBase = false
		default:
			// M3-Saw: Light Sawtooth Velocity-Warp + 82/195 +/-24ms (OOO, low ~+13ms avg / <=45ms peak)
			eff.Blackout = true
			eff.RenewalChaos = false
			eff.LayerPulseOnBase = true
			eff.WavePeriodMs = 280
			eff.WavePeakMs = 28
			eff.WaveShape = "sawtooth"
			eff.PulseOnMs = 82
			eff.PulseOffMs = 195
			eff.PulseJitterMs = 24
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.MaxAddedDelayMs = 45
		}
	case "buffer_trap_hybrid":
		// v1.3.11 Anti-Fade Buffer-Trap Hybrid Split-Clump:
		// Alternates 1.6-2.2s Tight Buffer-Shrink Bait (Phase 0) <-> 3.8-5.0s Heavy In-Order Ambush (Phase 1 or 2).
		// Drops <SplitHoldMinBytes during ON, holds & bursts >=SplitHoldMinBytes STRICTLY IN-ORDER (Bullet #1 first, 0% bullet loss!).
		splitMin := base.SplitHoldMinBytes
		if splitMin <= 0 {
			splitMin = 85
		}
		eff.Blackout = true
		eff.BufferStall = false
		eff.SplitHoldMinBytes = splitMin
		eff.SplitFirstFast = false
		eff.SplitOooDelayMs = 0
		eff.FlushReverse = false
		eff.FlushTailDelayMs = 0
		eff.PreserveOrder = true
		eff.SymmetricOnJitter = true
		eff.LayerPulseOnBase = false
		eff.BimodalJitter = false
		eff.JitterMs = 0
		eff.MaxAddedDelayMs = 0
		switch phase % 3 {
		case 0:
			// Tight Buffer-Shrink Bait (1.6..2.2s)
			eff.PulseOnMs = 38
			eff.PulseOffMs = 68
			eff.PulseJitterMs = 8
			eff.DoubleTapOn2Ms = 0
			eff.DoubleTapGapMs = 0
		case 1:
			// Heavy Ambush Single Clump (3.8..5.0s)
			eff.PulseOnMs = 96
			eff.PulseOffMs = 98
			eff.PulseJitterMs = 16
			eff.DoubleTapOn2Ms = 0
			eff.DoubleTapGapMs = 0
		default:
			// Heavy Ambush 1-2 Double-Clump (3.8..5.0s)
			eff.PulseOnMs = 78
			eff.DoubleTapGapMs = 42
			eff.DoubleTapOn2Ms = 86
			eff.PulseOffMs = 116
			eff.PulseJitterMs = 14
		}
	case "buffer_trap_clump":
		// v1.3.11 0.0%-Loss Anti-Fade Buffer-Trap Staccato Clumping:
		// Alternates 1.6-2.2s Tight Buffer-Shrink Bait (Phase 0) <-> 3.8-5.0s Heavy In-Order Staccato Ambush (Phase 1 or 2).
		eff.Blackout = false
		eff.BufferStall = true
		eff.StallKeepLatest = 0
		eff.SplitHoldMinBytes = 0
		eff.SplitFirstFast = false
		eff.SplitOooDelayMs = 0
		eff.FlushReverse = false
		eff.FlushTailDelayMs = 0
		eff.PreserveOrder = true
		eff.SymmetricOnJitter = true
		eff.LayerPulseOnBase = false
		eff.BimodalJitter = false
		eff.JitterMs = 0
		eff.MaxAddedDelayMs = 0
		switch phase % 3 {
		case 0:
			// Tight Buffer-Shrink Bait (1.6..2.2s)
			eff.PulseOnMs = 38
			eff.PulseOffMs = 44
			eff.PulseJitterMs = 6
			eff.DoubleTapOn2Ms = 0
			eff.DoubleTapGapMs = 0
		case 1:
			// Heavy In-Order Staccato Ambush (3.8..5.0s)
			eff.PulseOnMs = 84
			eff.PulseOffMs = 64
			eff.PulseJitterMs = 14
			eff.DoubleTapOn2Ms = 0
			eff.DoubleTapGapMs = 0
		default:
			// Heavy In-Order Double-Beat Ambush (3.8..5.0s)
			eff.PulseOnMs = 68
			eff.DoubleTapGapMs = 36
			eff.DoubleTapOn2Ms = 76
			eff.PulseOffMs = 74
			eff.PulseJitterMs = 12
		}
	case "v8_v15_fusion":
		// v1.3.9 V8+V15 Fusion (STRICT +0ms avg / +0ms pk, ZERO held/reversed packets, ZERO >130B reload jail!):
		// Combines TRUE Pack v8 #7 symmetric ALL-UDP punches with fast 6-10s 3-phase anti-fade morph rotation:
		//   M1: TRUE Pack v8 #7 (75/165 +/-30ms symmetric 45..105ms ON, ~31.2% ALL UDP, +0ms)
		//   M2: Tight V8 Symmetric Punch (70/158 +/-24ms symmetric 46..94ms ON, ~30.7% ALL UDP, +0ms)
		//   M3: Symmetric Double-Tap ALL UDP (72/48/78/295 +/-20ms, ~30.4% ALL UDP, +0ms)
		eff.SymmetricOnJitter = true
		eff.SplitHoldMinBytes = 0
		eff.SplitFirstFast = false
		eff.FlushReverse = false
		eff.FlushTailDelayMs = 0
		eff.LayerPulseOnBase = false
		eff.BimodalJitter = false
		eff.JitterMs = 0
		eff.MaxAddedDelayMs = 0
		switch phase % 3 {
		case 0:
			eff.PulseOnMs = 75
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 165
			eff.PulseJitterMs = 30
		case 1:
			eff.PulseOnMs = 70
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 158
			eff.PulseJitterMs = 24
		default:
			eff.PulseOnMs = 72
			eff.DoubleTapGapMs = 48
			eff.DoubleTapOn2Ms = 78
			eff.PulseOffMs = 295
			eff.PulseJitterMs = 20
		}
	case "anti_fade_morph":
		// v1.3.8 True 3-Signature Anti-Fade Morph (100% FIXED, attacks jitter-buffer adaptation directly!):
		// Rotates randomly every 5-9s across:
		//   M1: Solid Split Shield (92/118ms +/-16ms, <85B drop, 85-130B 0ms-tail instant reverse, 0% bullet loss!)
		//   M2: Strict +0ms/0ms Zero-Jitter Reset (90/165ms +/-24ms, <=130B pure drop, ZERO held packets so server jitter buffer shrinks!)
		//   M3: Solid Split Double-Tap (76/52/86/155ms +/-14ms, 0ms-tail reverse, zero glimpse collision!)
		splitMin := base.SplitHoldMinBytes
		if splitMin <= 0 {
			splitMin = 85
		}
		tailMs := base.FlushTailDelayMs
		if tailMs < 0 {
			tailMs = 0
		}
		switch phase % 3 {
		case 0:
			// M1: Split Shield (short 118ms gap, 0% bullet drop, honors base.SplitFirstFast!)
			eff.SplitHoldMinBytes = splitMin
			eff.SplitFirstFast = base.SplitFirstFast
			eff.FlushReverse = true
			eff.FlushTailDelayMs = tailMs
			eff.PulseOnMs = 92
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 118
			eff.PulseJitterMs = 16
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		case 1:
			// M2: Pure-0ms Zero-Jitter Knockout (STRICT +0ms avg / +0ms pk — shrinks server jitter buffer while breaking aim!)
			eff.SplitHoldMinBytes = 0
			eff.SplitFirstFast = false
			eff.FlushReverse = false
			eff.FlushTailDelayMs = 0
			eff.PulseOnMs = 90
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 165
			eff.PulseJitterMs = 24
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		default:
			// M3: Split Double-Tap (76/52/86/155ms — 1-2 stutter, 0% bullet drop, honors base.SplitFirstFast!)
			eff.SplitHoldMinBytes = splitMin
			eff.SplitFirstFast = base.SplitFirstFast
			eff.FlushReverse = true
			if tailMs > 24 {
				eff.FlushTailDelayMs = 24 // guarantee zero collision with 52ms (+/-20% -> 42ms min) glimpse!
			} else {
				eff.FlushTailDelayMs = tailMs
			}
			eff.PulseOnMs = 76
			eff.DoubleTapGapMs = 52
			eff.DoubleTapOn2Ms = 86
			eff.PulseOffMs = 155
			eff.PulseJitterMs = 14
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		}
	case "anti_fade_pulse":
		// v1.3.8 Varying-Density Anti-Fade Morph (shifts BOTH rolling loss 19%<->30% AND jitter +0ms<->+5ms so server never sees flat 28%!)
		splitMin := base.SplitHoldMinBytes
		if splitMin <= 0 {
			splitMin = 85
		}
		tailMs := base.FlushTailDelayMs
		if tailMs < 0 {
			tailMs = 0
		}
		switch phase % 3 {
		case 0:
			// M1: Heavy Solid Split Punch (96/125ms +/-18ms -> ~29-30% loss, 0% bullet loss!)
			eff.SplitHoldMinBytes = splitMin
			eff.SplitFirstFast = base.SplitFirstFast
			eff.FlushReverse = true
			eff.FlushTailDelayMs = tailMs
			eff.PulseOnMs = 96
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 125
			eff.PulseJitterMs = 18
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		case 1:
			// M2: Light Sharp Breaker (82/215ms +/-18ms -> ~19% loss pulls L30/L60 down cleanly WITHOUT ever going 0% naked!)
			eff.SplitHoldMinBytes = splitMin
			eff.SplitFirstFast = base.SplitFirstFast
			eff.FlushReverse = true
			eff.FlushTailDelayMs = tailMs
			eff.PulseOnMs = 82
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 215
			eff.PulseJitterMs = 18
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		default:
			// M3: Pure-0ms Tight Wild (84/160ms +/-22ms, STRICT +0ms / +0ms pk -> resets jitter buffer at ~30% loss!)
			eff.SplitHoldMinBytes = 0
			eff.SplitFirstFast = false
			eff.FlushReverse = false
			eff.FlushTailDelayMs = 0
			eff.PulseOnMs = 84
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 160
			eff.PulseJitterMs = 22
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		}
	case "split_morph":
		// Split-Size Shield 3-Phase Morph (v1.3.8: honors SplitFirstFast & explicit FlushTailDelayMs including 0ms!).
		splitMin := base.SplitHoldMinBytes
		if splitMin <= 0 {
			splitMin = 85
		}
		tailMs := base.FlushTailDelayMs
		if tailMs < 0 {
			tailMs = 0
		}
		eff.SplitHoldMinBytes = splitMin
		eff.SplitFirstFast = base.SplitFirstFast
		eff.FlushReverse = true
		eff.FlushTailDelayMs = tailMs
		switch phase % 3 {
		case 0:
			// Split M1: Short-Gap Punch (90/120ms +/-18ms)
			eff.PulseOnMs = 90
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 120
			eff.PulseJitterMs = 18
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		case 1:
			// Split M2: Tight Double-Tap 1-2 (74/50/84/155ms +/-16ms; cap tail <=24ms to prevent ON#2 overlap!)
			if eff.FlushTailDelayMs > 24 {
				eff.FlushTailDelayMs = 24
			}
			eff.PulseOnMs = 74
			eff.DoubleTapGapMs = 50
			eff.DoubleTapOn2Ms = 84
			eff.PulseOffMs = 155
			eff.PulseJitterMs = 16
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		default:
			// Split M3: Heavy Wild Knockout (96/145ms +/-26ms)
			eff.PulseOnMs = 96
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 145
			eff.PulseJitterMs = 26
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		}
	case "pure0ms_fixed":
		// v1.3.7 Fixed Heavy Pure-0ms Morph (<=130B, STRICT +0ms avg / +0ms pk, ZERO Auto-Boost, ZERO weak 62ms M3, ZERO 330ms gap!)
		switch phase % 3 {
		case 0:
			// Fixed M1: Tight Double-Tap (76/44/84/240ms +/-18ms -> ~31% <=130B, kills Pack v16's 330ms clean gap!)
			eff.PulseOnMs = 76
			eff.DoubleTapGapMs = 44
			eff.DoubleTapOn2Ms = 84
			eff.PulseOffMs = 240
			eff.PulseJitterMs = 18
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		case 1:
			// Fixed M2: Heavy Wild Punch (88/192ms +/-26ms -> 70..114ms punches on BOTH 30/s & 40/s servers!)
			eff.PulseOnMs = 88
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 192
			eff.PulseJitterMs = 26
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		default:
			// Fixed M3: Solid Heavy Punch (80/172ms +/-20ms -> 64..100ms punches, kills Pack v15's weak 62ms M3!)
			eff.PulseOnMs = 80
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 172
			eff.PulseJitterMs = 20
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		}
	case "pure0ms_max":
		switch phase % 3 {
		case 0:
			// Max M1: Heavy Double-Tap 1-2 Stutter (84/48/92/330ms +/-24ms -> 67..116ms punches, ~32.3% ALL-UDP, +0ms!)
			eff.PulseOnMs = 84
			eff.DoubleTapGapMs = 48
			eff.DoubleTapOn2Ms = 92
			eff.PulseOffMs = 330
			eff.PulseJitterMs = 24
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		case 1:
			// Max M2: Heavy Wild Punches (96/218ms +/-32ms -> 77..128ms wild top, matches 1.24x #6 even on 40/s servers!, ~32.0%, +0ms!)
			eff.PulseOnMs = 96
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 218
			eff.PulseJitterMs = 32
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		default:
			// Max M3: Tight Heavy Punch (82/182ms +/-24ms -> 66..106ms punches ~3.7x/sec, ZERO weak 50ms duds!, ~32.1%, +0ms!)
			eff.PulseOnMs = 82
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 182
			eff.PulseJitterMs = 24
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		}
	case "pure0ms":
		switch phase % 3 {
		case 0:
			// Pure0ms M1: Double-Tap 1-2 Stutter (75/48/85/300ms +/-22ms, ~30% loss, +0ms ping!)
			eff.PulseOnMs = 75
			eff.DoubleTapGapMs = 48
			eff.DoubleTapOn2Ms = 85
			eff.PulseOffMs = 300
			eff.PulseJitterMs = 22
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		case 1:
			// Pure0ms M2: Heavy Asymmetric Wild Punches (66..112ms ON / 172..232ms OFF, ~29% loss, +0ms ping!)
			eff.PulseOnMs = 82
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 202
			eff.PulseJitterMs = 30
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		default:
			// Pure0ms M3: Fast Rapid-Fire Micro-Hitch (~5x/sec, 50..80ms ON / 124..160ms OFF, ~30% loss, +0ms ping!)
			eff.PulseOnMs = 62
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 142
			eff.PulseJitterMs = 18
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		}
	case "classic":
		switch phase % 3 {
		case 0:
			eff.PulseOnMs = 75
			eff.DoubleTapGapMs = 48
			eff.DoubleTapOn2Ms = 85
			eff.PulseOffMs = 285
			eff.PulseJitterMs = 22
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		case 1:
			eff.PulseOnMs = 78
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 185
			eff.PulseJitterMs = 28
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		default:
			eff.PulseOnMs = 65
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 165
			eff.PulseJitterMs = 18
			eff.LayerPulseOnBase = true
			eff.BimodalJitter = true
			eff.JitterMs = 24
			eff.SpikeProbPercent = 28
			eff.MaxAddedDelayMs = 26
		}
	default: // "hybrid"
		switch phase % 3 {
		case 0:
			// Hybrid M1: Double-Tap 1-2 Stutter (75/48/85/300ms +/-22ms, ~30% loss, +0ms ping!)
			eff.PulseOnMs = 75
			eff.DoubleTapGapMs = 48
			eff.DoubleTapOn2Ms = 85
			eff.PulseOffMs = 300
			eff.PulseJitterMs = 22
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		case 1:
			// Hybrid M2: Wild Asymmetric Punches (64..108ms ON / 167..223ms OFF, ~29% loss, +0ms ping!)
			eff.PulseOnMs = 80
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 195
			eff.PulseJitterMs = 28
			eff.LayerPulseOnBase = false
			eff.BimodalJitter = false
			eff.JitterMs = 0
			eff.MaxAddedDelayMs = 0
		default:
			// Hybrid M3: Rapid Tight-Gap + Tight Micro-OOO (52..83ms ON / 147..183ms OFF + 22ms OOO cap 24ms, ~28% loss, +4ms avg!)
			eff.PulseOnMs = 65
			eff.DoubleTapGapMs = 0
			eff.DoubleTapOn2Ms = 0
			eff.PulseOffMs = 165
			eff.PulseJitterMs = 18
			eff.LayerPulseOnBase = true
			eff.BimodalJitter = true
			eff.JitterMs = 22
			eff.SpikeProbPercent = 26
			eff.MaxAddedDelayMs = 24
		}
	}

	// v1.3.6 Cloud-Tunable Morph Knobs: allow ai_profiles.json packs to dial Morph power & clean gaps in 1s with ZERO APK rebuild!
	if base.MorphOnScalePct > 0 && base.MorphOnScalePct != 100 {
		onPct := int64(base.MorphOnScalePct)
		if onPct < 60 {
			onPct = 60
		} else if onPct > 150 {
			onPct = 150
		}
		eff.PulseOnMs = (eff.PulseOnMs*onPct + 50) / 100
		if eff.PulseOnMs > 135 {
			eff.PulseOnMs = 135
		}
		if eff.DoubleTapOn2Ms > 0 {
			eff.DoubleTapOn2Ms = (eff.DoubleTapOn2Ms*onPct + 50) / 100
			if eff.DoubleTapOn2Ms > 135 {
				eff.DoubleTapOn2Ms = 135
			}
		}
		eff.PulseJitterMs = (eff.PulseJitterMs*onPct + 50) / 100
	}
	if base.MorphOffScalePct > 0 && base.MorphOffScalePct != 100 {
		offPct := int64(base.MorphOffScalePct)
		if offPct < 60 {
			offPct = 60
		} else if offPct > 150 {
			offPct = 150
		}
		eff.PulseOffMs = (eff.PulseOffMs*offPct + 50) / 100
		if eff.PulseOffMs < 80 {
			eff.PulseOffMs = 80
		}
	}
	return eff
}

func (c *ImpairmentController) nextMorphDurLocked() time.Duration {
	if isBufferTrapStyle(c.baseCfg.MorphStyle) {
		if c.morphPhase == 0 {
			return time.Duration(1600+c.pulseRng.Int63n(601)) * time.Millisecond
		}
		return time.Duration(3800+c.pulseRng.Int63n(1201)) * time.Millisecond
	}
	minSec := c.baseCfg.MorphMinSec
	maxSec := c.baseCfg.MorphMaxSec
	if minSec <= 0 {
		if c.baseCfg.MorphStyle == "classic" {
			minSec = 12
		} else {
			minSec = 8
		}
	}
	if maxSec <= 0 {
		if c.baseCfg.MorphStyle == "classic" {
			maxSec = 18
		} else {
			maxSec = 13
		}
	}
	if minSec < 3 {
		minSec = 3
	}
	if maxSec < minSec {
		maxSec = minSec
	}
	minMs := int64(minSec) * 1000
	spanMs := int64(maxSec-minSec)*1000 + 1
	return time.Duration(minMs+c.pulseRng.Int63n(spanMs)) * time.Millisecond
}

// effectiveAdaptiveScalePct resolves the active slow-server scaling percentage (100..125).
// Heavy base presets (pure0ms_max or PulseOnMs >= 84ms) cap at 112% so slow 28/s servers still gain tick punch
// without ever crossing into 160ms+ teleport territory!
func effectiveAdaptiveScalePct(cfg Config, rawScale int) int {
	if !cfg.Enabled || !cfg.ServerAdaptive || rawScale <= 100 {
		return 100
	}
	maxScale := 125
	if (cfg.MorphMode && cfg.MorphStyle == "pure0ms_max") || cfg.PulseOnMs >= 84 {
		maxScale = 112
	}
	if rawScale > maxScale {
		return maxScale
	}
	return rawScale
}

// startPulseLoopLocked cancels any prior pulse timer, increments pulseGen (preventing overlapping zombie timers!),
// applies proportional ServerAdaptive scaling on slow 27-35/s EU servers (with teleport-safe 142ms ON cap),
// sets pulseStep / pulsePhaseOn cleanly, and arms the next togglePulse callback.
func (c *ImpairmentController) startPulseLoopLocked(gen uint64, startStep int) {
	if c.pulseTimer != nil {
		c.pulseTimer.Stop()
		c.pulseTimer = nil
	}
	c.pulseGen++
	c.pulseEpoch++
	pGen := c.pulseGen

	if !c.cfg.Enabled || c.cfg.PulseOnMs <= 0 || c.cfg.PulseOffMs <= 0 {
		c.pulseStep = 0
		c.pulsePhaseOn = true
		return
	}

	scalePct := int64(effectiveAdaptiveScalePct(c.cfg, int(c.serverScalePct.Load())))
	scaleMs := func(v int64) int64 {
		if v <= 0 || scalePct == 100 {
			return v
		}
		return (v*scalePct + 50) / 100
	}

	onMs := scaleMs(c.cfg.PulseOnMs)
	offMs := scaleMs(c.cfg.PulseOffMs)
	jitMs := scaleMs(c.cfg.PulseJitterMs)
	on2Ms := scaleMs(c.cfg.DoubleTapOn2Ms)
	gapMs := scaleMs(c.cfg.DoubleTapGapMs)

	isDoubleTap := on2Ms > 0 && gapMs > 0
	numSteps := 2
	if isDoubleTap {
		numSteps = 4
	}
	step := startStep % numSteps
	if step < 0 {
		step = 0
	}
	c.pulseStep = step

	var nextDur time.Duration
	if !isDoubleTap {
		if step == 0 {
			c.pulsePhaseOn = true
			nextDur = c.nextPulseOnDurLocked(onMs, jitMs)
		} else {
			c.pulsePhaseOn = false
			nextDur = c.nextPulseDurLocked(offMs, jitMs)
		}
	} else {
		switch step {
		case 0:
			c.pulsePhaseOn = true
			nextDur = c.nextPulseOnDurLocked(onMs, jitMs)
		case 1:
			c.pulsePhaseOn = false
			nextDur = c.nextGlimpseDurLocked(gapMs)
		case 2:
			c.pulsePhaseOn = true
			nextDur = c.nextPulseOnDurLocked(on2Ms, jitMs)
		default:
			c.pulsePhaseOn = false
			nextDur = c.nextPulseDurLocked(offMs, jitMs)
		}
	}

	// Teleport-Safe ON Cap when ServerAdaptive is active: proven 100% teleport-free up to 142ms in 88 live slices!
	if c.pulsePhaseOn && c.cfg.ServerAdaptive && nextDur > 142*time.Millisecond {
		nextDur = 142 * time.Millisecond
	}

	c.pulseTimer = time.AfterFunc(nextDur, func() {
		c.togglePulse(gen, pGen)
	})
}

func (c *ImpairmentController) Stop() {
	c.schedStopOnce.Do(func() {
		if c.schedStopCh != nil {
			close(c.schedStopCh)
		}
	})
	c.mu.Lock()
	c.timerGen++
	c.pulseGen++
	c.pulseEpoch++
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
	if c.combatTimer != nil {
		c.combatTimer.Stop()
		c.combatTimer = nil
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
	cfg, pulseOn, _ := c.GetConfigAndPulseEpoch()
	return cfg, pulseOn
}

func (c *ImpairmentController) GetConfigAndPulseEpoch() (Config, bool, uint64) {
	c.mu.RLock()
	cfg := c.cfg
	pulseOn := c.pulsePhaseOn
	epoch := c.pulseEpoch
	c.mu.RUnlock()
	if cfg.Enabled && cfg.AutoGuardMaxLoss60s > 0 && c.autoGuardCooling.Load() {
		cfg.Enabled = false
	}
	return cfg, pulseOn, epoch
}

// ApplyConfig updates active impairment parameters immediately and arms/cancels
// auto-recovery, Double-Tap pulse loops, 3-Phase Morph, and 2-Gear Combat-Surge monitoring.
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
	if cfg.BypassMinBytes < 0 {
		cfg.BypassMinBytes = 0
	}
	if cfg.BypassMaxBytes < 0 {
		cfg.BypassMaxBytes = 0
	}
	if cfg.DownMinPacketBytes < 0 {
		cfg.DownMinPacketBytes = 0
	}
	if cfg.DownMaxPacketBytes < 0 {
		cfg.DownMaxPacketBytes = 0
	}
	if cfg.MaxAddedDelayMs < 0 {
		cfg.MaxAddedDelayMs = 0
	}
	if cfg.StallKeepLatest < 0 {
		cfg.StallKeepLatest = 0
	}
	if cfg.FlushTailDelayMs < 0 {
		cfg.FlushTailDelayMs = 0
	}
	if cfg.FlushTailDelayMs > 120 {
		cfg.FlushTailDelayMs = 120
	}
	if cfg.SplitHoldMinBytes < 0 {
		cfg.SplitHoldMinBytes = 0
	}
	if cfg.SplitOooDelayMs < 0 {
		cfg.SplitOooDelayMs = 0
	}
	if cfg.SplitOooDelayMs > 60 {
		cfg.SplitOooDelayMs = 60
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
	if cfg.DoubleTapOn2Ms < 0 {
		cfg.DoubleTapOn2Ms = 0
	}
	if cfg.DoubleTapGapMs < 0 {
		cfg.DoubleTapGapMs = 0
	}
	if cfg.CruiseOnMs < 0 {
		cfg.CruiseOnMs = 0
	}
	if cfg.CruiseOffMs < 0 {
		cfg.CruiseOffMs = 0
	}
	if cfg.SurgeHoldMs < 0 {
		cfg.SurgeHoldMs = 0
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
	if cfg.RenewalBurstMinMs < 0 {
		cfg.RenewalBurstMinMs = 0
	}
	if cfg.RenewalBurstMaxMs < 0 {
		cfg.RenewalBurstMaxMs = 0
	}
	if cfg.RenewalBurstMaxMs > 150 {
		cfg.RenewalBurstMaxMs = 150
	}
	if cfg.RenewalBurstMinMs > 150 {
		cfg.RenewalBurstMinMs = 150
	}
	if cfg.RenewalBurstMaxMs > 0 && cfg.RenewalBurstMinMs > cfg.RenewalBurstMaxMs {
		cfg.RenewalBurstMinMs = cfg.RenewalBurstMaxMs
	}
	if cfg.RenewalCleanMinMs < 0 {
		cfg.RenewalCleanMinMs = 0
	}
	if cfg.RenewalCleanMaxMs < 0 {
		cfg.RenewalCleanMaxMs = 0
	}
	if cfg.RenewalCleanMaxMs > 450 {
		cfg.RenewalCleanMaxMs = 450
	}
	if cfg.RenewalCleanMinMs > 450 {
		cfg.RenewalCleanMinMs = 450
	}
	if cfg.RenewalCleanMaxMs > 0 && cfg.RenewalCleanMinMs > cfg.RenewalCleanMaxMs {
		cfg.RenewalCleanMinMs = cfg.RenewalCleanMaxMs
	}
	if cfg.WhipStretchPkts < 0 {
		cfg.WhipStretchPkts = 0
	} else if cfg.WhipStretchPkts > 16 {
		cfg.WhipStretchPkts = 16
	}
	if cfg.WhipStepMs < 0 {
		cfg.WhipStepMs = 0
	} else if cfg.WhipStepMs > 35 {
		cfg.WhipStepMs = 35
	}
	if cfg.WhipCleanMs < 0 {
		cfg.WhipCleanMs = 0
	} else if cfg.WhipCleanMs > 500 {
		cfg.WhipCleanMs = 500
	}
	if cfg.FightTriggerGt130 < 0 {
		cfg.FightTriggerGt130 = 0
	} else if cfg.FightTriggerGt130 > 12 {
		cfg.FightTriggerGt130 = 12
	}
	if cfg.FightBurstOnMs < 0 {
		cfg.FightBurstOnMs = 0
	} else if cfg.FightBurstOnMs > 250 {
		cfg.FightBurstOnMs = 250
	}
	if cfg.FightCooldownMs < 0 {
		cfg.FightCooldownMs = 0
	} else if cfg.FightCooldownMs > 3000 {
		cfg.FightCooldownMs = 3000
	}
	if cfg.HardMaxHoleMs < 0 {
		cfg.HardMaxHoleMs = 0
	} else if cfg.HardMaxHoleMs > 500 {
		cfg.HardMaxHoleMs = 500
	}

	// Reset combat traffic detector BEFORE acquiring c.mu (strict lock discipline).
	if cfg.Enabled && cfg.CombatSurgeMode {
		c.resetCombatDetector()
	}

	c.mu.Lock()
	wasEnabled := c.cfg.Enabled
	prevPresetId := c.cfg.PresetId
	prevBufferStall := c.cfg.BufferStall
	prevBlackout := c.cfg.Blackout
	prevSplitHold := c.cfg.SplitHoldMinBytes
	prevRenewal := c.cfg.RenewalChaos
	prevWhip := c.cfg.VelocityWhipMode
	prevFightBurst := c.cfg.FightBurstMode
	prevHardMaxHole := c.cfg.HardMaxHoleMs
	prevMorph := c.baseCfg.MorphMode
	prevMorphStyle := c.baseCfg.MorphStyle
	prevCombat := c.baseCfg.CombatSurgeMode
	flushEpoch := c.pulseEpoch

	c.baseCfg = cfg
	c.morphPhase = 0
	c.combatGear = 0
	c.combatSurgeUntil = time.Time{}
	c.combatSurgeStart = time.Time{}
	c.combatRestUntil = time.Time{}
	c.combatSoftCapCool = false
	c.lastPulseOnEndedAt = time.Time{}

	effectiveCfg := cfg
	if cfg.Enabled && cfg.CombatSurgeMode {
		c.combatGear = 1
		effectiveCfg = combatGearConfig(cfg, 1)
	} else if cfg.Enabled && cfg.MorphMode {
		if isBufferTrapStyle(cfg.MorphStyle) {
			c.morphPhase = 1
			effectiveCfg = morphPhaseConfig(cfg, 1)
		} else {
			effectiveCfg = morphPhaseConfig(cfg, 0)
		}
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
	if c.morphTimer != nil {
		c.morphTimer.Stop()
		c.morphTimer = nil
	}
	if c.combatTimer != nil {
		c.combatTimer.Stop()
		c.combatTimer = nil
	}
	c.recoverDeadline = time.Time{}
	c.totalRecoverMs = 0

	if effectiveCfg.Enabled && effectiveCfg.AutoRecoverMs > 0 {
		dur := time.Duration(effectiveCfg.AutoRecoverMs) * time.Millisecond
		c.recoverDeadline = time.Now().Add(dur)
		c.totalRecoverMs = effectiveCfg.AutoRecoverMs
		c.recoverTimer = time.AfterFunc(dur, func() {
			c.autoRecover(gen)
		})
	}

	c.startPulseLoopLocked(gen, 0)

	if cfg.Enabled && cfg.CombatSurgeMode {
		c.combatTimer = time.AfterFunc(100*time.Millisecond, func() {
			c.evalCombatSurge(gen)
		})
	} else if cfg.Enabled && cfg.MorphMode {
		dur := c.nextMorphDurLocked()
		c.morphTimer = time.AfterFunc(dur, func() {
			c.rotateMorphPhase(gen)
		})
	}

	cb := c.onStateChange
	c.mu.Unlock()

	presetChanged := (wasEnabled != effectiveCfg.Enabled) || (effectiveCfg.PresetId != prevPresetId) ||
		(effectiveCfg.BufferStall != prevBufferStall) || (effectiveCfg.Blackout != prevBlackout) ||
		(effectiveCfg.SplitHoldMinBytes != prevSplitHold) || (effectiveCfg.RenewalChaos != prevRenewal) ||
		(effectiveCfg.VelocityWhipMode != prevWhip) || (effectiveCfg.FightBurstMode != prevFightBurst) ||
		(effectiveCfg.HardMaxHoleMs != prevHardMaxHole) ||
		(cfg.MorphMode != prevMorph) || (cfg.MorphStyle != prevMorphStyle) || (cfg.CombatSurgeMode != prevCombat)

	// Flush held & queued packets from the previous epoch on turning OFF, switching presets/modes, or re-applying a holding mode!
	if wasEnabled && (presetChanged || prevBufferStall || prevSplitHold > 0 || prevWhip || prevFightBurst) {
		c.Upload.FlushNowEpoch(flushEpoch)
		c.Download.FlushNowEpoch(flushEpoch)
	} else if presetChanged || effectiveCfg.RenewalChaos || prevRenewal || effectiveCfg.VelocityWhipMode || effectiveCfg.FightBurstMode {
		c.Upload.ResetRenewal()
	}
	// Immediately clear stale delay stats so old peaks never bleed into Normal or the next preset!
	if presetChanged {
		c.resetDelayWindow()
	}

	if cb != nil {
		cb()
	}
}

// evalCombatSurge runs every 100ms in 2-Gear Combat-Surge Mode.
// Self-calibrates to ANY server tick rate (28/s or 40/s), keeps 60s rolling loss low in Gear 1 (~15% stealth),
// and snaps INSTANTLY (<100ms) into Gear 2 (Double-Tap Surge) when a gunfight starts!
func (c *ImpairmentController) evalCombatSurge(gen uint64) {
	now := time.Now()

	// 1. Update rolling 60s loss first (rateMu only, never nested with mu).
	c.rateMu.Lock()
	_, seen60 := c.updateRollingLossLocked(now)
	rolling60 := c.rollingLoss60s
	c.rateMu.Unlock()

	// 2. Sample 100ms deltas into 3-slot (300ms) sliding combat window (combatMu only).
	curUp := c.Upload.udpSeenPkts.Load()
	curUpMed := c.Upload.udpSizeMed.Load()
	curUpLarge := c.Upload.udpSizeLarge.Load()
	curDownBytes := c.Download.udpSeenBytes.Load()

	c.combatMu.Lock()
	var dUp, dMed, dLarge, dDownB uint64
	if curUp >= c.cLastUp {
		dUp = curUp - c.cLastUp
	}
	if curUpMed >= c.cLastUpMed {
		dMed = curUpMed - c.cLastUpMed
	}
	if curUpLarge >= c.cLastUpLarge {
		dLarge = curUpLarge - c.cLastUpLarge
	}
	if curDownBytes >= c.cLastDownBytes {
		dDownB = curDownBytes - c.cLastDownBytes
	}
	c.cLastUp = curUp
	c.cLastUpMed = curUpMed
	c.cLastUpLarge = curUpLarge
	c.cLastDownBytes = curDownBytes

	idx := c.cWinIdx
	c.cWinUp[idx] = dUp
	c.cWinUpMed[idx] = dMed
	c.cWinUpLarge[idx] = dLarge
	c.cWinDownBytes[idx] = dDownB
	c.cWinIdx = (idx + 1) % 3
	if c.cWinFilled < 3 {
		c.cWinFilled++
	}
	c.cSampleTicks++

	var sumUp, sumMed, sumLarge, sumDownB uint64
	for i := 0; i < c.cWinFilled; i++ {
		sumUp += c.cWinUp[i]
		sumMed += c.cWinUpMed[i]
		sumLarge += c.cWinUpLarge[i]
		sumDownB += c.cWinDownBytes[i]
	}
	winSec := float64(c.cWinFilled) * 0.10
	instUpPps := float64(sumUp) / winSec
	instDownBps := float64(sumDownB) / winSec
	inMatch := instUpPps >= 28.0

	// First evaluate triggers against current walking baseline!
	upTrigger := false
	downTrigger := false
	sizeEnterTrigger := false
	sizeHoldTrigger := false

	if inMatch {
		// Trigger B (size burst) with enter vs hold hysteresis (verified via binomial math on 922 real slices!):
		// Walking >130B is ~4% (~0.7 pkts/300ms) and >=85B is ~27% (~4.9 pkts/300ms);
		// Enter requires >=4 (>130B) or >=10 (>=85B) (<1% false rate walking), while Hold keeps Gear 2 locked during gunfights!
		if sumLarge >= 4 || (sumMed+sumLarge) >= 10 {
			sizeEnterTrigger = true
		}
		if sumLarge >= 3 || (sumMed+sumLarge) >= 9 {
			sizeHoldTrigger = true
		}
		if c.cBaseSeeded {
			// Trigger A (Upload rate burst): +16% or +8.5 pps above THIS server's normal walking Up rate!
			upThresh := c.cBaseUpPps * 1.16
			if alt := c.cBaseUpPps + 8.5; alt > upThresh {
				upThresh = alt
			}
			if instUpPps >= upThresh {
				upTrigger = true
			}
			// Trigger C (Enemy shoots first — Download burst): +45% above THIS server's normal Down Kbps & >=48 Kbps!
			if instDownBps >= c.cBaseDownBps*1.45 && instDownBps >= 6000.0 {
				downTrigger = true
			}
		}

		// Update self-calibrating EMA baseline slowly so fights don't distort walking averages.
		if !c.cBaseSeeded {
			c.cBaseUpPps = instUpPps
			if instDownBps > 3000.0 {
				c.cBaseDownBps = instDownBps
			} else {
				c.cBaseDownBps = 4000.0
			}
			c.cBaseSeeded = true
		} else {
			alpha := 0.025
			if upTrigger || sizeEnterTrigger || downTrigger {
				alpha = 0.004
			} else if c.cSampleTicks < 12 {
				alpha = 0.25
			}
			c.cBaseUpPps = c.cBaseUpPps*(1.0-alpha) + instUpPps*alpha
			if instDownBps > 1500.0 {
				c.cBaseDownBps = c.cBaseDownBps*(1.0-alpha) + instDownBps*alpha
			}
		}
	}
	c.combatMu.Unlock()

	combatEnter := inMatch && (upTrigger || sizeEnterTrigger || downTrigger)
	combatHold := inMatch && (upTrigger || sizeHoldTrigger || downTrigger)

	// 3. Apply Gear 1 <-> Gear 2 transition + Instant-Snap under c.mu.
	c.mu.Lock()
	if c.timerGen != gen || !c.baseCfg.Enabled || !c.baseCfg.CombatSurgeMode {
		c.mu.Unlock()
		return
	}

	// Re-arm next 100ms tick cleanly.
	c.combatTimer = time.AfterFunc(100*time.Millisecond, func() {
		c.evalCombatSurge(gen)
	})

	// Soft 60s rolling-loss ceiling: if sustained chaos ever pushes L60 >= 29%, gracefully hold Gear 1 (~15% stealth,
	// NEVER 0% naked!) until L60 drops back <= 25% so server adaptation & 35%+ bullet cliff stay locked out!
	if !c.combatSoftCapCool && seen60 >= 120 && rolling60 >= 29.0 {
		c.combatSoftCapCool = true
	} else if c.combatSoftCapCool && rolling60 <= 25.0 {
		c.combatSoftCapCool = false
	}

	holdMs := c.baseCfg.SurgeHoldMs
	if holdMs <= 0 {
		holdMs = 3200
	}
	holdDur := time.Duration(holdMs) * time.Millisecond
	const maxContinuousSurge = 8 * time.Second
	const safetyBreath = 2500 * time.Millisecond

	gearChanged := false
	flushGearHeld := false
	flushKeep := c.cfg.StallKeepLatest
	flushRev := c.cfg.FlushReverse
	flushTail := c.cfg.FlushTailDelayMs
	wasOn := c.pulsePhaseOn
	flushEpoch := c.pulseEpoch
	if c.combatGear == 1 {
		canSurge := !c.combatSoftCapCool && (c.combatRestUntil.IsZero() || !now.Before(c.combatRestUntil))
		if combatEnter && canSurge {
			flushGearHeld = c.cfg.BufferStall || c.cfg.SplitHoldMinBytes > 0
			c.combatGear = 2
			c.combatSurgeStart = now
			c.combatSurgeUntil = now.Add(holdDur)
			c.cfg = combatGearConfig(c.baseCfg, 2)
			// INSTANT-SNAP ON COMBAT ENTRY: cancel Gear 1's long wait and fire ON #1 immediately (<1ms)
			// unless a drop JUST ended <150ms ago (in which case start with the full OFF step to avoid gluing a freeze!).
			if !c.pulsePhaseOn && (c.lastPulseOnEndedAt.IsZero() || now.Sub(c.lastPulseOnEndedAt) >= 150*time.Millisecond) {
				c.startPulseLoopLocked(gen, 0)
			} else if c.cfg.DoubleTapOn2Ms > 0 && c.cfg.DoubleTapGapMs > 0 {
				c.startPulseLoopLocked(gen, 3)
			} else {
				c.startPulseLoopLocked(gen, 1)
			}
			if wasOn && !c.pulsePhaseOn {
				c.lastPulseOnEndedAt = now
			}
			gearChanged = true
		}
	} else if c.combatGear == 2 {
		if combatHold && !c.combatSoftCapCool && now.Sub(c.combatSurgeStart) < maxContinuousSurge {
			c.combatSurgeUntil = now.Add(holdDur)
		}
		hitMaxDur := now.Sub(c.combatSurgeStart) >= maxContinuousSurge
		expired := now.After(c.combatSurgeUntil)
		if !inMatch || expired || hitMaxDur || c.combatSoftCapCool {
			flushGearHeld = c.cfg.BufferStall || c.cfg.SplitHoldMinBytes > 0
			c.combatGear = 1
			c.cfg = combatGearConfig(c.baseCfg, 1)
			if hitMaxDur {
				c.combatRestUntil = now.Add(safetyBreath)
			}
			// Return cleanly to Gear 1 starting with OFF gap so exiting Gear 2 doesn't glue another drop immediately.
			c.startPulseLoopLocked(gen, 1)
			if wasOn && !c.pulsePhaseOn {
				c.lastPulseOnEndedAt = now
			}
			gearChanged = true
		}
	}

	cb := c.onStateChange
	c.mu.Unlock()

	if flushGearHeld {
		c.Upload.FlushHeldEpoch(flushKeep, flushRev, flushTail, flushEpoch)
		c.Download.FlushHeldEpoch(flushKeep, flushRev, flushTail, flushEpoch)
	}
	if gearChanged && cb != nil {
		cb()
	}
}

func (c *ImpairmentController) rotateMorphPhase(gen uint64) {
	c.mu.Lock()
	if c.timerGen != gen || !c.baseCfg.Enabled || !c.baseCfg.MorphMode {
		c.mu.Unlock()
		return
	}
	prevWasStall := c.cfg.BufferStall || c.cfg.SplitHoldMinBytes > 0
	prevReverse := c.cfg.FlushReverse
	prevTailDelay := c.cfg.FlushTailDelayMs
	wasOn := c.pulsePhaseOn
	flushEpoch := c.pulseEpoch
	recentDrop := !c.lastPulseOnEndedAt.IsZero() && time.Since(c.lastPulseOnEndedAt) < 120*time.Millisecond

	if isBufferTrapStyle(c.baseCfg.MorphStyle) {
		// Always alternate Bait (Phase 0) <-> Ambush (Phase 1 or 2)!
		if c.morphPhase == 0 {
			c.morphPhase = 1 + c.pulseRng.Intn(2)
		} else {
			c.morphPhase = 0
		}
	} else if c.baseCfg.MorphStyle == "classic" {
		c.morphPhase = (c.morphPhase + 1) % 3
	} else {
		// Random non-repeating phase selection: always switches to a DIFFERENT regime,
		// never cycling in a predictable 1->2->3->1->2->3 pattern!
		c.morphPhase = (c.morphPhase + 1 + c.pulseRng.Intn(2)) % 3
	}
	nextCfg := morphPhaseConfig(c.baseCfg, c.morphPhase)
	c.cfg = nextCfg

	// Double-Drop Glue Guard: if the previous phase was JUST dropping (or ended <120ms ago),
	// start the new phase on its OFF gap so morph transitions NEVER glue two drops into a 170ms freeze!
	startStep := 0
	if wasOn || recentDrop {
		if nextCfg.DoubleTapOn2Ms > 0 && nextCfg.DoubleTapGapMs > 0 {
			startStep = 3 // full OFF gap before Double-Tap ON1
		} else {
			startStep = 1 // OFF gap
		}
	}

	c.startPulseLoopLocked(gen, startStep)
	if wasOn && !c.pulsePhaseOn {
		c.lastPulseOnEndedAt = time.Now()
	}

	if c.morphTimer != nil {
		c.morphTimer.Stop()
	}
	morphDur := c.nextMorphDurLocked()
	c.morphTimer = time.AfterFunc(morphDur, func() {
		c.rotateMorphPhase(gen)
	})
	cb := c.onStateChange
	c.mu.Unlock()

	if prevWasStall {
		c.Upload.FlushHeldEpoch(0, prevReverse, prevTailDelay, flushEpoch)
		c.Download.FlushHeldEpoch(0, prevReverse, prevTailDelay, flushEpoch)
	}
	c.Upload.ResetRenewal()
	if cb != nil {
		cb()
	}
}

// activePhaseTagLocked returns a compact human-readable label for the exact active weapon/morph regime.
// Caller MUST hold c.mu (RLock or Lock).
func (c *ImpairmentController) activePhaseTagLocked() string {
	if !c.cfg.Enabled {
		return "Normal"
	}
	if c.cfg.FightBurstMode {
		switch c.Upload.fightBurstState.Load() {
		case 1:
			if c.cfg.VelocityWhipMode {
				return "FB0-Punch"
			}
			return "FB-Punch"
		case 2:
			if c.cfg.VelocityWhipMode {
				return "FB0-Cool"
			}
			return "FB-Cool"
		default:
			if c.cfg.VelocityWhipMode {
				return "FB0-Walk"
			}
			return "FB-Walk"
		}
	}
	if c.cfg.VelocityWhipMode {
		if c.cfg.PreserveOrder {
			return "Whip-Hold"
		}
		return "Whip-OOO"
	}
	if c.baseCfg.MorphMode && !c.baseCfg.CombatSurgeMode {
		if c.baseCfg.MorphStyle == "bidir_drift" {
			switch c.morphPhase % 3 {
			case 0:
				return "M1-Renew"
			case 1:
				return "M2-DblTap"
			default:
				return "M3-Saw"
			}
		}
		return fmt.Sprintf("M%d", (c.morphPhase%3)+1)
	}
	if c.cfg.RenewalChaos {
		return "Renewal"
	}
	if c.cfg.DoubleTapOn2Ms > 0 && c.cfg.DoubleTapGapMs > 0 {
		return "DblTap"
	}
	if c.cfg.WavePeriodMs > 0 && c.cfg.WavePeakMs > 0 {
		return "Sawtooth"
	}
	if c.cfg.Blackout && c.cfg.PulseOnMs > 0 {
		if c.cfg.HardMaxHoleMs > 0 {
			return fmt.Sprintf("Cap%d", c.cfg.HardMaxHoleMs)
		}
		return "Pulse"
	}
	return "Organic"
}

func (c *ImpairmentController) togglePulse(gen, pGen uint64) {
	c.mu.Lock()
	if c.timerGen != gen || c.pulseGen != pGen || !c.cfg.Enabled || c.cfg.PulseOnMs <= 0 || c.cfg.PulseOffMs <= 0 {
		c.mu.Unlock()
		return
	}
	wasOn := c.pulsePhaseOn
	flushEpoch := c.pulseEpoch
	keepLatest := c.cfg.StallKeepLatest
	flushReverse := c.cfg.FlushReverse
	flushTailDelay := c.cfg.FlushTailDelayMs
	isDoubleTap := c.cfg.DoubleTapOn2Ms > 0 && c.cfg.DoubleTapGapMs > 0
	numSteps := 2
	if isDoubleTap {
		numSteps = 4
	}
	nextStep := (c.pulseStep + 1) % numSteps
	c.startPulseLoopLocked(gen, nextStep)
	nowOn := c.pulsePhaseOn
	if wasOn && !nowOn {
		c.lastPulseOnEndedAt = time.Now()
	}
	c.mu.Unlock()

	// When exiting a Hold-and-Dump / Keep-Latest / Reverse-Flush / Split-Size Shield pulse, release held packets!
	if wasOn && !nowOn {
		c.Upload.FlushHeldEpoch(keepLatest, flushReverse, flushTailDelay, flushEpoch)
		c.Download.FlushHeldEpoch(keepLatest, flushReverse, flushTailDelay, flushEpoch)
	}
}

func (c *ImpairmentController) autoRecover(gen uint64) {
	c.mu.Lock()
	if c.timerGen != gen {
		c.mu.Unlock()
		return
	}
	flushEpoch := c.pulseEpoch
	c.baseCfg.Enabled = false
	c.cfg.Enabled = false
	c.cfg.Blackout = false
	c.cfg.BufferStall = false
	c.pulsePhaseOn = true
	c.pulseStep = 0
	c.pulseGen++
	c.pulseEpoch++
	c.combatGear = 0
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
	if c.combatTimer != nil {
		c.combatTimer.Stop()
		c.combatTimer = nil
	}
	c.recoverDeadline = time.Time{}
	c.totalRecoverMs = 0
	cb := c.onStateChange
	c.mu.Unlock()

	c.Upload.FlushNowEpoch(flushEpoch)
	c.Download.FlushNowEpoch(flushEpoch)
	c.resetDelayWindow()

	if cb != nil {
		cb()
	}
}

// updateRollingLossLocked updates the 1-second 60-slot rolling upload loss + 5s fight replay ring buffer.
// Caller MUST hold c.rateMu. Returns (seen30, seen60).
func (c *ImpairmentController) updateRollingLossLocked(now time.Time) (uint64, uint64) {
	udpUpPkts := c.Upload.udpSeenPkts.Load()
	droppedUp := c.Upload.packetsDropped.Load()
	sub52 := c.Upload.udpSizeMicro.Load() + c.Upload.udpSizeSub52.Load()
	mid84 := c.Upload.udpSizeSub60.Load() + c.Upload.udpSizeSmall.Load()
	shoot130 := c.Upload.udpSizeMed.Load()
	large := c.Upload.udpSizeLarge.Load()
	downSeen := c.Download.udpSeenPkts.Load()
	clumpUp := c.Upload.outClumpPkts.Load()

	sec := now.Unix()
	slot := int(sec % 60)
	if slot < 0 {
		slot += 60
	}
	if c.ringSec[slot] != sec {
		c.ringSec[slot] = sec
		c.ringUdpSeen[slot] = 0
		c.ringUdpDrop[slot] = 0
		c.ringSub52[slot] = 0
		c.ringMid84[slot] = 0
		c.ringShoot130[slot] = 0
		c.ringLarge[slot] = 0
		c.ringDownSeen[slot] = 0
		c.ringClump[slot] = 0
	}
	if udpUpPkts >= c.ringLastUdpSeen {
		c.ringUdpSeen[slot] += udpUpPkts - c.ringLastUdpSeen
	}
	if droppedUp >= c.ringLastUdpDrop {
		c.ringUdpDrop[slot] += droppedUp - c.ringLastUdpDrop
	}
	if sub52 >= c.ringLastSub52 {
		c.ringSub52[slot] += sub52 - c.ringLastSub52
	}
	if mid84 >= c.ringLastMid84 {
		c.ringMid84[slot] += mid84 - c.ringLastMid84
	}
	if shoot130 >= c.ringLastShoot130 {
		c.ringShoot130[slot] += shoot130 - c.ringLastShoot130
	}
	if large >= c.ringLastLarge {
		c.ringLarge[slot] += large - c.ringLastLarge
	}
	if downSeen >= c.ringLastDownSeen {
		c.ringDownSeen[slot] += downSeen - c.ringLastDownSeen
	}
	if clumpUp >= c.ringLastClump {
		c.ringClump[slot] += clumpUp - c.ringLastClump
	}
	c.ringLastUdpSeen = udpUpPkts
	c.ringLastUdpDrop = droppedUp
	c.ringLastSub52 = sub52
	c.ringLastMid84 = mid84
	c.ringLastShoot130 = shoot130
	c.ringLastLarge = large
	c.ringLastDownSeen = downSeen
	c.ringLastClump = clumpUp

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
	return seen30, seen60
}

// formatRecent5sFightLocked builds a compact privacy-safe second-by-second 5s fight replay string
// (e.g. "-4s 58/18d(51/12/29/8%)dn40c2 | -3s ...") showing Up pps, Drops, size-band mix (<52/52-84/85-130/>130B), Down pps, and Clump count.
// Caller MUST hold c.rateMu.
func (c *ImpairmentController) formatRecent5sFightLocked(sec int64) string {
	var sb strings.Builder
	wrote := 0
	for age := 4; age >= 0; age-- {
		tSec := sec - int64(age)
		slot := int(tSec % 60)
		if slot < 0 {
			slot += 60
		}
		if c.ringSec[slot] != tSec {
			continue
		}
		seen := c.ringUdpSeen[slot]
		dn := c.ringDownSeen[slot]
		if seen == 0 && dn == 0 {
			continue
		}
		if wrote > 0 {
			sb.WriteString(" | ")
		}
		if age == 0 {
			sb.WriteString("0s ")
		} else {
			sb.WriteString(fmt.Sprintf("-%ds ", age))
		}
		var p52, p84, p130, pBig uint64
		if seen > 0 {
			p52 = (c.ringSub52[slot]*100 + seen/2) / seen
			p84 = (c.ringMid84[slot]*100 + seen/2) / seen
			p130 = (c.ringShoot130[slot]*100 + seen/2) / seen
			pBig = (c.ringLarge[slot]*100 + seen/2) / seen
		}
		sb.WriteString(fmt.Sprintf("%d/%dd(%d/%d/%d/%d%%)dn%dc%d",
			seen, c.ringUdpDrop[slot], p52, p84, p130, pBig, dn, c.ringClump[slot]))
		wrote++
	}
	return sb.String()
}

func computeSrvReactDeltaPct(holeEvents, reactPkts uint64, baseDownPps float64) int {
	if holeEvents < 2 || baseDownPps < 10.0 {
		return 0
	}
	reactRate := float64(reactPkts) / (float64(holeEvents) * 0.25)
	pct := ((reactRate - baseDownPps) / baseDownPps) * 100.0
	var rounded int
	if pct >= 0 {
		rounded = int(pct + 0.5)
	} else {
		rounded = int(pct - 0.5)
	}
	if rounded < -99 {
		rounded = -99
	} else if rounded > 300 {
		rounded = 300
	}
	return rounded
}

func (c *ImpairmentController) SnapshotStats(running bool) Stats {
	c.mu.RLock()
	cfg := c.cfg
	baseMorph := c.baseCfg.Enabled && c.baseCfg.MorphMode && !c.baseCfg.CombatSurgeMode
	morphPhase := 0
	if baseMorph {
		morphPhase = (c.morphPhase % 3) + 1
	}
	combatGear := 0
	if c.baseCfg.Enabled && c.baseCfg.CombatSurgeMode {
		combatGear = c.combatGear
	}
	activePhaseTag := c.activePhaseTagLocked()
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

	_, seen60 := c.updateRollingLossLocked(now)
	c.recent5sFight = c.formatRecent5sFightLocked(now.Unix())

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

		// v1.3.10 Sensor #1: Live Quiet/Moving vs Gunfight/Shooting exact-byte classifier (zero payloads!).
		curMed := c.Upload.udpSizeMed.Load()
		curLarge := c.Upload.udpSizeLarge.Load()
		var dMed, dLarge uint64
		if curMed >= c.lastMedSeen {
			dMed = curMed - c.lastMedSeen
		}
		if curLarge >= c.lastLargeSeen {
			dLarge = curLarge - c.lastLargeSeen
		}
		c.lastMedSeen = curMed
		c.lastLargeSeen = curLarge
		inMatch := c.udpUpPps >= 25.0
		bigSharePct := 0
		if dUdp > 0 {
			bigSharePct = int((dMed + dLarge) * 100 / dUdp)
		}
		inFight := inMatch && (c.udpUpPps >= 63.0 || bigSharePct >= 38)
		c.Upload.inMatch.Store(inMatch)
		c.Upload.inGunfight.Store(inFight)

		// v1.3.5 Server-Tick-Adaptive Scaling:
		// Fast EU servers (36-45/s) stay 100% (1.00x); slow EU servers (27-30/s) smoothly scale up to 125% (1.25x)
		// on BOTH ON and OFF so clumps still wipe 3 full ticks at the exact same ~29-31% loss & +0ms ping!
		if c.udpUpPps >= 35.0 && c.downUdpPps >= 18.0 {
			if !c.downEmaSeeded {
				c.downPpsEma = c.downUdpPps
				c.downEmaSeeded = true
			} else {
				c.downPpsEma = c.downPpsEma*0.70 + c.downUdpPps*0.30
			}
			var scale int32 = 100
			if c.downPpsEma <= 30.0 {
				scale = 125
			} else if c.downPpsEma < 36.0 {
				frac := (36.0 - c.downPpsEma) / 6.0 // 0.0 at 36/s -> 1.0 at 30/s
				scale = 100 + int32(frac*25.0+0.5)
			}
			c.serverScalePct.Store(scale)
		} else if c.udpUpPps < 20.0 {
			// Back in lobby -> reset so the next EU match server self-calibrates fresh within 1 second!
			c.downEmaSeeded = false
			c.downPpsEma = 0
			c.serverScalePct.Store(100)
		}

		lagUs := c.schedLagPeakUs.Swap(0)
		if lagUs < 0 {
			lagUs = 0
		}
		c.schedLagPeakMs = int(lagUs / 1000)

		port, portPkts, srv := c.Upload.consumeLiveTopEndpoint()
		if port > 0 {
			c.topUdpPort = port
			c.topUdpPortPkts = portPkts
			c.topUdpServer = srv
		}
		c.topUpByteSizes = c.Upload.formatTopExactSizes(8)
		c.topDownByteSizes = c.Download.formatTopExactSizes(8)
		c.topUpBytesQuiet = c.Upload.formatTopQuietSizes(6)
		c.topUpBytesFight = c.Upload.formatTopFightSizes(6)
		c.topEchoBytes = formatTopFromHistogram(&c.echoTracker.echoExactSizes, 4, false)

		// v1.3.12 Fix: Align 10.0s window with Kotlin's 10.0s forensic slice AND retain completed 10s snapshot
		// for 3s after rollover so Kotlin NEVER reads a 0.5s scrap window!
		winDur := now.Sub(c.lastWinResetAt)
		if winDur >= 10000*time.Millisecond {
			winSec := winDur.Seconds()
			if winSec < 0.5 {
				winSec = 0.5
			}
			c.topUpBytes10s = c.Upload.formatTopWinSizes(4, true)
			c.topDownBytes10s = c.Download.formatTopWinSizes(4, true)
			c.upGapP50Ms, c.upGapP95Ms, _ = c.Upload.consumeGapPercentiles(true)
			c.downGapP50Ms, c.downGapP95Ms, _ = c.Download.consumeGapPercentiles(true)
			c.outUpGapP50Ms, c.outUpGapP95Ms, c.outUpMaxHoleMs, _ = c.Upload.consumeOutGapPercentiles(true)
			_, c.outDownGapP95Ms, c.outDownMaxHoleMs, _ = c.Download.consumeOutGapPercentiles(true)
			clumpWin := c.Upload.outClumpPktsWin.Swap(0)
			c.outUpClumpPerSec = float64(int((float64(clumpWin)/winSec)*10.0+0.5)) / 10.0
			dnDropWin := c.Download.droppedWin.Swap(0)
			c.downDropPerSec = float64(int((float64(dnDropWin)/winSec)*10.0+0.5)) / 10.0
			c.downSizeBands10s = c.Download.formatDownSizeBands10s(true)
			upDropMov := c.Upload.droppedLe130Win.Swap(0)
			upDropAct := c.Upload.droppedGt130Win.Swap(0)
			c.upDropMovPerSec = float64(int((float64(upDropMov)/winSec)*10.0+0.5)) / 10.0
			c.upDropActPerSec = float64(int((float64(upDropAct)/winSec)*10.0+0.5)) / 10.0
			echoCnt := c.echoTracker.echo50RttCount.Swap(0)
			echoSum := c.echoTracker.echo50RttSumMs.Swap(0)
			if echoCnt > 0 {
				c.echoRttMs = int((echoSum + echoCnt/2) / echoCnt)
			} else {
				c.echoRttMs = 0
			}
			holeEvents := c.echoTracker.reactHoleEvents.Swap(0)
			reactPkts := c.echoTracker.reactInWinPkts.Swap(0)
			c.srvReactDeltaPct = computeSrvReactDeltaPct(holeEvents, reactPkts, c.downUdpPps)
			c.hasCompletedWin = true
			c.lastWinResetAt = now
		} else if !c.hasCompletedWin || winDur >= 3000*time.Millisecond {
			if w := c.Upload.formatTopWinSizes(4, false); w != "" {
				c.topUpBytes10s = w
			}
			if w := c.Download.formatTopWinSizes(4, false); w != "" {
				c.topDownBytes10s = w
			}
			if p50, p95, n := c.Upload.consumeGapPercentiles(false); n >= 5 {
				c.upGapP50Ms, c.upGapP95Ms = p50, p95
			}
			if p50, p95, n := c.Download.consumeGapPercentiles(false); n >= 5 {
				c.downGapP50Ms, c.downGapP95Ms = p50, p95
			}
			if p50, p95, mh, n := c.Upload.consumeOutGapPercentiles(false); n >= 5 {
				c.outUpGapP50Ms, c.outUpGapP95Ms, c.outUpMaxHoleMs = p50, p95, mh
			}
			if _, p95, mh, n := c.Download.consumeOutGapPercentiles(false); n >= 5 {
				c.outDownGapP95Ms, c.outDownMaxHoleMs = p95, mh
			}
			if w := c.Download.formatDownSizeBands10s(false); w != "" {
				c.downSizeBands10s = w
			}
			if winSec := winDur.Seconds(); winSec >= 0.45 {
				clumpWin := c.Upload.outClumpPktsWin.Load()
				c.outUpClumpPerSec = float64(int((float64(clumpWin)/winSec)*10.0+0.5)) / 10.0
				dnDropWin := c.Download.droppedWin.Load()
				c.downDropPerSec = float64(int((float64(dnDropWin)/winSec)*10.0+0.5)) / 10.0
				upDropMov := c.Upload.droppedLe130Win.Load()
				upDropAct := c.Upload.droppedGt130Win.Load()
				c.upDropMovPerSec = float64(int((float64(upDropMov)/winSec)*10.0+0.5)) / 10.0
				c.upDropActPerSec = float64(int((float64(upDropAct)/winSec)*10.0+0.5)) / 10.0
			}
			echoCnt := c.echoTracker.echo50RttCount.Load()
			if echoCnt > 0 {
				echoSum := c.echoTracker.echo50RttSumMs.Load()
				c.echoRttMs = int((echoSum + echoCnt/2) / echoCnt)
			}
			holeEvents := c.echoTracker.reactHoleEvents.Load()
			if holeEvents >= 2 {
				reactPkts := c.echoTracker.reactInWinPkts.Load()
				c.srvReactDeltaPct = computeSrvReactDeltaPct(holeEvents, reactPkts, c.downUdpPps)
			}
		}

		uSumUs := c.Upload.delaySumUs.Swap(0)
		uCount := c.Upload.delayCount.Swap(0)
		uPeakUs := c.Upload.delayPeakUs.Swap(0)
		dnSumUs := c.Download.delaySumUs.Swap(0)
		dnCount := c.Download.delayCount.Swap(0)
		dnPeakUs := c.Download.delayPeakUs.Swap(0)

		var dSumUs, dCount, dPeakUs int64
		switch {
		case cfg.Enabled && !cfg.AsymmetricMode && cfg.Direction == "download":
			dSumUs, dCount, dPeakUs = dnSumUs, dnCount, dnPeakUs
		case cfg.Enabled && (cfg.AsymmetricMode || cfg.Direction == "" || cfg.Direction == "both"):
			dSumUs = uSumUs + dnSumUs
			dCount = uCount + dnCount
			dPeakUs = uPeakUs
			if dnPeakUs > dPeakUs {
				dPeakUs = dnPeakUs
			}
		default:
			dSumUs, dCount, dPeakUs = uSumUs, uCount, uPeakUs
		}
		if dCount > 0 {
			c.addedDelayAvgMs = int(((dSumUs / dCount) + 500) / 1000)
			c.addedDelayPeakMs = int((dPeakUs + 500) / 1000)
		} else {
			c.addedDelayAvgMs = 0
			c.addedDelayPeakMs = 0
		}
		c.lastDiagAt = now
	}

	// Evaluate Auto-Guard Anti-Adapt Hysteresis (kept off on v1.3.5 continuous presets, supported for custom use).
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
	topUpByteSizes := c.topUpByteSizes
	topDownByteSizes := c.topDownByteSizes
	topUpBytesQuiet := c.topUpBytesQuiet
	topUpBytesFight := c.topUpBytesFight
	topUpBytes10s := c.topUpBytes10s
	recent5sFight := c.recent5sFight
	upGapP50Ms := c.upGapP50Ms
	upGapP95Ms := c.upGapP95Ms
	downGapP50Ms := c.downGapP50Ms
	downGapP95Ms := c.downGapP95Ms
	outUpGapP50Ms := c.outUpGapP50Ms
	outUpGapP95Ms := c.outUpGapP95Ms
	outUpMaxHoleMs := c.outUpMaxHoleMs
	outUpClumpPerSec := c.outUpClumpPerSec
	topDownBytes10s := c.topDownBytes10s
	topEchoBytes := c.topEchoBytes
	downDropPerSec := c.downDropPerSec
	outDownGapP95Ms := c.outDownGapP95Ms
	outDownMaxHoleMs := c.outDownMaxHoleMs
	downSizeBands10s := c.downSizeBands10s
	upDropMovPerSec := c.upDropMovPerSec
	upDropActPerSec := c.upDropActPerSec
	echoRttMs := c.echoRttMs
	srvReactDeltaPct := c.srvReactDeltaPct
	rolling30 := c.rollingLoss30s
	rolling60 := c.rollingLoss60s
	schedLagMs := c.schedLagPeakMs
	cooling := c.autoGuardCooling.Load()
	activeScalePct := effectiveAdaptiveScalePct(cfg, int(c.serverScalePct.Load()))
	c.rateMu.Unlock()

	fightStrip3s, fightStripMaxCleanMs := c.Upload.formatFightStrip3s(now.UnixMilli())

	return Stats{
		Running:              running,
		ImpairmentActive:     cfg.Enabled,
		BlackoutActive:       cfg.Enabled && !cooling && cfg.Blackout && pulseOn,
		BufferStallActive:    cfg.Enabled && !cooling && cfg.BufferStall && pulseOn,
		PulsePhaseOn:         cfg.Enabled && !cooling && pulseOn,
		AutoGuardCooling:     cfg.Enabled && cooling,
		MorphPhase:           morphPhase,
		CombatGear:           combatGear,
		ServerScalePct:       activeScalePct,
		SchedLagPeakMs:       schedLagMs,
		PresetId:             cfg.PresetId,
		PresetName:           cfg.PresetName,
		RemainingRecoverMs:   remMs,
		TotalRecoverMs:       totalMs,
		PacketsUp:            c.Upload.packetsPassed.Load(),
		PacketsDown:          c.Download.packetsPassed.Load(),
		PacketsDroppedUp:     droppedUp,
		PacketsDroppedDown:   c.Download.packetsDropped.Load(),
		BytesUp:              bytesUp,
		BytesDown:            bytesDown,
		UpKbps:               upKbps,
		DownKbps:             downKbps,
		ActiveTcpConns:       c.activeTcp.Load(),
		ActiveUdpSessions:    c.activeUdp.Load(),
		UdpUpPps:             udpUpPps,
		DownUdpPps:           downUdpPps,
		TcpUpPps:             tcpUpPps,
		AvgUpPacketBytes:     avgUpBytes,
		AvgTcpPacketBytes:    avgTcpBytes,
		AddedDelayAvgMs:      delayAvgMs,
		AddedDelayPeakMs:     delayPeakMs,
		RollingLoss30s:       rolling30,
		RollingLoss60s:       rolling60,
		UdpSizeMicro:         c.Upload.udpSizeMicro.Load(),
		UdpSizeSub52:         c.Upload.udpSizeSub52.Load(),
		UdpSizeSub60:         c.Upload.udpSizeSub60.Load(),
		UdpSizeTiny:          c.Upload.udpSizeTiny.Load(),
		UdpSizeSmall:         c.Upload.udpSizeSmall.Load(),
		UdpSizeMed:           c.Upload.udpSizeMed.Load(),
		UdpSizeLarge:         c.Upload.udpSizeLarge.Load(),
		TopUpByteSizes:       topUpByteSizes,
		TopDownByteSizes:     topDownByteSizes,
		TopUpBytesQuiet:      topUpBytesQuiet,
		TopUpBytesFight:      topUpBytesFight,
		TopUpBytes10s:        topUpBytes10s,
		Recent5sFight:        recent5sFight,
		UpGapP50Ms:           upGapP50Ms,
		UpGapP95Ms:           upGapP95Ms,
		DownGapP50Ms:         downGapP50Ms,
		DownGapP95Ms:         downGapP95Ms,
		OutUpGapP50Ms:        outUpGapP50Ms,
		OutUpGapP95Ms:        outUpGapP95Ms,
		OutUpMaxHoleMs:       outUpMaxHoleMs,
		OutUpClumpPerSec:     outUpClumpPerSec,
		TopDownBytes10s:      topDownBytes10s,
		TopEchoBytes:         topEchoBytes,
		FightStrip3s:         fightStrip3s,
		FightStripMaxCleanMs: fightStripMaxCleanMs,
		DownDropPerSec:       downDropPerSec,
		OutDownGapP95Ms:      outDownGapP95Ms,
		OutDownMaxHoleMs:     outDownMaxHoleMs,
		DownSizeBands10s:     downSizeBands10s,
		UpDropMovPerSec:      upDropMovPerSec,
		UpDropActPerSec:      upDropActPerSec,
		ActivePhaseTag:       activePhaseTag,
		EchoRttMs:            echoRttMs,
		SrvReactDeltaPct:     srvReactDeltaPct,
		TopUdpPort:           topUdpPort,
		TopUdpPortPkts:       topUdpPortPkts,
		TopUdpServer:         topUdpServer,
	}
}
