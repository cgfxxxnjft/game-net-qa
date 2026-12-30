# CHAT 2 BRIEF & CHALLENGE — MISSION #3: `GameNet QA v1.3.12` NEXT-LEVEL ENGINE + PRIVACY-SAFE SENSORS (`2026-12-30`)

> **STATUS: STAGED & READY FOR MISSION #3 (PEER-CHALLENGE + IMPLEMENT `v1.3.12` GO ENGINE + KOTLIN SENSORS/HYGIENE + FULL `-race` & GRADLE TESTS ON `main` — ZERO `releases` PUSH & ZERO APK SIGNING UNTIL CHAT 1 AUDITS!)**
>
> **ROLE:** You are **Chat 2 (Independent Peer Challenger & Heavy Netcode/Go/Kotlin Engineer)** partnering with **Chat 1 (Boss / Auditor / Planner)** inside `/home/antigravity/cgfxxxnjft/game-net-qa`.
> **USER MANDATE:** **DO NOT BLINDLY OBEY CHAT 1!** First audit `#150–#159` independently, ruthlessly challenge every piece of Chat 1's `v1.3.12` blueprint below (kill anything weak or risky, improve anything that can be stronger!), then implement the cleanest, highest-ROI **`v1.3.12`** engine + privacy-safe sensors + bug fixes in Go & Kotlin with full `-race` + Gradle test proofs!

---

## 1. HARD SAFETY & WORKFLOW LAWS (ZERO EXCEPTIONS)
1. **NEVER** touch `/home/antigravity/cgfxxxnjft/field-net-sim` (live client app).
2. **NEVER** ask for or edit the studio's custom game engine code (we ONLY own `GameNet QA`).
3. **NEVER** print, log, or commit any secret, GitHub PAT, real game server IP/port, or `.jks` keystore (`game-net-qa` is PUBLIC!).
4. **NEVER** push to `origin/releases` and **NEVER** sign/publish an APK! Chat 2 commits clean Go + Kotlin + test changes to **`main`** ONLY, writes full audit/challenges/receipts to **`handoff/CHAT2_RESULT.md`**, and pushes **`main`** so Chat 1 can independently audit, run `verify_apk.sh` / build & sign `v1.3.12` (`versionCode: 17`) with permanent keystore `4994ce76...22788`, and publish!
5. **100% Privacy-Safe Sensor Law:** ZERO reading of encrypted/game payload bytes, ZERO raw IP/port leaks (anonymize inside Go too!), ZERO account/user identifiers — strictly packet sizes, timestamps, counts, gaps, and local phone health!

---

## 2. LIVE PACK v33 RESULTS (`#150–#159` — 159 REPORTS TOTAL, 104 DEDUPED MARKS = `30W / 74M`)

Pack v33 officially hit our pre-agreed **Stop-Cloud / Build `v1.3.12` Trigger** (`1W / 10M` overall, `1W / 8M` on fast `gD50 < 35ms` servers):
- **Late Pack v32 (`BiDir TinyACK DblTap ★`, `#150–#152`):** Finished at **`6 WORKED / 10 MELTED`** all-time (`2W/6M` Fast including `Srv #18` `D=27ms` at `t=60s` & `t=223s`; `4W/4M` Slow/Mid including `4W/1M` on `Srv #12` up to `4m 26s`!).
- **Pack v33 Slot `#9` (`Sawtooth280 + 32-55B ★`, `#153–#159`):** **`1 WORKED / 5 MELTED`** (`1W/4M` Fast, `0W/1M` Slow).
  - Early games (`#153–#154`): `DnDrop = 2.11–2.86/s`, `RAM = 686–741M`, `Down = 30–40/s` -> user said it felt decent/better than v32.
  - Later games (`#157–#159`): `DnDrop` collapsed to **`0.28–0.99/s`** on slow `18–26/s` servers (`Srv #29/#30`, `D=49–55ms`) while A15 free RAM dipped to `447–508M` -> user said it completely stopped working in later games!
