package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"strings"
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

func TestMorphModeThreePhasesAndNoZombieTimerBug(t *testing.T) {
	// 1. Classic style: deterministic 1 -> 2 -> 3 -> 1 order
	ctrlClassic := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrlClassic.Stop()
	ctrlClassic.ApplyConfig(Config{
		Enabled:        true,
		UdpOnly:        true,
		MaxPacketBytes: 130,
		Direction:      "upload",
		MorphMode:      true,
		MorphStyle:     "classic",
		PresetId:       "smooth_desync_med",
		PresetName:     "Classic Pack v14 #4",
	})
	st0 := ctrlClassic.SnapshotStats(true)
	if st0.MorphPhase != 1 || st0.PresetName != "Classic Pack v14 #4" {
		t.Fatalf("expected classic MorphPhase=1, got phase=%d name=%q", st0.MorphPhase, st0.PresetName)
	}
	ctrlClassic.mu.RLock()
	genClassic := ctrlClassic.timerGen
	cfg1 := ctrlClassic.cfg
	ctrlClassic.mu.RUnlock()
	if cfg1.DoubleTapOn2Ms <= 0 || cfg1.MaxPacketBytes != 130 {
		t.Fatalf("expected classic Morph Phase 1 to be Double-Tap preserving MaxPacketBytes=130, got %+v", cfg1)
	}
	for _, expectedPhase := range []int{2, 3, 1} {
		ctrlClassic.rotateMorphPhase(genClassic)
		if got := ctrlClassic.SnapshotStats(true).MorphPhase; got != expectedPhase {
			t.Fatalf("classic expected MorphPhase=%d, got %d", expectedPhase, got)
		}
	}

	// 2. v1.3.5 Hybrid style: random non-repeating phase selection + double-drop glue guard + zombie timer regression!
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()
	ctrl.ApplyConfig(Config{
		Enabled:        true,
		UdpOnly:        true,
		MaxPacketBytes: 130,
		Direction:      "upload",
		MorphMode:      true,
		MorphStyle:     "hybrid",
		ServerAdaptive: true,
		PresetId:       "all_traffic_195",
		PresetName:     "Adaptive Hybrid Morph ★",
	})
	ctrl.mu.RLock()
	gen := ctrl.timerGen
	ctrl.mu.RUnlock()

	seen := map[int]bool{ctrl.SnapshotStats(true).MorphPhase: true}
	prevPhase := ctrl.SnapshotStats(true).MorphPhase
	for i := 0; i < 40; i++ {
		ctrl.mu.RLock()
		stalePulseGen := ctrl.pulseGen
		wasOn := ctrl.pulsePhaseOn
		ctrl.mu.RUnlock()

		ctrl.rotateMorphPhase(gen)
		// Fire stale callback immediately -> MUST be rejected by pulseGen!
		ctrl.togglePulse(gen, stalePulseGen)

		ctrl.mu.RLock()
		nowOn := ctrl.pulsePhaseOn
		ctrl.mu.RUnlock()
		// Double-Drop Glue Guard: if previous phase was ON, new phase MUST enter on OFF gap!
		if wasOn && nowOn {
			t.Fatalf("double-drop glue bug! rotated while ON and new phase immediately started ON")
		}
		curPhase := ctrl.SnapshotStats(true).MorphPhase
		if curPhase == prevPhase {
			t.Fatalf("random non-repeating morph repeated phase %d back-to-back!", curPhase)
		}
		seen[curPhase] = true
		prevPhase = curPhase
	}
	if !seen[1] || !seen[2] || !seen[3] {
		t.Fatalf("expected random morph to visit all 3 phases, saw %v", seen)
	}

	// Feed real 60-pps traffic for 1.5s and prove drop rate stays healthy (<42%, never 60% zombie explosion!).
	pkt := makeFakeIPv4Packet(17, 50000, 10687, 48) // 76B
	beforeDrop := ctrl.Upload.packetsDropped.Load()
	totalSent := 90
	for i := 0; i < totalSent; i++ {
		cfg, pulse := ctrl.GetConfigAndPulse()
		ctrl.Upload.Submit(pkt, cfg, pulse)
		time.Sleep(16666 * time.Microsecond)
	}
	dropped := ctrl.Upload.packetsDropped.Load() - beforeDrop
	lossPct := float64(dropped) * 100.0 / float64(totalSent)
	if lossPct > 42.0 {
		t.Fatalf("zombie timer regression! expected <=42%% loss after 40 rapid morph rotations, got %.1f%% (%d/%d)", lossPct, dropped, totalSent)
	}
}

func TestServerAdaptiveScalingSlowVsFastEuServer(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:        true,
		Blackout:       true,
		UdpOnly:        true,
		MaxPacketBytes: 130,
		Direction:      "upload",
		PreserveOrder:  false,
		MorphMode:      true,
		MorphStyle:     "pure0ms",
		ServerAdaptive: true,
		PresetId:       "strong_ooo_0loss",
		PresetName:     "Adaptive Pure-0ms Morph ★",
	})

	upPkt := makeFakeIPv4Packet(17, 50000, 10687, 48)   // 76B
	downPkt := makeFakeIPv4Packet(17, 10687, 50000, 100) // 128B

	// Phase 1: Fast EU server (60 pps up, 42 pps down) -> ServerScalePct MUST stay 100%!
	for i := 0; i < 60; i++ {
		cfg, pulse := ctrl.GetConfigAndPulse()
		ctrl.Upload.Submit(upPkt, cfg, pulse)
		if i%10 < 7 { // 42/s
			ctrl.Download.Submit(downPkt, cfg, pulse)
		}
		time.Sleep(16666 * time.Microsecond)
	}
	stFast := ctrl.SnapshotStats(true)
	if stFast.ServerScalePct != 100 {
		t.Fatalf("expected ServerScalePct=100 on fast 42/s EU server, got %d (down=%.1f/s)", stFast.ServerScalePct, stFast.DownUdpPps)
	}

	// Phase 2: Switch to slow EU server (60 pps up, 28 pps down) across ~2.5s -> MUST scale smoothly toward 125%!
	for w := 0; w < 5; w++ {
		for i := 0; i < 30; i++ {
			cfg, pulse := ctrl.GetConfigAndPulse()
			ctrl.Upload.Submit(upPkt, cfg, pulse)
			if i%15 < 7 { // ~28/s
				ctrl.Download.Submit(downPkt, cfg, pulse)
			}
			time.Sleep(16666 * time.Microsecond)
		}
		ctrl.SnapshotStats(true)
	}
	stSlow := ctrl.SnapshotStats(true)
	if stSlow.ServerScalePct < 115 || stSlow.ServerScalePct > 125 {
		t.Fatalf("expected ServerScalePct in [115, 125] on slow ~28/s EU server, got %d (down=%.1f/s)", stSlow.ServerScalePct, stSlow.DownUdpPps)
	}

	// Phase 3: Return to lobby (0 pps up for 0.6s) -> MUST reset cleanly back to 100%!
	time.Sleep(550 * time.Millisecond)
	stLobby := ctrl.SnapshotStats(true)
	if stLobby.ServerScalePct != 100 {
		t.Fatalf("expected ServerScalePct reset to 100 in lobby, got %d", stLobby.ServerScalePct)
	}
}

func TestPure0msMorphZeroJitterBloat(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:        true,
		Blackout:       true,
		UdpOnly:        true,
		MaxPacketBytes: 130,
		Direction:      "upload",
		PreserveOrder:  false,
		MorphMode:      true,
		MorphStyle:     "pure0ms",
		ServerAdaptive: true,
		PresetId:       "strong_ooo_0loss",
		PresetName:     "Adaptive Pure-0ms Morph ★",
	})

	pkt := makeFakeIPv4Packet(17, 50000, 10687, 48) // 76B
	// Force-check ALL 3 pure0ms phases explicitly!
	for phase := 0; phase < 3; phase++ {
		ctrl.mu.Lock()
		ctrl.morphPhase = phase
		ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, phase)
		ctrl.startPulseLoopLocked(ctrl.timerGen, 0)
		ctrl.mu.Unlock()
		ctrl.resetDelayWindow()

		for i := 0; i < 45; i++ { // 0.75s per phase
			cfg, pulse := ctrl.GetConfigAndPulse()
			ctrl.Upload.Submit(pkt, cfg, pulse)
			time.Sleep(16666 * time.Microsecond)
		}
		st := ctrl.SnapshotStats(true)
		if st.AddedDelayAvgMs > 1 || st.AddedDelayPeakMs > 3 {
			t.Fatalf("pure0ms phase %d added unexpected jitter! avg=+%dms peak=+%dms", phase+1, st.AddedDelayAvgMs, st.AddedDelayPeakMs)
		}
	}
}

func TestDoubleTapAsymmetricOneTwoCadenceAndBulletFastLane(t *testing.T) {
	var largePassed, smallPassed, largeSeen, smallSeen atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) {
			if len(pkt) > 130 {
				largePassed.Add(1)
			} else {
				smallPassed.Add(1)
			}
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:        true,
		Blackout:       true,
		UdpOnly:        true,
		MaxPacketBytes: 130, // >130B bullets MUST pass 100% clean at +0ms!
		Direction:      "upload",
		PreserveOrder:  false,
		PulseOnMs:      75,
		DoubleTapGapMs: 48,
		DoubleTapOn2Ms: 85,
		PulseOffMs:     285,
		PulseJitterMs:  20,
		PresetId:       "jiggle_clump",
		PresetName:     "Double-Tap <=130B",
	})

	smallPkt := makeFakeIPv4Packet(17, 50000, 10687, 48)  // 76B movement
	largePkt := makeFakeIPv4Packet(17, 50000, 10687, 120) // 148B gunfire/reload (>130B!)

	// Observe pulse state transitions over 2.4s to prove 4-step Double-Tap cycles (ON1->Glimpse->ON2->Gap) fire cleanly.
	stepsSeen := make(map[int]bool)
	for i := 0; i < 144; i++ { // 2.4s @ 60pps
		ctrl.mu.RLock()
		stepsSeen[ctrl.pulseStep] = true
		ctrl.mu.RUnlock()
		cfg, pulse := ctrl.GetConfigAndPulse()
		if i%10 == 0 {
			largeSeen.Add(1)
			ctrl.Upload.Submit(largePkt, cfg, pulse)
		} else {
			smallSeen.Add(1)
			ctrl.Upload.Submit(smallPkt, cfg, pulse)
		}
		time.Sleep(16666 * time.Microsecond)
	}

	for s := 0; s < 4; s++ {
		if !stepsSeen[s] {
			t.Fatalf("expected Double-Tap to visit all 4 steps (0..3), missing step %d (seen=%v)", s, stepsSeen)
		}
	}
	if largePassed.Load() != largeSeen.Load() {
		t.Fatalf("expected 100%% of >130B gunfire packets to pass clean, got %d/%d", largePassed.Load(), largeSeen.Load())
	}
	st := ctrl.SnapshotStats(true)
	if st.AddedDelayAvgMs > 1 {
		t.Fatalf("expected +0ms added ping on Double-Tap, got +%dms", st.AddedDelayAvgMs)
	}
	smallLoss := float64(smallSeen.Load()-smallPassed.Load()) * 100.0 / float64(smallSeen.Load())
	if smallLoss < 20.0 || smallLoss > 40.0 {
		t.Fatalf("expected Double-Tap small-packet loss in [20%%, 40%%], got %.1f%%", smallLoss)
	}
}

func TestCombatSurgeTwoGearWalkingVsGunfightAndInstantSnap(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:         true,
		Blackout:        true,
		UdpOnly:         true,
		MaxPacketBytes:  130,
		Direction:       "upload",
		PreserveOrder:   false,
		CombatSurgeMode: true,
		CruiseOnMs:      72,
		CruiseOffMs:     430,
		SurgeHoldMs:     1200,
		PulseOnMs:       80,
		DoubleTapGapMs:  48,
		DoubleTapOn2Ms:  90,
		PulseOffMs:      200,
		PulseJitterMs:   20,
		PresetId:        "all_traffic_195",
		PresetName:      "Combat-Surge Double-Tap",
	})

	// Phase A: Walking traffic (58 pps, mostly <60B, 0 >130B spikes) for 1.5s -> MUST stay in Gear 1 (Stealth ~15%)!
	tinyPkt := makeFakeIPv4Packet(17, 50000, 10687, 24)  // 52B
	downPkt := makeFakeIPv4Packet(17, 10687, 50000, 110) // 138B (~35pps -> ~39 Kbps)
	for i := 0; i < 87; i++ {                            // 1.5s @ 58pps
		cfg, pulse := ctrl.GetConfigAndPulse()
		ctrl.Upload.Submit(tinyPkt, cfg, pulse)
		if i%2 == 0 {
			ctrl.Download.Submit(downPkt, cfg, pulse)
		}
		time.Sleep(17200 * time.Microsecond)
	}
	stWalk := ctrl.SnapshotStats(true)
	if stWalk.CombatGear != 1 {
		t.Fatalf("expected Gear 1 (Stealth Cruise) while walking, got CombatGear=%d", stWalk.CombatGear)
	}

	// Phase B: Gunfight starts! Upload bursts to 75 pps with >130B & 85-130B combat packets -> MUST snap into Gear 2!
	medPkt := makeFakeIPv4Packet(17, 50000, 10687, 72)   // 100B
	largePkt := makeFakeIPv4Packet(17, 50000, 10687, 124) // 152B
	enteredGear2 := false
	for i := 0; i < 60; i++ { // 0.8s @ 75pps
		cfg, pulse := ctrl.GetConfigAndPulse()
		if i%4 == 0 {
			ctrl.Upload.Submit(largePkt, cfg, pulse)
		} else if i%2 == 0 {
			ctrl.Upload.Submit(medPkt, cfg, pulse)
		} else {
			ctrl.Upload.Submit(tinyPkt, cfg, pulse)
		}
		if ctrl.SnapshotStats(true).CombatGear == 2 {
			enteredGear2 = true
		}
		time.Sleep(13300 * time.Microsecond)
	}
	if !enteredGear2 {
		t.Fatalf("expected Combat-Surge to auto-shift into Gear 2 during gunfight burst!")
	}

	// Phase C: Back to walking for 1.6s (> SurgeHoldMs 1200ms) -> MUST smoothly return to Gear 1 (Stealth Cruise)!
	for i := 0; i < 93; i++ {
		cfg, pulse := ctrl.GetConfigAndPulse()
		ctrl.Upload.Submit(tinyPkt, cfg, pulse)
		if i%2 == 0 {
			ctrl.Download.Submit(downPkt, cfg, pulse)
		}
		time.Sleep(17200 * time.Microsecond)
	}
	stReturn := ctrl.SnapshotStats(true)
	if stReturn.CombatGear != 1 {
		t.Fatalf("expected smooth return to Gear 1 after gunfight ends, got CombatGear=%d", stReturn.CombatGear)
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

func TestPure0msMaxCloudTunableAndTeleportCap(t *testing.T) {
	// 1. Verify all 3 phases of pure0ms_max are >=82ms ON (zero weak 50-62ms M3!) and 0ms jitter!
	base := Config{
		Enabled:        true,
		Blackout:       true,
		UdpOnly:        true,
		Direction:      "upload",
		PreserveOrder:  false,
		MorphMode:      true,
		MorphStyle:     "pure0ms_max",
		ServerAdaptive: true,
	}
	for p := 0; p < 3; p++ {
		eff := morphPhaseConfig(base, p)
		if eff.PulseOnMs < 82 {
			t.Fatalf("pure0ms_max phase %d PulseOnMs=%d is too weak (must be >=82ms!)", p+1, eff.PulseOnMs)
		}
		if eff.JitterMs != 0 || eff.BimodalJitter || eff.LatencyMs != 0 {
			t.Fatalf("pure0ms_max phase %d must have 0ms jitter/latency, got %+v", p+1, eff)
		}
		// Teleport-safe slow-server cap: 125% raw MUST cap to 112% for pure0ms_max!
		if got := effectiveAdaptiveScalePct(eff, 125); got != 112 {
			t.Fatalf("expected teleport-safe 112%% slow-server cap on pure0ms_max phase %d, got %d%%", p+1, got)
		}
	}

	// 2. Verify cloud-tunable MorphOnScalePct / MorphOffScalePct adjust phase durations cleanly!
	tuned := base
	tuned.MorphOnScalePct = 96
	tuned.MorphOffScalePct = 90
	effOrig := morphPhaseConfig(base, 1)  // 96/208
	effTuned := morphPhaseConfig(tuned, 1) // ~92/187
	if effTuned.PulseOnMs >= effOrig.PulseOnMs || effTuned.PulseOffMs >= effOrig.PulseOffMs {
		t.Fatalf("expected MorphOnScalePct=96/MorphOffScalePct=90 to tighten timings, orig=%d/%d tuned=%d/%d",
			effOrig.PulseOnMs, effOrig.PulseOffMs, effTuned.PulseOnMs, effTuned.PulseOffMs)
	}
}

func TestSimulatePackV16AllSevenPresetsReal60Pps(t *testing.T) {
	// Realistic Samsung A15 NA->EU packet mix from 45 live reports:
	// 55% <60B (52B), 13% 60-84B (74B), 25% 85-130B (104B), 7% >130B (152B)
	pktTiny := makeFakeIPv4Packet(17, 50000, 10687, 24)   // 52B
	pktSmall := makeFakeIPv4Packet(17, 50000, 10687, 46)  // 74B
	pktMed := makeFakeIPv4Packet(17, 50000, 10687, 76)    // 104B
	pktLarge := makeFakeIPv4Packet(17, 50000, 10687, 124) // 152B
	pktDown := makeFakeIPv4Packet(17, 10687, 50000, 108)  // 136B
	pickMatchPkt := func(i int) []byte {
		r := (i * 37) % 100
		switch {
		case r < 55:
			return pktTiny
		case r < 68:
			return pktSmall
		case r < 93:
			return pktMed
		default:
			return pktLarge
		}
	}

	type presetSim struct {
		rank             string
		cfg              Config
		expectMinL       float64
		expectMaxL       float64
		expectMaxMs      int
		protect130       bool
		protect85        bool
		expectSlowMinPct int
	}

	presets := []presetSim{
		{
			rank: "#7 STRONGEST: MAX Pure-0ms Morph ALL ★ (ALL UDP, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false,
				MorphMode: true, MorphStyle: "pure0ms_max", MorphMinSec: 7, MorphMaxSec: 11, ServerAdaptive: true,
				PresetId: "all_traffic_195", PresetName: "MAX Pure0ms ALL ★",
			},
			expectMinL: 27.0, expectMaxL: 37.5, expectMaxMs: 1, expectSlowMinPct: 110,
		},
		{
			rank: "#6 2ND: MAX Pure-0ms Morph Safe ★ (<=130B, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false,
				MorphMode: true, MorphStyle: "pure0ms_max", MorphMinSec: 7, MorphMaxSec: 11, ServerAdaptive: true,
				PresetId: "strong_ooo_0loss", PresetName: "MAX Pure0ms Safe ★",
			},
			expectMinL: 25.0, expectMaxL: 36.5, expectMaxMs: 1, protect130: true, expectSlowMinPct: 110,
		},
		{
			rank: "#5 3RD: Tight-Gap Pure-0ms Morph ALL (ALL UDP, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false,
				MorphMode: true, MorphStyle: "pure0ms_max", MorphOnScalePct: 90, MorphOffScalePct: 86,
				MorphMinSec: 6, MorphMaxSec: 9, ServerAdaptive: true,
				PresetId: "jiggle_clump", PresetName: "Tight Pure0ms ALL",
			},
			expectMinL: 28.0, expectMaxL: 37.5, expectMaxMs: 1, expectSlowMinPct: 110,
		},
		{
			rank: "#4 4TH: Heavy Adaptive Double-Tap ALL (ALL UDP, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: true,
				PulseOnMs: 84, DoubleTapGapMs: 48, DoubleTapOn2Ms: 92, PulseOffMs: 330, PulseJitterMs: 24,
				PresetId: "fast_micro_hitch", PresetName: "Heavy DTap ALL",
			},
			expectMinL: 27.0, expectMaxL: 37.5, expectMaxMs: 1, expectSlowMinPct: 110,
		},
		{
			rank: "#3 5TH: Heavy Adaptive Wild 90/205 ALL (v8 #7 Evolved)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: true,
				PulseOnMs: 90, PulseOffMs: 205, PulseJitterMs: 30,
				PresetId: "smooth_desync_med", PresetName: "Heavy Wild 90 ALL",
			},
			expectMinL: 27.0, expectMaxL: 37.5, expectMaxMs: 1, expectSlowMinPct: 110,
		},
		{
			rank: "#2 6TH: Classic Pack v15 #6 Pure-0ms (<=130B, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false,
				MorphMode: true, MorphStyle: "pure0ms", ServerAdaptive: true,
				PresetId: "smooth_desync_light", PresetName: "Pack v15 #6 Ref",
			},
			expectMinL: 23.0, expectMaxL: 34.5, expectMaxMs: 1, protect130: true, expectSlowMinPct: 115,
		},
		{
			rank: "#1 MILDEST: Heavy Bullet Shield (<85B ONLY, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 84,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: true,
				PulseOnMs: 84, DoubleTapGapMs: 48, DoubleTapOn2Ms: 92, PulseOffMs: 245, PulseJitterMs: 22,
				PresetId: "safe_shield_dtap", PresetName: "Heavy Shield <85B",
			},
			expectMinL: 18.0, expectMaxL: 29.0, expectMaxMs: 1, protect130: true, protect85: true, expectSlowMinPct: 110,
		},
	}

	// Simulate EVERY preset on BOTH a Fast 42/s EU server AND a Slow 28/s EU server (5.0s = 300 pkts for low variance)!
	for _, srv := range []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{label: "Fast42/s", downMod: 10, downLimit: 7}, // 42/s
		{label: "Slow28/s", downMod: 15, downLimit: 7}, // 28/s
	} {
		for _, ps := range presets {
			var largeSent, largePass, medSent, medPass atomic.Int64
			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) > 130 {
						largePass.Add(1)
					} else if len(pkt) >= 85 {
						medPass.Add(1)
					}
				},
				func(pkt []byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			const totalPkts = 240 // 4.0s @ 60pps (visits all 3 phases cleanly for Morph presets)
			var avgDelaySum int
			var avgDelaySamples int
			var peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if ps.cfg.MorphMode && (i == 80 || i == 160) {
					ctrl.mu.Lock()
					nextP := (ctrl.morphPhase + 1) % 3
					ctrl.morphPhase = nextP
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, nextP)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 1)
					ctrl.mu.Unlock()
				}
				cfg, pulse := ctrl.GetConfigAndPulse()
				pkt := pickMatchPkt(i)
				if len(pkt) > 130 {
					largeSent.Add(1)
				} else if len(pkt) >= 85 {
					medSent.Add(1)
				}
				ctrl.Upload.Submit(pkt, cfg, pulse)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.Submit(pktDown, cfg, pulse)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			time.Sleep(50 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			t.Logf("[SIM PACK v16 %s] %-54s | loss=%.1f%% (%d/%d) | +%dms avg (pk +%dms) | Scale=%d%% | >130B=%d/%d | 85-130B=%d/%d",
				srv.label, ps.rank, lossPct, st.PacketsDroppedUp, totalPkts, avgDelay, peakDelayMax, st.ServerScalePct,
				largePass.Load(), largeSent.Load(), medPass.Load(), medSent.Load())

			if lossPct < ps.expectMinL || lossPct > ps.expectMaxL {
				t.Errorf("[%s] %s: loss %.1f%% outside expected [%.1f%%, %.1f%%]", srv.label, ps.rank, lossPct, ps.expectMinL, ps.expectMaxL)
			}
			if avgDelay > ps.expectMaxMs {
				t.Errorf("[%s] %s: avg added ping +%dms exceeds max +%dms", srv.label, ps.rank, avgDelay, ps.expectMaxMs)
			}
			if ps.protect130 && largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B bullet fast-lane leaked! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load())
			}
			if ps.protect85 && medPass.Load() != medSent.Load() {
				t.Errorf("[%s] %s: 85-130B shield leaked! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load())
			}
			if srv.label == "Slow28/s" && ps.cfg.ServerAdaptive && st.ServerScalePct < ps.expectSlowMinPct {
				t.Errorf("[%s] %s: expected ServerScalePct >= %d%% on slow 28/s server, got %d%%", srv.label, ps.rank, ps.expectSlowMinPct, st.ServerScalePct)
			}
			if srv.label == "Fast42/s" && st.ServerScalePct != 100 {
				t.Errorf("[%s] %s: expected ServerScalePct == 100%% on fast 42/s server, got %d%%", srv.label, ps.rank, st.ServerScalePct)
			}
		}
	}
}

func TestSimulatePackV17AllSevenPresetsReal60Pps(t *testing.T) {
	// Realistic Samsung A15 NA->EU packet mix from 52 live reports (310,000+ packets):
	// 55% <60B (52B), 13% 60-84B (74B), 25% 85-130B (104B), 7% >130B (152B)
	pktTiny := makeFakeIPv4Packet(17, 50000, 10687, 24)   // 52B
	pktSmall := makeFakeIPv4Packet(17, 50000, 10687, 46)  // 74B
	pktMed := makeFakeIPv4Packet(17, 50000, 10687, 76)    // 104B
	pktLarge := makeFakeIPv4Packet(17, 50000, 10687, 124) // 152B
	pktDown := makeFakeIPv4Packet(17, 10687, 50000, 108)  // 136B
	pickMatchPkt := func(i int) []byte {
		r := (i * 37) % 100
		switch {
		case r < 55:
			return pktTiny
		case r < 68:
			return pktSmall
		case r < 93:
			return pktMed
		default:
			return pktLarge
		}
	}

	type presetSim struct {
		rank        string
		cfg         Config
		expectMinL  float64
		expectMaxL  float64
		expectMaxMs int
		protect130  bool
		protect85   bool
	}

	// Pack v17: ServerAdaptive=false on ALL 7 (100% locked Scale=100% on BOTH 42/s & 28/s servers!),
	// ZERO 330ms wide clean gaps, bullet protection restored, and 3 genuinely distinct short-gap mechanics!
	presets := []presetSim{
		{
			rank: "#7 STRONGEST: High-Duty Shield <85B (80/95ms, 0ms, Fixed)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 84,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 80, PulseOffMs: 95, PulseJitterMs: 16,
				PresetId: "all_traffic_195", PresetName: "HiDuty <85B 80/95",
			},
			expectMinL: 26.0, expectMaxL: 34.5, expectMaxMs: 1, protect130: true, protect85: true,
		},
		{
			rank: "#6 2ND: Short-Gap Layered <=130B (68/165+6%, 0ms, Fixed)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 68, PulseOffMs: 165, PulseJitterMs: 16,
				LayerPulseOnBase: true, LossPercent: 6.0, BurstCorrelation: 30.0,
				PresetId: "strong_ooo_0loss", PresetName: "Layered <=130B ★",
			},
			expectMinL: 26.0, expectMaxL: 34.5, expectMaxMs: 1, protect130: true,
		},
		{
			rank: "#5 3RD: Fixed Short-Gap Pure-0ms Morph (<=130B, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms_max",
				MorphOnScalePct: 78, MorphOffScalePct: 72, MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "jiggle_clump", PresetName: "Fixed ShortMorph",
			},
			expectMinL: 25.0, expectMaxL: 34.5, expectMaxMs: 1, protect130: true,
		},
		{
			rank: "#4 4TH: Fixed Short Double-Tap Safe (<=130B, 66/45/72/225)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 66, DoubleTapGapMs: 45, DoubleTapOn2Ms: 72, PulseOffMs: 225, PulseJitterMs: 16,
				PresetId: "fast_micro_hitch", PresetName: "Fixed ShortDTap",
			},
			expectMinL: 25.0, expectMaxL: 34.5, expectMaxMs: 1, protect130: true,
		},
		{
			rank: "#3 5TH: Micro Reverse-Flush <85B (65/75ms, 0% Loss, ~10ms)",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: true, UdpOnly: true, MaxPacketBytes: 84,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 65, PulseOffMs: 75, PulseJitterMs: 12,
				PresetId: "smooth_desync_med", PresetName: "RevFlush <85B 0%",
			},
			expectMinL: 0.0, expectMaxL: 0.1, expectMaxMs: 16, protect130: true, protect85: true,
		},
		{
			rank: "#2 6TH: Classic Pack v8 #7 Fixed (70/165±24 ALL, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 70, PulseOffMs: 165, PulseJitterMs: 24,
				PresetId: "smooth_desync_light", PresetName: "Pack v8 #7 Fixed",
			},
			expectMinL: 26.0, expectMaxL: 34.5, expectMaxMs: 1,
		},
		{
			rank: "#1 MILDEST: Safe Rapid <85B (65/115ms, 0ms, Fixed)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 84,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 65, PulseOffMs: 115, PulseJitterMs: 14,
				PresetId: "safe_shield_dtap", PresetName: "Safe Rapid <85B",
			},
			expectMinL: 19.0, expectMaxL: 29.0, expectMaxMs: 1, protect130: true, protect85: true,
		},
	}

	// Simulate EVERY preset on BOTH Fast 42/s AND Slow 28/s EU servers — Scale MUST stay 100% on BOTH!
	for _, srv := range []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{label: "Fast42/s", downMod: 10, downLimit: 7},
		{label: "Slow28/s", downMod: 15, downLimit: 7},
	} {
		for _, ps := range presets {
			var largeSent, largePass, medSent, medPass atomic.Int64
			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) > 130 {
						largePass.Add(1)
					} else if len(pkt) >= 85 {
						medPass.Add(1)
					}
				},
				func(pkt []byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			const totalPkts = 240 // 4.0s @ 60pps
			var avgDelaySum, avgDelaySamples, peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if ps.cfg.MorphMode && (i == 80 || i == 160) {
					ctrl.mu.Lock()
					nextP := (ctrl.morphPhase + 1) % 3
					ctrl.morphPhase = nextP
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, nextP)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 1)
					ctrl.mu.Unlock()
				}
				cfg, pulse := ctrl.GetConfigAndPulse()
				pkt := pickMatchPkt(i)
				if len(pkt) > 130 {
					largeSent.Add(1)
				} else if len(pkt) >= 85 {
					medSent.Add(1)
				}
				ctrl.Upload.Submit(pkt, cfg, pulse)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.Submit(pktDown, cfg, pulse)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			time.Sleep(90 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			t.Logf("[SIM PACK v17 %s] %-56s | loss=%.1f%% (%d/%d) | +%dms avg (pk +%dms) | Scale=%d%% | >130B=%d/%d | 85-130B=%d/%d",
				srv.label, ps.rank, lossPct, st.PacketsDroppedUp, totalPkts, avgDelay, peakDelayMax, st.ServerScalePct,
				largePass.Load(), largeSent.Load(), medPass.Load(), medSent.Load())

			if lossPct < ps.expectMinL || lossPct > ps.expectMaxL {
				t.Errorf("[%s] %s: loss %.1f%% outside expected [%.1f%%, %.1f%%]", srv.label, ps.rank, lossPct, ps.expectMinL, ps.expectMaxL)
			}
			if avgDelay > ps.expectMaxMs {
				t.Errorf("[%s] %s: avg added ping +%dms exceeds max +%dms", srv.label, ps.rank, avgDelay, ps.expectMaxMs)
			}
			if ps.protect130 && largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B bullet fast-lane leaked! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load())
			}
			if ps.protect85 && medPass.Load() != medSent.Load() {
				t.Errorf("[%s] %s: 85-130B shield leaked! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load())
			}
			if st.ServerScalePct != 100 {
				t.Errorf("[%s] %s: expected FIXED ServerScalePct == 100%% (no Auto-Boost bouncing!), got %d%%", srv.label, ps.rank, st.ServerScalePct)
			}
		}
	}
}

