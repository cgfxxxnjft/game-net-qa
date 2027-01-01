package main

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"
)

func makeV1313UdpPkt(totalLen int, tag byte, seq uint16) []byte {
	if totalLen < 32 {
		totalLen = 32
	}
	pkt := make([]byte, totalLen)
	pkt[0] = 0x45
	binary.BigEndian.PutUint16(pkt[2:4], uint16(totalLen))
	pkt[8] = 64
	pkt[9] = 17 // UDP
	// Synthetic RFC-5737 test IPv4s (never real IPs)
	copy(pkt[12:16], []byte{192, 0, 2, 10})
	copy(pkt[16:20], []byte{198, 51, 100, 20})
	binary.BigEndian.PutUint16(pkt[20:22], 45000)
	binary.BigEndian.PutUint16(pkt[22:24], 10494)
	binary.BigEndian.PutUint16(pkt[24:26], uint16(totalLen-20))
	pkt[28] = tag
	binary.BigEndian.PutUint16(pkt[29:31], seq)
	return pkt
}

func submitUpV1313(ctrl *ImpairmentController, pkt []byte) {
	ec, pOn, ep := ctrl.GetConfigAndPulseEpoch()
	ctrl.Upload.SubmitWithEpoch(pkt, ec, pOn, ep)
}

func submitDnV1313(ctrl *ImpairmentController, pkt []byte) {
	ec, pOn, ep := ctrl.GetConfigAndPulseEpoch()
	ctrl.Download.SubmitWithEpoch(pkt, ec, pOn, ep)
}

func TestV1313VelocityWhipOOOJumpsZeroLoss(t *testing.T) {
	var mu sync.Mutex
	var movSeqs []uint16
	var movDelaysMs []float64
	var actRecvd, actDelayed int
	sendAt := make(map[uint16]time.Time)
	actAt := make(map[uint16]time.Time)

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			now := time.Now()
			if len(pkt) < 31 {
				return
			}
			tag := pkt[28]
			seq := binary.BigEndian.Uint16(pkt[29:31])
			mu.Lock()
			if tag == 'M' {
				movSeqs = append(movSeqs, seq)
				if st, ok := sendAt[seq]; ok {
					movDelaysMs = append(movDelaysMs, float64(now.Sub(st).Microseconds())/1000.0)
				}
			} else if tag == 'A' {
				actRecvd++
				if st, ok := actAt[seq]; ok && now.Sub(st) > 10*time.Millisecond {
					actDelayed++
				}
			}
			mu.Unlock()
		},
		func([]byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:          true,
		UdpOnly:          true,
		Direction:        "upload",
		MaxPacketBytes:   130,
		VelocityWhipMode: true,
		PreserveOrder:    false,
		WhipStretchPkts:  8,
		WhipStepMs:       18,
		WhipCleanMs:      220,
		MaxAddedDelayMs:  165,
		PresetId:         "strong_ooo_0loss",
		PresetName:       "Whip-OOO",
	})

	const totalMov = 120
	const totalAct = 12
	var aSeq uint16
	for i := uint16(1); i <= totalMov; i++ {
		now := time.Now()
		mu.Lock()
		sendAt[i] = now
		mu.Unlock()
		submitUpV1313(ctrl, makeV1313UdpPkt(48, 'M', i))
		if i%10 == 0 {
			aSeq++
			mu.Lock()
			actAt[aSeq] = time.Now()
			mu.Unlock()
			submitUpV1313(ctrl, makeV1313UdpPkt(160, 'A', aSeq))
		}
		time.Sleep(16 * time.Millisecond)
	}
	time.Sleep(240 * time.Millisecond)

	st := ctrl.SnapshotStats(true)
	if st.ActivePhaseTag != "Whip-OOO" {
		t.Fatalf("expected ActivePhaseTag Whip-OOO, got %q", st.ActivePhaseTag)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(movSeqs) != totalMov {
		t.Fatalf("VelocityWhip OOO must have 0%% loss: sent=%d got=%d", totalMov, len(movSeqs))
	}
	if actRecvd != totalAct || actDelayed != 0 {
		t.Fatalf(">130B bullets must be 100%% +0ms clean: recvd=%d/%d delayed=%d", actRecvd, totalAct, actDelayed)
	}
	oooCount := 0
	var maxDelay float64
	for i := 1; i < len(movSeqs); i++ {
		if movSeqs[i] < movSeqs[i-1] {
			oooCount++
		}
	}
	for _, d := range movDelaysMs {
		if d > maxDelay {
			maxDelay = d
		}
	}
	if oooCount < 4 {
		t.Fatalf("expected genuine OOO jump-snaps (>=4 inversions), got %d", oooCount)
	}
	if maxDelay > 210 {
		t.Fatalf("expected bounded max delay <=210ms (cap 165ms + sched), got %.1fms", maxDelay)
	}
	t.Logf("Whip-OOO VERIFIED: 0%% loss (%d/%d), >130B=%d/%d(del=0), OOO_jumps=%d, maxDelay=%.1fms, tag=%s",
		len(movSeqs), totalMov, actRecvd, totalAct, oooCount, maxDelay, st.ActivePhaseTag)
}