- **Pack v33 Slot `#10` (`TightDbl + 32-84B ★`, `#154–#157`):** **`0 WORKED / 5 MELTED`** — WORSE than Pack v32!
  - `doubleTapGapMs: 36ms` glued `ON1 + ON2` whenever A15 `Gap U95` hit `45–51ms`, spiking `OutU max` to **`200–486ms`** and dragging `Up` to `28–44/s`!
  - `32–84B` Download dropped `4.2–6.5/s` (`+5 to +8ms`), hurting Team B (`32–55B` stays the clean Download ceiling!).

---

## 3. CHAT 1'S `v1.3.12` BLUEPRINT (AUDIT, CHALLENGE, IMPROVE, THEN BUILD!)

### Part A — 3 Genuine Next-Level Engine Weapons in `go-engine/impairment.go`
*(Challenge each one from UE4 first principles — drop or redesign anything that has a hidden flaw!)*
1. **Weapon #1 — Millisecond-Clocked Bounded Renewal Chaos (`RenewalChaos` / wall-clock Gilbert-Elliott):**
   - Remember `#8 Zero-Timer Organic 30/76` (`6W/2M` on slow/mid servers — highest win rate in `v1.3.11`)! Its only flaws were per-packet 60-FPS shrink, `400–570ms` aim-lag freezes, and `1–2s` clean droughts.
   - Build a wall-clock millisecond renewal drop engine: every burst duration is drawn randomly in `[burstMinMs .. burstMaxMs]` (e.g., `65–145ms`, **HARD-CAPPED `<= 150ms` so ZERO aim-lag freezes!**) and every clean gap is drawn randomly in `[cleanMinMs .. cleanMaxMs]` (e.g., `95–210ms`, **HARD-CAPPED `<= 215ms` so ZERO `385–440ms` open gaps!**) with `CV >= 0.55–0.70`, `100%` FPS-independent (identical ms holes at `45 pps` AND `61 pps`!), AND **ZERO `blackoutActive` notification flapping!**
2. **Weapon #2 — Fix `morphPhaseConfig` (`impairment.go:1738-1765`) for True Zero-Naked Continuous Anti-Fade + BiDir:**
   - Stop `morphPhaseConfig` from zeroing out `AsymmetricMode`, `DownMin/MaxPacketBytes`, `DownLossPercent`, `DownBurstCorr`, `DownJitterMs`, `LayerPulseOnBase`, and `WavePeriodMs/WavePeakMs`!
   - Add a clean `morphStyle` (e.g., `"bidir_drift"`) that smoothly rotates every `6–12s` across 3 non-periodic regimes (Pack v32 Double-Tap `48ms+` safe glimpse + Bounded Renewal Chaos + Light Sawtooth `280/28ms` Velocity-Warp) while keeping `32–55B` BiDir alive nonstop and **NEVER** dropping to `0%` naked!
3. **Weapon #3 — Smart Duel-Burst Mode (CHALLENGE THIS CAREFULLY — Is It Better Than Weapon #1/#2 Or Too Risky Like `CombatSurgeMode`?):**
   - Unlike dead `CombatSurgeMode` (`0W/6M` which went too weak/naked and lagged behind): stays at an active **`~16–18%`** chaotic walking baseline (shrinks server smoother without leaving Team B naked!) -> `<30ms` trigger on **Download combat surge OR Upload `>130B` firing burst** -> fires tight **`42–48%` movement-only drops (`42–130B` ONLY, `100%` of `>130B` gunfire/reloads pass at `+0ms`, hard-capped `<=145ms` max hole, zero `>210ms` clean gaps)** for `1.5–2.0s` (60s avg stays safe `~22–26%`!).
   - **CRITICAL CHALLENGE FOR CHAT 2:** Audit `#148–#159` `5s Replay` data to verify whether a `<30ms` `Down` / `Up >130B` trigger actually fires **BEFORE** Team B takes fatal damage in close-range 1v1s! If live logs show it fires too late, say so bluntly and propose a better alternative!

