# CHAT 2 STRICT ENGINEERING TASK SPEC — TASK #2 (`v1.3.11` Bug Fixes + Fixed-Physics 24s `SavedMove` Sim + 3 New Engine Weapons + `Pack v24` Release Build on `main`)

> **STRICT RULES FOR CHAT 2 (READ FIRST — ZERO EXCEPTIONS!):**
> 1. **ROLE:** Pure Task-Focused Heavy-Lifting Coder. Execute EVERY specification below verbatim.
> 2. **ZERO SUBAGENTS:** Do **NOT** call `invoke_subagent`. Run all edits, Go `-race` tests, Gradle unit tests, arm64 `.so` build, release APK build, and `verify_apk.sh` directly yourself.
> 3. **BRANCH SAFETY:** Push your finished work + `handoff/CHAT2_RESULT.md` + `handoff/pack_v24_ai_profiles.json` to **`main` ONLY** — do **NOT** push to `releases` yet (Chat 1 will run the Mandatory Two-Part Fresh-Eyes Audit first and publish `releases` right after it passes!).
> 4. **HARD BANS:**
>    - **NEVER** touch `/home/antigravity/cgfxxxnjft/field-net-sim`.
>    - **NEVER** print, log, or commit any secret, GitHub token, or `.jks` keystore file (`signing/` is gitignored; verify `git status` before committing!).
>    - **NEVER** hold, reverse, or swap `>130B` packets on ANY preset (`maxPacketBytes` must be `<= 130` whenever `bufferStall`, `splitHoldMinBytes`, `splitOooDelayMs`, or `wavePeriodMs` is active!).
>    - **NEVER** set `serverAdaptive = true` or `splitFirstFast = true` on ANY preset.
>    - **ALWAYS** keep ALL 4 exact proven old winners (`classic_v14_4_exact`, `classic_v15_6_locked`, `classic_v8_7_exact`, `smooth_desync_med`) 100% verbatim and keep all 3 Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`) intact!

---

## PART 1: Fix All 3 Sensor Audit Nits in `go-engine/impairment.go`

1. **Move Download `pingEchoTracker` tap to post-shaper `emitPacket` (`go-engine/impairment.go`):**
   - Currently `Download.SubmitWithEpoch` stamps `p.echoTracker.lastDownPacked` *before* Download shaping, so if `AsymmetricMode` delays Download packets by `>8ms`, the game's echo arrives `>8ms` after `SubmitWithEpoch` and gets missed.
   - Fix: Remove the `!p.isUpload` `lastDownPacked.Store(...)` block from `SubmitWithEpoch`, and place it inside `ShaperPipe.emitPacket(pkt []byte)` when `!p.isUpload && isUdpGame && pktLen >= 32 && pktLen <= 128` using `outNs := time.Now().UnixNano()`! (Keep the Upload check inside `Upload.SubmitWithEpoch` when packets enter from the game app — that measures true game-app reaction time `UploadRx - DownloadTx <= 8ms` regardless of shaper delay!)
2. **Reset Wire-Output Window Diagnostics on Preset Switch (`ApplyConfig` & `ResetWireOutDiag`):**
   - Add `func (p *ShaperPipe) ResetWireOutDiag()` that zeroes `p.lastUdpOutNs`, `p.outMaxHoleMs`, `p.outClumpPktsWin`, and all `p.outGapHistMs[0..250]`.
   - Inside `ImpairmentController.resetDelayWindow()` (called on `presetChanged` in `ApplyConfig` and `autoRecover`), also call `c.Upload.ResetWireOutDiag()` and `c.Download.ResetWireOutDiag()`, and under `c.rateMu.Lock()` reset `c.outUpGapP50Ms = 0`, `c.outUpGapP95Ms = 0`, `c.outUpMaxHoleMs = 0`, `c.outUpClumpPerSec = 0`, `c.topDownBytes10s = ""`, and `c.lastWinResetAt = time.Now()`.
3. **Clean 10s Window Rollover (`SnapshotStats`):**
   - On the `>= 9500ms` rollover branch (`reset = true`), always assign `c.outUpGapP50Ms, c.outUpGapP95Ms, c.outUpMaxHoleMs, _ = c.Upload.consumeOutGapPercentiles(true)` directly. On the intermediate branch (`reset = false`), only update `c.outUpGapP50Ms, c.outUpGapP95Ms, c.outUpMaxHoleMs` when `n >= 5` (never overwriting a fresh reset with stale prior-preset values because `resetDelayWindow` already zeroed them).

---

## PART 2: Add 3 Surgical `v1.3.11` Engine Weapons (Go + Kotlin 1-to-1 Schema Parity)

### 2A. Go Engine (`go-engine/impairment.go`)
1. **Add 4 backward-compatible fields to `Config`:**
   ```go
   BypassMinBytes     int `json:"bypassMinBytes"`     // v1.3.11: >0 with BypassMaxBytes>=BypassMinBytes: fast-pass Upload packets in [BypassMin..BypassMax] at +0ms (e.g. 73..77B ping echoes!)
   BypassMaxBytes     int `json:"bypassMaxBytes"`     // v1.3.11: upper byte bound of mid-band +0ms fast-lane bypass
   DownMinPacketBytes int `json:"downMinPacketBytes"` // v1.3.11: >0 in AsymmetricMode: Download pipe only shapes packets >= DownMinPacketBytes (e.g. 32..55B ACKs!)
   DownMaxPacketBytes int `json:"downMaxPacketBytes"` // v1.3.11: >0 in AsymmetricMode: Download pipe fast-passes > DownMaxPacketBytes (e.g. >55B pings & 256+B snapshots at +0ms!)
   ```
   Sanitize `< 0` to `0` in `ApplyConfig`.
2. **Exact Packet-Filtering & Asymmetric Download Isolation in `SubmitWithEpoch`:**
   - **Asymmetric Download Pipe (`cfg.AsymmetricMode && !p.isUpload`):**
     - When `cfg.Enabled && cfg.AsymmetricMode && !p.isUpload`:
       - Do **NOT** gate Download off when `!pulsePhaseOn` (Upload's pulse timer belongs to Upload; Download runs its own `DownLossPercent` / `DownLatencyMs` / `DownJitterMs` / `DownBandwidthKbps` continuously whenever any `Down*` impairment > 0; if `cfg.DownLatencyMs == 0 && cfg.DownJitterMs == 0 && cfg.DownLossPercent <= 0 && cfg.DownBandwidthKbps == 0`, fast-pass immediately at `+0ms`!).
       - Apply `cfg.UdpOnly` check as usual.
       - Apply **Download-specific size filter** (`DownMinPacketBytes` / `DownMaxPacketBytes`) instead of Upload's `MinPacketBytes` / `MaxPacketBytes` / `BypassMinBytes`:
         ```go
         if (cfg.DownMinPacketBytes > 0 && pktLen < cfg.DownMinPacketBytes) ||
             (cfg.DownMaxPacketBytes > 0 && pktLen > cfg.DownMaxPacketBytes) {
             p.packetsPassed.Add(1)
             p.bytesPassed.Add(uint64(pktLen))
             p.delayCount.Add(1)
             p.emitPacket(pkt)
             return
         }
         ```
       - **Skip** Upload's `hasSplitOoo`, `BufferStall`, `Blackout`, and `WavePeriodMs` stages when `cfg.AsymmetricMode && !p.isUpload` (so Upload `BufferStall` / `Blackout` / `Wave` NEVER touches Download packets!). Proceed straight to Stage 2/3/4 (`effectiveParams` already returns `DownLatencyMs`, `DownJitterMs`, `DownLossPercent`, `DownBurstCorr`, `DownBandwidthKbps`!).
   - **Upload Mid-Band Ping-Echo Fast-Lane (`BypassMinBytes..BypassMaxBytes`):**
     - On Upload (or symmetric mode), right after the `MinPacketBytes` / `MaxPacketBytes` check (`lines 778-785`), add:
       ```go
       if cfg.BypassMinBytes > 0 && cfg.BypassMaxBytes >= cfg.BypassMinBytes &&
           pktLen >= cfg.BypassMinBytes && pktLen <= cfg.BypassMaxBytes {
           p.packetsPassed.Add(1)
           p.bytesPassed.Add(uint64(pktLen))
           p.delayCount.Add(1)
           p.emitPacket(pkt)
           return
       }
       ```
     - Verify: With `MinPacketBytes=42, MaxPacketBytes=130, BypassMinBytes=73, BypassMaxBytes=77`, `74B/75B/76B` ping echoes AND `>130B` reloads fly immediately at `+0.0ms` (`0%` loss), while `42..72B` AND `78..130B` are shaped!
3. **Add 2 Anti-Fade "Buffer-Trap" Morph Styles (`"buffer_trap_hybrid"` & `"buffer_trap_clump"`):**
   - **Why:** Flat rhythms (or 8–18s morphs where every phase has ~95ms gaps) let the observer's adaptive jitter buffer expand to ~135ms and stay parked there (causing 60–90s mid-match fade). Buffer-Trap alternates a **short `1.6–2.2s` Tight Buffer-Shrink Bait (`Phase 0`, small `38–40ms` stalls so the observer's rolling p95 gap estimator shrinks its buffer down without ever going `0%` naked!)** with a **longer `3.8–5.0s` Heavy In-Order Ambush (`Phase 1` or `Phase 2`, `84–96ms` wire holes + strictly IN-ORDER `FlushReverse=false` shot bursts that slam past the freshly shrunk buffer!)**.
   - In `morphPhaseConfig(base Config, phase int)`:
     - **`case "buffer_trap_hybrid":`** (Drops `<85B` stale steps during ON, holds & bursts `85–130B` **STRICTLY IN-ORDER `FlushReverse = false, FlushTailDelayMs = 0`** so Bullet #1 fires FIRST with `0%` bullet loss and ZERO `+34ms` first-shot penalty; preserves `base.BypassMinBytes`, `base.BypassMaxBytes`, `base.MinPacketBytes`, `base.MaxPacketBytes`!):
       - `splitMin := base.SplitHoldMinBytes; if splitMin <= 0 { splitMin = 85 }`
       - `eff.Blackout = true; eff.BufferStall = false; eff.SplitHoldMinBytes = splitMin; eff.FlushReverse = false; eff.FlushTailDelayMs = 0; eff.PreserveOrder = true; eff.SymmetricOnJitter = true`
       - `phase % 3 == 0` (**Tight Buffer-Shrink Bait — `1.6..2.2s`**): `PulseOnMs = 38, PulseOffMs = 68, PulseJitterMs = 8, DoubleTapOn2Ms = 0, DoubleTapGapMs = 0`
       - `phase % 3 == 1` (**Heavy Ambush Single Clump — `3.8..5.0s`**): `PulseOnMs = 96, PulseOffMs = 98, PulseJitterMs = 16, DoubleTapOn2Ms = 0, DoubleTapGapMs = 0`
       - `phase % 3 == 2` (**Heavy Ambush 1-2 Double-Clump — `3.8..5.0s`**): `PulseOnMs = 78, DoubleTapGapMs = 42, DoubleTapOn2Ms = 86, PulseOffMs = 116, PulseJitterMs = 14`
     - **`case "buffer_trap_clump":`** (**`0.0%` PACKET LOSS** pure In-Order Time-Accordion Staccato Clumping across `42..130B` bypassing `73..77B` ping echoes & `>130B` reloads at `+0ms`!):
       - `eff.Blackout = false; eff.BufferStall = true; eff.StallKeepLatest = 0; eff.SplitHoldMinBytes = 0; eff.FlushReverse = false; eff.FlushTailDelayMs = 0; eff.PreserveOrder = true; eff.SymmetricOnJitter = true`
       - `phase % 3 == 0` (**Tight Buffer-Shrink Bait — `1.6..2.2s`**): `PulseOnMs = 38, PulseOffMs = 44, PulseJitterMs = 6, DoubleTapOn2Ms = 0, DoubleTapGapMs = 0`
       - `phase % 3 == 1` (**Heavy In-Order Staccato Ambush — `3.8..5.0s`**): `PulseOnMs = 84, PulseOffMs = 64, PulseJitterMs = 14, DoubleTapOn2Ms = 0, DoubleTapGapMs = 0`
       - `phase % 3 == 2` (**Heavy In-Order Double-Beat Ambush — `3.8..5.0s`**): `PulseOnMs = 68, DoubleTapGapMs = 36, DoubleTapOn2Ms = 76, PulseOffMs = 74, PulseJitterMs = 12`
   - In `rotateMorphPhase` and `nextMorphDurLocked`:
     - When `c.baseCfg.MorphStyle == "buffer_trap_hybrid" || c.baseCfg.MorphStyle == "buffer_trap_clump"`:
       - **Phase transition rule in `rotateMorphPhase`:** Always alternate Bait ↔ Ambush! If `c.morphPhase == 0` (just finished Bait), set `c.morphPhase = 1 + c.pulseRng.Intn(2)` (Ambush 1 or 2). Else (`c.morphPhase == 1 || c.morphPhase == 2`, just finished Ambush), set `c.morphPhase = 0` (Bait)!
       - **Initial phase on `ApplyConfig`:** Start on Ambush (`c.morphPhase = 1`, `effectiveCfg = morphPhaseConfig(cfg, 1)`) so the user gets immediate full power on second `0` without waiting `2s`, then at `3.8..5.0s` it dips briefly into `1.6..2.2s` Bait to shrink the enemy buffer and slams back into Ambush!
       - **Duration rule in `nextMorphDurLocked`:** When `c.morphPhase == 0` (Bait), return `1600..2200ms` (`1600 + c.pulseRng.Int63n(601)` ms). When `c.morphPhase != 0` (Ambush), return `3800..5000ms` (`3800 + c.pulseRng.Int63n(1201)` ms).

### 2B. Kotlin SchemaParity (`SimModels.kt`)
- Add `val bypassMinBytes: Int = 0`, `val bypassMaxBytes: Int = 0`, `val downMinPacketBytes: Int = 0`, `val downMaxPacketBytes: Int = 0` to `ImpairmentConfig` (`toJson`, `fromJson`, and readable `compactSummary` descriptions for `"buffer_trap_hybrid"`, `"buffer_trap_clump"`, `bypassMinBytes..bypassMaxBytes`, and `downMinPacketBytes..downMaxPacketBytes`).
- Update `impairmentConfigJsonRoundTripMatchesGoWireSchema` in `SimModelsTest.kt` to test all 4 new fields!

---

## PART 3: Fix All 4 Physics Flaws in `go-engine/savedmove_sim_test.go` + Add 24-Second Anti-Fade Proof

Fix the 4 physics flaws caught by Chat 1's hostile audit in `go-engine/savedmove_sim_test.go`:
1. **Real `SavedMove` Unhealed-Step Drift (`K=6` vs `K=12` MUST physically differ on `>100ms` losses):**
   - Integrate `serverPos` via step deltas `dPos = tr.pos[m] - tr.pos[m-1]` for each accepted/replayed move `m` in `[max(highestSeq+1, a.seq-effectiveK) .. a.seq]` where `effectiveK := savedK` (bounded by `a.seq - a.ackedAtTx` when `a.ackedAtTx >= 0` and capped at `[1..savedK]`), with bounded server authoritative reconciliation (`alpha = 0.35` pull toward `tr.pos[a.seq]` per accepted packet when steps were unhealed) so losing `> savedK` steps creates real unhealed trajectory error before correction! Remove the empty `if` block at lines `308-312` and remove the synthetic `math.Sin` `skewMs` hack at lines `328-336`.
2. **True Playout-Buffered Adaptive Observer (`adaptiveExtraMs` genuinely absorbs steady rhythms!):**
   - Stamp each server snapshot with its actual arrival/emission time `snapTimeMs` AND track `freshnessGapMs` (time between consecutive snapshots that contained a fresh client move `s.seq > prevSeq`).
   - Observer maintains a rolling `3.5s` window of `freshnessGapMs` and computes `p95FreshGapMs`:
     - Target extra jitter cushion: `targetExtra := math.Max(0, math.Min(65.0, (p95FreshGapMs - serverTickMs*1.35)*0.82))`
     - `adaptiveExtraMs` adapts smoothly (`+0.24*(targetExtra - adaptiveExtraMs)` when expanding, `+0.16*(targetExtra - adaptiveExtraMs)` when shrinking during Tight-Bait!).
   - **Crucial Physical Buffer Absorption Mechanism:** Instead of clamping snapshots early at `serverTickTimeMs` before buffering, when packet bursts/flushes arrive within `<= (simInterpBaseMs + adaptiveExtraMs)` of their client generation timestamp `clientGenMs = float64(a.seq)*simTickMs`, the observer's interpolation buffer **has NOT run dry yet** and reconstructs smooth sub-tick motion between buffered client/server states; ONLY when a wire silence hole + delay exceeds the observer's current active buffer cushion (`holeOrStallMs > effectiveCushionMs`, where `effectiveCushionMs = 52.0 + adaptiveExtraMs`) does the observer buffer **starve into dead-reckoning extrapolation** and then snap when the burst lands!
   - Verify mathematically in **`TestSavedMoveAntiFade24sBufferTrap`** (`24.0 seconds` = `1,440` ticks on `27ms` server, accelerated or real-time within test budget — note: to keep `go test -race` fast `< 45s`, you may run the 24s anti-fade test on a `4x` time-compressed scale OR run one clean 18s real-time comparison!):
     - Prove that a **steady flat rhythm** sees `adaptiveExtraMs` climb and stay high (`>= 38ms`), causing Late-window (`t = 12..18s`) `AimErrFightP95Cm` to **fade lower** than Early-window (`t = 1..6s`), **WHEREAS** `"buffer_trap_hybrid"` and `"buffer_trap_clump"` pull `adaptiveExtraMs` back down during every `1.8s` Bait window and maintain strong Late-window `AimErrFightP95Cm` without fading!
3. **Realistic `120 FPS` Teleport Detector (`simTeleportJumpCm = 14.5` cm per `8.33ms` frame = `17.4 m/s` instant visual snap)** + per-packet `ackSentAt` slice (no map overwrite) + use `rotateMorphPhase` Double-Drop Glue Guard instead of raw `startPulseLoopLocked(..., 0)`.

---

## PART 4: Build `GameNet QA v1.3.11` (`versionCode = 16`) + `Pack v24` (10 Presets) on `main`

### 4A. Exact 10-Preset `Pack v24` Lineup (1-to-1 Identical in `SimPresets.BUILT_IN`, `handoff/pack_v24_ai_profiles.json`, and `TestSimulatePackV24AllTenPresetsReal60Pps`!)

Order `SimPresets.BUILT_IN` (`#1` to `#10`, matching Pack v23's ascending slot convention `#1..#4` = 4 Exact Old Winners, `#5..#10` = 6 Brand-New Ranked Mildest→Strongest so `#10` is STRONGEST at top of rank):