func TestSimulateRestoredClassicSlots8And9Real60Pps(t *testing.T) {
	pktTiny := makeFakeIPv4Packet(17, 50000, 10687, 24)   // 52B
	pktSmall := makeFakeIPv4Packet(17, 50000, 10687, 46)  // 74B
	pktMed := makeFakeIPv4Packet(17, 50000, 10687, 76)    // 104B
	pktLarge := makeFakeIPv4Packet(17, 50000, 10687, 124) // 152B
	pktDown := makeFakeIPv4Packet(17, 10687, 50000, 108)  // 136B
	pickMatchPkt := func(i int) []byte {
		r := (i * 37) % 100
		switch {
		case r < 55:
			return pktTiny
		case r < 68:
			return pktSmall
		case r < 93:
			return pktMed
		default:
			return pktLarge
		}
	}

	presets := []struct {
		label       string
		cfg         Config
		expectMaxMs int
	}{
		{
			label: "#8 EXACT Pack v15 #6 Pure-0ms ★ (<=130B, 0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false,
				MorphMode: true, MorphStyle: "pure0ms", ServerAdaptive: true,
				PresetId: "classic_v15_6_pure0ms", PresetName: "Exact v15 #6 Pure0",
			},
			expectMaxMs: 1,
		},
		{
			label: "#9 EXACT Pack v14 #4 Morph ★ (<=130B, +2ms, Fixed 12-18s)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false,
				MorphMode: true, MorphStyle: "classic", ServerAdaptive: false,
				PresetId: "classic_v14_4_morph", PresetName: "Exact v14 #4 Morph",
			},
			expectMaxMs: 4,
		},
	}

	for _, srv := range []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{label: "Fast42/s", downMod: 10, downLimit: 7},
		{label: "Slow28/s", downMod: 15, downLimit: 7},
	} {
		for _, ps := range presets {
			var largeSent, largePass atomic.Int64
			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) > 130 {
						largePass.Add(1)
					}
				},
				func(pkt []byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			const totalPkts = 240 // 4.0s @ 60pps
			var avgDelaySum, avgDelaySamples, peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if i == 80 || i == 160 {
					ctrl.mu.Lock()
					nextP := (ctrl.morphPhase + 1) % 3
					ctrl.morphPhase = nextP
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, nextP)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 1)
					ctrl.mu.Unlock()
				}
				cfg, pulse := ctrl.GetConfigAndPulse()
				pkt := pickMatchPkt(i)
				if len(pkt) > 130 {
					largeSent.Add(1)
				}
				ctrl.Upload.Submit(pkt, cfg, pulse)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.Submit(pktDown, cfg, pulse)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			time.Sleep(60 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			t.Logf("[SIM RESTORED %s] %-58s | loss=%.1f%% (%d/%d) | +%dms avg (pk +%dms) | Scale=%d%% | >130B=%d/%d",
				srv.label, ps.label, lossPct, st.PacketsDroppedUp, totalPkts, avgDelay, peakDelayMax, st.ServerScalePct,
				largePass.Load(), largeSent.Load())

			if lossPct < 22.0 || lossPct > 35.0 {
				t.Errorf("[%s] %s: loss %.1f%% outside [22%%, 35%%]", srv.label, ps.label, lossPct)
			}
			if avgDelay > ps.expectMaxMs {
				t.Errorf("[%s] %s: avg delay +%dms exceeds +%dms", srv.label, ps.label, avgDelay, ps.expectMaxMs)
			}
			if largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B bullet fast-lane leaked! passed %d/%d", srv.label, ps.label, largePass.Load(), largeSent.Load())
			}
		}
	}
}

func TestSplitTickReverseFlushTimingAndOrder(t *testing.T) {
	type emittedRec struct {
		seq byte
		at  time.Time
	}
	var mu sync.Mutex
	var got []emittedRec

	pipe := NewShaperPipe(true, func(pkt []byte) {
		mu.Lock()
		got = append(got, emittedRec{seq: pkt[28], at: time.Now()})
		mu.Unlock()
	})
	defer pipe.Stop()

	cfg := Config{
		Enabled:          true,
		BufferStall:      true,
		FlushReverse:     true,
		FlushTailDelayMs: 40,
		UdpOnly:          true,
		Direction:        "upload",
		PreserveOrder:    false,
	}

	// Submit 4 packets during ON stall (seq 1..4)
	for seq := byte(1); seq <= 4; seq++ {
		pkt := makeFakeIPv4Packet(17, 50000, 10687, 76) // 104B
		pkt[28] = seq
		pipe.Submit(pkt, cfg, true)
		time.Sleep(15 * time.Millisecond)
	}

	flushAt := time.Now()
	pipe.FlushHeld(0, true, 40)

	// Newest (seq 4) must arrive IMMEDIATELY on Tick 1 (<15ms after flush); older (3, 2, 1) must arrive ~40ms later on Tick 2!
	time.Sleep(85 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 4 {
		t.Fatalf("expected 4 packets emitted (0%% loss!), got %d", len(got))
	}
	if got[0].seq != 4 {
		t.Fatalf("expected newest packet seq=4 first, got seq=%d", got[0].seq)
	}
	firstLag := got[0].at.Sub(flushAt)
	if firstLag > 15*time.Millisecond {
		t.Fatalf("expected newest packet emitted immediately (<15ms), got %v", firstLag)
	}
	tailGap := got[1].at.Sub(got[0].at)
	if tailGap < 30*time.Millisecond {
		t.Fatalf("expected >=30ms Split-Tick gap between newest and older packets (prevent same-tick server re-sort!), got %v", tailGap)
	}
	if got[1].seq != 3 || got[2].seq != 2 || got[3].seq != 1 {
		t.Fatalf("expected reversed tail order [3,2,1], got [%d,%d,%d]", got[1].seq, got[2].seq, got[3].seq)
	}
}

func TestSplitSizeShieldProtectsBulletsAndCountsSub60Buckets(t *testing.T) {
	var emittedTiny, emittedMed, emittedLarge atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) {
			switch {
			case len(pkt) < 60:
				emittedTiny.Add(1)
			case len(pkt) >= 85 && len(pkt) <= 130:
				emittedMed.Add(1)
			case len(pkt) > 130:
				emittedLarge.Add(1)
			}
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	cfg := Config{
		Enabled:           true,
		Blackout:          true,
		FlushReverse:      true,
		FlushTailDelayMs:  34,
		SplitHoldMinBytes: 85,
		UdpOnly:           true,
		MaxPacketBytes:    130,
		Direction:         "upload",
		PreserveOrder:     false,
		PulseOnMs:         500, // long pulse so unit test controls flush deterministically
		PulseOffMs:        500,
	}
	ctrl.ApplyConfig(cfg)

	pktMicro := makeFakeIPv4Packet(17, 50000, 10687, 10)  // 38B (<42B)
	pktSub52 := makeFakeIPv4Packet(17, 50000, 10687, 20)  // 48B (42..51B)
	pktSub60 := makeFakeIPv4Packet(17, 50000, 10687, 28)  // 56B (52..59B)
	pktMed := makeFakeIPv4Packet(17, 50000, 10687, 76)    // 104B (85..130B)
	pktLarge := makeFakeIPv4Packet(17, 50000, 10687, 124) // 152B (>130B)

	// Submit during pulsePhaseOn = true
	ctrl.Upload.Submit(pktMicro, cfg, true)
	ctrl.Upload.Submit(pktSub52, cfg, true)
	ctrl.Upload.Submit(pktSub60, cfg, true)
	ctrl.Upload.Submit(pktMed, cfg, true)
	ctrl.Upload.Submit(pktMed, cfg, true)
	ctrl.Upload.Submit(pktLarge, cfg, true)

	// Immediately: >130B passed, <85B dropped, 85-130B held (not dropped!)
	if emittedLarge.Load() != 1 {
		t.Fatalf("expected >130B instant pass=1, got %d", emittedLarge.Load())
	}
	if emittedTiny.Load() != 0 {
		t.Fatalf("expected <85B dropped during ON pulse, got emitted=%d", emittedTiny.Load())
	}
	if emittedMed.Load() != 0 {
		t.Fatalf("expected 85-130B held until pulse end, got emitted=%d", emittedMed.Load())
	}

	// End ON pulse -> Split-Tick Reverse-Flush releases ALL held 85-130B packets (0% bullet loss!)
	ctrl.Upload.FlushHeld(0, true, 34)
	time.Sleep(75 * time.Millisecond)

	if emittedMed.Load() != 2 {
		t.Fatalf("expected 100%% of held 85-130B packets emitted after Split-Tick flush (2/2), got %d", emittedMed.Load())
	}

	st := ctrl.SnapshotStats(true)
	if st.UdpSizeMicro != 1 || st.UdpSizeSub52 != 1 || st.UdpSizeSub60 != 1 || st.UdpSizeTiny != 3 {
		t.Fatalf("unexpected sub-60B counts: micro=%d sub52=%d sub60=%d tiny=%d",
			st.UdpSizeMicro, st.UdpSizeSub52, st.UdpSizeSub60, st.UdpSizeTiny)
	}
	if st.PacketsDroppedUp != 3 {
		t.Fatalf("expected only the 3 <85B packets dropped (0%% bullet loss!), got %d", st.PacketsDroppedUp)
	}
}

func TestSimulatePackV18AllSevenPresetsReal60Pps(t *testing.T) {
	// Realistic Samsung A15 NA->EU packet mix from 63 live reports:
	// 55% <60B (split across 38B/48B/56B), 11% 60-84B (74B), 27% 85-130B (104B), 7% >130B (152B)
	pktDown := makeFakeIPv4Packet(17, 10687, 50000, 108) // 136B

	makeTaggedPkt := func(i int) []byte {
		r := (i * 37) % 100
		var payloadLen int
		switch {
		case r < 18:
			payloadLen = 10 // 38B (<42B)
		case r < 37:
			payloadLen = 20 // 48B (42..51B)
		case r < 55:
			payloadLen = 28 // 56B (52..59B)
		case r < 66:
			payloadLen = 46 // 74B (60..84B)
		case r < 93:
			payloadLen = 76 // 104B (85..130B)
		default:
			payloadLen = 124 // 152B (>130B)
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, payloadLen)
		// Tag packet index in payload[0..1] to measure exact per-packet <60B ping-probe delay!
		pkt[28] = byte((i >> 8) & 0xff)
		pkt[29] = byte(i & 0xff)
		return pkt
	}

	type presetSim struct {
		rank            string
		cfg             Config
		expectMinL      float64
		expectMaxL      float64
		expectMaxTinyMs int // Strict <60B ping-probe avg delay ceiling!
		expectMaxAllMs  int // Overall passed packet avg delay ceiling
		protect130      bool
		protect85       bool
	}

	// Pack v18: 100% FIXED (ServerAdaptive=false on ALL 7!), Split-Size Shield + Split-Tick Reverse-Flush + Fixed Pure-0ms Heavy Morph!
	presets := []presetSim{
		{
			rank: "#7 STRONGEST: Split-Size Morph Shield ★ (0% Bullet Loss, <60B +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34, SplitHoldMinBytes: 85,
				UdpOnly: true, MaxPacketBytes: 130, Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "all_traffic_195", PresetName: "Split Morph ★",
			},
			expectMinL: 22.0, expectMaxL: 34.0, expectMaxTinyMs: 1, expectMaxAllMs: 18, protect130: true, protect85: true,
		},
		{
			rank: "#6 2ND: Split-Size Zero-Gap 92/125+5% ★ (0% Bullet Loss)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34, SplitHoldMinBytes: 85,
				UdpOnly: true, MaxPacketBytes: 130, LossPercent: 5.0, BurstCorrelation: 25.0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 92, PulseOffMs: 125, PulseJitterMs: 18, LayerPulseOnBase: true,
				PresetId: "strong_ooo_0loss", PresetName: "Split ZeroGap ★",
			},
			expectMinL: 23.0, expectMaxL: 35.0, expectMaxTinyMs: 1, expectMaxAllMs: 20, protect130: true, protect85: true,
		},
		{
			rank: "#5 3RD: Fixed Pure-0ms Heavy Morph ★ (<=130B, Strict +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms_fixed", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "jiggle_clump", PresetName: "Fixed Pure0 Morph ★",
			},
			expectMinL: 24.0, expectMaxL: 34.5, expectMaxTinyMs: 1, expectMaxAllMs: 1, protect130: true,
		},
		{
			rank: "#4 4TH: Split-Size Double-Tap (74/48/84/155, 0% Bullet Loss)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34, SplitHoldMinBytes: 85,
				UdpOnly: true, MaxPacketBytes: 130, Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 74, DoubleTapGapMs: 48, DoubleTapOn2Ms: 84, PulseOffMs: 155, PulseJitterMs: 16,
				PresetId: "fast_micro_hitch", PresetName: "Split Double-Tap",
			},
			expectMinL: 22.0, expectMaxL: 34.5, expectMaxTinyMs: 1, expectMaxAllMs: 18, protect130: true, protect85: true,
		},
		{
			rank: "#3 5TH: Fast Split-Size 82/110 (0% Bullet Loss, <60B +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34, SplitHoldMinBytes: 85,
				UdpOnly: true, MaxPacketBytes: 130, Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 82, PulseOffMs: 110, PulseJitterMs: 14,
				PresetId: "smooth_desync_med", PresetName: "Fast Split 82/110",
			},
			expectMinL: 21.0, expectMaxL: 34.0, expectMaxTinyMs: 1, expectMaxAllMs: 18, protect130: true, protect85: true,
		},
		{
			rank: "#2 6TH: Benchmark Exact Pack v14 #4 Morph (<=130B, Fixed)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "smooth_desync_light", PresetName: "Ref Pack v14 #4",
			},
			expectMinL: 22.0, expectMaxL: 34.5, expectMaxTinyMs: 5, expectMaxAllMs: 5, protect130: true,
		},
		{
			rank: "#1 MILDEST: Zero-Loss Split-Rev 60-130B ★ (0% Loss, <60B +0ms)",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: true, FlushTailDelayMs: 34,
				UdpOnly: true, MinPacketBytes: 60, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 88, PulseOffMs: 105, PulseJitterMs: 14,
				PresetId: "safe_shield_dtap", PresetName: "ZeroLoss SplitRev",
			},
			expectMinL: 0.0, expectMaxL: 0.1, expectMaxTinyMs: 1, expectMaxAllMs: 20, protect130: true, protect85: true,
		},
	}

	for _, srv := range []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{label: "Fast42/s", downMod: 10, downLimit: 7},
		{label: "Slow28/s", downMod: 15, downLimit: 7},
	} {
		for _, ps := range presets {
			const totalPkts = 240 // 4.0s @ 60pps
			var sendTimes [totalPkts]time.Time
			var tsMu sync.Mutex
			var tinyDelaySumUs, tinyDelayCount, tinyDelayPeakUs int64
			var largeSent, largePass, medSent, medPass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					now := time.Now()
					if len(pkt) > 130 {
						largePass.Add(1)
					} else if len(pkt) >= 85 {
						medPass.Add(1)
					} else if len(pkt) < 60 && len(pkt) >= 30 {
						idx := (int(pkt[28]) << 8) | int(pkt[29])
						if idx >= 0 && idx < totalPkts {
							tsMu.Lock()
							sentAt := sendTimes[idx]
							if !sentAt.IsZero() {
								dUs := now.Sub(sentAt).Microseconds()
								if dUs < 0 {
									dUs = 0
								}
								tinyDelaySumUs += dUs
								tinyDelayCount++
								if dUs > tinyDelayPeakUs {
									tinyDelayPeakUs = dUs
								}
							}
							tsMu.Unlock()
						}
					}
				},
				func(pkt []byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			var avgDelaySum, avgDelaySamples, peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if ps.cfg.MorphMode && (i == 80 || i == 160) {
					ctrl.mu.Lock()
					prevStall := ctrl.cfg.BufferStall || ctrl.cfg.SplitHoldMinBytes > 0
					prevRev := ctrl.cfg.FlushReverse
					prevTail := ctrl.cfg.FlushTailDelayMs
					nextP := (ctrl.morphPhase + 1) % 3
					ctrl.morphPhase = nextP
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, nextP)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 1)
					ctrl.mu.Unlock()
					if prevStall {
						ctrl.Upload.FlushHeld(0, prevRev, prevTail)
					}
				}
				cfg, pulse := ctrl.GetConfigAndPulse()
				pkt := makeTaggedPkt(i)
				if len(pkt) > 130 {
					largeSent.Add(1)
				} else if len(pkt) >= 85 {
					medSent.Add(1)
				}
				tsMu.Lock()
				sendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.Submit(pkt, cfg, pulse)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.Submit(pktDown, cfg, pulse)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			// Wait long enough for any final ON pulse + 38ms Split-Tick tail to flush cleanly!
			time.Sleep(180 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			tsMu.Lock()
			tinyAvgMs := 0
			if tinyDelayCount > 0 {
				tinyAvgMs = int((tinyDelaySumUs / tinyDelayCount) / 1000)
			}
			tinyPeakMs := int(tinyDelayPeakUs / 1000)
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			t.Logf("[SIM PACK v18 %s] %-62s | loss=%.1f%% (%d/%d) | <60B Ping=+%dms(pk +%dms) | All=+%dms(pk +%dms) | Scale=%d%% | 85-130B=%d/%d | >130B=%d/%d",
				srv.label, ps.rank, lossPct, st.PacketsDroppedUp, totalPkts, tinyAvgMs, tinyPeakMs, avgDelay, peakDelayMax, st.ServerScalePct,
				medPass.Load(), medSent.Load(), largePass.Load(), largeSent.Load())

			if lossPct < ps.expectMinL || lossPct > ps.expectMaxL {
				t.Errorf("[%s] %s: loss %.1f%% outside expected [%.1f%%, %.1f%%]", srv.label, ps.rank, lossPct, ps.expectMinL, ps.expectMaxL)
			}
			if tinyAvgMs > ps.expectMaxTinyMs {
				t.Errorf("[%s] %s: <60B ping-probe avg delay +%dms exceeds +%dms!", srv.label, ps.rank, tinyAvgMs, ps.expectMaxTinyMs)
			}
			if avgDelay > ps.expectMaxAllMs {
				t.Errorf("[%s] %s: overall avg delay +%dms exceeds +%dms", srv.label, ps.rank, avgDelay, ps.expectMaxAllMs)
			}
			if ps.protect130 && largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B bullet fast-lane leaked! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load())
			}
			if ps.protect85 && medPass.Load() != medSent.Load() {
				t.Errorf("[%s] %s: 85-130B bullet shield leaked! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load())
			}
			if st.ServerScalePct != 100 {
				t.Errorf("[%s] %s: expected FIXED ServerScalePct == 100%%, got %d%%", srv.label, ps.rank, st.ServerScalePct)
			}
		}
	}
}

func TestNoTrappedPacketsAcrossPulseAndSwitchRace(t *testing.T) {
	var emitted atomic.Int64
	var maxDelayMs atomic.Int64
	ctrl := NewImpairmentController(
		func(pkt []byte) {
			emitted.Add(1)
			if len(pkt) >= 36 {
				sentNs := int64(binary.BigEndian.Uint64(pkt[28:36]))
				dMs := time.Since(time.Unix(0, sentNs)).Milliseconds()
				for {
					cur := maxDelayMs.Load()
					if dMs <= cur || maxDelayMs.CompareAndSwap(cur, dMs) {
						break
					}
				}
			}
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	// 1. Simulate the exact TOCTOU boundary race deterministically:
	// Reader reads (cfg, pulseOn=true, epoch=E), pulse flips OFF & flushes epoch=E BEFORE SubmitWithEpoch runs!
	splitCfg := Config{
		Enabled:           true,
		Blackout:          true,
		FlushReverse:      true,
		FlushTailDelayMs:  0,
		SplitHoldMinBytes: 85,
		UdpOnly:           true,
		MaxPacketBytes:    130,
		Direction:         "upload",
		PreserveOrder:     false,
		PulseOnMs:         40,
		PulseOffMs:        80,
		PresetId:          "race_test",
	}
	ctrl.ApplyConfig(splitCfg)

	cfg, pulseOn, epoch := ctrl.GetConfigAndPulseEpoch()
	if !pulseOn {
		t.Fatalf("expected ON phase immediately after ApplyConfig")
	}
	// Pulse ends & flushes BEFORE the already-snapshotted packet reaches SubmitWithEpoch:
	ctrl.Upload.FlushHeldEpoch(0, true, 0, epoch)

	latePkt := makeFakeIPv4Packet(17, 50000, 10687, 76) // 104B (85-130B shooting packet)
	binary.BigEndian.PutUint64(latePkt[28:36], uint64(time.Now().UnixNano()))
	ctrl.Upload.SubmitWithEpoch(latePkt, cfg, pulseOn, epoch)

	if emitted.Load() != 1 {
		t.Fatalf("expected late-arriving packet from already-flushed epoch to emit immediately (0 trapping!), emitted=%d", emitted.Load())
	}

	// 2. Concurrent high-rate torture test across rapid pulses + switch to Normal:
	emitted.Store(0)
	maxDelayMs.Store(0)
	var sentMed atomic.Int64
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
			}
			c, pOn, ep := ctrl.GetConfigAndPulseEpoch()
			pkt := makeFakeIPv4Packet(17, 50000, 10687, 76) // 104B
			binary.BigEndian.PutUint64(pkt[28:36], uint64(time.Now().UnixNano()))
			sentMed.Add(1)
			ctrl.Upload.SubmitWithEpoch(pkt, c, pOn, ep)
			time.Sleep(2 * time.Millisecond)
		}
	}()

	time.Sleep(450 * time.Millisecond)
	// Switch straight to Normal mid-storm — ZERO packets may remain permanently trapped!
	ctrl.ApplyConfig(Config{Enabled: false, PresetId: "normal"})
	time.Sleep(30 * time.Millisecond)
	close(done)
	wg.Wait()
	time.Sleep(30 * time.Millisecond)

	if ctrl.Upload.hasHeld.Load() {
		t.Fatalf("expected ZERO held packets left trapped after switching to Normal!")
	}
	if emitted.Load() != sentMed.Load() {
		t.Fatalf("expected 100%% of 104B packets delivered with zero permanent trapping: emitted=%d sent=%d", emitted.Load(), sentMed.Load())
	}
	if maxDelayMs.Load() > 125 {
		t.Fatalf("expected peak delay <= 125ms on 40ms pulse (zero cross-cycle +260ms trapping!), got %dms", maxDelayMs.Load())
	}
}

func TestSplitFirstFastProtectsFirstBullet(t *testing.T) {
	var mu sync.Mutex
	var emittedSeqs []byte
	var emittedTimes []time.Time

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			mu.Lock()
			emittedSeqs = append(emittedSeqs, pkt[28])
			emittedTimes = append(emittedTimes, time.Now())
			mu.Unlock()
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:           true,
		Blackout:          true,
		FlushReverse:      true,
		FlushTailDelayMs:  0,
		SplitHoldMinBytes: 85,
		SplitFirstFast:    true,
		UdpOnly:           true,
		MaxPacketBytes:    130,
		Direction:         "upload",
		PreserveOrder:     false,
		PulseOnMs:         500, // deterministic manual flush
		PulseOffMs:        500,
		PresetId:          "first_fast",
	})

	start := time.Now()
	cfg, pulseOn, epoch := ctrl.GetConfigAndPulseEpoch()
	tiny := makeFakeIPv4Packet(17, 50000, 10687, 20) // 48B
	ctrl.Upload.SubmitWithEpoch(tiny, cfg, pulseOn, epoch)
	for seq := byte(1); seq <= 3; seq++ {
		pkt := makeFakeIPv4Packet(17, 50000, 10687, 76) // 104B
		pkt[28] = seq
		ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulseOn, epoch)
	}

	mu.Lock()
	if len(emittedSeqs) != 1 || emittedSeqs[0] != 1 {
		mu.Unlock()
		t.Fatalf("expected ONLY 1st bullet (seq=1) to fast-pass immediately during ON pulse, got %v", emittedSeqs)
	}
	firstDelay := emittedTimes[0].Sub(start)
	mu.Unlock()
	if firstDelay > 20*time.Millisecond {
		t.Fatalf("expected 1st bullet delay < 20ms, got %v", firstDelay)
	}

	ctrl.Upload.FlushHeldEpoch(0, true, 0, epoch)
	mu.Lock()
	defer mu.Unlock()
	if len(emittedSeqs) != 3 || emittedSeqs[0] != 1 || emittedSeqs[1] != 3 || emittedSeqs[2] != 2 {
		t.Fatalf("expected [1, 3, 2] (1st shot immediate, follow-ups reversed), got %v", emittedSeqs)
	}
	if ctrl.Upload.packetsDropped.Load() != 1 {
		t.Fatalf("expected only the 48B movement packet dropped, got %d", ctrl.Upload.packetsDropped.Load())
	}
}

func TestDownloadDelayTelemetryRecorded(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:       true,
		UdpOnly:       true,
		Direction:     "download",
		LatencyMs:     40,
		PreserveOrder: false,
		PresetId:      "down_delay",
	})
	cfg, pulseOn, epoch := ctrl.GetConfigAndPulseEpoch()
	pkt := makeFakeIPv4Packet(17, 10687, 50000, 80)
	for i := 0; i < 6; i++ {
		ctrl.Download.SubmitWithEpoch(pkt, cfg, pulseOn, epoch)
	}
	time.Sleep(520 * time.Millisecond)
	st := ctrl.SnapshotStats(true)
	if st.AddedDelayAvgMs < 25 || st.AddedDelayPeakMs < 25 {
		t.Fatalf("expected Download delay telemetry >= 25ms, got avg=%d peak=%d", st.AddedDelayAvgMs, st.AddedDelayPeakMs)
	}
}

