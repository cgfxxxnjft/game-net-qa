# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-15 | Current App Version: **`GameNet QA v1.2.1` (`versionCode: 4`)**

---

## 1. Repositories & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

*Note:* The custom TPP game engine codebase is **not** in this GitHub workspace (managed by separate agents). Do NOT ask to inspect or rewrite game engine code here.

---

## 2. Live Downloads & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.2.1`, build 4, ~3.4 MB):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted in `v1.2.0+`):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (cache-busted 1-second sync — zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`

### Important Signing Note for New Chats
* `v1.2.0` and `v1.2.1` were both signed with the same persistent release keystore (`signing/gamenetqa-release.jks`, gitignored from the public repo for security; `SHA-256: 87df8ffd3ba5b3d47965ab65a87ba9d8f02068ca89eb21690292793a5c3bd2c9`). That allowed **1-tap in-app Update** from `v1.2.0` → `v1.2.1` with zero uninstall!
* **Updating presets (`ai_profiles.json`) from ANY new chat/VM:** Needs **ZERO APK rebuild** and works in **1 second** with 1 tap (`Control tab → Pull AI Profiles`) — every engine knob (`bufferStall`, `stallKeepLatest`, `pulseOnMs`, `pulseOffMs`, `pulseJitterMs`, `layerPulseOnBase`, `bimodalJitter`, `spikeProbPercent`, `maxAddedDelayMs`, `dupPercent`, `udpOnly`, `asymmetricMode`, etc.) is ALREADY built into `v1.2.1`!
* **Only if a brand-new chat/VM builds a NEW APK (`v1.3.0+`):** Because `signing/gamenetqa-release.jks` is kept off the public repo, a fresh VM will generate a new keystore and Android will ask for a one-time uninstall before installing a new APK from that new VM. Prefer iterating via `ai_profiles.json` (`Pull AI Profiles`) unless a real engine/UI feature is needed.

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Upgraded in `v1.2.0` (13/13 Go Unit Tests Passing)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **Normal & Bimodal 2-Speed Shaper:** Base latency, triangular jitter OR **2-speed bimodal jitter** (`bimodalJitter = true`, `spikeProbPercent` fast vs sharp spike — eliminates boring bell-curve middle), **Hard Delay Cap** (`maxAddedDelayMs` — stops `PreserveOrder` ping-ratchet bloat!), Gilbert-Elliott burst packet loss (`0–100%`, correlation `0–85%`), Bandwidth Cap (virtual wire + queue backlog), `PreserveOrder`, Packet Duplication (`0–25%`).
  * **Direction & Asymmetric Mode:** `upload`, `download`, `both`, or `asymmetricMode = true` (independent Up/Down). *(Current QA rule: keep Download 100% clean to avoid fake 1-frame damage clumps on Team B.)*
  * **Game Traffic Only (`udpOnly`):** Inspects IPv4/IPv6 headers (`proto == 17`, skips DNS port 53) so TCP session heartbeats & DNS stay clean while UDP gameplay packets are shaped.
  * **Stall Modes:** `bufferStall` (**Hold & Dump** — `stallKeepLatest = 0` dumps ALL packets intact with 0% loss; `stallKeepLatest > 0` drops stale middle steps and fires newest N — *caution: `stallKeepLatest = 1` deletes ~35–40% of packets and causes reload loops on NA→EU!*) vs. `blackout` (Silent Drop).
  * **Randomized Layered Pulse Loop:** `pulseOnMs`, `pulseOffMs`, **`pulseJitterMs`** (randomizes every cycle to defeat adaptive smoothers), and **`layerPulseOnBase`** (keeps low-ping wobble/bimodal jitter active during OFF gaps so Team A never gets a clean spray window!).
  * **Clean Preset-Switch Flush:** `ApplyConfig()` automatically calls `FlushNow()` both when turning OFF and when switching presets/modes live (zero stuck packets).
  * **Live Protocol & Real Added-Delay Telemetry:** Streams `udpUpPps`, `tcpUpPps`, `avgUpPacketBytes`, `addedDelayAvgMs`, and `addedDelayPeakMs` over the control socket every 120ms (sampled over a smooth 450ms window).
* `go-engine/netstack.go` — `gVisor` userspace TUN forwarder (TCP proxy + per-flow UDP forwarder, 60s idle timeout, 15s DNS).
* `go-engine/main.go` — Unix control socket (`set_config`, `get_stats`, `stop`) + 120 ms live stats streamer.
* `go-engine/protect.go` — Android `VpnService.protect(fd)` and TUN `SCM_RIGHTS` handoff.
* `go-engine/impairment_test.go` — 13 Go unit tests (all passing).