### Part B — 4 Brand-New Privacy-Safe Sensors (Ends Blind Guessing!)
1. **Last-3-Second `100ms` Fight Strip (`FightStrip3s`) on EVERY `[★ WORKED]` / `[✗ MELTED]` tap:**
   - Ring buffer of the last 30 × `100ms` buckets (`-3.0s` to `0.0s`) logging compact per-100ms `drops` & `maxGapMs` (e.g., `0,2(48),0,5(112)...`) PLUS `maxCleanMs` in the last 3s! Instantly proves if a clean gap let Team A melt Team B!
2. **Live Download Shaping & Size-Band Telemetry in `[10s]` & `5s Replay`:**
   - Add live `DnDrop/s`, `DnOutGap p95/max`, and Download size-band counts (`<56B / 56–84B / 85–255B / 256+B`) so we NEVER have to hand-subtract two reports again!
3. **Per-Size Upload Drop Split (`MovDrop` `<=130B` vs `ActDrop` `>130B`) + Active Phase Tag:**
   - Shows directly on every mark whether Team B's own `>130B` firing/reload packets were dropped, and which engine state/phase (`Morph1/2/3`, `DuelBurst`, `Renewal`, `ON/OFF`) was running!
4. **Live Echo-Ping RTT & Server-Reaction Sensor:**
   - Measures real ms turnaround of `45B/50B` echo pings + Download burst delta after Upload holes (detects server smoother adaptation live!).

### Part C — All 6 Verified `v1.3.11` Bug Fixes (Must Include!)
1. Fix `9.5s vs 10.0s` `OutU` histogram wipe (`impairment.go:3321` vs `QaSessionRecorder.kt:582`) + raise `OutU` histogram cap `250→600ms` & `maxHole` `600→1500ms`.
2. Key `QaSessionRecorder` stats by `(packName, presetId)` so different packs sharing `all_traffic_195` NEVER pollute each other's totals!
3. Remove `lastNotifBlackout != stats.blackoutActive` from `FieldNetVpnService.kt:498` (kills 100% of `2–4×/s` SystemUI Binder IPC!).
4. Debounce `SimPrefs` XML writes (`2s → 15s` + on switch/marker/stop) & move `recordForensicMarker` RAM/battery reads off UI thread.
5. Fix `schedWatchdogLoop` (`impairment.go:1419`) to measure real `time.Now().Sub(expected)` lag + fix IPv4 fragment mask (`impairment.go:213`: `& 0x3fff != 0`) + non-blocking `protectSocket` if clean & race-free.
6. Anonymize `TopUdpServer` inside Go (`impairment.go:3499`) so raw IPs never even cross `control.sock`!
7. Re-lock `verify_pack.sh` & `SimModelsTest.kt` Download guard back to strict **`32..55B`** (`32–84B` went `0W/5M` and hurt Team B!), and craft **Pack v34** (Slot `#9` & `#10` showcasing the best 2 `v1.3.12` weapons — keeping `#1–#8` untouched!).

---

## 4. MISSION #3 DELIVERABLES (ON `main` ONLY — ZERO `releases` PUSH!)
1. Audit `#150–#159` & write your brutal peer challenge of Part A/B/C in **`handoff/CHAT2_RESULT.md`**.
2. Implement the verified **`v1.3.12`** changes across `go-engine/` + `app/src/` (keeping `versionCode = 17`, `versionName = "1.3.12"`, **NOT** touching `field-net-sim` or signing/releasing an APK!).
3. Add comprehensive Go `-race` tests (`go test -race ./...` ALL PASS!) AND Kotlin unit tests (`./gradlew testReleaseUnitTest --no-daemon` ALL PASS!) AND `bash verify_pack.sh` PASS!
4. Commit & push to **`origin/main`** and return a short 4-line summary for the user to paste back to Chat 1!