func TestSimulatePackV19AllSevenPresetsReal60Pps(t *testing.T) {
	// Updated real Samsung A15 NA->EU packet mix from Comments #64-#67 (75,096 live packets!):
	// <42B 0%, 42-51B 53%, 52-59B 3% (total <60B = 56%), 60-84B 11%, 85-130B 25%, >130B 8%
	pktDown := makeFakeIPv4Packet(17, 10687, 50000, 108) // 136B

	makeTaggedPkt := func(i int) []byte {
		r := (i * 37) % 100
		var payloadLen int
		switch {
		case r < 53:
			payloadLen = 20 // 48B (42..51B)
		case r < 56:
			payloadLen = 28 // 56B (52..59B)
		case r < 67:
			payloadLen = 46 // 74B (60..84B)
		case r < 92:
			payloadLen = 76 // 104B (85..130B)
		default:
			payloadLen = 124 // 152B (>130B)
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, payloadLen)
		pkt[28] = byte((i >> 8) & 0xff)
		pkt[29] = byte(i & 0xff)
		return pkt
	}

	type presetSim struct {
		rank            string
		cfg             Config
		expectMinL      float64
		expectMaxL      float64
		expectMaxTinyMs int
		expectMaxAllMs  int
		expectMaxPeakMs int // Guarantees ZERO +262ms trapped-packet spikes!
		protect130      bool
		protect85       bool
	}

	// Pack v19: 100% FIXED (ServerAdaptive=false on ALL 7!), ranked STRONGEST -> MILDEST!
	presets := []presetSim{
		{
			rank: "#7 STRONGEST: Anti-Fade 3-Sig Morph ★ (Solid 0ms-Tail)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "anti_fade_morph", MorphMinSec: 5, MorphMaxSec: 9,
				PresetId: "all_traffic_195", PresetName: "Anti-Fade Morph ★",
			},
			expectMinL: 24.0, expectMaxL: 35.5, expectMaxTinyMs: 1, expectMaxAllMs: 12, expectMaxPeakMs: 135, protect130: true,
		},
		{
			rank: "#6 2ND: Wave-Loss Anti-Fade Morph ★ (19-30% Shift)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "anti_fade_pulse", MorphMinSec: 5, MorphMaxSec: 9,
				PresetId: "strong_ooo_0loss", PresetName: "Wave Anti-Fade ★",
			},
			expectMinL: 20.0, expectMaxL: 33.5, expectMaxTinyMs: 1, expectMaxAllMs: 12, expectMaxPeakMs: 135, protect130: true,
		},
		{
			rank: "#5 3RD: First-Shot Fast Split Morph ★ (1st +0ms A/B Test)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 5, MorphMaxSec: 9,
				PresetId: "jiggle_clump", PresetName: "1st-Shot Split ★",
			},
			expectMinL: 22.0, expectMaxL: 34.5, expectMaxTinyMs: 1, expectMaxAllMs: 8, expectMaxPeakMs: 135, protect130: true, protect85: true,
		},
		{
			rank: "#4 4TH: Heavy Solid Split 96/120 (0% Bullet Drop, 0ms Tail)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 96, PulseOffMs: 120, PulseJitterMs: 20,
				PresetId: "fast_micro_hitch", PresetName: "Heavy Split 96/120",
			},
			expectMinL: 24.0, expectMaxL: 36.0, expectMaxTinyMs: 1, expectMaxAllMs: 14, expectMaxPeakMs: 135, protect130: true, protect85: true,
		},
		{
			rank: "#3 5TH: Tight Pure-0ms Morph (<=130B, Strict +0ms/0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms_fixed", MorphOnScalePct: 100, MorphOffScalePct: 90,
				MorphMinSec: 5, MorphMaxSec: 9,
				PresetId: "smooth_desync_med", PresetName: "Tight Pure0 Morph",
			},
			expectMinL: 25.0, expectMaxL: 35.5, expectMaxTinyMs: 1, expectMaxAllMs: 1, expectMaxPeakMs: 5, protect130: true,
		},
		{
			rank: "#2 6TH: Benchmark Pack v18 #7 Split Morph (Bug-Fixed)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_light", PresetName: "Ref v18 #7 Fix",
			},
			expectMinL: 22.0, expectMaxL: 34.5, expectMaxTinyMs: 1, expectMaxAllMs: 18, expectMaxPeakMs: 185, protect130: true, protect85: true,
		},
		{
			rank: "#1 MILDEST: Zero-Loss Full-Move Reverse (<=130B, 0% Drop)",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: true, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 0, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 58, PulseOffMs: 130, PulseJitterMs: 12,
				PresetId: "safe_shield_dtap", PresetName: "ZeroLoss FullRev",
			},
			expectMinL: 0.0, expectMaxL: 0.1, expectMaxTinyMs: 22, expectMaxAllMs: 22, expectMaxPeakMs: 95, protect130: true, protect85: true,
		},
	}

	for _, srv := range []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{label: "Fast40/s", downMod: 3, downLimit: 2},
		{label: "Slow30/s", downMod: 2, downLimit: 1},
	} {
		for _, ps := range presets {
			const totalPkts = 240 // 4.0s @ 60pps
			var sendTimes [totalPkts]time.Time
			var tsMu sync.Mutex
			var tinyDelaySumUs, tinyDelayCount, tinyDelayPeakUs int64
			var largeSent, largePass, medSent, medPass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					now := time.Now()
					if len(pkt) > 130 {
						largePass.Add(1)
					} else if len(pkt) >= 85 {
						medPass.Add(1)
					} else if len(pkt) < 60 && len(pkt) >= 30 {
						idx := (int(pkt[28]) << 8) | int(pkt[29])
						if idx >= 0 && idx < totalPkts {
							tsMu.Lock()
							sentAt := sendTimes[idx]
							if !sentAt.IsZero() {
								dUs := now.Sub(sentAt).Microseconds()
								if dUs < 0 {
									dUs = 0
								}
								tinyDelaySumUs += dUs
								tinyDelayCount++
								if dUs > tinyDelayPeakUs {
									tinyDelayPeakUs = dUs
								}
							}
							tsMu.Unlock()
						}
					}
				},
				func(pkt []byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			var avgDelaySum, avgDelaySamples, peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if ps.cfg.MorphMode && (i == 80 || i == 160) {
					ctrl.mu.Lock()
					prevStall := ctrl.cfg.BufferStall || ctrl.cfg.SplitHoldMinBytes > 0
					prevRev := ctrl.cfg.FlushReverse
					prevTail := ctrl.cfg.FlushTailDelayMs
					flushEpoch := ctrl.pulseEpoch
					nextP := (ctrl.morphPhase + 1) % 3
					ctrl.morphPhase = nextP
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, nextP)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 1)
					ctrl.mu.Unlock()
					if prevStall {
						ctrl.Upload.FlushHeldEpoch(0, prevRev, prevTail, flushEpoch)
					}
				}
				cfg, pulse, epoch := ctrl.GetConfigAndPulseEpoch()
				pkt := makeTaggedPkt(i)
				if len(pkt) > 130 {
					largeSent.Add(1)
				} else if len(pkt) >= 85 {
					medSent.Add(1)
				}
				tsMu.Lock()
				sendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulse, epoch)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.SubmitWithEpoch(pktDown, cfg, pulse, epoch)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			time.Sleep(180 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			tsMu.Lock()
			tinyAvgMs := 0
			if tinyDelayCount > 0 {
				tinyAvgMs = int(((tinyDelaySumUs / tinyDelayCount) + 500) / 1000)
			}
			tinyPeakMs := int((tinyDelayPeakUs + 500) / 1000)
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			t.Logf("[SIM PACK v19 %s] %-62s | loss=%.1f%% (%d/%d) | <60B=+%dms(pk +%dms) | All=+%dms(pk +%dms) | Scale=%d%% | 85-130B=%d/%d | >130B=%d/%d",
				srv.label, ps.rank, lossPct, st.PacketsDroppedUp, totalPkts, tinyAvgMs, tinyPeakMs, avgDelay, peakDelayMax, st.ServerScalePct,
				medPass.Load(), medSent.Load(), largePass.Load(), largeSent.Load())

			if lossPct < ps.expectMinL || lossPct > ps.expectMaxL {
				t.Errorf("[%s] %s: loss %.1f%% outside expected [%.1f%%, %.1f%%]", srv.label, ps.rank, lossPct, ps.expectMinL, ps.expectMaxL)
			}
			if tinyAvgMs > ps.expectMaxTinyMs {
				t.Errorf("[%s] %s: <60B avg delay +%dms exceeds +%dms!", srv.label, ps.rank, tinyAvgMs, ps.expectMaxTinyMs)
			}
			if avgDelay > ps.expectMaxAllMs {
				t.Errorf("[%s] %s: overall avg delay +%dms exceeds +%dms", srv.label, ps.rank, avgDelay, ps.expectMaxAllMs)
			}
			if peakDelayMax > ps.expectMaxPeakMs {
				t.Errorf("[%s] %s: peak delay +%dms exceeds +%dms (trapped packet leak!)", srv.label, ps.rank, peakDelayMax, ps.expectMaxPeakMs)
			}
			if ps.protect130 && largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B bullet fast-lane leaked! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load())
			}
			if ps.protect85 && medPass.Load() != medSent.Load() {
				t.Errorf("[%s] %s: 85-130B bullet shield leaked! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load())
			}
			if st.ServerScalePct != 100 {
				t.Errorf("[%s] %s: expected FIXED ServerScalePct == 100%%, got %d%%", srv.label, ps.rank, st.ServerScalePct)
			}
		}
	}
}

func TestSimulatePackV20AllSevenPresetsReal60Pps(t *testing.T) {
	// Live Samsung A15 NA->EU packet mix from Comments #64-#75 (~200,000+ real packets, combat >130B = 9%):
	// <42B 0%, 42-51B 52%, 52-59B 3% (<60B = 55%), 60-84B 10%, 85-130B 26%, >130B 9%
	pktDown := makeFakeIPv4Packet(17, 10687, 50000, 108) // 136B

	makeTaggedPkt := func(i int) []byte {
		r := (i * 37) % 100
		var payloadLen int
		switch {
		case r < 52:
			payloadLen = 20 // 48B (42..51B)
		case r < 55:
			payloadLen = 28 // 56B (52..59B)
		case r < 65:
			payloadLen = 46 // 74B (60..84B)
		case r < 91:
			payloadLen = 76 // 104B (85..130B)
		default:
			payloadLen = 124 // 152B (>130B)
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, payloadLen)
		pkt[28] = byte((i >> 8) & 0xff)
		pkt[29] = byte(i & 0xff)
		return pkt
	}

	type presetSim struct {
		rank            string
		cfg             Config
		expectMinL      float64
		expectMaxL      float64
		expectMaxTinyMs int
		expectMaxAllMs  int
		expectMaxPeakMs int
	}

	// Pack v20: 100% FIXED (ServerAdaptive=false on ALL 7!), 0.0% bullet loss on BOTH 85-130B & >130B across ALL 7!
	// Ranked STRONGEST -> MILDEST!
	presets := []presetSim{
		{
			rank: "#7 STRONGEST: Full-Shield Heavy Morph ★ (No >130B Leak, 34ms Tail)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphOnScalePct: 122, MorphOffScalePct: 104,
				MorphMinSec: 5, MorphMaxSec: 9,
				PresetId: "all_traffic_195", PresetName: "FullShield Morph ★",
			},
			expectMinL: 24.0, expectMaxL: 35.5, expectMaxTinyMs: 1, expectMaxAllMs: 24, expectMaxPeakMs: 215,
		},
		{
			rank: "#6 2ND: Heavy Full-Shield 125/135 ★ (4-Tick Punch, 0% Bullet Drop)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 125, PulseOffMs: 135, PulseJitterMs: 20,
				PresetId: "strong_ooo_0loss", PresetName: "Heavy Shield 125 ★",
			},
			expectMinL: 24.0, expectMaxL: 36.0, expectMaxTinyMs: 1, expectMaxAllMs: 26, expectMaxPeakMs: 215,
		},
		{
			rank: "#5 3RD: Ultra-Short-Gap Full-Shield 102/102 ★ (Max 102ms Gap)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 102, PulseOffMs: 102, PulseJitterMs: 14,
				PresetId: "jiggle_clump", PresetName: "ShortGap 102/102 ★",
			},
			expectMinL: 25.0, expectMaxL: 37.0, expectMaxTinyMs: 1, expectMaxAllMs: 24, expectMaxPeakMs: 195,
		},
		{
			rank: "#4 4TH: Full-Shield Double-Tap (85/50/98/145, 24ms Tail)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 24,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 85, DoubleTapGapMs: 50, DoubleTapOn2Ms: 98, PulseOffMs: 145, PulseJitterMs: 16,
				PresetId: "fast_micro_hitch", PresetName: "FullShield DTap",
			},
			expectMinL: 25.0, expectMaxL: 36.5, expectMaxTinyMs: 1, expectMaxAllMs: 22, expectMaxPeakMs: 185,
		},
		{
			rank: "#3 5TH: Heavy Split 115/130 <=130B (>130B Fast-Lane A/B Test)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 115, PulseOffMs: 130, PulseJitterMs: 18,
				PresetId: "smooth_desync_med", PresetName: "Split 115 <=130B",
			},
			expectMinL: 24.0, expectMaxL: 36.0, expectMaxTinyMs: 1, expectMaxAllMs: 20, expectMaxPeakMs: 205,
		},
		{
			rank: "#2 6TH: Benchmark Pack v18 #7 Split Morph (Bug-Fixed)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_light", PresetName: "Ref v18 #7 Fix",
			},
			expectMinL: 22.0, expectMaxL: 34.5, expectMaxTinyMs: 1, expectMaxAllMs: 18, expectMaxPeakMs: 185,
		},
		{
			rank: "#1 MILDEST: Light Full-Shield 95/140 (0% Bullet Drop, 34ms Tail)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 95, PulseOffMs: 140, PulseJitterMs: 16,
				PresetId: "safe_shield_dtap", PresetName: "Light Shield 95",
			},
			expectMinL: 20.0, expectMaxL: 31.5, expectMaxTinyMs: 1, expectMaxAllMs: 18, expectMaxPeakMs: 185,
		},
	}

	for _, srv := range []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{label: "Fast40/s", downMod: 3, downLimit: 2},
		{label: "Slow30/s", downMod: 2, downLimit: 1},
	} {
		for _, ps := range presets {
			const totalPkts = 240 // 4.0s @ 60pps
			var sendTimes [totalPkts]time.Time
			var tsMu sync.Mutex
			var tinyDelaySumUs, tinyDelayCount, tinyDelayPeakUs int64
			var largeSent, largePass, medSent, medPass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					now := time.Now()
					if len(pkt) > 130 {
						largePass.Add(1)
					} else if len(pkt) >= 85 {
						medPass.Add(1)
					} else if len(pkt) < 60 && len(pkt) >= 30 {
						idx := (int(pkt[28]) << 8) | int(pkt[29])
						if idx >= 0 && idx < totalPkts {
							tsMu.Lock()
							sentAt := sendTimes[idx]
							if !sentAt.IsZero() {
								dUs := now.Sub(sentAt).Microseconds()
								if dUs < 0 {
									dUs = 0
								}
								tinyDelaySumUs += dUs
								tinyDelayCount++
								if dUs > tinyDelayPeakUs {
									tinyDelayPeakUs = dUs
								}
							}
							tsMu.Unlock()
						}
					}
				},
				func(pkt []byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			var avgDelaySum, avgDelaySamples, peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if ps.cfg.MorphMode && (i == 80 || i == 160) {
					ctrl.mu.Lock()
					prevStall := ctrl.cfg.BufferStall || ctrl.cfg.SplitHoldMinBytes > 0
					prevRev := ctrl.cfg.FlushReverse
					prevTail := ctrl.cfg.FlushTailDelayMs
					flushEpoch := ctrl.pulseEpoch
					nextP := (ctrl.morphPhase + 1) % 3
					ctrl.morphPhase = nextP
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, nextP)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 1)
					ctrl.mu.Unlock()
					if prevStall {
						ctrl.Upload.FlushHeldEpoch(0, prevRev, prevTail, flushEpoch)
					}
				}
				cfg, pulse, epoch := ctrl.GetConfigAndPulseEpoch()
				pkt := makeTaggedPkt(i)
				if len(pkt) > 130 {
					largeSent.Add(1)
				} else if len(pkt) >= 85 {
					medSent.Add(1)
				}
				tsMu.Lock()
				sendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulse, epoch)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.SubmitWithEpoch(pktDown, cfg, pulse, epoch)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			time.Sleep(220 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			tsMu.Lock()
			tinyAvgMs := 0
			if tinyDelayCount > 0 {
				tinyAvgMs = int(((tinyDelaySumUs / tinyDelayCount) + 500) / 1000)
			}
			tinyPeakMs := int((tinyDelayPeakUs + 500) / 1000)
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			t.Logf("[SIM PACK v20 %s] %-66s | loss=%.1f%% (%d/%d) | <60B=+%dms(pk +%dms) | All=+%dms(pk +%dms) | Scale=%d%% | 85-130B=%d/%d | >130B=%d/%d",
				srv.label, ps.rank, lossPct, st.PacketsDroppedUp, totalPkts, tinyAvgMs, tinyPeakMs, avgDelay, peakDelayMax, st.ServerScalePct,
				medPass.Load(), medSent.Load(), largePass.Load(), largeSent.Load())

			if lossPct < ps.expectMinL || lossPct > ps.expectMaxL {
				t.Errorf("[%s] %s: loss %.1f%% outside expected [%.1f%%, %.1f%%]", srv.label, ps.rank, lossPct, ps.expectMinL, ps.expectMaxL)
			}
			if tinyAvgMs > ps.expectMaxTinyMs {
				t.Errorf("[%s] %s: <60B avg delay +%dms exceeds +%dms!", srv.label, ps.rank, tinyAvgMs, ps.expectMaxTinyMs)
			}
			if avgDelay > ps.expectMaxAllMs {
				t.Errorf("[%s] %s: overall avg delay +%dms exceeds +%dms", srv.label, ps.rank, avgDelay, ps.expectMaxAllMs)
			}
			if peakDelayMax > ps.expectMaxPeakMs {
				t.Errorf("[%s] %s: peak delay +%dms exceeds +%dms", srv.label, ps.rank, peakDelayMax, ps.expectMaxPeakMs)
			}
			// ALL 7 Pack v20 presets MUST have 0.0% bullet loss on BOTH 85-130B AND >130B!
			if largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B bullets dropped! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load())
			}
			if medPass.Load() != medSent.Load() {
				t.Errorf("[%s] %s: 85-130B bullets dropped! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load())
			}
			if st.ServerScalePct != 100 {
				t.Errorf("[%s] %s: expected FIXED ServerScalePct == 100%%, got %d%%", srv.label, ps.rank, st.ServerScalePct)
			}
		}
	}
}

func TestSymmetricOnJitterMatchesV130(t *testing.T) {
	ctrl := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrl.Stop()

	ctrl.mu.Lock()
	ctrl.cfg.SymmetricOnJitter = true
	var sumMs int64
	seenBelow60 := false
	seenAbove95 := false
	const n = 2000
	for i := 0; i < n; i++ {
		d := ctrl.nextPulseOnDurLocked(75, 30).Milliseconds()
		if d < 45 || d > 105 {
			ctrl.mu.Unlock()
			t.Fatalf("symmetric 75+/-30 out of range [45,105]: got %dms", d)
		}
		if d < 60 {
			seenBelow60 = true
		}
		if d > 95 {
			seenAbove95 = true
		}
		sumMs += d
	}
	ctrl.mu.Unlock()

	avg := float64(sumMs) / float64(n)
	if !seenBelow60 || !seenAbove95 {
		t.Fatalf("expected full symmetric spread [45..105ms], seenBelow60=%v seenAbove95=%v", seenBelow60, seenAbove95)
	}
	if avg < 72.0 || avg > 78.0 {
		t.Fatalf("expected symmetric average near 75ms (v1.3.0), got %.2fms", avg)
	}
}

func TestExactByteSizeXRayPrivacySafe(t *testing.T) {
	ctrl := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrl.Stop()

	mkPkt := func(totalLen int) []byte {
		p := make([]byte, totalLen)
		p[0] = 0x45
		p[9] = 17
		p[16], p[17], p[18], p[19] = 162, 62, 60, 25
		binary.BigEndian.PutUint16(p[20:22], 51000)
		binary.BigEndian.PutUint16(p[22:24], 10687)
		return p
	}
	cfg := Config{Enabled: false}
	for i := 0; i < 50; i++ {
		ctrl.Upload.SubmitWithEpoch(mkPkt(46), cfg, false, 0)
	}
	for i := 0; i < 30; i++ {
		ctrl.Upload.SubmitWithEpoch(mkPkt(96), cfg, false, 0)
	}
	for i := 0; i < 10; i++ {
		ctrl.Upload.SubmitWithEpoch(mkPkt(148), cfg, false, 0)
		ctrl.Upload.SubmitWithEpoch(mkPkt(300), cfg, false, 0)
		ctrl.Download.SubmitWithEpoch(mkPkt(180), cfg, false, 0)
	}

	// Force a >=1s diag window refresh
	ctrl.rateMu.Lock()
	ctrl.lastDiagAt = time.Now().Add(-2 * time.Second)
	ctrl.rateMu.Unlock()

	st := ctrl.SnapshotStats(true)
	t.Logf("Exact Up Byte X-Ray: %s | Down: %s", st.TopUpByteSizes, st.TopDownByteSizes)
	if st.TopUpByteSizes != "46B:50% 96B:30% 148B:10% 256+B:10%" {
		t.Fatalf("unexpected TopUpByteSizes: %q", st.TopUpByteSizes)
	}
	if st.TopDownByteSizes != "180B:100%" {
		t.Fatalf("unexpected TopDownByteSizes: %q", st.TopDownByteSizes)
	}
}

func TestSimulatePackV21AllNinePresetsReal60Pps(t *testing.T) {
	// Real 60 pps TDM traffic mix from 78 live reports: 55% <60B, 11% 60-84B, 27% 85-130B, 7% >130B
	pktSizes := []int{
		46, 46, 48, 48, 50, 50, 51, 51, 51, 51, 52, // 11/20 = 55% (<60B)
		68, 76,                                      //  2/20 = 10% (60-84B)
		92, 98, 106, 114, 122,                       //  5/20 = 25% (85-130B)
		148, 180,                                    //  2/20 = 10% (>130B)
	}
	makeTaggedPkt := func(seq int) []byte {
		sz := pktSizes[seq%len(pktSizes)]
		p := make([]byte, sz)
		p[0] = 0x45
		p[9] = 17
		p[16], p[17], p[18], p[19] = 162, 62, 60, 25
		binary.BigEndian.PutUint16(p[20:22], 51234)
		binary.BigEndian.PutUint16(p[22:24], 10687)
		binary.BigEndian.PutUint32(p[28:32], uint32(seq))
		return p
	}
	pktDown := make([]byte, 180)
	pktDown[0] = 0x45
	pktDown[9] = 17
	binary.BigEndian.PutUint16(pktDown[20:22], 10687)
	binary.BigEndian.PutUint16(pktDown[22:24], 51234)

	type presetSpec struct {
		rank            string
		cfg             Config
		expectMinL      float64
		expectMaxL      float64
		expectMaxTinyMs int
		expectMaxAllMs  int
		expectMaxLrgMs  int // HARD CHECK: ZERO >130B reverse-jail delay!
		protect130      bool
		protect85       bool
	}

	presets := []presetSpec{
		{
			rank: "#9 STRONGEST: V8+V15 Fusion ★ (ALL UDP, +0ms, Morph)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				SymmetricOnJitter: true, MorphMode: true, MorphStyle: "v8_v15_fusion",
				MorphMinSec: 6, MorphMaxSec: 10, PresetId: "all_traffic_195", PresetName: "V8+V15 Fusion ★",
			},
			expectMinL: 24.0, expectMaxL: 35.5, expectMaxTinyMs: 0, expectMaxAllMs: 0, expectMaxLrgMs: 1,
		},
		{
			rank: "#8 2ND: ★ EXACT Pack v8 #7 (MAX Timed 75/165 ALL, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				SymmetricOnJitter: true, PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "Exact v8 #7 75/165",
			},
			expectMinL: 24.0, expectMaxL: 35.5, expectMaxTinyMs: 0, expectMaxAllMs: 0, expectMaxLrgMs: 1,
		},
		{
			rank: "#7 3RD: ★ EXACT Pack v15 #6 Locked 1.22x (<=130B, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "jiggle_clump", PresetName: "Exact v15 #6 1.22x",
			},
			expectMinL: 22.0, expectMaxL: 34.5, expectMaxTinyMs: 0, expectMaxAllMs: 0, expectMaxLrgMs: 1, protect130: true,
		},
		{
			rank: "#6 4TH: Tight V8 Symmetric 70/154 ALL ★ (+0ms, Short Gap)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				SymmetricOnJitter: true, PulseOnMs: 70, PulseOffMs: 154, PulseJitterMs: 24,
				PresetId: "strong_ooo_0loss", PresetName: "Tight V8 70/154 ★",
			},
			expectMinL: 24.0, expectMaxL: 35.5, expectMaxTinyMs: 0, expectMaxAllMs: 0, expectMaxLrgMs: 1,
		},
		{
			rank: "#5 5TH: Tight Pure-0ms Heavy Morph (<=130B, +0ms, Short Gap)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms_fixed", MorphOnScalePct: 100, MorphOffScalePct: 100,
				MorphMinSec: 6, MorphMaxSec: 10, PresetId: "fast_micro_hitch", PresetName: "Tight Pure0 Morph",
			},
			expectMinL: 23.0, expectMaxL: 35.5, expectMaxTinyMs: 0, expectMaxAllMs: 0, expectMaxLrgMs: 1, protect130: true,
		},
		{
			rank: "#4 6TH: ★ EXACT Pack v18 #7 Split Morph (<=130B, 34ms Tail)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "Exact v18 #7 Split",
			},
			expectMinL: 21.0, expectMaxL: 33.0, expectMaxTinyMs: 1, expectMaxAllMs: 14, expectMaxLrgMs: 1, protect130: true, protect85: true,
		},
		{
			rank: "#3 7TH: ★ EXACT Pack v14 #4 Classic Morph (<=130B, +2ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "Exact v14 #4 Morph",
			},
			expectMinL: 21.0, expectMaxL: 34.0, expectMaxTinyMs: 6, expectMaxAllMs: 8, expectMaxLrgMs: 1, protect130: true,
		},
		{
			rank: "#2 8TH: Exact Pack v15 #6 Base 1.00x (<=130B, +0ms, Control)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 100, MorphOffScalePct: 100,
				PresetId: "smooth_desync_light", PresetName: "Exact v15 #6 1.0x",
			},
			expectMinL: 21.0, expectMaxL: 34.0, expectMaxTinyMs: 0, expectMaxAllMs: 0, expectMaxLrgMs: 1, protect130: true,
		},
		{
			rank: "#1 MILDEST: Safe <85B Double-Tap (0% Bullet/Reload Drop, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 84,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				SymmetricOnJitter: true, PulseOnMs: 80, DoubleTapGapMs: 46, DoubleTapOn2Ms: 84,
				PulseOffMs: 215, PulseJitterMs: 18,
				PresetId: "safe_shield_dtap", PresetName: "Safe <85B DTap",
			},
			expectMinL: 18.0, expectMaxL: 29.0, expectMaxTinyMs: 0, expectMaxAllMs: 0, expectMaxLrgMs: 1, protect130: true, protect85: true,
		},
	}

	servers := []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{"Fast 40/s", 3, 2},
		{"Slow 30/s", 2, 1},
	}

	const totalPkts = 240 // 4.0 seconds @ 60 pps
	for _, srv := range servers {
		for _, ps := range presets {
			var tsMu sync.Mutex
			sendTimes := make([]time.Time, totalPkts)
			var tinyDelaySumUs, tinyDelayCount, largeDelayPeakUs int64
			var medSent, medPass, largeSent, largePass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) >= 32 {
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						if seq >= 0 && seq < totalPkts {
							tsMu.Lock()
							sentAt := sendTimes[seq]
							if !sentAt.IsZero() {
								dUs := time.Since(sentAt).Microseconds()
								if len(pkt) < 60 {
									tinyDelaySumUs += dUs
									tinyDelayCount++
								}
								if len(pkt) > 130 && dUs > largeDelayPeakUs {
									largeDelayPeakUs = dUs
								}
							}
							tsMu.Unlock()
						}
					}
					if len(pkt) > 130 {
						largePass.Add(1)
					} else if len(pkt) >= 85 {
						medPass.Add(1)
					}
				},
				func([]byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			var avgDelaySum, avgDelaySamples, peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if ps.cfg.MorphMode && (i == 80 || i == 160) {
					ctrl.mu.Lock()
					ctrl.morphPhase = (ctrl.morphPhase + 1) % 3
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, ctrl.morphPhase)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 0)
					ctrl.mu.Unlock()
				}
				cfg, pulse, epoch := ctrl.GetConfigAndPulseEpoch()
				pkt := makeTaggedPkt(i)
				if len(pkt) > 130 {
					largeSent.Add(1)
				} else if len(pkt) >= 85 {
					medSent.Add(1)
				}
				tsMu.Lock()
				sendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulse, epoch)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.SubmitWithEpoch(pktDown, cfg, pulse, epoch)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			time.Sleep(180 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			tsMu.Lock()
			tinyAvgMs := 0
			if tinyDelayCount > 0 {
				tinyAvgMs = int(((tinyDelaySumUs / tinyDelayCount) + 500) / 1000)
			}
			largePeakMs := int((largeDelayPeakUs + 500) / 1000)
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			t.Logf("[SIM PACK v21 %s] %-62s | loss=%.1f%% (%d/%d) | <60B=+%dms | >130B pk=+%dms | All=+%dms(pk +%dms) | Scale=%d%% | 85-130B=%d/%d | >130B=%d/%d",
				srv.label, ps.rank, lossPct, st.PacketsDroppedUp, totalPkts, tinyAvgMs, largePeakMs, avgDelay, peakDelayMax, st.ServerScalePct,
				medPass.Load(), medSent.Load(), largePass.Load(), largeSent.Load())

			if lossPct < ps.expectMinL || lossPct > ps.expectMaxL {
				t.Errorf("[%s] %s: loss %.1f%% outside [%.1f%%, %.1f%%]", srv.label, ps.rank, lossPct, ps.expectMinL, ps.expectMaxL)
			}
			if tinyAvgMs > ps.expectMaxTinyMs {
				t.Errorf("[%s] %s: <60B avg +%dms > +%dms", srv.label, ps.rank, tinyAvgMs, ps.expectMaxTinyMs)
			}
			if avgDelay > ps.expectMaxAllMs {
				t.Errorf("[%s] %s: overall avg +%dms > +%dms", srv.label, ps.rank, avgDelay, ps.expectMaxAllMs)
			}
			if largePeakMs > ps.expectMaxLrgMs {
				t.Errorf("[%s] %s: >130B peak delay +%dms > +%dms (RELOAD JAIL VIOLATION!)", srv.label, ps.rank, largePeakMs, ps.expectMaxLrgMs)
			}
			if ps.protect130 && largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B dropped! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load())
			}
			if ps.protect85 && medPass.Load() != medSent.Load() {
				t.Errorf("[%s] %s: 85-130B dropped! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load())
			}
			if st.ServerScalePct != 100 {
				t.Errorf("[%s] %s: expected FIXED Scale=100%%, got %d%%", srv.label, ps.rank, st.ServerScalePct)
			}
		}
	}
}

