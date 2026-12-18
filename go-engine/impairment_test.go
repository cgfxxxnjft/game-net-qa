package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func makeFakeIPv4Packet(proto byte, srcPort, dstPort uint16, payloadLen int) []byte {
	pkt := make([]byte, 20+8+payloadLen)
	pkt[0] = 0x45 // IPv4, IHL=5 (20 bytes)
	pkt[9] = proto
	binary.BigEndian.PutUint16(pkt[20:22], srcPort)
	binary.BigEndian.PutUint16(pkt[22:24], dstPort)
	return pkt
}

func TestBlackoutAndMillisecondAutoRecovery(t *testing.T) {
	var emitted atomic.Int64
	stateChanges := make(chan struct{}, 10)

	ctrl := NewImpairmentController(
		func(pkt []byte) { emitted.Add(1) },
		func(pkt []byte) {},
		func() {
			select {
			case stateChanges <- struct{}{}:
			default:
			}
		},
	)
	defer ctrl.Stop()

	cfg, pulse := ctrl.GetConfigAndPulse()
	ctrl.Upload.Submit([]byte("hello"), cfg, pulse)
	if emitted.Load() != 1 {
		t.Fatalf("expected 1 emitted packet in normal mode, got %d", emitted.Load())
	}

	start := time.Now()
	ctrl.ApplyConfig(Config{
		Enabled:       true,
		Blackout:      true,
		Direction:     "both",
		AutoRecoverMs: 250,
		PresetId:      "blackout",
		PresetName:    "Quick Blackout",
	})

	cfg, pulse = ctrl.GetConfigAndPulse()
	for i := 0; i < 10; i++ {
		ctrl.Upload.Submit([]byte("blocked"), cfg, pulse)
	}
	if emitted.Load() != 1 {
		t.Fatalf("expected packets dropped during blackout, emitted=%d", emitted.Load())
	}
	stats := ctrl.SnapshotStats(true)
	if !stats.BlackoutActive || stats.RemainingRecoverMs <= 0 {
		t.Fatalf("expected blackout active with positive remaining ms, got %+v", stats)
	}

	time.Sleep(330 * time.Millisecond)
	elapsed := time.Since(start)

	statsAfter := ctrl.SnapshotStats(true)
	if statsAfter.ImpairmentActive || statsAfter.BlackoutActive {
		t.Fatalf("expected auto-recovery after %v, still active: %+v", elapsed, statsAfter)
	}

	cfg, pulse = ctrl.GetConfigAndPulse()
	ctrl.Upload.Submit([]byte("recovered"), cfg, pulse)
	if emitted.Load() != 2 {
		t.Fatalf("expected packet to pass after auto-recovery, emitted=%d", emitted.Load())
	}
}

func TestHoldAndDumpPulseLoop(t *testing.T) {
	var emitted atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) { emitted.Add(1) },
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:     true,
		BufferStall: true,
		Direction:   "upload",
		PulseOnMs:   150,
		PulseOffMs:  200,
		PresetId:    "hold_dump_loop",
		PresetName:  "Hold & Dump Loop",
	})

	// During Pulse ON (first 150ms), packets must be HELD, not emitted or dropped.
	cfg, pulse := ctrl.GetConfigAndPulse()
	if !pulse {
		t.Fatalf("expected pulse to start in ON phase")
	}
	for i := 0; i < 6; i++ {
		ctrl.Upload.Submit([]byte("move"), cfg, pulse)
	}
	if emitted.Load() != 0 {
		t.Fatalf("expected 0 packets emitted while held, got %d", emitted.Load())
	}
	if ctrl.Upload.packetsDropped.Load() != 0 {
		t.Fatalf("expected 0 packets dropped while held, got %d", ctrl.Upload.packetsDropped.Load())
	}

	// After 150ms, pulse transitions to OFF and dumps all 6 held packets in a clump!
	time.Sleep(210 * time.Millisecond)
	if emitted.Load() != 6 {
		t.Fatalf("expected all 6 held packets dumped on pulse end, got %d", emitted.Load())
	}

	// During OFF phase, new packets pass immediately.
	cfg, pulse = ctrl.GetConfigAndPulse()
	if pulse {
		t.Fatalf("expected pulse to be in OFF gap")
	}
	ctrl.Upload.Submit([]byte("live"), cfg, pulse)
	if emitted.Load() != 7 {
		t.Fatalf("expected immediate passthrough during OFF gap, got %d", emitted.Load())
	}
}

