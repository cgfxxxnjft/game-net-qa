package main

import (
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"
)

type packV39File struct {
	Presets []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Config Config `json:"config"`
	} `json:"presets"`
}

func TestWireTapeMeasurePackV39_Sub140AntiFreeze(t *testing.T) {
	raw, err := os.ReadFile("../handoff/pack_v39_ai_profiles.json")
	if err != nil {
		t.Fatalf("read pack_v39_ai_profiles.json: %v", err)
	}
	var pack packV39File
	if err := json.Unmarshal(raw, &pack); err != nil {
		t.Fatalf("unmarshal pack_v39: %v", err)
	}
	if len(pack.Presets) != 10 {
		t.Fatalf("expected 10 presets, got %d", len(pack.Presets))
	}

	// Test all 5 active Pack v39 slots (#5, #6, #7, #9, #10 -> indices 4, 5, 6, 8, 9)
	slots := []int{4, 5, 6, 8, 9}
	for _, idx := range slots {
		p := pack.Presets[idx]
		var mu sync.Mutex
		var upAllEmitTimes []time.Time
		var upMovEmitTimes []time.Time
		var upMovDelaysMs []float64
		var upActSent, upActRecvd, upActDelayed int
		var dnBigSent, dnBigRecvd, dnBigDelayed int
		var dnEdgeSent, dnEdgeRecvd, dnEdgeDelayed int
		var dnTinySent, dnTinyRecvd, dnTinyDelayed int

		upMovSendTimes := make(map[byte]time.Time)
		upActSendTimes := make(map[byte]time.Time)
		dnBigSendTimes := make(map[byte]time.Time)
		dnEdgeSendTimes := make(map[byte]time.Time)
		dnTinySendTimes := make(map[byte]time.Time)

		ctrl := NewImpairmentController(
			func(pkt []byte) {
				now := time.Now()
				if len(pkt) < 30 {
					return
				}
				tag := pkt[28]
				seq := pkt[29]
				mu.Lock()
				upAllEmitTimes = append(upAllEmitTimes, now)
				if tag == 'M' {
					upMovEmitTimes = append(upMovEmitTimes, now)
					if st, ok := upMovSendTimes[seq]; ok {
						upMovDelaysMs = append(upMovDelaysMs, float64(now.Sub(st).Microseconds())/1000.0)
					}
				} else if tag == 'A' {
					upActRecvd++
					if st, ok := upActSendTimes[seq]; ok {
						if now.Sub(st) > 8*time.Millisecond {
							upActDelayed++
						}
					}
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
					if st, ok := dnTinySendTimes[seq]; ok {
						if now.Sub(st) > 8*time.Millisecond {
							dnTinyDelayed++
						}
					}
				}
				mu.Unlock()
			},
			nil,
		)
		ctrl.ApplyConfig(p.Config)

		// Run 4.0s at ~58 pps Upload (~17ms) + Download (260B visuals + 56B boundary + 48B tiny ACKs)
		const upTotal = 235
		upMovSent := 0
		for i := 0; i < upTotal; i++ {
			ec, pOn, ep := ctrl.GetConfigAndPulseEpoch()
			if i%7 == 0 {
				aseq := byte((i / 7) % 250)
				actPkt := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 40001, 160, 0)
				actPkt[28] = 'A'
				actPkt[29] = aseq
				mu.Lock()
				upActSent++
				upActSendTimes[aseq] = time.Now()
				mu.Unlock()
				ctrl.Upload.SubmitWithEpoch(actPkt, ec, pOn, ep)
			} else {
				mseq := byte(i % 250)
				movPkt := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 40001, 80, 0)
				movPkt[28] = 'M'
				movPkt[29] = mseq
				mu.Lock()
				upMovSent++
				upMovSendTimes[mseq] = time.Now()
				mu.Unlock()
				ctrl.Upload.SubmitWithEpoch(movPkt, ec, pOn, ep)
			}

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
			if i%3 == 0 {
				tseq := byte((i / 3) % 250)
				tinyDn := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 40001, 51000, 48, 0)
				tinyDn[28] = 'T'
				tinyDn[29] = tseq
				mu.Lock()
				dnTinySent++
				dnTinySendTimes[tseq] = time.Now()
				mu.Unlock()
				ctrl.Download.SubmitWithEpoch(tinyDn, ec, pOn, ep)
			}
			time.Sleep(17 * time.Millisecond)
		}
		time.Sleep(120 * time.Millisecond)
		stats := ctrl.SnapshotStats(true)
		ctrl.Stop()

		mu.Lock()
		upMovRecvd := len(upMovEmitTimes)
		var maxAllGapMs float64
		for i := 1; i < len(upAllEmitTimes); i++ {
			g := float64(upAllEmitTimes[i].Sub(upAllEmitTimes[i-1]).Microseconds()) / 1000.0
			if g > maxAllGapMs {
				maxAllGapMs = g
			}
		}
		var maxMovGapMs float64
		for i := 1; i < len(upMovEmitTimes); i++ {
			g := float64(upMovEmitTimes[i].Sub(upMovEmitTimes[i-1]).Microseconds()) / 1000.0
			if g > maxMovGapMs {
				maxMovGapMs = g
			}
		}
		var sumDelay float64
		for _, d := range upMovDelaysMs {
			sumDelay += d
		}
		avgDelay := 0.0
		if len(upMovDelaysMs) > 0 {
			avgDelay = sumDelay / float64(len(upMovDelaysMs))
		}
		upMovLossPct := float64(upMovSent-upMovRecvd) * 100.0 / float64(upMovSent)
		upTotLossPct := float64((upMovSent+upActSent)-(upMovRecvd+upActRecvd)) * 100.0 / float64(upMovSent+upActSent)
		mu.Unlock()

		t.Logf("Slot #%d (%s): MovLoss=%.1f%% TotLoss=%.1f%% | UpAct160B=%d/%d (del=%d) | UpMovDelay=+%.1fms | MaxAllGap=%.0fms MaxMovGap=%.0fms | maxCln=%dms | StatsPing=+%dms | Dn260B=%d/%d(del=%d) | Dn56B=%d/%d(del=%d) | Dn48B=%d/%d(del=%d)",
			idx+1, p.Config.PresetName, upMovLossPct, upTotLossPct, upActRecvd, upActSent, upActDelayed, avgDelay, maxAllGapMs, maxMovGapMs, stats.FightStripMaxCleanMs, stats.AddedDelayAvgMs, dnBigRecvd, dnBigSent, dnBigDelayed, dnEdgeRecvd, dnEdgeSent, dnEdgeDelayed, dnTinyRecvd, dnTinySent, dnTinyDelayed)

		// Hard invariants across ALL 5 Pack v39 slots:
		if dnBigRecvd != dnBigSent || dnBigDelayed > 0 {
			t.Errorf("Slot #%d (%s) touched 260B Download visuals! recvd=%d/%d delayed=%d", idx+1, p.ID, dnBigRecvd, dnBigSent, dnBigDelayed)
		}
		if dnEdgeRecvd != dnEdgeSent || dnEdgeDelayed > 0 {
			t.Errorf("Slot #%d (%s) touched 56B Download boundary! recvd=%d/%d delayed=%d", idx+1, p.ID, dnEdgeRecvd, dnEdgeSent, dnEdgeDelayed)
		}
		if dnTinyDelayed > 0 {
			t.Errorf("Slot #%d (%s) delayed surviving 48B Download ACKs! delayed=%d (want 0)", idx+1, p.ID, dnTinyDelayed)
		}
		if idx == 4 || idx == 5 {
			// Slots #5 & #6 are pure-Upload 0% Download controls: 100% of 48B Download packets MUST pass untouched!
			if dnTinyRecvd != dnTinySent {
				t.Errorf("Slot #%d pure-Upload control dropped 48B Download! got %d/%d", idx+1, dnTinyRecvd, dnTinySent)
			}
		} else {
			// Light scattered 16% Download BiDir slots (#7, #9, #10): must drop some 48B ACKs without over-dropping (>35%)
			dnLoss := float64(dnTinySent-dnTinyRecvd) * 100.0 / float64(dnTinySent)
			if dnTinyRecvd >= dnTinySent || dnLoss > 35.0 {
				t.Errorf("Slot #%d (%s) light 32-55B Download loss out of range: %.1f%% (%d/%d)", idx+1, p.ID, dnLoss, dnTinyRecvd, dnTinySent)
			}
		}
		// Shot-safe slots (#5, #7, #9 -> maxPacketBytes=130): 100% of 160B firing/reload packets MUST pass untouched at +0ms!
		if (idx == 4 || idx == 6 || idx == 8) && (upActRecvd != upActSent || upActDelayed > 0) {
			t.Errorf("Slot #%d (%s) dropped/delayed 160B firing packets! recvd=%d/%d delayed=%d", idx+1, p.ID, upActRecvd, upActSent, upActDelayed)
		}
		if upTotLossPct > 37.5 {
			t.Errorf("Slot #%d (%s) crossed 37.5%% total loss cliff! got %.1f%%", idx+1, p.ID, upTotLossPct)
		}
		// Sub-140ms anti-freeze wire ceiling check: at smooth 58 pps, max all-UDP gap must stay strictly <135ms!
		if maxAllGapMs >= 135.0 {
			t.Errorf("Slot #%d (%s) violated Sub-140ms anti-freeze ceiling! MaxAllGap=%.0fms (want <135ms)", idx+1, p.ID, maxAllGapMs)
		}
		if stats.FightStripMaxCleanMs > 200 {
			t.Errorf("Slot #%d (%s) violated Zero-300ms-Gap wall! maxCln=%dms (want <=200ms)", idx+1, p.ID, stats.FightStripMaxCleanMs)
		}
		if avgDelay > 3.0 {
			t.Errorf("Slot #%d (%s) must stay +0ms Upload delay! got avg=+%.1fms", idx+1, p.ID, avgDelay)
		}
	}
}
