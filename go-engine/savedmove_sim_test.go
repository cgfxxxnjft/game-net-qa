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
// Team A Clean 120 FPS Playout-Buffered Adaptive Observer Tracking Simulator (v1.3.11 Fixed Physics).
//
// Runs 100% real ImpairmentController pipes (Upload + Download) so wire timing,
// OutUpMaxHoleMs, OutUpClumpPerSec, SavedMove unhealed-step drift (K=6 vs K=12),
// playout-buffer starvation vs absorption, OOO sequence rejection, and bidirectional
// 32-55B Download ACK coupling are measured honestly without synthetic mocks.

const (
	simDefaultTicks   = 360            // 6.0 seconds @ 60 Hz (16.6667ms/tick)
	simAntiFadeTicks  = 1440           // 24.0 seconds @ 60 Hz (16.6667ms/tick)
	simTickDur        = 16666667 * time.Nanosecond
	simTickMs         = 1000.0 / 60.0  // 16.6667 ms
	simObserverDtMs   = 1000.0 / 120.0 // 8.3333 ms (120 FPS)
	simDefaultSavedK  = 6              // 100ms UE4 SavedMove redundancy depth
	simMaxSavedMoves  = 16             // hard cap on unacked moves per bundle
	simInterpBaseMs   = 100.0          // base remote-proxy interpolation reference
	simBaseCushionMs  = 52.0           // active playout cushion before buffer starves into dead-reckoning
	simAdaptiveMaxMs  = 65.0           // max adaptive jitter-buffer expansion on steady rhythms
	simTeleportJumpCm = 14.5           // 14.5cm per 8.33ms 120FPS frame = 17.4 m/s instant visual snap
)

type simMoveStep struct {
	seq      int
	tMs      float64
	posCm    float64
	velCmS   float64
	isFight  bool
	pktBytes int
	isPing75 bool
	isShoot  bool // 85..130B
	isReload bool // >130B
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
	seq        int
	arrivalMs  float64
	addedMs    float64
	pktBytes   int
	isFight    bool
	isPing75   bool
	isShoot    bool
	isReload   bool
	ackedAtTx  int
	savedMoves []simMoveStep
}

type simServerSnapshot struct {
	snapTimeMs   float64
	clientGenMs  float64
	posCm        float64
	velCmS       float64
	seq          int
	acceptedAny  bool
	freshGapMs   float64
}

type simObserverFrame struct {
	tMs             float64
	posCm           float64
	inFight         bool
	adaptiveExtraMs float64
}

type simWindowMetrics struct {
	aimErrP95Cm      float64
	aimErrFightP95Cm float64
	teleportPct      float64
	bestLagMs        float64
	adaptiveAvgMs    float64
	adaptiveMinMs    float64
	adaptiveMaxMs    float64
}

type simTrajectory struct {
	posAtMs []float64
	velAtMs []float64
	fightAt []bool
}

