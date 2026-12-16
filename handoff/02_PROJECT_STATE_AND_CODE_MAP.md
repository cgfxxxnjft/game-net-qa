# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-15 | Current App Version: **`GameNet QA v1.3.0` (`versionCode: 5`)**

---

## 1. Repositories & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

*Note:* The custom TPP game engine codebase is **not** in this GitHub workspace (managed by separate agents). Do NOT ask to inspect or rewrite game engine code here.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.0`, build 5):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (cache-busted 1-second sync — zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap `Send to AI` Telemetry Channel (NEW in `v1.3.0`):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — App posts full X-Ray + Chronological Preset Switch Timeline reports straight as comments on Issue `#1` (using a 1-time Fine-Grained GitHub Token saved privately on the phone only, never in git/APK!). AI reads the latest report in 1 second via `gh issue view 1 -R cgfxxxnjft/game-net-qa --comments`.

### Important Signing Note for New Chats
* `v1.3.0` was signed with a persistent release keystore in this VM (`signing/gamenetqa-release.jks`, gitignored from the public repo for security; `SHA-256: 236cf6f9d5312fef1e784262b8c9c98a33723b2cedc1fc1076245ec5545a9fb7`). Upgrading from `v1.2.1` → `v1.3.0` requires a **one-time uninstall + install**; all future `v1.3.x` updates built in this same VM will install in 1 tap with zero uninstall.
* **Updating presets (`ai_profiles.json`) from ANY new chat/VM:** Needs **ZERO APK rebuild** and works in **1 second** with 1 tap (`Control tab → Pull AI Profiles`) — every engine knob (`wavePeriodMs`, `wavePeakMs`, `waveShape`, `flushReverse`, `minPacketBytes`, `maxPacketBytes`, `bufferStall`, `stallKeepLatest`, `pulseOnMs`, `pulseOffMs`, `pulseJitterMs`, `layerPulseOnBase`, `bimodalJitter`, `spikeProbPercent`, `maxAddedDelayMs`, `dupPercent`, `udpOnly`, `asymmetricMode`, etc.) is ALREADY built into `v1.3.0`!

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Upgraded in `v1.3.0` (19/19 Go Unit Tests Passing)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **(NEW in `v1.3.0`) Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor`'s heavy userspace stack for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, automatic fallback to `gVisor` for TCP/IPv6/fragments). Eliminates the hidden `+80–135ms` Samsung A15 `gVisor`/CPU scheduling spike and lowers Normal-mode baseline ping!
* `go-engine/impairment.go` — Core packet shaper, controller & real-time X-Ray telemetry:
  * **NEW Sawtooth / Triangle Wave Pacing (`wavePeriodMs`, `wavePeakMs`, `waveShape`):** Continuously bends arrival timing (`0ms → wavePeakMs → 0ms` with light organic per-cycle fuzz) across 100% of targeted UDP packets (no smooth 34/sec fast-lane!) at low average MS (~`0.5× wavePeakMs`) and `0%` packet loss.
  * **NEW Reverse-Order Flush (`flushReverse = true`):** Releases held `bufferStall` packets **newest-first** with `0%` packet loss (keeps reloads safe while stopping the server from smoothly replaying old steps in order).
  * **NEW Smart Packet-Size Filter (`minPacketBytes`, `maxPacketBytes`):** Passes tiny packets (`<minPacketBytes`) or big bursts (`>maxPacketBytes`) at `+0ms` while shaping only targeted packet sizes.
  * **Normal & Bimodal 2-Speed Shaper:** Base latency, triangular jitter OR 2-speed bimodal jitter, Hard Delay Cap (`maxAddedDelayMs`, also clamps `dupOffset`), Gilbert-Elliott burst loss, Bandwidth Cap (`upBandwidthKbps`, `queueBacklogMs`), `PreserveOrder`, Packet Duplication (`0–25%`), `udpOnly` (skips DNS port 53), `asymmetricMode`, Randomized Layered Pulse Loop (`pulseOnMs/OffMs/JitterMs`, `layerPulseOnBase`).
  * **Fixed All 3 `v1.2.1` Telemetry Bugs + Live Traffic X-Ray:** Untouched TCP packets no longer dilute UDP `Added Ping Avg`; preset switches immediately clear the 450ms delay window (zero stale peak bleed into `Normal`); streams **4-bucket UDP Packet-Size X-Ray (`<60B`, `60–84B`, `85–130B`, `>130B`)**, **Top UDP Destination Port**, and **Avg TCP Packet Bytes**!
* `go-engine/netstack.go` — Routes IPv4 UDP through `RawUdpRelay` first, with `gVisor` fallback for TCP / IPv6 / ICMP.
* `go-engine/main.go` — Unix control socket + 120ms live stats streamer + `debug.SetGCPercent(200)` & best-effort Linux `Setpriority(-5)` to cut Android GC/scheduling hiccups on the A15.
* `go-engine/protect.go` — Android `VpnService.protect(fd)` and TUN `SCM_RIGHTS` handoff.
* `go-engine/impairment_test.go` — 19 Go unit tests (all passing).

### B. Android App, X-Ray Recorder, Direct Send-to-AI & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
*(Internal Kotlin package remains `com.fieldnetsim.app`, while Android `applicationId` is `com.gamenetqa.app` so it runs cleanly side-by-side with `FieldNet Sim`.)*
* `model/SimModels.kt` — `ImpairmentConfig` (all `v1.3.0` fields), `SimPreset`, `AiProfilePack`, `SimPresets` (7 built-in **Pack v6 Low-MS 60Hz Aim-Assist Break** presets + live cloud override), `EngineStats` (including X-Ray size buckets, Top UDP Port, and Avg TCP Bytes).
* `model/QaSessionRecorder.kt` — **(Upgraded in `v1.3.0`)** Automatically records per-preset stats, **Packet-Size X-Ray histogram + Top UDP Port**, AND a **Chronological Preset Switch Timeline** (every preset switch with clock time, duration, UDP pps, added ping avg/peak, and drops — persisted to `SimPrefs`).
* `update/CloudReportUploader.kt` — **(NEW in `v1.3.0`)** 1-tap direct uploader posting formatted reports straight as comments on GitHub Issue `#1` of `cgfxxxnjft/game-net-qa` using a private on-device Fine-Grained Token (zero Chromebook copy-paste!).
* `model/SimPrefs.kt` — SharedPreferences (`gamenetqa_prefs`), persists selected preset, Custom Lab config, Cloud AI Pack, QA session records + switch timeline, private on-device Direct Send token, Auto-Send on Match End flag, overlay settings, and per-app targets.
* `update/AppUpdater.kt` — Cache-busted fetcher for `releases/latest.json`, in-app APK downloader/installer, and 1-second `releases/ai_profiles.json` puller.
* `vpn/FieldNetVpnService.kt` — Local `VpnService` (`GameNet QA`), launches `libnetengine.so`, feeds 120ms stats into `QaSessionRecorder`, exposes **1-tap `Send to AI`** (or `Copy Report` if no token saved) directly in the Android Notification Bar alongside `Normal` and `Stop`, and supports optional **Auto-Send when switching to Normal / Stop**.
* `overlay/FloatingOverlayManager.kt` — High-speed floating overlay (QA Pill + QA Quick Dock mapped to `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
* `ui/MainViewModel.kt` & `ui/DashboardTab.kt` — Auto-checks updates, Live Traffic Monitor, **Auto-Recorded QA Report Card** with **`Send to AI` / `Copy` / `Clear`**, **Auto-Send on Match End** toggle, collapsible 1-time Direct Send Token setup, 1-Tap `Pull AI Profiles`, Pack v6 Preset Cards, and In-App Updater.
* `app/src/test/.../SimModelsTest.kt` — Kotlin unit tests covering `v1.3.0` config round-trip, X-Ray `EngineStats`, Pack v6, and `QaSessionRecorder` timeline + X-Ray formatting (all passing).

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
2. Always keep **Download 100% clean** (`direction = "upload"`) and `udpOnly = true` (report proved game is ~98% pure UDP at `58–59 Hz`, `38 Kbps` upload).
3. Never stack steady `+120–200ms` upload delay or nonstop 55%+ holds (raises Team B's MS and helps Flagship melt Team B face-to-face!).
4. Never use `stallKeepLatest = 1` on a fast loop (deletes ~35–40% of packets and causes reload loops on NA→EU!).

