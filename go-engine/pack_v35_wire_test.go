package main

import (
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"
)

type packV35File struct {
	Presets []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Config Config `json:"config"`
	} `json:"presets"`
}

func TestWireTapeMeasurePackV35_LowPingAndZeroVisualStutter(t *testing.T) {
	raw, err := os.ReadFile("../handoff/pack_v35_ai_profiles.json")
	if err != nil {
		t.Fatalf("read pack_v35_ai_profiles.json: %v", err)
	}
	var pack packV35File
	if err := json.Unmarshal(raw, &pack); err != nil {
		t.Fatalf("unmarshal pack_v35: %v", err)
	}
	if len(pack.Presets) != 10 {
		t.Fatalf("expected 10 presets, got %d", len(pack.Presets))
	}

	// Test all 5 new Pack v35 slots (#5, #6, #7, #9, #10 -> indices 4, 5, 6, 8, 9)
	slots := []int{4, 5, 6, 8, 9}
	for _, idx := range slots {
		p := pack.Presets[idx]
		var mu sync.Mutex
		var upEmitTimes []time.Time
		var upDelaysMs []float64
		var dnBigSent, dnBigRecvd, dnBigDelayed int
		var dnTinySent, dnTinyRecvd int

		upSendTimes := make(map[byte]time.Time)
		dnBigSendTimes := make(map[byte]time.Time)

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
				} else if tag == 'T' {
					dnTinyRecvd++
				}
				mu.Unlock()
			},
			nil,
		)
		ctrl.ApplyConfig(p.Config)

		// Run 4.0s at 58 pps Upload (~17ms) + 32 pps Download (260B visuals + 48B tiny ACKs)
		const upTotal = 230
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
		upLossPct := 100.0 * float64(upTotal-upRecvd) / float64(upTotal)
		var maxGapMs float64
		for i := 1; i < len(upEmitTimes); i++ {
			g := float64(upEmitTimes[i].Sub(upEmitTimes[i-1]).Microseconds()) / 1000.0
			if g > maxGapMs {
				maxGapMs = g
			}
		}
		var sumDelay, maxDelay float64
		for _, dl := range upDelaysMs {
			sumDelay += dl
			if dl > maxDelay {
				maxDelay = dl
			}
		}
		avgDelay := 0.0
		if len(upDelaysMs) > 0 {
			avgDelay = sumDelay / float64(len(upDelaysMs))
		}
		mu.Unlock()

		t.Logf("Slot #%2d %-24s | UpLoss=%4.1f%% | UpDelay=+%.1fms (pk +%.0fms) | MaxGap=%.0fms | Dn260B=%d/%d (del=%d) | Dn48B=%d/%d | StatsPing=+%dms",
			idx+1, p.Config.PresetName, upLossPct, avgDelay, maxDelay, maxGapMs, dnBigRecvd, dnBigSent, dnBigDelayed, dnTinyRecvd, dnTinySent, stats.AddedDelayAvgMs)

		// Hard Safety Assertions:
		if dnBigRecvd != dnBigSent || dnBigDelayed != 0 {
			t.Fatalf("Slot #%d (%s): 260B Download visuals MUST be 100%% untouched! got %d/%d delayed=%d", idx+1, p.ID, dnBigRecvd, dnBigSent, dnBigDelayed)
		}
		if maxGapMs > 205.0 {
			t.Fatalf("Slot #%d (%s): MaxGap %.0fms exceeded 205ms aim-lag safety ceiling!", idx+1, p.ID, maxGapMs)
		}
		if idx == 4 || idx == 8 || idx == 9 {
			if avgDelay > 2.5 {
				t.Fatalf("Slot #%d (%s): expected strict +0ms Upload delay, got +%.1fms", idx+1, p.ID, avgDelay)
			}
		} else if idx == 5 {
			if avgDelay > 18.0 || maxDelay > 48.0 {
				t.Fatalf("Slot #%d (%s): Light Sawtooth delay too high: avg=+%.1fms pk=+%.0fms", idx+1, p.ID, avgDelay, maxDelay)
			}
		}
	}
}
