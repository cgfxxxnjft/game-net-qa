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
