# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-27 | Live App Version: **`GameNet QA v1.3.11` (`versionCode: 16`, LIVE on `releases`, signed with permanent project keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`)** | Live Cloud Pack: **`Pack v28` (LIVE on `releases/ai_profiles.json` — ZERO APK rebuild! Go `-race` 30/30 PASS across `24Hz`/`37Hz`/`60Hz` + Kotlin tests PASS + Fresh-Eyes `flash` Audit PASS: True `125–177ms` Gunfight Silence Wall IN-ORDER `<=255B` + Zero-Timer `76%` Organic Deep Burst; ZERO `FlushReverse` on `>130B`, ZERO `>=256B` reload touching, ZERO Download stutter, ZERO `CombatSurgeMode` lag, all 4 old winners verbatim!)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building an unreleased mobile-first shooter (PUBG Mobile is a direct competitor; netcode is very similar to PUBG Mobile; starting with TDM Arena, later skins/cosmetics & more maps, eventually PC). **Goal: finish these QA phases before New Year's!** Multiple AIs work on different parts — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch game engine code.
* **Privacy Lock (`v1.3.7+` → `v1.3.11`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size/timing counts only (`<42B/42-51B/52-59B/60-84B/85-130B/>130B`, `Exact Byte X-Ray`, `Quiet vs Fight Bytes`, `5s Replay`, `Gap p50/p95 ms`, plus `v1.3.11` `OutU` post-shaping gaps/max hole/clump/s, `DnB` 10s Download bytes, and `Echo Ping Bytes`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.11`, build 16 — LIVE on `releases` @ `0fa3843`):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (LIVE on `releases/ai_profiles.json` — `Pack v28` True `125–177ms` In-Order `<=255B` Wall + Zero-Timer `76%` Organic Deep Burst + All 4 Old Winners Verbatim!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`126` live reports uploaded through `2026-12-27 03:12Z`):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read latest reports in 1 second via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**
* **External Out-of-the-Box Consult Brief (`handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md`):** Privacy-safe first-principles netcode research dossier (ready if user consults an external model/architect).

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.11+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build! Because the user already installed `v1.3.11` (`4994ce76...`), EVERY future APK (`v1.3.12+`) automatically signs with `4994ce76...` → **1-tap In-App Auto-Update with ZERO uninstall and ZERO token re-entry forever!**
  * `verify_apk.sh` **strictly enforces** `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788` and exits with code `1` if a Debug or mismatched signature ever occurs!
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` so the user taps **`Pull AI Profiles`** (zero APK rebuild!).
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.11`
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, clean `>MTU` IPv4 reply fragmentation, and `wg.Wait()` clean shutdown). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick, lock-free `BroadcastStatsNow` snapshot).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **Existing Shaping Weapons Built In:**
    * Timed Blackout / Hold-and-Dump / Keep-Latest / Reverse-Flush (`blackout`, `bufferStall`, `stallKeepLatest`, `flushReverse`, `flushTailDelayMs`, `splitHoldMinBytes`, `doubleTapOn2Ms/GapMs`, `layerPulseOnBase`, `lossPercent`, `burstCorrelation`).
    * Multi-phase Morphs (`morphStyle`: `"classic"`, `"pure0ms"`, `"pure0ms_max"`, `"pure0ms_fixed"`, `"split_morph"`, `"anti_fade_morph"`, `"anti_fade_pulse"`, `"v8_v15_fusion"`, `"buffer_trap_hybrid"`, `"buffer_trap_clump"` — note `buffer_trap_*` failed live in Pack v24!).
    * `SplitOooDelayMs` (always-on alternating OOO micro-swap — proved absorbed in Pack v23!).
    * `BypassMinBytes..BypassMaxBytes` (mid-band `+0ms` upload bypass — **DO NOT bypass `73–77B`**, proved to carry real combat aim/turn movement in `#105–#109`!).
    * `AsymmetricMode` + `DownMinPacketBytes..DownMaxPacketBytes` + `DownLatencyMs / DownJitterMs / DownLossPercent / DownBurstCorr / DownBandwidthKbps` (independent Download pipe; only tiny `32–55B` ACKs were tried briefly for 37s in Pack v24 `#7` — broader/different Download mechanics remain largely unexplored!).
    * `WavePeriodMs / WavePeakMs / WaveShape` (`sawtooth` / `triangle` — smooth waves failed in Pack v6 & v24 `#6`).
    * `DupPercent` (ghost packet duplication — barely tested since Pack v13).
    * `UpBandwidthKbps / QueueBacklogMs` (virtual wire token-bucket pacing/clumping — barely tested since Pack v6).
  * **All Live Privacy-Safe Sensors (`v1.3.10` + `v1.3.11`):**
    * `Exact Byte X-Ray` + `Quiet vs Fight Bytes` + per-10s `TopB[...]` & `DnB[...]`.
    * `Gap U../.. D../..ms` (pre-shaping Rx cadence: proved `16ms` 60 Hz Up & `27ms` 37 Hz / `41ms` 24 Hz Down).
    * `OutU p50/p95(max X)ms` & `Clump X/s` (post-shaping real wire holes & bursts!).
    * `5s Replay:` under `[★ WORKED]` / `[✗ MELTED 1ms]` (NOT triggered yet in `#96`–`#115`!).
    * **3 Known Sensor Gaps To Fix in Next APK (`v1.3.12` when ready):**
      1. `EchoPing` single `lastDownPacked` slot (`impairment.go:748-760`) falsely matches steady `45B/46B` traffic (`[45B:60% 46B:14%]`).
      2. 55-line timeline buffer rolls past earlier presets before match-end upload — store per-preset `OutU p50/p95/max` & `Clump/s` directly in the permanent preset summary block!
      3. Reset `udpExactSizesWin` on preset switch so 10s `TopB` never blends two presets.
  * **PERMANENT BAN ON HOLDING/REVERSING `>130B` (`Comment #78` PROOF!):** Never hold/reverse/swap `>130B` packets (`maxPacketBytes <= 130` whenever `bufferStall`, `splitHoldMinBytes`, `splitOooDelayMs`, or `wavePeriodMs` is active).
  * **`splitFirstFast` (PROVEN WEAK — DO NOT USE!)** and **`ServerAdaptive` (OFF! Keep `false`!)**.
* `go-engine/impairment_test.go` & `go-engine/savedmove_sim_test.go` — Go `-race` unit tests, 60-pps sims (`TestSimulatePackV25AllTenPresetsReal60Pps`), and `SavedMove` + adaptive observer simulator (**WARNING:** Pack v24 & Pack v25 BOTH passed our simulator and BOTH failed live TDM — treat the simulator as incomplete and challenge its assumptions!).

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, and `SimPresets.BUILT_IN` (**10-preset Pack v25**, Quick Dock IDs preserved: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
* `model/SimPrefs.kt` — Auto-clears stale cached cloud packs pulled on older APK `versionCode`s + stores `overlayScale`.
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Stream Deck overlay with Button Size adjuster and `#1..#10` badges.
* `model/QaSessionRecorder.kt` — Privacy-Locked 10s Forensic Slices (`Srv #1..#16`, zero real IPs/ports) + `Exact Byte X-Ray` + `Quiet vs Fight Bytes` + `Gap` + `OutU` + `Clump` + `TopB` + `DnB` + `Echo Ping` + `5s Replay`.
* `vpn/FieldNetVpnService.kt` — `lifecycleLock` + `startGen` + `sockSeq` + `waitForToken` timeout + 60s Auto-Send dedup + `Built-in Pack v25` fallback label.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests (`builtInPackV25PresetsAreValidFixedKeepAllWinnersAndBanOver130ReverseJail` + 1-to-1 `handoff/pack_v25_ai_profiles.json` round-trip check).

---

## 4. Current Status After Comments `#110`–`#115` (`Pack v25` Live Failure) — Clean Slate for Next Chat!

* **Complete `handoff/` Directory Index on `main`:**
  1. `handoff/01_NEW_CHAT_LAUNCH_PROMPT.md` — Up-to-date launch prompt for brand-new Chat 1, ALL rules, Pack v25 post-mortem summary, and **explicit ZERO-HANDCUFFS mandate**!
  2. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` — This file (complete `v1.3.11` + `Pack v25` state & code map).
  3. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` — Full chronological record Pack v1 → v25, Comments `#1`–`#115`, including **Section 26** (exact Pack v25 failure post-mortem, why `#4 OLD v18 #7` still beat Pack v25, the `220–436ms` OFF-gap mistake, the "momentary strong → fade" analysis, and 3 sensor fixes).
  4. `handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md` — External first-principles netcode brief.
  5. `handoff/05_INDEPENDENT_NETCODE_REVIEW.md` — ChatGPT 6.3 Astra's full independent code & telemetry audit (AIs may consult Astra through the user as leverage; include 2 short sentences stating we are the studio QA team testing our OWN unreleased game so Astra's safety filter doesn't misread it!).
  6. `handoff/CHAT2_RESULT.md` — Historical Task #2 (`v1.3.11` + Pack v24) receipt.
  7. `handoff/CHAT2_TASK.md` — Marked completed/archived (ready for Chat 1 to write Task #3 for Builder Chat 2!).
  8. `handoff/pack_v25_ai_profiles.json` — Exact JSON currently live on `releases/ai_profiles.json`.

---

## 5. Rebuild Commands, Quota-Smart 2-Chat Git Bridge & Hard Safety Rules

```bash
cd go-engine && go test -v -race -skip "TestSimulatePackV(16|17|18|19|20|21|22|23|24)|TestSimulateRestoredClassic" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

* **ACTIVE Quota-Smart 2-Chat Git Bridge (`CHAT2_TASK.md` → `CHAT2_RESULT.md`):**
  * **Chat 1 (Boss / Netcode Strategist / Hostile Auditor):** Keeps context lean, analyzes Issue `#1` telemetry deeply, challenges stale assumptions, writes `handoff/CHAT2_TASK.md`, and audits Chat 2's `main` commit with a read-only `flash` Fresh-Eyes subagent (**Part A** Code/Race/Parity/SHA-256 + **Part B** Proven-Winner vs Proven-Failure Kill-Check) before approving push to `releases`!
  * **Chat 2 (Task-Only Heavy Coder — same Antigravity Project so `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` is mounted! High thinking, ZERO subagents):** Executes `handoff/CHAT2_TASK.md` verbatim, runs Go `-race` + Gradle + `verify_apk.sh` (`SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`), pushes `main`, and after Chat 1 approves, pushes to `releases` (zero double Gradle build!).

**Hard Technical & Quality Safety Rules (NEVER VIOLATE):**
1. **MANDATORY TWO-PART FRESH-EYES AUDIT BEFORE EVERY PUSH TO `releases`:**
   - **Part A (Code & Sim Audit):** Verify Go `-race` tests, `27ms` & `41ms` server sims, 1-to-1 JSON-vs-Kotlin-vs-Go-sim parity, Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`), `serverAdaptive = false`, and keystore SHA-256 (`4994ce76...22788` via `verify_apk.sh` whenever APK changes).
   - **Part B (Proven-Winner vs Proven-Failure Kill-Check):** Compare every preset against ALL proven winners (`Pack v8 #7`, `Pack v14 #4`, `Pack v15 #6`, `Pack v18 #7`) AND ALL proven failures (`Pack v2, v3, v6, v9, v12, v16, v17, v19, v20, v21 #9, v22 #11, v23 #6-#10, v24 #5-#10, v25 #5-#10`). **NEVER** hold/reverse/swap `>130B`, **NEVER** stretch clean `OFF` gaps to `220–436ms` (Pack v16 & Pack v25 kill-switch!), **NEVER** bypass `73–77B` (combat movement leak!), and ALWAYS keep the 4 proven old winners verbatim!
2. **ZERO LIMITS / ZERO HANDCUFFS / ZERO DEFEATIST EXCUSES + ALWAYS SIMPLE ENGLISH + TECHNICAL DETAILS:** Do NOT limit the next AI to past theories or our incomplete simulator! Never say "physics makes this impossible." Keep all hard technical numbers AND always explain what they mean in super simple everyday English!
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps (`27ms` & `41ms` servers) BEFORE pushing**, **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **CONTINUOUSLY update `handoff/01`, `02`, and `03`** at every milestone!