1. **Slot `#1` (`id = "classic_v14_4_exact"`, `shortTag = "#1 v14 #4 ★"`) — `1. ★ OLD WINNER: Pack v14 #4 Classic Morph (<=130B, +2ms)`:**
   - **KEEP 100% VERBATIM** from Pack v23!
2. **Slot `#2` (`id = "classic_v15_6_locked"`, `shortTag = "#2 v15 1.22x"`) — `2. ★ OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B, +0ms)`:**
   - **KEEP 100% VERBATIM** from Pack v23!
3. **Slot `#3` (`id = "classic_v8_7_exact"`, `shortTag = "#3 v8 #7 ★"`) — `3. ★ OLD WINNER: Exact Pack v8 #7 (75/165 ALL, +0ms)`:**
   - **KEEP 100% VERBATIM** from Pack v23!
4. **Slot `#4` (`id = "smooth_desync_med"` [Quick Dock], `shortTag = "#4 v18 #7 ★"`) — `4. ★ OLD WINNER: Pack v18 #7 Split Morph (<=130B, 34ms)`:**
   - **KEEP 100% VERBATIM** from Pack v23!
5. **Slot `#5` (`id = "new_inorder_dtap_clump"`, `shortTag = "#5 0%L DBeat"`, `badgeColorHex = 0xFF14B8A6`) — `5. 0%-Loss Double-Beat Clump 62/36/68/74 (In-Order, Ping +0ms)`:**
   - **6TH NEW / MILDEST NEW (`0%` packet loss, ultra-low shot delay):**
   - `enabled=true, bufferStall=true, stallKeepLatest=0, flushReverse=false, flushTailDelayMs=0, udpOnly=true, minPacketBytes=42, maxPacketBytes=130, bypassMinBytes=73, bypassMaxBytes=77, direction=UPLOAD, preserveOrder=true, serverAdaptive=false, symmetricOnJitter=true, pulseOnMs=62, doubleTapGapMs=36, doubleTapOn2Ms=68, pulseOffMs=74, pulseJitterMs=12, presetId="new_inorder_dtap_clump", presetName="0%-Loss DBeat 62/68"`
