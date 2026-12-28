# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-28 | Live App Version: **`GameNet QA v1.3.11` (`versionCode: 16`, LIVE on `releases`, signed with permanent project keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`)** | Live Cloud Pack: **`Pack v30` (LIVE on `releases/ai_profiles.json` @ `bc920e1` — ZERO APK rebuild! Surgical Slot `#10` ONLY: `Tight Angle-Break 205/235 ±30ms ALL UDP (+0ms)`; Slots `#1–#9` byte-identical to Pack v28, keeping `#8 Zero-Timer Organic 30/76` and all 4 old winners untouched!)** | Telemetry: **`138` live reports on Issue `#1` through `2026-12-27T06:27:29Z`** | Chat 2: **PAUSED**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building an unreleased mobile-first Third-Person Shooter (PUBG Mobile is a direct competitor; netcode works closely like **PUBG Mobile / Unreal Engine 4**; TDM Arena first, later heavy skins/cosmetics & maps, eventually PC). User is testing over Christmas break to solve this before devs return — **never tell the user to wait on studio devs or lecture about private rooms.** Multiple AIs work on different systems — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch custom game engine code.
* **Privacy Lock (`v1.3.7+` → `v1.3.11`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size/timing counts only (`<42B/42-51B/52-59B/60-84B/85-130B/>130B`, `Exact Byte X-Ray`, `Quiet vs Fight Bytes`, `5s Replay`, `Gap p50/p95 ms`, plus `v1.3.11` `OutU` post-shaping gaps/max hole/clump/s, `DnB` 10s Download bytes, and `Echo Ping Bytes`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`, 4GB RAM, North America → EU servers at `~135–160ms` real ping)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.11`, build 16 — LIVE on `releases` @ `0fa3843`):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (LIVE on `releases/ai_profiles.json` @ `bc920e1` — `Pack v30`):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`138` live reports through `2026-12-27T06:27:29Z`):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read all reports cleanly via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**

### Current Live `Pack v30` Lineup (`releases/ai_profiles.json` == `handoff/pack_v30_ai_profiles.json`)
*(Slots `#1–#9` are 100% byte-identical to Pack v28; ONLY Slot `#10` changed in Pack v29 → Pack v30.)*

