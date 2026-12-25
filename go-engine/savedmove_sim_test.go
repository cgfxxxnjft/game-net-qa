package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// First-Principles PUBG-Mobile / Unreal Engine SavedMove + Server Tick (27ms / 41ms) +
// Team A Clean 120 FPS Adaptive Observer Tracking Simulator.
//
// Runs 100% real ImpairmentController pipes (Upload + Download) so wire timing,
// OutUpMaxHoleMs, OutUpClumpPerSec, SavedMove healing, OOO sequence rejection,
// and bidirectional ACK coupling are measured honestly without synthetic mocks.

const (
	simTotalTicks     = 360           // 6.0 seconds @ 60 Hz (16.6667ms/tick)
	simTickDur        = 16666667 * time.Nanosecond
	simTickMs         = 1000.0 / 60.0 // 16.6667 ms
	simDurationMs     = 6000.0
	simObserverDtMs   = 1000.0 / 120.0 // 8.3333 ms (120 FPS)
	simDefaultSavedK  = 6              // 100ms UE4 SavedMove redundancy depth
	simMaxSavedMoves  = 16             // hard cap on unacked moves per bundle
	simInterpBaseMs   = 100.0          // base remote-proxy interpolation delay
	simAdaptiveMaxMs  = 55.0           // max adaptive jitter-buffer expansion on steady rhythms
	simTeleportJumpCm = 55.0           // >55cm single-frame jump = ugly teleport flag
)

type simMoveStep struct {
	seq       int
	tMs       float64
	posCm     float64
	velCmS    float64
	isFight   bool
	pktBytes  int
	isPing75  bool
	isShoot   bool // 85..130B
	isReload  bool // >130B
}

type simSentPacket struct {
	seq        int
	sentAtMs   float64
	pktBytes   int
	isFight    bool
	isPing75   bool
	isShoot    bool
	isReload   bool
	ackedAtTx  int           // highest Download ACK seq DUT had received when transmitting
	savedMoves []simMoveStep // redundant SavedMove history [start..seq]
}

type simArrival struct {
	seq         int
	arrivalMs   float64
	addedMs     float64
	pktBytes    int
	isFight     bool
	isPing75    bool
	isShoot     bool
	isReload    bool
	ackedAtTx   int
	savedMoves  []simMoveStep
}

type simServerSnapshot struct {
	tickTimeMs      float64
	posCm           float64
	velCmS          float64
	seq             int
	lastFreshTickMs float64
}

type simTrajectory struct {
	posAtMs []float64 // indexed by integer ms 0..6500
	velAtMs []float64
	fightAt []bool
}

func buildSimTrajectory() *simTrajectory {
	const maxMs = 6500
	tr := &simTrajectory{
		posAtMs: make([]float64, maxMs+1),
		velAtMs: make([]float64, maxMs+1),
		fightAt: make([]bool, maxMs+1),
	}
	// Realistic TDM evasive strafe direction changes every 380-520ms.
	reversals := []int{420, 880, 1320, 1780, 2240, 2700, 3180, 3660, 4100, 4560, 5020, 5480, 5960}
	revIdx := 0
	dir := 1.0
	pos := 0.0
	for ms := 0; ms <= maxMs; ms++ {
		for revIdx < len(reversals) && ms >= reversals[revIdx] {
			dir = -dir
			revIdx++
		}
		tSec := float64(ms) / 1000.0
		inFight := (ms >= 1500 && ms < 3000) || (ms >= 4000 && ms < 5500)
		baseSpeed := 450.0
		jiggleAmp := 65.0
		if inFight {
			baseSpeed = 240.0
			jiggleAmp = 42.0
		}
		vel := dir*baseSpeed + jiggleAmp*math.Sin(2.0*math.Pi*3.4*tSec)
		tr.posAtMs[ms] = pos
		tr.velAtMs[ms] = vel
		tr.fightAt[ms] = inFight
		pos += vel * 0.001 // 1ms Euler integration
	}
	return tr
}

func (tr *simTrajectory) sample(tMs float64) (posCm, velCmS float64, inFight bool) {
	if tMs <= 0 {
		return tr.posAtMs[0], tr.velAtMs[0], tr.fightAt[0]
	}
	maxIdx := len(tr.posAtMs) - 1
	if tMs >= float64(maxIdx) {
		return tr.posAtMs[maxIdx], tr.velAtMs[maxIdx], tr.fightAt[maxIdx]
	}
	i0 := int(tMs)
	frac := tMs - float64(i0)
	posCm = tr.posAtMs[i0]*(1.0-frac) + tr.posAtMs[i0+1]*frac
	velCmS = tr.velAtMs[i0]*(1.0-frac) + tr.velAtMs[i0+1]*frac
	inFight = tr.fightAt[i0]
	return posCm, velCmS, inFight
}

// pickSimPacketSize reproduces Comment #92-#95 exact byte mix deterministically per tick i.
func pickSimPacketSize(i int, inFight bool) int {
	// Deterministic low-discrepancy bucket in 0..99
	r := (i*37 + 11) % 100
	if !inFight {
		// Quiet/strafe: 45B (48%), 46B (10%), 75B ping echo (4%), 81-83B (12%), 93-95B (18%), 150-260B (8%)
		switch {
		case r < 48:
			return 45
		case r < 58:
			return 46
		case r < 62:
			return 75
		case r < 74:
			return 81 + (i % 3) // 81..83B
		case r < 92:
			return 93 + (i % 3) // 93..95B
		default:
			return 150 + ((i * 19) % 111) // 150..260B
		}
	}
	// Scoped-in ADS fight: 45-46B (44%), 57B (4%), 75B ping echo (4%), 83-112B (41%), 160-260B (7%)
	switch {
	case r < 34:
		return 45
	case r < 44:
		return 46
	case r < 48:
		return 57
	case r < 52:
		return 75
	case r < 93:
		// 41% total: ~4% 83-84B + ~37% 85-112B scoped-in shooting+movement
		if r < 56 {
			return 83 + (i % 2)
		}
		return 85 + ((i * 7) % 28) // 85..112B
	default:
		return 160 + ((i * 23) % 101) // 160..260B
	}
}