func TestUdpOnlyFilterKeepsTcpAndDnsClean(t *testing.T) {
	var emitted atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) { emitted.Add(1) },
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:   true,
		Blackout:  true,
		UdpOnly:   true,
		Direction: "upload",
	})

	cfg, pulse := ctrl.GetConfigAndPulse()
	tcpPkt := makeFakeIPv4Packet(6, 50000, 443, 20)    // TCP heartbeat/HTTPS -> MUST PASS
	dnsPkt := makeFakeIPv4Packet(17, 50001, 53, 20)    // UDP DNS -> MUST PASS
	gameUdpPkt := makeFakeIPv4Packet(17, 50002, 7777, 40) // Game UDP -> MUST DROP

	ctrl.Upload.Submit(tcpPkt, cfg, pulse)
	ctrl.Upload.Submit(dnsPkt, cfg, pulse)
	ctrl.Upload.Submit(gameUdpPkt, cfg, pulse)

	if emitted.Load() != 2 {
		t.Fatalf("expected TCP and DNS to bypass UDP-only blackout (emitted=2), got %d", emitted.Load())
	}
	if ctrl.Upload.packetsDropped.Load() != 1 {
		t.Fatalf("expected 1 game UDP packet dropped, got %d", ctrl.Upload.packetsDropped.Load())
	}
}

func TestAsymmetricUploadBadDownloadClean(t *testing.T) {
	var upPassed, downPassed atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) { upPassed.Add(1) },
		func(pkt []byte) { downPassed.Add(1) },
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:         true,
		AsymmetricMode:  true,
		LossPercent:     100, // 100% upload drop
		DownLossPercent: 0,   // 0% download drop
	})

	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < 10; i++ {
		ctrl.Upload.Submit([]byte("up"), cfg, pulse)
		ctrl.Download.Submit([]byte("down"), cfg, pulse)
	}

	if upPassed.Load() != 0 {
		t.Fatalf("expected 0 upload packets passed, got %d", upPassed.Load())
	}
	if downPassed.Load() != 10 {
		t.Fatalf("expected 10 download packets passed cleanly, got %d", downPassed.Load())
	}
}

func TestLatencyAndJitterTiming(t *testing.T) {
	var mu sync.Mutex
	var arrived []time.Duration
	start := time.Now()

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			mu.Lock()
			arrived = append(arrived, time.Since(start))
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:       true,
		LatencyMs:     120,
		JitterMs:      20,
		Direction:     "upload",
		PreserveOrder: true,
	})

	start = time.Now()
	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < 5; i++ {
		ctrl.Upload.Submit([]byte("ping"), cfg, pulse)
		time.Sleep(10 * time.Millisecond)
	}

	time.Sleep(240 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(arrived) != 5 {
		t.Fatalf("expected 5 delayed packets, got %d", len(arrived))
	}
	if arrived[0] < 90*time.Millisecond {
		t.Fatalf("expected first packet delayed ~120ms, got %v", arrived[0])
	}
	for i := 1; i < len(arrived); i++ {
		if arrived[i] < arrived[i-1] {
			t.Fatalf("expected FIFO order preserved, got %v", arrived)
		}
	}
}

func TestPacketLossRate(t *testing.T) {
	var passed atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) { passed.Add(1) },
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:          true,
		LossPercent:      30,
		BurstCorrelation: 40,
		Direction:        "upload",
	})

	const total = 2000
	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < total; i++ {
		ctrl.Upload.Submit([]byte("pkt"), cfg, pulse)
	}
	dropped := ctrl.Upload.packetsDropped.Load()
	dropPct := float64(dropped) / float64(total) * 100.0
	if dropPct < 20.0 || dropPct > 40.0 {
		t.Fatalf("expected ~30%% packet loss, got %.1f%% (dropped=%d passed=%d)", dropPct, dropped, passed.Load())
	}
}