func buildSimTrajectoryForMs(durationMs int) *simTrajectory {
	maxMs := durationMs + 600
	tr := &simTrajectory{
		posAtMs: make([]float64, maxMs+1),
		velAtMs: make([]float64, maxMs+1),
		fightAt: make([]bool, maxMs+1),
	}
	// Realistic TDM evasive strafe direction changes every 380-520ms across the full timeline.
	intervals := []int{420, 460, 440, 460, 460, 460, 480, 480, 440, 460, 460, 460, 480}
	nextRev := intervals[0]
	revIdx := 1
	dir := 1.0
	pos := 0.0
	for ms := 0; ms <= maxMs; ms++ {
		if ms >= nextRev {
			dir = -dir
			nextRev += intervals[revIdx%len(intervals)]
			revIdx++
		}
		tSec := float64(ms) / 1000.0
		var inFight bool
		if durationMs <= 6500 {
			inFight = (ms >= 1500 && ms < 3000) || (ms >= 4000 && ms < 5500)
		} else {
			// Uniform 60% fight cadence across every 3s block so Early (1-6s) and Late (12-18s / 12-23.5s) are 100% apples-to-apples!
			mod := ms % 3000
			inFight = mod >= 600 && mod < 2400
		}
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

func buildSimTrajectory() *simTrajectory {
	return buildSimTrajectoryForMs(6000)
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
		if r < 56 {
			return 83 + (i % 2)
		}
		return 85 + ((i * 7) % 28) // 85..112B
	default:
		return 160 + ((i * 23) % 101) // 160..260B
	}
}

type simScenario struct {
	name        string
	cfg         Config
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
	downSnapAddedAvgMs float64
	bestLagMs          float64
	adaptiveExtraAvgMs float64
	frames             []simObserverFrame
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

type weightedSample struct {
	val float64
	w   float64
}

// weightedPercentile computes a recency-weighted percentile over the rolling 3.5s freshness-gap window
// (models standard WebRTC / UE4 exponential-forgetting jitter histograms so Tight-Bait shrinks p95 cleanly
// while steady flat rhythms keep p95 pinned high!).
func weightedPercentile(samples []weightedSample, pct float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	cp := make([]weightedSample, len(samples))
	copy(cp, samples)
	sort.Slice(cp, func(i, j int) bool {
		return cp[i].val < cp[j].val
	})
	var totalW float64
	for _, s := range cp {
		totalW += s.w
	}
	if totalW <= 0 {
		return cp[len(cp)-1].val
	}
	target := totalW * (pct / 100.0)
	var acc float64
	for _, s := range cp {
		acc += s.w
		if acc >= target {
			return s.val
		}
	}
	return cp[len(cp)-1].val
}

func scoreObserverWindow(tr *simTrajectory, allFrames []simObserverFrame, startMs, endMs float64) simWindowMetrics {
	var win []simObserverFrame
	for _, f := range allFrames {
		if f.tMs >= startMs && f.tMs <= endMs {
			win = append(win, f)
		}
	}
	if len(win) < 2 {
		return simWindowMetrics{}
	}

	// Fit optimal constant lag shift for this window so pure constant latency scores ~0 cm.
	bestLag := simBaseCushionMs
	bestRms := math.MaxFloat64
	for lag := 20.0; lag <= 260.0; lag += 2.0 {
		var sq float64
		for _, f := range win {
			tp, _, _ := tr.sample(f.tMs - lag)
			d := f.posCm - tp
			sq += d * d
		}
		if sq < bestRms {
			bestRms = sq
			bestLag = lag
		}
	}
	for lag := bestLag - 2.0; lag <= bestLag+2.0; lag += 0.5 {
		if lag < 0 {
			continue
		}
		var sq float64
		for _, f := range win {
			tp, _, _ := tr.sample(f.tMs - lag)
			d := f.posCm - tp
			sq += d * d
		}
		if sq < bestRms {
			bestRms = sq
			bestLag = lag
		}
	}

	allErrs := make([]float64, 0, len(win))
	fightErrs := make([]float64, 0, len(win)/2)
	teleports := 0
	adaptSum := 0.0
	adaptMin := math.MaxFloat64
	adaptMax := 0.0
	for i, f := range win {
		tp, _, inFight := tr.sample(f.tMs - bestLag)
		errCm := math.Abs(f.posCm - tp)
		allErrs = append(allErrs, errCm)
		if inFight {
			fightErrs = append(fightErrs, errCm)
		}
		if i > 0 && math.Abs(f.posCm-win[i-1].posCm) > simTeleportJumpCm {
			teleports++
		}
		adaptSum += f.adaptiveExtraMs
		if f.adaptiveExtraMs < adaptMin {
			adaptMin = f.adaptiveExtraMs
		}
		if f.adaptiveExtraMs > adaptMax {
			adaptMax = f.adaptiveExtraMs
		}
	}

	return simWindowMetrics{
		aimErrP95Cm:      percentileFloat(allErrs, 95.0),
		aimErrFightP95Cm: percentileFloat(fightErrs, 95.0),
		teleportPct:      float64(teleports) * 100.0 / float64(len(win)-1),
		bestLagMs:        bestLag,
		adaptiveAvgMs:    adaptSum / float64(len(win)),
		adaptiveMinMs:    adaptMin,
		adaptiveMaxMs:    adaptMax,
	}
}

// evaluateSavedMoveTimeline replays captured real-wire arrivals through the EU Server State Machine
// (with real SavedMove step-delta integration & authoritative reconciliation) and the Team A
// 120 FPS Playout-Buffered Adaptive Observer for a given SavedMove redundancy depth K.
func evaluateSavedMoveTimeline(
	tr *simTrajectory,
	arrivals []simArrival,
	serverTickMs float64,
	durationMs float64,
	savedK int,
) (
	metrics simWindowMetrics,
	healPct float64,
	discardedOOO int,
	sub130OOO int,
	frames []simObserverFrame,
) {
	sorted := make([]simArrival, len(arrivals))
	copy(sorted, arrivals)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].arrivalMs < sorted[j].arrivalMs
	})

	// Count OOO inversions strictly within shaped <=130B ServerMove packets (excluding >130B reload bypass & 75B RTT ping probes).
	highestSub130 := -1
	for _, a := range sorted {
		if a.isPing75 {
			continue
		}
		if a.pktBytes <= 130 {
			if a.seq <= highestSub130 {
				sub130OOO++
			} else {
				highestSub130 = a.seq
			}
		}
	}

	// 1. EU Dedicated Server State Machine (27ms 37Hz or 41ms 24Hz)
	// Integrates serverPos via real step deltas dPos = tr.pos[m] - tr.pos[m-1] over accepted/replayed
	// moves m in [max(highestSeq+1, a.seq-effectiveK) .. a.seq], with bounded alpha=0.35 authoritative
	// reconciliation so losing >savedK steps produces real unhealed trajectory drift!
	highestSeq := -1
	serverPos := tr.posAtMs[0]
	serverVel := tr.velAtMs[0]
	lastFreshSnapMs := -1.0
	missingSteps := 0
	healedSteps := 0

	var snapshots []simServerSnapshot
	arrIdx := 0
	numServerTicks := int(math.Ceil((durationMs + 350.0) / serverTickMs))
	for tk := 0; tk <= numServerTicks; tk++ {
		snapTimeMs := float64(tk) * serverTickMs
		acceptedAny := false
		for arrIdx < len(sorted) && sorted[arrIdx].arrivalMs <= snapTimeMs {
			a := sorted[arrIdx]
			arrIdx++
			// 75B RTT ping-echo packets are network probe responses, not UE4 ServerMove bundles.
			if a.isPing75 {
				continue
			}
			// Sequence Rejection Law: late out-of-order packets (seq <= highestSeq) are discarded!
			if a.seq <= highestSeq {
				discardedOOO++
				continue
			}

			truePos, moveVel, _ := tr.sample(float64(a.seq) * simTickMs)
			if highestSeq < 0 {
				serverPos = truePos
				serverVel = moveVel
			} else {
				effectiveK := savedK
				if a.ackedAtTx >= 0 {
					if span := a.seq - a.ackedAtTx; span < effectiveK {
						effectiveK = span
					}
				}
				if effectiveK < 1 {
					effectiveK = 1
				}
				if effectiveK > savedK {
					effectiveK = savedK
				}

				startM := highestSeq + 1
				bundleFloor := a.seq - effectiveK
				unhealedSteps := 0
				if bundleFloor > startM {
					unhealedSteps = bundleFloor - startM
					startM = bundleFloor
				}

				if a.seq > highestSeq+1 {
					for m := highestSeq + 1; m < a.seq; m++ {
						var matchedStep *simMoveStep
						for idxSm := range a.savedMoves {
							if a.savedMoves[idxSm].seq == m {
								matchedStep = &a.savedMoves[idxSm]
								break
							}
						}
						if matchedStep != nil && matchedStep.isPing75 {
							continue
						}
						missingSteps++
						if m >= startM && matchedStep != nil {
							healedSteps++
						}
					}
				}

				// Integrate step deltas for each replayed/accepted move m in [startM .. a.seq].
				for m := startM; m <= a.seq; m++ {
					if m <= 0 {
						continue
					}
					pCur, _, _ := tr.sample(float64(m) * simTickMs)
					pPrev, _, _ := tr.sample(float64(m-1) * simTickMs)
					serverPos += pCur - pPrev
				}

				// Bounded server authoritative reconciliation (alpha = 0.35 pull toward truePos when unhealed drift exists).
				if unhealedSteps > 0 || math.Abs(serverPos-truePos) > 1e-6 {
					serverPos += 0.35 * (truePos - serverPos)
				}
				serverVel = moveVel
			}

			highestSeq = a.seq
			acceptedAny = true
		}

		freshGapMs := 0.0
		if acceptedAny {
			if lastFreshSnapMs >= 0 {
				freshGapMs = snapTimeMs - lastFreshSnapMs
			}
			lastFreshSnapMs = snapTimeMs
		}
		clientGenMs := 0.0
		if highestSeq >= 0 {
			clientGenMs = float64(highestSeq) * simTickMs
		}
		snapshots = append(snapshots, simServerSnapshot{
			snapTimeMs:  snapTimeMs,
			clientGenMs: clientGenMs,
			posCm:       serverPos,
			velCmS:      serverVel,
			seq:         highestSeq,
			acceptedAny: acceptedAny,
			freshGapMs:  freshGapMs,
		})
	}

	if missingSteps > 0 {
		healPct = float64(healedSteps) * 100.0 / float64(missingSteps)
	}

	// 2. Team A Clean 120 FPS Playout-Buffered Adaptive Observer
	// Maintains a rolling 3.5s window of freshnessGapMs and computes p95FreshGapMs -> adaptiveExtraMs
	// on a realistic 350ms jitter-buffer control cadence.
	// Active playout cushion = 52ms + adaptiveExtraMs:
	//   - When fresh client/server states arrive before playoutClientT overtakes last.clientGenMs,
	//     the interpolation buffer has NOT run dry and reconstructs smooth sub-tick motion (steady rhythms fade!).
	//   - ONLY when a wire silence hole + delay outruns effectiveCushionMs does the buffer starve into
	//     dead-reckoning extrapolation and then snap when the flush burst lands!
	type freshGapRec struct {
		tMs   float64
		gapMs float64
	}
	type bufferedState struct {
		clientGenMs float64
		snapTimeMs  float64
		posCm       float64
		velCmS      float64
		seq         int
	}

	var freshWin []freshGapRec
	var playoutBuf []bufferedState
	adaptiveExtraMs := 0.0
	lastAdaptUpdateMs := -1000.0
	snapCursor := -1

	evalStartMs := 400.0
	evalEndMs := durationMs - 200.0
	frames = make([]simObserverFrame, 0, int((evalEndMs-evalStartMs)/simObserverDtMs)+2)

	for frameT := evalStartMs; frameT <= evalEndMs; frameT += simObserverDtMs {
		// Ingest all server snapshots that have arrived by frameT.
		for snapCursor+1 < len(snapshots) && snapshots[snapCursor+1].snapTimeMs <= frameT {
			snapCursor++
			s := snapshots[snapCursor]
			if !s.acceptedAny || s.seq < 0 {
				continue
			}
			// Append fresh server state to client-timeline playout buffer.
			if len(playoutBuf) == 0 || s.clientGenMs > playoutBuf[len(playoutBuf)-1].clientGenMs {
				playoutBuf = append(playoutBuf, bufferedState{
					clientGenMs: s.clientGenMs,
					snapTimeMs:  s.snapTimeMs,
					posCm:       s.posCm,
					velCmS:      s.velCmS,
					seq:         s.seq,
				})
			} else {
				playoutBuf[len(playoutBuf)-1] = bufferedState{
					clientGenMs: s.clientGenMs,
					snapTimeMs:  s.snapTimeMs,
					posCm:       s.posCm,
					velCmS:      s.velCmS,
					seq:         s.seq,
				}
			}

			// Update rolling 3.5s freshnessGapMs window and step adaptiveExtraMs on realistic 350ms control cadence.
			if s.freshGapMs > 0 {
				freshWin = append(freshWin, freshGapRec{tMs: s.snapTimeMs, gapMs: s.freshGapMs})
				cutoff := s.snapTimeMs - 3500.0
				trim := 0
				for trim < len(freshWin) && freshWin[trim].tMs < cutoff {
					trim++
				}
				if trim > 0 {
					freshWin = freshWin[trim:]
				}
				if len(freshWin) >= 4 && s.snapTimeMs-lastAdaptUpdateMs >= 250.0 {
					lastAdaptUpdateMs = s.snapTimeMs
					ws := make([]weightedSample, len(freshWin))
					for k, rec := range freshWin {
						ageMs := s.snapTimeMs - rec.tMs
						if ageMs < 0 {
							ageMs = 0
						}
						ws[k] = weightedSample{val: rec.gapMs, w: math.Exp(-ageMs / 650.0)}
					}
					p95FreshGapMs := weightedPercentile(ws, 95.0)
					targetExtra := math.Max(0.0, math.Min(simAdaptiveMaxMs, (p95FreshGapMs-serverTickMs*1.35)*0.82))
					if targetExtra > adaptiveExtraMs {
						adaptiveExtraMs += 0.24 * (targetExtra - adaptiveExtraMs)
					} else {
						adaptiveExtraMs += 0.16 * (targetExtra - adaptiveExtraMs)
					}
				}
			}
		}

		effectiveCushionMs := simBaseCushionMs + adaptiveExtraMs
		playoutClientT := frameT - effectiveCushionMs
		if playoutClientT < 0 {
			playoutClientT = 0
		}

		var obsPos float64
		if len(playoutBuf) == 0 {
			obsPos = tr.posAtMs[0]
		} else {
			last := playoutBuf[len(playoutBuf)-1]
			if playoutClientT <= last.clientGenMs {
				// Playout buffer has NOT run dry: smoothly interpolate between buffered client/server states!
				idx := sort.Search(len(playoutBuf), func(k int) bool {
					return playoutBuf[k].clientGenMs > playoutClientT
				}) - 1
				if idx < 0 {
					obsPos = playoutBuf[0].posCm
				} else if idx+1 < len(playoutBuf) {
					b0 := playoutBuf[idx]
					b1 := playoutBuf[idx+1]
					dt := b1.clientGenMs - b0.clientGenMs
					alpha := 0.0
					if dt > 0 {
						alpha = (playoutClientT - b0.clientGenMs) / dt
					}
					obsPos = b0.posCm*(1.0-alpha) + b1.posCm*alpha
				} else {
					obsPos = last.posCm
				}
			} else {
				// Playout buffer STARVED (wire hole + delay exceeded effectiveCushionMs = 52ms + adaptiveExtraMs)!
				// Observer dead-reckons with velocity decay until the delayed burst lands and snaps it back!
				staleSec := math.Min(playoutClientT-last.clientGenMs, 140.0) / 1000.0
				obsPos = last.posCm + last.velCmS*staleSec*0.72
			}
		}

		_, _, inFight := tr.sample(playoutClientT)
		frames = append(frames, simObserverFrame{
			tMs:             frameT,
			posCm:           obsPos,
			inFight:         inFight,
			adaptiveExtraMs: adaptiveExtraMs,
		})
	}

	metrics = scoreObserverWindow(tr, frames, evalStartMs, evalEndMs)
	return metrics, healPct, discardedOOO, sub130OOO, frames
}