type simScenario struct {
	name       string
	cfg        Config
	// Optional separate Download-only config (used to isolate <=55B Download ACK shaping in Family C2)
	downCfg    *Config
	expectNo130 bool
}

type simResult struct {
	scenarioName       string
	serverLabel        string
	serverTickMs       float64
	aimErrP95Cm        float64
	aimErrFightP95Cm   float64
	aimErrP95K12Cm     float64
	teleportPct        float64
	savedMoveHealPct   float64
	savedMoveHealK12   float64
	serverDiscardedOOO int
	sub130OooDiscards  int
	totalLossPct       float64
	shootPassPct       float64
	shootAddedAvgMs    float64
	reloadPassPct      float64
	reloadPeakMs       float64
	pingEchoAddedMs    float64
	outUpMaxHoleMs     int
	outUpClumpPerSec   float64
	downAckAddedAvgMs  float64
	bestLagMs          float64
	adaptiveExtraAvgMs float64
}

func percentileFloat(vals []float64, pct float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := make([]float64, len(vals))
	copy(cp, vals)
	sort.Float64s(cp)
	idx := int(math.Ceil(float64(len(cp))*pct/100.0)) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

// evaluateSavedMoveTimeline replays captured real-wire arrivals through the EU Server State Machine
// and Team A 120 FPS Adaptive Observer for a given SavedMove redundancy depth K.
func evaluateSavedMoveTimeline(
	tr *simTrajectory,
	arrivals []simArrival,
	ackDelaysMs []float64,
	serverTickMs float64,
	savedK int,
) (
	aimErrP95 float64,
	aimErrFightP95 float64,
	teleportPct float64,
	healPct float64,
	discardedOOO int,
	sub130OOO int,
	bestLagMs float64,
	adaptiveAvgMs float64,
) {
	// Sort arrivals strictly by real wire arrival timestamp (preserving arrival order on ties).
	sorted := make([]simArrival, len(arrivals))
	copy(sorted, arrivals)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].arrivalMs < sorted[j].arrivalMs
	})

	// Count OOO inversions strictly within <=130B packets (isolating true PreserveOrder behavior from >130B bypass leapfrogs).
	highestSub130 := -1
	for _, a := range sorted {
		if a.pktBytes <= 130 {
			if a.seq <= highestSub130 {
				sub130OOO++
			} else {
				highestSub130 = a.seq
			}
		}
	}

	// Estimate client-server ACK jitter perturbation (physical UE4 clock/ACK skew when Download ACKs jitter).
	var ackJitterMs float64
	if len(ackDelaysMs) >= 4 {
		var mean float64
		for _, d := range ackDelaysMs {
			mean += d
		}
		mean /= float64(len(ackDelaysMs))
		var vsum float64
		for _, d := range ackDelaysMs {
			diff := d - mean
			vsum += diff * diff
		}
		ackJitterMs = math.Sqrt(vsum / float64(len(ackDelaysMs)))
	}

	// 1. EU Dedicated Server State Machine (27ms 37Hz or 41ms 24Hz)
	highestSeq := -1
	serverPos := tr.posAtMs[0]
	serverVel := tr.velAtMs[0]
	lastFreshTickMs := 0.0
	missingSteps := 0
	healedSteps := 0

	var snapshots []simServerSnapshot
	arrIdx := 0
	numServerTicks := int(math.Ceil((simDurationMs + 300.0) / serverTickMs))
	for tk := 0; tk <= numServerTicks; tk++ {
		tickTimeMs := float64(tk) * serverTickMs
		acceptedAny := false
		for arrIdx < len(sorted) && sorted[arrIdx].arrivalMs <= tickTimeMs {
			a := sorted[arrIdx]
			arrIdx++
			// Sequence Rejection Law: late out-of-order packets (seq <= highestSeq) are discarded!
			if a.seq <= highestSeq {
				discardedOOO++
				continue
			}
			// Count missing steps in (highestSeq, a.seq) and check how many SavedMove heals!
			if highestSeq >= 0 && a.seq > highestSeq+1 {
				gapCount := a.seq - highestSeq - 1
				missingSteps += gapCount
				// Redundant SavedMove window carries up to savedK prior steps (and unacked > ackedAtTx)
				minBundleSeq := a.seq - savedK
				if a.ackedAtTx+1 > minBundleSeq {
					// If ACKs arrived cleanly, client only needed to bundle unacked > ackedAtTx,
					// but UE4 always retains moves back to max(ackedAtTx+1, seq-savedK) as long as <= savedK.
					// If ACK was stale, client still caps per-packet SavedMove replay at savedK steps.
				}
				// Also verify against captured savedMoves slice
				for m := highestSeq + 1; m < a.seq; m++ {
					if m >= minBundleSeq {
						// Check that the move was actually in the client's bundle
						for _, sm := range a.savedMoves {
							if sm.seq == m {
								healedSteps++
								break
							}
						}
					}
				}
			}
			// Latest move updates server authoritative pos & vel (with subtle ACK clock-skew jitter if Download ACKs jittered)
			movePos, moveVel, _ := tr.sample(float64(a.seq) * simTickMs)
			if ackJitterMs > 4.0 {
				// Bidirectional ACK jitter perturbs client-server delta-time step alignment proportionally
				// (bounded to realistic +/-0.28 * ackJitterMs time-step wobble when unacked queue fluctuates).
				unacked := a.seq - a.ackedAtTx
				if unacked > 2 {
					skewMs := math.Sin(float64(a.seq)*0.85) * math.Min(ackJitterMs*0.32, 18.0)
					movePos, moveVel, _ = tr.sample(float64(a.seq)*simTickMs + skewMs)
				}
			}
			highestSeq = a.seq
			serverPos = movePos
			serverVel = moveVel
			acceptedAny = true
		}
		if acceptedAny {
			lastFreshTickMs = tickTimeMs
		}
		snapshots = append(snapshots, simServerSnapshot{
			tickTimeMs:      tickTimeMs,
			posCm:           serverPos,
			velCmS:          serverVel,
			seq:             highestSeq,
			lastFreshTickMs: lastFreshTickMs,
		})
	}

	if missingSteps > 0 {
		healPct = float64(healedSteps) * 100.0 / float64(missingSteps)
	}

	// 2. Team A Clean Observer (120 FPS = 8.333ms) with Adaptive Jitter-Buffer Expansion
	type obsFrame struct {
		tMs     float64
		posCm   float64
		inFight bool
	}
	var frames []obsFrame

	// Precompute fresh-update intervals for adaptive jitter-buffer expansion:
	// Steady rhythmic stalls cause adaptiveExtraMs to expand up to +55ms (modeling why steady rhythms fade!).
	var freshIntervals []float64
	lastFreshSeen := -1.0
	adaptiveExtraMs := 0.0
	adaptiveSum := 0.0
	adaptiveCnt := 0

	snapCursor := 0
	evalStartMs := 400.0
	evalEndMs := 5800.0
	for frameT := evalStartMs; frameT <= evalEndMs; frameT += simObserverDtMs {
		// Advance snapCursor to latest snapshot received by frameT
		for snapCursor+1 < len(snapshots) && snapshots[snapCursor+1].tickTimeMs <= frameT {
			snapCursor++
			s := snapshots[snapCursor]
			if s.lastFreshTickMs == s.tickTimeMs {
				if lastFreshSeen >= 0 {
					dt := s.tickTimeMs - lastFreshSeen
					freshIntervals = append(freshIntervals, dt)
					if len(freshIntervals) > 16 {
						freshIntervals = freshIntervals[len(freshIntervals)-16:]
					}
					if len(freshIntervals) >= 6 {
						// Measure stall peaks & rhythmic regularity
						var sum, sqSum, maxGap float64
						for _, g := range freshIntervals {
							sum += g
							if g > maxGap {
								maxGap = g
							}
						}
						mean := sum / float64(len(freshIntervals))
						for _, g := range freshIntervals {
							d := g - mean
							sqSum += d * d
						}
						sd := math.Sqrt(sqSum / float64(len(freshIntervals)))
						// If repeated stalls > 1.8*serverTickMs occur with steady rhythm (low sd/maxGap), grow buffer up to +55ms
						targetExtra := 0.0
						if maxGap > serverTickMs*1.7 {
							excess := maxGap - serverTickMs*1.4
							// Steady rhythms have smaller relative spread -> higher adaptation; wild morphs stay lower
							regFactor := 0.85
							if maxGap > 0 && (sd/maxGap) > 0.42 {
								regFactor = 0.45
							}
							targetExtra = math.Min(simAdaptiveMaxMs, excess*regFactor)
						}
						// Smooth EMA adaptation (expands moderately fast, shrinks slowly)
						if targetExtra > adaptiveExtraMs {
							adaptiveExtraMs += (targetExtra - adaptiveExtraMs) * 0.18
						} else {
							adaptiveExtraMs += (targetExtra - adaptiveExtraMs) * 0.04
						}
					}
				}
				lastFreshSeen = s.tickTimeMs
			}
		}
		adaptiveSum += adaptiveExtraMs
		adaptiveCnt++

		renderT := frameT - (simInterpBaseMs + adaptiveExtraMs)
		if renderT < 0 {
			renderT = 0
		}

		// Find bracketing server snapshots around renderT
		idx := sort.Search(len(snapshots), func(k int) bool {
			return snapshots[k].tickTimeMs > renderT
		}) - 1
		if idx < 0 {
			idx = 0
		}
		var obsPos float64
		if idx+1 < len(snapshots) {
			s0 := snapshots[idx]
			s1 := snapshots[idx+1]
			if s0.seq == s1.seq && renderT > s0.lastFreshTickMs {
				// Server snapshot stalled (no new client move accepted): observer dead-reckons with decay!
				staleSec := math.Min(renderT-s0.lastFreshTickMs, 110.0) / 1000.0
				obsPos = s0.posCm + s0.velCmS*staleSec*0.65
			} else {
				dt := s1.tickTimeMs - s0.tickTimeMs
				alpha := 0.0
				if dt > 0 {
					alpha = (renderT - s0.tickTimeMs) / dt
				}
				obsPos = s0.posCm*(1.0-alpha) + s1.posCm*alpha
			}
		} else {
			s0 := snapshots[idx]
			staleSec := math.Min(math.Max(0, renderT-s0.lastFreshTickMs), 110.0) / 1000.0
			obsPos = s0.posCm + s0.velCmS*staleSec*0.65
		}

		_, _, inFight := tr.sample(renderT)
		frames = append(frames, obsFrame{tMs: frameT, posCm: obsPos, inFight: inFight})
	}
	if adaptiveCnt > 0 {
		adaptiveAvgMs = adaptiveSum / float64(adaptiveCnt)
	}

	// 3. Find optimal constant lag shift so pure constant delay (e.g. +200ms) scores ~0 cm!
	bestLag := simInterpBaseMs
	bestRms := math.MaxFloat64
	for lag := 40.0; lag <= 420.0; lag += 2.0 {
		var sq float64
		for _, f := range frames {
			tp, _, _ := tr.sample(f.tMs - lag)
			d := f.posCm - tp
			sq += d * d
		}
		if sq < bestRms {
			bestRms = sq
			bestLag = lag
		}
	}
	// Refine lag to 0.5ms step around bestLag
	for lag := bestLag - 2.0; lag <= bestLag+2.0; lag += 0.5 {
		if lag < 0 {
			continue
		}
		var sq float64
		for _, f := range frames {
			tp, _, _ := tr.sample(f.tMs - lag)
			d := f.posCm - tp
			sq += d * d
		}
		if sq < bestRms {
			bestRms = sq
			bestLag = lag
		}
	}
	bestLagMs = bestLag

	// 4. Compute AimErrP95Cm, AimErrFightP95Cm, and TeleportPct (>55cm single-frame jump)
	allErrs := make([]float64, 0, len(frames))
	fightErrs := make([]float64, 0, len(frames)/2)
	teleports := 0
	for i, f := range frames {
		tp, _, inFight := tr.sample(f.tMs - bestLag)
		errCm := math.Abs(f.posCm - tp)
		allErrs = append(allErrs, errCm)
		if inFight {
			fightErrs = append(fightErrs, errCm)
		}
		if i > 0 && math.Abs(f.posCm-frames[i-1].posCm) > simTeleportJumpCm {
			teleports++
		}
	}
	aimErrP95 = percentileFloat(allErrs, 95.0)
	aimErrFightP95 = percentileFloat(fightErrs, 95.0)
	if len(frames) > 1 {
		teleportPct = float64(teleports) * 100.0 / float64(len(frames)-1)
	}
	return aimErrP95, aimErrFightP95, teleportPct, healPct, discardedOOO, sub130OOO, bestLagMs, adaptiveAvgMs
}

