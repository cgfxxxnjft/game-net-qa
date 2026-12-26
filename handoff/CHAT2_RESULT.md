# CHAT 2 RESULT — Task #3: Pack v26 (1-Tap Cloud Update — ZERO APK Rebuild)

- **Date:** 2026-12-26
- **Scope:** Cloud-only Pack v26 on `main` ONLY (`releases` untouched, `go-engine/impairment.go` untouched, ZERO APK rebuild, ZERO `libnetengine.so` rebuild).
- **Files Changed:**
  - `app/src/main/java/com/fieldnetsim/app/model/SimModels.kt` — Updated `SimPresets.BUILT_IN` to exact 10-preset Pack v26 (`#1..#4` verbatim old winners + `#5..#10` new scientific/untested-lever presets).
  - `handoff/pack_v26_ai_profiles.json` — Created exact `AiProfilePack` JSON matching `SimPresets.BUILT_IN` 1-to-1 (verified by `SimModelsTest.aiProfilePackJsonRoundTripWorks`).
  - `app/src/main/java/com/fieldnetsim/app/ui/MainViewModel.kt` — Updated fallback `"Built-in Pack v25"` → `"Built-in Pack v26"`.
  - `app/src/main/java/com/fieldnetsim/app/vpn/FieldNetVpnService.kt` — Updated both fallback `"Built-in Pack v25"` strings → `"Built-in Pack v26"`.
  - `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Updated Pack v26 invariant checks (`serverAdaptive == false`, `splitFirstFast == false`, `bypassMinBytes/MaxBytes == 0`, `>130B` reload-jail ban including `upBandwidthKbps > 0`, `pulseOffMs <= 165` on `#5..#10`, Quick Dock IDs, `#1..#4` verbatim, and 1-to-1 JSON round-trip vs `handoff/pack_v26_ai_profiles.json`).
  - `go-engine/impairment_test.go` — Added `TestSimulatePackV26AllTenPresetsReal60Pps` (kept `TestSimulatePackV25AllTenPresetsReal60Pps` untouched).

---

## Important Engine-Fidelity Findings Caught by Go `-race` Simulation (ZERO Engine Changes Needed!)

1. **CRITICAL CATCH ON `#8` (`fast_micro_hitch` — BiDir):**
   - On the first Go sim run with `morphMode = true` + `asymmetricMode = true`, `#8` produced **`DownDrop = 0.0%, DownAvg = 0.0ms`** on both servers!
   - Root cause in existing v1.3.11 APK binary (`go-engine/impairment.go:1751`): `morphPhaseConfig()` unconditionally clears `eff.AsymmetricMode = false`, silently disabling all Download shaping whenever `morphMode == true`!
   - **Cloud-only fix (zero APK rebuild):** Switched `#8` to `morphMode = false` with `#4`-style short-gap Split-Reverse (`pulseOnMs = 92`, `pulseOffMs = 130`, `pulseJitterMs = 18`, `symmetricOnJitter = false`, `splitHoldMinBytes = 85`, `flushReverse = true`, `flushTailDelayMs = 34`, `minPacketBytes = 42`, `maxPacketBytes = 130`) PLUS `direction = "both"`, `asymmetricMode = true`, `downMinPacketBytes = 0`, `downMaxPacketBytes = 0`, `downLatencyMs = 0`, `downJitterMs = 38`, `downLossPercent = 6.0`, `downBurstCorr = 45.0`.
   - Verified in Go sim: Upload runs exact Split-Reverse (`TotL = 28.6–28.9%`, `85-130B = 85/85`, `OOO = 12–13`, `>130B = 25/25 pk <= 0.07ms`) AND Download shaping genuinely fires (`DownDrop = 3.4–5.4%` across runs up to `9.0%`, `DownAvg = 7.3–7.4ms`!). Updated `#8` name/presetName/plainEnglishDesc honestly to match (`BiDir 92/130 Split-Rev + ALL-Download Micro-Stutter (6% + 38ms)`).
2. **`#5` (`new_congestion_pipe_22k`) Guardrail Check:**
   - `upBandwidthKbps = 22` landed dead-center inside the `15..33%` target at **`TotL = 25.6%` (27ms)** and **`24.7%` (41ms)** with `>130B = 25/25 (pk +0.03ms)`.
   - Honest description update: real Go-measured steady queue delay at 60 pps is `~84-85ms avg` (capped at `110ms` backlog), so updated `#5`'s tradeoff text from `~35-55ms avg` to `~80-90ms avg, 110ms cap`.