// runSavedMoveSimulationForTicks executes one N-tick 60Hz PUBG run through the REAL ImpairmentController.
func runSavedMoveSimulationForTicks(
	sc simScenario,
	serverLabel string,
	serverTickMs float64,
	tr *simTrajectory,
	totalTicks int,
	forceStepSlowMorphs bool,
) simResult {
	durationMs := float64(totalTicks) * simTickMs

	var mu sync.Mutex
	sentMap := make(map[int]simSentPacket, totalTicks)
	arrivals := make([]simArrival, 0, totalTicks)

	// Bidirectional Download ACK & Snapshot telemetry using per-packet monotonic slices (ZERO map overwrite!).
	var downMu sync.Mutex
	ackSentAt := make([]float64, 0, totalTicks)
	ackDelaysMs := make([]float64, 0, totalTicks)
	snapSentAt := make([]float64, 0, totalTicks)
	snapDelaysMs := make([]float64, 0, totalTicks)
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
		for {
			cur := serverLiveHighestSeq.Load()
			if int64(seq) <= cur || serverLiveHighestSeq.CompareAndSwap(cur, int64(seq)) {
				break
			}
		}
	}

	onDownEmit := func(pkt []byte) {
		if len(pkt) < 36 {
			return
		}
		arrMs := relMs()
		if len(pkt) <= 55 {
			// 36B Download ACK: bytes [28:32] = unique ackIdx, bytes [32:36] = acked upload seq
			ackIdx := int(binary.BigEndian.Uint32(pkt[28:32]))
			ackedSeq := int(binary.BigEndian.Uint32(pkt[32:36]))
			downMu.Lock()
			if ackIdx >= 0 && ackIdx < len(ackSentAt) {
				d := arrMs - ackSentAt[ackIdx]
				if d < 0 {
					d = 0
				}
				ackDelaysMs = append(ackDelaysMs, d)
			}
			downMu.Unlock()
			for {
				cur := clientLastAckedSeq.Load()
				if int64(ackedSeq) <= cur || clientLastAckedSeq.CompareAndSwap(cur, int64(ackedSeq)) {
					break
				}
			}
		} else if len(pkt) >= 200 {
			snapIdx := int(binary.BigEndian.Uint32(pkt[28:32]))
			downMu.Lock()
			if snapIdx >= 0 && snapIdx < len(snapSentAt) {
				d := arrMs - snapSentAt[snapIdx]
				if d < 0 {
					d = 0
				}
				snapDelaysMs = append(snapDelaysMs, d)
			}
			downMu.Unlock()
		}
	}

	ctrl := NewImpairmentController(onUpEmit, onDownEmit, nil)
	defer ctrl.Stop()
	ctrl.ApplyConfig(sc.cfg)

	steps := make([]simMoveStep, totalTicks)
	for i := 0; i < totalTicks; i++ {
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
	downPing75 := makeFakeIPv4Packet(17, 10687, 50000, 47) // 75B ping probe

	ticker := time.NewTicker(simTickDur)
	defer ticker.Stop()

	for i := 0; i < totalTicks; i++ {
		if i > 0 {
			<-ticker.C
		}
		// For slow 6-18s morphs during short 6.0s sweeps, exercise all 3 phases via real rotateMorphPhase
		// (preserving the Double-Drop Glue Guard!). Buffer-Trap morphs rotate on their own real 1.6-5.0s timer!
		if forceStepSlowMorphs && sc.cfg.MorphMode && !isBufferTrapStyle(sc.cfg.MorphStyle) && (i == 120 || i == 240) {
			ctrl.mu.RLock()
			gen := ctrl.timerGen
			ctrl.mu.RUnlock()
			ctrl.rotateMorphPhase(gen)
		}

		st := steps[i]
		if st.isShoot {
			shootSent++
		}
		if st.isReload {
			reloadSent++
		}

		ackedNow := int(clientLastAckedSeq.Load())
		startSeq := i - 12
		if ackedNow >= 0 && ackedNow+1 < startSeq {
			startSeq = i - simMaxSavedMoves
		}
		if startSeq < 0 {
			startSeq = 0
		}
		bundle := steps[startSeq : i+1]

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
			snapPkt := makeFakeIPv4Packet(17, 10687, 50000, 232) // 260B Download world snapshot
			downMu.Lock()
			ackIdx := len(ackSentAt)
			ackSentAt = append(ackSentAt, relMs())
			snapIdx := len(snapSentAt)
			snapSentAt = append(snapSentAt, relMs())
			downMu.Unlock()
			binary.BigEndian.PutUint32(ackPkt[28:32], uint32(ackIdx))
			binary.BigEndian.PutUint32(ackPkt[32:36], uint32(srvHigh))
			binary.BigEndian.PutUint32(snapPkt[28:32], uint32(snapIdx))

			ctrl.Download.SubmitWithEpoch(ackPkt, cfg, pulse, ep)
			ctrl.Download.SubmitWithEpoch(snapPkt, cfg, pulse, ep)
			if i%25 == 0 {
				ctrl.Download.SubmitWithEpoch(downPing75, cfg, pulse, ep)
			}
		}

		if i > 0 && i%60 == 0 {
			_ = ctrl.SnapshotStats(true)
		}
	}

	time.Sleep(220 * time.Millisecond)
	finalStats := ctrl.SnapshotStats(true)

	mu.Lock()
	captured := make([]simArrival, len(arrivals))
	copy(captured, arrivals)
	mu.Unlock()

	downMu.Lock()
	capturedAckDelays := make([]float64, len(ackDelaysMs))
	copy(capturedAckDelays, ackDelaysMs)
	capturedSnapDelays := make([]float64, len(snapDelaysMs))
	copy(capturedSnapDelays, snapDelaysMs)
	downMu.Unlock()

	metricsK6, healK6, oooDisc, sub130OOO, framesK6 := evaluateSavedMoveTimeline(
		tr, captured, serverTickMs, durationMs, simDefaultSavedK,
	)
	metricsK12, healK12, _, _, _ := evaluateSavedMoveTimeline(
		tr, captured, serverTickMs, durationMs, 12,
	)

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

	totalLossPct := float64(totalTicks-len(seenUnique)) * 100.0 / float64(totalTicks)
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
	downSnapAvg := 0.0
	if len(capturedSnapDelays) > 0 {
		for _, d := range capturedSnapDelays {
			downSnapAvg += d
		}
		downSnapAvg /= float64(len(capturedSnapDelays))
	}

	return simResult{
		scenarioName:       sc.name,
		serverLabel:        serverLabel,
		serverTickMs:       serverTickMs,
		aimErrP95Cm:        metricsK6.aimErrP95Cm,
		aimErrFightP95Cm:   metricsK6.aimErrFightP95Cm,
		aimErrP95K12Cm:     metricsK12.aimErrP95Cm,
		teleportPct:        metricsK6.teleportPct,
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
		downSnapAddedAvgMs: downSnapAvg,
		bestLagMs:          metricsK6.bestLagMs,
		adaptiveExtraAvgMs: metricsK6.adaptiveAvgMs,
		frames:             framesK6,
	}
}