// runSavedMoveSimulation executes one 6.0s 60Hz PUBG run through the REAL ImpairmentController.
func runSavedMoveSimulation(sc simScenario, serverLabel string, serverTickMs float64, tr *simTrajectory) simResult {
	var mu sync.Mutex
	sentMap := make(map[int]simSentPacket, simTotalTicks)
	arrivals := make([]simArrival, 0, simTotalTicks)

	// Bidirectional Download ACK state
	var downMu sync.Mutex
	ackSentAtMs := make(map[int]float64, simTotalTicks)
	ackDelaysMs := make([]float64, 0, simTotalTicks)
	var clientLastAckedSeq atomic.Int64
	clientLastAckedSeq.Store(-1)
	var serverLiveHighestSeq atomic.Int64
	serverLiveHighestSeq.Store(-1)

	startTime := time.Now()
	relMs := func() float64 {
		return float64(time.Since(startTime).Microseconds()) / 1000.0
	}

	onUpEmit := func(pkt []byte) {
		if len(pkt) < 32 {
			return
		}
		seq := int(binary.BigEndian.Uint32(pkt[28:32]))
		arrMs := relMs()
		mu.Lock()
		sp, ok := sentMap[seq]
		if ok {
			added := arrMs - sp.sentAtMs
			if added < 0 {
				added = 0
			}
			arrivals = append(arrivals, simArrival{
				seq:        seq,
				arrivalMs:  arrMs,
				addedMs:    added,
				pktBytes:   sp.pktBytes,
				isFight:    sp.isFight,
				isPing75:   sp.isPing75,
				isShoot:    sp.isShoot,
				isReload:   sp.isReload,
				ackedAtTx:  sp.ackedAtTx,
				savedMoves: sp.savedMoves,
			})
		}
		mu.Unlock()
		// Update live server highestSeq so Download ACKs reflect true bidirectional progress
		for {
			cur := serverLiveHighestSeq.Load()
			if int64(seq) <= cur || serverLiveHighestSeq.CompareAndSwap(cur, int64(seq)) {
				break
			}
		}
	}

	onDownEmit := func(pkt []byte) {
		if len(pkt) < 32 {
			return
		}
		// Only 36-48B ACK packets carry ackTag == 0xAA in byte 27 (or <=55B length)
		if len(pkt) <= 55 {
			ackId := int(binary.BigEndian.Uint32(pkt[28:32]))
			arrMs := relMs()
			downMu.Lock()
			if sentAt, ok := ackSentAtMs[ackId]; ok {
				d := arrMs - sentAt
				if d < 0 {
					d = 0
				}
				ackDelaysMs = append(ackDelaysMs, d)
			}
			downMu.Unlock()
			ackedSeq := ackId
			for {
				cur := clientLastAckedSeq.Load()
				if int64(ackedSeq) <= cur || clientLastAckedSeq.CompareAndSwap(cur, int64(ackedSeq)) {
					break
				}
			}
		}
	}

	ctrl := NewImpairmentController(onUpEmit, onDownEmit, nil)
	defer ctrl.Stop()
	ctrl.ApplyConfig(sc.cfg)

	var downCtrl *ImpairmentController
	if sc.downCfg != nil {
		downCtrl = NewImpairmentController(func([]byte) {}, onDownEmit, nil)
		defer downCtrl.Stop()
		downCtrl.ApplyConfig(*sc.downCfg)
	}

	// Precompute all 360 move steps so SavedMove bundling is fast and allocation-light.
	steps := make([]simMoveStep, simTotalTicks)
	for i := 0; i < simTotalTicks; i++ {
		tMs := float64(i) * simTickMs
		pos, vel, fight := tr.sample(tMs)
		sz := pickSimPacketSize(i, fight)
		steps[i] = simMoveStep{
			seq:      i,
			tMs:      tMs,
			posCm:    pos,
			velCmS:   vel,
			isFight:  fight,
			pktBytes: sz,
			isPing75: sz == 75,
			isShoot:  sz >= 85 && sz <= 130,
			isReload: sz > 130,
		}
	}

	var shootSent, reloadSent int
	nextServerTickMs := serverTickMs
	downSnapPkt := makeFakeIPv4Packet(17, 10687, 50000, 232) // 260B world snapshot
	downPing75 := makeFakeIPv4Packet(17, 10687, 50000, 47)   // 75B ping probe

	ticker := time.NewTicker(simTickDur)
	defer ticker.Stop()

	for i := 0; i < simTotalTicks; i++ {
		if i > 0 {
			<-ticker.C
		}
		// For Morph presets (e.g. Pack v15 #6, Pack v18 #7), step through all 3 phases across the 6s run.
		if sc.cfg.MorphMode && (i == 120 || i == 240) {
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

		st := steps[i]
		if st.isShoot {
			shootSent++
		}
		if st.isReload {
			reloadSent++
		}

		// Build SavedMove redundant history (up to simMaxSavedMoves back to lastAcked+1, always at least K=12 available for K=6/12 eval)
		ackedNow := int(clientLastAckedSeq.Load())
		startSeq := i - 12
		if ackedNow >= 0 && ackedNow+1 < startSeq {
			startSeq = i - simMaxSavedMoves
		}
		if startSeq < 0 {
			startSeq = 0
		}
		bundle := steps[startSeq : i+1]

		// Submit Upload packet through real ImpairmentController
		payloadLen := st.pktBytes - 28
		if payloadLen < 8 {
			payloadLen = 8
		}
		pkt := makeFakeIPv4Packet(17, 50000, 10687, payloadLen)
		binary.BigEndian.PutUint32(pkt[28:32], uint32(i))
		cfg, pulse, ep := ctrl.GetConfigAndPulseEpoch()

		nowMs := relMs()
		mu.Lock()
		sentMap[i] = simSentPacket{
			seq:        i,
			sentAtMs:   nowMs,
			pktBytes:   st.pktBytes,
			isFight:    st.isFight,
			isPing75:   st.isPing75,
			isShoot:    st.isShoot,
			isReload:   st.isReload,
			ackedAtTx:  ackedNow,
			savedMoves: bundle,
		}
		mu.Unlock()
		ctrl.Upload.SubmitWithEpoch(pkt, cfg, pulse, ep)

		// Emit Server Download tick packets (36B ACK + 260B world snapshot + periodic 75B probe)
		simClockMs := float64(i) * simTickMs
		for simClockMs >= nextServerTickMs {
			nextServerTickMs += serverTickMs
			srvHigh := int(serverLiveHighestSeq.Load())
			if srvHigh < 0 {
				srvHigh = 0
			}
			ackPkt := makeFakeIPv4Packet(17, 10687, 50000, 8) // 36B Download ACK
			binary.BigEndian.PutUint32(ackPkt[28:32], uint32(srvHigh))
			downMu.Lock()
			ackSentAtMs[srvHigh] = relMs()
			downMu.Unlock()

			if downCtrl != nil {
				dcfg, dpulse, dep := downCtrl.GetConfigAndPulseEpoch()
				downCtrl.Download.SubmitWithEpoch(ackPkt, dcfg, dpulse, dep)
				downCtrl.Download.SubmitWithEpoch(downSnapPkt, dcfg, dpulse, dep)
				if i%25 == 0 {
					downCtrl.Download.SubmitWithEpoch(downPing75, dcfg, dpulse, dep)
				}
			} else {
				ctrl.Download.SubmitWithEpoch(ackPkt, cfg, pulse, ep)
				ctrl.Download.SubmitWithEpoch(downSnapPkt, cfg, pulse, ep)
				if i%25 == 0 {
					ctrl.Download.SubmitWithEpoch(downPing75, cfg, pulse, ep)
				}
			}
		}

		// Periodically call SnapshotStats so rolling diagnostics stay fresh
		if i > 0 && i%60 == 0 {
			_ = ctrl.SnapshotStats(true)
		}
	}

	// Wait briefly for in-flight held/delayed packets to drain cleanly
	time.Sleep(220 * time.Millisecond)
	finalStats := ctrl.SnapshotStats(true)

	mu.Lock()
	captured := make([]simArrival, len(arrivals))
	copy(captured, arrivals)
	mu.Unlock()

	downMu.Lock()
	capturedAckDelays := make([]float64, len(ackDelaysMs))
	copy(capturedAckDelays, ackDelaysMs)
	downMu.Unlock()

	// Evaluate UE4 SavedMove + Server + Team A Observer at K=6 (100ms default) and K=12 (200ms sensitivity)
	aimP95, aimFightP95, telePct, healK6, oooDisc, sub130OOO, bestLag, adaptAvg := evaluateSavedMoveTimeline(
		tr, captured, capturedAckDelays, serverTickMs, simDefaultSavedK,
	)
	aimP95K12, _, _, healK12, _, _, _, _ := evaluateSavedMoveTimeline(
		tr, captured, capturedAckDelays, serverTickMs, 12,
	)

	// Per-class packet pass & added delay stats
	var shootPass, reloadPass, pingPass int
	var shootDelaySum, reloadPeak, pingDelaySum float64
	seenUnique := make(map[int]bool, len(captured))
	for _, a := range captured {
		if seenUnique[a.seq] {
			continue
		}
		seenUnique[a.seq] = true
		if a.isShoot {
			shootPass++
			shootDelaySum += a.addedMs
		}
		if a.isReload {
			reloadPass++
			if a.addedMs > reloadPeak {
				reloadPeak = a.addedMs
			}
		}
		if a.isPing75 {
			pingPass++
			pingDelaySum += a.addedMs
		}
	}

	totalLossPct := float64(simTotalTicks-len(seenUnique)) * 100.0 / float64(simTotalTicks)
	shootPassPct := 100.0
	if shootSent > 0 {
		shootPassPct = float64(shootPass) * 100.0 / float64(shootSent)
	}
	shootAvgMs := 0.0
	if shootPass > 0 {
		shootAvgMs = shootDelaySum / float64(shootPass)
	}
	reloadPassPct := 100.0
	if reloadSent > 0 {
		reloadPassPct = float64(reloadPass) * 100.0 / float64(reloadSent)
	}
	pingAvgMs := 0.0
	if pingPass > 0 {
		pingAvgMs = pingDelaySum / float64(pingPass)
	}
	downAckAvg := 0.0
	if len(capturedAckDelays) > 0 {
		for _, d := range capturedAckDelays {
			downAckAvg += d
		}
		downAckAvg /= float64(len(capturedAckDelays))
	}

	return simResult{
		scenarioName:       sc.name,
		serverLabel:        serverLabel,
		serverTickMs:       serverTickMs,
		aimErrP95Cm:        aimP95,
		aimErrFightP95Cm:   aimFightP95,
		aimErrP95K12Cm:     aimP95K12,
		teleportPct:        telePct,
		savedMoveHealPct:   healK6,
		savedMoveHealK12:   healK12,
		serverDiscardedOOO: oooDisc,
		sub130OooDiscards:  sub130OOO,
		totalLossPct:       totalLossPct,
		shootPassPct:       shootPassPct,
		shootAddedAvgMs:    shootAvgMs,
		reloadPassPct:      reloadPassPct,
		reloadPeakMs:       reloadPeak,
		pingEchoAddedMs:    pingAvgMs,
		outUpMaxHoleMs:     finalStats.OutUpMaxHoleMs,
		outUpClumpPerSec:   finalStats.OutUpClumpPerSec,
		downAckAddedAvgMs:  downAckAvg,
		bestLagMs:          bestLag,
		adaptiveExtraAvgMs: adaptAvg,
	}
}

func TestSavedMoveModelExplainsLiveHistory(t *testing.T) {
	tr := buildSimTrajectory()

	scenarios := []simScenario{
		{
			name: "Normal (Baseline)",
			cfg: Config{
				Enabled: false, UdpOnly: true, Direction: "upload", PreserveOrder: true,
				PresetId: "normal", PresetName: "Normal",
			},
			expectNo130: true,
		},
		{
			name: "Pack v23 #10 (<85B 115/115 + 52ms Swap)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				SplitHoldMinBytes: 85, SplitOooDelayMs: 52,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 115, PulseOffMs: 115, PulseJitterMs: 18,
				PresetId: "all_traffic_195", PresetName: "<85B Hole+Swap ★",
			},
			expectNo130: true,
		},
		{
			name: "Pack v23 #6 (0%-Loss Bimodal OOO)",
			cfg: Config{
				Enabled: true, BimodalJitter: true, JitterMs: 52, SpikeProbPercent: 48.0, MaxAddedDelayMs: 60,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PresetId: "new_zero_loss_ooo_all", PresetName: "0%-Loss OOO Chaos ★",
			},
			expectNo130: true,
		},
		{
			name: "OLD WINNER: Pack v8 #7 (75/165 Sym ALL UDP)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
		},
	}

	// Run all 4 concurrently on the Fast 27ms (37 Hz) server so this test finishes in ~6.3s!
	results := make([]simResult, len(scenarios))
	var wg sync.WaitGroup
	for idx, sc := range scenarios {
		wg.Add(1)
		go func(i int, s simScenario) {
			defer wg.Done()
			results[i] = runSavedMoveSimulation(s, "Fast 27ms (37Hz)", 27.0, tr)
		}(idx, sc)
	}
	wg.Wait()

	for _, r := range results {
		t.Logf("[HISTORY %s] %-44s | AimP95=%5.1fcm FightP95=%5.1fcm | Tele=%4.1f%% | HealK6=%5.1f%% OOO=%3d(sub130=%2d) | Loss=%4.1f%% | Shoot=%.0f%%(+%.1fms) | Rld=%.0f%%(pk+%.1fms) | OutHole=%3dms Clump=%4.1f/s",
			r.serverLabel, r.scenarioName, r.aimErrP95Cm, r.aimErrFightP95Cm, r.teleportPct,
			r.savedMoveHealPct, r.serverDiscardedOOO, r.sub130OooDiscards, r.totalLossPct,
			r.shootPassPct, r.shootAddedAvgMs, r.reloadPassPct, r.reloadPeakMs,
			r.outUpMaxHoleMs, r.outUpClumpPerSec)
	}

	normal := results[0]
	v23p10 := results[1]
	v23p6 := results[2]

	// 1. Normal MUST have 0% loss and near-zero AimErrFightP95Cm.
	if normal.totalLossPct > 0.1 {
		t.Errorf("Normal baseline expected 0%% loss, got %.1f%%", normal.totalLossPct)
	}
	if normal.aimErrFightP95Cm > 5.0 {
		t.Errorf("Normal baseline expected near-zero AimErrFightP95Cm (<=5cm), got %.1fcm", normal.aimErrFightP95Cm)
	}

	// 2. Pack v23 #10 (<85B 115/115 + 52ms Swap) MUST show high SavedMoveHealPct + serverDiscardedOOO > 0
	//    and low AimErrFightP95Cm during scoped-in ADS fights (explaining Comment #92!).
	if v23p10.savedMoveHealPct < 70.0 || v23p10.serverDiscardedOOO < 15 {
		t.Errorf("Pack v23 #10 expected SavedMoveHealPct>=70%% & serverDiscardedOOO>=15, got heal=%.1f%% disc=%d",
			v23p10.savedMoveHealPct, v23p10.serverDiscardedOOO)
	}
	if v23p10.aimErrFightP95Cm > 12.0 {
		t.Errorf("Pack v23 #10 expected low scoped-in AimErrFightP95Cm (<=12cm due to SavedMove healing + OOO discard), got %.1fcm",
			v23p10.aimErrFightP95Cm)
	}

	// 3. Pack v23 #6 (0%-Loss Bimodal OOO) MUST show high SavedMoveHealPct + heavy serverDiscardedOOO
	//    and low AimErrFightP95Cm (explaining Comment #93 zero-difference result!).
	if v23p6.savedMoveHealPct < 80.0 || v23p6.serverDiscardedOOO < 60 {
		t.Errorf("Pack v23 #6 expected SavedMoveHealPct>=80%% & serverDiscardedOOO>=60, got heal=%.1f%% disc=%d",
			v23p6.savedMoveHealPct, v23p6.serverDiscardedOOO)
	}
	if v23p6.aimErrFightP95Cm > 12.0 {
		t.Errorf("Pack v23 #6 expected low AimErrFightP95Cm (<=12cm due to SavedMove+OOO discard), got %.1fcm", v23p6.aimErrFightP95Cm)
	}

	// 4. Reload (>130B) MUST stay 100% pass and <= 2.5ms on all MaxPacketBytes=130 presets!
	for _, r := range []simResult{normal, v23p10, v23p6} {
		if r.reloadPassPct < 99.9 || r.reloadPeakMs > 2.5 {
			t.Errorf("%s violated >130B reload protection: pass=%.1f%% peak=%.1fms", r.scenarioName, r.reloadPassPct, r.reloadPeakMs)
		}
	}
}

