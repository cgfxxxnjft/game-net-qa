package main

import (
	"context"
	"encoding/binary"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func makeTestIPv4UDPWithFlags(srcIP, dstIP [4]byte, srcPort, dstPort uint16, totalLen int, fragFlagsOffset uint16) []byte {
	if totalLen < 28 {
		totalLen = 28
	}
	pkt := make([]byte, totalLen)
	pkt[0] = 0x45 // IPv4, IHL=5 (20 bytes)
	binary.BigEndian.PutUint16(pkt[2:4], uint16(totalLen))
	binary.BigEndian.PutUint16(pkt[6:8], fragFlagsOffset)
	pkt[8] = 64
	pkt[9] = 17 // UDP
	copy(pkt[12:16], srcIP[:])
	copy(pkt[16:20], dstIP[:])
	binary.BigEndian.PutUint16(pkt[20:22], srcPort)
	binary.BigEndian.PutUint16(pkt[22:24], dstPort)
	binary.BigEndian.PutUint16(pkt[24:26], uint16(totalLen-20))
	return pkt
}

func TestV1312_BoundedRenewalChaos_FPSIndependentAndCapped(t *testing.T) {
	cfg := Config{
		Enabled:            true,
		UdpOnly:            true,
		Direction:          "both",
		PreserveOrder:      false,
		AsymmetricMode:     true,
		BimodalJitter:      true,
		SpikeProbPercent:   45.0,
		RenewalChaos:       true,
		RenewalBurstMinMs:  68,
		RenewalBurstMaxMs:  132,
		RenewalCleanMinMs:  155,
		RenewalCleanMaxMs:  275,
		DownMinPacketBytes: 32,
		DownMaxPacketBytes: 55,
		DownJitterMs:       50,
		DownLossPercent:    34.0,
		DownBurstCorr:      65.0,
		PresetId:           "all_traffic_195",
		PresetName:         "Renewal Chaos + 32-55B",
	}

	type rateCase struct {
		name      string
		interval  time.Duration
		numPkts   int
	}
	cases := []rateCase{
		{name: "A15_Slow_50pps", interval: 20 * time.Millisecond, numPkts: 120},
		{name: "A15_Fast_61pps", interval: 16 * time.Millisecond, numPkts: 150},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var upEmitTimes []time.Time
			var dnUntouchedSent, dnUntouchedRecv atomic.Int64
			var dnSmallSent, dnSmallRecv atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					mu.Lock()
					upEmitTimes = append(upEmitTimes, time.Now())
					mu.Unlock()
				},
				func(pkt []byte) {
					if len(pkt) >= 56 {
						dnUntouchedRecv.Add(1)
					} else {
						dnSmallRecv.Add(1)
					}
				},
				nil,
			)
			defer ctrl.Stop()
			ctrl.ApplyConfig(cfg)

			upSizes := []int{45, 50, 93, 145, 280}
			dnSizes := []int{45, 75, 320}

			for i := 0; i < tc.numPkts; i++ {
				ec, pOn, ep := ctrl.GetConfigAndPulseEpoch()
				upPkt := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 10494, upSizes[i%len(upSizes)], 0)
				ctrl.Upload.SubmitWithEpoch(upPkt, ec, pOn, ep)

				dsz := dnSizes[i%len(dnSizes)]
				dnPkt := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 10494, 51000, dsz, 0)
				if dsz >= 56 {
					dnUntouchedSent.Add(1)
				} else {
					dnSmallSent.Add(1)
				}
				ctrl.Download.SubmitWithEpoch(dnPkt, ec, pOn, ep)
				time.Sleep(tc.interval)
			}
			time.Sleep(120 * time.Millisecond)

			st := ctrl.SnapshotStats(true)
			if st.BlackoutActive {
				t.Fatalf("RenewalChaos must keep BlackoutActive=false (zero notification flapping!)")
			}
			if st.ActivePhaseTag != "Renewal" {
				t.Fatalf("expected ActivePhaseTag=Renewal, got %q", st.ActivePhaseTag)
			}
			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(tc.numPkts)
			if lossPct < 15.0 || lossPct > 46.0 {
				t.Fatalf("%s: expected Upload loss in 15..46%%, got %.1f%% (%d/%d)", tc.name, lossPct, st.PacketsDroppedUp, tc.numPkts)
			}

			mu.Lock()
			var maxHoleMs int64
			for i := 1; i < len(upEmitTimes); i++ {
				g := upEmitTimes[i].Sub(upEmitTimes[i-1]).Milliseconds()
				if g > maxHoleMs {
					maxHoleMs = g
				}
			}
			mu.Unlock()

			// Hard-bounded <=132ms burst + 1 packet interval + scheduler jitter must stay well below Pack v31's 344-472ms stalls!
			if maxHoleMs > 220 {
				t.Fatalf("%s: expected bounded wire hole <=220ms, got %dms", tc.name, maxHoleMs)
			}
			if dnUntouchedRecv.Load() != dnUntouchedSent.Load() {
				t.Fatalf("%s: Download >=56B MUST be 100%% untouched: sent=%d recv=%d", tc.name, dnUntouchedSent.Load(), dnUntouchedRecv.Load())
			}
			if dnSmallRecv.Load() >= dnSmallSent.Load() {
				t.Fatalf("%s: expected 32-55B Download ACK drops, sent=%d recv=%d", tc.name, dnSmallSent.Load(), dnSmallRecv.Load())
			}
			t.Logf("%s: UpLoss=%.1f%% MaxHole=%dms Dn32-55=%d/%d Dn>=56=%d/%d (100%% clean)",
				tc.name, lossPct, maxHoleMs, dnSmallRecv.Load(), dnSmallSent.Load(), dnUntouchedRecv.Load(), dnUntouchedSent.Load())
		})
	}
}