func TestV1313VelocityWhipInOrderHoldSnapZeroLoss(t *testing.T) {
	var mu sync.Mutex
	var movSeqs []uint16
	var movTimes []time.Time
	var actRecvd, actDelayed int
	actAt := make(map[uint16]time.Time)

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			now := time.Now()
			if len(pkt) < 31 {
				return
			}
			tag := pkt[28]
			seq := binary.BigEndian.Uint16(pkt[29:31])
			mu.Lock()
			if tag == 'M' {
				movSeqs = append(movSeqs, seq)
				movTimes = append(movTimes, now)
			} else if tag == 'A' {
				actRecvd++
				if st, ok := actAt[seq]; ok && now.Sub(st) > 10*time.Millisecond {
					actDelayed++
				}
			}
			mu.Unlock()
		},
		func([]byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:          true,
		UdpOnly:          true,
		Direction:        "upload",
		MaxPacketBytes:   130,
		VelocityWhipMode: true,
		PreserveOrder:    true,
		WhipStretchPkts:  9,
		WhipStepMs:       18,
		WhipCleanMs:      260,
		MaxAddedDelayMs:  165,
		PresetId:         "new_deep_wall_130_ctrl",
		PresetName:       "Whip-Hold",
	})

	const totalMov = 100
	var aSeq uint16
	for i := uint16(1); i <= totalMov; i++ {
		submitUpV1313(ctrl, makeV1313UdpPkt(48, 'M', i))
		if i%10 == 0 {
			aSeq++
			mu.Lock()
			actAt[aSeq] = time.Now()
			mu.Unlock()
			submitUpV1313(ctrl, makeV1313UdpPkt(160, 'A', aSeq))
		}
		time.Sleep(16 * time.Millisecond)
	}
	time.Sleep(240 * time.Millisecond)

	st := ctrl.SnapshotStats(true)
	if st.ActivePhaseTag != "Whip-Hold" {
		t.Fatalf("expected ActivePhaseTag Whip-Hold, got %q", st.ActivePhaseTag)
	}

	// Verify switching back to Normal flushes cleanly with zero trapped packets.
	ctrl.ApplyConfig(Config{Enabled: false, PresetId: "normal", PresetName: "Normal"})

	mu.Lock()
	defer mu.Unlock()
	if len(movSeqs) != totalMov {
		t.Fatalf("Whip-Hold must have 0%% loss: sent=%d got=%d", totalMov, len(movSeqs))
	}
	if actRecvd != int(aSeq) || actDelayed != 0 {
		t.Fatalf(">130B bullets must be 100%% +0ms clean: recvd=%d/%d delayed=%d", actRecvd, aSeq, actDelayed)
	}
	for i := 1; i < len(movSeqs); i++ {
		if movSeqs[i] < movSeqs[i-1] {
			t.Fatalf("Whip-Hold (PreserveOrder=true) must stay 100%% in-order: seq %d after %d", movSeqs[i], movSeqs[i-1])
		}
	}
	clumps := 0
	var maxGapMs float64
	for i := 1; i < len(movTimes); i++ {
		dt := float64(movTimes[i].Sub(movTimes[i-1]).Microseconds()) / 1000.0
		if dt <= 4.0 {
			clumps++
		}
		if dt > maxGapMs {
			maxGapMs = dt
		}
	}
	if clumps < 8 {
		t.Fatalf("expected real multi-packet whip-snap clumps (>=8 packets <=4ms apart), got %d", clumps)
	}
	if maxGapMs < 95.0 {
		t.Fatalf("expected real hold-snap gap >=95ms, got %.1fms", maxGapMs)
	}
	t.Logf("Whip-Hold VERIFIED: 0%% loss (%d/%d), 100%% in-order, clumps=%d, maxGap=%.1fms, >130B=%d/%d(del=0)",
		len(movSeqs), totalMov, clumps, maxGapMs, actRecvd, aSeq)
}