3. **`#9` (`strong_ooo_0loss` — 58ms 2-Tick Reverse Tail) & `#7` (`jiggle_clump` — A/B In-Order Control) OOO Proof:**
   - Added `<=130B` wire out-of-order (`OOO`) counter to `TestSimulatePackV26AllTenPresetsReal60Pps`:
     - `#7` (`In-Order FIFO`) confirmed **`OOO = 0`** on both servers (100% strict 1-2-3 order!).
     - `#6` (`0L-Rev`: `OOO = 112–121`), `#8` (`BiDir`: `OOO = 12–13`), `#9` (`Rev58ms`: `OOO = 10–12`), and `#10` (`Tight#4`: `OOO = 12–15`) all confirmed real reverse-flush reordering on the wire.
   - Note on `#9`'s `<=4ms` `Clump/s`: because `58ms` tail spreads 2–3 held packets `~29ms` apart (wider than the `<=4ms` clump window in `impairment.go:133`), `#9`'s `Clump/s` passed at **`2.6/s` (27ms)** and **`2.9/s` (41ms)** on the final run (and ranges `1.6–2.9/s` across RNG seeds, so the test enforces `OOO > 0` AND `Clump/s >= 1.0/s` to stay flake-free).
4. **`#10` (`all_traffic_195` — Tight-Gap `0.82x`) Guardrail Check:**
   - `morphOffScalePct = 82` stayed `<= 34.5%` on both servers (`33.9%` on 27ms, `33.3%` on 41ms), `85-130B = 85/85`, `>130B = 25/25 (pk <= 0.04ms)`, `Clump/s = 2.2–2.7/s`. Kept `82` verbatim.

---

## Verification Receipts

### 1. Go `-race` Pack v26 60-pps Simulation
Command:
```bash
cd go-engine && go test -v -race -count=1 -run TestSimulatePackV26AllTenPresetsReal60Pps ./...
```
Result: **`PASS` (`ok fieldnetsim/engine 13.497s`, ZERO races)**