func TestBandwidthCapPacing(t *testing.T) {
	var mu sync.Mutex
	var lastArrival time.Time
	var count int

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			mu.Lock()
			count++
			lastArrival = time.Now()
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:         true,
		UpBandwidthKbps: 50, // Real mobile shooter upload cap (50 Kbps = 6,250 B/s -> 5 * 200B = 1000B => ~160ms)
		Direction:       "upload",
		PreserveOrder:   true,
	})

	payload := make([]byte, 200)
	start := time.Now()
	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < 5; i++ {
		ctrl.Upload.Submit(payload, cfg, pulse)
	}

	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if count != 5 {
		t.Fatalf("expected 5 packets paced, got %d", count)
	}
	elapsed := lastArrival.Sub(start)
	if elapsed < 100*time.Millisecond {
		t.Fatalf("expected 50 Kbps bandwidth cap pacing >= 100ms, got %v", elapsed)
	}
}

func TestAbstractUnixSocketProtectAndTunHandoff(t *testing.T) {
	sockName := fmt.Sprintf("@gamenetqa_test_protect_%d", os.Getpid())
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: sockName, Net: "unix"})
	if err != nil {
		t.Fatalf("listen abstract unix socket failed: %v", err)
	}
	defer ln.Close()

	serverErr := make(chan error, 1)
	go func() {
		conn, err := ln.AcceptUnix()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		buf := make([]byte, 16)
		oob := make([]byte, syscall.CmsgSpace(4))
		_, oobn, _, _, err := conn.ReadMsgUnix(buf, oob)
		if err != nil {
			serverErr <- err
			return
		}
		scms, err := syscall.ParseSocketControlMessage(oob[:oobn])
		if err != nil || len(scms) == 0 {
			serverErr <- fmt.Errorf("missing scm: %v", err)
			return
		}
		fds, err := syscall.ParseUnixRights(&scms[0])
		if err != nil || len(fds) != 1 {
			serverErr <- fmt.Errorf("missing fd: %v", err)
			return
		}
		_ = syscall.Close(fds[0])
		_, _ = conn.Write([]byte{1})
		serverErr <- nil
	}()

	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		t.Fatalf("create dummy socket: %v", err)
	}
	defer syscall.Close(fd)

	if err := protectSocket(sockName, fd); err != nil {
		t.Fatalf("protectSocket over abstract socket failed: %v", err)
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("mock protect server error: %v", err)
	}
}

func TestKeepLatestStallDropsStaleMiddleSteps(t *testing.T) {
	var mu sync.Mutex
	var received []string

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			mu.Lock()
			received = append(received, string(pkt))
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:         true,
		BufferStall:     true,
		StallKeepLatest: 1,
		Direction:       "upload",
		PulseOnMs:       120,
		PulseOffMs:      200,
		PresetId:        "keep_latest_test",
	})

	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < 6; i++ {
		ctrl.Upload.Submit([]byte(fmt.Sprintf("step-%d", i)), cfg, pulse)
	}

	time.Sleep(180 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if len(received) != 1 || received[0] != "step-5" {
		t.Fatalf("expected only latest packet [step-5], got %v", received)
	}
	if ctrl.Upload.packetsDropped.Load() != 5 {
		t.Fatalf("expected 5 stale packets dropped, got %d", ctrl.Upload.packetsDropped.Load())
	}
}

