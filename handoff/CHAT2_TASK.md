# CHAT 2 STRICT ENGINEERING TASK SPEC — TASK #1 (`SavedMove` 27ms/41ms Simulator + 4 New Wire-Truth Sensors on `main`)

> **STRICT RULES FOR CHAT 2 (READ FIRST — ZERO EXCEPTIONS!):**
> 1. **ROLE:** Pure Task-Focused Heavy-Lifting Coder. Execute EVERY specification below verbatim.
> 2. **ZERO SUBAGENTS:** Do **NOT** call `invoke_subagent`. Run all edits and tests directly yourself.
> 3. **ZERO CREATIVE PRESET / RELEASE DETOURS:**
>    - Do **NOT** modify `SimPresets.BUILT_IN` presets yet (keep all 10 Pack v23 presets + 4 old winners 100% untouched so existing Pack v23 tests stay green).
>    - Do **NOT** touch the `releases` branch and do **NOT** bump `versionCode` / `versionName` or publish an APK yet (Chat 1 will audit this `main` commit + merge GPT 6.3 Astra's selected mechanisms into the single `v1.3.11` APK release in Task #2).
>    - **NEVER** touch `/home/antigravity/cgfxxxnjft/field-net-sim`.
>    - **NEVER** print, log, or commit any secret/keystore/token.
> 4. **DELIVERABLE:** Implement Parts 1, 2, and 3 below, verify all Go `-race` tests and Kotlin unit tests pass 100%, write your exact command receipts & simulation tables into `handoff/CHAT2_RESULT.md`, commit cleanly to `main`, `git push origin main`, and STOP.

---

## PART 1: Plumbing 4 New Privacy-Safe "Wire-Truth" Sensors (Go + Kotlin, Zero IPs/Ports/Payloads!)

### Why
In `v1.3.10`, `Gap U` (`upGapP50Ms` / `upGapP95Ms` in `go-engine/impairment.go:672-683`) measures packets **entering** `ShaperPipe` from TUN *before* dropping/holding/delaying. We need post-shaping **Wire-Truth** telemetry + per-10s Download byte X-Ray + lock-free Down→Up Ping-Echo byte detection + post-shaping Wire-Clump counts, with **ZERO** packet payloads, **ZERO** IPs, and **ZERO** ports.

### 1A. Go Engine (`go-engine/impairment.go`)
1. **Add 6 new JSON fields to `Stats` (`go-engine/impairment.go` right after `DownGapP95Ms`):**
   ```go
   OutUpGapP50Ms      int     `json:"outUpGapP50Ms"`      // v1.3.11 Sensor #4: Post-shaping wire-output median ms gap (Upload)
   OutUpGapP95Ms      int     `json:"outUpGapP95Ms"`      // v1.3.11 Sensor #4: Post-shaping wire-output p95 ms gap (Upload)
   OutUpMaxHoleMs     int     `json:"outUpMaxHoleMs"`     // v1.3.11 Sensor #4: Longest real post-shaping all-UDP silence hole in 10s window (<=600ms)
   OutUpClumpPerSec   float64 `json:"outUpClumpPerSec"`   // v1.3.11 Sensor #7: Post-shaping multi-packet burst rate (packets emitted <=4ms after prior packet)
   TopDownBytes10s    string  `json:"topDownBytes10s"`    // v1.3.11 Sensor #5: Rolling 10s exact top 4 Download UDP byte sizes
   TopEchoBytes       string  `json:"topEchoBytes"`       // v1.3.11 Sensor #6: Lock-free Down->Up (<=8ms, +/-2B, 32..128B) ping-echo byte size spotter
   ```
2. **Add lock-free wire-output & echo fields:**
   - Create a small shared struct:
     ```go
     type pingEchoTracker struct {
         lastDownPacked atomic.Uint64      // (uint64(rxUnixNano) << 8) | uint64(pktLen) for 32..128B download game UDP
         echoExactSizes [257]atomic.Uint64 // histogram of upload byte sizes echoed within <=8ms and +/-2B of download packet
     }
     ```
   - Hold `echoTracker pingEchoTracker` on `ImpairmentController` and pass `&c.echoTracker` into `Upload` and `Download` (`p.echoTracker = &c.echoTracker` in `NewImpairmentController`).
   - Inside `SubmitWithEpoch` when `isUdpGame` and `pktLen >= 32 && pktLen <= 128`:
     - If `!p.isUpload` (Download): if `p.echoTracker != nil`, store `(uint64(nowNs) << 8) | uint64(pktLen)` into `p.echoTracker.lastDownPacked`.
     - If `p.isUpload` (Upload): if `p.echoTracker != nil`, load `packed := p.echoTracker.lastDownPacked.Load()`; unpack `dnLen := int(packed & 0xff)` and `dnNs := int64(packed >> 8)`. If `dnLen >= 32 && nowNs >= dnNs && (nowNs-dnNs) <= 8_000_000` and `pktLen-dnLen >= -2 && pktLen-dnLen <= 2`, increment `p.echoTracker.echoExactSizes[pktLen].Add(1)`.
   - On `ShaperPipe`, add:
     ```go
     lastUdpOutNs    atomic.Int64
     outGapHistMs    [251]atomic.Uint64 // 0..249ms + 250ms+ post-shaping inter-emit gap buckets (<=600ms)
     outMaxHoleMs    atomic.Int64       // max post-shaping inter-emit gap ms in current 10s window (<=600ms)
     outClumpPkts    atomic.Uint64      // cumulative upload game UDP packets emitted <=4ms after prior emitted packet
     outClumpPktsWin atomic.Uint64      // rolling 10s window clump packets
     echoTracker     *pingEchoTracker
     ```
   - Add helper `func (p *ShaperPipe) emitPacket(pkt []byte)` on `ShaperPipe`:
     - If `p.isUpload && isGameUdpPacket(pkt)`:
       - `outNs := time.Now().UnixNano()`
       - `prevOut := p.lastUdpOutNs.Swap(outNs)`
       - If `prevOut > 0 && outNs >= prevOut`:
         - `gapMs := (outNs - prevOut) / 1_000_000`
         - If `gapMs <= 600`:
           - CAS-update `p.outMaxHoleMs` if `gapMs > cur`
           - `b := gapMs; if b > 250 { b = 250 }; p.outGapHistMs[b].Add(1)`
           - `if gapMs <= 4 { p.outClumpPkts.Add(1); p.outClumpPktsWin.Add(1) }`
     - Call `p.emit(pkt)` at the end of `emitPacket`.
   - **CRITICAL:** Replace **ALL** direct calls to `p.emit(...)` inside `ShaperPipe` (`FlushHeldEpoch`, `FlushNowEpoch`, `submitSplitOoo` x2, `SubmitWithEpoch` x5, `drainLoop` x1) with `p.emitPacket(...)` so zero emitted packets bypass the wire-output sensor!
   - Add `consumeOutGapPercentiles(reset bool) (p50 int, p95 int, maxHole int, n uint64)` on `ShaperPipe` (mirroring `consumeGapPercentiles`, reading `outGapHistMs[0..250]` and `outMaxHoleMs.Swap(0)` when `reset == true` or `.Load()` when `reset == false`).
   - Add `ringClump [60]uint64` and `ringLastClump uint64` to `ImpairmentController.updateRollingLossLocked`, tracking `c.Upload.outClumpPkts.Load()`, and append `c%d` to each entry in `formatRecent5sFightLocked`:
     `fmt.Sprintf("%d/%dd(%d/%d/%d/%d%%)dn%dc%d", seen, c.ringUdpDrop[slot], p52, p84, p130, pBig, dn, c.ringClump[slot])`
     *(Note: preserves both `"dn"` and `"%)"` substrings checked by existing tests!)*
   - In `SnapshotStats`:
     - Update `topEchoBytes` via `formatTopFromHistogram(&c.echoTracker.echoExactSizes, 4, false)`.
     - On the `>= 9500ms` 10s window rollover (and non-reset intermediate reads): populate `c.topDownBytes10s = c.Download.formatTopWinSizes(4, reset)`, `c.outUpGapP50Ms, c.outUpGapP95Ms, c.outUpMaxHoleMs, _ = c.Upload.consumeOutGapPercentiles(reset)`, and compute `c.outUpClumpPerSec` (rounded to `0.1/s`, resetting `outClumpPktsWin` on rollover using actual `winSec := now.Sub(c.lastWinResetAt).Seconds()`).
     - Return all 6 new fields in `Stats{...}`.

### 1B. Kotlin Model, Report Formatter & Unit Tests
1. **`app/src/main/java/com/fieldnetsim/app/model/SimModels.kt` (`EngineStats`):**
   - Add `outUpGapP50Ms: Int = 0`, `outUpGapP95Ms: Int = 0`, `outUpMaxHoleMs: Int = 0`, `outUpClumpPerSec: Double = 0.0`, `topDownBytes10s: String = ""`, `topEchoBytes: String = ""` with matching `obj.opt...` defaults in `EngineStats.fromJson` (backward-compatible with older JSON!).
2. **`app/src/main/java/com/fieldnetsim/app/model/QaSessionRecorder.kt`:**
   - Add `echoByteSizes: String = ""` to `PresetTelemetryRecord` (`toJson`, `fromJson`, `onStatsSample` updating via `stats.topEchoBytes.ifBlank { existing.echoByteSizes }`), and in `formatShareableReport` right under `Quiet vs Fight Bytes:`, print `Echo Ping Bytes: [$latestEchoBytes]` whenever non-blank.
   - Add `outUpGapP50Ms: Int = 0`, `outUpGapP95Ms: Int = 0`, `outUpMaxHoleMs: Int = 0`, `outUpClumpPerSec: Double = 0.0`, `topDownBytes10s: String = ""` to `ForensicEntry` (`toJson`, `fromJson`, `onStatsSample`, `recordMarker`).
   - In `formatShareableReport` 10s slice line (around lines `931-941`):
     - If `f.outUpGapP50Ms > 0 || f.outUpMaxHoleMs > 0`, append `" | OutU ${f.outUpGapP50Ms}/${f.outUpGapP95Ms}(max ${f.outUpMaxHoleMs})ms"` (and if `f.outUpClumpPerSec > 0.0`, include `" Clump ${f.outUpClumpPerSec}/s"`).
     - If `f.topDownBytes10s.isNotBlank()`, append `" | DnB[${f.topDownBytes10s}]"`.
3. **Add Unit Tests (`go-engine/impairment_test.go` & `SimModelsTest.kt`):**
   - Go test `TestWireTruthSensorsAndPingEchoPrivacySafe`:
     - Verify `OutUpMaxHoleMs` catches a real `115ms` `ALL-UDP` blackout hole (`>= 95ms`), whereas when `<85B` is dropped (`115ms`) while `95B` packets pass every `33ms`, `OutUpMaxHoleMs` honestly exposes that the true wire hole shrank to `< 65ms`!
     - Verify `OutUpClumpPerSec > 0` when `BufferStall` flushes a held burst of 4+ packets at once.
     - Verify `TopEchoBytes` detects `75B` when `75B` Download packets are followed `3ms` later by `75B` Upload packets, while ignoring unrelated `45B` packets `25ms` later, with ZERO IP/port/payload strings.
   - Kotlin test in `SimModelsTest.kt`: verify `EngineStats.fromJson` + `QaSessionRecorder.formatShareableReport` cleanly parse, persist (`encodeForensics`/`decodeForensics`, `encodeRecords`/`decodeRecords`), and render `Echo Ping Bytes:`, `OutU ...`, and `DnB[...]` with zero IP/port leakage.

---

## PART 2: First-Principles PUBG/UE4 `SavedMove` + Adaptive Observer Tracking Simulator (`go-engine/savedmove_sim_test.go`)

Create a new test file `go-engine/savedmove_sim_test.go` (`package main`) that evaluates packet-shaping mechanics against a **mathematical PUBG-Mobile / Unreal Engine `SavedMove` + Server Tick + Remote Observer Interpolation model** (fast deterministic virtual-clock OR accelerated/real-time test running in `< 25 seconds` total under `-race`).

### Required Model Components in `go-engine/savedmove_sim_test.go`:
1. **60 Hz DUT Movement + Combat Traffic Stream (`16.67ms` tick, `6.0 seconds` = `360` ticks per run):**
   - Realistic TDM evasive strafe + ADS fire trajectory `truePosCm(t)`: alternating strafe velocity (`450 cm/s` left/right direction changes every `380–520ms` + micro-jiggle acceleration, switching to `240 cm/s` ADS strafe during `1.5s` scoped-in shooting bursts).
   - Realistic Comment `#92`–`#95` byte mix:
     - Quiet/strafe ticks: `45B` (`48%`), `46B` (`10%`), `75B` ping echo (`4%`), `81–83B` (`12%`), `93–95B` (`18%`), `150–260B` (`8%`).
     - Scoped-in ADS fight ticks (`t = 1.5..3.0s` and `t = 4.0..5.5s`): `45–46B` (`44%`), `57B` (`4%`), `75B` ping echo (`4%`), `83–112B` (`41%`), `160–260B` (`7%`).
   - **Packet Payload Metadata (in test harness map indexed by `seq`, zero unsafe hacks):**
     - Each client packet `seq` (`0..359`) carries:
       - Current move step `seq` (`posCm`, `velCmPerSec`, `clientTimeMs`), **PLUS** redundant `SavedMove` history of the previous `K` movement steps (`seq-K .. seq-1`) that have not yet been ACKed by a `33–50B` Download ACK packet!
       - Run validation across `K = 6` (`100ms` `SavedMove` buffer, standard UE4 default) and check sensitivity at `K = 12` (`200ms`).
       - Note on Bidirectional ACK Coupling: When the server emits a `36–48B` Download ACK to DUT (through `ctrl.Download`!), once DUT receives that ACK for `ackedSeq`, DUT only bundles unacked moves `> ackedSeq` (capped at `maxSavedMoves = 16`) — or if `MaxPacketBytes`/bandwidth limits apply, simulate how delaying Download ACKs affects `SavedMove` bundling / client clock skew!
2. **EU Dedicated Server State Machine (Test BOTH `27ms` `37 Hz` Fast Server AND `41ms` `24 Hz` Slow Server from Comment `#94/#95`!):**
   - Server maintains `highestSeq int = -1` and reconstructed step timeline `serverKnownPos`.
   - When packet `seq` arrives at `arrivalTimeMs`:
     - **Sequence Rejection Law:** If `seq <= highestSeq`, the server **discards** the late out-of-order packet immediately (counts as `serverDiscardedOOO++`, zero state change!).
     - If `seq > highestSeq`: server recovers **any missing steps** in `(highestSeq, seq]` that are included inside `pkt.savedMoves` (`savedMoveHealedSteps++`), updates `highestSeq = seq`, and updates its latest authoritative position & velocity!
   - Every server tick (`27ms` on Fast server, `41ms` on Slow server), the server broadcasts a snapshot (`pos`, `vel`, `serverTickTimeMs`) to Clean Observer Team A (plus a `36B` ACK + periodic `260B` snapshot back through `ctrl.Download` to Team B).
3. **Team A Clean Observer (`120 FPS` = `8.33ms` render frames) Adaptive Interpolator + Aim-Assist Lock Model:**
   - Base interpolation delay `interpDelayMs = 100ms`, **with Adaptive Jitter-Buffer Expansion**: tracks rolling arrival jitter/gap variance of server snapshots; if snapshots stall repeatedly in a steady predictable rhythm, `adaptiveExtraMs` grows up to `+55ms` (simulating why steady rhythms fade out!).
   - At each `8.33ms` observer frame, Team A interpolates between buffered snapshots (or dead-reckons/extrapolates when starved past `interpDelayMs + adaptiveExtraMs`) and compares `observerAimPosCm` against `trueServerTargetPosCm` (shifted by clean baseline lag so steady constant delay scores `0 cm` aim-break error — remember Pack v2 proved constant `+200ms` delay is STILL a smooth easy target!).
   - Compute per run:
     - **`AimErrP95Cm` & `AimErrFightP95Cm`** (95th-percentile dynamic tracking/prediction error in cm across full run and specifically during scoped-in ADS fights — higher = harder for Team A aim assist to stay locked, while flagging `TeleportPct` = % of frames with single-frame jump `> 55 cm` so ugly teleports are caught!).
     - **`SavedMoveHealPct`** (% of dropped/delayed steps silently repaired by `SavedMove`!).
     - **`ShootPassPct` & `ShootAddedAvgMs` (`85–130B`)**, **`ReloadPassPct` & `ReloadPeakMs` (`>130B` — MUST be `100%` and `<= 2ms`!)**, and **`PingEchoAddedMs` (`75B`)**.

### Required Tests in `go-engine/savedmove_sim_test.go`:
1. **`TestSavedMoveModelExplainsLiveHistory`:**
   - Run through the **real `ImpairmentController`** (`ctrl.Upload` & `ctrl.Download`) and assert that:
     - `Normal` has `0%` loss and near-zero `AimErrFightP95Cm`.
     - `Pack v23 #10 (<85B 115/115 + 52ms 85-130B Swap)` and `Pack v23 #6 (0%-Loss Bimodal OOO Chaos, PreserveOrder=false)` have high `SavedMoveHealPct` / `serverDiscardedOOO` and **low `AimErrFightP95Cm`** during scoped-in ADS fights — proving mathematically why Comment `#92` and Comment `#93` saw zero difference!
2. **`TestSavedMoveExploratorySweep`:**
   - Benchmark & log a clean comparison table on **BOTH `27ms` (`37 Hz`) and `41ms` (`24 Hz`) servers** across:
     1. `Normal (Baseline)`
     2. `Pack v23 #10 (<85B 115/115 + 52ms Swap)` (known live failure control)
     3. `Pack v23 #6 (0%-Loss Bimodal OOO, PreserveOrder=false)` (known live failure control)
     4. `OLD WINNER: Pack v8 #7 (75/165 Sym ALL UDP)`
     5. `OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B Pure-0ms)`
     6. `OLD WINNER: Pack v18 #7 Split Morph (<=130B, 34ms Tail)`
     7. **Candidate Family A (`In-Order Time-Accordion / Staccato Micro-Clump, 0% Drop`):** `BufferStall=true, FlushReverse=false, PreserveOrder=true, MaxPacketBytes=130` at tight tick-aliased cadences (`58ms ON / 54ms OFF`, `74ms ON / 62ms OFF`, `88ms ON / 74ms OFF` with `±14ms` jitter) — `0%` loss, strictly IN-ORDER so ZERO early packet leaks `SavedMove` ahead and ZERO packet is discarded as OOO, while `>130B` reloads pass at `+0ms`!
     8. **Candidate Family B (`Fast Asymmetric Sawtooth Velocity Warp, 0% Drop`):** `WaveShape="sawtooth", PreserveOrder=true, MaxPacketBytes=130` (`WavePeriodMs=135, WavePeakMs=72` and `WavePeriodMs=175, WavePeakMs=88`) — continuously accelerates & brakes apparent strafe speed every `135–175ms` (`0%` loss, `>130B` `+0ms`).
     9. **Candidate Family C (`Bidirectional Upload In-Order Clump + Download 33-50B ACK Hold/Jitter`):** Test what happens when Upload in-order micro-clumping is paired with Download small-ACK (`<=55B`) jitter/pacing while `256+B` world snapshots stay untouched.

---

## PART 3: Verification & `handoff/CHAT2_RESULT.md` Receipt

1. Run:
   ```bash
   cd /home/antigravity/cgfxxxnjft/game-net-qa/go-engine && go test -v -race -run "TestWireTruthSensors|TestSavedMove|TestExactByteSize|TestNoTrappedPackets|TestSimulatePackV23" ./...
   cd /home/antigravity/cgfxxxnjft/game-net-qa && ./gradlew testReleaseUnitTest --no-daemon
   ```
2. Write `handoff/CHAT2_RESULT.md` containing:
   - Exact files modified/added and commit summary.
   - Full `TestSavedMoveExploratorySweep` output table on BOTH `27ms` (`37 Hz`) and `41ms` (`24 Hz`) servers (`AimErrP95Cm`, `AimErrFightP95Cm`, `TeleportPct`, `SavedMoveHealPct`, `ShootPassPct`, `ReloadPeakMs`, `PingEchoAddedMs`, `OutUpMaxHoleMs`, `OutUpClumpPerSec`).
   - Exact PASS receipts for Go `-race` tests and `./gradlew testReleaseUnitTest`.
3. `git pull --rebase origin main`, `git status` (verify zero untracked junk, zero secrets, `releases` untouched), commit cleanly to `main`, and `git push origin main`.
