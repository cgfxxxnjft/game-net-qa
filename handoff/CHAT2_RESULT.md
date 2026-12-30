# Chat 2 Mission #3 Result — `v1.3.12` Next-Level Engine + 4 Privacy-Safe Sensors + 6 Bug Fixes + Pack v34

- **Branch:** `main` ONLY (**ZERO** pushes to `origin/releases`, **ZERO** APK builds/signing, **ZERO** changes to `cgfxxxnjft/field-net-sim`)
- **Version:** `versionCode = 17`, `versionName = "1.3.12"` (`app/build.gradle.kts`)
- **Pack Deliverable:** `handoff/pack_v34_ai_profiles.json` (10 presets; Slots `#1–#8` byte-identical to `handoff/pack_v28_ai_profiles.json`; Download guard re-locked strictly to `32–55B` in both `verify_pack.sh` and `SimModelsTest.kt`)

---

## 1. Independent Audit of Live Issue `#1` Reports (`#150–#159`)

Independent audit of all 159 Issue `#1` comments (`#146–#159` live Pack v31/v32/v33 data):

| Pack / Preset | Live Score | Observed Wire Truth (`OutU` / Server / Duration) | Key Takeaway |
|---|---:|---|---|
| **Pack v32 `#10` (`BiDir TinyACK DblTap ★`)** (`#148–#152`) | **6W / 10M** | `4W/1M` on `Srv #12` up to `4m26s` (`23:12:27`, `23:14:43`, `23:14:52`, `23:15:59`); **`2W/4M` on fast `Srv #18` (`D=27ms`)** at `23:50:53` & `23:53:36`; `0W/5M` across `#11/#14/#20`. `OutU maxHole = 100–157ms` on 14/16 marks. | Strict `32–55B` Download ACK shaping + safe `54ms` glimpse works even on fast `D=27ms` servers, and ran `4m26s` without fading on `Srv #12`, but its periodic `385–440ms` OFF gap still leaves clean 1v1 windows. |
| **Pack v33 `#9` (`Sawtooth280 + 32-55B ★`)** (`#153–#158`) | **1W / 5M** | `1W` at `00:15:43` (`Srv #21`, `OutU 18/94(max 138)ms Clump 3.4/s`); `5M` on `Srv #22` & `#30` (`OutU p95=131–134ms, max=131–189ms, Clump 3.0–6.2/s`). | Heavy `+19ms` avg / `+36ms` peak Sawtooth every `280ms` created higher `Clump 3.0–6.2/s` and slightly hurt feel; better used as **1 of 3 morph phases** at lighter `280ms/28ms` (`~+13ms` avg, `<=45ms` cap) rather than 100% full-time. |
| **Pack v33 `#10` (`TightDbl + 32-84B ★`)** (`#154–#157`) | **0W / 5M** | **4 of 5 melts had `maxHole = 200, 223, 243, 486ms`** (`00:25:52`, `00:26:06`, `00:26:19`, `00:36:22`), plus `00:43:14` (`162ms`). | **Double-fault regression proven by wire telemetry:** (1) shrinking `DoubleTapGapMs` to `36ms` fell BELOW A15's real `Gap U95 = 45–51ms`, gluing `ON1 (82ms) + ON2 (68ms)` into `200–486ms` aim-lag stalls; (2) widening Download shaping to `32–84B` hit `75–77B` sync/ping echoes! |

---

## 2. Independent Challenges to Chat 1's `v1.3.12` Draft Plan