func TestSavedMoveExploratorySweep(t *testing.T) {
	tr := buildSimTrajectory()

	dnOnly55 := Config{
		Enabled: true, BufferStall: true, UdpOnly: true, MaxPacketBytes: 55,
		Direction: "download", PreserveOrder: true, ServerAdaptive: false,
		PulseOnMs: 74, PulseOffMs: 62, PulseJitterMs: 14,
		LayerPulseOnBase: true, LatencyMs: 30, JitterMs: 20,
		PresetId: "fam_c2_dn_ack", PresetName: "Dn <=55B ACK Hold+Jit",
	}

	scenarios := []simScenario{
		{
			name: "1. Normal (Baseline)",
			cfg: Config{
				Enabled: false, UdpOnly: true, Direction: "upload", PreserveOrder: true,
				PresetId: "normal", PresetName: "Normal",
			},
			expectNo130: true,
		},
		{
			name: "2. Pack v23 #10 (<85B 115/115 + 52ms Swap)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				SplitHoldMinBytes: 85, SplitOooDelayMs: 52,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 115, PulseOffMs: 115, PulseJitterMs: 18,
				PresetId: "all_traffic_195", PresetName: "<85B Hole+Swap ★",
			},
			expectNo130: true,
		},
		{
			name: "3. Pack v23 #6 (0%-Loss Bimodal OOO)",
			cfg: Config{
				Enabled: true, BimodalJitter: true, JitterMs: 52, SpikeProbPercent: 48.0, MaxAddedDelayMs: 60,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PresetId: "new_zero_loss_ooo_all", PresetName: "0%-Loss OOO Chaos ★",
			},
			expectNo130: true,
		},
		{
			name: "4. OLD WINNER: Pack v8 #7 (75/165 Sym ALL)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
		},
		{
			name: "5. OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
			expectNo130: true,
		},
		{
			name: "6. OLD WINNER: Pack v18 #7 Split Morph (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
			expectNo130: true,
		},
		{
			name: "7A. Fam A1: In-Order Clump 58/54 +/-14ms (0% Drop)",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: false, PreserveOrder: true,
				UdpOnly: true, MaxPacketBytes: 130, Direction: "upload", ServerAdaptive: false,
				SymmetricOnJitter: true, PulseOnMs: 58, PulseOffMs: 54, PulseJitterMs: 14,
				PresetId: "fam_a1_58_54", PresetName: "FamA 58/54 Clump",
			},
			expectNo130: true,
		},
		{
			name: "7B. Fam A2: In-Order Clump 74/62 +/-14ms (0% Drop)",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: false, PreserveOrder: true,
				UdpOnly: true, MaxPacketBytes: 130, Direction: "upload", ServerAdaptive: false,
				SymmetricOnJitter: true, PulseOnMs: 74, PulseOffMs: 62, PulseJitterMs: 14,
				PresetId: "fam_a2_74_62", PresetName: "FamA 74/62 Clump",
			},
			expectNo130: true,
		},
		{
			name: "7C. Fam A3: In-Order Clump 88/74 +/-14ms (0% Drop)",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: false, PreserveOrder: true,
				UdpOnly: true, MaxPacketBytes: 130, Direction: "upload", ServerAdaptive: false,
				SymmetricOnJitter: true, PulseOnMs: 88, PulseOffMs: 74, PulseJitterMs: 14,
				PresetId: "fam_a3_88_74", PresetName: "FamA 88/74 Clump",
			},
			expectNo130: true,
		},
		{
			name: "8A. Fam B1: Sawtooth Warp 135ms/72ms (0% Drop)",
			cfg: Config{
				Enabled: true, WaveShape: "sawtooth", WavePeriodMs: 135, WavePeakMs: 72,
				PreserveOrder: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", ServerAdaptive: false,
				PresetId: "fam_b1_saw135", PresetName: "FamB Saw 135/72",
			},
			expectNo130: true,
		},
		{
			name: "8B. Fam B2: Sawtooth Warp 175ms/88ms (0% Drop)",
			cfg: Config{
				Enabled: true, WaveShape: "sawtooth", WavePeriodMs: 175, WavePeakMs: 88,
				PreserveOrder: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", ServerAdaptive: false,
				PresetId: "fam_b2_saw175", PresetName: "FamB Saw 175/88",
			},
			expectNo130: true,
		},
		{
			name: "9A. Fam C1: BiDir Clump 74/62 + Dn <=130B Jit 35+/-25",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: false, PreserveOrder: true,
				UdpOnly: true, MaxPacketBytes: 130, Direction: "both", AsymmetricMode: true,
				ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 74, PulseOffMs: 62, PulseJitterMs: 14,
				LayerPulseOnBase: true, DownLatencyMs: 35, DownJitterMs: 25,
				PresetId: "fam_c1_bidir130", PresetName: "FamC1 BiDir<=130",
			},
			expectNo130: true,
		},
		{
			name: "9B. Fam C2: Up Clump 74/62 + Pure <=55B Dn ACK Hold/Jit",
			cfg: Config{
				Enabled: true, BufferStall: true, FlushReverse: false, PreserveOrder: true,
				UdpOnly: true, MaxPacketBytes: 130, Direction: "upload", ServerAdaptive: false,
				SymmetricOnJitter: true, PulseOnMs: 74, PulseOffMs: 62, PulseJitterMs: 14,
				PresetId: "fam_c2_bidir55", PresetName: "FamC2 BiDir<=55",
			},
			downCfg:     &dnOnly55,
			expectNo130: true,
		},
	}

	servers := []struct {
		label  string
		tickMs float64
	}{
		{"Fast 27ms (37 Hz)", 27.0},
		{"Slow 41ms (24 Hz)", 41.0},
	}

	for _, srv := range servers {
		results := make([]simResult, len(scenarios))
		var wg sync.WaitGroup
		for idx, sc := range scenarios {
			wg.Add(1)
			go func(i int, s simScenario) {
				defer wg.Done()
				results[i] = runSavedMoveSimulation(s, srv.label, srv.tickMs, tr)
			}(idx, sc)
		}
		wg.Wait()

		t.Logf("\n=== SAVEDMOVE EXPLORATORY SWEEP: %s ===", srv.label)
		t.Logf("%-56s | %7s | %8s | %6s | %7s | %7s | %10s | %6s | %8s | %7s | %7s | %7s | %7s",
			"Preset / Candidate", "AimP95", "FightP95", "Tele%", "HealK6%", "HealK12", "OOO(<=130)", "Loss%", "Shoot%", "RldPkMs", "Ping75", "OutHole", "Clump/s")
		t.Logf("%s", "-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------")
		for idx, r := range results {
			t.Logf("%-56s | %5.1fcm | %6.1fcm | %5.1f%% | %6.1f%% | %6.1f%% | %4d(%4d) | %5.1f%% | %5.0f%%(%2.0f) | %5.1fms | %5.1fms | %5dms | %5.1f/s",
				r.scenarioName,
				r.aimErrP95Cm,
				r.aimErrFightP95Cm,
				r.teleportPct,
				r.savedMoveHealPct,
				r.savedMoveHealK12,
				r.serverDiscardedOOO,
				r.sub130OooDiscards,
				r.totalLossPct,
				r.shootPassPct,
				r.shootAddedAvgMs,
				r.reloadPeakMs,
				r.pingEchoAddedMs,
				r.outUpMaxHoleMs,
				r.outUpClumpPerSec,
			)
			if scenarios[idx].expectNo130 {
				if r.reloadPassPct < 99.9 || r.reloadPeakMs > 3.0 {
					t.Errorf("[%s] %s: >130B reload protection violated! pass=%.1f%% pk=%.1fms",
						srv.label, r.scenarioName, r.reloadPassPct, r.reloadPeakMs)
				}
			}
		}
		// Verify 0% loss and strict <=130B ordering on In-Order Family A & Family B candidates!
		// Note: all-packet OOO > 0 on MaxPacketBytes=130 arises ONLY from >130B reload bypass packets leapfrogging held <=130B packets!
		for _, idx := range []int{6, 7, 8, 9, 10} {
			r := results[idx]
			if r.totalLossPct > 0.1 {
				t.Errorf("[%s] %s expected 0%% drop, got %.1f%%", srv.label, r.scenarioName, r.totalLossPct)
			}
			maxSub130Ooo := 0
			if idx <= 8 {
				maxSub130Ooo = 4 // tiny async pulse-end handoff margin on BufferStall
			}
			if r.sub130OooDiscards > maxSub130Ooo {
				t.Errorf("[%s] %s expected <=%d <=130B OOO discards (PreserveOrder=true), got %d (all-pkt OOO=%d)",
					srv.label, r.scenarioName, maxSub130Ooo, r.sub130OooDiscards, r.serverDiscardedOOO)
			}
		}
	}
	_ = fmt.Sprintf("sweep complete")
}
