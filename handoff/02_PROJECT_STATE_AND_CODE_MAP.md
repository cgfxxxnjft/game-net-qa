# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-24 | Live App Version: **`GameNet QA v1.3.8` (`versionCode: 13`, LIVE on `releases`)** | Live Cloud Pack: **Pack v19 (Anti-Fade 3-Sig Morph + Wave-Loss Shift + Zero-Trap Epoch Fix + Instant 0ms-Tail Reverse + First-Shot A/B Test!)**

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
* **1-Tap Cloud AI Presets Pack (currently Pack v19 — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`67` live reports uploaded — including `v1.3.7` Pack v18 reports `#64`–`#67`!):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**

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

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.8` (All Go `-race` Unit + Pack v19 60-pps Sims Passing!)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, clean `>MTU` IPv4 reply fragmentation, and `wg.Wait()` clean shutdown). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick, lock-free `BroadcastStatsNow` snapshot).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **NEW `v1.3.8` Epoch-Guarded Flush (`SubmitWithEpoch`, `FlushHeldEpoch`, `FlushHeldOrphanEpoch`, `FlushNowEpoch`):** Permanently eliminates the `v1.3.7` TOCTOU pulse-boundary race bug that trapped `85–130B` shooting packets across cycles for **`+262–265ms`**! Peak delay cut from `+262ms` to `+78–111ms`.
  * **NEW `v1.3.8` Anti-Fade Morph Styles (`"anti_fade_morph"`, `"anti_fade_pulse"`):** Attacks mid-match jitter-buffer adaptation by rotating randomly every `5–9s` across Solid `0ms`-tail Split Shield (`0%` bullet loss, zero `+34ms` tail lag), **Strict `+0ms/+0ms` Pure Knockout** (zero held packets so server jitter buffer shrinks!), and Solid Split Double-Tap (or `19% ↔ 30%` varying-density loss shifts in `anti_fade_pulse`) — all `100%` FIXED No-Boost!
  * **NEW `v1.3.8` First-Shot Fast-Pass (`splitFirstFast`):** Optional per-pulse fast-lane passing the very first `>= splitHoldMinBytes` packet at `+0ms`; kept `false` on `#7/#6/#4` (solid aim-breaking holes) and isolated on `#5` for clean head-to-head A/B testing!
  * **Split-Size Shield (`splitHoldMinBytes`):** Drops `<85B` movement (`+0ms` on passed `<60B` ping probes), holds & reverse-flushes `85–130B` shooting+movement (`0.0%` bullet loss, now `0ms` instant reverse by default!), passes `>130B` bursts at `+0ms`.
  * **Blind Sub-60B Byte Counters (`udpSizeMicro` `<42B`, `udpSizeSub52` `42–51B`, `udpSizeSub60` `52–59B`) + Download/Both Delay Telemetry + Rounded ms Averaging.**
  * **`ServerAdaptive` (OFF IN PACK v19!):** Keep `false` — live logs (`Comments #45–#63`) proved watching `DownUdpPps` bounced `1.25× ↔ 1.02×` mid-match and shut OFF on `40/s` servers.
* `go-engine/impairment_test.go` — Includes `TestNoTrappedPacketsAcrossPulseAndSwitchRace`, `TestSplitFirstFastProtectsFirstBullet`, `TestDownloadDelayTelemetryRecorded`, and `TestSimulatePackV19AllSevenPresetsReal60Pps` (all passing with `-race`, verifying `<60B = +0ms`, `>130B = 20/20`, zero `+262ms` trapped spikes, and `Scale = 100%` FIXED on BOTH `Fast 40/s` & `Slow 30/s` servers!).

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig` (includes `splitFirstFast`, `flushTailDelayMs`, `splitHoldMinBytes`), `EngineStats`, and `SimPresets.BUILT_IN` (**Pack v19**, 100% FIXED, Quick Dock IDs preserved!).
* `model/SimPrefs.kt` — **NEW `v1.3.8` Auto-Clear Stale Cloud Pack on APK Upgrade:** Stores `BuildConfig.VERSION_CODE` alongside cached cloud packs and automatically clears stale packs pulled on older app versions so upgrading immediately activates the new built-in pack!
* `model/QaSessionRecorder.kt` — **Privacy-Locked 10s Forensic Slices (`v1.3.8`):** Anonymous `Srv #1..#9` tags, strips `Top Port`, fixes quick-switch Normal drop bleed (`creditTrailingToPrev`), and fixes `0%`-drop marker drop-rate fallback!
* `vpn/FieldNetVpnService.kt` — **NEW `v1.3.8` Lifecycle Hardening:** `lifecycleLock` + `startGen` + monotonic `sockSeq` prevent concurrent stop/start FD/process leaks and 1ms socket collisions; `waitForToken` timeout prevents hang; 60s Auto-Send dedup prevents duplicate uploads; default `"Built-in Pack v19 (v1.3.8)"` report label.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests including Pack v19 checks, Normal drop-bleed & `0%`-drop marker assertions, and strict IP/port privacy checks (all passing with zero warnings!).

---

## 4. Rebuild Commands & Hard Safety Rules

```bash
cd go-engine && go test -v -race -run "TestNoTrapped|TestSplit|TestDownloadDelay|TestSimulatePackV19" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

**Hard Technical Safety Rules (Keep These Always):**
1. **Keep Quick Dock IDs intact** (`smooth_desync_med` at #3, `fast_micro_hitch` at #4, `jiggle_clump` at #5) and **verify keystore SHA-256 (`6f225e36...230871`)** via `bash verify_apk.sh` before pushing ANY APK to `releases`!
2. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
3. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps BEFORE pushing**, run a **Fresh-Eyes `flash` subagent audit**, and **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**!
4. **ZERO HANDCUFFS & CONTINUOUS HANDOFF LOOP:** Treat past experiments as evidence, never handcuffs — and always update `handoff/01`, `02`, and `03` before handing off to any newer chat!