func TestV1312_FixedMorphBiDir_Preserves32to55DownloadAcrossAll3Phases(t *testing.T) {
	base := Config{
		Enabled:            true,
		Blackout:           true,
		UdpOnly:            true,
		Direction:          "both",
		PreserveOrder:      false,
		SymmetricOnJitter:  true,
		MorphMode:          true,
		MorphStyle:         "bidir_drift",
		MorphMinSec:        6,
		MorphMaxSec:        10,
		RenewalBurstMinMs:  70,
		RenewalBurstMaxMs:  130,
		RenewalCleanMinMs:  155,
		RenewalCleanMaxMs:  275,
		AsymmetricMode:     true,
		BimodalJitter:      true,
		SpikeProbPercent:   45.0,
		DownMinPacketBytes: 32,
		DownMaxPacketBytes: 55,
		DownJitterMs:       50,
		DownLossPercent:    34.0,
		DownBurstCorr:      65.0,
		PresetId:           "strong_ooo_0loss",
		PresetName:         "BiDir Drift Morph + 32-55B",
	}

	expectedTags := []string{"M1-Renew", "M2-DblTap", "M3-Saw"}
	for phase := 0; phase < 3; phase++ {
		eff := morphPhaseConfig(base, phase)
		if !eff.AsymmetricMode {
			t.Fatalf("phase %d: AsymmetricMode was wiped! Must preserve BiDir Download shaping", phase)
		}
		if eff.DownMinPacketBytes != 32 || eff.DownMaxPacketBytes != 55 {
			t.Fatalf("phase %d: Down byte window drifted: %d..%d", phase, eff.DownMinPacketBytes, eff.DownMaxPacketBytes)
		}
		if !eff.BimodalJitter || eff.DownJitterMs != 50 || eff.DownLossPercent != 34.0 {
			t.Fatalf("phase %d: Download BiDir shaping params drifted: bimodal=%v jit=%d loss=%.1f",
				phase, eff.BimodalJitter, eff.DownJitterMs, eff.DownLossPercent)
		}
		switch phase {
		case 0:
			if !eff.RenewalChaos || eff.Blackout {
				t.Fatalf("phase 0 (M1-Renew): expected RenewalChaos=true Blackout=false")
			}
		case 1:
			if !eff.Blackout || eff.RenewalChaos || eff.DoubleTapGapMs != 54 {
				t.Fatalf("phase 1 (M2-DblTap): expected Blackout=true DoubleTapGapMs=54, got gap=%d", eff.DoubleTapGapMs)
			}
		case 2:
			if !eff.Blackout || !eff.LayerPulseOnBase || eff.WavePeriodMs != 280 || eff.WavePeakMs != 28 || eff.PreserveOrder {
				t.Fatalf("phase 2 (M3-Saw): unexpected sawtooth params: period=%d peak=%d layer=%v order=%v",
					eff.WavePeriodMs, eff.WavePeakMs, eff.LayerPulseOnBase, eff.PreserveOrder)
			}
		}

		// Run live Download packets through this exact morph phase to verify 32-55B shaped & >=56B untouched!
		var bigSent, bigRecv, smallSent, smallRecv atomic.Int64
		ctrl := NewImpairmentController(
			func(pkt []byte) {},
			func(pkt []byte) {
				if len(pkt) >= 56 {
					bigRecv.Add(1)
				} else {
					smallRecv.Add(1)
				}
			},
			nil,
		)
		ctrl.ApplyConfig(base)
		ctrl.mu.Lock()
		ctrl.morphPhase = phase
		ctrl.cfg = eff
		tag := ctrl.activePhaseTagLocked()
		ctrl.mu.Unlock()
		if tag != expectedTags[phase] {
			ctrl.Stop()
			t.Fatalf("phase %d: expected ActivePhaseTag=%q, got %q", phase, expectedTags[phase], tag)
		}
		for i := 0; i < 60; i++ {
			dnSmall := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 10494, 51000, 45, 0)
			dnBig := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 10494, 51000, 280, 0)
			smallSent.Add(1)
			bigSent.Add(1)
			ctrl.Download.Submit(dnSmall, eff, true)
			ctrl.Download.Submit(dnBig, eff, true)
		}
		time.Sleep(120 * time.Millisecond)
		ctrl.Stop()

		if bigRecv.Load() != bigSent.Load() {
			t.Fatalf("phase %d (%s): >=56B Download MUST be 100%% untouched: %d/%d", phase, tag, bigRecv.Load(), bigSent.Load())
		}
		if smallRecv.Load() >= smallSent.Load() {
			t.Fatalf("phase %d (%s): 32-55B Download was NOT shaped: %d/%d", phase, tag, smallRecv.Load(), smallSent.Load())
		}
		t.Logf("phase %d (%s): 32-55B shaped (%d/%d passed), >=56B 100%% untouched (%d/%d)",
			phase, tag, smallRecv.Load(), smallSent.Load(), bigRecv.Load(), bigSent.Load())
	}
}

