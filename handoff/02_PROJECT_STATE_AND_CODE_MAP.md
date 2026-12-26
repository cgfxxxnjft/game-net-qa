# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-25 | Live App Version: **`GameNet QA v1.3.11` (`versionCode: 16`, LIVE on `releases`, signed with permanent project keystore `SHA-256: 4994ce76...22788`!)** | Live Cloud Pack: **Pack v25 (10 Presets: ALL 4 exact proven old winners `#1..#4` + 6 NEW `>=115ms` Buffer-Starve / `103B` ADS-Destroy / Choppy-Gap presets `#5..#10` — ZERO `73–77B` leak, ZERO `0%`-loss smooth clumps, ZERO `38ms` weak Bait, ZERO `>130B` reload jail!)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building a mobile-first shooter (PUBG Mobile is a direct competitor; netcode is very similar to PUBG Mobile; starting with TDM Arena, later skins/cosmetics & more maps, eventually PC). **Goal: finish these QA phases before New Year's!** Multiple AIs work on different parts — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch game engine code.
* **Privacy Lock (`v1.3.7+` → `v1.3.11`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size/timing counts only (`<42B/42-51B/52-59B/60-84B/85-130B/>130B`, `Exact Byte X-Ray`, `Quiet vs Fight Bytes`, `5s Replay`, `Gap p50/p95 ms`, plus `v1.3.11` `OutU` post-shaping gaps/max hole/clump/s, `DnB` 10s Download bytes, and `Echo Ping Bytes`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.11`, build 16 — LIVE on `releases`!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (LIVE: Pack v25 — 10 presets: ALL 4 exact old winners `#1..#4` + 6 NEW `103B` ADS-Destroy / `124–134ms` Buffer-Starve / Choppy-Gap presets `#5..#10`!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`95+` live reports uploaded):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read latest reports in 1 second via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**
* **External Out-of-the-Box Consult Brief (`handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md`):** Privacy-safe first-principles netcode research dossier created for consulting **GPT 6.3 Astra** without tunnel vision (points directly at `go-engine/impairment.go`, `go-engine/raw_udp.go`, `go-engine/main.go`, `SimModels.kt`, and `v1.3.10` Comment `#92` live telemetry!).

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.11+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build! After the 1-time reinstall from `v1.3.10` (`6f225e36...`) onto `v1.3.11` (`4994ce76...`), EVERY future chat & future APK (`v1.3.12+`, `v1.4+`) automatically signs with `4994ce76...` → **1-tap In-App Auto-Update with ZERO uninstall forever!**
  * `verify_apk.sh` **strictly enforces** `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788` and exits with code `1` if a Debug or mismatched signature ever occurs!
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

## 4. Current Status After Comments `#92`–`#95` & Completed Task #1 (`6b5de87`) — Ready for Task #2 (`v1.3.11` + `Pack v24`)

* **Complete `handoff/` Directory Index on `main`:**
  1. `handoff/01_NEW_CHAT_LAUNCH_PROMPT.md` — Master rules, new-account keystore setup check, short Chat 1 launch prompt, Simple-English & Two-Part Anti-Mistake Gate.
  2. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` — Complete Go + Kotlin code map (`v1.3.10` live on `releases`, `v1.3.11` Wire-Truth sensors + `savedmove_sim_test.go` already merged on `main` @ `6b5de87`!).
  3. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` — Full chronological record Pack v1 → v23, Comments `#1`–`#95`, including Section 24 (`#6` `104s` failure, `27ms` vs `41ms` EU server ticks, `38ms` wire-hole collapse proof, `Pack v18 #7`'s `+130ms` reversed first-bullet flaw, `73–77B` ping fast-lane, and `Buffer-Trap` anti-fade design).
  4. `handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md` — External first-principles netcode brief (ready whenever user attaches GPT 6.3 Astra's reply).
  5. `handoff/CHAT2_RESULT.md` — Exact Go `-race` & Gradle test receipts + `SavedMove` `27ms`/`41ms` tables from **completed Task #1 (`6b5de87`)**.
  6. `handoff/CHAT2_TASK.md` — **READY TO RUN NOW:** Complete strict engineering spec for **Task #2 (`GameNet QA v1.3.11` `versionCode=16` + `Pack v24` 10 presets + 3 sensor fixes + 4 simulator physics fixes + 3 new engine weapons: `73–77B` Ping Fast-Lane, `Buffer-Trap` Bait-and-Ambush + In-Order Shot-First Split-Burst, and `32–55B` Download Tiny-ACK Filter)**.

---

## 5. Rebuild Commands, Quota-Smart 2-Chat Git Bridge & Hard Safety Rules

```bash
cd go-engine && go test -v -race -skip "TestSimulatePackV(16|17|18|19|20|21|22|23)|TestSimulateRestoredClassic" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

* **ACTIVE Quota-Smart 2-Chat Git Bridge (`CHAT2_TASK.md` → `CHAT2_RESULT.md`):**
  * **Chat 1 (Boss / Netcode Strategist / Hostile Auditor):** Zero Gradle build spam in Chat 1's memory! Dispatches `handoff/CHAT2_TASK.md` to Chat 2, pulls Chat 2's `main` commit (`handoff/CHAT2_RESULT.md` + `handoff/pack_v24_ai_profiles.json` + Go/Kotlin diff), and runs one cheap read-only `flash` Fresh-Eyes subagent checking **Part A (Code/Race/Parity/SHA-256 receipt)** + **Part B (Proven-Winner vs Proven-Failure Kill-Check)**.
  * **Chat 2 (Task-Only Heavy Coder — opened inside the SAME Antigravity Project so `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` is mounted! High thinking, ZERO subagents):** Executes `handoff/CHAT2_TASK.md` verbatim, compiles & verifies the signed APK (`verify_apk.sh` enforcing `SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871`), pushes to `main` for Chat 1's audit, and — right after Chat 1 approves — copies its already-built signed APK + `latest.json` + `ai_profiles.json` straight to `releases` in 5 seconds (**zero double Gradle build!**).

**Hard Technical & Quality Safety Rules (NEVER VIOLATE):**
1. **MANDATORY TWO-PART FRESH-EYES AUDIT BEFORE EVERY PUSH TO `releases`:**
   - **Part A (Code & Sim Audit):** Verify Go `-race` tests, `27ms` & `41ms` server sims, 1-to-1 JSON-vs-Kotlin-vs-Go-sim parity, Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`), `serverAdaptive = false`, and keystore SHA-256 (`6f225e36...230871` via `verify_apk.sh`).
   - **Part B (Proven-Winner vs Proven-Failure Kill-Check — AUTO-REJECT IF IT FAILS!):** Compare every preset against ALL proven winners (`Pack v8 #7`, `Pack v14 #4`, `Pack v15 #6`, `Pack v18 #7`) AND ALL proven failures (`Pack v2, v3, v6, v9, v12, v16, v17, v19, v20, v21 #9, v22 #11, v23 #6-#10`). **NEVER** hold/reverse/swap `>130B`, **NEVER** repeat `<85B`-only drops or `PreserveOrder=false` OOO micro-swaps, and ALWAYS keep the 4 proven winners clearly labeled!
2. **ZERO LIMITS / ZERO DEFEATIST EXCUSES + ALWAYS SIMPLE ENGLISH + TECHNICAL DETAILS:** Never say "physics makes this impossible." Keep all hard technical numbers AND always explain what they mean in super simple everyday English!
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps (`27ms` & `41ms` servers) BEFORE pushing**, **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **CONTINUOUSLY update `handoff/01`, `02`, and `03`** at every milestone!