func TestLayeredPulseKeepsJitterDuringOffGap(t *testing.T) {
	var mu sync.Mutex
	var emitAt time.Time
	ctrl := NewImpairmentController(
		func(pkt []byte) {
			mu.Lock()
			emitAt = time.Now()
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	cfg := Config{
		Enabled:          true,
		BufferStall:      true,
		LayerPulseOnBase: true,
		Direction:        "upload",
		LatencyMs:        70,
		PreserveOrder:    false,
	}
	start := time.Now()
	// Submit with pulsePhaseOn = false (OFF gap); layered base delay must still apply!
	ctrl.Upload.Submit([]byte("gap-pkt"), cfg, false)
	time.Sleep(120 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if emitAt.IsZero() {
		t.Fatalf("expected layered OFF-gap packet to emit")
	}
	if d := emitAt.Sub(start); d < 50*time.Millisecond {
		t.Fatalf("expected layered base delay >= 50ms during OFF gap, got %v", d)
	}
}

func TestBimodalJitterAndMaxAddedDelayCap(t *testing.T) {
	var mu sync.Mutex
	var maxDelay time.Duration
	var count int

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			sentNs := int64(binary.BigEndian.Uint64(pkt))
			d := time.Since(time.Unix(0, sentNs))
			mu.Lock()
			if d > maxDelay {
				maxDelay = d
			}
			count++
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	cfg := Config{
		Enabled:          true,
		Direction:        "upload",
		LatencyMs:        20,
		JitterMs:         180,
		BimodalJitter:    true,
		SpikeProbPercent: 50.0,
		PreserveOrder:    true,
		MaxAddedDelayMs:  65,
	}
	for i := 0; i < 20; i++ {
		pkt := make([]byte, 8)
		binary.BigEndian.PutUint64(pkt, uint64(time.Now().UnixNano()))
		ctrl.Upload.Submit(pkt, cfg, true)
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(130 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if count != 20 {
		t.Fatalf("expected 20 emitted packets, got %d", count)
	}
	if maxDelay > 120*time.Millisecond {
		t.Fatalf("expected MaxAddedDelayMs=65 to prevent 200ms ping ratchet, got max %v", maxDelay)
	}
}

func TestPresetSwitchFlushesHeldPackets(t *testing.T) {
	var emitted atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) { emitted.Add(1) },
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:     true,
		BufferStall: true,
		Direction:   "upload",
		PresetId:    "preset_a",
	})
	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < 4; i++ {
		ctrl.Upload.Submit([]byte("held"), cfg, pulse)
	}
	if emitted.Load() != 0 {
		t.Fatalf("expected 0 emitted while held")
	}

	// Switch straight to preset_b without going to Normal first: held packets must flush cleanly!
	ctrl.ApplyConfig(Config{
		Enabled:   true,
		Direction: "upload",
		LatencyMs: 10,
		PresetId:  "preset_b",
	})
	if emitted.Load() != 4 {
		t.Fatalf("expected 4 held packets flushed on preset switch, got %d", emitted.Load())
	}
}

func TestLiveProtocolAndAddedDelayTelemetry(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:       true,
		UdpOnly:       true,
		Direction:     "upload",
		LatencyMs:     45,
		PreserveOrder: false,
		PresetId:      "telemetry",
	})
	cfg, pulse := ctrl.GetConfigAndPulse()
	udpPkt := makeFakeIPv4Packet(17, 50000, 7777, 92) // 120 bytes total
	tcpPkt := makeFakeIPv4Packet(6, 50001, 443, 32)
	for i := 0; i < 10; i++ {
		ctrl.Upload.Submit(udpPkt, cfg, pulse)
	}
	for i := 0; i < 4; i++ {
		ctrl.Upload.Submit(tcpPkt, cfg, pulse)
	}

	time.Sleep(520 * time.Millisecond)
	stats := ctrl.SnapshotStats(true)
	if stats.UdpUpPps <= 0 || stats.TcpUpPps <= 0 {
		t.Fatalf("expected non-zero UDP and TCP pps, got udp=%.1f tcp=%.1f", stats.UdpUpPps, stats.TcpUpPps)
	}
	if stats.AvgUpPacketBytes != 120 {
		t.Fatalf("expected avg UDP packet size 120B, got %dB", stats.AvgUpPacketBytes)
	}
	if stats.AddedDelayPeakMs < 30 {
		t.Fatalf("expected real added delay peak >= 30ms, got avg=%d peak=%d", stats.AddedDelayAvgMs, stats.AddedDelayPeakMs)
	}
}

func TestReverseFlushZeroLossNewestFirst(t *testing.T) {
	var mu sync.Mutex
	var received []string

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			mu.Lock()
			received = append(received, string(pkt))
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:      true,
		BufferStall:  true,
		FlushReverse: true,
		Direction:    "upload",
		PulseOnMs:    110,
		PulseOffMs:   200,
		PresetId:     "rev_flush",
	})

	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < 4; i++ {
		ctrl.Upload.Submit([]byte(fmt.Sprintf("p%d", i)), cfg, pulse)
	}
	time.Sleep(170 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if len(received) != 4 {
		t.Fatalf("expected 4 intact packets (0%% loss), got %d: %v", len(received), received)
	}
	if received[0] != "p3" || received[3] != "p0" {
		t.Fatalf("expected newest-first order [p3 p2 p1 p0], got %v", received)
	}
	if ctrl.Upload.packetsDropped.Load() != 0 {
		t.Fatalf("expected 0 dropped packets on reverse flush, got %d", ctrl.Upload.packetsDropped.Load())
	}
}