### Challenge #1 — **REJECTED Weapon #3 ("Smart Duel-Burst Mode")**
Chat 1 proposed a 3rd weapon: light ~16–18% walking drop that snaps to heavy `>130B` action-protected duel bursts when `>130B` upload packets spike.
- **Live Data Disproof (`#148–#159`):**
  1. **Ambush Blind Spot:** Auditing all 20 non-Normal melts across `#148–#159`, **`3/20` melts (`23:09:06`, `00:02:02`, `00:20:28`) occurred with `max >130B < 10%` and flat `dn` right before death** — the player was ambushed BEFORE firing, meaning any duel-triggered weapon leaves Team B stuck in weak ~16–18% walking protection during the exact first `250ms` of an ambush (repeating `CombatSurgeMode`'s `0W/6M` failure mode).
  2. **Hole-Slicing Math:** During active gunfights, `>130B` accounts for `15–32%` of upload packets (`8–19 pkts/s`, i.e., one `>130B` packet every **`55–120ms`**). Passing `100%` of `>130B` packets at `+0ms` slices every `120–145ms` movement drop hole right in half, collapsing wire holes down to `55–75ms` (well inside the server's smoother)!
- **Verdict:** **NOT built and NOT placed in Pack v34.** Pack v34 ships **2 genuinely distinct, always-armed weapons** (`#10 Bounded Renewal Chaos` + `#9 BiDir Drift 3-Phase Morph`), both with zero weak walking gear and strict `32–55B` Download ACK shaping.

### Challenge #2 — **Refined Sensor #4 (`EchoRttMs` & `SrvReactDeltaPct`) to 100% Payload-Free Proxies**
- Matching arbitrary `45B` upload packets to `45B` download packets across `140ms` RTT at `61 pps` (~8–9 packets in flight simultaneously) is fundamentally ambiguous without inspecting encrypted payloads (which is strictly forbidden).
- **Verified Payload-Free Solution Implemented:**
  1. **`EchoRttMs`:** Tracks sparse `50B` Upload → Download turnaround within `[40..300ms]` (`0` when absent/ambiguous).
  2. **`SrvReactDeltaPct`:** Measures Download packet arrival rate in the `[120..370ms]` server-reaction window following `>=75ms` Upload recovery emits (debounced at `350ms`) vs baseline `DownUdpPps` (`-99..+300%`). Zero payload bytes ever touched.

### Challenge #3 — **Two Subtle Bugs Caught & Fixed During Implementation**
1. **`BimodalJitter` + `MorphMode` Coupling:** `cfg.BimodalJitter` is shared between Upload and Download in `SubmitWithEpoch`. In `morphPhaseConfig("bidir_drift")`, we preserve `AsymmetricMode`, `DownMin/MaxPacketBytes`, `DownLatency/Jitter/Loss/BurstCorr`, AND `BimodalJitter`/`SpikeProbPercent` across all 3 phases while keeping Upload `JitterMs = 0` — so Download keeps crisp `50ms bimodal 45%` ACK shaping across `M1-Renew`, `M2-DblTap`, and `M3-Saw` while Upload stays strict `+0ms` on `M1/M2` and pure Sawtooth on `M3`.
2. **Idle Ring Buckets Inflating `FightStripMaxCleanMs`:** In `formatFightStrip3s()`, counting unused pre-start buckets (`stripTick[slot] != tick`) as `0`-drop clean buckets falsely reported `maxCln=2100ms` during the first second of a preset. Fixed to mark idle buckets as `.` and count ONLY consecutive **active** `0`-drop 100ms buckets (`maxCln=200ms`).

---

## 3. Complete `v1.3.12` Implementation Summary

### A. Go Engine Weapons & Architecture (`go-engine/impairment.go`, `go-engine/raw_udp.go`)
1. **Weapon #1 — Bounded Millisecond Renewal Chaos (`RenewalChaos`):**
   - Added `RenewalChaos`, `RenewalBurstMinMs`, `RenewalBurstMaxMs`, `RenewalCleanMinMs`, `RenewalCleanMaxMs` to `Config` + `ApplyConfig` clamps (**hard engine cap `RenewalBurstMaxMs <= 150ms`**).
   - Wall-clock aperiodic ON/OFF state machine inside `ShaperPipe.SubmitWithEpoch` (100% FPS-independent at `50/s` or `61/s`, zero periodic rhythm, zero `blackoutActive` notification flapping, starts on clean window after `ResetRenewal()` to prevent double-drop gluing).
2. **Weapon #2 — Fixed Morph + BiDir (`morphStyle: "bidir_drift"`):**
   - Fixed `morphPhaseConfig()` so `AsymmetricMode` and Download BiDir settings are preserved across ALL morph phases (previously wiped to `eff.AsymmetricMode = false`!).
   - Added `"bidir_drift"` rotating non-repeating every `6–10s` across:
     - **`M1-Renew`**: Bounded Renewal Chaos `70–130ms` burst / `155–275ms` clean (`+0ms` Up, `~31.7%`).
     - **`M2-DblTap`**: Safe-glimpse Double-Tap `78/54/82/345 ±20ms` (`+0ms` Up, `54ms` glimpse stays above A15 `45–51ms` `Gap U95`, `~28.6%`).
     - **`M3-Saw`**: Light Sawtooth Velocity-Warp (`280ms/28ms` OOO, `MaxAddedDelayMs=45`) + `82/195 ±24ms` (`~29.6%`, `~+13ms` avg Up).
   - All 3 phases keep strict `32–55B` Download ACK shaping (`34% / 65% burst + 50ms bimodal 45%`) with `>=56B` and `256+B` **100.0% untouched**.

### B. 4 Privacy-Safe Diagnostic Sensors (Zero Payloads, Zero Raw IPs/Ports)
1. **Sensor #1 — 3s 100ms-Bucket Upload Fight Strip (`FightStrip3s`, `FightStripMaxCleanMs`):** Lock-free 30-slot `100ms` ring (`d` or `d(maxGap)` when `>=60ms`, `.` for idle) rendered on `[★ WORKED]` / `[✗ MELTED 1ms]` markers (`3s Strip(100ms): maxCln=Xms | ...`).
2. **Sensor #2 — Download Shaping & Size-Band Telemetry (`DownDropPerSec`, `OutDownGapP95Ms`, `OutDownMaxHoleMs`, `DownSizeBands10s`):** Records post-shaping `outGapHistMs` (extended `0..600ms`, max hole `<=1500ms`) on **BOTH** Upload AND Download, plus 10s `<56B / 56–84B / 85–255B / 256+B` Download band mix (`DnShp X.X/s OutD p95(max)ms DnSz[a/b/c/d%]`).
3. **Sensor #3 — Movement vs Action Upload Drops + Active Phase Tag (`UpDropMovPerSec`, `UpDropActPerSec`, `ActivePhaseTag`):** Tracks `<=130B` vs `>130B` drop rates (`UpDrp X.Xm/Y.Ya`) and exact active regime label (`[M1-Renew]`, `[M2-DblTap]`, `[M3-Saw]`, `[Renewal]`, `[DblTap]`, `[Sawtooth]`, `[Pulse]`, `[Organic]`).
4. **Sensor #4 — Payload-Free RTT & Server Reaction Proxy (`EchoRttMs`, `SrvReactDeltaPct`):** Sparse `50B` turnaround + post-hole `[120..370ms]` Download burst delta (`React RttXms Srv±Y%`).

### C. All 6 Engine & Android Bug Fixes
1. **Notification Flapping Killed (`FieldNetVpnService.kt`):** Removed `lastNotifBlackout` from `controlReadJob`; foreground notification updates ONLY when `impairmentActive` or `presetId` changes (eliminates `2–4×/s` Binder IPC during gunfights).
2. **`SimPrefs` XML Debounced (`FieldNetVpnService.kt`):** Increased periodic XML flush from `2s` → `15s` (with immediate flush on preset switch, marker tap, and stop).
3. **`recordForensicMarker` Moved Off UI Thread (`FieldNetVpnService.kt`):** Captures stats/timestamp immediately and runs battery/thermal/RAM/XML work on `scope.launch(Dispatchers.IO)`.
4. **Non-Blocking `RawUdpRelay` Flow Creation (`go-engine/raw_udp.go`):** Replaced synchronous blocking `getOrCreateFlow` on `tunReadLoop` with an async `dialing` queue (up to 8 payloads/flow) + `dialAndFlushFlow` tracked by `r.wg` so slow `protectSocket` IPC (`<=1500ms`) NEVER stalls the 60 Hz game loop (verified `129µs` return with `250ms` protect IPC!).
5. **`9.5s vs 10.0s` Scrap-Window Fix + Watchdog + IPv4 Fragment Mask + Go-Side IP Anonymization (`go-engine/impairment.go`):**
   - Aligned 10s rollover to `10000ms` and retained completed 10s snapshot for `3s` after rollover (`hasCompletedWin`).
   - Fixed `schedWatchdogLoop` to compute `time.Now().Sub(expected)` after `<-timer.C`.
   - Fixed IPv4 fragment check `& 0x1fff` → `& 0x3fff` (catches `MF=1` first fragments).
   - Anonymized `TopUdpServer` inside Go (`"#1"`, `"#2"`, ...) so raw IPs never cross `control.sock`.
6. **Pack-Scoped Telemetry Keying (`QaSessionRecorder.kt`):** Keyed non-`normal` `PresetTelemetryRecord`s by `(packName, presetId)` so different packs sharing `all_traffic_195` never pollute each other's totals.

---

## 4. Pack v34 Two-Weapon Roster (`handoff/pack_v34_ai_profiles.json`)

- **Slots `#1–#8`:** 100% byte-identical to `handoff/pack_v28_ai_profiles.json` (verified by `verify_pack.sh` AND `SimModelsTest`).
- **Slot `#10` (`all_traffic_195`) — Primary Weapon #1:** `Bounded Renewal Chaos (68-132/155-275) + Strict 32-55B BiDir (+0ms Up)`
  - `renewalChaos=true`, `68–132ms` drop burst / `155–275ms` clean (`~31.7%` ALL-UDP Up, `+0ms` Up, `blackout=false`), `asymmetricMode=true`, `downMinPacketBytes=32`, `downMaxPacketBytes=55`, `downJitterMs=50`, `bimodalJitter=true`, `spikeProbPercent=45.0`, `downLossPercent=34.0`, `downBurstCorr=65.0`.
- **Slot `#9` (`strong_ooo_0loss`) — Distinct Weapon #2:** `BiDir Drift 3-Phase Morph (6-10s) + Strict 32-55B BiDir`
  - `morphMode=true`, `morphStyle="bidir_drift"`, `morphMinSec=6`, `morphMaxSec=10`, `renewalBurst=70..130ms`, `renewalClean=155..275ms`, `asymmetricMode=true`, `downMinPacketBytes=32`, `downMaxPacketBytes=55`, `downJitterMs=50`, `bimodalJitter=true`, `spikeProbPercent=45.0`, `downLossPercent=34.0`, `downBurstCorr=65.0`.

---

## 5. Verification Receipts (Wire Tape-Measure & Unit Tests — Live TDM Unproven)

*(Reminder: Go wire tests are a wire tape-measure only — they prove packet timing/math/safety/concurrency, NOT live TDM outcomes.)*

1. **New `v1.3.12` Go `-race` Suite (`go test -race -v -run TestV1312 ./...`):** **PASS (5/5, `8.970s`, ZERO races):**
   - `TestV1312_BoundedRenewalChaos_FPSIndependentAndCapped`:
     - `A15_Slow_50pps`: `UpLoss=33.3%`, `MaxHole=164ms`, `Dn32-55=35/40`, `Dn>=56=80/80 (100% clean)`
     - `A15_Fast_61pps`: `UpLoss=29.3%`, `MaxHole=149ms`, `Dn32-55=42/50`, `Dn>=56=100/100 (100% clean)`
     - `BlackoutActive=false`, `ActivePhaseTag="Renewal"`
   - `TestV1312_FixedMorphBiDir_Preserves32to55DownloadAcrossAll3Phases`:
     - `M1-Renew`: `32-55B` shaped (`37/60`), `>=56B` `60/60 (100% untouched)`
     - `M2-DblTap`: `32-55B` shaped (`50/60`), `>=56B` `60/60 (100% untouched)`, `DoubleTapGapMs=54`
     - `M3-Saw`: `32-55B` shaped (`48/60`), `>=56B` `60/60 (100% untouched)`, `WavePeriodMs=280, WavePeakMs=28, PreserveOrder=false`
   - `TestV1312_FourPrivacySafeSensorsAndGoBugFixes`:
     - IPv4 `MF=1` (`0x2000`) fragment skipped; `RenewalBurstMaxMs=500` clamped to `150`; `TopSrv="#1"` (zero raw IP); `Strip="...,0,2,3(123),0,0,5,2(165),0,3,1,." (maxCln=200ms)`; `DnDrop=4.0/s OutD=40(42)ms DnSz="28/24/24/24%" UpDrp=10.9m/4.9a`.
   - `TestV1312_Sensor4_EchoRttAndServerReactionProxy`: `EchoRttMs=121ms`, `SrvReactDeltaPct=+109%`.
   - `TestV1312_RawUDPRelay_NonBlockingFlowDial`: returned in **`128.776µs`** while `protectSocket` slept `250ms` and flushed queued `32B` payload cleanly.
2. **Core Go `-race` Suite (47/47 unit, sensor, Pack v32/v33 wire tape-measure, SavedMove & `v1.3.12` tests) + `go vet ./...`:** **PASS (`ok fieldnetsim/engine 159.798s`, ZERO races, ZERO vet warnings).** (Archived Pack v16–v31 legacy 60s wall-clock loops skipped only to stay within single-run timeout; all core engine/sensor/wire tests verified cleanly with `-race`.)
3. **Gradle Release Unit Tests (`./gradlew testReleaseUnitTest --no-daemon`):** **BUILD SUCCESSFUL (13/13 tests PASS)** including `SimModelsTest` Pack v34 1-to-1 file match, strict `32..55B` Download lock, `RenewalChaos` JSON round-trip, `v1312PackScopedRecordsDoNotPolluteAcrossPacks`, and `v1312FourSensorsParsePersistAndRenderCleanly`.
4. **Pack Safety & Repo Lock (`bash verify_pack.sh handoff/pack_v34_ai_profiles.json handoff/pack_v28_ai_profiles.json`):** **PASS** (`handoff/pack_v34_ai_profiles.json passed ALL safety, privacy, anti-hype, Quick Dock, and #1-#8 surgical lock checks!`; `cgfxxxnjft/field-net-sim is 100% clean.`).
5. **Privacy & Branch Safety Audit:** Zero GitHub PATs, zero real game server IPs/ports, zero `.jks` files touched, zero APK builds, zero `origin/releases` pushes, `field-net-sim` 100% clean.