func TestV1313FightBurstWalkVsCombatAndCooldown(t *testing.T) {
	// Test both Drop mode (VelocityWhipMode=false) and 0%-Loss Hold-Snap mode (VelocityWhipMode=true).
	for _, zeroLoss := range []bool{false, true} {
		name := "Drop"
		if zeroLoss {
			name = "ZeroLossHold"
		}
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var movEmit []time.Time
			var actRecvd, actDelayed int
			actAt := make(map[uint16]time.Time)

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					now := time.Now()
					if len(pkt) < 31 {
						return
					}
					tag := pkt[28]
					seq := binary.BigEndian.Uint16(pkt[29:31])
					mu.Lock()
					if tag == 'M' {
						movEmit = append(movEmit, now)
					} else if tag == 'A' {
						actRecvd++
						if st, ok := actAt[seq]; ok && now.Sub(st) > 10*time.Millisecond {
							actDelayed++
						}
					}
					mu.Unlock()
				},
				func([]byte) {},
				nil,
			)
			defer ctrl.Stop()

			ctrl.ApplyConfig(Config{
				Enabled:           true,
				UdpOnly:           true,
				Direction:         "upload",
				MaxPacketBytes:    130,
				FightBurstMode:    true,
				VelocityWhipMode:  zeroLoss,
				FightTriggerGt130: 4,
				FightBurstOnMs:    185,
				FightCooldownMs:   900,
				HardMaxHoleMs:     235,
				PresetId:          "all_traffic_195",
				PresetName:        "FightBurst",
			})

			// Phase 1: Walking (600ms, only 1 sparse >130B packet -> MUST stay 0% drop, +0ms!)
			var seq, aSeq uint16
			for i := 0; i < 36; i++ {
				seq++
				submitUpV1313(ctrl, makeV1313UdpPkt(48, 'M', seq))
				if i == 15 {
					aSeq++
					mu.Lock()
					actAt[aSeq] = time.Now()
					mu.Unlock()
					submitUpV1313(ctrl, makeV1313UdpPkt(160, 'A', aSeq))
				}
				time.Sleep(16 * time.Millisecond)
			}
			mu.Lock()
			walkRecvd := len(movEmit)
			mu.Unlock()
			if walkRecvd != 36 {
				t.Fatalf("%s walking must have 0 drops / 0 holds: got %d/36", name, walkRecvd)
			}

			// Phase 2: Gunfight spike (5 >130B packets inside 200ms -> MUST arm FightBurst!)
			for i := 0; i < 35; i++ {
				if i < 5 {
					aSeq++
					mu.Lock()
					actAt[aSeq] = time.Now()
					mu.Unlock()
					submitUpV1313(ctrl, makeV1313UdpPkt(160, 'A', aSeq))
				}
				seq++
				submitUpV1313(ctrl, makeV1313UdpPkt(48, 'M', seq))
				time.Sleep(16 * time.Millisecond)
			}
			time.Sleep(240 * time.Millisecond)

			st := ctrl.SnapshotStats(true)
			mu.Lock()
			defer mu.Unlock()
			if actRecvd != int(aSeq) || actDelayed != 0 {
				t.Fatalf("%s >130B gunfire must be 100%% +0ms clean: %d/%d delayed=%d", name, actRecvd, aSeq, actDelayed)
			}
			var maxGapMs float64
			for i := 1; i < len(movEmit); i++ {
				dt := float64(movEmit[i].Sub(movEmit[i-1]).Microseconds()) / 1000.0
				if dt > maxGapMs {
					maxGapMs = dt
				}
			}
			if maxGapMs < 130.0 {
				t.Fatalf("%s fight spike must fire >=130ms displacement burst, got maxGap=%.1fms", name, maxGapMs)
			}
			if zeroLoss {
				if len(movEmit) != int(seq) {
					t.Fatalf("ZeroLossHold must drop 0 packets: got %d/%d", len(movEmit), seq)
				}
			} else {
				dropped := int(seq) - len(movEmit)
				if dropped < 5 {
					t.Fatalf("Drop FightBurst must drop >=5 movement packets during burst, got %d", dropped)
				}
			}
			t.Logf("FightBurst-%s VERIFIED: walk=36/36 clean, maxFightGap=%.1fms, emitted=%d/%d, >130B=%d/%d(del=0), tag=%s",
				name, maxGapMs, len(movEmit), seq, actRecvd, aSeq, st.ActivePhaseTag)
		})
	}
}