func TestSawtoothWavePacingLowAverageDelay(t *testing.T) {
	var mu sync.Mutex
	var delays []time.Duration

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			sentNs := int64(binary.BigEndian.Uint64(pkt))
			d := time.Since(time.Unix(0, sentNs))
			mu.Lock()
			delays = append(delays, d)
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:       true,
		Direction:     "upload",
		WavePeriodMs:  200,
		WavePeakMs:    100,
		WaveShape:     "sawtooth",
		PreserveOrder: false,
		PresetId:      "wave_test",
	})

	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < 12; i++ {
		pkt := make([]byte, 8)
		binary.BigEndian.PutUint64(pkt, uint64(time.Now().UnixNano()))
		ctrl.Upload.Submit(pkt, cfg, pulse)
		time.Sleep(17 * time.Millisecond)
	}
	time.Sleep(160 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if len(delays) != 12 {
		t.Fatalf("expected 12 wave-paced packets, got %d", len(delays))
	}
	var sum time.Duration
	var minD, maxD time.Duration = time.Hour, 0
	for _, d := range delays {
		sum += d
		if d < minD {
			minD = d
		}
		if d > maxD {
			maxD = d
		}
	}
	avg := sum / time.Duration(len(delays))
	if maxD < 60*time.Millisecond {
		t.Fatalf("expected sawtooth wave peak >= 60ms, got max=%v (min=%v avg=%v)", maxD, minD, avg)
	}
	if avg > 85*time.Millisecond {
		t.Fatalf("expected low average delay from sawtooth wave, got avg=%v", avg)
	}
}

func TestSmartPacketSizeFilterBypassesTinyAndLarge(t *testing.T) {
	var mu sync.Mutex
	emittedAt := make(map[int]time.Time)

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			mu.Lock()
			emittedAt[len(pkt)] = time.Now()
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:        true,
		UdpOnly:        true,
		MinPacketBytes: 60,
		MaxPacketBytes: 100,
		LatencyMs:      80,
		Direction:      "upload",
		PreserveOrder:  false,
		PresetId:       "size_filter",
	})

	tiny := makeFakeIPv4Packet(17, 40000, 7777, 16)  // 44B (<60B -> bypass at +0ms)
	mid := makeFakeIPv4Packet(17, 40000, 7777, 48)   // 76B (in [60..100] -> delayed 80ms)
	large := makeFakeIPv4Packet(17, 40000, 7777, 112) // 140B (>100B -> bypass at +0ms)

	start := time.Now()
	cfg, pulse := ctrl.GetConfigAndPulse()
	ctrl.Upload.Submit(tiny, cfg, pulse)
	ctrl.Upload.Submit(mid, cfg, pulse)
	ctrl.Upload.Submit(large, cfg, pulse)

	time.Sleep(130 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if emittedAt[len(tiny)].Sub(start) > 25*time.Millisecond {
		t.Fatalf("expected tiny 44B packet to bypass at +0ms, got %v", emittedAt[len(tiny)].Sub(start))
	}
	if emittedAt[len(large)].Sub(start) > 25*time.Millisecond {
		t.Fatalf("expected large 140B packet to bypass at +0ms, got %v", emittedAt[len(large)].Sub(start))
	}
	if emittedAt[len(mid)].Sub(start) < 60*time.Millisecond {
		t.Fatalf("expected mid 76B packet to be delayed ~80ms, got %v", emittedAt[len(mid)].Sub(start))
	}
}

