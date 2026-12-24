# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-24 | Live App Version: **`GameNet QA v1.3.8` (`versionCode: 13`, LIVE on `releases`)** | Live Cloud Pack: **Pack v20 (`49767ca` — Full-Shield No `>130B` Leak + `24–34ms` Split-Tick Reverse Restored + 4-Tick `105–145ms` Punch, awaiting studio test!)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building a mobile-first shooter (starting with TDM Arena, later adding skins/cosmetics & more maps, and eventually expanding to PC). Multiple AIs work on different parts — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch game engine code.
* **Privacy Lock (`v1.3.7+`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size counts only (`<42B / 42-51B / 52-59B / 60-84B / 85-130B / >130B`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.8`, build 13 — LIVE on `releases`!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v20 `49767ca` — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`77` live reports uploaded — through `v1.3.8` Pack v19 Comments `#75`–`#77`; Pack v20 studio tests will start at `#78+`!):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read latest reports in 1 second via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.8+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build! So EVERY future chat & future APK (`v1.3.9+`, `v1.4+`) automatically signs with the EXACT same key → **1-tap In-App Auto-Update with ZERO uninstall forever!**
  * `verify_apk.sh` now **strictly enforces** `SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871` and exits with code `1` if a Debug or mismatched signature ever occurs!
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` so the user taps **`Pull AI Profiles`** (zero APK rebuild!).
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.8` (All Go `-race` Unit + Pack v19 & Pack v20 60-pps Sims Passing!)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, clean `>MTU` IPv4 reply fragmentation, and `wg.Wait()` clean shutdown). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick, lock-free `BroadcastStatsNow` snapshot).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **`v1.3.8` Epoch-Guarded Flush (`SubmitWithEpoch`, `FlushHeldEpoch`, `FlushHeldOrphanEpoch`, `FlushNowEpoch`):** Permanently eliminated the `v1.3.7` TOCTOU pulse-boundary race bug that trapped `85–130B` shooting packets for **`+262–265ms`**! Proven live in Comments `#75`–`#77` (max peak stayed `<=116ms`, zero trapped spikes!).
  * **Split-Size Shield (`splitHoldMinBytes = 85`, `maxPacketBytes = 0` OR `130`):** Drops `<85B` movement (`+0ms` on passed `<60B` ping probes), holds & Split-Tick Reverse-Flushes `>=85B` combat packets (`0.0%` bullet loss!). When `maxPacketBytes = 0` (Pack v20!), holds BOTH `85–130B` AND `>130B` with `0.0%` loss so `>130B` cannot leak live position mid-drop!
  * **Split-Tick Reverse-Flush (`flushTailDelayMs = 34`, auto-clamped `24ms` in Double-Tap):** CRITICAL — Pack v19 proved live that setting `flushTailDelayMs = 0` lets `31–33 Hz` EU servers re-sort same-tick dumps back into smooth motion! Keep `24–34ms` tail on Split-Size presets!
  * **`splitFirstFast` (PROVEN WEAK IN PACK v19 `#5` — DO NOT USE!):** Letting the first `85–130B` packet pass at `+0ms` punched a live position leak through every drop and felt very weak (Comment `#75`–`#77`).
  * **`ServerAdaptive` (OFF!):** Keep `false` — bounced `1.25× ↔ 1.02×` mid-match (`Comments #45–#63`).
* `go-engine/impairment_test.go` — Includes `TestNoTrappedPacketsAcrossPulseAndSwitchRace`, `TestSplitFirstFastProtectsFirstBullet`, `TestDownloadDelayTelemetryRecorded`, `TestSimulatePackV19AllSevenPresetsReal60Pps`, and **`TestSimulatePackV20AllSevenPresetsReal60Pps`** (all passing with `-race`!).

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, and `SimPresets.BUILT_IN` (Quick Dock IDs preserved!).
* `model/SimPrefs.kt` — Auto-clears stale cached cloud packs pulled on older APK `versionCode`s so upgrading immediately activates new built-in packs!
* `model/QaSessionRecorder.kt` — Privacy-Locked 10s Forensic Slices (`Srv #1..#9`, zero real IPs/ports, fixed Normal drop-bleed & `0%`-drop marker bug).
* `vpn/FieldNetVpnService.kt` — `lifecycleLock` + `startGen` + `sockSeq` + `waitForToken` timeout + 60s Auto-Send dedup.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests passing with zero warnings.

---

## 4. Rebuild Commands, Permanent Anti-Mistake Gate & Hard Safety Rules

```bash
cd go-engine && go test -v -race -run "TestNoTrapped|TestSplit|TestDownloadDelay|TestSimulatePackV20" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

**Hard Technical & Quality Safety Rules (NEVER VIOLATE):**
1. **MANDATORY TWO-PART FRESH-EYES AUDIT BEFORE EVERY PUSH:**
   - **Part A (Code Audit):** Verify Go `-race` tests, 1-to-1 JSON-vs-Go-sim parity, Quick Dock IDs (`smooth_desync_med` at `#3`, `fast_micro_hitch` at `#4`, `jiggle_clump` at `#5`), `serverAdaptive = false`, and keystore SHA-256 (`6f225e36...230871` via `verify_apk.sh`).
   - **Part B (Proven-Winner vs Proven-Failure Kill-Check — AUTO-REJECT IF IT FAILS!):** Explicitly check every new top preset against our proven winners (`Pack v8 #7`, `Pack v14 #4`, `Pack v15 #6`, `Pack v18 #7`) AND every proven failure (`Pack v2, v3, v6, v9, v12, v16, v17, v19`). **NEVER** strip a proven winning mechanic (`34ms` tail), **NEVER** repeat a proven failure (`SplitFirstFast`, `200ms+` gaps on top presets, `>=35%` ALL-UDP bullet drops, `0%` cooling, steady `+120ms` delay), and ALWAYS check real `31 Hz` server tick math (`31ms/tick`)!
2. **NO DEFEATIST EXCUSES / ZERO LIMITS:** Never tell the user "physics makes this impossible." Live proof already showed **`Pack v8 #7`** achieved incredible peak power AND **`Pack v15 #6` / `Pack v14 #4`** achieved long-lasting consistency. Solve the inconsistency mystery with real data — and ask if new diagnostic telemetry or brand-new mechanics are needed!
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps BEFORE pushing**, **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **ALWAYS update `handoff/01`, `02`, and `03`** before handing off to any newer chat!
