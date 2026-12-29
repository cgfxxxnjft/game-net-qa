package main

import (
	"encoding/binary"
	"math/rand"
	"sort"
	"sync"
	"testing"
	"time"
)

// TestWireTapeMeasurePackV33Candidates runs Pack v32 vs Pack v33 Candidate 1 & Candidate 2
// through the live v1.3.11 ImpairmentController at BOTH:
//   - Up=50/s, Down=24/s (matching #148-#149 Srv #12/#14)
//   - Up=61/s, Down=45/s (matching GFX 60 FPS + fast server)
//
// NOTE: Strictly a wire tape-measure verifying our VPN emits the intended ms gaps, clean-window bounds,
// Sawtooth OOO snaps, and 100.0% untouched >=85B & 256+B Download snapshots; NOT proof of live TDM success!
func TestWireTapeMeasurePackV33Candidates(t *testing.T) {
	packV32Cfg := Config{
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
		PresetName:         "Pack v32 Baseline (BiDir 32-55B)",
	}

	// Candidate 1 (Primary Surgical Slot #10):
	// Tight Asymmetric Double-Tap (82/36/68/285ms +/-24ms, +0ms Upload, ~31.8% loss strictly <36% cliff,
	// ZERO 300ms+ aim-lag stalls, cuts clean OFF window from 385ms -> 285ms) + Stronger Surgical 32-84B
	// Download ACK/Control BiDir (100.0% untouched >=85B and 256+B visual snapshots!).
	cand1Cfg := Config{
		Enabled:            true,
		Blackout:           true,
		UdpOnly:            true,
		Direction:          "both",
		AsymmetricMode:     true,
		PulseOnMs:          82,
		DoubleTapGapMs:     36,
		DoubleTapOn2Ms:     68,
		PulseOffMs:         285,
		PulseJitterMs:      24,
		SymmetricOnJitter:  true,
		LayerPulseOnBase:   false,
		LossPercent:        0.0,
		BurstCorrelation:   0.0,
		DownMinPacketBytes: 32,
		DownMaxPacketBytes: 84,
		DownLossPercent:    38.0,
		DownBurstCorr:      70.0,
		DownJitterMs:       56,
		BimodalJitter:      true,
		SpikeProbPercent:   50.0,
		PresetId:           "all_traffic_195",
		PresetName:         "Pack v33 Cand 1: Tight AsymDbl + 32-84B BiDir",
	}

	// Candidate 2 (Distinct Mechanism / A-B Challenger):
	// Continuous Sawtooth Velocity-Warp (280ms/36ms, PreserveOrder=false -> 2-3/sec unseen-PacketId OOO cliffs,
	// ZERO clean OFF windows!) + Tight 84/190ms +/-26ms ALL-UDP Blackout + Strict 32-55B BiDir
	// (passes existing verify_pack.sh <=55B guard without any guard relaxation!).
	cand2Cfg := Config{
		Enabled:            true,
		Blackout:           true,
		UdpOnly:            true,
		Direction:          "both",
		AsymmetricMode:     true,
		PulseOnMs:          84,
		PulseOffMs:         190,
		PulseJitterMs:      26,
		SymmetricOnJitter:  true,
		LayerPulseOnBase:   true,
		WavePeriodMs:       280,
		WavePeakMs:         36,
		WaveShape:          "sawtooth",
		PreserveOrder:      false,
		LossPercent:        0.0,
		BurstCorrelation:   0.0,
		DownMinPacketBytes: 32,
		DownMaxPacketBytes: 55,
		DownLossPercent:    38.0,
		DownBurstCorr:      70.0,
		DownJitterMs:       56,
		BimodalJitter:      true,
		SpikeProbPercent:   50.0,
		PresetId:           "strong_ooo_0loss",
		PresetName:         "Pack v33 Cand 2: Sawtooth 280/36 + 84/190 + 32-55B",
	}

	type scenario struct {
		name         string
		cfg          Config
		upPps        int
		downPps      int
		maxUpDelayMs float64
	}

	scenarios := []scenario{
		{name: "Pack v32 @ Up50/Dn24", cfg: packV32Cfg, upPps: 50, downPps: 24, maxUpDelayMs: 2.0},
		{name: "Pack v32 @ Up61/Dn45", cfg: packV32Cfg, upPps: 61, downPps: 45, maxUpDelayMs: 2.0},
		{name: "Cand 1 (TightAsym+32-84B) @ Up50/Dn24", cfg: cand1Cfg, upPps: 50, downPps: 24, maxUpDelayMs: 2.0},
		{name: "Cand 1 (TightAsym+32-84B) @ Up61/Dn45", cfg: cand1Cfg, upPps: 61, downPps: 45, maxUpDelayMs: 2.0},
		{name: "Cand 2 (Sawtooth+32-55B) @ Up50/Dn24", cfg: cand2Cfg, upPps: 50, downPps: 24, maxUpDelayMs: 24.0},
		{name: "Cand 2 (Sawtooth+32-55B) @ Up61/Dn45", cfg: cand2Cfg, upPps: 61, downPps: 45, maxUpDelayMs: 24.0},
	}

	const durSec = 8

	for _, sc := range scenarios {
		type emitRec struct {
			t   time.Time
			seq uint32
		}
		var mu sync.Mutex
		var upEmits []emitRec
		var upDelaysMs []float64
		var dropTimes []time.Time

		// 4 Download size buckets: [0]=32-55B, [1]=56-84B, [2]=85-255B, [3]=256+B
		var dnSeen, dnPassed, dnDelayed [4]int
		dnBucket := func(sz int) int {
			switch {
			case sz <= 55:
				return 0
			case sz <= 84:
				return 1
			case sz <= 255:
				return 2
			default:
				return 3
			}
		}

		sentAtUp := make(map[uint32]time.Time, sc.upPps*durSec+32)
		sentAtDn := make(map[uint32]time.Time, sc.downPps*durSec+32)

		ctrl := NewImpairmentController(
			func(pkt []byte) {
				now := time.Now()
				seq := binary.BigEndian.Uint32(pkt[28:32])
				mu.Lock()
				upEmits = append(upEmits, emitRec{t: now, seq: seq})
				if st, ok := sentAtUp[seq]; ok {
					upDelaysMs = append(upDelaysMs, float64(now.Sub(st).Microseconds())/1000.0)
				}
				mu.Unlock()
			},
			func(pkt []byte) {
				now := time.Now()
				seq := binary.BigEndian.Uint32(pkt[28:32])
				b := dnBucket(len(pkt))
				mu.Lock()
				dnPassed[b]++
				if st, ok := sentAtDn[seq]; ok && now.Sub(st) > 5*time.Millisecond {
					dnDelayed[b]++
				}
				mu.Unlock()
			},
			nil,
		)
		ctrl.ApplyConfig(sc.cfg)

		upInterval := time.Second / time.Duration(sc.upPps)
		dnInterval := time.Second / time.Duration(sc.downPps)
		startT := time.Now()

		var wg sync.WaitGroup
		wg.Add(2)

		// Upload traffic (realistic #148-#149 byte mix)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewSource(42))
			ticker := time.NewTicker(upInterval)
			defer ticker.Stop()
			for i := 1; i <= sc.upPps*durSec; i++ {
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
				now := time.Now()
				mu.Lock()
				sentAtUp[uint32(i)] = now
				mu.Unlock()
				beforeDrop := ctrl.Upload.packetsDropped.Load()
				cfg, pulseOn, epoch := ctrl.GetConfigAndPulseEpoch()
				ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulseOn, epoch)
				if ctrl.Upload.packetsDropped.Load() > beforeDrop {
					mu.Lock()
					dropTimes = append(dropTimes, now)
					mu.Unlock()
				}
			}
		}()

		// Download traffic (realistic #148-#149 4-bucket mix: 16% 32-55B, 14% 56-84B, 35% 85-255B, 35% 256+B)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewSource(99))
			ticker := time.NewTicker(dnInterval)
			defer ticker.Stop()
			for i := 1; i <= sc.downPps*durSec; i++ {
				<-ticker.C
				u := rng.Float64()
				sz := 320
				switch {
				case u < 0.16:
					sz = 47 // 32-55B tiny ACK
				case u < 0.30:
					sz = 76 // 56-84B bundled ACK/control
				case u < 0.65:
					sz = 148 // 85-255B actor delta
				}
				pkt := makeWireTestUdpPkt(sz, 17500, 44123)
				binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
				b := dnBucket(sz)
				mu.Lock()
				sentAtDn[uint32(i)] = time.Now()
				dnSeen[b]++
				mu.Unlock()
				cfg, pulseOn, epoch := ctrl.GetConfigAndPulseEpoch()
				ctrl.Download.SubmitWithEpoch(pkt, cfg, pulseOn, epoch)
			}
		}()

		wg.Wait()
		time.Sleep(90 * time.Millisecond) // allow pending wave/jitter packets to drain
		st := ctrl.SnapshotStats(true)
		ctrl.Stop()

		mu.Lock()
		var upGaps []float64
		oooCount := 0
		var maxGap float64
		type gapEv struct {
			tMs float64
			gMs float64
		}
		var gapEvents []gapEv
		for i := 1; i < len(upEmits); i++ {
			g := float64(upEmits[i].t.Sub(upEmits[i-1].t).Microseconds()) / 1000.0
			upGaps = append(upGaps, g)
			if g > maxGap {
				maxGap = g
			}
			if upEmits[i].seq < upEmits[i-1].seq {
				oooCount++
			}
			gapEvents = append(gapEvents, gapEv{
				tMs: float64(upEmits[i].t.Sub(startT).Microseconds()) / 1000.0,
				gMs: g,
			})
		}

		// Max clean window (longest gap between consecutive Upload drops)
		var maxCleanMs float64
		for i := 1; i < len(dropTimes); i++ {
			cMs := float64(dropTimes[i].Sub(dropTimes[i-1]).Microseconds()) / 1000.0
			if cMs > maxCleanMs {
				maxCleanMs = cMs
			}
		}

		// Sliding 600ms & 350ms combat hit probabilities (every 20ms stride across interior)
		totalWin := 0
		hit75_600, hit2x75_600, hit75_350 := 0, 0, 0
		endMs := float64(durSec*1000) - 650.0
		for t0 := 150.0; t0 <= endMs; t0 += 20.0 {
			totalWin++
			c600, c350 := 0, 0
			for _, ev := range gapEvents {
				if ev.tMs >= t0 && ev.tMs <= t0+600.0 && ev.gMs >= 75.0 {
					c600++
					if ev.tMs <= t0+350.0 {
						c350++
					}
				}
			}
			if c600 >= 1 {
				hit75_600++
			}
			if c600 >= 2 {
				hit2x75_600++
			}
			if c350 >= 1 {
				hit75_350++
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
		upSent := sc.upPps * durSec
		upLossPct := 100.0 * float64(upSent-len(upEmits)) / float64(upSent)

		dropPct := func(b int) float64 {
			if dnSeen[b] == 0 {
				return 0
			}
			return 100.0 * float64(dnSeen[b]-dnPassed[b]) / float64(dnSeen[b])
		}
		p75_600 := 100.0 * float64(hit75_600) / float64(maxInt(1, totalWin))
		p2x75_600 := 100.0 * float64(hit2x75_600) / float64(maxInt(1, totalWin))
		p75_350 := 100.0 * float64(hit75_350) / float64(maxInt(1, totalWin))
		mu.Unlock()

		// Sort check only for logging; percentileMs copies internally
		_ = sort.Float64sAreSorted(upGaps)

		t.Logf("%-38s | UpL=%4.1f%% d=+%.1f/%.0fms | OutU p50=%2.0f p95=%3.0f p99=%3.0f max=%3.0fms | maxCln=%3.0fms | 350ms:%3.0f%% 600ms(>=75/2x):%3.0f/%3.0f%% OOO=%.1f/s | DnDrop[32-55:%4.1f%% 56-84:%4.1f%% 85-255:%3.1f%% 256+:%3.1f%%] Dn>=85Del=%d | StatsPing=+%dms(pk+%dms)",
			sc.name, upLossPct, upDelayAvg, upDelayMax,
			percentileMs(upGaps, 50), percentileMs(upGaps, 95), percentileMs(upGaps, 99), maxGap,
			maxCleanMs, p75_350, p75_600, p2x75_600, float64(oooCount)/float64(durSec),
			dropPct(0), dropPct(1), dropPct(2), dropPct(3), dnDelayed[2]+dnDelayed[3],
			st.AddedDelayAvgMs, st.AddedDelayPeakMs,
		)

		// HARD SAFETY INVARIANTS (ZERO EXCEPTIONS!):
		// 1. 100.0% ZERO touch on >=85B and 256+B Download visual snapshots!
		if dnPassed[2] != dnSeen[2] || dnPassed[3] != dnSeen[3] || dnDelayed[2] != 0 || dnDelayed[3] != 0 {
			t.Fatalf("%s VIOLATED >=85B/256+B Download safety: 85-255=%d/%d(del=%d) 256+=%d/%d(del=%d)",
				sc.name, dnPassed[2], dnSeen[2], dnDelayed[2], dnPassed[3], dnSeen[3], dnDelayed[3])
		}
		// 2. ZERO 300ms+ Team-B aim-lag upload stalls!
		if maxGap >= 250.0 {
			t.Fatalf("%s VIOLATED <250ms max upload wire hole safety: max=%.1fms", sc.name, maxGap)
		}
		// 3. Strictly below the 38% upload bullet-eating cliff!
		if upLossPct >= 38.0 {
			t.Fatalf("%s VIOLATED <38%% upload loss ceiling: %.1f%%", sc.name, upLossPct)
		}
		// 4. Upload added delay within scenario budget!
		if upDelayAvg > sc.maxUpDelayMs {
			t.Fatalf("%s VIOLATED upload delay budget %.1fms: got +%.2fms", sc.name, sc.maxUpDelayMs, upDelayAvg)
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