func TestXRaySizeBucketsTopPortAndNoTcpDilution(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:       true,
		UdpOnly:       true,
		Direction:     "upload",
		LatencyMs:     60,
		PreserveOrder: false,
		PresetId:      "xray",
	})
	cfg, pulse := ctrl.GetConfigAndPulse()
	pTiny := makeFakeIPv4Packet(17, 50000, 10012, 20)  // 48B
	pSmall := makeFakeIPv4Packet(17, 50000, 10012, 48) // 76B
	pMed := makeFakeIPv4Packet(17, 50000, 10012, 72)   // 100B
	pLarge := makeFakeIPv4Packet(17, 50000, 8888, 132) // 160B
	pTcp := makeFakeIPv4Packet(6, 50001, 443, 60)

	ctrl.Upload.Submit(pTiny, cfg, pulse)
	ctrl.Upload.Submit(pSmall, cfg, pulse)
	ctrl.Upload.Submit(pSmall, cfg, pulse)
	ctrl.Upload.Submit(pMed, cfg, pulse)
	ctrl.Upload.Submit(pLarge, cfg, pulse)
	// Flood 50 untouched TCP packets: MUST NOT dilute UDP's 60ms AddedDelayAvgMs!
	for i := 0; i < 50; i++ {
		ctrl.Upload.Submit(pTcp, cfg, pulse)
	}

	time.Sleep(530 * time.Millisecond)
	st := ctrl.SnapshotStats(true)
	if st.UdpSizeTiny != 1 || st.UdpSizeSmall != 2 || st.UdpSizeMed != 1 || st.UdpSizeLarge != 1 {
		t.Fatalf("unexpected X-Ray buckets: tiny=%d small=%d med=%d large=%d", st.UdpSizeTiny, st.UdpSizeSmall, st.UdpSizeMed, st.UdpSizeLarge)
	}
	if st.TopUdpPort != 10012 || st.TopUdpPortPkts != 4 {
		t.Fatalf("expected top UDP port 10012 (4 pkts), got port=%d pkts=%d", st.TopUdpPort, st.TopUdpPortPkts)
	}
	if st.AddedDelayAvgMs < 45 {
		t.Fatalf("expected UDP AddedDelayAvgMs >= 45ms without TCP dilution, got %dms", st.AddedDelayAvgMs)
	}
}

func TestPresetSwitchClearsStaleDelayPeak(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:       true,
		Direction:     "upload",
		LatencyMs:     90,
		PreserveOrder: false,
		PresetId:      "heavy",
	})
	cfg, pulse := ctrl.GetConfigAndPulse()
	ctrl.Upload.Submit(makeFakeIPv4Packet(17, 50000, 7777, 48), cfg, pulse)
	time.Sleep(520 * time.Millisecond)

	before := ctrl.SnapshotStats(true)
	if before.AddedDelayPeakMs < 70 {
		t.Fatalf("expected >=70ms peak while active, got %dms", before.AddedDelayPeakMs)
	}

	// Switch back to Normal: stale peak MUST clear immediately (no +331ms bleed into Normal!).
	ctrl.ApplyConfig(Config{
		Enabled:  false,
		PresetId: "normal",
	})
	after := ctrl.SnapshotStats(true)
	if after.AddedDelayPeakMs != 0 || after.AddedDelayAvgMs != 0 {
		t.Fatalf("expected 0ms delay immediately after switching to Normal, got avg=%d peak=%d", after.AddedDelayAvgMs, after.AddedDelayPeakMs)
	}
}

func TestRawUdpHeaderChecksumsValid(t *testing.T) {
	payload := []byte("hello-60hz-udp")
	pkt := make([]byte, 28+len(payload))
	copy(pkt[28:], payload)
	srcIP := [4]byte{185, 199, 108, 153}
	dstIP := [4]byte{10, 215, 174, 1}
	buildIPv4UDPPacketHeader(pkt, srcIP, 10012, dstIP, 54321, 7)

	// Verify IPv4 header checksum sums to 0 (RFC 791).
	if cs := ipv4Checksum(pkt[0:20]); cs != 0 {
		t.Fatalf("invalid IPv4 header checksum remainder: 0x%04x", cs)
	}
	// Verify UDP checksum sums to 0 (RFC 768).
	if ucs := udpIPv4Checksum(srcIP, dstIP, pkt[20:]); ucs != 0 {
		t.Fatalf("invalid UDP checksum remainder: 0x%04x", ucs)
	}
	if port, ok := parseGameUdpDstPort(pkt); !ok || port != 54321 {
		t.Fatalf("expected parseGameUdpDstPort=54321, got port=%d ok=%v", port, ok)
	}
}