func TestV1312_FourPrivacySafeSensorsAndGoBugFixes(t *testing.T) {
	// 1. Bug Fix: IPv4 MF fragment flag (0x2000) MUST NOT be parsed as a single game UDP packet.
	frag0 := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 10494, 1480, 0x2000)
	if _, ok := parseGameUdpEndpoint(frag0); ok {
		t.Fatalf("IPv4 MF=1 first fragment must return ok=false so fragmented packets are never split-shaped")
	}
	dfNormal := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 10494, 80, 0x4000)
	if ep, ok := parseGameUdpEndpoint(dfNormal); !ok || ep.port != 10494 {
		t.Fatalf("normal DF=1 UDP packet must parse cleanly, got ok=%v port=%d", ok, ep.port)
	}

	// 2. Bug Fix: ApplyConfig clamps RenewalBurstMaxMs strictly <= 150ms.
	ctrl := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrl.Stop()
	ctrl.ApplyConfig(Config{
		Enabled:            true,
		UdpOnly:            true,
		Direction:          "both",
		AsymmetricMode:     true,
		BimodalJitter:      true,
		SpikeProbPercent:   45.0,
		RenewalChaos:       true,
		RenewalBurstMinMs:  80,
		RenewalBurstMaxMs:  500, // deliberately excessive -> must clamp to 150!
		RenewalCleanMinMs:  155,
		RenewalCleanMaxMs:  240,
		DownMinPacketBytes: 32,
		DownMaxPacketBytes: 55,
		DownJitterMs:       50,
		DownLossPercent:    40.0,
		DownBurstCorr:      65.0,
		PresetId:           "all_traffic_195",
		PresetName:         "Renewal Test",
	})
	if got := ctrl.GetConfig().RenewalBurstMaxMs; got != 150 {
		t.Fatalf("expected RenewalBurstMaxMs clamped to 150, got %d", got)
	}

	// 3. Generate realistic Up + Down traffic with sparse 50B echo probe & post-hole Download burst.
	ec, pOn, ep := ctrl.GetConfigAndPulseEpoch()
	for i := 0; i < 45; i++ {
		szUp := 45
		if i%3 == 0 {
			szUp = 152 // >130B action packet
		}
		if i == 10 {
			szUp = 50 // sparse 50B probe
		}
		upPkt := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 10494, szUp, 0)
		ctrl.Upload.SubmitWithEpoch(upPkt, ec, pOn, ep)

		dnSizes := []int{45, 75, 160, 320}
		dnPkt := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 10494, 51000, dnSizes[i%len(dnSizes)], 0)
		ctrl.Download.SubmitWithEpoch(dnPkt, ec, pOn, ep)

		// Inject a matching 50B Down echo ~120ms after the 50B Up probe!
		if i == 16 {
			echoDn := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 10494, 51000, 50, 0)
			ctrl.Download.SubmitWithEpoch(echoDn, ec, pOn, ep)
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(80 * time.Millisecond)

	st := ctrl.SnapshotStats(true)

	// Bug Fix: Go anonymizes TopUdpServer BEFORE crossing control.sock (never raw IP!).
	if st.TopUdpServer != "#1" {
		t.Fatalf("expected anonymized TopUdpServer '#1', got %q", st.TopUdpServer)
	}
	if strings.Contains(st.TopUdpServer, "198.51.100.10") {
		t.Fatalf("CRITICAL PRIVACY LEAK: raw IP leaked in TopUdpServer: %q", st.TopUdpServer)
	}

	// Sensor #1: 3s 100ms Fight Strip (active clean run bounded well below idle ring length!)
	if st.FightStrip3s == "" {
		t.Fatalf("expected non-empty FightStrip3s")
	}
	if st.FightStripMaxCleanMs > 500 {
		t.Fatalf("expected bounded active FightStripMaxCleanMs <= 500ms, got %dms (%q)", st.FightStripMaxCleanMs, st.FightStrip3s)
	}

	// Sensor #2: Download Shaping & Band Telemetry
	if st.DownDropPerSec <= 0 {
		t.Fatalf("expected DownDropPerSec > 0, got %.1f", st.DownDropPerSec)
	}
	if st.DownSizeBands10s == "" || !strings.HasSuffix(st.DownSizeBands10s, "%") {
		t.Fatalf("expected valid DownSizeBands10s, got %q", st.DownSizeBands10s)
	}
	if st.OutDownMaxHoleMs <= 0 {
		t.Fatalf("expected OutDownMaxHoleMs > 0, got %d", st.OutDownMaxHoleMs)
	}

	// Sensor #3: Movement vs Action Upload Drops + ActivePhaseTag
	if st.UpDropMovPerSec <= 0 || st.UpDropActPerSec <= 0 {
		t.Fatalf("expected both UpDropMovPerSec and UpDropActPerSec > 0, got mov=%.1f act=%.1f",
			st.UpDropMovPerSec, st.UpDropActPerSec)
	}
	if st.ActivePhaseTag != "Renewal" {
		t.Fatalf("expected ActivePhaseTag=Renewal, got %q", st.ActivePhaseTag)
	}

	t.Logf("v1.3.12 sensors: TopSrv=%q Phase=%q Strip=%q (maxCln=%dms) DnDrop=%.1f/s OutD=%d(%d)ms DnSz=%q UpDrp=%.1fm/%.1fa",
		st.TopUdpServer, st.ActivePhaseTag, st.FightStrip3s, st.FightStripMaxCleanMs,
		st.DownDropPerSec, st.OutDownGapP95Ms, st.OutDownMaxHoleMs, st.DownSizeBands10s,
		st.UpDropMovPerSec, st.UpDropActPerSec)
}