func TestSimulatePackV22AllElevenPresetsReal60Pps(t *testing.T) {
	// EXACT Comment #80 live Samsung A15 Exact Byte X-Ray distribution (100-packet repeating cycle = 100% real ratios!):
	//   45B: 41%, 46B: 10% (51% <=50B!) | 57B: 5% (56% <60B) | 60-84B: 12% | 85-130B: 25% | >130B: 7% (3% 260B + 4% 148/180B)
	var pktSizes []int
	for i := 0; i < 41; i++ {
		pktSizes = append(pktSizes, 45)
	}
	for i := 0; i < 10; i++ {
		pktSizes = append(pktSizes, 46)
	}
	for i := 0; i < 5; i++ {
		pktSizes = append(pktSizes, 57)
	}
	for _, s := range []int{64, 68, 72, 76, 80, 81, 81, 82, 82, 74, 78, 83} {
		pktSizes = append(pktSizes, s)
	}
	for i := 0; i < 25; i++ {
		med := []int{88, 93, 95, 102, 114, 122}[i%6]
		pktSizes = append(pktSizes, med)
	}
	for _, s := range []int{148, 164, 180, 210, 260, 260, 260} {
		pktSizes = append(pktSizes, s)
	}
	// Deterministic interleave so 45B/46B/combat packets are realistically mixed across every 100ms window!
	interleaved := make([]int, len(pktSizes))
	for i := range pktSizes {
		interleaved[i] = pktSizes[(i*37)%len(pktSizes)]
	}

	makeTaggedPkt := func(seq int) []byte {
		sz := interleaved[seq%len(interleaved)]
		p := make([]byte, sz)
		p[0] = 0x45
		p[9] = 17
		p[16], p[17], p[18], p[19] = 162, 62, 60, 25
		binary.BigEndian.PutUint16(p[20:22], 51234)
		binary.BigEndian.PutUint16(p[22:24], 10687)
		binary.BigEndian.PutUint32(p[28:32], uint32(seq))
		return p
	}
	pktDown := make([]byte, 180)
	pktDown[0] = 0x45
	pktDown[9] = 17
	binary.BigEndian.PutUint16(pktDown[20:22], 10687)
	binary.BigEndian.PutUint16(pktDown[22:24], 51234)

	type presetSpec struct {
		rank             string
		cfg              Config
		expectMinL       float64
		expectMaxL       float64
		expectMaxAllMs   int
		expectMaxOver50  int // peak delay ms on >50B packets when protectOver50 is true
		expectMaxLrgMs   int // HARD CHECK: ZERO >130B reload-jail delay on EVERY preset!
		protectOver50    bool
		protectOver59    bool
		protect85        bool
		protect130       bool
	}

	presets := []presetSpec{
		{
			rank: "#11 NEW: 45-46B MAX 220ms Hole (<=50B ONLY, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 50,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 220, PulseOffMs: 110, PulseJitterMs: 25,
				PresetId: "all_traffic_195", PresetName: "45-46B MAX 220ms ★",
			},
			expectMinL: 24.0, expectMaxL: 38.0, expectMaxAllMs: 1, expectMaxOver50: 1, expectMaxLrgMs: 1,
			protectOver50: true, protect85: true, protect130: true,
		},
		{
			rank: "#10 NEW: 45-46B Sweet 165ms Hole (<=50B ONLY, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 50,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 165, PulseOffMs: 115, PulseJitterMs: 25,
				PresetId: "strong_ooo_0loss", PresetName: "45-46B 165ms Hole ★",
			},
			expectMinL: 20.0, expectMaxL: 35.0, expectMaxAllMs: 1, expectMaxOver50: 1, expectMaxLrgMs: 1,
			protectOver50: true, protect85: true, protect130: true,
		},
		{
			rank: "#9 NEW: 45-46B Keep-Latest 165ms Snap (<=50B, +1ms)",
			cfg: Config{
				Enabled: true, BufferStall: true, StallKeepLatest: 1, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 50,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 165, PulseOffMs: 110, PulseJitterMs: 20,
				PresetId: "jiggle_clump", PresetName: "45-46B KL-Snap 165 ★",
			},
			expectMinL: 16.0, expectMaxL: 32.0, expectMaxAllMs: 4, expectMaxOver50: 1, expectMaxLrgMs: 1,
			protectOver50: true, protect85: true, protect130: true,
		},
		{
			rank: "#8 NEW: <85B Big 140ms Hole (42-84B ONLY, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 84,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 140, PulseOffMs: 145, PulseJitterMs: 20,
				PresetId: "fast_micro_hitch", PresetName: "<85B Big 140ms ★",
			},
			expectMinL: 24.0, expectMaxL: 38.0, expectMaxAllMs: 1, expectMaxLrgMs: 1,
			protect85: true, protect130: true,
		},
		{
			rank: "#7 NEW: <60B Big 155ms Hole (42-59B ONLY, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 59,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 155, PulseOffMs: 120, PulseJitterMs: 20,
				PresetId: "new_59b_big_hole", PresetName: "<60B Big 155ms ★",
			},
			expectMinL: 22.0, expectMaxL: 37.0, expectMaxAllMs: 1, expectMaxLrgMs: 1,
			protectOver59: true, protect85: true, protect130: true,
		},
		{
			rank: "#6 NEW: 45-46B Big Double-Tap 115/45/120 (<=50B, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 50,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 115, DoubleTapGapMs: 45, DoubleTapOn2Ms: 120, PulseOffMs: 185, PulseJitterMs: 18,
				PresetId: "new_50b_dtap_big", PresetName: "45-46B Big DTap ★",
			},
			expectMinL: 18.0, expectMaxL: 33.0, expectMaxAllMs: 1, expectMaxOver50: 1, expectMaxLrgMs: 1,
			protectOver50: true, protect85: true, protect130: true,
		},
		{
			rank: "#5 NEW: 45-46B 0%-Loss Split-Tick Reverse 145ms (<=50B)",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: true, FlushTailDelayMs: 34,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 50,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 145, PulseOffMs: 115, PulseJitterMs: 20,
				PresetId: "new_50b_rev_0loss", PresetName: "45-46B 0%-Loss Rev",
			},
			expectMinL: 0.0, expectMaxL: 0.5, expectMaxAllMs: 36, expectMaxOver50: 1, expectMaxLrgMs: 1,
			protectOver50: true, protect85: true, protect130: true,
		},
		{
			rank: "#4 OLD WINNER: Pack v18 #7 Split Morph (<=130B, 34ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
			expectMinL: 20.0, expectMaxL: 34.0, expectMaxAllMs: 16, expectMaxLrgMs: 1,
			protect85: true, protect130: true,
		},
		{
			rank: "#3 OLD WINNER: Exact Pack v8 #7 (75/165 ALL, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
			expectMinL: 24.0, expectMaxL: 35.5, expectMaxAllMs: 1, expectMaxLrgMs: 1,
		},
		{
			rank: "#2 OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
			expectMinL: 22.0, expectMaxL: 35.0, expectMaxAllMs: 1, expectMaxLrgMs: 1,
			protect130: true,
		},
		{
			rank: "#1 OLD WINNER: Pack v14 #4 Classic Morph (<=130B, +2ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "OLD v14 #4 Morph ★",
			},
			expectMinL: 20.0, expectMaxL: 34.0, expectMaxAllMs: 8, expectMaxLrgMs: 1,
			protect130: true,
		},
	}

	servers := []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{"Fast 40/s", 3, 2},
		{"Slow 30/s", 2, 1},
	}

	const totalPkts = 240 // 4.0 seconds @ 60 pps
	for _, srv := range servers {
		for _, ps := range presets {
			var tsMu sync.Mutex
			sendTimes := make([]time.Time, totalPkts)
			var over50PeakUs, largeDelayPeakUs int64
			var sub50Sent, sub50Pass, over50Sent, over50Pass, over59Sent, over59Pass, medSent, medPass, largeSent, largePass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) >= 32 {
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						if seq >= 0 && seq < totalPkts {
							tsMu.Lock()
							sentAt := sendTimes[seq]
							if !sentAt.IsZero() {
								dUs := time.Since(sentAt).Microseconds()
								if len(pkt) > 50 && dUs > over50PeakUs {
									over50PeakUs = dUs
								}
								if len(pkt) > 130 && dUs > largeDelayPeakUs {
									largeDelayPeakUs = dUs
								}
							}
							tsMu.Unlock()
						}
					}
					if len(pkt) <= 50 {
						sub50Pass.Add(1)
					} else {
						over50Pass.Add(1)
					}
					if len(pkt) > 59 {
						over59Pass.Add(1)
					}
					if len(pkt) > 130 {
						largePass.Add(1)
					} else if len(pkt) >= 85 {
						medPass.Add(1)
					}
				},
				func([]byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			var avgDelaySum, avgDelaySamples, peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if ps.cfg.MorphMode && (i == 80 || i == 160) {
					ctrl.mu.Lock()
					ctrl.morphPhase = (ctrl.morphPhase + 1) % 3
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, ctrl.morphPhase)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 0)
					ctrl.mu.Unlock()
				}
				cfg, pulse, epoch := ctrl.GetConfigAndPulseEpoch()
				pkt := makeTaggedPkt(i)
				if len(pkt) <= 50 {
					sub50Sent.Add(1)
				} else {
					over50Sent.Add(1)
				}
				if len(pkt) > 59 {
					over59Sent.Add(1)
				}
				if len(pkt) > 130 {
					largeSent.Add(1)
				} else if len(pkt) >= 85 {
					medSent.Add(1)
				}
				tsMu.Lock()
				sendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulse, epoch)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.SubmitWithEpoch(pktDown, cfg, pulse, epoch)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			time.Sleep(240 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			tsMu.Lock()
			over50PeakMs := int((over50PeakUs + 500) / 1000)
			largePeakMs := int((largeDelayPeakUs + 500) / 1000)
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			sub50LossPct := 0.0
			if sub50Sent.Load() > 0 {
				sub50LossPct = float64(sub50Sent.Load()-sub50Pass.Load()) * 100.0 / float64(sub50Sent.Load())
			}
			t.Logf("[SIM PACK v22 %s] %-56s | TotL=%.1f%% | 45-46B_L=%.1f%% | >50B=%d/%d(pk+%dms) | 85-130B=%d/%d | >130B=%d/%d(pk+%dms) | All=+%dms(pk+%dms)",
				srv.label, ps.rank, lossPct, sub50LossPct,
				over50Pass.Load(), over50Sent.Load(), over50PeakMs,
				medPass.Load(), medSent.Load(),
				largePass.Load(), largeSent.Load(), largePeakMs,
				avgDelay, peakDelayMax)

			if lossPct < ps.expectMinL || lossPct > ps.expectMaxL {
				t.Errorf("[%s] %s: total loss %.1f%% outside [%.1f%%, %.1f%%]", srv.label, ps.rank, lossPct, ps.expectMinL, ps.expectMaxL)
			}
			if avgDelay > ps.expectMaxAllMs {
				t.Errorf("[%s] %s: overall avg +%dms > +%dms", srv.label, ps.rank, avgDelay, ps.expectMaxAllMs)
			}
			if ps.protectOver50 && (over50Pass.Load() != over50Sent.Load() || over50PeakMs > ps.expectMaxOver50) {
				t.Errorf("[%s] %s: >50B touched! passed %d/%d pk +%dms", srv.label, ps.rank, over50Pass.Load(), over50Sent.Load(), over50PeakMs)
			}
			if ps.protectOver59 && over59Pass.Load() != over59Sent.Load() {
				t.Errorf("[%s] %s: >59B dropped! passed %d/%d", srv.label, ps.rank, over59Pass.Load(), over59Sent.Load())
			}
			if ps.protect85 && medPass.Load() != medSent.Load() {
				t.Errorf("[%s] %s: 85-130B dropped! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load())
			}
			if ps.protect130 && largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B dropped! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load())
			}
			if largePeakMs > ps.expectMaxLrgMs {
				t.Errorf("[%s] %s: >130B peak +%dms > +%dms (RELOAD JAIL VIOLATION!)", srv.label, ps.rank, largePeakMs, ps.expectMaxLrgMs)
			}
			if st.ServerScalePct != 100 {
				t.Errorf("[%s] %s: expected FIXED Scale=100%%, got %d%%", srv.label, ps.rank, st.ServerScalePct)
			}
		}
	}
}

func TestSplitOooDelayMsZeroHoldScopedProtection(t *testing.T) {
	var mu sync.Mutex
	var emittedSeqs []byte
	var maxShootDelayMs int64
	var largeDelayMs int64

	ctrl := NewImpairmentController(
		func(pkt []byte) {
			if len(pkt) >= 36 {
				seq := pkt[28]
				sentNs := int64(binary.BigEndian.Uint64(pkt[28+1 : 28+9]))
				dMs := time.Since(time.Unix(0, sentNs)).Milliseconds()
				mu.Lock()
				if len(pkt) >= 85 && len(pkt) <= 130 {
					emittedSeqs = append(emittedSeqs, seq)
					if dMs > maxShootDelayMs {
						maxShootDelayMs = dMs
					}
				} else if len(pkt) > 130 && dMs > largeDelayMs {
					largeDelayMs = dMs
				}
				mu.Unlock()
			}
		},
		func(pkt []byte) {},
		nil,
	)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:           true,
		Blackout:          true,
		UdpOnly:           true,
		MinPacketBytes:    42,
		MaxPacketBytes:    130,
		SplitHoldMinBytes: 85,
		SplitOooDelayMs:   34,
		Direction:         "upload",
		PreserveOrder:     false,
		PulseOnMs:         400,
		PulseOffMs:        400,
		PresetId:          "split_ooo_test",
	})

	makeSeqPkt := func(payloadLen int, seq byte) []byte {
		pkt := makeFakeIPv4Packet(17, 50000, 10687, payloadLen)
		pkt[28] = seq
		binary.BigEndian.PutUint64(pkt[29:37], uint64(time.Now().UnixNano()))
		return pkt
	}

	cfg, _, epoch := ctrl.GetConfigAndPulseEpoch()
	// 1. During ON pulse: <85B dropped, >130B immediate +0ms, 85-130B alternating +0ms vs +34ms OOO (ZERO 400ms hold jail!).
	ctrl.Upload.SubmitWithEpoch(makeSeqPkt(17, 0), cfg, true, epoch)   // 45B -> dropped
	ctrl.Upload.SubmitWithEpoch(makeSeqPkt(124, 99), cfg, true, epoch) // 152B -> immediate +0ms
	for seq := byte(1); seq <= 4; seq++ {
		ctrl.Upload.SubmitWithEpoch(makeSeqPkt(76, seq), cfg, true, epoch) // 104B
		time.Sleep(12 * time.Millisecond)
	}
	// 2. During OFF pulse: <85B passes, 85-130B STILL gets always-on OOO micro-swap (ZERO clean OFF gap while scoped-in!).
	for seq := byte(5); seq <= 6; seq++ {
		ctrl.Upload.SubmitWithEpoch(makeSeqPkt(76, seq), cfg, false, epoch) // 104B
		time.Sleep(12 * time.Millisecond)
	}
	time.Sleep(70 * time.Millisecond)

	mu.Lock()
	seqs := append([]byte(nil), emittedSeqs...)
	shootPk := maxShootDelayMs
	lrgPk := largeDelayMs
	mu.Unlock()

	if len(seqs) != 6 {
		t.Fatalf("expected 100%% (6/6) 85-130B shooting packets delivered with 0%% loss, got %d (%v)", len(seqs), seqs)
	}
	if ctrl.Upload.packetsDropped.Load() != 1 {
		t.Fatalf("expected ONLY the 45B movement packet dropped, got %d", ctrl.Upload.packetsDropped.Load())
	}
	if shootPk > 75 {
		t.Fatalf("expected ZERO 400ms hold jail (85-130B peak <=75ms), got +%dms", shootPk)
	}
	if lrgPk > 10 {
		t.Fatalf("expected >130B reload packet immediate +0ms, got +%dms", lrgPk)
	}
	// Prove actual out-of-order reversal occurred (e.g. seq 3 before seq 2, or seq 5 before seq 4):
	inversions := 0
	for i := 1; i < len(seqs); i++ {
		if seqs[i] < seqs[i-1] {
			inversions++
		}
	}
	if inversions == 0 {
		t.Fatalf("expected out-of-order swaps on 85-130B shooting packets, got strictly ordered %v", seqs)
	}
}

func TestV1310QuietVsFightExactBytesAndGapAnd5sReplay(t *testing.T) {
	ctrl := NewImpairmentController(func(pkt []byte) {}, func(pkt []byte) {}, nil)
	defer ctrl.Stop()

	ctrl.ApplyConfig(Config{
		Enabled:        true,
		Blackout:       true,
		UdpOnly:        true,
		MinPacketBytes: 42,
		MaxPacketBytes: 84,
		Direction:      "upload",
		PulseOnMs:      115,
		PulseOffMs:     105,
		PresetId:       "sensor_test",
	})

	pktQuiet := makeFakeIPv4Packet(17, 50000, 10687, 17) // 45B
	pktFight := makeFakeIPv4Packet(17, 50000, 10687, 65) // 93B
	pktDown := makeFakeIPv4Packet(17, 10687, 50000, 108) // 136B

	// Phase 1: Quiet walking (55 pps, 100% 45B) for 1.1s -> flips inMatch=true, inGunfight=false, populates Quiet bucket!
	for i := 0; i < 60; i++ {
		cfg, pulse, ep := ctrl.GetConfigAndPulseEpoch()
		ctrl.Upload.SubmitWithEpoch(pktQuiet, cfg, pulse, ep)
		if i%2 == 0 {
			ctrl.Download.SubmitWithEpoch(pktDown, cfg, pulse, ep)
		}
		if i == 28 || i == 58 {
			_ = ctrl.SnapshotStats(true)
		}
		time.Sleep(18 * time.Millisecond)
	}
	// Phase 2: Scoped-in gunfight (68 pps, 60% 93B) for 1.1s -> flips inGunfight=true, populates Fight bucket!
	for i := 0; i < 72; i++ {
		cfg, pulse, ep := ctrl.GetConfigAndPulseEpoch()
		if i%5 < 3 {
			ctrl.Upload.SubmitWithEpoch(pktFight, cfg, pulse, ep)
		} else {
			ctrl.Upload.SubmitWithEpoch(pktQuiet, cfg, pulse, ep)
		}
		if i%2 == 0 {
			ctrl.Download.SubmitWithEpoch(pktDown, cfg, pulse, ep)
		}
		if i == 35 || i == 70 {
			_ = ctrl.SnapshotStats(true)
		}
		time.Sleep(15 * time.Millisecond)
	}

	st := ctrl.SnapshotStats(true)
	t.Logf("Quiet=[%s] | Fight=[%s] | Win10s=[%s] | Gap U%d/%d D%d/%dms | 5s=[%s]",
		st.TopUpBytesQuiet, st.TopUpBytesFight, st.TopUpBytes10s,
		st.UpGapP50Ms, st.UpGapP95Ms, st.DownGapP50Ms, st.DownGapP95Ms, st.Recent5sFight)

	if !strings.Contains(st.TopUpBytesQuiet, "45B:") {
		t.Fatalf("expected Quiet exact bytes to contain 45B, got %q", st.TopUpBytesQuiet)
	}
	if !strings.Contains(st.TopUpBytesFight, "93B:") {
		t.Fatalf("expected Fight exact bytes to contain 93B, got %q", st.TopUpBytesFight)
	}
	if st.TopUpBytes10s == "" {
		t.Fatalf("expected TopUpBytes10s non-empty")
	}
	if st.UpGapP50Ms < 10 || st.UpGapP50Ms > 30 || st.DownGapP50Ms < 20 || st.DownGapP50Ms > 55 {
		t.Fatalf("expected realistic gap p50s (Up~15-18ms, Down~30-36ms), got U%d/%d D%d/%d",
			st.UpGapP50Ms, st.UpGapP95Ms, st.DownGapP50Ms, st.DownGapP95Ms)
	}
	if !strings.Contains(st.Recent5sFight, "dn") || !strings.Contains(st.Recent5sFight, "%)") {
		t.Fatalf("expected compact 5s fight replay string, got %q", st.Recent5sFight)
	}
}

func TestSimulatePackV23AllTenPresetsReal60Pps(t *testing.T) {
	// Real Samsung A15 NA->EU exact-byte mix from Comment #83 (215,901 live UDP packets!):
	// 45B=48%, 46B=3% (42-51B=51%), 57B=5% (52-59B), 60-84B(81B/79B)=12%, 85-130B(93B/94B)=25%, >130B(256+B)=7%
	pktDown := makeFakeIPv4Packet(17, 10687, 50000, 108) // 136B

	makeTaggedPkt := func(i int) []byte {
		// Simulate 3s normal Comment #83 mix + 1s scoped-in gunfight burst (i >= 180: 50% 85-130B shooting!)
		r := (i * 37) % 100
		var payloadLen int
		if i >= 180 {
			switch {
			case r < 30:
				payloadLen = 17 // 45B
			case r < 42:
				payloadLen = 53 // 81B
			case r < 92:
				payloadLen = 65 // 93B (50% scoped-in shooting!)
			default:
				payloadLen = 124 // 152B (>130B reload)
			}
		} else {
			switch {
			case r < 48:
				payloadLen = 17 // 45B exact IP
			case r < 51:
				payloadLen = 18 // 46B exact IP
			case r < 56:
				payloadLen = 29 // 57B exact IP
			case r < 68:
				payloadLen = 53 // 81B exact IP (60-84B)
			case r < 93:
				payloadLen = 65 // 93B exact IP (85-130B scoped-in shooting+movement)
			default:
				payloadLen = 124 // 152B exact IP (>130B reload/scope-in)
			}
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, payloadLen)
		binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
		return pkt
	}

	type presetSpec struct {
		rank           string
		cfg            Config
		expectMinL     float64
		expectMaxL     float64
		expectMaxAllMs int
		expectMaxMedMs int
		expectMaxLrgMs int
		expectShootOoo bool
		protect85      bool
		protect130     bool
	}

	presets := []presetSpec{
		{
			rank: "#10 NEW: <85B Hole 115/115 + Always-On 85-130B 52ms Swap",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				SplitHoldMinBytes: 85, SplitOooDelayMs: 52,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 115, PulseOffMs: 115, PulseJitterMs: 18,
				PresetId: "all_traffic_195", PresetName: "<85B Hole+Swap ★",
			},
			expectMinL: 24.0, expectMaxL: 37.0, expectMaxAllMs: 18, expectMaxMedMs: 75, expectMaxLrgMs: 2,
			expectShootOoo: true, protect85: true, protect130: true,
		},
		{
			rank: "#9 NEW: <85B KL-Snap 135/92 + Always-On 85-130B 52ms Swap",
			cfg: Config{
				Enabled: true, BufferStall: true, StallKeepLatest: 1, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				SplitHoldMinBytes: 85, SplitOooDelayMs: 52,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 135, PulseOffMs: 92, PulseJitterMs: 18,
				PresetId: "strong_ooo_0loss", PresetName: "<85B KL-Snap+Swap ★",
			},
			expectMinL: 20.0, expectMaxL: 36.0, expectMaxAllMs: 20, expectMaxMedMs: 75, expectMaxLrgMs: 2,
			expectShootOoo: true, protect85: true, protect130: true,
		},
		{
			rank: "#8 NEW: Zero-Timer <85B Burst 48/62 + Always-On 52ms Swap",
			cfg: Config{
				Enabled: true, LossPercent: 48.0, BurstCorrelation: 62.0, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				SplitHoldMinBytes: 85, SplitOooDelayMs: 52,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PresetId: "fast_micro_hitch", PresetName: "Zero-Timer Burst+Swap ★",
			},
			expectMinL: 16.0, expectMaxL: 40.0, expectMaxAllMs: 18, expectMaxMedMs: 75, expectMaxLrgMs: 2,
			expectShootOoo: true, protect85: true, protect130: true,
		},
		{
			rank: "#7 NEW: <85B Double-Tap 100/44/105 + Always-On 48ms Swap",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				SplitHoldMinBytes: 85, SplitOooDelayMs: 48,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 100, DoubleTapGapMs: 44, DoubleTapOn2Ms: 105, PulseOffMs: 160, PulseJitterMs: 16,
				PresetId: "jiggle_clump", PresetName: "<85B DTap+Swap ★",
			},
			expectMinL: 22.0, expectMaxL: 37.0, expectMaxAllMs: 17, expectMaxMedMs: 72, expectMaxLrgMs: 2,
			expectShootOoo: true, protect85: true, protect130: true,
		},
		{
			rank: "#6 NEW: 0%-Loss Always-On 42-130B Bimodal OOO Chaos",
			cfg: Config{
				Enabled: true, BimodalJitter: true, JitterMs: 52, SpikeProbPercent: 48.0, MaxAddedDelayMs: 60,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PresetId: "new_zero_loss_ooo_all", PresetName: "0%-Loss OOO Chaos ★",
			},
			expectMinL: 0.0, expectMaxL: 0.5, expectMaxAllMs: 34, expectMaxMedMs: 85, expectMaxLrgMs: 2,
			expectShootOoo: true, protect85: true, protect130: true,
		},
		{
			rank: "#5 REF: Pack v22 #8 <85B Big 140ms (+0ms Benchmark)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 84,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 140, PulseOffMs: 145, PulseJitterMs: 20,
				PresetId: "new_84b_140_ref", PresetName: "Ref v22 #8 <85B 140",
			},
			expectMinL: 22.0, expectMaxL: 38.0, expectMaxAllMs: 2, expectMaxMedMs: 2, expectMaxLrgMs: 2,
			protect85: true, protect130: true,
		},
		{
			rank: "#4 OLD WINNER: Pack v18 #7 Split Morph (<=130B, 34ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
			expectMinL: 18.0, expectMaxL: 35.0, expectMaxAllMs: 22, expectMaxMedMs: 210, expectMaxLrgMs: 2,
			protect85: true, protect130: true,
		},
		{
			rank: "#3 OLD WINNER: Exact Pack v8 #7 (75/165 ALL, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
			expectMinL: 22.0, expectMaxL: 38.0, expectMaxAllMs: 2, expectMaxMedMs: 2, expectMaxLrgMs: 2,
		},
		{
			rank: "#2 OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
			expectMinL: 22.0, expectMaxL: 38.0, expectMaxAllMs: 2, expectMaxMedMs: 2, expectMaxLrgMs: 2,
			protect130: true,
		},
		{
			rank: "#1 OLD WINNER: Pack v14 #4 Classic Morph (<=130B, +2ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "OLD v14 #4 Morph ★",
			},
			expectMinL: 20.0, expectMaxL: 36.0, expectMaxAllMs: 10, expectMaxMedMs: 210, expectMaxLrgMs: 2,
			protect130: true,
		},
	}

	servers := []struct {
		label     string
		downMod   int
		downLimit int
	}{
		{"Fast 40/s", 3, 2},
		{"Slow 30/s", 2, 1},
	}

	const totalPkts = 240 // 4.0 seconds @ 60 pps (3s walking + 1s scoped-in gunfight)
	for _, srv := range servers {
		for _, ps := range presets {
			var tsMu sync.Mutex
			sendTimes := make([]time.Time, totalPkts)
			var medDelayPeakUs, largeDelayPeakUs int64
			var maxSeqSeen = -1
			var lastMedSeq = -1
			var streamOooSwaps, medOooSwaps int
			var sub84Sent, sub84Pass, medSent, medPass, largeSent, largePass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) >= 32 {
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						if seq >= 0 && seq < totalPkts {
							tsMu.Lock()
							sentAt := sendTimes[seq]
							if !sentAt.IsZero() {
								dUs := time.Since(sentAt).Microseconds()
								if seq < maxSeqSeen {
									streamOooSwaps++
								} else {
									maxSeqSeen = seq
								}
								if len(pkt) >= 85 && len(pkt) <= 130 {
									if dUs > medDelayPeakUs {
										medDelayPeakUs = dUs
									}
									if lastMedSeq >= 0 && seq < lastMedSeq {
										medOooSwaps++
									}
									lastMedSeq = seq
								} else if len(pkt) > 130 && dUs > largeDelayPeakUs {
									largeDelayPeakUs = dUs
								}
							}
							tsMu.Unlock()
						}
					}
					if len(pkt) <= 84 {
						sub84Pass.Add(1)
					} else if len(pkt) <= 130 {
						medPass.Add(1)
					} else {
						largePass.Add(1)
					}
				},
				func([]byte) {},
				nil,
			)
			ctrl.ApplyConfig(ps.cfg)

			var avgDelaySum, avgDelaySamples, peakDelayMax int
			for i := 0; i < totalPkts; i++ {
				if ps.cfg.MorphMode && (i == 80 || i == 160) {
					ctrl.mu.Lock()
					prevStall := ctrl.cfg.BufferStall || ctrl.cfg.SplitHoldMinBytes > 0
					prevRev := ctrl.cfg.FlushReverse
					prevTail := ctrl.cfg.FlushTailDelayMs
					prevEpoch := ctrl.pulseEpoch
					ctrl.morphPhase = (ctrl.morphPhase + 1) % 3
					ctrl.cfg = morphPhaseConfig(ctrl.baseCfg, ctrl.morphPhase)
					ctrl.startPulseLoopLocked(ctrl.timerGen, 0)
					ctrl.mu.Unlock()
					if prevStall {
						ctrl.Upload.FlushHeldEpoch(0, prevRev, prevTail, prevEpoch)
					}
				}
				cfg, pulse, epoch := ctrl.GetConfigAndPulseEpoch()
				pkt := makeTaggedPkt(i)
				if len(pkt) <= 84 {
					sub84Sent.Add(1)
				} else if len(pkt) <= 130 {
					medSent.Add(1)
				} else {
					largeSent.Add(1)
				}
				tsMu.Lock()
				sendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulse, epoch)
				if i%srv.downMod < srv.downLimit {
					ctrl.Download.SubmitWithEpoch(pktDown, cfg, pulse, epoch)
				}
				if i > 0 && i%30 == 0 {
					s := ctrl.SnapshotStats(true)
					avgDelaySum += s.AddedDelayAvgMs
					avgDelaySamples++
					if s.AddedDelayPeakMs > peakDelayMax {
						peakDelayMax = s.AddedDelayPeakMs
					}
				}
				time.Sleep(16666 * time.Microsecond)
			}
			time.Sleep(240 * time.Millisecond)
			st := ctrl.SnapshotStats(true)
			ctrl.Stop()

			avgDelay := st.AddedDelayAvgMs
			if avgDelaySamples > 0 {
				avgDelay = (avgDelaySum + avgDelaySamples/2) / avgDelaySamples
			}
			if st.AddedDelayPeakMs > peakDelayMax {
				peakDelayMax = st.AddedDelayPeakMs
			}
			tsMu.Lock()
			medPeakMs := int((medDelayPeakUs + 500) / 1000)
			largePeakMs := int((largeDelayPeakUs + 500) / 1000)
			swaps := medOooSwaps
			allSwaps := streamOooSwaps
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			sub84LossPct := 0.0
			if sub84Sent.Load() > 0 {
				sub84LossPct = float64(sub84Sent.Load()-sub84Pass.Load()) * 100.0 / float64(sub84Sent.Load())
			}
			t.Logf("[SIM PACK v23 %s] %-58s | TotL=%.1f%% | <85B_L=%.1f%% | 85-130B=%d/%d(pk+%dms,shootOOO=%d,allOOO=%d) | >130B=%d/%d(pk+%dms) | All=+%dms(pk+%dms)",
				srv.label, ps.rank, lossPct, sub84LossPct,
				medPass.Load(), medSent.Load(), medPeakMs, swaps, allSwaps,
				largePass.Load(), largeSent.Load(), largePeakMs,
				avgDelay, peakDelayMax)

			if lossPct < ps.expectMinL || lossPct > ps.expectMaxL {
				t.Errorf("[%s] %s: total loss %.1f%% outside [%.1f%%, %.1f%%]", srv.label, ps.rank, lossPct, ps.expectMinL, ps.expectMaxL)
			}
			if avgDelay > ps.expectMaxAllMs {
				t.Errorf("[%s] %s: overall avg +%dms > +%dms", srv.label, ps.rank, avgDelay, ps.expectMaxAllMs)
			}
			if medPeakMs > ps.expectMaxMedMs {
				t.Errorf("[%s] %s: 85-130B peak +%dms > +%dms", srv.label, ps.rank, medPeakMs, ps.expectMaxMedMs)
			}
			if ps.expectShootOoo && (swaps == 0 || allSwaps < 10) {
				t.Errorf("[%s] %s: expected real scoped-in shootOOO > 0 & allOOO >= 10, got shootOOO=%d allOOO=%d!", srv.label, ps.rank, swaps, allSwaps)
			}
			if ps.protect85 && medPass.Load() != medSent.Load() {
				t.Errorf("[%s] %s: 85-130B bullet packet dropped! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load())
			}
			if ps.protect130 && largePass.Load() != largeSent.Load() {
				t.Errorf("[%s] %s: >130B reload packet dropped! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load())
			}
			if largePeakMs > ps.expectMaxLrgMs {
				t.Errorf("[%s] %s: >130B peak +%dms > +%dms (RELOAD JAIL VIOLATION!)", srv.label, ps.rank, largePeakMs, ps.expectMaxLrgMs)
			}
			if st.ServerScalePct != 100 {
				t.Errorf("[%s] %s: expected FIXED Scale=100%%, got %d%%", srv.label, ps.rank, st.ServerScalePct)
			}
		}
	}
}