func runSavedMoveSimulation(sc simScenario, serverLabel string, serverTickMs float64, tr *simTrajectory) simResult {
	return runSavedMoveSimulationForTicks(sc, serverLabel, serverTickMs, tr, simDefaultTicks, true)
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
			name: "Heavy >100ms Drop Probe (140/140 ALL UDP)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 140, PulseOffMs: 140, PulseJitterMs: 12,
				PresetId: "probe_140_all", PresetName: "140ms K6 vs K12 Probe",
			},
		},
	}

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
		t.Logf("[HISTORY %s] %-44s | AimP95=%5.1fcm(K12=%5.1fcm) FightP95=%5.1fcm | Tele=%4.1f%% | HealK6=%5.1f%%(K12=%5.1f%%) OOO=%3d(sub130=%2d) | Loss=%4.1f%% | Shoot=%.0f%%(+%.1fms) | Rld=%.0f%%(pk+%.1fms) | OutHole=%3dms Clump=%4.1f/s",
			r.serverLabel, r.scenarioName, r.aimErrP95Cm, r.aimErrP95K12Cm, r.aimErrFightP95Cm, r.teleportPct,
			r.savedMoveHealPct, r.savedMoveHealK12, r.serverDiscardedOOO, r.sub130OooDiscards, r.totalLossPct,
			r.shootPassPct, r.shootAddedAvgMs, r.reloadPassPct, r.reloadPeakMs,
			r.outUpMaxHoleMs, r.outUpClumpPerSec)
	}

	normal := results[0]
	v23p10 := results[1]
	v23p6 := results[2]
	probe140 := results[3]

	// 1. Normal MUST have 0% loss and near-zero AimErrFightP95Cm.
	if normal.totalLossPct > 0.1 {
		t.Errorf("Normal baseline expected 0%% loss, got %.1f%%", normal.totalLossPct)
	}
	if normal.aimErrFightP95Cm > 5.0 {
		t.Errorf("Normal baseline expected near-zero AimErrFightP95Cm (<=5cm), got %.1fcm", normal.aimErrFightP95Cm)
	}

	// 2. Pack v23 #10 (<85B 115/115 + 52ms Swap) MUST show high SavedMoveHealPct + OOO discards
	//    and low AimErrFightP95Cm during scoped-in ADS fights.
	if v23p10.savedMoveHealPct < 70.0 || v23p10.serverDiscardedOOO < 15 {
		t.Errorf("Pack v23 #10 expected SavedMoveHealPct>=70%% & serverDiscardedOOO>=15, got heal=%.1f%% disc=%d",
			v23p10.savedMoveHealPct, v23p10.serverDiscardedOOO)
	}
	if v23p10.aimErrFightP95Cm > 12.0 {
		t.Errorf("Pack v23 #10 expected low scoped-in AimErrFightP95Cm (<=12cm), got %.1fcm", v23p10.aimErrFightP95Cm)
	}

	// 3. Pack v23 #6 (0%-Loss Bimodal OOO) MUST show high SavedMoveHealPct + heavy OOO discards and low FightP95.
	if v23p6.savedMoveHealPct < 80.0 || v23p6.serverDiscardedOOO < 60 {
		t.Errorf("Pack v23 #6 expected SavedMoveHealPct>=80%% & serverDiscardedOOO>=60, got heal=%.1f%% disc=%d",
			v23p6.savedMoveHealPct, v23p6.serverDiscardedOOO)
	}
	if v23p6.aimErrFightP95Cm > 12.0 {
		t.Errorf("Pack v23 #6 expected low AimErrFightP95Cm (<=12cm), got %.1fcm", v23p6.aimErrFightP95Cm)
	}

	// 4. Real SavedMove Unhealed-Step Drift: on 140ms (>100ms) losses, K=6 MUST physically differ from K=12!
	if probe140.savedMoveHealK12 <= probe140.savedMoveHealPct+5.0 {
		t.Errorf("Expected K=12 heal to exceed K=6 heal on 140ms drops, got K6=%.1f%% K12=%.1f%%",
			probe140.savedMoveHealPct, probe140.savedMoveHealK12)
	}
	if math.Abs(probe140.aimErrP95Cm-probe140.aimErrP95K12Cm) < 0.3 {
		t.Errorf("Expected K=6 and K=12 AimErrP95Cm to physically differ on 140ms unhealed drops, got K6=%.2fcm K12=%.2fcm",
			probe140.aimErrP95Cm, probe140.aimErrP95K12Cm)
	}

	// 5. Reload (>130B) MUST stay 100% pass and <= 2.5ms on all MaxPacketBytes=130 presets!
	for _, r := range []simResult{normal, v23p10, v23p6} {
		if r.reloadPassPct < 99.9 || r.reloadPeakMs > 2.5 {
			t.Errorf("%s violated >130B reload protection: pass=%.1f%% peak=%.1fms", r.scenarioName, r.reloadPassPct, r.reloadPeakMs)
		}
	}
}