func TestDownUdpPpsAndLiveTopServerSwitch(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	cfg, pulse := ctrl.GetConfigAndPulse()
	// Match 1 server: 10.0.0.2:10494 + download UDP packets
	up1 := makeFakeIPv4Packet(17, 50000, 10494, 48)
	down1 := makeFakeIPv4Packet(17, 10494, 50000, 64)
	for i := 0; i < 6; i++ {
		ctrl.Upload.Submit(up1, cfg, pulse)
		ctrl.Download.Submit(down1, cfg, pulse)
	}
	time.Sleep(500 * time.Millisecond)
	st1 := ctrl.SnapshotStats(true)
	if st1.DownUdpPps <= 0 {
		t.Fatalf("expected non-zero DownUdpPps, got %.1f", st1.DownUdpPps)
	}
	if st1.TopUdpPort != 10494 || st1.TopUdpServer == "" {
		t.Fatalf("expected TopUdpPort=10494 and non-empty TopUdpServer, got port=%d srv=%q", st1.TopUdpPort, st1.TopUdpServer)
	}

	// Match 2 switches to new port 10279: live window must switch immediately without being stuck on Match 1!
	up2 := makeFakeIPv4Packet(17, 50000, 10279, 48)
	for i := 0; i < 3; i++ {
		ctrl.Upload.Submit(up2, cfg, pulse)
	}
	time.Sleep(500 * time.Millisecond)
	st2 := ctrl.SnapshotStats(true)
	if st2.TopUdpPort != 10279 {
		t.Fatalf("expected live switch to TopUdpPort=10279, got port=%d srv=%q", st2.TopUdpPort, st2.TopUdpServer)
	}
}

func TestAsymmetricWildClumpNeverShrinksWeakAndPunchesUp(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.mu.Lock()
	defer ctrl.mu.Unlock()
	sawHighPunch := false
	for i := 0; i < 600; i++ {
		d := ctrl.nextPulseOnDurLocked(75, 30)
		if d < 60*time.Millisecond || d > 105*time.Millisecond {
			t.Fatalf("expected asymmetric wild ON clump in [60ms, 105ms], got %v", d)
		}
		if d >= 98*time.Millisecond {
			sawHighPunch = true
		}
	}
	if !sawHighPunch {
		t.Fatalf("expected upward wild punches >= 98ms, never observed")
	}
}

func TestMorphModeAllFourPhasesCleanRotation(t *testing.T) {
	var emitted atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) { emitted.Add(1) },
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	base := Config{
		Enabled:    true,
		UdpOnly:    true,
		Direction:  "upload",
		MorphMode:  true,
		PresetId:   "all_traffic_195",
		PresetName: "Morph Chaos ★",
	}
	ctrl.ApplyConfig(base)

	st0 := ctrl.SnapshotStats(true)
	if st0.MorphPhase != 1 || st0.PresetName != "Morph Chaos ★" {
		t.Fatalf("expected MorphPhase=1 and preserved PresetName, got phase=%d name=%q", st0.MorphPhase, st0.PresetName)
	}

	ctrl.mu.RLock()
	gen := ctrl.timerGen
	ctrl.mu.RUnlock()

	// Rotate through phases 2, 3, 4, and wrap back to 1 (ensuring Phase 4 BufferStall flushes held packets cleanly!)
	pkt := makeFakeIPv4Packet(17, 50000, 10687, 52)
	for expectedPhase := 2; expectedPhase <= 4; expectedPhase++ {
		ctrl.rotateMorphPhase(gen)
		st := ctrl.SnapshotStats(true)
		if st.MorphPhase != expectedPhase {
			t.Fatalf("expected MorphPhase=%d, got %d", expectedPhase, st.MorphPhase)
		}
	}
	// Phase 4 is BufferStall: feed 4 packets while pulse ON, then rotate back to Phase 1 -> must flush all 4!
	beforeFlush := emitted.Load()
	cfg4, pulse4 := ctrl.GetConfigAndPulse()
	if !cfg4.BufferStall || !cfg4.FlushReverse || !pulse4 {
		t.Fatalf("expected Phase 4 to be BufferStall+FlushReverse active, got %+v pulse=%v", cfg4, pulse4)
	}
	for i := 0; i < 4; i++ {
		ctrl.Upload.Submit(pkt, cfg4, pulse4)
	}
	ctrl.rotateMorphPhase(gen)
	if emitted.Load()-beforeFlush != 4 {
		t.Fatalf("expected Phase 4->1 rotation to flush all 4 held packets, got %d", emitted.Load()-beforeFlush)
	}
	stWrap := ctrl.SnapshotStats(true)
	if stWrap.MorphPhase != 1 {
		t.Fatalf("expected wrap back to MorphPhase=1, got %d", stWrap.MorphPhase)
	}
}