| Slot | Preset ID | Name | Exact Key Config (`v1.3.11` Wire) | Live Track Record (`#1–#138`) |
|---:|---|---|---|---|
| `#1` | `classic_v14_4_exact` | `OLD WINNER: Pack v14 #4 Classic Morph` | `<=130B`, `morphStyle="classic"`, `+2ms` | Old winner (preserved verbatim) |
| `#2` | `classic_v15_6_locked` | `OLD WINNER: Pack v15 #6 Locked 1.22x` | `<=130B`, `morphStyle="pure0ms"` (`122%` scale), `+0ms` | Old winner (preserved verbatim) |
| `#3` | `classic_v8_7_exact` | `OLD WINNER: Exact Pack v8 #7 (75/165 ALL)` | `ALL UDP`, `blackout`, `75/165 ±30ms`, `+0ms` | **`3W / 1M`** (early Dec 16–17 benchmark!) |
| `#4` | `smooth_desync_med` *(Quick Dock)* | `OLD WINNER: Pack v18 #7 Split Morph` | `<=130B`, `morphStyle="split_morph"`, `flushReverse`, `34ms` | Old winner (`0W/2M` in recent `#117–#123`) |
| `#5` | `new_zero_loss_deep_165` | `0%-Loss Deep Stop-and-Sprint 165/135` | `<=255B`, `bufferStall`, `165/135 ±20ms`, `IN-ORDER` | **`0W / 2M`** (upload holding dead!) |
| `#6` | `new_deep_wall_130_ctrl` | `A/B Control: Deep Wall 155/145 <=130B` | `<=130B`, split-hold `85–130B`, `155/145 ±22ms` | **`0W / 2M`** (upload holding dead!) |
| `#7` | `jiggle_clump` *(Quick Dock)* | `Pure +0ms Deep Punch 105/165 <=255B` | `<=255B`, `blackout`, `105/165 ±22ms`, `+0ms` | **`0W / 1M`** (`256+B` leaked!) |
| `#8` | `fast_micro_hitch` *(Quick Dock)* | `Zero-Timer Deep Organic Chaos (30/76)` | `42–255B`, `loss=30%`, `burstCorr=76%`, `+0ms`, NO timer | **`6W / 5M`** (**#1 most `WORKED` all-time!** `6W/2M` slow `20–24Hz`, `0W/3M` fast `31–32Hz` where `256+B` leaked!) |
| `#9` | `strong_ooo_0loss` | `Snappy Wall 125/120 IN-ORDER <=255B` | `<=255B`, split-hold `85–255B`, `125/120 ±18ms` | **`0W / 2M`** (upload holding dead!) |
| `#10` | `all_traffic_195` | `Tight Angle-Break 205/235 ALL (+0ms)` | `ALL UDP`, `blackout`, `205/235 ±30ms`, `+0ms` | **`0W / 1M`** (`227s` in `#138`; steady `OutU p95 198–250ms` still melted & faded!) |

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.11+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build! Because the user already installed `v1.3.11` (`4994ce76...`), EVERY future APK (`v1.3.12+`) automatically signs with `4994ce76...` → **1-tap In-App Auto-Update with ZERO uninstall and ZERO token re-entry forever!**
  * `verify_apk.sh` **strictly enforces** `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788` and exits with code `1` if a Debug or mismatched signature ever occurs!
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` (via a temporary git worktree on `origin/releases`) so the user taps **`Pull AI Profiles`** (zero APK rebuild!).
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.11`
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, clean `>MTU` IPv4 reply fragmentation, and `wg.Wait()` clean shutdown). `Normal` baseline = `+0ms`. *(Forensically diffed `v1.3.0 → HEAD`: ZERO silent regressions!)*
* `go-engine/main.go` — Control socket server (`250ms` stats tick, lock-free `BroadcastStatsNow` snapshot).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **Existing Shaping Weapons Available Today (Cloud-Only JSON, ZERO APK Rebuild!):**
    * **Gilbert-Elliott Random Burst Loss:** `lossPercent` + `burstCorrelation` (what powers `#8 Zero-Timer Organic 30/76`! Note: `maxPacketBytes=0` makes it ALL UDP instead of leaking `256+B`!).
    * **Timed Blackout / Double-Tap / Layered Base+Pulse:** `blackout`, `pulseOnMs`, `pulseOffMs`, `pulseJitterMs`, `symmetricOnJitter` (note: `nextPulseOnDurLocked` floors ON shrink at 80% when `symmetricOnJitter=false`), `doubleTapOn2Ms`, `doubleTapGapMs`, `layerPulseOnBase` (layers timed pulses ON TOP of base Gilbert-Elliott loss!).
    * **Multi-phase Morphs:** `morphMode`, `morphStyle` (`"classic"`, `"pure0ms"`, `"pure0ms_max"`, `"pure0ms_fixed"`, `"split_morph"`, `"anti_fade_morph"`, `"anti_fade_pulse"`, `"v8_v15_fusion"`, `"buffer_trap_hybrid"`, `"buffer_trap_clump"`), `morphOnScalePct`, `morphOffScalePct`, `morphMinSec`, `morphMaxSec`. *(Note: `morphPhaseConfig` at `impairment.go:1751` clears `AsymmetricMode = false` in `v1.3.11`!)*
    * **Asymmetric Download Pipe:** `asymmetricMode`, `downMinPacketBytes..downMaxPacketBytes`, `downLatencyMs`, `downJitterMs`, `downLossPercent`, `downBurstCorr`, `downBandwidthKbps` (NEVER drop/jitter `256+B` Download snapshots — causes Team B local screen stutter!).
    * **Other Existing Knobs:** `dupPercent` (ghost packet dup), `upBandwidthKbps` / `queueBacklogMs`, `latencyMs` / `jitterMs` / `bimodalJitter` / `spikeProbPercent`, `wavePeriodMs` / `wavePeakMs` / `waveShape`, `bypassMinBytes..bypassMaxBytes`.
    * **PROVEN DEAD / BANNED KNOBS:** `combatSurgeMode` (**BANNED**, `0W/6M`, Kotlin test enforces `!combatSurgeMode`), `bufferStall` / `splitHoldMinBytes` upload holding (`0W/~24M` all-time!), `flushReverse` on `>130B` (breaks gun-switching & reloads!), `splitFirstFast` (proven weak), `serverAdaptive` (keep `false`!).
  * **All Live Privacy-Safe Sensors (`v1.3.10` + `v1.3.11`):**
    * `Exact Byte X-Ray` + `Quiet vs Fight Bytes` + per-10s `TopB[...]` & `DnB[...]`.
    * `Gap U../.. D../..ms` (pre-shaping Rx cadence) + `OutU p50/p95(max X)ms` & `Clump X/s` (post-shaping wire holes & bursts) + `5s Replay:` under `[★ WORKED]` / `[✗ MELTED 1ms]`.
  * **Known `v1.3.11` APK Bugs / Features Ready ONLY If/When `v1.3.12` Is Approved (Saved in commit `482af6f`):**
    1. `morphPhaseConfig` (`impairment.go:1751`) clears `AsymmetricMode = false`.
    2. `FlushNowEpoch` heap isolation + real emit deadline lag + `TopUdpServer` local JSON IP cleanup.
    3. `EchoPing` single-slot `45B` noise + circular `inFight` classifier + per-preset `OutU` summary header + reset `udpExactSizesWin` on preset switch + `131–255B` vs `>=256B` X-Ray split.
    4. **No built-in auto preset-switching / rotation engine yet** (user asked about switching presets when one fades; manual Quick Dock switching works today — only build auto-rotation into `v1.3.12` if justified!).