func TestWireTruthSensorsAndPingEchoPrivacySafe(t *testing.T) {
	// 1. ALL-UDP 115ms blackout hole MUST register OutUpMaxHoleMs >= 95ms!
	ctrlAll := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrlAll.Stop()
	ctrlAll.ApplyConfig(Config{
		Enabled:       true,
		Blackout:      true,
		UdpOnly:       true,
		Direction:     "upload",
		PreserveOrder: false,
		PulseOnMs:     115,
		PulseOffMs:    115,
		PresetId:      "test_all_hole",
		PresetName:    "Test ALL Hole",
	})
	pkt45 := makeFakeIPv4Packet(17, 50000, 10687, 17) // 45B
	pkt95 := makeFakeIPv4Packet(17, 50000, 10687, 67) // 95B
	for i := 0; i < 42; i++ { // ~700ms @ 60pps -> covers >=2 full 115ms ON/OFF cycles
		cfg, pulse, ep := ctrlAll.GetConfigAndPulseEpoch()
		if i%2 == 0 {
			ctrlAll.Upload.SubmitWithEpoch(pkt45, cfg, pulse, ep)
		} else {
			ctrlAll.Upload.SubmitWithEpoch(pkt95, cfg, pulse, ep)
		}
		time.Sleep(16666 * time.Microsecond)
	}
	stAll := ctrlAll.SnapshotStats(true)
	t.Logf("[WIRE-TRUTH ALL-UDP 115/115] OutU=%d/%d(max=%d)ms Clump=%.1f/s 5s=%q",
		stAll.OutUpGapP50Ms, stAll.OutUpGapP95Ms, stAll.OutUpMaxHoleMs, stAll.OutUpClumpPerSec, stAll.Recent5sFight)
	if stAll.OutUpMaxHoleMs < 95 {
		t.Fatalf("expected ALL-UDP 115ms blackout to produce OutUpMaxHoleMs >= 95ms, got %dms", stAll.OutUpMaxHoleMs)
	}
	if !strings.Contains(stAll.Recent5sFight, "dn") || !strings.Contains(stAll.Recent5sFight, "%)") || !strings.Contains(stAll.Recent5sFight, "c") {
		t.Fatalf("expected Recent5sFight to preserve dn/%%) and include clump cN, got %q", stAll.Recent5sFight)
	}

	// 2. <85B-only 115ms drop while 95B packets pass every ~33ms -> true wire hole MUST shrink to < 65ms!
	ctrlSplit := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrlSplit.Stop()
	ctrlSplit.ApplyConfig(Config{
		Enabled:        true,
		Blackout:       true,
		UdpOnly:        true,
		MinPacketBytes: 42,
		MaxPacketBytes: 84,
		Direction:      "upload",
		PreserveOrder:  false,
		PulseOnMs:      115,
		PulseOffMs:     115,
		PresetId:       "test_sub85_hole",
		PresetName:     "Test <85B Hole",
	})
	for i := 0; i < 42; i++ { // ~700ms @ 60pps, alternating 45B and 95B (95B every ~33ms!)
		cfg, pulse, ep := ctrlSplit.GetConfigAndPulseEpoch()
		if i%2 == 0 {
			ctrlSplit.Upload.SubmitWithEpoch(pkt45, cfg, pulse, ep)
		} else {
			ctrlSplit.Upload.SubmitWithEpoch(pkt95, cfg, pulse, ep)
		}
		time.Sleep(16666 * time.Microsecond)
	}
	stSplit := ctrlSplit.SnapshotStats(true)
	t.Logf("[WIRE-TRUTH <85B-ONLY 115/115] OutU=%d/%d(max=%d)ms", stSplit.OutUpGapP50Ms, stSplit.OutUpGapP95Ms, stSplit.OutUpMaxHoleMs)
	if stSplit.OutUpMaxHoleMs <= 0 || stSplit.OutUpMaxHoleMs >= 65 {
		t.Fatalf("expected <85B-only drop with 95B every 33ms to honestly shrink OutUpMaxHoleMs to (0, 65)ms, got %dms", stSplit.OutUpMaxHoleMs)
	}

	// 3. BufferStall holding 4+ packets and flushing at once -> OutUpClumpPerSec > 0!
	ctrlClump := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrlClump.Stop()
	ctrlClump.ApplyConfig(Config{
		Enabled:        true,
		BufferStall:    true,
		UdpOnly:        true,
		MaxPacketBytes: 130,
		Direction:      "upload",
		PreserveOrder:  true,
		PulseOnMs:      90,
		PulseOffMs:     70,
		PresetId:       "test_clump",
		PresetName:     "Test Clump",
	})
	for i := 0; i < 36; i++ { // ~600ms @ 60pps -> multiple 5-packet flush bursts
		cfg, pulse, ep := ctrlClump.GetConfigAndPulseEpoch()
		ctrlClump.Upload.SubmitWithEpoch(pkt45, cfg, pulse, ep)
		time.Sleep(16666 * time.Microsecond)
	}
	time.Sleep(60 * time.Millisecond)
	stClump := ctrlClump.SnapshotStats(true)
	t.Logf("[WIRE-TRUTH CLUMP] OutU=%d/%d(max=%d)ms Clump=%.1f/s 5s=%q",
		stClump.OutUpGapP50Ms, stClump.OutUpGapP95Ms, stClump.OutUpMaxHoleMs, stClump.OutUpClumpPerSec, stClump.Recent5sFight)
	if stClump.OutUpClumpPerSec <= 0.0 {
		t.Fatalf("expected BufferStall burst flush to report OutUpClumpPerSec > 0, got %.1f/s", stClump.OutUpClumpPerSec)
	}

	// 4. Ping-Echo Sensor (#6) + 10s Download Byte X-Ray (#5) + ZERO IP/port/payload leakage!
	ctrlEcho := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrlEcho.Stop()
	ctrlEcho.ApplyConfig(Config{
		Enabled:    false,
		UdpOnly:    true,
		Direction:  "both",
		PresetId:   "normal",
		PresetName: "Normal",
	})
	dn75 := makeFakeIPv4Packet(17, 10687, 50000, 47)  // 75B Down ping probe
	up75 := makeFakeIPv4Packet(17, 50000, 10687, 47)  // 75B Up ping echo (3ms later)
	dn260 := makeFakeIPv4Packet(17, 10687, 50000, 232) // 260B Down world snapshot
	for i := 0; i < 12; i++ {
		cfg, pulse, ep := ctrlEcho.GetConfigAndPulseEpoch()
		ctrlEcho.Download.SubmitWithEpoch(dn75, cfg, pulse, ep)
		time.Sleep(3 * time.Millisecond)
		ctrlEcho.Upload.SubmitWithEpoch(up75, cfg, pulse, ep)
		time.Sleep(25 * time.Millisecond)
		// Unrelated 45B upload 25ms later must NOT be counted as an echo!
		ctrlEcho.Upload.SubmitWithEpoch(pkt45, cfg, pulse, ep)
		ctrlEcho.Download.SubmitWithEpoch(dn260, cfg, pulse, ep)
		time.Sleep(15 * time.Millisecond)
	}
	stEcho := ctrlEcho.SnapshotStats(true)
	t.Logf("[WIRE-TRUTH ECHO] TopEchoBytes=%q TopDownBytes10s=%q", stEcho.TopEchoBytes, stEcho.TopDownBytes10s)
	if !strings.Contains(stEcho.TopEchoBytes, "75B:") {
		t.Fatalf("expected TopEchoBytes to spot 75B ping echo, got %q", stEcho.TopEchoBytes)
	}
	if strings.Contains(stEcho.TopEchoBytes, "45B:") {
		t.Fatalf("expected TopEchoBytes to ignore unrelated 45B packets 25ms later, got %q", stEcho.TopEchoBytes)
	}
	if !strings.Contains(stEcho.TopDownBytes10s, "75B:") || !strings.Contains(stEcho.TopDownBytes10s, "256+B:") {
		t.Fatalf("expected TopDownBytes10s to report 75B and 256+B, got %q", stEcho.TopDownBytes10s)
	}
	for _, s := range []string{stEcho.TopEchoBytes, stEcho.TopDownBytes10s, stAll.Recent5sFight} {
		if strings.Contains(s, "10687") || strings.Contains(s, "50000") || strings.Contains(s, "198.51.100") || strings.Contains(s, "10.0.0") {
			t.Fatalf("privacy violation: IP/port leaked in sensor string %q", s)
		}
	}
}

func TestV1311SensorAuditFixesAndEngineWeapons(t *testing.T) {
	// 1. Part 1 Fix #1: Post-shaper Download pingEchoTracker tap works even when Download is delayed 30ms (>8ms!).
	var dnDelivered atomic.Int64
	dnEmitCh := make(chan struct{}, 16)
	ctrlEcho := NewImpairmentController(
		func([]byte) {},
		func(pkt []byte) {
			if len(pkt) == 75 {
				dnDelivered.Add(1)
				select {
				case dnEmitCh <- struct{}{}:
				default:
				}
			}
		},
		nil,
	)
	defer ctrlEcho.Stop()
	ctrlEcho.ApplyConfig(Config{
		Enabled:            true,
		UdpOnly:            true,
		Direction:          "both",
		AsymmetricMode:     true,
		DownMinPacketBytes: 60,
		DownMaxPacketBytes: 90,
		DownLatencyMs:      30, // >8ms! Old pre-shaper tap would miss the echo!
		DownJitterMs:       0,
		PreserveOrder:      true,
		PresetId:           "test_post_shaper_echo",
		PresetName:         "Test Post-Shaper Echo",
	})
	dn75 := makeFakeIPv4Packet(17, 10687, 50000, 47) // 75B
	up75 := makeFakeIPv4Packet(17, 50000, 10687, 47) // 75B
	for i := 0; i < 6; i++ {
		cfg, pulse, ep := ctrlEcho.GetConfigAndPulseEpoch()
		ctrlEcho.Download.SubmitWithEpoch(dn75, cfg, pulse, ep)
		select {
		case <-dnEmitCh:
		case <-time.After(250 * time.Millisecond):
			t.Fatalf("timed out waiting for delayed 75B Download packet #%d", i)
		}
		time.Sleep(2 * time.Millisecond) // Game echoes 2ms AFTER post-shaper Download delivery!
		ctrlEcho.Upload.SubmitWithEpoch(up75, cfg, pulse, ep)
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(460 * time.Millisecond)
	stEcho := ctrlEcho.SnapshotStats(true)
	if !strings.Contains(stEcho.TopEchoBytes, "75B:") {
		t.Fatalf("expected post-shaper Download echo tap to detect 75B even with 30ms Download delay, got %q", stEcho.TopEchoBytes)
	}

	// 2. Part 1 Fix #2: Preset switch MUST reset Wire-Output window diagnostics immediately!
	ctrlReset := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
	defer ctrlReset.Stop()
	ctrlReset.ApplyConfig(Config{
		Enabled: true, BufferStall: true, UdpOnly: true, MaxPacketBytes: 130,
		Direction: "upload", PreserveOrder: true, PulseOnMs: 90, PulseOffMs: 70,
		PresetId: "preset_a", PresetName: "Preset A",
	})
	pkt45 := makeFakeIPv4Packet(17, 50000, 10687, 17)
	for i := 0; i < 30; i++ {
		cfg, pulse, ep := ctrlReset.GetConfigAndPulseEpoch()
		ctrlReset.Upload.SubmitWithEpoch(pkt45, cfg, pulse, ep)
		time.Sleep(16666 * time.Microsecond)
	}
	stBefore := ctrlReset.SnapshotStats(true)
	if stBefore.OutUpMaxHoleMs == 0 {
		t.Fatalf("expected non-zero OutUpMaxHoleMs before preset switch, got 0")
	}
	ctrlReset.ApplyConfig(Config{
		Enabled: false, UdpOnly: true, Direction: "upload", PreserveOrder: true,
		PresetId: "normal", PresetName: "Normal",
	})
	stAfter := ctrlReset.SnapshotStats(true)
	if stAfter.OutUpGapP50Ms != 0 || stAfter.OutUpGapP95Ms != 0 || stAfter.OutUpMaxHoleMs != 0 || stAfter.OutUpClumpPerSec != 0 || stAfter.TopDownBytes10s != "" {
		t.Fatalf("expected ResetWireOutDiag on preset switch to zero wire-out stats, got p50=%d p95=%d max=%d clump=%.1f dn10s=%q",
			stAfter.OutUpGapP50Ms, stAfter.OutUpGapP95Ms, stAfter.OutUpMaxHoleMs, stAfter.OutUpClumpPerSec, stAfter.TopDownBytes10s)
	}

	// 3. Part 2A: Buffer-Trap Hybrid & Clump start on Phase 1 Ambush, alternate Bait <-> Ambush, and flush IN-ORDER!
	for _, style := range []string{"buffer_trap_hybrid", "buffer_trap_clump"} {
		c := NewImpairmentController(func([]byte) {}, func([]byte) {}, nil)
		c.ApplyConfig(Config{
			Enabled: true, Blackout: style == "buffer_trap_hybrid", BufferStall: style == "buffer_trap_clump",
			SplitHoldMinBytes: 85, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
			BypassMinBytes: 73, BypassMaxBytes: 77, Direction: "upload", PreserveOrder: true,
			MorphMode: true, MorphStyle: style, PresetId: "test_" + style, PresetName: style,
		})
		c.mu.RLock()
		initPhase := c.morphPhase
		initCfg := c.cfg
		gen := c.timerGen
		c.mu.RUnlock()
		if initPhase != 1 {
			c.Stop()
			t.Fatalf("%s expected initial morphPhase=1 (Ambush), got %d", style, initPhase)
		}
		if initCfg.FlushReverse || !initCfg.PreserveOrder || initCfg.FlushTailDelayMs != 0 {
			c.Stop()
			t.Fatalf("%s expected strict IN-ORDER FlushReverse=false PreserveOrder=true Tail=0", style)
		}
		// Ambush -> Bait (0) -> Ambush (1 or 2) -> Bait (0)
		c.rotateMorphPhase(gen)
		c.mu.RLock()
		pBait := c.morphPhase
		baitDur := c.nextMorphDurLocked()
		c.mu.RUnlock()
		if pBait != 0 {
			c.Stop()
			t.Fatalf("%s expected rotate from Ambush to Bait (0), got %d", style, pBait)
		}
		if baitDur < 1600*time.Millisecond || baitDur > 2200*time.Millisecond {
			c.Stop()
			t.Fatalf("%s expected Bait duration in [1600..2200ms], got %v", style, baitDur)
		}
		c.rotateMorphPhase(gen)
		c.mu.RLock()
		pAmbush := c.morphPhase
		ambushDur := c.nextMorphDurLocked()
		c.mu.RUnlock()
		if pAmbush != 1 && pAmbush != 2 {
			c.Stop()
			t.Fatalf("%s expected rotate from Bait to Ambush (1 or 2), got %d", style, pAmbush)
		}
		if ambushDur < 3800*time.Millisecond || ambushDur > 5000*time.Millisecond {
			c.Stop()
			t.Fatalf("%s expected Ambush duration in [3800..5000ms], got %v", style, ambushDur)
		}
		c.Stop()
	}

	// 4. Part 2A: Verify In-Order Split-Burst emits Bullet #1 FIRST (oldest-to-newest, ZERO reversal!).
	var orderMu sync.Mutex
	var emittedSeqs []uint32
	ctrlOrd := NewImpairmentController(
		func(pkt []byte) {
			if len(pkt) >= 32 && len(pkt) >= 85 && len(pkt) <= 130 {
				orderMu.Lock()
				emittedSeqs = append(emittedSeqs, binary.BigEndian.Uint32(pkt[28:32]))
				orderMu.Unlock()
			}
		},
		func([]byte) {},
		nil,
	)
	defer ctrlOrd.Stop()
	ctrlOrd.ApplyConfig(Config{
		Enabled: true, Blackout: true, FlushReverse: false, FlushTailDelayMs: 0,
		SplitHoldMinBytes: 85, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
		BypassMinBytes: 73, BypassMaxBytes: 77, Direction: "upload", PreserveOrder: true,
		PulseOnMs: 92, PulseOffMs: 96, PresetId: "test_inorder_split", PresetName: "Test InOrder Split",
	})
	for seq := uint32(1); seq <= 5; seq++ {
		p := makeFakeIPv4Packet(17, 50000, 10687, 67) // 95B bullet packet
		binary.BigEndian.PutUint32(p[28:32], seq)
		cfg, pulse, ep := ctrlOrd.GetConfigAndPulseEpoch()
		ctrlOrd.Upload.SubmitWithEpoch(p, cfg, pulse, ep)
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(130 * time.Millisecond)
	orderMu.Lock()
	defer orderMu.Unlock()
	if len(emittedSeqs) != 5 {
		t.Fatalf("expected all 5 held 95B bullets delivered (0%% bullet drop), got %v", emittedSeqs)
	}
	for i := 0; i < 5; i++ {
		if emittedSeqs[i] != uint32(i+1) {
			t.Fatalf("expected strict Bullet #1-first order [1 2 3 4 5], got %v", emittedSeqs)
		}
	}
}

func TestSimulatePackV24AllTenPresetsReal60Pps(t *testing.T) {
	// Comment #92-#95 exact live byte mix:
	//   - Upload: 45-46B walking, 57B fight, 75B ping echo, 81-84B mid, 85-112B ADS bursts, 260B reloads
	//   - Download: 36B tiny server ACKs + 260B world snapshots + periodic 75B ping probes
	makeTaggedUpPkt := func(i int) []byte {
		inFight := i >= 150 // 2.5s normal mix + 1.5s scoped-in ADS gunfight burst
		r := (i*37 + 11) % 100
		var sz int
		if !inFight {
			switch {
			case r < 48:
				sz = 45
			case r < 58:
				sz = 46
			case r < 62:
				sz = 75 // Ping echo
			case r < 74:
				sz = 81 + (i % 3)
			case r < 92:
				sz = 93 + (i % 3)
			default:
				sz = 260 // Reload/reliable burst
			}
		} else {
			switch {
			case r < 34:
				sz = 45
			case r < 44:
				sz = 46
			case r < 48:
				sz = 57
			case r < 52:
				sz = 75 // Ping echo
			case r < 93:
				if r < 56 {
					sz = 83 + (i % 2)
				} else {
					sz = 85 + ((i * 7) % 28) // 85..112B ADS burst
				}
			default:
				sz = 260 // Reload
			}
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, sz-28)
		binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
		return pkt
	}

	type presetSpec struct {
		slot             int
		rank             string
		cfg              Config
		isNewV24         bool
		expectZeroLoss   bool
		expectDownAckShp bool
	}

	// Exact 1-to-1 Pack v24 10-preset lineup matching SimPresets.BUILT_IN & handoff/pack_v24_ai_profiles.json!
	presets := []presetSpec{
		{
			slot: 1,
			rank: "#1 OLD WINNER: Pack v14 #4 Classic Morph (<=130B, +2ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "OLD v14 #4 Morph ★",
			},
		},
		{
			slot: 2,
			rank: "#2 OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
		},
		{
			slot: 3,
			rank: "#3 OLD WINNER: Exact Pack v8 #7 (75/165 ALL, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
		},
		{
			slot: 4,
			rank: "#4 OLD WINNER: Pack v18 #7 Split Morph (<=130B, 34ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
		},
		{
			slot: 5, isNewV24: true, expectZeroLoss: true,
			rank: "#5 NEW: 0%-Loss Double-Beat Clump 62/36/68/74",
			cfg: Config{
				Enabled: true, BufferStall: true, StallKeepLatest: 0, FlushReverse: false, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 62, DoubleTapGapMs: 36, DoubleTapOn2Ms: 68, PulseOffMs: 74, PulseJitterMs: 12,
				PresetId: "new_inorder_dtap_clump", PresetName: "0%-Loss DBeat 62/68",
			},
		},
		{
			slot: 6, isNewV24: true, expectZeroLoss: true,
			rank: "#6 NEW: 0%-Loss Velocity Snap-Wave 125ms/52ms",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				WavePeriodMs: 125, WavePeakMs: 52, WaveShape: "sawtooth", MaxAddedDelayMs: 54,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false,
				PresetId: "new_snap_wave_0loss", PresetName: "0%-Loss SnapWave 52",
			},
		},
		{
			slot: 7, isNewV24: true, expectZeroLoss: true, expectDownAckShp: true,
			rank: "#7 NEW: BiDir Clump + Download 32-55B ACK Jitter ★",
			cfg: Config{
				Enabled: true, BufferStall: true, StallKeepLatest: 0, FlushReverse: false, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "both", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 74, PulseOffMs: 58, PulseJitterMs: 12,
				AsymmetricMode: true, DownMinPacketBytes: 32, DownMaxPacketBytes: 55,
				DownLatencyMs: 24, DownJitterMs: 20, DownLossPercent: 0.0, MaxAddedDelayMs: 64,
				PresetId: "jiggle_clump", PresetName: "BiDir Clump+ACK ★",
			},
		},
		{
			slot: 8, isNewV24: true,
			rank: "#8 NEW: In-Order Split-Burst 92/96 ★ (Shot #1 First)",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false, FlushReverse: false, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, SplitOooDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 92, PulseOffMs: 96, PulseJitterMs: 18,
				PresetId: "fast_micro_hitch", PresetName: "In-Order Split 92/96 ★",
			},
		},
		{
			slot: 9, isNewV24: true, expectZeroLoss: true,
			rank: "#9 NEW: 0%-Loss Buffer-Trap Staccato Clump ★",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: true, FlushReverse: false, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				MorphMode: true, MorphStyle: "buffer_trap_clump",
				PresetId: "strong_ooo_0loss", PresetName: "0%-Loss Buffer-Trap ★",
			},
		},
		{
			slot: 10, isNewV24: true,
			rank: "#10 NEW: Buffer-Trap Hybrid Split-Clump ★",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false, FlushReverse: false, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, SplitOooDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				MorphMode: true, MorphStyle: "buffer_trap_hybrid",
				PresetId: "all_traffic_195", PresetName: "Buffer-Trap Hybrid ★",
			},
		},
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Fast 37Hz (27ms)", 27.0},
		{"Slow 24Hz (41ms)", 41.0},
	}

	const totalPkts = 240 // 4.0 seconds @ 60 pps
	for _, srv := range servers {
		type presetOut struct {
			logLine string
			errs    []string
		}
		outs := make([]presetOut, len(presets))
		var wg sync.WaitGroup

		for idx, spec := range presets {
			wg.Add(1)
			go func(pIdx int, ps presetSpec) {
				defer wg.Done()
				var tsMu sync.Mutex
				upSendTimes := make([]time.Time, totalPkts)
				dnAckSendTimes := make([]time.Time, 0, totalPkts)
				dnSnapSendTimes := make([]time.Time, 0, totalPkts)

				var pingSumUs, pingCnt int64
				var medDelaySumUs, medDelayPeakUs, largeDelayPeakUs int64
				var dnAckSumUs, dnAckCnt, dnSnapSumUs, dnSnapCnt int64
				var medSent, medPass, largeSent, largePass, pingSent, pingPass atomic.Int64

				ctrl := NewImpairmentController(
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						if seq >= 0 && seq < totalPkts && !upSendTimes[seq].IsZero() {
							dUs := time.Since(upSendTimes[seq]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							switch {
							case len(pkt) == 75:
								pingSumUs += dUs
								pingCnt++
							case len(pkt) >= 85 && len(pkt) <= 130:
								medDelaySumUs += dUs
								if dUs > medDelayPeakUs {
									medDelayPeakUs = dUs
								}
							case len(pkt) > 130:
								if dUs > largeDelayPeakUs {
									largeDelayPeakUs = dUs
								}
							}
						}
						tsMu.Unlock()
						switch {
						case len(pkt) == 75:
							pingPass.Add(1)
						case len(pkt) >= 85 && len(pkt) <= 130:
							medPass.Add(1)
						case len(pkt) > 130:
							largePass.Add(1)
						}
					},
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						id := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						if len(pkt) <= 55 && id >= 0 && id < len(dnAckSendTimes) {
							dUs := time.Since(dnAckSendTimes[id]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							dnAckSumUs += dUs
							dnAckCnt++
						} else if len(pkt) >= 200 && id >= 0 && id < len(dnSnapSendTimes) {
							dUs := time.Since(dnSnapSendTimes[id]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							dnSnapSumUs += dUs
							dnSnapCnt++
						}
						tsMu.Unlock()
					},
					nil,
				)
				ctrl.ApplyConfig(ps.cfg)

				nextDnMs := srv.tickMs
				ticker := time.NewTicker(16666667 * time.Nanosecond)
				for i := 0; i < totalPkts; i++ {
					if i > 0 {
						<-ticker.C
					}
					if ps.cfg.MorphMode && (i == 80 || i == 160) {
						ctrl.mu.RLock()
						gen := ctrl.timerGen
						ctrl.mu.RUnlock()
						ctrl.rotateMorphPhase(gen)
					}
					cfg, pulse, ep := ctrl.GetConfigAndPulseEpoch()
					pkt := makeTaggedUpPkt(i)
					switch {
					case len(pkt) == 75:
						pingSent.Add(1)
					case len(pkt) >= 85 && len(pkt) <= 130:
						medSent.Add(1)
					case len(pkt) > 130:
						largeSent.Add(1)
					}
					tsMu.Lock()
					upSendTimes[i] = time.Now()
					tsMu.Unlock()
					ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulse, ep)

					clockMs := float64(i) * (1000.0 / 60.0)
					for clockMs >= nextDnMs {
						nextDnMs += srv.tickMs
						ackPkt := makeFakeIPv4Packet(17, 10687, 50000, 8)    // 36B Download ACK
						snapPkt := makeFakeIPv4Packet(17, 10687, 50000, 232) // 260B Download world snapshot
						tsMu.Lock()
						ackId := len(dnAckSendTimes)
						dnAckSendTimes = append(dnAckSendTimes, time.Now())
						snapId := len(dnSnapSendTimes)
						dnSnapSendTimes = append(dnSnapSendTimes, time.Now())
						tsMu.Unlock()
						binary.BigEndian.PutUint32(ackPkt[28:32], uint32(ackId))
						binary.BigEndian.PutUint32(snapPkt[28:32], uint32(snapId))
						ctrl.Download.SubmitWithEpoch(ackPkt, cfg, pulse, ep)
						ctrl.Download.SubmitWithEpoch(snapPkt, cfg, pulse, ep)
					}
					if i > 0 && i%40 == 0 {
						_ = ctrl.SnapshotStats(true)
					}
				}
				ticker.Stop()
				time.Sleep(240 * time.Millisecond)
				st := ctrl.SnapshotStats(true)
				ctrl.Stop()

				tsMu.Lock()
				pingAvgMs := 0.0
				if pingCnt > 0 {
					pingAvgMs = float64(pingSumUs) / float64(pingCnt) / 1000.0
				}
				medAvgMs := 0.0
				if medPass.Load() > 0 {
					medAvgMs = float64(medDelaySumUs) / float64(medPass.Load()) / 1000.0
				}
				medPeakMs := float64(medDelayPeakUs) / 1000.0
				largePeakMs := float64(largeDelayPeakUs) / 1000.0
				dnAckAvgMs := 0.0
				if dnAckCnt > 0 {
					dnAckAvgMs = float64(dnAckSumUs) / float64(dnAckCnt) / 1000.0
				}
				dnSnapAvgMs := 0.0
				if dnSnapCnt > 0 {
					dnSnapAvgMs = float64(dnSnapSumUs) / float64(dnSnapCnt) / 1000.0
				}
				tsMu.Unlock()

				lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
				var errs []string
				if st.ServerScalePct != 100 {
					errs = append(errs, fmt.Sprintf("[%s] %s: expected ServerScalePct==100, got %d", srv.label, ps.rank, st.ServerScalePct))
				}
				if largePeakMs > 2.0 {
					errs = append(errs, fmt.Sprintf("[%s] %s: >130B reload peak %.2fms > 2.0ms (RELOAD JAIL VIOLATION!)", srv.label, ps.rank, largePeakMs))
				}
				if ps.isNewV24 {
					if pingAvgMs > 1.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: 75B ping-echo avg %.2fms > 1.0ms", srv.label, ps.rank, pingAvgMs))
					}
					if pingPass.Load() != pingSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 75B ping-echo dropped %d/%d", srv.label, ps.rank, pingPass.Load(), pingSent.Load()))
					}
					if medPass.Load() != medSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-130B bullet dropped! passed %d/%d", srv.label, ps.rank, medPass.Load(), medSent.Load()))
					}
					if largePass.Load() != largeSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: >130B reload dropped! passed %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load()))
					}
				}
				if ps.expectZeroLoss && lossPct > 0.1 {
					errs = append(errs, fmt.Sprintf("[%s] %s: expected 0.0%% loss, got %.1f%%", srv.label, ps.rank, lossPct))
				}
				if ps.expectDownAckShp {
					if dnSnapAvgMs > 1.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Download 260B snapshot avg %.2fms > 1.0ms", srv.label, ps.rank, dnSnapAvgMs))
					}
					if dnAckAvgMs < 12.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Download 36B ACK avg %.2fms < 12.0ms", srv.label, ps.rank, dnAckAvgMs))
					}
				}

				outs[pIdx] = presetOut{
					logLine: fmt.Sprintf("[SIM PACK v24 %s] %-56s | TotL=%4.1f%% | 85-130B=%2d/%2d(avg+%.1fms,pk+%.1fms) | >130B=%2d/%2d(pk+%.2fms) | Ping75=+%.2fms | Dn36=+%.1fms Dn260=+%.2fms | OutHole=%3dms Clump=%4.1f/s | Scale=%d%%",
						srv.label, ps.rank, lossPct,
						medPass.Load(), medSent.Load(), medAvgMs, medPeakMs,
						largePass.Load(), largeSent.Load(), largePeakMs,
						pingAvgMs, dnAckAvgMs, dnSnapAvgMs,
						st.OutUpMaxHoleMs, st.OutUpClumpPerSec, st.ServerScalePct),
					errs: errs,
				}
			}(idx, spec)
		}
		wg.Wait()
		for _, out := range outs {
			t.Log(out.logLine)
			for _, e := range out.errs {
				t.Error(e)
			}
		}
	}
}