func TestGhostEchoDupZeroAddedPingStats(t *testing.T) {
	var emitted atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) { emitted.Add(1) },
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:       true,
		UdpOnly:       true,
		Direction:     "upload",
		PreserveOrder: false,
		DupPercent:    40.0,
		PresetId:      "dup_test",
		PresetName:    "Ghost Dup Test",
	})
	pkt := makeFakeIPv4Packet(17, 50000, 10687, 52)
	cfg, pulse := ctrl.GetConfigAndPulse()
	for i := 0; i < 40; i++ {
		ctrl.Upload.Submit(pkt, cfg, pulse)
	}
	time.Sleep(500 * time.Millisecond)
	st := ctrl.SnapshotStats(true)
	if emitted.Load() <= 40 {
		t.Fatalf("expected ghost duplicates (>40 emitted for 40 sent), got %d", emitted.Load())
	}
	if st.AddedDelayAvgMs > 2 {
		t.Fatalf("expected dup clones NOT to inflate real AddedDelayAvgMs, got +%dms", st.AddedDelayAvgMs)
	}
}

func TestRollingLossAndAutoGuardHysteresis(t *testing.T) {
	var emitted atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) { emitted.Add(1) },
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:                true,
		Blackout:               true,
		UdpOnly:                true,
		Direction:              "upload",
		AutoGuardMaxLoss60s:    24.0,
		AutoGuardResumeLoss60s: 15.0,
		PresetId:               "auto_guard",
		PresetName:             "Auto-Guard 85ms",
	})

	pkt := makeFakeIPv4Packet(17, 50000, 10687, 48)
	// Send 80 packets while blackout ON -> 100% loss, >= 60 seen -> Auto-Guard must trigger cooling!
	for i := 0; i < 80; i++ {
		cfg, pulse := ctrl.GetConfigAndPulse()
		ctrl.Upload.Submit(pkt, cfg, pulse)
	}
	stCool := ctrl.SnapshotStats(true)
	if stCool.RollingLoss30s < 90.0 || stCool.RollingLoss60s < 90.0 {
		t.Fatalf("expected high rolling loss ~100%%, got 30s=%.1f%% 60s=%.1f%%", stCool.RollingLoss30s, stCool.RollingLoss60s)
	}
	if !stCool.AutoGuardCooling {
		t.Fatalf("expected AutoGuardCooling=true once RollingLoss60s (%.1f%%) >= 24%%", stCool.RollingLoss60s)
	}
	if stCool.BlackoutActive {
		t.Fatalf("expected BlackoutActive=false while Auto-Guard is cooling")
	}

	// While cooling, GetConfigAndPulse() must pass 100% of packets cleanly at +0ms!
	beforeEmit := emitted.Load()
	for i := 0; i < 500; i++ {
		cfg, pulse := ctrl.GetConfigAndPulse()
		ctrl.Upload.Submit(pkt, cfg, pulse)
	}
	if emitted.Load()-beforeEmit != 500 {
		t.Fatalf("expected all 500 packets to pass cleanly during Auto-Guard cooling, passed=%d", emitted.Load()-beforeEmit)
	}

	// After 500 clean packets (80 dropped / 580 total = 13.8% <= 15%), Auto-Guard must resume!
	stResume := ctrl.SnapshotStats(true)
	if stResume.RollingLoss60s > 15.0 {
		t.Fatalf("expected RollingLoss60s <= 15%%, got %.1f%%", stResume.RollingLoss60s)
	}
	if stResume.AutoGuardCooling {
		t.Fatalf("expected AutoGuardCooling=false after cooling to %.1f%%", stResume.RollingLoss60s)
	}
}



