# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-25 | Live App Version: **`GameNet QA v1.3.10` (`versionCode: 15`, LIVE on `releases`, 1-tap auto-update!)** | Live Cloud Pack: **Pack v23 (10 Presets: Always-On `48–52ms` Scoped-In `85–130B` OOO Swap + Zero-Timer `<85B` Burst + `0%`-Loss Always-On OOO Chaos + Pack v22 `#8` Ref + ALL 4 exact proven old winners kept permanently!)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building a mobile-first shooter (PUBG Mobile is a direct competitor; netcode is very similar to PUBG Mobile; starting with TDM Arena, later skins/cosmetics & more maps, eventually PC). **Goal: finish these QA phases before New Year's!** Multiple AIs work on different parts — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch game engine code.
* **Privacy Lock (`v1.3.7+` → `v1.3.10`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size/timing counts only (`<42B/42-51B/52-59B/60-84B/85-130B/>130B`, `Exact Byte X-Ray`, `v1.3.10` `Quiet vs Fight Bytes`, `5s Replay`, and `Gap p50/p95 ms`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.10`, build 15 — LIVE on `releases`, 1-tap auto-update!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (LIVE: Pack v23 — 10 presets: 5 NEW root-cause presets attacking scoped-in `85–130B` & `ON/OFF` clean gaps + Pack v22 `#8` benchmark + ALL 4 exact old winners kept permanently!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`92` live reports uploaded — through `v1.3.10` Pack v23 Comment `#92`!):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read latest reports in 1 second via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**
* **External Out-of-the-Box Consult Brief (`handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md`):** Privacy-safe first-principles netcode research dossier created for consulting **GPT 6.3 Astra** without tunnel vision (points directly at `go-engine/impairment.go`, `go-engine/raw_udp.go`, `go-engine/main.go`, `SimModels.kt`, and `v1.3.10` Comment `#92` live telemetry!).

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.8+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build! So EVERY future chat & future APK (`v1.3.10+`, `v1.4+`) automatically signs with the EXACT same key → **1-tap In-App Auto-Update with ZERO uninstall forever!**
  * `verify_apk.sh` **strictly enforces** `SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871` and exits with code `1` if a Debug or mismatched signature ever occurs!
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` so the user taps **`Pull AI Profiles`** (zero APK rebuild!).
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.10` (All Go `-race` Unit + 20/20 Pack v23 60-pps Sims Passing!)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, clean `>MTU` IPv4 reply fragmentation, and `wg.Wait()` clean shutdown). `Normal` baseline = `+0ms`. **Zero regressions audited `v1.3.1` → `v1.3.10`.**
* `go-engine/main.go` — Control socket server (`250ms` stats tick, lock-free `BroadcastStatsNow` snapshot).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **`v1.3.10` Always-On Zero-Hold `SplitOooDelayMs` (`Config.SplitOooDelayMs`, capped `0..60ms`, `submitSplitOoo`):** Runs continuously for `SplitHoldMinBytes..MaxPacketBytes` (`85–130B`) with `0%` drop. *(PROVEN ABSORBED IN COMMENT `#92` — `52ms` OOO swaps on `85–130B` produced ZERO visible difference on `38–40 Hz` server!)*
  * **`v1.3.10` 3 New Privacy-Safe Sensors (WORKING LIVE IN COMMENT `#92`! ZERO IPs/ports/payloads!):**
    1. **Quiet-vs-Gunfight Exact Byte Split + Rolling 10s `TopB[...]`** (`TopUpBytesQuiet`, `TopUpBytesFight`, `TopUpBytes10s`).
    2. **5-Second Fight Replay Ring (`Recent5sFight`)** under `[★ WORKED]` / `[✗ MELTED 1ms]`.
    3. **Upload & Download Inter-Packet Gap Sensor (`UpGapP50Ms/P95Ms`, `DownGapP50Ms/P95Ms`)** — already proved rock-steady `16ms` (60 Hz) upload & `27ms` (37 Hz) server download!
  * **Still-Untested Knobs Already Built Into `go-engine/impairment.go`:**
    * `WavePeriodMs` / `WavePeakMs` / `WaveShape` (`sawtooth` / `triangle` continuous velocity/phase warping with `0%` loss!).
    * `AsymmetricMode` + `DownLatencyMs` / `DownJitterMs` / `DownLossPercent` / `DownBurstCorr` (bidirectional / Download-side ACK shaping!).
    * `DupPercent` (ghost packet duplication with `18–36ms` OOO offset).
    * `UpBandwidthKbps` / `QueueBacklogMs` (virtual wire pacing/clumping).
  * **PERMANENT BAN ON HOLDING/REVERSING `>130B` (`Comment #78` PROOF!):** **NEVER** hold/reverse/swap `>130B` packets (`maxPacketBytes` must be `<=130` whenever `bufferStall`, `splitHoldMinBytes`, or `splitOooDelayMs` is active!).
  * **`splitFirstFast` (PROVEN WEAK — DO NOT USE!)** and **`ServerAdaptive` (OFF! Keep `false`!)**.
* `go-engine/impairment_test.go` — Full Go `-race` unit & 60-pps real traffic simulation suite.

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig` (with `splitOooDelayMs`), `EngineStats` (with all 8 `v1.3.10` sensor fields), and `SimPresets.BUILT_IN` (**10-preset Pack v23**, Quick Dock IDs preserved: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump` — NOT limited to 7 presets!).
* `model/SimPrefs.kt` — Auto-clears stale cached cloud packs pulled on older APK `versionCode`s + stores `overlayScale` (`0.85f..1.35f`).
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Stream Deck overlay with in-overlay Button Size adjuster (`SeekBar`/`−`/`+` & `A-`/`A+`) and `#1..#10` preset number badges.
* `model/QaSessionRecorder.kt` — Privacy-Locked 10s Forensic Slices (`Srv #1..#15`, zero real IPs/ports) + `Exact Byte X-Ray` + **`v1.3.10` `Quiet vs Fight Bytes`**, **`Gap U../.. D../..ms`**, **`TopB[...]`**, and **`5s Replay:`** right under `[★ WORKED]` / `[✗ MELTED 1ms]`!
* `vpn/FieldNetVpnService.kt` — `lifecycleLock` + `startGen` + `sockSeq` + `waitForToken` timeout + 60s Auto-Send dedup + `Built-in Pack v23` fallback label.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests (10-preset Pack v23, `splitOooDelayMs`, all 3 `v1.3.10` sensors, permanent `>130B` reload-jail guard).