func TestSimulatePackV25AllTenPresetsReal60Pps(t *testing.T) {
	// Exact Comment #105-#109 live byte distribution:
	//   - Quiet (first 3.0s = 180 pkts): 45B(49%), 46B(9%), 50B(2%), 76-84B(16%), 91-96B(18%), 260B(6%) -> 0% 107-112B!
	//   - Fight (next 3.0s = 180 pkts):  45B(43%), 46B(6%), 57B(3%), 76-84B(11%), 91-96B(15%), 108-112B(14% actual gunfire!), 260B(8% reloads!)
	makeTaggedUpPkt := func(i int) []byte {
		inFight := i >= 180
		r := (i*37 + 13) % 100
		var sz int
		if !inFight {
			switch {
			case r < 49:
				sz = 45
			case r < 58:
				sz = 46
			case r < 60:
				sz = 50
			case r < 65:
				sz = 76 + (i % 2) // 76-77B aiming/turning (was mistakenly bypassed in Pack v24!)
			case r < 76:
				sz = 80 + (i % 5) // 80-84B dual-move
			case r < 94:
				sz = 92 + (i % 5) // 92-96B camera/strafe
			default:
				sz = 260 // >130B reliable/action
			}
		} else {
			switch {
			case r < 43:
				sz = 45
			case r < 49:
				sz = 46
			case r < 52:
				sz = 57
			case r < 57:
				sz = 76 + (i % 2) // 76-77B aiming/turning surge
			case r < 63:
				sz = 81 + (i % 4) // 81-84B strafe
			case r < 78:
				sz = 92 + (i % 5) // 92-96B ADS strafe
			case r < 92:
				sz = 108 + (i % 5) // 108-112B ACTUAL GUNFIRE / HIT-REG (Fight-only!)
			default:
				sz = 260 // >130B Reload / big combat RPC
			}
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, sz-28)
		binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
		return pkt
	}

	type presetSpec struct {
		slot            int
		rank            string
		cfg             Config
		isRefFail       bool
		isNewV25        bool
		expectShotFree  bool // 108-112B gunfire 100% delivered at +0ms!
		minOutP95Ms     int
	}

	presets := []presetSpec{
		{
			slot: 0, isRefFail: true,
			rank: "REF FAIL: Pack v24 #10 Buffer-Trap Hybrid (73-77B leak)",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false, FlushReverse: false, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, SplitOooDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				MorphMode: true, MorphStyle: "buffer_trap_hybrid",
				PresetId: "ref_v24_10", PresetName: "Ref v24 #10 Fail",
			},
		},
		{
			slot: 1,
			rank: "#1 OLD WINNER: Pack v14 #4 Classic Morph (<=130B, +2ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "OLD v14 #4 Morph ★",
			},
		},
		{
			slot: 2,
			rank: "#2 OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
		},
		{
			slot: 3,
			rank: "#3 OLD WINNER: Exact Pack v8 #7 (75/165 ALL, +0ms)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
		},
		{
			slot: 4,
			rank: "#4 OLD WINNER: Pack v18 #7 Split Morph (<=130B, 34ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
		},
		{
			slot: 5, isNewV25: true, expectShotFree: true, minOutP95Ms: 64,
			rank: "#5 NEW: Pure +0ms Shot-Free 132ms Peek-Starve (<=102B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 102,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: false,
				PulseOnMs: 132, PulseOffMs: 235, PulseJitterMs: 26,
				PresetId: "new_shotfree_pure0_102", PresetName: "Shot-Free 132 Peek ★",
			},
		},
		{
			slot: 6, isNewV25: true, minOutP95Ms: 80,
			rank: "#6 NEW: Pure +0ms Heavy 1.30x 3-Phase Starve Morph (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: false,
				MorphMode: true, MorphStyle: "pure0ms_max", MorphOnScalePct: 130, MorphOffScalePct: 132, MorphMinSec: 5, MorphMaxSec: 8,
				PresetId: "new_heavy_starve_morph", PresetName: "Pure0 1.30x Starve ★",
			},
		},
		{
			slot: 7, isNewV25: true, minOutP95Ms: 80,
			rank: "#7 NEW: Pure +0ms 128ms Starve + Choppy Gap ★ (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: false,
				PulseOnMs: 128, PulseOffMs: 295, PulseJitterMs: 22,
				LayerPulseOnBase: true, LossPercent: 3.5, BurstCorrelation: 40.0,
				PresetId: "jiggle_clump", PresetName: "Pure0 128 Starve+Gap★",
			},
		},
		{
			slot: 8, isNewV25: true, minOutP95Ms: 85,
			rank: "#8 NEW: ADS-Destroy 1.24x Morph + 103-130B 34ms Rev ★",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 103, SplitFirstFast: false, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphOnScalePct: 124, MorphOffScalePct: 148, MorphMinSec: 5, MorphMaxSec: 8,
				PresetId: "fast_micro_hitch", PresetName: "ADS-Destroy Morph34 ★",
			},
		},
		{
			slot: 9, isNewV25: true, minOutP95Ms: 65,
			rank: "#9 NEW: ADS-Destroy 1-2 Double-Starve 114/36/122 ★ (103B+)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: false, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 103, SplitFirstFast: false, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: false,
				PulseOnMs: 114, DoubleTapGapMs: 36, DoubleTapOn2Ms: 122, PulseOffMs: 365, PulseJitterMs: 18,
				PresetId: "strong_ooo_0loss", PresetName: "ADS-Destroy DStarve ★",
			},
		},
		{
			slot: 10, isNewV25: true, minOutP95Ms: 75,
			rank: "#10 NEW: ADS-Destroy 134ms Starve + 103-130B Shot1 ★",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: false, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 103, SplitFirstFast: false, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: false,
				PulseOnMs: 134, PulseOffMs: 252, PulseJitterMs: 24,
				LayerPulseOnBase: true, LossPercent: 4.0, BurstCorrelation: 40.0,
				PresetId: "all_traffic_195", PresetName: "ADS-Destroy 134 MAX ★",
			},
		},
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Fast 37Hz (27ms)", 27.0},
		{"Slow 24Hz (41ms)", 41.0},
	}

	const totalPkts = 360 // 6.0 seconds @ 60 pps (3.0s Quiet + 3.0s Fight)
	for _, srv := range servers {
		type presetOut struct {
			logLine string
			errs    []string
		}
		outs := make([]presetOut, len(presets))
		var wg sync.WaitGroup

		for idx, spec := range presets {
			wg.Add(1)
			go func(pIdx int, ps presetSpec) {
				defer wg.Done()
				var tsMu sync.Mutex
				upSendTimes := make([]time.Time, totalPkts)
				var lastOutAt time.Time
				var starve115Count int64
				var shotSumUs, shotPeakUs, largePeakUs int64
				var shotSent, shotPass, largeSent, largePass atomic.Int64

				ctrl := NewImpairmentController(
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						now := time.Now()
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						if !lastOutAt.IsZero() && now.Sub(lastOutAt) >= 115*time.Millisecond {
							starve115Count++
						}
						lastOutAt = now
						if seq >= 0 && seq < totalPkts && !upSendTimes[seq].IsZero() {
							dUs := now.Sub(upSendTimes[seq]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							switch {
							case len(pkt) >= 108 && len(pkt) <= 130:
								shotSumUs += dUs
								if dUs > shotPeakUs {
									shotPeakUs = dUs
								}
							case len(pkt) > 130:
								if dUs > largePeakUs {
									largePeakUs = dUs
								}
							}
						}
						tsMu.Unlock()
						switch {
						case len(pkt) >= 108 && len(pkt) <= 130:
							shotPass.Add(1)
						case len(pkt) > 130:
							largePass.Add(1)
						}
					},
					func(pkt []byte) {},
					nil,
				)
				ctrl.ApplyConfig(ps.cfg)

				var nextSrvMs float64 = srv.tickMs
				ticker := time.NewTicker(16666667 * time.Nanosecond)
				for i := 0; i < totalPkts; i++ {
					if i > 0 {
						<-ticker.C
					}
					if ps.cfg.MorphMode && (i == 120 || i == 240) {
						ctrl.mu.RLock()
						gen := ctrl.timerGen
						ctrl.mu.RUnlock()
						ctrl.rotateMorphPhase(gen)
					}
					cfg, pulse, ep := ctrl.GetConfigAndPulseEpoch()
					upPkt := makeTaggedUpPkt(i)
					switch {
					case len(upPkt) >= 108 && len(upPkt) <= 130:
						shotSent.Add(1)
					case len(upPkt) > 130:
						largeSent.Add(1)
					}
					tsMu.Lock()
					upSendTimes[i] = time.Now()
					tsMu.Unlock()
					ctrl.Upload.SubmitWithEpoch(upPkt, cfg, pulse, ep)

					clockMs := float64(i) * (1000.0 / 60.0)
					for clockMs >= nextSrvMs {
						dnSz := 36
						if int(nextSrvMs/srv.tickMs)%4 == 0 {
							dnSz = 260
						}
						dnPkt := makeFakeIPv4Packet(17, 10687, 50000, dnSz-28)
						ctrl.Download.SubmitWithEpoch(dnPkt, cfg, pulse, ep)
						nextSrvMs += srv.tickMs
					}
				}
				ticker.Stop()
				time.Sleep(240 * time.Millisecond)

				st := ctrl.SnapshotStats(true)
				ctrl.Stop()
				tsMu.Lock()
				shotAvgMs := 0.0
				if sp := shotPass.Load(); sp > 0 {
					shotAvgMs = float64(shotSumUs) / float64(sp) / 1000.0
				}
				shotPkMs := float64(shotPeakUs) / 1000.0
				largePkMs := float64(largePeakUs) / 1000.0
				starvePerSec := float64(starve115Count) / 6.0
				tsMu.Unlock()

				lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
				var errs []string
				if st.ServerScalePct != 100 {
					errs = append(errs, fmt.Sprintf("[%s] %s: expected ServerScalePct==100, got %d", srv.label, ps.rank, st.ServerScalePct))
				}
				if largePkMs > 5.0 {
					errs = append(errs, fmt.Sprintf("[%s] %s: >130B reload peak %.2fms > 5.0ms (RELOAD JAIL!)", srv.label, ps.rank, largePkMs))
				}
				if ps.isNewV25 {
					if largePass.Load() != largeSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: >130B reload dropped %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load()))
					}
					if lossPct > 35.8 {
						errs = append(errs, fmt.Sprintf("[%s] %s: total loss %.1f%% exceeds 35.8%% safety ceiling", srv.label, ps.rank, lossPct))
					}
					if st.OutUpMaxHoleMs < 125 {
						errs = append(errs, fmt.Sprintf("[%s] %s: OutU max hole %dms < 125ms", srv.label, ps.rank, st.OutUpMaxHoleMs))
					}
					if starvePerSec < 0.7 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Starve>=115ms %.1f/s < 0.7/s", srv.label, ps.rank, starvePerSec))
					}
					if ps.cfg.SplitHoldMinBytes == 103 && shotPass.Load() != shotSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 108-112B gunfire dropped %d/%d!", srv.label, ps.rank, shotPass.Load(), shotSent.Load()))
					}
				}
				if ps.expectShotFree {
					if shotPass.Load() != shotSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 108-112B gunfire dropped %d/%d!", srv.label, ps.rank, shotPass.Load(), shotSent.Load()))
					}
					if shotPkMs > 2.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: 108-112B gunfire peak %.2fms > 2.0ms!", srv.label, ps.rank, shotPkMs))
					}
				}

				outs[pIdx] = presetOut{
					logLine: fmt.Sprintf("[SIM PACK v25 %s] %-54s | TotL=%4.1f%% | OutU=%2d/%3d(max%3d)ms | Starve>=115ms=%3.1f/s | Shot108-112B=%2d/%2d(avg+%.1fms,pk+%.1fms) | >130B=%2d/%2d(pk+%.2fms)",
						srv.label, ps.rank, lossPct,
						st.OutUpGapP50Ms, st.OutUpGapP95Ms, st.OutUpMaxHoleMs,
						starvePerSec,
						shotPass.Load(), shotSent.Load(), shotAvgMs, shotPkMs,
						largePass.Load(), largeSent.Load(), largePkMs),
					errs: errs,
				}
			}(idx, spec)
		}
		wg.Wait()
		for _, out := range outs {
			t.Log(out.logLine)
			for _, e := range out.errs {
				t.Error(e)
			}
		}
	}
}

func TestSimulatePackV26AllTenPresetsReal60Pps(t *testing.T) {
	// Real 60 pps (~38 Kbps) Quiet + Fight traffic mix across Fast (37Hz/27ms) & Slow (24Hz/41ms) servers.
	makeTaggedUpPkt := func(i int) []byte {
		inFight := i >= 180
		r := (i*37 + 13) % 100
		var sz int
		if !inFight {
			switch {
			case r < 49:
				sz = 45
			case r < 58:
				sz = 46
			case r < 60:
				sz = 50
			case r < 65:
				sz = 76 + (i % 2)
			case r < 76:
				sz = 80 + (i % 5)
			case r < 94:
				sz = 92 + (i % 5)
			default:
				sz = 260
			}
		} else {
			switch {
			case r < 43:
				sz = 45
			case r < 49:
				sz = 46
			case r < 52:
				sz = 57
			case r < 57:
				sz = 76 + (i % 2)
			case r < 63:
				sz = 81 + (i % 4)
			case r < 78:
				sz = 92 + (i % 5)
			case r < 92:
				sz = 108 + (i % 5)
			default:
				sz = 260
			}
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, sz-28)
		binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
		return pkt
	}

	type presetSpec struct {
		slot int
		rank string
		cfg  Config
	}

	presets := []presetSpec{
		{
			slot: 1,
			rank: "#1 OLD: v14 #4 Classic Morph (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "OLD v14 #4 Morph ★",
			},
		},
		{
			slot: 2,
			rank: "#2 OLD: v15 #6 Locked 1.22x (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
		},
		{
			slot: 3,
			rank: "#3 OLD: v8 #7 Exact 75/165 ALL",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
		},
		{
			slot: 4,
			rank: "#4 OLD: v18 #7 Split Morph (<=130B, 34ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
		},
		{
			slot: 5,
			rank: "#5 NEW: 22K Congestion Pipe (<=130B, 0-Timer)",
			cfg: Config{
				Enabled: true, UdpOnly: true, Direction: "upload",
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				UpBandwidthKbps: 22, QueueBacklogMs: 110, PreserveOrder: true,
				ServerAdaptive: false,
				PresetId: "new_congestion_pipe_22k", PresetName: "Congestion Pipe 22K",
			},
		},
		{
			slot: 6,
			rank: "#6 NEW: 0%-Loss RevClump 88/122 (48ms, <=130B)",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: true, StallKeepLatest: 0,
				FlushReverse: true, FlushTailDelayMs: 48, PreserveOrder: false,
				UdpOnly: true, Direction: "upload",
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				PulseOnMs: 88, PulseOffMs: 122, PulseJitterMs: 16, SymmetricOnJitter: false,
				ServerAdaptive: false, MorphMode: false,
				PresetId: "new_zero_loss_rev_clump", PresetName: "0%-Loss RevClump 88/122",
			},
		},
		{
			slot: 7,
			rank: "#7 NEW: A/B InOrder 92/130 (85B+ FIFO, <=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false,
				SplitHoldMinBytes: 85, SplitFirstFast: false, FlushReverse: false, FlushTailDelayMs: 0,
				PreserveOrder: true, UdpOnly: true, Direction: "upload",
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				PulseOnMs: 92, PulseOffMs: 130, PulseJitterMs: 18, SymmetricOnJitter: false,
				ServerAdaptive: false, MorphMode: false,
				PresetId: "jiggle_clump", PresetName: "AB InOrder 92/130",
			},
		},
		{
			slot: 8,
			rank: "#8 NEW: BiDir #4-Style 92/130 + AllDown (6% + 38ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true,
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "both", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 92, PulseOffMs: 130, PulseJitterMs: 18, SymmetricOnJitter: false,
				MorphMode: false,
				AsymmetricMode: true, DownMinPacketBytes: 0, DownMaxPacketBytes: 0,
				DownLatencyMs: 0, DownJitterMs: 38, DownLossPercent: 6.0, DownBurstCorr: 45.0,
				PresetId: "fast_micro_hitch", PresetName: "BiDir Split + AllDown",
			},
		},
		{
			slot: 9,
			rank: "#9 NEW: #4 Split Morph + 58ms 2-Tick Tail",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 58,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true,
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "strong_ooo_0loss", PresetName: "v18 #7 + 58ms Tail",
			},
		},
		{
			slot: 10,
			rank: "#10 NEW: #4 Tight-Gap 0.82x Split Morph",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true,
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphOnScalePct: 100, MorphOffScalePct: 82,
				MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "all_traffic_195", PresetName: "v18 #7 Tight 0.82x",
			},
		},
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Fast 37Hz (27ms)", 27.0},
		{"Slow 24Hz (41ms)", 41.0},
	}

	const totalPkts = 360 // 6.0 seconds @ 60 pps (3.0s Quiet + 3.0s Fight)
	for _, srv := range servers {
		type presetOut struct {
			logLine string
			errs    []string
		}
		outs := make([]presetOut, len(presets))
		var wg sync.WaitGroup

		for idx, spec := range presets {
			wg.Add(1)
			go func(pIdx int, ps presetSpec) {
				defer wg.Done()
				var tsMu sync.Mutex
				upSendTimes := make([]time.Time, totalPkts)
				dnSendTimes := make([]time.Time, 0, 256)
				var upSumUs, upPeakUs, largePeakUs, dnSumUs int64
				var maxShapedSeq int = -1
				var shapedOooCount int
				var upPass, splitSent, splitPass, largeSent, largePass, dnSent, dnPass atomic.Int64

				ctrl := NewImpairmentController(
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						now := time.Now()
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						if len(pkt) <= 130 {
							if seq < maxShapedSeq {
								shapedOooCount++
							} else {
								maxShapedSeq = seq
							}
						}
						if seq >= 0 && seq < totalPkts && !upSendTimes[seq].IsZero() {
							dUs := now.Sub(upSendTimes[seq]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							upSumUs += dUs
							if dUs > upPeakUs {
								upPeakUs = dUs
							}
							if len(pkt) > 130 && dUs > largePeakUs {
								largePeakUs = dUs
							}
						}
						tsMu.Unlock()
						upPass.Add(1)
						switch {
						case len(pkt) >= 85 && len(pkt) <= 130:
							splitPass.Add(1)
						case len(pkt) > 130:
							largePass.Add(1)
						}
					},
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						now := time.Now()
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						if seq >= 0 && seq < len(dnSendTimes) && !dnSendTimes[seq].IsZero() {
							dUs := now.Sub(dnSendTimes[seq]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							dnSumUs += dUs
						}
						tsMu.Unlock()
						dnPass.Add(1)
					},
					nil,
				)
				ctrl.ApplyConfig(ps.cfg)

				var nextSrvMs float64 = srv.tickMs
				ticker := time.NewTicker(16666667 * time.Nanosecond)
				for i := 0; i < totalPkts; i++ {
					if i > 0 {
						<-ticker.C
					}
					if ps.cfg.MorphMode && (i == 120 || i == 240) {
						ctrl.mu.RLock()
						gen := ctrl.timerGen
						ctrl.mu.RUnlock()
						ctrl.rotateMorphPhase(gen)
					}
					cfg, pulse, ep := ctrl.GetConfigAndPulseEpoch()
					upPkt := makeTaggedUpPkt(i)
					switch {
					case len(upPkt) >= 85 && len(upPkt) <= 130:
						splitSent.Add(1)
					case len(upPkt) > 130:
						largeSent.Add(1)
					}
					tsMu.Lock()
					upSendTimes[i] = time.Now()
					tsMu.Unlock()
					ctrl.Upload.SubmitWithEpoch(upPkt, cfg, pulse, ep)

					clockMs := float64(i) * (1000.0 / 60.0)
					for clockMs >= nextSrvMs {
						dnSz := 36
						if int(nextSrvMs/srv.tickMs)%4 == 0 {
							dnSz = 260
						}
						dnPkt := makeFakeIPv4Packet(17, 10687, 50000, dnSz-28)
						tsMu.Lock()
						dnSeq := len(dnSendTimes)
						dnSendTimes = append(dnSendTimes, time.Now())
						tsMu.Unlock()
						binary.BigEndian.PutUint32(dnPkt[28:32], uint32(dnSeq))
						dnSent.Add(1)
						ctrl.Download.SubmitWithEpoch(dnPkt, cfg, pulse, ep)
						nextSrvMs += srv.tickMs
					}
				}
				ticker.Stop()
				time.Sleep(240 * time.Millisecond)

				st := ctrl.SnapshotStats(true)
				ctrl.Stop()
				tsMu.Lock()
				upAvgMs := 0.0
				if up := upPass.Load(); up > 0 {
					upAvgMs = float64(upSumUs) / float64(up) / 1000.0
				}
				upPkMs := float64(upPeakUs) / 1000.0
				largePkMs := float64(largePeakUs) / 1000.0
				dnAvgMs := 0.0
				if dp := dnPass.Load(); dp > 0 {
					dnAvgMs = float64(dnSumUs) / float64(dp) / 1000.0
				}
				oooCnt := shapedOooCount
				tsMu.Unlock()

				lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
				dnDropPct := 0.0
				if ds := dnSent.Load(); ds > 0 {
					dnDropPct = float64(st.PacketsDroppedDown) * 100.0 / float64(ds)
				}

				var errs []string
				if st.ServerScalePct != 100 {
					errs = append(errs, fmt.Sprintf("[%s] %s: expected ServerScalePct==100, got %d", srv.label, ps.rank, st.ServerScalePct))
				}
				if ps.cfg.MaxPacketBytes == 130 {
					if largePass.Load() != largeSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: >130B reload dropped %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load()))
					}
					if largePkMs > 5.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: >130B reload peak %.2fms > 5.0ms", srv.label, ps.rank, largePkMs))
					}
				}

				switch ps.slot {
				case 5: // Pipe
					if lossPct < 15.0 || lossPct > 33.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Pipe TotL %.1f%% outside 15..33%%", srv.label, ps.rank, lossPct))
					}
				case 6: // 0L-Rev
					if lossPct != 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected TotL==0.0%%, got %.1f%%", srv.label, ps.rank, lossPct))
					}
					if st.OutUpClumpPerSec <= 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Clump/s > 0, got %.1f", srv.label, ps.rank, st.OutUpClumpPerSec))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
				case 7: // A/B In-Order Control
					if lossPct < 20.0 || lossPct > 34.5 {
						errs = append(errs, fmt.Sprintf("[%s] %s: InOrder TotL %.1f%% outside 20..34.5%%", srv.label, ps.rank, lossPct))
					}
					if splitPass.Load() != splitSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-130B dropped %d/%d", srv.label, ps.rank, splitPass.Load(), splitSent.Load()))
					}
					if st.OutUpMaxHoleMs < 80 {
						errs = append(errs, fmt.Sprintf("[%s] %s: OutU max %dms < 80ms", srv.label, ps.rank, st.OutUpMaxHoleMs))
					}
					if oooCnt != 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected strict FIFO OOO==0, got %d", srv.label, ps.rank, oooCnt))
					}
				case 8: // BiDir #4-style
					if lossPct < 20.0 || lossPct > 34.5 {
						errs = append(errs, fmt.Sprintf("[%s] %s: BiDir Up TotL %.1f%% outside 20..34.5%%", srv.label, ps.rank, lossPct))
					}
					if splitPass.Load() != splitSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-130B dropped %d/%d", srv.label, ps.rank, splitPass.Load(), splitSent.Load()))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
					if dnDropPct <= 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected DownDrop > 0, got %.1f%%", srv.label, ps.rank, dnDropPct))
					}
					if dnAvgMs <= 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected DownAvgMs > 0, got %.1fms", srv.label, ps.rank, dnAvgMs))
					}
				case 9: // #4 58ms Tail (wider 58ms 2-tick tail spreads reversed pkts ~29ms apart, lowering <=4ms Clump/s vs 34ms tail while reversing OOO every pulse)
					if lossPct < 20.0 || lossPct > 34.5 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Rev58ms TotL %.1f%% outside 20..34.5%%", srv.label, ps.rank, lossPct))
					}
					if splitPass.Load() != splitSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-130B dropped %d/%d", srv.label, ps.rank, splitPass.Load(), splitSent.Load()))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
					if st.OutUpClumpPerSec < 1.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Clump/s %.1f < 1.0/s", srv.label, ps.rank, st.OutUpClumpPerSec))
					}
				case 10: // #4 Tight-Gap
					if lossPct < 22.0 || lossPct > 34.5 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Tight#4 TotL %.1f%% outside 22..34.5%%", srv.label, ps.rank, lossPct))
					}
					if splitPass.Load() != splitSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-130B dropped %d/%d", srv.label, ps.rank, splitPass.Load(), splitSent.Load()))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
					if st.OutUpClumpPerSec < 2.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Clump/s %.1f < 2.0/s", srv.label, ps.rank, st.OutUpClumpPerSec))
					}
				}

				outs[pIdx] = presetOut{
					logLine: fmt.Sprintf("[SIM PACK v26 %s] %-50s | TotL=%4.1f%% | UpAvg/Pk=%4.1f/%5.1fms | OutU=%2d/%3d(max%3d)ms | Clump=%4.1f/s | OOO=%3d | 85-130B=%3d/%3d | >130B=%2d/%2d(pk+%.2fms) | DownDrop=%4.1f%% DownAvg=%4.1fms",
						srv.label, ps.rank, lossPct,
						upAvgMs, upPkMs,
						st.OutUpGapP50Ms, st.OutUpGapP95Ms, st.OutUpMaxHoleMs,
						st.OutUpClumpPerSec, oooCnt,
						splitPass.Load(), splitSent.Load(),
						largePass.Load(), largeSent.Load(), largePkMs,
						dnDropPct, dnAvgMs),
					errs: errs,
				}
			}(idx, spec)
		}
		wg.Wait()
		for _, out := range outs {
			t.Log(out.logLine)
			for _, e := range out.errs {
				t.Error(e)
			}
		}
	}
}