6. **Slot `#6` (`id = "new_snap_wave_0loss"`, `shortTag = "#6 SnapWave"`, `badgeColorHex = 0xFF6366F1`) — `6. 0%-Loss Velocity Snap-Wave 125ms/52ms (Sawtooth, Ping +0ms)`:**
   - **5TH NEW (`0%` packet loss continuous asymmetric velocity ramp/snap, `73–77B` ping & `>130B` reload `+0ms`):**
   - `enabled=true, blackout=false, bufferStall=false, udpOnly=true, minPacketBytes=42, maxPacketBytes=130, bypassMinBytes=73, bypassMaxBytes=77, wavePeriodMs=125, wavePeakMs=52, waveShape="sawtooth", maxAddedDelayMs=54, direction=UPLOAD, preserveOrder=true, serverAdaptive=false, presetId="new_snap_wave_0loss", presetName="0%-Loss SnapWave 52"`
7. **Slot `#7` (`id = "jiggle_clump"` [Quick Dock], `shortTag = "#7 BiDir ACK"`, `badgeColorHex = 0xFFA855F7`) — `7. Bi-Directional Clump + Download 32-55B ACK Jitter ★ (0% Loss)`:**
   - **4TH NEW (First-ever Bidirectional Upload In-Order Clump + Surgical `32–55B` Download Tiny-ACK Jitter; `256+B` enemy snapshots & `73–77B` pings `+0.0ms`!):**
   - `enabled=true, bufferStall=true, stallKeepLatest=0, flushReverse=false, flushTailDelayMs=0, udpOnly=true, minPacketBytes=42, maxPacketBytes=130, bypassMinBytes=73, bypassMaxBytes=77, direction=BOTH, preserveOrder=true, serverAdaptive=false, symmetricOnJitter=true, pulseOnMs=74, pulseOffMs=58, pulseJitterMs=12, asymmetricMode=true, downMinPacketBytes=32, downMaxPacketBytes=55, downLatencyMs=24, downJitterMs=20, downLossPercent=0.0, maxAddedDelayMs=64, presetId="jiggle_clump", presetName="BiDir Clump+ACK ★"`
