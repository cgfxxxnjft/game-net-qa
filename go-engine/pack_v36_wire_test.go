package main

import (
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"
)

type packV36File struct {
	Presets []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Config Config `json:"config"`
	} `json:"presets"`
}

func TestWireTapeMeasurePackV36_Zero300msGapAndZeroVisualStutter(t *testing.T) {
	raw, err := os.ReadFile("../handoff/pack_v36_ai_profiles.json")
	if err != nil {
		t.Fatalf("read pack_v36_ai_profiles.json: %v", err)
	}
	var pack packV36File
	if err := json.Unmarshal(raw, &pack); err != nil {
		t.Fatalf("unmarshal pack_v36: %v", err)
	}
	if len(pack.Presets) != 10 {
		t.Fatalf("expected 10 presets, got %d", len(pack.Presets))
	}

	// Test all 5 active Pack v36 slots (#5, #6, #7, #9, #10 -> indices 4, 5, 6, 8, 9)
	slots := []int{4, 5, 6, 8, 9}
	for _, idx := range slots {
		p := pack.Presets[idx]
		var mu sync.Mutex
		var upEmitTimes []time.Time
		var upDelaysMs []float64
		var dnBigSent, dnBigRecvd, dnBigDelayed int
		var dnEdgeSent, dnEdgeRecvd, dnEdgeDelayed int
		var dnTinySent, dnTinyRecvd int

		upSendTimes := make(map[byte]time.Time)
		dnBigSendTimes := make(map[byte]time.Time)
		dnEdgeSendTimes := make(map[byte]time.Time)

		ctrl := NewImpairmentController(
			func(pkt []byte) {
				now := time.Now()
				if len(pkt) < 30 {
					return
				}
				seq := pkt[29]
				mu.Lock()
				upEmitTimes = append(upEmitTimes, now)
				if st, ok := upSendTimes[seq]; ok {
					upDelaysMs = append(upDelaysMs, float64(now.Sub(st).Microseconds())/1000.0)
				}
				mu.Unlock()
			},
			func(pkt []byte) {
				now := time.Now()
				if len(pkt) < 30 {
					return
				}
				tag := pkt[28]
				seq := pkt[29]
				mu.Lock()
				if tag == 'B' {
					dnBigRecvd++
					if st, ok := dnBigSendTimes[seq]; ok {
						if now.Sub(st) > 8*time.Millisecond {
							dnBigDelayed++
						}
					}
				} else if tag == 'E' {
					dnEdgeRecvd++
					if st, ok := dnEdgeSendTimes[seq]; ok {
						if now.Sub(st) > 8*time.Millisecond {
							dnEdgeDelayed++
						}
					}
				} else if tag == 'T' {
					dnTinyRecvd++
				}
				mu.Unlock()
			},
			nil,
		)
		ctrl.ApplyConfig(p.Config)

		// Run 4.0s at 58 pps Upload (~17ms) + 32 pps Download (260B visuals + 56B boundary + 48B tiny ACKs)
		const upTotal = 235
		for i := 0; i < upTotal; i++ {
			ec, pOn, ep := ctrl.GetConfigAndPulseEpoch()
			seq := byte(i % 250)
			upPkt := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 40001, 96, 0)
			upPkt[28] = 'U'
			upPkt[29] = seq
			mu.Lock()
			upSendTimes[seq] = time.Now()
			mu.Unlock()
			ctrl.Upload.SubmitWithEpoch(upPkt, ec, pOn, ep)

			if i%2 == 0 {
				bseq := byte((i / 2) % 250)
				bigDn := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 40001, 51000, 260, 0)
				bigDn[28] = 'B'
				bigDn[29] = bseq
				mu.Lock()
				dnBigSent++
				dnBigSendTimes[bseq] = time.Now()
				mu.Unlock()
				ctrl.Download.SubmitWithEpoch(bigDn, ec, pOn, ep)
			}
			if i%4 == 0 {
				eseq := byte((i / 4) % 250)
				edgeDn := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 40001, 51000, 56, 0)
				edgeDn[28] = 'E'
				edgeDn[29] = eseq
				mu.Lock()
				dnEdgeSent++
				dnEdgeSendTimes[eseq] = time.Now()
				mu.Unlock()
				ctrl.Download.SubmitWithEpoch(edgeDn, ec, pOn, ep)
			}
			if i%5 == 0 {
				tinyDn := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 40001, 51000, 48, 0)
				tinyDn[28] = 'T'
				tinyDn[29] = byte((i / 5) % 250)
				mu.Lock()
				dnTinySent++
				mu.Unlock()
				ctrl.Download.SubmitWithEpoch(tinyDn, ec, pOn, ep)
			}
			time.Sleep(17 * time.Millisecond)
		}
		time.Sleep(120 * time.Millisecond)
		stats := ctrl.SnapshotStats(true)
		ctrl.Stop()

		mu.Lock()
		upRecvd := len(upEmitTimes)
		var maxGapMs float64
		for i := 1; i < len(upEmitTimes); i++ {
			g := float64(upEmitTimes[i].Sub(upEmitTimes[i-1]).Microseconds()) / 1000.0
			if g > maxGapMs {
				maxGapMs = g
			}
		}
		var sumDelay, peakDelay float64
		for _, d := range upDelaysMs {
			sumDelay += d
			if d > peakDelay {
				peakDelay = d
			}
		}
		avgDelay := 0.0
		if len(upDelaysMs) > 0 {
			avgDelay = sumDelay / float64(len(upDelaysMs))
		}
		upLossPct := float64(upTotal-upRecvd) * 100.0 / float64(upTotal)
		mu.Unlock()

		t.Logf("Slot #%d (%s): UpLoss=%.1f%% | UpDelay=+%.1fms (pk +%.0fms) | MaxGap=%.0fms | maxCln=%dms | StatsPing=+%dms | Dn260B=%d/%d (del=%d) | Dn56B=%d/%d (del=%d) | DnTiny48B=%d/%d | Strip=%s",
			idx+1, p.Config.PresetName, upLossPct, avgDelay, peakDelay, maxGapMs, stats.FightStripMaxCleanMs, stats.AddedDelayAvgMs, dnBigRecvd, dnBigSent, dnBigDelayed, dnEdgeRecvd, dnEdgeSent, dnEdgeDelayed, dnTinyRecvd, dnTinySent, stats.FightStrip3s)

		// Hard invariants across ALL 5 Pack v36 slots:
		if dnBigRecvd != dnBigSent || dnBigDelayed > 0 {
			t.Errorf("Slot #%d (%s) touched 260B Download visuals! recvd=%d/%d delayed=%d", idx+1, p.ID, dnBigRecvd, dnBigSent, dnBigDelayed)
		}
		if dnEdgeRecvd != dnEdgeSent || dnEdgeDelayed > 0 {
			t.Errorf("Slot #%d (%s) touched 56B Download boundary! recvd=%d/%d delayed=%d", idx+1, p.ID, dnEdgeRecvd, dnEdgeSent, dnEdgeDelayed)
		}
		if upLossPct > 37.5 {
			t.Errorf("Slot #%d (%s) crossed 37.5%% bullet-eating loss cliff! got %.1f%%", idx+1, p.ID, upLossPct)
		}
		if maxGapMs > 235.0 {
			t.Errorf("Slot #%d (%s) created >235ms aim-lag stall! got %.0fms", idx+1, p.ID, maxGapMs)
		}
		if (idx == 5 || idx == 8 || idx == 9) && stats.FightStripMaxCleanMs > 200 {
			t.Errorf("Slot #%d (%s) violated Zero-300ms-Gap wall! maxCln=%dms (want <=200ms)", idx+1, p.ID, stats.FightStripMaxCleanMs)
		}
		if idx != 6 && avgDelay > 3.0 {
			t.Errorf("Slot #%d (%s) must stay +0ms Upload delay! got avg=+%.1fms", idx+1, p.ID, avgDelay)
		}
		if dnTinyRecvd >= dnTinySent {
			t.Errorf("Slot #%d (%s) expected strict 32-55B Download ACK drops, got %d/%d", idx+1, p.ID, dnTinyRecvd, dnTinySent)
		}
	}
}