func TestSimulatePackV27AllTenPresetsReal60Pps(t *testing.T) {
	// Real 60 pps (~38 Kbps) Quiet (3.0s) + Fight (3.0s) traffic mix across:
	//   - Fast 37Hz (27ms)
	//   - Slow 24Hz (41ms)
	//   - Ultra-Fast 60Hz (16.7ms, Srv #7 in Comment #118!)
	// Verifies >130B gun-switch/reload safety (0 drops, pk<=5ms), 256+B Download snapshot safety (0 drops, pk<=5ms),
	// CombatSurgeMode Gear 1 -> Gear 2 firing, 0%-Loss RevClump clumps/OOO, Tiny-ACK Download isolation, and Ghost Dup!
	makeTaggedUpPkt := func(i int) []byte {
		inFight := i >= 180
		r := (i*37 + 13) % 100
		var sz int
		if !inFight {
			switch {
			case r < 54:
				sz = 45
			case r < 63:
				sz = 46
			case r < 66:
				sz = 50
			case r < 72:
				sz = 76 + (i % 2)
			case r < 82:
				sz = 80 + (i % 5)
			case r < 96:
				sz = 92 + (i % 5)
			default:
				sz = 260
			}
		} else {
			// Real Comment #117-#118 gunfight surge: 85-130B ~35%, 131-255B ~14%, 256+B ~4%
			switch {
			case r < 34:
				sz = 45
			case r < 40:
				sz = 46
			case r < 46:
				sz = 76 + (i % 2)
			case r < 52:
				sz = 81 + (i % 4)
			case r < 72:
				sz = 92 + (i % 5)
			case r < 84:
				sz = 108 + (i % 5)
			case r < 96:
				sz = 152 + (i % 40) // 131-255B gun-switch/combat action packets
			default:
				sz = 260
			}
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, sz-28)
		binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
		return pkt
	}

	type presetSpec struct {
		slot int
		rank string
		cfg  Config
	}

	presets := []presetSpec{
		{
			slot: 1,
			rank: "#1 OLD: v14 #4 Classic Morph (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "OLD v14 #4 Morph ★",
			},
		},
		{
			slot: 2,
			rank: "#2 OLD: v15 #6 Locked 1.22x (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
		},
		{
			slot: 3,
			rank: "#3 OLD: v8 #7 Exact 75/165 ALL",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
		},
		{
			slot: 4,
			rank: "#4 OLD: v18 #7 Split Morph (<=130B, 34ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
		},
		{
			slot: 5,
			rank: "#5 NEW: 0%-Loss Ghost Dup 25% (+0ms, <=130B)",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: false,
				UdpOnly: true, Direction: "upload",
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				LatencyMs: 0, JitterMs: 0, LossPercent: 0.0, DupPercent: 25.0,
				PreserveOrder: false, ServerAdaptive: false, MorphMode: false,
				PresetId: "new_ghost_dup_0ms", PresetName: "0%-Loss Ghost Dup 25%",
			},
		},
		{
			slot: 6,
			rank: "#6 NEW: Clean Tiny-ACK BiDir (92/125 + 32-55B Dn)",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false,
				FlushReverse: true, FlushTailDelayMs: 34, SplitHoldMinBytes: 85, SplitFirstFast: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "both", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 92, PulseOffMs: 125, PulseJitterMs: 18, SymmetricOnJitter: false,
				MorphMode: false, AsymmetricMode: true,
				DownMinPacketBytes: 32, DownMaxPacketBytes: 55,
				DownLatencyMs: 0, DownJitterMs: 45, DownLossPercent: 14.0, DownBurstCorr: 40.0,
				PresetId: "new_tiny_ack_bidir", PresetName: "Clean Tiny-ACK BiDir",
			},
		},
		{
			slot: 7,
			rank: "#7 NEW: Combat-Ambush 0L Snap (92/95, +0ms Walk)",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: true, StallKeepLatest: 0,
				FlushReverse: true, FlushTailDelayMs: 42, PreserveOrder: false,
				UdpOnly: true, Direction: "upload",
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				PulseOnMs: 92, PulseOffMs: 95, PulseJitterMs: 14, SymmetricOnJitter: false,
				CombatSurgeMode: true, CruiseOnMs: 25, CruiseOffMs: 2400, SurgeHoldMs: 3200,
				ServerAdaptive: false, MorphMode: false,
				PresetId: "jiggle_clump", PresetName: "Combat-Ambush 0L Snap",
			},
		},
		{
			slot: 8,
			rank: "#8 NEW: Clean 0%-Loss RevClump 88/122 (Srv#7 Hit)",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: true, StallKeepLatest: 0,
				FlushReverse: true, FlushTailDelayMs: 48, PreserveOrder: false,
				UdpOnly: true, Direction: "upload",
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				PulseOnMs: 88, PulseOffMs: 122, PulseJitterMs: 16, SymmetricOnJitter: false,
				ServerAdaptive: false, MorphMode: false,
				PresetId: "fast_micro_hitch", PresetName: "Clean 0L-Rev 88/122",
			},
		},
		{
			slot: 9,
			rank: "#9 NEW: 0%-Loss Snappy RevClump 68/105 (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: true, StallKeepLatest: 0,
				FlushReverse: true, FlushTailDelayMs: 34, PreserveOrder: false,
				UdpOnly: true, Direction: "upload",
				MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				PulseOnMs: 68, PulseOffMs: 105, PulseJitterMs: 14, SymmetricOnJitter: false,
				ServerAdaptive: false, MorphMode: false,
				PresetId: "strong_ooo_0loss", PresetName: "0%-Loss Snappy 68/105",
			},
		},
		{
			slot: 10,
			rank: "#10 NEW: Combat-Ambush Heavy Split-Rev (105/100)",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false,
				FlushReverse: true, FlushTailDelayMs: 34, SplitHoldMinBytes: 85, SplitFirstFast: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 105, PulseOffMs: 100, PulseJitterMs: 16, SymmetricOnJitter: false,
				CombatSurgeMode: true, CruiseOnMs: 25, CruiseOffMs: 2400, SurgeHoldMs: 3200,
				MorphMode: false,
				PresetId: "all_traffic_195", PresetName: "Combat-Ambush Split 105",
			},
		},
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Fast 37Hz (27ms)", 27.0},
		{"Slow 24Hz (41ms)", 41.0},
		{"UltraFast 60Hz (16.7ms Srv#7)", 16.67},
	}

	const totalPkts = 360 // 6.0 seconds @ 60 pps (3.0s Quiet + 3.0s Fight)
	for _, srv := range servers {
		type presetOut struct {
			logLine string
			errs    []string
		}
		outs := make([]presetOut, len(presets))
		var wg sync.WaitGroup

		for idx, spec := range presets {
			wg.Add(1)
			go func(pIdx int, ps presetSpec) {
				defer wg.Done()
				var tsMu sync.Mutex
				upSendTimes := make([]time.Time, totalPkts)
				dnSendTimes := make([]time.Time, 0, 512)
				var upSumUs, upPeakUs, largePeakUs, dnSnapPeakUs, dnAckSumUs int64
				var maxShapedSeq int = -1
				var shapedOooCount int
				var sawGear2 bool
				var upPass, splitSent, splitPass, largeSent, largePass atomic.Int64
				var dnAckSent, dnAckPass, dnSnapSent, dnSnapPass atomic.Int64

				ctrl := NewImpairmentController(
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						now := time.Now()
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						if len(pkt) <= 130 {
							if seq < maxShapedSeq {
								shapedOooCount++
							} else {
								maxShapedSeq = seq
							}
						}
						if seq >= 0 && seq < totalPkts && !upSendTimes[seq].IsZero() {
							dUs := now.Sub(upSendTimes[seq]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							upSumUs += dUs
							if dUs > upPeakUs {
								upPeakUs = dUs
							}
							if len(pkt) > 130 && dUs > largePeakUs {
								largePeakUs = dUs
							}
						}
						tsMu.Unlock()
						upPass.Add(1)
						switch {
						case len(pkt) >= 85 && len(pkt) <= 130:
							splitPass.Add(1)
						case len(pkt) > 130:
							largePass.Add(1)
						}
					},
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						now := time.Now()
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						if seq >= 0 && seq < len(dnSendTimes) && !dnSendTimes[seq].IsZero() {
							dUs := now.Sub(dnSendTimes[seq]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							if len(pkt) >= 256 {
								if dUs > dnSnapPeakUs {
									dnSnapPeakUs = dUs
								}
							} else if len(pkt) <= 55 {
								dnAckSumUs += dUs
							}
						}
						tsMu.Unlock()
						if len(pkt) >= 256 {
							dnSnapPass.Add(1)
						} else if len(pkt) <= 55 {
							dnAckPass.Add(1)
						}
					},
					nil,
				)
				ctrl.ApplyConfig(ps.cfg)

				var nextSrvMs float64 = srv.tickMs
				ticker := time.NewTicker(16666667 * time.Nanosecond)
				for i := 0; i < totalPkts; i++ {
					if i > 0 {
						<-ticker.C
					}
					if ps.cfg.MorphMode && (i == 120 || i == 240) {
						ctrl.mu.RLock()
						gen := ctrl.timerGen
						ctrl.mu.RUnlock()
						ctrl.rotateMorphPhase(gen)
					}
					if ps.cfg.CombatSurgeMode && i >= 180 && i%6 == 0 {
						ctrl.mu.RLock()
						if ctrl.combatGear == 2 {
							sawGear2 = true
						}
						ctrl.mu.RUnlock()
					}
					cfg, pulse, ep := ctrl.GetConfigAndPulseEpoch()
					upPkt := makeTaggedUpPkt(i)
					switch {
					case len(upPkt) >= 85 && len(upPkt) <= 130:
						splitSent.Add(1)
					case len(upPkt) > 130:
						largeSent.Add(1)
					}
					tsMu.Lock()
					upSendTimes[i] = time.Now()
					tsMu.Unlock()
					ctrl.Upload.SubmitWithEpoch(upPkt, cfg, pulse, ep)

					clockMs := float64(i) * (1000.0 / 60.0)
					for clockMs >= nextSrvMs {
						tickIdx := int(nextSrvMs / srv.tickMs)
						dnSz := 44 // 32-55B tiny server ACK
						if tickIdx%4 == 0 {
							dnSz = 260 // 256+B enemy world snapshot (MUST NEVER BE DROPPED OR STUTTERED!)
						} else if tickIdx%7 == 0 {
							dnSz = 75 // 74-76B ping echo
						}
						dnPkt := makeFakeIPv4Packet(17, 10687, 50000, dnSz-28)
						tsMu.Lock()
						dnSeq := len(dnSendTimes)
						dnSendTimes = append(dnSendTimes, time.Now())
						tsMu.Unlock()
						binary.BigEndian.PutUint32(dnPkt[28:32], uint32(dnSeq))
						if dnSz >= 256 {
							dnSnapSent.Add(1)
						} else if dnSz <= 55 {
							dnAckSent.Add(1)
						}
						ctrl.Download.SubmitWithEpoch(dnPkt, cfg, pulse, ep)
						nextSrvMs += srv.tickMs
					}
				}
				ticker.Stop()
				time.Sleep(240 * time.Millisecond)

				st := ctrl.SnapshotStats(true)
				ctrl.Stop()
				tsMu.Lock()
				upAvgMs := 0.0
				if up := upPass.Load(); up > 0 {
					upAvgMs = float64(upSumUs) / float64(up) / 1000.0
				}
				upPkMs := float64(upPeakUs) / 1000.0
				largePkMs := float64(largePeakUs) / 1000.0
				dnSnapPkMs := float64(dnSnapPeakUs) / 1000.0
				dnAckAvgMs := 0.0
				if da := dnAckPass.Load(); da > 0 {
					dnAckAvgMs = float64(dnAckSumUs) / float64(da) / 1000.0
				}
				oooCnt := shapedOooCount
				tsMu.Unlock()

				lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
				dnAckDropPct := 0.0
				if ds := dnAckSent.Load(); ds > 0 {
					dnAckDropPct = float64(ds-dnAckPass.Load()) * 100.0 / float64(ds)
				}

				var errs []string
				if st.ServerScalePct != 100 {
					errs = append(errs, fmt.Sprintf("[%s] %s: expected ServerScalePct==100, got %d", srv.label, ps.rank, st.ServerScalePct))
				}
				// HARD LAW 1: ZERO >130B gun-switch/reload drops or holds on ALL <=130B presets!
				if ps.cfg.MaxPacketBytes == 130 {
					if largePass.Load() != largeSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: >130B dropped %d/%d", srv.label, ps.rank, largePass.Load(), largeSent.Load()))
					}
					if largePkMs > 5.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: >130B peak %.2fms > 5.0ms", srv.label, ps.rank, largePkMs))
					}
				}
				// HARD LAW 2: ZERO 256+B Download snapshot drops or stutter across ALL 10 presets!
				if dnSnapPass.Load() != dnSnapSent.Load() {
					errs = append(errs, fmt.Sprintf("[%s] %s: 256+B Down snapshot dropped %d/%d", srv.label, ps.rank, dnSnapPass.Load(), dnSnapSent.Load()))
				}
				if dnSnapPkMs > 5.0 {
					errs = append(errs, fmt.Sprintf("[%s] %s: 256+B Down snapshot peak %.2fms > 5.0ms", srv.label, ps.rank, dnSnapPkMs))
				}

				switch ps.slot {
				case 5: // Ghost Dup 25%
					if lossPct != 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected 0.0%% loss, got %.1f%%", srv.label, ps.rank, lossPct))
					}
					if upPass.Load() <= totalPkts {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected duplicates (upPass > %d), got %d", srv.label, ps.rank, totalPkts, upPass.Load()))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected OOO ghost duplicates > 0, got 0", srv.label, ps.rank))
					}
				case 6: // Clean Tiny-ACK BiDir
					if lossPct < 15.0 || lossPct > 34.5 {
						errs = append(errs, fmt.Sprintf("[%s] %s: Up TotL %.1f%% outside 15..34.5%%", srv.label, ps.rank, lossPct))
					}
					if splitPass.Load() != splitSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-130B dropped %d/%d", srv.label, ps.rank, splitPass.Load(), splitSent.Load()))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
					if dnAckDropPct <= 0.0 && dnAckAvgMs <= 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Tiny-ACK 32-55B Down shaping active, got drop=%.1f%% avg=%.1fms", srv.label, ps.rank, dnAckDropPct, dnAckAvgMs))
					}
				case 7: // Combat-Ambush 0L Snap
					if !sawGear2 {
						errs = append(errs, fmt.Sprintf("[%s] %s: CombatSurgeMode failed to enter Gear 2 during fight!", srv.label, ps.rank))
					}
					if lossPct > 5.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected <=5.0%% total loss (0%% fight + ~1.5%% cruise), got %.1f%%", srv.label, ps.rank, lossPct))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Gear 2 reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
				case 8: // Clean 0L-Rev 88/122
					if lossPct != 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected 0.0%% loss, got %.1f%%", srv.label, ps.rank, lossPct))
					}
					if st.OutUpClumpPerSec < 8.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Clump/s >= 8.0, got %.1f", srv.label, ps.rank, st.OutUpClumpPerSec))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
				case 9: // 0L-Snappy 68/105
					if lossPct != 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected 0.0%% loss, got %.1f%%", srv.label, ps.rank, lossPct))
					}
					if st.OutUpClumpPerSec < 8.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Clump/s >= 8.0, got %.1f", srv.label, ps.rank, st.OutUpClumpPerSec))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
				case 10: // Combat-Ambush Heavy Split-Rev 105/100
					if !sawGear2 {
						errs = append(errs, fmt.Sprintf("[%s] %s: CombatSurgeMode failed to enter Gear 2 during fight!", srv.label, ps.rank))
					}
					if lossPct < 5.0 || lossPct > 28.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected low anti-fade avg loss 5..28%% (cruise+surge), got %.1f%%", srv.label, ps.rank, lossPct))
					}
					if oooCnt == 0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Gear 2 reverse-flush OOO > 0, got 0", srv.label, ps.rank))
					}
				}

				outs[pIdx] = presetOut{
					logLine: fmt.Sprintf("[SIM PACK v27 %s] %-48s | TotL=%4.1f%% | UpAvg/Pk=%4.1f/%5.1fms | OutU=%2d/%3d(max%3d)ms | Clump=%4.1f/s | OOO=%3d | G2=%v | >130B=%2d/%2d(pk+%.1fms) | DnSnap=%2d/%2d(pk+%.1fms) | DnAckDrop=%4.1f%%(%.1fms)",
						srv.label, ps.rank, lossPct,
						upAvgMs, upPkMs,
						st.OutUpGapP50Ms, st.OutUpGapP95Ms, st.OutUpMaxHoleMs,
						st.OutUpClumpPerSec, oooCnt, sawGear2,
						largePass.Load(), largeSent.Load(), largePkMs,
						dnSnapPass.Load(), dnSnapSent.Load(), dnSnapPkMs,
						dnAckDropPct, dnAckAvgMs),
					errs: errs,
				}
			}(idx, spec)
		}
		wg.Wait()
		for _, out := range outs {
			t.Log(out.logLine)
			for _, e := range out.errs {
				t.Error(e)
			}
		}
	}
}




func TestSimulatePackV28AllTenPresetsReal60Pps(t *testing.T) {
	// Live Samsung A15 NA->EU Quiet + Heavy Gunfight traffic mix (Comments #117-#126):
	// First 3.0s (Quiet): 58% <60B, 14% 60-84B, 22% 85-130B, 4% 131-255B, 2% >=256B
	// Next  3.0s (Fight): 34% <60B, 10% 60-84B, 38% 85-130B, 14% 131-255B, 4% >=256B (reloads!)
	quietSizes := []int{
		45, 45, 46, 46, 48, 48, 49, 49, 50, 50, 51, 51, 52, 54, 56, 58, // 16/28
		66, 74, 75, 80, // 4/28
		93, 98, 106, 114, 120, 126, // 6/28
		152, // 1/28 (131-255B)
		260, // 1/28 (>=256B reload)
	}
	fightSizes := []int{
		45, 46, 48, 50, 51, 52, 54, 56, 58, // 9/25 = 36% (<60B)
		74, 75, 81, // 3/25 = 12% (60-84B)
		92, 96, 102, 108, 114, 120, 124, 128, // 8/25 = 32% (85-130B)
		148, 156, 172, 196, // 4/25 = 16% (131-255B combat/gun-switch!)
		260, // 1/25 = 4% (>=256B reload — MUST pass at +0ms on all #5..#10!)
	}
	makeTaggedUpPkt := func(seq int) []byte {
		var sz int
		if seq < 180 {
			sz = quietSizes[seq%len(quietSizes)]
		} else {
			sz = fightSizes[(seq-180)%len(fightSizes)]
		}
		p := makeFakeIPv4Packet(17, 51234, 40001, sz-28)
		binary.BigEndian.PutUint32(p[28:32], uint32(seq))
		return p
	}

	type presetSpec struct {
		slot int
		rank string
		cfg  Config
	}

	// Pack v28: Exact 1-to-1 match with handoff/pack_v28_ai_profiles.json & SimModels.kt!
	presets := []presetSpec{
		{
			slot: 1,
			rank: "#1 OLD: v14 #4 Classic Morph (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "OLD v14 #4 Morph ★",
			},
		},
		{
			slot: 2,
			rank: "#2 OLD: v15 #6 Locked 1.22x (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
		},
		{
			slot: 3,
			rank: "#3 OLD: v8 #7 Exact 75/165 ALL",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
		},
		{
			slot: 4,
			rank: "#4 OLD: v18 #7 Split Morph (<=130B, 34ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
		},
		{
			slot: 5,
			rank: "#5 NEW: 0L Deep Sprint 165/135 IN-ORDER <=255B",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: true, StallKeepLatest: 0,
				FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 0, SplitFirstFast: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 255, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false,
				PulseOnMs: 165, PulseOffMs: 135, PulseJitterMs: 20, SymmetricOnJitter: false,
				MorphMode: false, AsymmetricMode: false,
				PresetId: "new_zero_loss_deep_165", PresetName: "0L Deep Sprint 165/135",
			},
		},
		{
			slot: 6,
			rank: "#6 NEW: A/B Ctrl Deep Wall 155/145 <=130B",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false,
				FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 85, SplitFirstFast: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false,
				PulseOnMs: 155, PulseOffMs: 145, PulseJitterMs: 22, SymmetricOnJitter: false,
				MorphMode: false, AsymmetricMode: false,
				PresetId: "new_deep_wall_130_ctrl", PresetName: "Deep Wall 155 <=130B",
			},
		},
		{
			slot: 7,
			rank: "#7 NEW: Pure0 Deep Punch 105/165 <=255B",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false,
				FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 0, SplitFirstFast: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 255, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 105, PulseOffMs: 165, PulseJitterMs: 22, SymmetricOnJitter: true,
				MorphMode: false, AsymmetricMode: false,
				PresetId: "jiggle_clump", PresetName: "Pure0 Deep 105/165 <=255",
			},
		},
		{
			slot: 8,
			rank: "#8 NEW: Zero-Timer Organic 30/76 <=255B",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: false,
				FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 0, SplitFirstFast: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 255, BypassMinBytes: 0, BypassMaxBytes: 0,
				LossPercent: 30.0, BurstCorrelation: 76.0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PulseOnMs: 0, PulseOffMs: 0, PulseJitterMs: 0, SymmetricOnJitter: false,
				MorphMode: false, AsymmetricMode: false,
				PresetId: "fast_micro_hitch", PresetName: "Zero-Timer Organic 30/76",
			},
		},
		{
			slot: 9,
			rank: "#9 NEW: Snappy Wall 125/120 IN-ORDER <=255B",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false,
				FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 85, SplitFirstFast: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 255, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false,
				PulseOnMs: 125, PulseOffMs: 120, PulseJitterMs: 18, SymmetricOnJitter: false,
				MorphMode: false, AsymmetricMode: false,
				PresetId: "strong_ooo_0loss", PresetName: "Snappy Wall 125 <=255B",
			},
		},
		{
			slot: 10,
			rank: "#10 NEW: Deep Wall 155/145 IN-ORDER <=255B",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false,
				FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 85, SplitFirstFast: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 255, BypassMinBytes: 0, BypassMaxBytes: 0,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false,
				PulseOnMs: 155, PulseOffMs: 145, PulseJitterMs: 22, SymmetricOnJitter: false,
				MorphMode: false, AsymmetricMode: false,
				PresetId: "all_traffic_195", PresetName: "Deep Wall 155 <=255B",
			},
		},
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Fast 37Hz (27ms)", 27.0},
		{"Slow 24Hz (41ms)", 41.0},
		{"UltraFast 60Hz (16.7ms Srv#7)", 16.67},
	}

	const totalPkts = 360 // 6.0 seconds @ 60 pps (3.0s Quiet + 3.0s Fight)
	for _, srv := range servers {
		type presetOut struct {
			logLine string
			errs    []string
		}
		outs := make([]presetOut, len(presets))
		var wg sync.WaitGroup

		for idx, spec := range presets {
			wg.Add(1)
			go func(pIdx int, ps presetSpec) {
				defer wg.Done()
				var tsMu sync.Mutex
				upSendTimes := make([]time.Time, totalPkts)
				dnSendTimes := make([]time.Time, 0, 512)
				var upSumUs, upPeakUs, reloadPeakUs, dnSnapPeakUs int64
				var maxShapedSeq int = -1
				var shapedOooCount int
				var lastFightEmit time.Time
				var fightMaxHoleUs int64
				var upPass, split85to255Sent, split85to255Pass, reloadSent, reloadPass atomic.Int64
				var dnSnapSent, dnSnapPass atomic.Int64

				ctrl := NewImpairmentController(
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						now := time.Now()
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						maxCheckBytes := ps.cfg.MaxPacketBytes
						if maxCheckBytes == 0 {
							maxCheckBytes = 255
						}
						if len(pkt) <= maxCheckBytes {
							if seq < maxShapedSeq {
								shapedOooCount++
							} else {
								maxShapedSeq = seq
							}
						}
						// Track real gunfight silence holes (excluding >=256B reloads? Include ALL packets so reloads also count realistically!)
						if seq >= 180 {
							if !lastFightEmit.IsZero() {
								gapUs := now.Sub(lastFightEmit).Microseconds()
								if gapUs > fightMaxHoleUs {
									fightMaxHoleUs = gapUs
								}
							}
							lastFightEmit = now
						}
						if seq >= 0 && seq < totalPkts && !upSendTimes[seq].IsZero() {
							dUs := now.Sub(upSendTimes[seq]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							upSumUs += dUs
							if dUs > upPeakUs {
								upPeakUs = dUs
							}
							if len(pkt) >= 256 && dUs > reloadPeakUs {
								reloadPeakUs = dUs
							}
						}
						tsMu.Unlock()
						upPass.Add(1)
						switch {
						case len(pkt) >= 85 && len(pkt) <= 255:
							split85to255Pass.Add(1)
						case len(pkt) >= 256:
							reloadPass.Add(1)
						}
					},
					func(pkt []byte) {
						if len(pkt) < 32 {
							return
						}
						now := time.Now()
						seq := int(binary.BigEndian.Uint32(pkt[28:32]))
						tsMu.Lock()
						if seq >= 0 && seq < len(dnSendTimes) && !dnSendTimes[seq].IsZero() {
							dUs := now.Sub(dnSendTimes[seq]).Microseconds()
							if dUs < 0 {
								dUs = 0
							}
							if len(pkt) >= 256 && dUs > dnSnapPeakUs {
								dnSnapPeakUs = dUs
							}
						}
						tsMu.Unlock()
						if len(pkt) >= 256 {
							dnSnapPass.Add(1)
						}
					},
					nil,
				)
				ctrl.ApplyConfig(ps.cfg)

				var nextSrvMs float64 = srv.tickMs
				ticker := time.NewTicker(16666667 * time.Nanosecond)
				for i := 0; i < totalPkts; i++ {
					if i > 0 {
						<-ticker.C
					}
					if ps.cfg.MorphMode && (i == 120 || i == 240) {
						ctrl.mu.RLock()
						gen := ctrl.timerGen
						ctrl.mu.RUnlock()
						ctrl.rotateMorphPhase(gen)
					}
					cfg, pulse, ep := ctrl.GetConfigAndPulseEpoch()
					upPkt := makeTaggedUpPkt(i)
					switch {
					case len(upPkt) >= 85 && len(upPkt) <= 255:
						split85to255Sent.Add(1)
					case len(upPkt) >= 256:
						reloadSent.Add(1)
					}
					tsMu.Lock()
					upSendTimes[i] = time.Now()
					tsMu.Unlock()
					ctrl.Upload.SubmitWithEpoch(upPkt, cfg, pulse, ep)

					clockMs := float64(i) * (1000.0 / 60.0)
					for clockMs >= nextSrvMs {
						tickIdx := int(nextSrvMs / srv.tickMs)
						dnSz := 44
						if tickIdx%4 == 0 {
							dnSz = 260 // 256+B enemy world snapshot (MUST NEVER BE DROPPED OR STUTTERED!)
						} else if tickIdx%7 == 0 {
							dnSz = 75
						}
						dnPkt := makeFakeIPv4Packet(17, 40001, 50000, dnSz-28)
						tsMu.Lock()
						dnSeq := len(dnSendTimes)
						dnSendTimes = append(dnSendTimes, time.Now())
						tsMu.Unlock()
						binary.BigEndian.PutUint32(dnPkt[28:32], uint32(dnSeq))
						if dnSz >= 256 {
							dnSnapSent.Add(1)
						}
						ctrl.Download.SubmitWithEpoch(dnPkt, cfg, pulse, ep)
						nextSrvMs += srv.tickMs
					}
				}
				ticker.Stop()
				time.Sleep(240 * time.Millisecond)

				st := ctrl.SnapshotStats(true)
				ctrl.Stop()
				tsMu.Lock()
				upAvgMs := 0.0
				if up := upPass.Load(); up > 0 {
					upAvgMs = float64(upSumUs) / float64(up) / 1000.0
				}
				upPkMs := float64(upPeakUs) / 1000.0
				reloadPkMs := float64(reloadPeakUs) / 1000.0
				dnSnapPkMs := float64(dnSnapPeakUs) / 1000.0
				fightHoleMs := float64(fightMaxHoleUs) / 1000.0
				oooCnt := shapedOooCount
				tsMu.Unlock()

				lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)

				var errs []string
				if st.ServerScalePct != 100 {
					errs = append(errs, fmt.Sprintf("[%s] %s: expected ServerScalePct==100, got %d", srv.label, ps.rank, st.ServerScalePct))
				}
				// HARD LAW 1: ZERO >=256B reload drops or holds on ALL #5..#10 presets!
				if ps.slot >= 5 {
					if reloadPass.Load() != reloadSent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: >=256B reload dropped %d/%d", srv.label, ps.rank, reloadPass.Load(), reloadSent.Load()))
					}
					if reloadPkMs > 5.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: >=256B reload peak %.2fms > 5.0ms", srv.label, ps.rank, reloadPkMs))
					}
				}
				// HARD LAW 2: ZERO 256+B Download snapshot drops or stutter across ALL 10 presets!
				if dnSnapPass.Load() != dnSnapSent.Load() {
					errs = append(errs, fmt.Sprintf("[%s] %s: 256+B Down snapshot dropped %d/%d", srv.label, ps.rank, dnSnapPass.Load(), dnSnapSent.Load()))
				}
				if dnSnapPkMs > 5.0 {
					errs = append(errs, fmt.Sprintf("[%s] %s: 256+B Down snapshot peak %.2fms > 5.0ms", srv.label, ps.rank, dnSnapPkMs))
				}

				switch ps.slot {
				case 5: // 0L Deep Sprint 165/135 IN-ORDER <=255B
					if lossPct != 0.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected 0.0%% loss, got %.1f%%", srv.label, ps.rank, lossPct))
					}
					// FlushReverse produces 60-140 OOO on 165ms batches; <=12 allows a single -race pulse-end goroutine overlap (1 packet ahead of a 9-pkt flush).
					if oooCnt > 12 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected IN-ORDER flush (OOO <= 12), got %d", srv.label, ps.rank, oooCnt))
					}
					if st.OutUpMaxHoleMs < 135 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected OutU max hole >= 135ms, got %dms", srv.label, ps.rank, st.OutUpMaxHoleMs))
					}
					if st.OutUpClumpPerSec < 8.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Clump/s >= 8.0, got %.1f", srv.label, ps.rank, st.OutUpClumpPerSec))
					}
				case 6: // A/B Ctrl Deep Wall 155/145 <=130B
					if split85to255Pass.Load() != split85to255Sent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-255B dropped %d/%d", srv.label, ps.rank, split85to255Pass.Load(), split85to255Sent.Load()))
					}
					if oooCnt > 12 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected IN-ORDER flush (OOO <= 12), got %d", srv.label, ps.rank, oooCnt))
					}
				case 7: // Pure0 Deep Punch 105/165 <=255B
					if upAvgMs > 2.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected +0ms avg delay (<=2.0ms), got %.2fms", srv.label, ps.rank, upAvgMs))
					}
					if lossPct < 24.0 || lossPct > 48.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Pure0 loss 24..48%%, got %.1f%%", srv.label, ps.rank, lossPct))
					}
					if st.OutUpMaxHoleMs < 95 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected OutU max hole >= 95ms, got %dms", srv.label, ps.rank, st.OutUpMaxHoleMs))
					}
				case 8: // Zero-Timer Organic 30/76 <=255B
					if upAvgMs > 2.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected +0ms avg delay (<=2.0ms), got %.2fms", srv.label, ps.rank, upAvgMs))
					}
					if lossPct < 12.0 || lossPct > 50.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected Organic loss 12..50%%, got %.1f%%", srv.label, ps.rank, lossPct))
					}
					if st.OutUpMaxHoleMs < 80 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected organic burst hole >= 80ms, got %dms", srv.label, ps.rank, st.OutUpMaxHoleMs))
					}
				case 9: // Snappy Wall 125/120 IN-ORDER <=255B
					if split85to255Pass.Load() != split85to255Sent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-255B bullet/combat packet dropped %d/%d", srv.label, ps.rank, split85to255Pass.Load(), split85to255Sent.Load()))
					}
					if oooCnt > 12 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected IN-ORDER flush (OOO <= 12), got %d", srv.label, ps.rank, oooCnt))
					}
					if st.OutUpMaxHoleMs < 110 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected OutU max hole >= 110ms, got %dms", srv.label, ps.rank, st.OutUpMaxHoleMs))
					}
					if lossPct > 36.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: TotL %.1f%% > 36.0%%", srv.label, ps.rank, lossPct))
					}
				case 10: // Deep Wall 155/145 IN-ORDER <=255B
					if split85to255Pass.Load() != split85to255Sent.Load() {
						errs = append(errs, fmt.Sprintf("[%s] %s: 85-255B bullet/combat packet dropped %d/%d", srv.label, ps.rank, split85to255Pass.Load(), split85to255Sent.Load()))
					}
					if oooCnt > 12 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected IN-ORDER flush (OOO <= 12), got %d", srv.label, ps.rank, oooCnt))
					}
					if st.OutUpMaxHoleMs < 135 {
						errs = append(errs, fmt.Sprintf("[%s] %s: expected OutU max hole >= 135ms, got %dms", srv.label, ps.rank, st.OutUpMaxHoleMs))
					}
					if lossPct > 36.0 {
						errs = append(errs, fmt.Sprintf("[%s] %s: TotL %.1f%% > 36.0%%", srv.label, ps.rank, lossPct))
					}
				}

				outs[pIdx] = presetOut{
					logLine: fmt.Sprintf("[SIM PACK v28 %s] %-44s | TotL=%4.1f%% | UpAvg/Pk=%4.1f/%5.1fms | OutU=%2d/%3d(max%3d)ms | FgtMax=%5.1fms | Clump=%4.1f/s | OOO=%3d | 85-255B=%3d/%3d | >=256B=%2d/%2d(pk+%.1fms) | DnSnap=%2d/%2d(pk+%.1fms)",
						srv.label, ps.rank, lossPct,
						upAvgMs, upPkMs,
						st.OutUpGapP50Ms, st.OutUpGapP95Ms, st.OutUpMaxHoleMs,
						fightHoleMs, st.OutUpClumpPerSec, oooCnt,
						split85to255Pass.Load(), split85to255Sent.Load(),
						reloadPass.Load(), reloadSent.Load(), reloadPkMs,
						dnSnapPass.Load(), dnSnapSent.Load(), dnSnapPkMs),
					errs: errs,
				}
			}(idx, spec)
		}
		wg.Wait()
		for _, out := range outs {
			t.Log(out.logLine)
			for _, e := range out.errs {
				t.Error(e)
			}
		}
	}
}