func TestSavedMoveAntiFade24sBufferTrap(t *testing.T) {
	// 100% REAL-TIME 24.0-second (1,440 ticks @ 60Hz) parallel comparison on Fast 27ms (37 Hz) server!
	// Proves:
	//   1) Steady flat rhythm sees adaptiveExtraMs climb & stay >= 38ms so Late (12..18s) FightP95 FADES below Early (1..6s)!
	//   2) buffer_trap_clump (#9) & buffer_trap_hybrid (#10) pull adaptiveExtraMs back down during every 1.6-2.2s Tight-Bait
	//      and maintain strong Late-window AimErrFightP95Cm without fading!
	tr := buildSimTrajectoryForMs(24000)

	scenarios := []simScenario{
		{
			name: "Steady Flat Rhythm (74/64 ±4ms 0%-Loss Clump)",
			cfg: Config{
				Enabled: true, BufferStall: true, StallKeepLatest: 0, FlushReverse: false, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 74, PulseOffMs: 64, PulseJitterMs: 4,
				PresetId: "steady_flat_clump", PresetName: "Steady Flat 74/64",
			},
			expectNo130: true,
		},
		{
			name: "Pack v24 #9: buffer_trap_clump (0%-Loss Anti-Fade)",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: true, FlushReverse: false, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				MorphMode: true, MorphStyle: "buffer_trap_clump",
				PresetId: "strong_ooo_0loss", PresetName: "0%-Loss Buffer-Trap ★",
			},
			expectNo130: true,
		},
		{
			name: "Pack v24 #10: buffer_trap_hybrid (Split-Clump Anti-Fade)",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false, FlushReverse: false, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, SplitOooDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				MorphMode: true, MorphStyle: "buffer_trap_hybrid",
				PresetId: "all_traffic_195", PresetName: "Buffer-Trap Hybrid ★",
			},
			expectNo130: true,
		},
	}

	results := make([]simResult, len(scenarios))
	var wg sync.WaitGroup
	for idx, sc := range scenarios {
		wg.Add(1)
		go func(i int, s simScenario) {
			defer wg.Done()
			results[i] = runSavedMoveSimulationForTicks(s, "Fast 27ms (37Hz)", 27.0, tr, simAntiFadeTicks, false)
		}(idx, sc)
	}
	wg.Wait()

	t.Logf("\n=== 24-SECOND REAL-TIME ANTI-FADE PROOF (1,440 Ticks @ 60Hz, Fast 27ms Server) ===")
	t.Logf("%-56s | %10s | %10s | %10s | %22s | %7s | %7s | %7s",
		"Scenario", "Early 1-6s", "Late 12-18s", "Late 12-23s", "Late Adapt(min/avg/max)", "Tele%", "Ping75", "RldPk")
	t.Logf("%s", "---------------------------------------------------------------------------------------------------------------------------------------------------------")

	var earlyM, late18M, late23M [3]simWindowMetrics
	for i, r := range results {
		earlyM[i] = scoreObserverWindow(tr, r.frames, 1000.0, 6000.0)
		late18M[i] = scoreObserverWindow(tr, r.frames, 12000.0, 18000.0)
		late23M[i] = scoreObserverWindow(tr, r.frames, 12000.0, 23500.0)
		t.Logf("%-56s | %7.1f cm | %8.1f cm | %8.1f cm | %4.1f / %4.1f / %4.1f ms  | %5.1f%% | %5.1fms | %5.1fms",
			r.scenarioName,
			earlyM[i].aimErrFightP95Cm,
			late18M[i].aimErrFightP95Cm,
			late23M[i].aimErrFightP95Cm,
			late23M[i].adaptiveMinMs,
			late18M[i].adaptiveAvgMs,
			late23M[i].adaptiveMaxMs,
			late23M[i].teleportPct,
			r.pingEchoAddedMs,
			r.reloadPeakMs,
		)
		if r.pingEchoAddedMs > 1.5 {
			t.Errorf("%s violated 73-77B ping fast-lane: Ping75=%.2fms > 1.5ms", r.scenarioName, r.pingEchoAddedMs)
		}
		if r.reloadPassPct < 99.9 || r.reloadPeakMs > 2.5 {
			t.Errorf("%s violated >130B reload protection: pass=%.1f%% pk=%.2fms", r.scenarioName, r.reloadPassPct, r.reloadPeakMs)
		}
	}

	// 1. Steady Flat Rhythm MUST see adaptiveExtraMs climb and stay >= 38ms in Late (12..18s),
	//    and its Late-window FightP95 MUST fade lower than Early-window FightP95!
	if late18M[0].adaptiveAvgMs < 38.0 {
		t.Errorf("Steady Flat Rhythm expected Late (12-18s) adaptiveAvgMs >= 38ms, got %.1fms", late18M[0].adaptiveAvgMs)
	}
	if late18M[0].aimErrFightP95Cm >= earlyM[0].aimErrFightP95Cm {
		t.Errorf("Steady Flat Rhythm expected Late FightP95 (%.1fcm) < Early FightP95 (%.1fcm) due to playout buffer absorption!",
			late18M[0].aimErrFightP95Cm, earlyM[0].aimErrFightP95Cm)
	}

	// 2. Both buffer_trap_clump (#9) and buffer_trap_hybrid (#10) MUST pull adaptiveExtraMs back down
	//    during Bait windows (min < steady min AND Bait-to-Ambush swing >= 14ms)
	//    AND beat steady flat rhythm's faded Late-window FightP95!
	for _, idx := range []int{1, 2} {
		swing := late23M[idx].adaptiveMaxMs - late23M[idx].adaptiveMinMs
		if late23M[idx].adaptiveMinMs >= late23M[0].adaptiveMinMs || swing < 14.0 {
			t.Errorf("%s failed to shrink adaptive buffer during Bait: min=%.1fms (steady min=%.1fms) swing=%.1fms",
				results[idx].scenarioName, late23M[idx].adaptiveMinMs, late23M[0].adaptiveMinMs, swing)
		}
		if late18M[idx].aimErrFightP95Cm <= late18M[0].aimErrFightP95Cm && late23M[idx].aimErrFightP95Cm <= late23M[0].aimErrFightP95Cm {
			t.Errorf("%s expected Late FightP95 (12-18s=%.1fcm, 12-23s=%.1fcm) > Steady Flat faded Late (12-18s=%.1fcm, 12-23s=%.1fcm)",
				results[idx].scenarioName, late18M[idx].aimErrFightP95Cm, late23M[idx].aimErrFightP95Cm,
				late18M[0].aimErrFightP95Cm, late23M[0].aimErrFightP95Cm)
		}
	}
}