func TestV1313HardMaxHoleMsPreventsFreezeGluing(t *testing.T) {
	var mu sync.Mutex
	var emitTimes []time.Time
	ctrl := NewImpairmentController(
		func(pkt []byte) {
			mu.Lock()
			emitTimes = append(emitTimes, time.Now())
			mu.Unlock()
		},
		func([]byte) {},
		nil,
	)
	defer ctrl.Stop()

	// Extreme 100% blackout with HardMaxHoleMs=150ms MUST force-pass packets so silence never glues into 400ms+!
	ctrl.ApplyConfig(Config{
		Enabled:       true,
		UdpOnly:       true,
		Direction:     "upload",
		Blackout:      true,
		PulseOnMs:     0,
		PulseOffMs:    0,
		HardMaxHoleMs: 150,
		PresetId:      "cap_test",
		PresetName:    "CapTest",
	})

	// Seed one emitted packet before blackout starts (simulate active match stream).
	ctrl.Upload.emitPacket(makeV1313UdpPkt(48, 'M', 1))
	time.Sleep(16 * time.Millisecond)

	for i := uint16(2); i <= 45; i++ {
		submitUpV1313(ctrl, makeV1313UdpPkt(48, 'M', i))
		time.Sleep(16 * time.Millisecond)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(emitTimes) < 4 {
		t.Fatalf("HardMaxHoleMs=150ms must force-pass periodic safety packets during continuous blackout, got %d emits", len(emitTimes))
	}
	var maxGapMs float64
	for i := 1; i < len(emitTimes); i++ {
		dt := float64(emitTimes[i].Sub(emitTimes[i-1]).Microseconds()) / 1000.0
		if dt > maxGapMs {
			maxGapMs = dt
		}
	}
	if maxGapMs > 200.0 {
		t.Fatalf("HardMaxHoleMs=150ms must prevent >200ms freezes, got maxGap=%.1fms", maxGapMs)
	}
	t.Logf("HardMaxHoleMs VERIFIED: emits=%d during 700ms 100%% blackout, maxGap=%.1fms (cap 150ms)", len(emitTimes), maxGapMs)
}

func TestWireTapeMeasurePackV41(t *testing.T) {
	raw, err := os.ReadFile("../handoff/pack_v41_ai_profiles.json")
	if err != nil {
		t.Fatalf("read pack_v41_ai_profiles.json: %v", err)
	}
	var pack struct {
		Presets []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Config Config `json:"config"`
		} `json:"presets"`
	}
	if err := json.Unmarshal(raw, &pack); err != nil {
		t.Fatalf("unmarshal pack_v41: %v", err)
	}
	if len(pack.Presets) != 10 {
		t.Fatalf("expected 10 presets, got %d", len(pack.Presets))
	}

	for _, idx := range []int{4, 5, 6, 8, 9} {
		p := pack.Presets[idx]
		var mu sync.Mutex
		var movEmit []time.Time
		var movSeqs []uint16
		var actSent, actRecvd, actDelayed int
		var dnSent, dnRecvd int
		actAt := make(map[uint16]time.Time)

		ctrl := NewImpairmentController(
			func(pkt []byte) {
				now := time.Now()
				if len(pkt) < 31 {
					return
				}
				tag := pkt[28]
				seq := binary.BigEndian.Uint16(pkt[29:31])
				mu.Lock()
				if tag == 'M' {
					movEmit = append(movEmit, now)
					movSeqs = append(movSeqs, seq)
				} else if tag == 'A' {
					actRecvd++
					if st, ok := actAt[seq]; ok && now.Sub(st) > 10*time.Millisecond {
						actDelayed++
					}
				}
				mu.Unlock()
			},
			func(pkt []byte) {
				mu.Lock()
				dnRecvd++
				mu.Unlock()
			},
			nil,
		)

		ctrl.ApplyConfig(p.Config)
		// Simulate 2.2s of 60Hz gameplay with 1 real gunfight spike in the middle + 30Hz Download.
		const totalTicks = 132
		var aSeq uint16
		for tick := 1; tick <= totalTicks; tick++ {
			submitUpV1313(ctrl, makeV1313UdpPkt(48, 'M', uint16(tick)))
			// Fire 6 >130B combat packets during ticks 35..55 to trigger FightBurst cleanly.
			if tick >= 35 && tick <= 55 && tick%4 == 3 {
				aSeq++
				actSent++
				mu.Lock()
				actAt[aSeq] = time.Now()
				mu.Unlock()
				submitUpV1313(ctrl, makeV1313UdpPkt(160, 'A', aSeq))
			}
			if tick%2 == 0 {
				dnSent++
				submitDnV1313(ctrl, makeV1313UdpPkt(260, 'D', uint16(tick)))
			}
			time.Sleep(16 * time.Millisecond)
		}
		time.Sleep(240 * time.Millisecond)
		st := ctrl.SnapshotStats(true)
		ctrl.Stop()

		mu.Lock()
		var maxGapMs float64
		for i := 1; i < len(movEmit); i++ {
			dt := float64(movEmit[i].Sub(movEmit[i-1]).Microseconds()) / 1000.0
			if dt > maxGapMs {
				maxGapMs = dt
			}
		}
		oooJumps := 0
		for i := 1; i < len(movSeqs); i++ {
			if movSeqs[i] < movSeqs[i-1] {
				oooJumps++
			}
		}
		movGot := len(movEmit)
		mu.Unlock()

		if actRecvd != actSent || actDelayed != 0 {
			t.Fatalf("Slot #%d (%s): >130B bullets MUST be 100%% +0ms clean, got %d/%d delayed=%d",
				idx+1, p.Name, actRecvd, actSent, actDelayed)
		}
		if dnRecvd != dnSent {
			t.Fatalf("Slot #%d (%s): Download 260B visuals MUST be 100%% untouched, got %d/%d",
				idx+1, p.Name, dnRecvd, dnSent)
		}
		if idx == 4 || idx == 5 || idx == 8 {
			if movGot != totalTicks {
				t.Fatalf("Slot #%d (%s): 0%%-loss mode dropped packets (%d/%d)", idx+1, p.Name, movGot, totalTicks)
			}
		}
		if idx == 8 {
			if oooJumps < 6 || maxGapMs < 28.0 {
				t.Fatalf("Slot #%d (%s): Whip-OOO expected >=6 OOO jumps & >=28ms half-speed stretch, got jumps=%d maxGap=%.1fms",
					idx+1, p.Name, oooJumps, maxGapMs)
			}
		} else if maxGapMs < 95.0 {
			t.Fatalf("Slot #%d (%s): expected real displacement gap >=95ms, got %.1fms", idx+1, p.Name, maxGapMs)
		}
		t.Logf("Pack v41 #%d (%s): mov=%d/%d | >130B=%d/%d(del=0) | Dn260B=%d/%d | maxMovGap=%.1fms | oooJumps=%d | StatsPing=+%dms(pk+%dms) | Tag=%s",
			idx+1, p.Name, movGot, totalTicks, actRecvd, actSent, dnRecvd, dnSent, maxGapMs, oooJumps, st.AddedDelayAvgMs, st.AddedDelayPeakMs, st.ActivePhaseTag)
	}
}