func TestV1312_Sensor4_EchoRttAndServerReactionProxy(t *testing.T) {
	// Verify payload-free Sensor #4 on Normal (clean) pass-through:
	// 1. Sparse 50B Up -> 120ms -> 50B Down turnaround => EchoRttMs in [80..180]ms.
	// 2. Two >=90ms Upload holes followed by a Download reaction burst in [120..370ms] => positive SrvReactDeltaPct!
	ctrl := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrl.Stop()
	cfg := Config{Enabled: false, PresetId: "normal", PresetName: "Normal"}
	ctrl.ApplyConfig(cfg)

	up50 := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 10494, 50, 0)
	dn50 := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 10494, 51000, 50, 0)
	up45 := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{198, 51, 100, 10}, 51000, 10494, 45, 0)
	dn280 := makeTestIPv4UDPWithFlags([4]byte{198, 51, 100, 10}, [4]byte{10, 0, 0, 2}, 10494, 51000, 280, 0)

	// Send 50B Up probe, then 120ms later send 50B Down echo.
	ctrl.Upload.Submit(up50, cfg, false)
	time.Sleep(120 * time.Millisecond)
	ctrl.Download.Submit(dn50, cfg, false)

	// Establish baseline Download (~20/s) + trigger 2 Upload >=90ms holes, each followed by a burst of 12 Download pkts in [130..250ms].
	for h := 0; h < 2; h++ {
		ctrl.Upload.Submit(up45, cfg, false)
		time.Sleep(100 * time.Millisecond)
		ctrl.Upload.Submit(up45, cfg, false) // emits with gap >= 100ms (>=75ms threshold!)
		time.Sleep(140 * time.Millisecond)
		for j := 0; j < 12; j++ {
			ctrl.Download.Submit(dn280, cfg, false)
		}
		time.Sleep(240 * time.Millisecond)
	}

	st := ctrl.SnapshotStats(true)
	if st.EchoRttMs < 80 || st.EchoRttMs > 200 {
		t.Fatalf("expected EchoRttMs in 80..200ms for 120ms synthetic 50B turnaround, got %dms", st.EchoRttMs)
	}
	if st.SrvReactDeltaPct <= 0 {
		t.Fatalf("expected positive SrvReactDeltaPct for post-hole Download burst, got %+d%%", st.SrvReactDeltaPct)
	}
	t.Logf("Sensor #4 verified: EchoRttMs=%dms, SrvReactDeltaPct=%+d%%", st.EchoRttMs, st.SrvReactDeltaPct)
}