### B. Android App, Auto-Recorder & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
*(Internal Kotlin package remains `com.fieldnetsim.app`, while Android `applicationId` is `com.gamenetqa.app` so it runs cleanly side-by-side with `FieldNet Sim`.)*
* `model/SimModels.kt` — `ImpairmentConfig` (all v1.2.x fields), `SimPreset`, `AiProfilePack`, `SimPresets` (7 built-in **Pack v5 Zero-Loss Aim-Assist Ladder** presets + live cloud override), `EngineStats` (with `udpUpPps`, `tcpUpPps`, `avgUpPacketBytes`, `addedDelayAvgMs`, `addedDelayPeakMs`).
* `model/QaSessionRecorder.kt` — **(NEW in `v1.2.1`)** Thread-safe automatic per-preset live telemetry recorder! Automatically records duration, avg/peak `UDP Up (pps + avg B)`, avg/peak `TCP Up (pps)`, `Added Ping (avg / peak ms)`, Up/Down Kbps, and per-preset Passed/Dropped counts for `"Normal"` + every preset tested, persists to `SimPrefs`, and formats a clean paste-ready QA Report.
* `model/SimPrefs.kt` — SharedPreferences (`gamenetqa_prefs`), saves selected preset, Custom Lab config, synced Cloud AI Profile Pack, **persisted QA session telemetry records** (`qa_session_records_json`), overlay settings, and per-app targets.
* `update/AppUpdater.kt` — Cache-busted (`?t=timestamp` + `no-cache`) fetcher for `releases/latest.json`, in-app APK downloader/installer, and 1-second `releases/ai_profiles.json` puller.
* `vpn/FieldNetVpnService.kt` — Local `VpnService` (`GameNet QA`), launches `libnetengine.so`, feeds every 120ms stats tick into `QaSessionRecorder`, persists every 2s + on stop, and exposes a **1-tap `Copy Report` action directly in the Android notification bar** (alongside `Normal` and `Stop`)!
* `overlay/FloatingOverlayManager.kt` — High-speed floating overlay:
  * **QA Pill Mode:** Scrollable `▾` preset menu (auto-refreshes on `Pull AI Profiles`), Lock Position, Tap Toggle, Push-to-Hold, optional Click-Through Combo.
  * **QA Quick Dock Mode:** 4 instant buttons whose labels dynamically sync from live preset `shortTag` values (mapped to IDs `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
* `ui/MainViewModel.kt` — Auto-checks updates on launch, exposes `sessionRecords`, handles `pullAiProfiles()`, `copySessionReport()`, `shareSessionReport()`, `clearSessionReport()`, and `importCustomConfigJson()`.
* `ui/DashboardTab.kt` — Control tab with Top Auto-Update Banner, Power Card, **2-row Live Traffic Monitor** (`Download`, `Upload`, `Passed`, `Dropped` + `UDP Up`, `TCP Up`, `Added Ping`, `Peak Spike`), **Auto-Recorded QA Report Card** (`Copy Report` / `Share` / `Clear` — stays saved even after closing the game!), 1-Tap `Pull AI Profiles`, Preset Cards, and In-App Updater.
* `ui/CustomLabTab.kt` — Manual lab + `Paste & Import AI Setting` JSON box *(reminder: presets on Control tab completely ignore Custom Lab sliders)*.
* `ui/AppsAndOverlayTab.kt` & `ui/SimpleGuideTab.kt` — Overlay/per-app settings and plain-English guide.
* `app/src/test/.../SimModelsTest.kt` — Kotlin unit tests covering Pack v5, `ImpairmentConfig` round-trip, `EngineStats` telemetry, and `QaSessionRecorder` aggregation/report formatting (all passing).

---

## 4. Rebuild Commands (Inside `cgfxxxnjft/game-net-qa`)

```bash
# 1. Test & rebuild Go engine (ONLY needed if editing go-engine/)
cd go-engine
go test -v ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .

# 2. Run Android unit tests & build Samsung A15 arm64 release APK
cd ..
./gradlew testReleaseUnitTest assembleRelease --no-daemon
bash verify_apk.sh
```

### Quick Rules for All Future `ai_profiles.json` Updates
1. Keep **Quick Dock IDs** intact (`smooth_desync_med` at slot #3, `fast_micro_hitch` at slot #4, `jiggle_clump` at slot #5) so Quick Dock maps cleanly.
2. Always keep **Download 100% clean** (`direction = "upload"`) unless explicitly testing download behavior.
3. Never stack steady `+120–200ms` upload delay (causes dying behind cover on NA→EU!).
4. Never use `stallKeepLatest = 1` on a fast loop (deletes ~35–40% of packets and causes reload loops on NA→EU!).