func TestSavedMoveExploratorySweep(t *testing.T) {
	tr := buildSimTrajectory()

	scenarios := []simScenario{
		{
			name: "0. Normal (Baseline)",
			cfg: Config{
				Enabled: false, UdpOnly: true, Direction: "upload", PreserveOrder: true,
				PresetId: "normal", PresetName: "Normal",
			},
			expectNo130: true,
		},
		{
			name: "Ref: Pack v23 #10 (<85B 115/115 + 52ms Swap)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				SplitHoldMinBytes: 85, SplitOooDelayMs: 52,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 115, PulseOffMs: 115, PulseJitterMs: 18,
				PresetId: "v23_10_ref", PresetName: "v23 #10 Ref",
			},
			expectNo130: true,
		},
		{
			name: "Ref: Pack v23 #6 (0%-Loss Bimodal OOO)",
			cfg: Config{
				Enabled: true, BimodalJitter: true, JitterMs: 52, SpikeProbPercent: 48.0, MaxAddedDelayMs: 60,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				PresetId: "v23_6_ref", PresetName: "v23 #6 Ref",
			},
			expectNo130: true,
		},
		// === PACK v24 ALL 10 PRESETS (#1..#10) ===
		{
			name: "#1 OLD WINNER: Pack v14 #4 Classic Morph (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "classic",
				PresetId: "classic_v14_4_exact", PresetName: "OLD v14 #4 Morph ★",
			},
			expectNo130: true,
		},
		{
			name: "#2 OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "pure0ms", MorphOnScalePct: 122, MorphOffScalePct: 122,
				PresetId: "classic_v15_6_locked", PresetName: "OLD v15 #6 1.22x ★",
			},
			expectNo130: true,
		},
		{
			name: "#3 OLD WINNER: Exact Pack v8 #7 (75/165 ALL)",
			cfg: Config{
				Enabled: true, Blackout: true, UdpOnly: true, MaxPacketBytes: 0,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 75, PulseOffMs: 165, PulseJitterMs: 30,
				PresetId: "classic_v8_7_exact", PresetName: "OLD v8 #7 75/165 ★",
			},
		},
		{
			name: "#4 OLD WINNER: Pack v18 #7 Split Morph (<=130B, 34ms)",
			cfg: Config{
				Enabled: true, Blackout: true, FlushReverse: true, FlushTailDelayMs: 34,
				SplitHoldMinBytes: 85, SplitFirstFast: false, UdpOnly: true, MaxPacketBytes: 130,
				Direction: "upload", PreserveOrder: false, ServerAdaptive: false,
				MorphMode: true, MorphStyle: "split_morph", MorphMinSec: 6, MorphMaxSec: 10,
				PresetId: "smooth_desync_med", PresetName: "OLD v18 #7 Split ★",
			},
			expectNo130: true,
		},
		{
			name: "#5 NEW: 0%-Loss Double-Beat Clump 62/36/68/74",
			cfg: Config{
				Enabled: true, BufferStall: true, StallKeepLatest: 0, FlushReverse: false, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 62, DoubleTapGapMs: 36, DoubleTapOn2Ms: 68, PulseOffMs: 74, PulseJitterMs: 12,
				PresetId: "new_inorder_dtap_clump", PresetName: "0%-Loss DBeat 62/68",
			},
			expectNo130: true,
		},
		{
			name: "#6 NEW: 0%-Loss Velocity Snap-Wave 125ms/52ms",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: false,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				WavePeriodMs: 125, WavePeakMs: 52, WaveShape: "sawtooth", MaxAddedDelayMs: 54,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false,
				PresetId: "new_snap_wave_0loss", PresetName: "0%-Loss SnapWave 52",
			},
			expectNo130: true,
		},
		{
			name: "#7 NEW: BiDir Clump 74/58 + Dn 32-55B ACK Jit ★",
			cfg: Config{
				Enabled: true, BufferStall: true, StallKeepLatest: 0, FlushReverse: false, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "both", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 74, PulseOffMs: 58, PulseJitterMs: 12,
				AsymmetricMode: true, DownMinPacketBytes: 32, DownMaxPacketBytes: 55,
				DownLatencyMs: 24, DownJitterMs: 20, DownLossPercent: 0.0, MaxAddedDelayMs: 64,
				PresetId: "jiggle_clump", PresetName: "BiDir Clump+ACK ★",
			},
			expectNo130: true,
		},
		{
			name: "#8 NEW: In-Order Split-Burst 92/96 ★ (Shot #1 First)",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false, FlushReverse: false, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, SplitOooDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				PulseOnMs: 92, PulseOffMs: 96, PulseJitterMs: 18,
				PresetId: "fast_micro_hitch", PresetName: "In-Order Split 92/96 ★",
			},
			expectNo130: true,
		},
		{
			name: "#9 NEW: 0%-Loss Buffer-Trap Staccato Clump ★",
			cfg: Config{
				Enabled: true, Blackout: false, BufferStall: true, FlushReverse: false, FlushTailDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				MorphMode: true, MorphStyle: "buffer_trap_clump",
				PresetId: "strong_ooo_0loss", PresetName: "0%-Loss Buffer-Trap ★",
			},
			expectNo130: true,
		},
		{
			name: "#10 NEW: Buffer-Trap Hybrid Split-Clump ★",
			cfg: Config{
				Enabled: true, Blackout: true, BufferStall: false, FlushReverse: false, FlushTailDelayMs: 0,
				SplitHoldMinBytes: 85, SplitFirstFast: false, SplitOooDelayMs: 0,
				UdpOnly: true, MinPacketBytes: 42, MaxPacketBytes: 130, BypassMinBytes: 73, BypassMaxBytes: 77,
				Direction: "upload", PreserveOrder: true, ServerAdaptive: false, SymmetricOnJitter: true,
				MorphMode: true, MorphStyle: "buffer_trap_hybrid",
				PresetId: "all_traffic_195", PresetName: "Buffer-Trap Hybrid ★",
			},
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

		t.Logf("\n=== FIXED-PHYSICS SAVEDMOVE SWEEP (PACK v24 #1-#10 + REFS): %s ===", srv.label)
		t.Logf("%-54s | %7s | %8s | %6s | %7s | %7s | %10s | %6s | %9s | %7s | %7s | %7s | %7s | %9s",
			"Preset / Candidate", "AimP95", "FightP95", "Tele%", "HealK6%", "HealK12", "OOO(<=130)", "Loss%", "Shoot%", "RldPkMs", "Ping75", "OutHole", "Clump/s", "DnACK/Snp")
		t.Logf("%s", "----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------")
		for idx, r := range results {
			t.Logf("%-54s | %5.1fcm | %6.1fcm | %5.1f%% | %6.1f%% | %6.1f%% | %4d(%4d) | %5.1f%% | %4.0f%%(%2.0f) | %5.1fms | %5.1fms | %5dms | %5.1f/s | %4.1f/%4.1f",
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
				r.downAckAddedAvgMs,
				r.downSnapAddedAvgMs,
			)
			if scenarios[idx].expectNo130 {
				if r.reloadPassPct < 99.9 || r.reloadPeakMs > 3.0 {
					t.Errorf("[%s] %s: >130B reload protection violated! pass=%.1f%% pk=%.1fms",
						srv.label, r.scenarioName, r.reloadPassPct, r.reloadPeakMs)
				}
			}
		}

		// Verify Pack v24 #5..#10 invariants:
		// - #5, #6, #7, #9: 0% packet loss
		// - #5..#10: 100% bullet pass, Ping75 <= 1.5ms, <=130B in-order (sub130OooDiscards <= 4)
		// - #7: Download 36B ACKs shaped (>=12ms) while 260B Download snapshots stay <= 1.5ms!
		for idx := 7; idx <= 12; idx++ {
			r := results[idx]
			if r.shootPassPct < 99.9 {
				t.Errorf("[%s] %s expected 100%% 85-130B bullet pass, got %.1f%%", srv.label, r.scenarioName, r.shootPassPct)
			}
			if r.pingEchoAddedMs > 1.5 {
				t.Errorf("[%s] %s expected 75B ping echo <= 1.5ms, got %.2fms", srv.label, r.scenarioName, r.pingEchoAddedMs)
			}
			if r.sub130OooDiscards > 4 {
				t.Errorf("[%s] %s expected in-order <=130B (sub130Ooo <= 4), got %d", srv.label, r.scenarioName, r.sub130OooDiscards)
			}
		}
		for _, zeroLossIdx := range []int{7, 8, 9, 11} {
			r := results[zeroLossIdx]
			if r.totalLossPct > 0.1 {
				t.Errorf("[%s] %s expected 0.0%% loss, got %.1f%%", srv.label, r.scenarioName, r.totalLossPct)
			}
		}
		r7 := results[9] // #7 BiDir Clump + Dn 32-55B ACK Jit
		if r7.downAckAddedAvgMs < 12.0 {
			t.Errorf("[%s] %s expected Download 36B ACK avg delay >= 12ms, got %.1fms", srv.label, r7.scenarioName, r7.downAckAddedAvgMs)
		}
		if r7.downSnapAddedAvgMs > 1.5 {
			t.Errorf("[%s] %s expected Download 260B snapshot avg delay <= 1.5ms, got %.1fms", srv.label, r7.scenarioName, r7.downSnapAddedAvgMs)
		}
	}
	_ = fmt.Sprintf("fixed-physics sweep complete")
}