8. **Slot `#8` (`id = "fast_micro_hitch"` [Quick Dock], `shortTag = "#8 InOrd 92★"`, `badgeColorHex = 0xFFF97316`) — `8. In-Order Split-Burst 92/96 ★ (Shot #1 First, 0% Bullet Drop)`:**
   - **3RD STRONGEST NEW (Fixes Pack v18 `#7`'s `+130ms` reversed first-shot penalty & cuts clean gap to `96ms`; drops `<85B`, holds & bursts `85–130B` oldest-to-newest at `0ms` tail, `73–77B` ping & `>130B` reload `+0ms`!):**
   - `enabled=true, blackout=true, bufferStall=false, flushReverse=false, flushTailDelayMs=0, splitHoldMinBytes=85, splitFirstFast=false, splitOooDelayMs=0, udpOnly=true, minPacketBytes=42, maxPacketBytes=130, bypassMinBytes=73, bypassMaxBytes=77, direction=UPLOAD, preserveOrder=true, serverAdaptive=false, symmetricOnJitter=true, pulseOnMs=92, pulseOffMs=96, pulseJitterMs=18, presetId="fast_micro_hitch", presetName="In-Order Split 92/96 ★"`
9. **Slot `#9` (`id = "strong_ooo_0loss"`, `shortTag = "#9 0%L BTrap★"`, `badgeColorHex = 0xFFEC4899`) — `9. 0%-Loss Buffer-Trap Staccato Clump ★ (Anti-Fade In-Order, Ping +0ms)`:**
   - **2ND STRONGEST NEW (`0.0%` packet loss across ALL sizes! Cycles `1.6–2.2s` Tight Buffer-Shrink Bait ↔ `3.8–5.0s` Heavy `84/64` & `68/36/76/74` In-Order Staccato Ambush; `73–77B` ping & `>130B` reload `+0ms`!):**
   - `enabled=true, blackout=false, bufferStall=true, flushReverse=false, flushTailDelayMs=0, udpOnly=true, minPacketBytes=42, maxPacketBytes=130, bypassMinBytes=73, bypassMaxBytes=77, direction=UPLOAD, preserveOrder=true, serverAdaptive=false, symmetricOnJitter=true, morphMode=true, morphStyle="buffer_trap_clump", presetId="strong_ooo_0loss", presetName="0%-Loss Buffer-Trap ★"`
10. **Slot `#10` (`id = "all_traffic_195"`, `shortTag = "#10 BTrapMAX★"`, `badgeColorHex = 0xFFEF4444`) — `10. Buffer-Trap Hybrid Split-Clump ★ (Anti-Fade, Shot #1 First, Ping +0ms)`:**
    - **#1 STRONGEST NEW (Full Anti-Fade Bait-and-Ambush: `1.6–2.2s` Tight `38/68ms` Bait shrinks enemy jitter buffer → `3.8–5.0s` Heavy `96/98ms` & `78/42/86/116ms` Split-Clump Ambush slams `~105–125ms` real wire holes with ZERO `85–130B` `SavedMove` leak, fires `85–130B` shots strictly IN-ORDER `Bullet #1` first with `0%` bullet drop, and fast-lanes `73–77B` ping echoes & `>130B` reloads at `+0ms`!):**
    - `enabled=true, blackout=true, bufferStall=false, flushReverse=false, flushTailDelayMs=0, splitHoldMinBytes=85, splitFirstFast=false, splitOooDelayMs=0, udpOnly=true, minPacketBytes=42, maxPacketBytes=130, bypassMinBytes=73, bypassMaxBytes=77, direction=UPLOAD, preserveOrder=true, serverAdaptive=false, symmetricOnJitter=true, morphMode=true, morphStyle="buffer_trap_hybrid", presetId="all_traffic_195", presetName="Buffer-Trap Hybrid ★"`

*(Write honest, super simple plain-English `plainEnglishDesc` strings on `#5..#10` including honest tradeoffs — ZERO fake hype!)*

### 4B. Version Bump, Labels, Tests, Native `.so` & Signed Release APK Verification
1. Bump `app/build.gradle.kts` to `versionCode = 16` and `versionName = "1.3.11"`.
2. Update `"Built-in Pack v23"` fallback labels in `FieldNetVpnService.kt` (`lines 701, 761`) and `MainViewModel.kt` (`line 465`) to `"Built-in Pack v24"`.
3. Generate `handoff/pack_v24_ai_profiles.json` matching `SimPresets.BUILT_IN` 1-to-1 (`AiProfilePack.fromJson` round-trip verified in `SimModelsTest.kt`!).
4. Add `TestSimulatePackV24AllTenPresetsReal60Pps` in `go-engine/impairment_test.go` (testing ALL 10 Pack v24 presets on BOTH `Fast 37Hz (27ms)` and `Slow 24Hz (41ms)` servers with Comment `#92–#95` byte mix including `75B` ping echoes, `85–112B` ADS bursts, `260B` reloads, and `36B`/`260B` Download traffic):
   - Assert on EVERY preset (`#1..#10`): `ServerScalePct == 100`, `>130B` peak delay `<= 2ms` (`ZERO` reload jail!), and on `#5..#10`: `75B` ping-echo avg added delay `<= 1ms`, `85–130B` bullet delivery `== 100%` (`0%` bullet loss!), `>130B` reload delivery `== 100%`, and on `#7`: Download `260B` snapshot added delay `<= 1ms` while `36B` Download ACKs are shaped (`>= 12ms` avg)!
5. Also benchmark `#5..#10` + `#1..#4` in the fixed-physics `TestSavedMoveExploratorySweep` (`27ms` & `41ms`) and log the complete table into `handoff/CHAT2_RESULT.md`.
6. Update `SimModelsTest.kt` for Pack v24 (keeping the permanent `>130B` reload-jail guard — also include `wavePeriodMs > 0` in `touchesBig` so no future wave preset can ever touch `>130B`!).
7. Build cross-compiled arm64 `libnetengine.so`, run full Gradle unit tests + release APK build, and run `bash verify_apk.sh`:
   ```bash
   cd /home/antigravity/cgfxxxnjft/game-net-qa/go-engine && go test -v -race -skip "TestSimulatePackV(16|17|18|19|20|21|22|23)|TestSimulateRestoredClassic" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
   cd /home/antigravity/cgfxxxnjft/game-net-qa && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
   ```
8. Write complete receipts (`verify_apk.sh` SHA-256 output, `TestSimulatePackV24AllTenPresetsReal60Pps` logs, fixed-physics `SavedMove` tables on `27ms` & `41ms` + 24s Anti-Fade table, and Gradle unit test output) into `handoff/CHAT2_RESULT.md`.
9. Verify `git status` has ZERO `.jks` / secret / build-junk files, commit cleanly (`app/src/main/jniLibs/arm64-v8a/libnetengine.so`, Go/Kotlin source & tests, `handoff/pack_v24_ai_profiles.json`, `handoff/CHAT2_RESULT.md`), `git pull --rebase origin main`, `git push origin main`, and STOP for Chat 1's Two-Part Fresh-Eyes Audit!
