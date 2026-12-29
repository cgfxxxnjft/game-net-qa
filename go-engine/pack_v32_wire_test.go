package main

import (
	"encoding/binary"
	"math/rand"
	"sort"
	"sync"
	"testing"
	"time"
)

func makeWireTestUdpPkt(totalLen int, srcPort, dstPort uint16) []byte {
	if totalLen < 28 {
		totalLen = 28
	}
	pkt := make([]byte, totalLen)
	pkt[0] = 0x45
	binary.BigEndian.PutUint16(pkt[2:4], uint16(totalLen))
	pkt[8] = 64
	pkt[9] = 17 // UDP
	copy(pkt[12:16], []byte{10, 0, 0, 2})
	copy(pkt[16:20], []byte{198, 51, 100, 10}) // RFC 5737 TEST-NET-2 (non-routable dummy)
	binary.BigEndian.PutUint16(pkt[20:22], srcPort)
	binary.BigEndian.PutUint16(pkt[22:24], dstPort)
	binary.BigEndian.PutUint16(pkt[24:26], uint16(totalLen-20))
	return pkt
}

func percentileMs(vals []float64, q float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	idx := int(float64(len(cp)) * q / 100.0)
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

// TestWireTapeMeasurePackV32Candidates measures the exact wire output of v1.3.11 ImpairmentController
// under real GFX-locked 61 pps Upload + 23 pps (slow) / 56 pps (fast) Download traffic.
// NOTE: Strictly a wire tape-measure proving our VPN emits the intended ms gaps & 0% 256+B snapshot touch;
// NOT a substitute for live TDM validation!
func TestWireTapeMeasurePackV32Candidates(t *testing.T) {
	type scenario struct {
		name    string
		cfg     Config
		downPps int
	}

	candACfg := Config{
		Enabled:           true,
		Blackout:          true,
		UdpOnly:           true,
		Direction:         "upload",
		PulseOnMs:         78,
		DoubleTapGapMs:    48,
		DoubleTapOn2Ms:    84,
		PulseOffMs:        385,
		PulseJitterMs:     22,
		SymmetricOnJitter: true,
		LayerPulseOnBase:  true,
		LossPercent:       4.0,
		BurstCorrelation:  0.0,
		PresetId:          "all_traffic_195",
		PresetName:        "Pack v32 Cand A: 60FPS Layered DblTap ALL",
	}

	candBCfg := Config{
		Enabled:            true,
		Blackout:           true,
		UdpOnly:            true,
		Direction:          "both",
		AsymmetricMode:     true,
		PulseOnMs:          78,
		DoubleTapGapMs:     48,
		DoubleTapOn2Ms:     84,
		PulseOffMs:         385,
		PulseJitterMs:      22,
		SymmetricOnJitter:  true,
		LayerPulseOnBase:   true,
		LossPercent:        4.0,
		BurstCorrelation:   0.0,
		DownMinPacketBytes: 32,
		DownMaxPacketBytes: 55,
		DownLossPercent:    32.0,
		DownBurstCorr:      65.0,
		DownJitterMs:       48,
		BimodalJitter:      true,
		SpikeProbPercent:   45.0,
		PresetId:           "all_traffic_195",
		PresetName:         "Pack v32 Cand B: BiDir Tiny-ACK + DblTap ALL",
	}

	packV31Slot10 := Config{
		Enabled:          true,
		UdpOnly:          true,
		Direction:        "upload",
		LossPercent:      30.0,
		BurstCorrelation: 78.0,
		PresetId:         "all_traffic_195",
		PresetName:       "Pack v31 #10 GE 30/78 ALL",
	}

	packV8Slot7 := Config{
		Enabled:           true,
		Blackout:          true,
		UdpOnly:           true,
		Direction:         "upload",
		PulseOnMs:         75,
		PulseOffMs:        165,
		PulseJitterMs:     30,
		SymmetricOnJitter: true,
		PresetId:          "classic_v8_7_exact",
		PresetName:        "Pack v8 #7 (75/165±30 ALL)",
	}

	scenarios := []scenario{
		{name: "Pack v31 #10 (GE 30/78 ALL) @ Up61/Dn56", cfg: packV31Slot10, downPps: 56},
		{name: "Pack v8 #7 (75/165±30 ALL) @ Up61/Dn56", cfg: packV8Slot7, downPps: 56},
		{name: "Cand A (Up-Only Layered DblTap) @ Up61/Dn56", cfg: candACfg, downPps: 56},
		{name: "Cand B (BiDir 32-55B + DblTap) @ Up61/Dn56", cfg: candBCfg, downPps: 56},
		{name: "Cand B (BiDir 32-55B + DblTap) @ Up61/Dn23", cfg: candBCfg, downPps: 23},
	}

	const durSec = 6
	const upPps = 61

	for _, sc := range scenarios {
		var mu sync.Mutex
		var upTimes []time.Time
		var upDelaysMs []float64
		var downAckTimes []time.Time
		var downBigSeen, downBigPassed int
		var downBigDelayed int
		var downAckSeen, downAckPassed int

		sentAtUp := make(map[uint32]time.Time, upPps*durSec+32)
		sentAtDn := make(map[uint32]time.Time, sc.downPps*durSec+32)

		ctrl := NewImpairmentController(
			func(pkt []byte) {
				now := time.Now()
				seq := binary.BigEndian.Uint32(pkt[28:32])
				mu.Lock()
				upTimes = append(upTimes, now)
				if st, ok := sentAtUp[seq]; ok {
					upDelaysMs = append(upDelaysMs, float64(now.Sub(st).Microseconds())/1000.0)
				}
				mu.Unlock()
			},
			func(pkt []byte) {
				now := time.Now()
				seq := binary.BigEndian.Uint32(pkt[28:32])
				mu.Lock()
				if len(pkt) >= 56 {
					downBigPassed++
					if st, ok := sentAtDn[seq]; ok && now.Sub(st) > 5*time.Millisecond {
						downBigDelayed++
					}
				} else {
					downAckPassed++
					downAckTimes = append(downAckTimes, now)
				}
				mu.Unlock()
			},
			nil,
		)
		ctrl.ApplyConfig(sc.cfg)

		rng := rand.New(rand.NewSource(42))
		upInterval := time.Second / time.Duration(upPps)
		dnInterval := time.Second / time.Duration(sc.downPps)

		var wg sync.WaitGroup
		wg.Add(2)
		// Upload emitter (61 pps: 45B/105B/180B/300B mix matching #141-#143)
		go func() {
			defer wg.Done()
			ticker := time.NewTicker(upInterval)
			defer ticker.Stop()
			for i := 1; i <= upPps*durSec; i++ {
				<-ticker.C
				sz := 45
				u := rng.Float64()
				switch {
				case u < 0.03:
					sz = 300
				case u < 0.08:
					sz = 180
				case u < 0.38:
					sz = 105
				}
				pkt := makeWireTestUdpPkt(sz, 44123, 17500)
				binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
				mu.Lock()
				sentAtUp[uint32(i)] = time.Now()
				mu.Unlock()
				cfg, pulseOn, epoch := ctrl.GetConfigAndPulseEpoch()
				ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulseOn, epoch)
			}
		}()

		// Download emitter (23 or 56 pps: 18% 36-50B ACKs, 82% 76B/320B snapshots)
		go func() {
			defer wg.Done()
			rngDn := rand.New(rand.NewSource(99))
			ticker := time.NewTicker(dnInterval)
			defer ticker.Stop()
			for i := 1; i <= sc.downPps*durSec; i++ {
				<-ticker.C
				u := rngDn.Float64()
				sz := 320
				if u < 0.18 {
					sz = 47 // 32..55B tiny ACK
				} else if u < 0.35 {
					sz = 76 // 74..76B control/ping
				}
				pkt := makeWireTestUdpPkt(sz, 17500, 44123)
				binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
				mu.Lock()
				sentAtDn[uint32(i)] = time.Now()
				if sz >= 56 {
					downBigSeen++
				} else {
					downAckSeen++
				}
				mu.Unlock()
				cfg, pulseOn, epoch := ctrl.GetConfigAndPulseEpoch()
				ctrl.Download.SubmitWithEpoch(pkt, cfg, pulseOn, epoch)
			}
		}()

		wg.Wait()
		time.Sleep(80 * time.Millisecond) // allow any pending 48ms download jitter packets to drain
		st := ctrl.SnapshotStats(true)
		ctrl.Stop()

		mu.Lock()
		var upGaps []float64
		for i := 1; i < len(upTimes); i++ {
			upGaps = append(upGaps, float64(upTimes[i].Sub(upTimes[i-1]).Microseconds())/1000.0)
		}
		var maxGap float64
		h100 := 0
		for _, g := range upGaps {
			if g > maxGap {
				maxGap = g
			}
			if g >= 100.0 {
				h100++
			}
		}
		var upDelaySum, upDelayMax float64
		for _, d := range upDelaysMs {
			upDelaySum += d
			if d > upDelayMax {
				upDelayMax = d
			}
		}
		upDelayAvg := 0.0
		if len(upDelaysMs) > 0 {
			upDelayAvg = upDelaySum / float64(len(upDelaysMs))
		}
		upSent := upPps * durSec
		upLossPct := 100.0 * float64(upSent-len(upTimes)) / float64(upSent)
		ackLossPct := 0.0
		if downAckSeen > 0 {
			ackLossPct = 100.0 * float64(downAckSeen-downAckPassed) / float64(downAckSeen)
		}
		mu.Unlock()

		t.Logf("%-44s | UpLoss=%4.1f%% UpDelayAvg=+%.2fms(pk+%.1fms) | WireGap p50=%3.0f p95=%3.0f p99=%3.0f max=%3.0fms >=100ms=%.2f/s | Dn>=56B=%d/%d(delayed=%d) Dn32-55B_Loss=%4.1f%% | StatsAddedPing=+%dms(pk+%dms)",
			sc.name, upLossPct, upDelayAvg, upDelayMax,
			percentileMs(upGaps, 50), percentileMs(upGaps, 95), percentileMs(upGaps, 99), maxGap,
			float64(h100)/float64(durSec),
			downBigPassed, downBigSeen, downBigDelayed, ackLossPct,
			st.AddedDelayAvgMs, st.AddedDelayPeakMs,
		)

		// Hard invariants: ZERO 256+B / >=56B download drops or delays, ZERO upload delay bloat!
		if downBigPassed != downBigSeen || downBigDelayed != 0 {
			t.Fatalf("%s VIOLATED >=56B Download safety: passed=%d/%d delayed=%d", sc.name, downBigPassed, downBigSeen, downBigDelayed)
		}
		if upDelayAvg > 2.0 {
			t.Fatalf("%s VIOLATED +0ms Upload delay invariant: avg=+%.2fms", sc.name, upDelayAvg)
		}
		if upLossPct > 38.0 {
			t.Fatalf("%s VIOLATED <38%% Upload loss safety ceiling: %.1f%%", sc.name, upLossPct)
		}
	}
}