func TestV1312_RawUDPRelay_NonBlockingFlowDial(t *testing.T) {
	// Verify that a slow protectSocket IPC (250ms) NEVER blocks HandleUpload on the 60 Hz hot path,
	// AND that the queued initial payload is delivered once the async dial finishes!
	sockPath := t.TempDir() + "/slow_protect.sock"
	unixLn, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer unixLn.Close()

	go func() {
		conn, err := unixLn.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 16)
		_, _ = conn.Read(buf)
		time.Sleep(250 * time.Millisecond)
		_, _ = conn.Write([]byte{1})
	}()

	var activeUdp atomic.Int64
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	relay := NewRawUdpRelay(ctx, sockPath, 1500, func([]byte) {}, &activeUdp)
	defer relay.Stop()

	ln, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatalf("listen udp: %v", err)
	}
	defer ln.Close()
	dstPort := uint16(ln.LocalAddr().(*net.UDPAddr).Port)

	pkt := makeTestIPv4UDPWithFlags([4]byte{10, 0, 0, 2}, [4]byte{127, 0, 0, 1}, 55555, dstPort, 60, 0)
	copy(pkt[28:], []byte("HELLO_ASYNC_UDP"))
	start := time.Now()
	handled := relay.HandleUpload(pkt)
	elapsed := time.Since(start)
	if !handled {
		t.Fatalf("expected HandleUpload to handle IPv4 UDP packet")
	}
	if elapsed > 50*time.Millisecond {
		t.Fatalf("HandleUpload blocked for %v during slow protectSocket! Must be non-blocking (<50ms)", elapsed)
	}

	_ = ln.SetReadDeadline(time.Now().Add(2 * time.Second))
	recvBuf := make([]byte, 128)
	n, _, err := ln.ReadFromUDP(recvBuf)
	if err != nil {
		t.Fatalf("expected queued payload to flush after async dial, got err=%v", err)
	}
	if !strings.HasPrefix(string(recvBuf[:n]), "HELLO_ASYNC_UDP") {
		t.Fatalf("unexpected flushed payload: %q", string(recvBuf[:n]))
	}
	t.Logf("RawUdpRelay non-blocking flow dial returned in %v (with 250ms protectSocket) and flushed %dB!", elapsed, n)
}