* `go-engine/impairment_test.go` & `go-engine/savedmove_sim_test.go` — Go `-race` unit tests, 60-pps multi-Hz sims (`TestSimulatePackV28AllTenPresetsReal60Pps`, `TestSimulatePackV29Slot10Real60Pps`, `TestSimulatePackV30Slot10Real60Pps`), and `SavedMove` + adaptive observer simulator. *(WARNING: Multiple packs passed the old simulator and still failed live TDM — always calibrate against real `[★ WORKED]` vs `[✗ MELTED]` wire rows!)*

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `update/CloudReportUploader.kt` — Posts telemetry reports to `https://api.github.com/repos/cgfxxxnjft/game-net-qa/issues/1/comments` using user's local device PAT.
* `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, and `SimPresets.BUILT_IN` (**10-preset Pack v30**, Quick Dock IDs preserved: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
* `model/SimPrefs.kt` — Auto-clears stale cached cloud packs pulled on older APK `versionCode`s + stores `overlayScale`.
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Stream Deck overlay with Button Size adjuster, `#1..#10` badges, and `[★ WORKED]` / `[✗ MELTED 1ms]` quick taps.
* `model/QaSessionRecorder.kt` — Privacy-Locked 10s Forensic Slices (`Srv #1..#35+`, zero real IPs/ports) + `Exact Byte X-Ray` + `Quiet vs Fight Bytes` + `Gap` + `OutU` + `Clump` + `TopB` + `DnB` + `Echo Ping` + `5s Replay` + `Preset Switch Timeline`. *(Note: cumulative seconds in the preset summary header accumulate across different packs that share the same `presetId`, e.g., `all_traffic_195` or `fast_micro_hitch` — always subtract the prior report's total to compute exact per-pack runtime!)*
* `vpn/FieldNetVpnService.kt` — `lifecycleLock` + `startGen` + `sockSeq` + `waitForToken` timeout + 60s Auto-Send dedup *(fallback label strings at lines 701/761 still say `Built-in Pack v26` — harmless cosmetic note for next APK)*.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests (`builtInPackV29PresetsAreValidFixedKeepAllWinnersAndEnforceAllSafetyLaws` [asserts Pack v30 `#10` = `205/235/30` + `!combatSurgeMode`] + `aiProfilePackJsonRoundTripWorks` [checks `handoff/pack_v30_ai_profiles.json` and verifies `#1..#9` byte-equality with `handoff/pack_v28_ai_profiles.json`]).

---

## 4. Complete `handoff/` Directory Index (`main` Branch)

1. `handoff/01_NEW_CHAT_LAUNCH_PROMPT.md` — **READ FIRST!** Up-to-date (`2026-12-28`) launch prompt, communication rules, complete dead-end/winner map through `#138`, and ZERO-HANDCUFFS mandate.
2. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` — **This file** (live `v1.3.11` + `Pack v30` state, all 10 live slots, code map, rebuild commands, safety laws).
3. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` — Full chronological record Pack v1 → v30, Comments `#1`–`#138` (**read Sections 28–34 first** to save context — includes the complete all-time 71-mark deduped scoreboard and `#137–#138` forensics!).
4. `handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md` — Privacy-safe first-principles netcode dossier (historical brief from Pack v24 era).
5. `handoff/05_INDEPENDENT_NETCODE_REVIEW.md` — ChatGPT 6.3 Astra's earlier independent audit *(note: Astra received minimal context to save usage, so treat with context)*.
6. `handoff/CHAT2_TASK.md` & `handoff/CHAT2_RESULT.md` — Chat 2 bridge (`PAUSED` until user + Chat 1 approve an APK build; cloud-only packs are handled directly by Chat 1).
7. `handoff/pack_v24_ai_profiles.json` … `handoff/pack_v30_ai_profiles.json` — Historical pack archives + **`pack_v30_ai_profiles.json` (LIVE on `releases`)**.
8. `handoff/GEMINI_PACK_1_PROJECT_AND_CODE.txt` & `handoff/GEMINI_PACK_2_LIVE_REPORTS.txt` — **OUTDATED Dec 23 (`v1.3.6` / Comment `#59`) 578KB snapshot bundles — DO NOT waste tokens reading these!** Use `01`, `02`, `03`, and live `gh api` Issue `#1` instead.

---

## 5. Verification, Cloud-Only Publish & Full APK Rebuild Commands

### Cloud-Only Profile Update (ZERO APK Rebuild — Standard for Preset Changes)
```bash
# 1. Verify Go engine sim with -race (use dummy UDP port e.g. 40001, NEVER a real port!)
cd go-engine && go test -v -race -run TestSimulatePackV30Slot10Real60Pps ./...
# 2. Verify Kotlin unit tests & 1-to-1 JSON/Kotlin parity
cd .. && ./gradlew testReleaseUnitTest --no-daemon
# 3. After Fresh-Eyes `flash` subagent PASS & main push, publish ONLY ai_profiles.json to releases:
git fetch origin releases:refs/remotes/origin/releases
rm -rf /tmp/gamenetqa_releases_wt
git worktree add /tmp/gamenetqa_releases_wt origin/releases
cp handoff/pack_vNN_ai_profiles.json /tmp/gamenetqa_releases_wt/ai_profiles.json
git -C /tmp/gamenetqa_releases_wt add ai_profiles.json
git -C /tmp/gamenetqa_releases_wt commit -m "Publish Pack vNN cloud AI profiles (ZERO APK rebuild)"
git -C /tmp/gamenetqa_releases_wt push origin HEAD:releases
git worktree remove --force /tmp/gamenetqa_releases_wt
```

### Full APK Rebuild (ONLY When Go/Kotlin Engine Changes Are Approved by User!)
```bash
cd go-engine && go test -v -race -skip "TestSimulatePackV(16|17|18|19|20|21|22|23|24|25|26|27)|TestSimulateRestoredClassic" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

**Hard Technical & Quality Safety Rules (NEVER VIOLATE):**
1. **MANDATORY TWO-PART FRESH-EYES `flash` AUDIT BEFORE EVERY PUSH TO `releases`:**
   - **Part A (Code & Sim Audit):** Verify Go `-race` tests across `20/24/37/60Hz`, 3-way JSON-vs-Kotlin-vs-Go-sim parity, Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`), `serverAdaptive = false`, `!combatSurgeMode`, zero secrets/IPs/real ports, `field-net-sim` clean, and keystore SHA-256 (`4994ce76...22788` via `verify_apk.sh` whenever APK changes).
   - **Part B (Proven-Winner vs Proven-Failure Kill-Check):** Check against ALL proven winners AND ALL proven dead ends (`v1–v30`) before shipping!
2. **SURGICAL DISCIPLINE:** Change **ONE slot at a time** (default `#10`) unless the user explicitly asks for more, keeping `#8 Zero-Timer Organic 30/76` and all 4 old winners (`#1–#4`) untouched for clean comparison.
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, NEVER ask for or touch game engine code, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS simulate in Go `-race` BEFORE pushing**, **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **CONTINUOUSLY update `handoff/01`, `02`, and `03`** at every milestone!