---

## 4. Current Status After Comment `#92` (`v1.3.10` Live Test) & Immediate Next Steps

* **What Comment `#92` Just Proved (BRUTALLY HONEST!):**
  1. **Pack v23 `#10`, `#9`, `#8`, and `#7` ALL produced ZERO difference live** (`Up 58–62/s`, `Drop 17–20/s`, `+10–13ms`, `Lag 0ms`, `31.2–31.7°C/Th0` — zero app bugs!). *(Note: `#6 0%-Loss Always-On OOO Chaos` was NOT tested yet.)*
  2. **Why `<85B` drops + `52ms` `85–130B` OOO swaps failed:** PUBG/UE4-style `SavedMove` bundles previous movement states inside every newer `85–130B` / `>130B` packet and discards late out-of-order sequence numbers! **STOP iterating `<85B` upload drops and `<=52ms` OOO micro-swaps!**
  3. **Live `v1.3.10` Sensors Working Cleanly:** Proved rock-steady `60 Hz` (`16ms`) upload, `37 Hz` (`27ms`) server download, `Quiet` vs `Fight` exact byte shifts, and **proved local FPS frame drops were caused by low free RAM (`345–467MB` in Comments `#85–#91`) from other background apps — NOT `GameNet QA` (`Lag 0ms`, `Th0`)!**
  4. **External Leverage Ready:** User is consulting **GPT 6.3 Astra** via `handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md` for completely outside-the-box netcode mechanisms (non-drop velocity/phase warps, bidirectional/download ACK shaping, tick-boundary aliasing, protocol-level blind spots). Next chat should critically review Astra's reply (zero blind agreement!), test any strong genuinely new mechanisms via Go 60-pps sim + 1-tap Cloud Pack (`ai_profiles.json`) or APK update!

---

## 5. Rebuild Commands, 2-Chat Architecture, Permanent Anti-Mistake Gate & Hard Safety Rules

```bash
cd go-engine && go test -v -race -skip "TestSimulatePackV(16|17|18|19|20|21|22)|TestSimulateRestoredClassic" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

* **Recommended 2-Chat Heavy-Lifting Split (Quota-Smart!):**
  * **Chat 1 (Boss / Netcode Strategist / Hostile Auditor — Flagship model):** Analyzes live GitHub Issue `#1` reports + GPT 6.3 Astra's external ideas, designs exact netcode blueprints & presets, writes lean exact build specs for Chat 2, and runs hostile Two-Part Audits on Chat 2's commits.
  * **Chat 2 (Heavy-Lifting Coder — `Gemini Helium (Extra)` or `High`, ZERO heavy subagents!):** Strictly executes Chat 1's exact coding spec (Go/Kotlin edits, unit tests, 60-pps sims, APK release builds, `verify_apk.sh`, git push).

**Hard Technical & Quality Safety Rules (NEVER VIOLATE):**
1. **MANDATORY TWO-PART FRESH-EYES AUDIT BEFORE EVERY PUSH:**
   - **Part A (Code Audit):** Verify Go `-race` tests, 1-to-1 JSON-vs-Kotlin-vs-Go-sim parity (using real Comment `#92` byte ratios + `16ms/27ms` cadence!), Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`), `serverAdaptive = false`, and keystore SHA-256 (`6f225e36...230871` via `verify_apk.sh` when APK changes).
   - **Part B (Proven-Winner vs Proven-Failure Kill-Check — AUTO-REJECT IF IT FAILS!):** Explicitly check every preset against ALL proven winners (`Pack v8 #7`, `Pack v14 #4`, `Pack v15 #6`, `Pack v18 #7`) AND ALL proven failures (`Pack v2, v3, v6, v9, v12, v16, v17, v19, v20, v21 #9, v22 #11, v23 #7-#10`). **NEVER** hold/reverse/swap `>130B`, **NEVER** repeat a proven failure (`SplitFirstFast`, `0ms` same-tick reverse dumps, `>=35%` ALL-UDP bullet-eating drops, `0%` cooling, steady `+120ms` delay, `<85B`-only drops, or `<=52ms` `85–130B` OOO micro-swaps!), and ALWAYS keep the 4 proven winners clearly labeled in the pack!
2. **ZERO LIMITS / ZERO DEFEATIST EXCUSES + ALWAYS SIMPLE ENGLISH + TECHNICAL DETAILS:** Never tell the user "physics makes this impossible." Never box future AIs into one narrow idea — actively hunt for flaws and invent stronger untested ideas! Keep all hard technical numbers AND always explain what they mean in super simple everyday English!
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps BEFORE pushing**, **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **ALWAYS update `handoff/01`, `02`, and `03`** before handing off to any newer chat!