func TestSimulatePackV29Slot10Real60Pps(t *testing.T) {
	// Live Samsung A15 NA->EU Heavy Gunfight traffic WITH 13% 256+B packets (Comments #129-#130)!
	// Proves Pack v29 Slot #10 (Deep Angle-Break 235/445 +/-50ms ALL UDP, +0ms, Zero Hold) delivers:
	// - True >=195ms pure +0ms silence holes EVEN with 13% 256+B gunfight packets (ZERO 256+B leak!)
	// - Strict +0ms added upload ping (UpAvg <= 1.5ms, OOO == 0)
	// - Safe ~31-39% total upload loss (safely under 40% reload-break cliff!)
	// - ZERO Download snapshot drops or stutter across 20Hz / 24Hz / 37Hz / 60Hz servers!
	fightSizes := []int{
		45, 46, 48, 50, 52, 54, 56, 58, // 8/24 = 33% (<60B)
		74, 75, 81, // 3/24 = 12.5% (60-84B)
		92, 96, 104, 110, 116, 122, // 6/24 = 25% (85-130B)
		148, 164, 188, 212, // 4/24 = 16.7% (131-255B)
		260, 268, 280, // 3/24 = 12.5% (256+B gunfight bunches — leaked in Pack v28 #7/#9/#6!)
	}
	makeTaggedUpPkt := func(seq int) []byte {
		sz := fightSizes[seq%len(fightSizes)]
		p := makeFakeIPv4Packet(17, 51234, 40001, sz-28)
		binary.BigEndian.PutUint32(p[28:32], uint32(seq))
		return p
	}

	cfg := Config{
		Enabled: true, Blackout: true, BufferStall: false,
		FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 0, SplitFirstFast: false,
		UdpOnly: true, MinPacketBytes: 0, MaxPacketBytes: 0, BypassMinBytes: 0, BypassMaxBytes: 0,
		Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
		PulseOnMs: 235, PulseOffMs: 445, PulseJitterMs: 50, SymmetricOnJitter: false,
		MorphMode: false, AsymmetricMode: false,
		PresetId: "all_traffic_195", PresetName: "Angle-Break 235/445 ALL ★",
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Slow 20Hz (50ms Srv#1)", 50.0},
		{"Slow 24Hz (41ms Srv#3)", 41.0},
		{"Fast 37Hz (27ms)", 27.0},
		{"UltraFast 60Hz (16.7ms)", 16.67},
	}

	const totalPkts = 360 // 6.0s @ 60 pps (~9 full deep angle-break cycles!)
	var wg sync.WaitGroup
	type srvOut struct {
		logLine string
		errs    []string
	}
	outs := make([]srvOut, len(servers))

	for idx, srv := range servers {
		wg.Add(1)
		go func(sIdx int, s struct {
			label  string
			tickMs float64
		}) {
			defer wg.Done()
			var tsMu sync.Mutex
			upSendTimes := make([]time.Time, totalPkts)
			dnSendTimes := make([]time.Time, 0, 512)
			var upSumUs, upPeakUs, dnSnapPeakUs int64
			var lastEmit time.Time
			var maxHoleUs int64
			var holesOver190 int
			var upPass, dnSnapSent, dnSnapPass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) < 32 {
						return
					}
					now := time.Now()
					seq := int(binary.BigEndian.Uint32(pkt[28:32]))
					tsMu.Lock()
					if !lastEmit.IsZero() {
						gapUs := now.Sub(lastEmit).Microseconds()
						if gapUs > maxHoleUs {
							maxHoleUs = gapUs
						}
						if gapUs >= 190_000 {
							holesOver190++
						}
					}
					lastEmit = now
					if seq >= 0 && seq < totalPkts && !upSendTimes[seq].IsZero() {
						dUs := now.Sub(upSendTimes[seq]).Microseconds()
						if dUs < 0 {
							dUs = 0
						}
						upSumUs += dUs
						if dUs > upPeakUs {
							upPeakUs = dUs
						}
					}
					tsMu.Unlock()
					upPass.Add(1)
				},
				func(pkt []byte) {
					if len(pkt) < 32 {
						return
					}
					now := time.Now()
					seq := int(binary.BigEndian.Uint32(pkt[28:32]))
					tsMu.Lock()
					if seq >= 0 && seq < len(dnSendTimes) && !dnSendTimes[seq].IsZero() {
						dUs := now.Sub(dnSendTimes[seq]).Microseconds()
						if dUs < 0 {
							dUs = 0
						}
						if len(pkt) >= 256 && dUs > dnSnapPeakUs {
							dnSnapPeakUs = dUs
						}
					}
					tsMu.Unlock()
					if len(pkt) >= 256 {
						dnSnapPass.Add(1)
					}
				},
				nil,
			)
			ctrl.ApplyConfig(cfg)

			var nextSrvMs float64 = s.tickMs
			ticker := time.NewTicker(16666667 * time.Nanosecond)
			for i := 0; i < totalPkts; i++ {
				if i > 0 {
					<-ticker.C
				}
				c, pulse, ep := ctrl.GetConfigAndPulseEpoch()
				upPkt := makeTaggedUpPkt(i)
				tsMu.Lock()
				upSendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.SubmitWithEpoch(upPkt, c, pulse, ep)

				clockMs := float64(i) * (1000.0 / 60.0)
				for clockMs >= nextSrvMs {
					tickIdx := int(nextSrvMs / s.tickMs)
					dnSz := 44
					if tickIdx%4 == 0 {
						dnSz = 260
					}
					dnPkt := makeFakeIPv4Packet(17, 40001, 50000, dnSz-28)
					tsMu.Lock()
					dnSeq := len(dnSendTimes)
					dnSendTimes = append(dnSendTimes, time.Now())
					tsMu.Unlock()
					binary.BigEndian.PutUint32(dnPkt[28:32], uint32(dnSeq))
					if dnSz >= 256 {
						dnSnapSent.Add(1)
					}
					ctrl.Download.SubmitWithEpoch(dnPkt, c, pulse, ep)
					nextSrvMs += s.tickMs
				}
			}
			ticker.Stop()
			time.Sleep(120 * time.Millisecond)

			st := ctrl.SnapshotStats(true)
			ctrl.Stop()
			tsMu.Lock()
			upAvgMs := 0.0
			if up := upPass.Load(); up > 0 {
				upAvgMs = float64(upSumUs) / float64(up) / 1000.0
			}
			upPkMs := float64(upPeakUs) / 1000.0
			dnSnapPkMs := float64(dnSnapPeakUs) / 1000.0
			maxHoleMs := float64(maxHoleUs) / 1000.0
			h190 := holesOver190
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			var errs []string
			if st.ServerScalePct != 100 {
				errs = append(errs, fmt.Sprintf("[%s] expected ServerScalePct==100, got %d", s.label, st.ServerScalePct))
			}
			if upAvgMs > 1.5 {
				errs = append(errs, fmt.Sprintf("[%s] expected +0ms ping (<=1.5ms), got %.2fms", s.label, upAvgMs))
			}
			if lossPct < 26.0 || lossPct > 42.0 {
				errs = append(errs, fmt.Sprintf("[%s] TotL %.1f%% outside expected 26..42%%", s.label, lossPct))
			}
			if maxHoleMs < 200.0 {
				errs = append(errs, fmt.Sprintf("[%s] expected true >=200ms ALL-UDP hole with 13%% 256+B traffic, got %.1fms", s.label, maxHoleMs))
			}
			if h190 < 4 {
				errs = append(errs, fmt.Sprintf("[%s] expected >=4 deep >=190ms holes in 6s, got %d", s.label, h190))
			}
			if dnSnapPass.Load() != dnSnapSent.Load() || dnSnapPkMs > 5.0 {
				errs = append(errs, fmt.Sprintf("[%s] 256+B Down snapshot hurt: %d/%d pk=%.2fms", s.label, dnSnapPass.Load(), dnSnapSent.Load(), dnSnapPkMs))
			}

			outs[sIdx] = srvOut{
				logLine: fmt.Sprintf("[SIM PACK v29 #10 %s] TotL=%4.1f%% | UpAvg/Pk=%4.2f/%4.2fms | OutU=%2d/%3d(max%3d)ms | FgtMax=%5.1fms | Holes>=190ms:%d/6s | DnSnap=%2d/%2d(pk+%.1fms)",
					s.label, lossPct, upAvgMs, upPkMs, st.OutUpGapP50Ms, st.OutUpGapP95Ms, st.OutUpMaxHoleMs, maxHoleMs, h190, dnSnapPass.Load(), dnSnapSent.Load(), dnSnapPkMs),
				errs: errs,
			}
		}(idx, srv)
	}
	wg.Wait()
	for _, o := range outs {
		t.Log(o.logLine)
		for _, e := range o.errs {
			t.Error(e)
		}
	}
}

func TestSimulatePackV30Slot10Real60Pps(t *testing.T) {
	// Live Samsung A15 NA->EU Heavy Gunfight traffic WITH 13% 256+B packets (Comments #131-#136)!
	// Proves Pack v30 Slot #10 (Tight Angle-Break 205/235 +/-30ms ALL UDP, +0ms, Zero Hold) delivers:
	// - OutU p95 >= 180ms (fixes v29 #10's 47-54ms OutU p95 caused by 445ms clean OFF gaps!)
	// - >=11 deep >=175ms holes in 6.0s (~2.3/sec), ZERO 256+B leak, ZERO upload hold (+0ms ping!)
	// - ZERO Download snapshot drops or stutter across 20Hz / 24Hz / 37Hz / 60Hz servers!
	fightSizes := []int{
		45, 46, 48, 50, 52, 54, 56, 58,
		74, 75, 81,
		92, 96, 104, 110, 116, 122,
		148, 164, 188, 212,
		260, 268, 280,
	}
	makeTaggedUpPkt := func(seq int) []byte {
		sz := fightSizes[seq%len(fightSizes)]
		p := makeFakeIPv4Packet(17, 51234, 40001, sz-28)
		binary.BigEndian.PutUint32(p[28:32], uint32(seq))
		return p
	}

	cfg := Config{
		Enabled: true, Blackout: true, BufferStall: false,
		FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 0, SplitFirstFast: false,
		UdpOnly: true, MinPacketBytes: 0, MaxPacketBytes: 0, BypassMinBytes: 0, BypassMaxBytes: 0,
		Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
		PulseOnMs: 205, PulseOffMs: 235, PulseJitterMs: 30, SymmetricOnJitter: false,
		MorphMode: false, AsymmetricMode: false,
		PresetId: "all_traffic_195", PresetName: "Tight Angle 205/235 ALL ★",
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Slow 20Hz (50ms Srv#25)", 50.0},
		{"Slow 24Hz (41ms Srv#3)", 41.0},
		{"Fast 37Hz (27ms)", 27.0},
		{"UltraFast 60Hz (16.7ms)", 16.67},
	}

	const totalPkts = 360 // 6.0s @ 60 pps
	var wg sync.WaitGroup
	type srvOut struct {
		logLine string
		errs    []string
	}
	outs := make([]srvOut, len(servers))

	for idx, srv := range servers {
		wg.Add(1)
		go func(sIdx int, s struct {
			label  string
			tickMs float64
		}) {
			defer wg.Done()
			var tsMu sync.Mutex
			upSendTimes := make([]time.Time, totalPkts)
			dnSendTimes := make([]time.Time, 0, 512)
			var upSumUs, upPeakUs, dnSnapPeakUs int64
			var lastEmit time.Time
			var maxHoleUs int64
			var holesOver175 int
			var upPass, dnSnapSent, dnSnapPass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) < 32 {
						return
					}
					now := time.Now()
					seq := int(binary.BigEndian.Uint32(pkt[28:32]))
					tsMu.Lock()
					if !lastEmit.IsZero() {
						gapUs := now.Sub(lastEmit).Microseconds()
						if gapUs > maxHoleUs {
							maxHoleUs = gapUs
						}
						if gapUs >= 175_000 {
							holesOver175++
						}
					}
					lastEmit = now
					if seq >= 0 && seq < totalPkts && !upSendTimes[seq].IsZero() {
						dUs := now.Sub(upSendTimes[seq]).Microseconds()
						if dUs < 0 {
							dUs = 0
						}
						upSumUs += dUs
						if dUs > upPeakUs {
							upPeakUs = dUs
						}
					}
					tsMu.Unlock()
					upPass.Add(1)
				},
				func(pkt []byte) {
					if len(pkt) < 32 {
						return
					}
					now := time.Now()
					seq := int(binary.BigEndian.Uint32(pkt[28:32]))
					tsMu.Lock()
					if seq >= 0 && seq < len(dnSendTimes) && !dnSendTimes[seq].IsZero() {
						dUs := now.Sub(dnSendTimes[seq]).Microseconds()
						if dUs < 0 {
							dUs = 0
						}
						if len(pkt) >= 256 && dUs > dnSnapPeakUs {
							dnSnapPeakUs = dUs
						}
					}
					tsMu.Unlock()
					if len(pkt) >= 256 {
						dnSnapPass.Add(1)
					}
				},
				nil,
			)
			ctrl.ApplyConfig(cfg)

			var nextSrvMs float64 = s.tickMs
			ticker := time.NewTicker(16666667 * time.Nanosecond)
			for i := 0; i < totalPkts; i++ {
				if i > 0 {
					<-ticker.C
				}
				c, pulse, ep := ctrl.GetConfigAndPulseEpoch()
				upPkt := makeTaggedUpPkt(i)
				tsMu.Lock()
				upSendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.SubmitWithEpoch(upPkt, c, pulse, ep)

				clockMs := float64(i) * (1000.0 / 60.0)
				for clockMs >= nextSrvMs {
					tickIdx := int(nextSrvMs / s.tickMs)
					dnSz := 44
					if tickIdx%4 == 0 {
						dnSz = 260
					}
					dnPkt := makeFakeIPv4Packet(17, 40001, 50000, dnSz-28)
					tsMu.Lock()
					dnSeq := len(dnSendTimes)
					dnSendTimes = append(dnSendTimes, time.Now())
					tsMu.Unlock()
					binary.BigEndian.PutUint32(dnPkt[28:32], uint32(dnSeq))
					if dnSz >= 256 {
						dnSnapSent.Add(1)
					}
					ctrl.Download.SubmitWithEpoch(dnPkt, c, pulse, ep)
					nextSrvMs += s.tickMs
				}
			}
			ticker.Stop()
			time.Sleep(120 * time.Millisecond)

			st := ctrl.SnapshotStats(true)
			ctrl.Stop()
			tsMu.Lock()
			upAvgMs := 0.0
			if up := upPass.Load(); up > 0 {
				upAvgMs = float64(upSumUs) / float64(up) / 1000.0
			}
			upPkMs := float64(upPeakUs) / 1000.0
			dnSnapPkMs := float64(dnSnapPeakUs) / 1000.0
			maxHoleMs := float64(maxHoleUs) / 1000.0
			h175 := holesOver175
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			var errs []string
			if st.ServerScalePct != 100 {
				errs = append(errs, fmt.Sprintf("[%s] expected ServerScalePct==100, got %d", s.label, st.ServerScalePct))
			}
			if upAvgMs > 1.5 {
				errs = append(errs, fmt.Sprintf("[%s] expected +0ms ping (<=1.5ms), got %.2fms", s.label, upAvgMs))
			}
			if lossPct < 38.0 || lossPct > 54.0 {
				errs = append(errs, fmt.Sprintf("[%s] TotL %.1f%% outside expected 38..54%%", s.label, lossPct))
			}
			if st.OutUpGapP95Ms < 175 {
				errs = append(errs, fmt.Sprintf("[%s] expected OutU p95 >= 175ms (fixing v29's 52ms p95!), got %dms", s.label, st.OutUpGapP95Ms))
			}
			if h175 < 10 {
				errs = append(errs, fmt.Sprintf("[%s] expected >=10 deep >=175ms holes in 6s, got %d", s.label, h175))
			}
			if dnSnapPass.Load() != dnSnapSent.Load() || dnSnapPkMs > 5.0 {
				errs = append(errs, fmt.Sprintf("[%s] 256+B Down snapshot hurt: %d/%d pk=%.2fms", s.label, dnSnapPass.Load(), dnSnapSent.Load(), dnSnapPkMs))
			}

			outs[sIdx] = srvOut{
				logLine: fmt.Sprintf("[SIM PACK v30 #10 %s] TotL=%4.1f%% | UpAvg/Pk=%4.2f/%4.2fms | OutU=%2d/%3d(max%3d)ms | FgtMax=%5.1fms | Holes>=175ms:%2d/6s | DnSnap=%2d/%2d(pk+%.1fms)",
					s.label, lossPct, upAvgMs, upPkMs, st.OutUpGapP50Ms, st.OutUpGapP95Ms, st.OutUpMaxHoleMs, maxHoleMs, h175, dnSnapPass.Load(), dnSnapSent.Load(), dnSnapPkMs),
				errs: errs,
			}
		}(idx, srv)
	}
	wg.Wait()
	for _, o := range outs {
		t.Log(o.logLine)
		for _, e := range o.errs {
			t.Error(e)
		}
	}
}

func TestSimulatePackV31Slot10Real60Pps(t *testing.T) {
	// Live Samsung A15 NA->EU Heavy Gunfight traffic WITH 17% 256+B recovery packets (Comments #129-#138)!
	// Proves Pack v31 Slot #10 (Organic Chaos 30/78 ALL UDP, +0ms, ZERO timer, ZERO blackout notification spam):
	// - Closes #8's 7.5x 256+B recovery-packet leak (maxPacketBytes == 0 -> drops ~30% of 256+B too, not 0%!)
	// - Keeps OutU p95 LOW while firing heavy-tailed >=180ms surprise angle-break holes across 20/24/37/60Hz!
	// - Strict +0ms ping (<=1.5ms), ZERO upload hold, ZERO blackoutActive flips (zero Android Notification spam!),
	//   safe ~20-40% rolling loss (under 40% bullet-killing cliff), and 100% clean Download snapshots!
	fightSizes := []int{
		45, 46, 48, 50, 52, 54, 56, 58,
		74, 75, 81,
		92, 96, 104, 110, 116, 122,
		148, 164, 188,
		260, 268, 280, 296, // 4/24 = 16.7% 256+B gunfight recovery packets!
	}
	makeTaggedUpPkt := func(seq int) []byte {
		sz := fightSizes[seq%len(fightSizes)]
		p := makeFakeIPv4Packet(17, 51234, 40001, sz-28)
		binary.BigEndian.PutUint32(p[28:32], uint32(seq))
		return p
	}

	cfg := Config{
		Enabled: true, Blackout: false, BufferStall: false,
		FlushReverse: false, FlushTailDelayMs: 0, SplitHoldMinBytes: 0, SplitFirstFast: false,
		UdpOnly: true, MinPacketBytes: 0, MaxPacketBytes: 0, BypassMinBytes: 0, BypassMaxBytes: 0,
		LossPercent: 30.0, BurstCorrelation: 78.0,
		Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
		PulseOnMs: 0, PulseOffMs: 0, PulseJitterMs: 0, SymmetricOnJitter: false,
		MorphMode: false, AsymmetricMode: false,
		PresetId: "all_traffic_195", PresetName: "Organic 30/78 ALL ★",
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Slow 20Hz (50ms Srv#35)", 50.0},
		{"Slow 24Hz (41ms Srv#3)", 41.0},
		{"Fast 37Hz (27ms Srv#29)", 27.0},
		{"UltraFast 60Hz (16.7ms)", 16.67},
	}

	const totalPkts = 600 // 10.0s @ 60 pps (long enough for Gilbert-Elliott heavy-tail convergence!)
	var wg sync.WaitGroup
	type srvOut struct {
		logLine string
		errs    []string
	}
	outs := make([]srvOut, len(servers))

	for idx, srv := range servers {
		wg.Add(1)
		go func(sIdx int, s struct {
			label  string
			tickMs float64
		}) {
			defer wg.Done()
			var tsMu sync.Mutex
			upSendTimes := make([]time.Time, totalPkts)
			dnSendTimes := make([]time.Time, 0, 1024)
			var upSumUs, upPeakUs, dnSnapPeakUs int64
			var lastEmit time.Time
			var maxHoleUs int64
			var holesOver180 int
			var upPass, big256Sent, big256Pass, dnSnapSent, dnSnapPass atomic.Int64

			ctrl := NewImpairmentController(
				func(pkt []byte) {
					if len(pkt) < 32 {
						return
					}
					now := time.Now()
					seq := int(binary.BigEndian.Uint32(pkt[28:32]))
					tsMu.Lock()
					if !lastEmit.IsZero() {
						gapUs := now.Sub(lastEmit).Microseconds()
						if gapUs > maxHoleUs {
							maxHoleUs = gapUs
						}
						if gapUs >= 180_000 {
							holesOver180++
						}
					}
					lastEmit = now
					if seq >= 0 && seq < totalPkts && !upSendTimes[seq].IsZero() {
						dUs := now.Sub(upSendTimes[seq]).Microseconds()
						if dUs < 0 {
							dUs = 0
						}
						upSumUs += dUs
						if dUs > upPeakUs {
							upPeakUs = dUs
						}
					}
					tsMu.Unlock()
					upPass.Add(1)
					if len(pkt) >= 256 {
						big256Pass.Add(1)
					}
				},
				func(pkt []byte) {
					if len(pkt) < 32 {
						return
					}
					now := time.Now()
					seq := int(binary.BigEndian.Uint32(pkt[28:32]))
					tsMu.Lock()
					if seq >= 0 && seq < len(dnSendTimes) && !dnSendTimes[seq].IsZero() {
						dUs := now.Sub(dnSendTimes[seq]).Microseconds()
						if dUs < 0 {
							dUs = 0
						}
						if len(pkt) >= 256 && dUs > dnSnapPeakUs {
							dnSnapPeakUs = dUs
						}
					}
					tsMu.Unlock()
					if len(pkt) >= 256 {
						dnSnapPass.Add(1)
					}
				},
				nil,
			)
			ctrl.ApplyConfig(cfg)

			var nextSrvMs float64 = s.tickMs
			ticker := time.NewTicker(16666667 * time.Nanosecond)
			for i := 0; i < totalPkts; i++ {
				if i > 0 {
					<-ticker.C
				}
				c, pulse, ep := ctrl.GetConfigAndPulseEpoch()
				upPkt := makeTaggedUpPkt(i)
				if len(upPkt) >= 256 {
					big256Sent.Add(1)
				}
				tsMu.Lock()
				upSendTimes[i] = time.Now()
				tsMu.Unlock()
				ctrl.Upload.SubmitWithEpoch(upPkt, c, pulse, ep)

				clockMs := float64(i) * (1000.0 / 60.0)
				for clockMs >= nextSrvMs {
					tickIdx := int(nextSrvMs / s.tickMs)
					dnSz := 44
					if tickIdx%4 == 0 {
						dnSz = 260
					}
					dnPkt := makeFakeIPv4Packet(17, 40001, 50000, dnSz-28)
					tsMu.Lock()
					dnSeq := len(dnSendTimes)
					dnSendTimes = append(dnSendTimes, time.Now())
					tsMu.Unlock()
					binary.BigEndian.PutUint32(dnPkt[28:32], uint32(dnSeq))
					if dnSz >= 256 {
						dnSnapSent.Add(1)
					}
					ctrl.Download.SubmitWithEpoch(dnPkt, c, pulse, ep)
					nextSrvMs += s.tickMs
				}
			}
			ticker.Stop()
			time.Sleep(120 * time.Millisecond)

			st := ctrl.SnapshotStats(true)
			ctrl.Stop()
			tsMu.Lock()
			upAvgMs := 0.0
			if up := upPass.Load(); up > 0 {
				upAvgMs = float64(upSumUs) / float64(up) / 1000.0
			}
			upPkMs := float64(upPeakUs) / 1000.0
			dnSnapPkMs := float64(dnSnapPeakUs) / 1000.0
			maxHoleMs := float64(maxHoleUs) / 1000.0
			h180 := holesOver180
			tsMu.Unlock()

			lossPct := float64(st.PacketsDroppedUp) * 100.0 / float64(totalPkts)
			bigDropped := big256Sent.Load() - big256Pass.Load()
			var errs []string
			if st.ServerScalePct != 100 {
				errs = append(errs, fmt.Sprintf("[%s] expected ServerScalePct==100, got %d", s.label, st.ServerScalePct))
			}
			if st.BlackoutActive {
				errs = append(errs, fmt.Sprintf("[%s] expected BlackoutActive==false (zero Android notification spam!), got true", s.label))
			}
			if upAvgMs > 1.5 {
				errs = append(errs, fmt.Sprintf("[%s] expected +0ms ping (<=1.5ms), got %.2fms", s.label, upAvgMs))
			}
			if lossPct < 15.0 || lossPct > 45.0 {
				errs = append(errs, fmt.Sprintf("[%s] TotL %.1f%% outside expected organic 15..45%% range", s.label, lossPct))
			}
			if bigDropped <= 0 {
				errs = append(errs, fmt.Sprintf("[%s] expected 256+B recovery packets to be shaped (leak closed!), got 0/%d dropped", s.label, big256Sent.Load()))
			}
			if maxHoleMs < 150.0 {
				errs = append(errs, fmt.Sprintf("[%s] expected deep organic surprise hole >=150ms in 10s, got %.1fms", s.label, maxHoleMs))
			}
			if dnSnapPass.Load() != dnSnapSent.Load() || dnSnapPkMs > 5.0 {
				errs = append(errs, fmt.Sprintf("[%s] 256+B Down snapshot hurt: %d/%d pk=%.2fms", s.label, dnSnapPass.Load(), dnSnapSent.Load(), dnSnapPkMs))
			}

			outs[sIdx] = srvOut{
				logLine: fmt.Sprintf("[SIM PACK v31 #10 %s] TotL=%4.1f%% | 256+B_Drop=%2d/%3d | UpAvg/Pk=%4.2f/%4.2fms | OutU=%2d/%3d(max%3d)ms | FgtMax=%5.1fms | Holes>=180ms:%2d/10s | DnSnap=%2d/%2d(pk+%.1fms) | Blackout=%v",
					s.label, lossPct, bigDropped, big256Sent.Load(), upAvgMs, upPkMs, st.OutUpGapP50Ms, st.OutUpGapP95Ms, st.OutUpMaxHoleMs, maxHoleMs, h180, dnSnapPass.Load(), dnSnapSent.Load(), dnSnapPkMs, st.BlackoutActive),
				errs: errs,
			}
		}(idx, srv)
	}
	wg.Wait()
	for _, o := range outs {
		t.Log(o.logLine)
		for _, e := range o.errs {
			t.Error(e)
		}
	}
}