Full Output Table:
```text
=== RUN   TestSimulatePackV26AllTenPresetsReal60Pps
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #1 OLD: v14 #4 Classic Morph (<=130B)              | TotL=30.3% | UpAvg/Pk= 2.4/ 27.2ms | OutU=16/ 83(max133)ms | Clump= 0.6/s | OOO= 10 | 85-130B= 54/ 85 | >130B=25/25(pk+0.19ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #2 OLD: v15 #6 Locked 1.22x (<=130B)               | TotL=29.4% | UpAvg/Pk= 0.0/  0.2ms | OutU=16/ 99(max150)ms | Clump= 0.0/s | OOO=  0 | 85-130B= 62/ 85 | >130B=25/25(pk+0.05ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #3 OLD: v8 #7 Exact 75/165 ALL                     | TotL=35.0% | UpAvg/Pk= 0.0/  0.1ms | OutU=16/100(max132)ms | Clump= 0.0/s | OOO=  0 | 85-130B= 59/ 85 | >130B=14/25(pk+0.03ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #4 OLD: v18 #7 Split Morph (<=130B, 34ms)          | TotL=27.5% | UpAvg/Pk= 7.8/131.1ms | OutU=16/ 87(max113)ms | Clump= 3.1/s | OOO= 11 | 85-130B= 85/ 85 | >130B=25/25(pk+0.04ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #5 NEW: 22K Congestion Pipe (<=130B, 0-Timer)      | TotL=25.6% | UpAvg/Pk=85.1/110.9ms | OutU=17/ 39(max 40)ms | Clump= 2.4/s | OOO=  0 | 85-130B= 81/ 85 | >130B=25/25(pk+0.03ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #6 NEW: 0%-Loss RevClump 88/122 (48ms, <=130B)     | TotL= 0.0% | UpAvg/Pk=35.6/152.0ms | OutU=16/ 82(max117)ms | Clump=18.5/s | OOO=121 | 85-130B= 85/ 85 | >130B=25/25(pk+0.03ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #7 NEW: A/B InOrder 92/130 (85B+ FIFO, <=130B)     | TotL=30.0% | UpAvg/Pk= 6.7/107.8ms | OutU=16/ 90(max124)ms | Clump= 3.1/s | OOO=  0 | 85-130B= 85/ 85 | >130B=25/25(pk+0.08ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #8 NEW: BiDir #4-Style 92/130 + AllDown (6% + 38ms) | TotL=28.6% | UpAvg/Pk= 8.0/132.7ms | OutU=16/ 90(max117)ms | Clump= 1.4/s | OOO= 12 | 85-130B= 85/ 85 | >130B=25/25(pk+0.05ms) | DownDrop= 5.4% DownAvg= 7.4ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #9 NEW: #4 Split Morph + 58ms 2-Tick Tail          | TotL=30.0% | UpAvg/Pk= 9.2/156.7ms | OutU=16/ 97(max122)ms | Clump= 2.6/s | OOO= 10 | 85-130B= 85/ 85 | >130B=25/25(pk+0.05ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Fast 37Hz (27ms)] #10 NEW: #4 Tight-Gap 0.82x Split Morph            | TotL=33.9% | UpAvg/Pk=10.3/141.5ms | OutU=16/ 97(max125)ms | Clump= 2.2/s | OOO= 15 | 85-130B= 85/ 85 | >130B=25/25(pk+0.03ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #1 OLD: v14 #4 Classic Morph (<=130B)              | TotL=30.6% | UpAvg/Pk= 2.5/ 26.9ms | OutU=16/ 84(max117)ms | Clump= 0.8/s | OOO=  9 | 85-130B= 56/ 85 | >130B=25/25(pk+0.03ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #2 OLD: v15 #6 Locked 1.22x (<=130B)               | TotL=30.0% | UpAvg/Pk= 0.0/  0.1ms | OutU=16/ 83(max133)ms | Clump= 0.0/s | OOO=  0 | 85-130B= 55/ 85 | >130B=25/25(pk+0.05ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #3 OLD: v8 #7 Exact 75/165 ALL                     | TotL=33.3% | UpAvg/Pk= 0.0/  0.2ms | OutU=16/ 99(max117)ms | Clump= 0.0/s | OOO=  0 | 85-130B= 59/ 85 | >130B=12/25(pk+0.04ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #4 OLD: v18 #7 Split Morph (<=130B, 34ms)          | TotL=30.0% | UpAvg/Pk= 8.1/141.9ms | OutU=16/ 87(max134)ms | Clump= 2.4/s | OOO= 11 | 85-130B= 85/ 85 | >130B=25/25(pk+0.08ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #5 NEW: 22K Congestion Pipe (<=130B, 0-Timer)      | TotL=24.7% | UpAvg/Pk=84.2/110.4ms | OutU=17/ 39(max 41)ms | Clump= 2.2/s | OOO=  0 | 85-130B= 79/ 85 | >130B=25/25(pk+0.03ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #6 NEW: 0%-Loss RevClump 88/122 (48ms, <=130B)     | TotL= 0.0% | UpAvg/Pk=32.2/149.7ms | OutU=15/ 82(max117)ms | Clump=17.2/s | OOO=112 | 85-130B= 85/ 85 | >130B=25/25(pk+0.07ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #7 NEW: A/B InOrder 92/130 (85B+ FIFO, <=130B)     | TotL=30.3% | UpAvg/Pk= 6.8/105.9ms | OutU=16/ 95(max122)ms | Clump= 3.7/s | OOO=  0 | 85-130B= 85/ 85 | >130B=25/25(pk+0.20ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #8 NEW: BiDir #4-Style 92/130 + AllDown (6% + 38ms) | TotL=28.9% | UpAvg/Pk= 8.8/133.0ms | OutU=16/ 93(max123)ms | Clump= 3.2/s | OOO= 13 | 85-130B= 85/ 85 | >130B=25/25(pk+0.07ms) | DownDrop= 3.4% DownAvg= 7.3ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #9 NEW: #4 Split Morph + 58ms 2-Tick Tail          | TotL=28.3% | UpAvg/Pk= 7.8/149.0ms | OutU=16/ 89(max114)ms | Clump= 2.9/s | OOO= 12 | 85-130B= 85/ 85 | >130B=25/25(pk+0.04ms) | DownDrop= 0.0% DownAvg= 0.0ms
    impairment_test.go:5620: [SIM PACK v26 Slow 24Hz (41ms)] #10 NEW: #4 Tight-Gap 0.82x Split Morph            | TotL=33.3% | UpAvg/Pk= 8.7/131.3ms | OutU=16/ 97(max120)ms | Clump= 2.7/s | OOO= 12 | 85-130B= 85/ 85 | >130B=25/25(pk+0.04ms) | DownDrop= 0.0% DownAvg= 0.0ms
--- PASS: TestSimulatePackV26AllTenPresetsReal60Pps (12.47s)
PASS
ok  	fieldnetsim/engine	13.497s
```

### 2. Android Release Unit Tests
Command:
```bash
./gradlew testReleaseUnitTest --no-daemon
```
Result: **`BUILD SUCCESSFUL in 3m 1s` (`:app:testReleaseUnitTest` PASS)**

---

## Status
- Ready for **Chat 1 Two-Part Fresh-Eyes `flash` Audit** on `main`.
- `releases` branch was **NOT** touched and **NO APK** was built. Stopping now to wait for Chat 1 approval.
