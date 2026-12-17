# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-16 | Current App Version: **`GameNet QA v1.3.1` (`versionCode: 6`)**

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

* **Samsung A15 APK (`v1.3.1`, build 6 — 1-tap In-App Update over `v1.3.0`!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v8 — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap `Send to AI` Telemetry Channel:**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — App posts full X-Ray + **30s Forensic Logs & `✓ Worked` / `✗ Melted 1ms` Markers** + Chronological Preset Switch Timeline straight as comments on Issue `#1` (using a 1-time Fine-Grained GitHub Token saved privately on the phone only, never in git/APK!). AI reads the latest report in 1 second via `gh api repos/cgfxxxnjft/game-net-qa/issues/1/comments`.

### Important Signing & Shizuku Notes for New Chats
* `v1.3.0` and `v1.3.1` are signed with the same persistent release keystore in this VM (`signing/gamenetqa-release.jks`, gitignored from the public repo for security; `SHA-256: 236cf6f9d5312fef1e784262b8c9c98a33723b2cedc1fc1076245ec5545a9fb7`). Updating `v1.3.0` → `v1.3.1` is **1-tap right inside the app with ZERO uninstall** (keeps saved token & settings!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary). Shizuku stopping/closing has ZERO effect on `GameNet QA`.
* **Updating presets (`ai_profiles.json`) from ANY new chat/VM:** Needs **ZERO APK rebuild** and works in **1 second** with 1 tap (`Control tab → Pull AI Profiles`) — every engine knob is ALREADY built into `v1.3.1`!

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Upgraded in `v1.3.1` (20/20 Go Unit Tests Passing)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor`'s heavy userspace stack for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, automatic fallback to `gVisor` for TCP/IPv6/fragments). Eliminates the hidden `+80–135ms` Samsung A15 `gVisor`/CPU scheduling spike and lowers Normal-mode baseline ping!
* `go-engine/impairment.go` — Core packet shaper, controller & real-time X-Ray / Forensic telemetry:
  * **NEW in `v1.3.1` — `DownUdpPps` & Live-Window `TopUdpServer` (`ip:port`):** Tracks exact server→phone download UDP packet rate AND resets the active game server `ip:port` every 0.45s diag window so Match 1 vs Match 2 server/datacenter switches show up immediately!
  * **Sawtooth / Triangle Wave Pacing (`wavePeriodMs`, `wavePeakMs`, `waveShape`)**, **Reverse-Order Flush (`flushReverse`)**, **Smart Packet-Size Filter (`minPacketBytes`, `maxPacketBytes`)**, **Timed Micro-Clump Blackout (`blackout`, `pulseOnMs/OffMs/JitterMs`)**, **Normal & Bimodal 2-Speed Shaper**, **Hard Delay Cap (`maxAddedDelayMs`)**, **Gilbert-Elliott burst loss**, **Bandwidth Cap**, `PreserveOrder`, `dupPercent`, `udpOnly` (skips DNS port 53), `asymmetricMode`, and **4-bucket UDP Packet-Size X-Ray (`<60B`, `60–84B`, `85–130B`, `>130B`)**.
* `go-engine/netstack.go` — Routes IPv4 UDP through `RawUdpRelay` first, with `gVisor` fallback for TCP / IPv6 / ICMP.
* `go-engine/main.go` — Unix control socket + 120ms live stats streamer + `debug.SetGCPercent(200)` & best-effort Linux `Setpriority(-5)`.
* `go-engine/protect.go` — Android `VpnService.protect(fd)` and TUN `SCM_RIGHTS` handoff.
* `go-engine/impairment_test.go` — **20 Go unit tests** (including `TestDownUdpPpsAndLiveTopServerSwitch`, all passing).

### B. Android App, Forensic Recorder, Direct Send-to-AI & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
*(Internal Kotlin package remains `com.fieldnetsim.app`, while Android `applicationId` is `com.gamenetqa.app` so it runs cleanly side-by-side with `FieldNet Sim`.)*
* `model/SimModels.kt` — `ImpairmentConfig`, `SimPreset`, `AiProfilePack`, `SimPresets`, `EngineStats` (now including `downUdpPps` and live `topUdpServer`!).
* `model/QaSessionRecorder.kt` — **(Upgraded in `v1.3.1`)** Automatically records per-preset stats, Packet-Size X-Ray histogram, Chronological Preset Switch Timeline, **AND `ForensicEntry` 30-second automatic slices + instant 1-tap `WORKED` / `MELTED` event markers** (capturing Up/Down UDP pps, drops/sec, Down Kbps, `<60B%`, real direct `1.1.1.1` ISP ping, direct `ec2.eu-central-1` NA→EU ping, Samsung A15 battery/chassis temp `°C`, and active game server `IP:port`!).
* `update/CloudReportUploader.kt` — 1-tap direct uploader posting formatted reports straight as comments on GitHub Issue `#1` of `cgfxxxnjft/game-net-qa` using a private on-device Fine-Grained Token.
* `model/SimPrefs.kt` & `model/SimStateBus.kt` — Persist and broadcast `sessionRecords`, `sessionTimeline`, **`forensicLog`**, and **`deviceHealth` (`LiveDeviceHealth`)**.
* `update/AppUpdater.kt` — Cache-busted fetcher for `releases/latest.json`, in-app APK downloader/installer, and 1-second `releases/ai_profiles.json` puller.
* `vpn/FieldNetVpnService.kt` — Local `VpnService` (`GameNet QA`), launches `libnetengine.so`, runs a lightweight **12-second background diagnostic probe loop outside the VPN** (`1.1.1.1:443` ISP RTT, `ec2.eu-central-1.amazonaws.com:443` EU RTT, `BatteryManager.EXTRA_TEMPERATURE`), handles `ACTION_MARK_EVENT` (`WORKED` / `MELTED`), exposes 1-tap `Send to AI` in the Notification Bar, and supports optional Auto-Send on Match End.
* `overlay/FloatingOverlayManager.kt` — High-speed floating overlay (QA Pill + QA Quick Dock), **upgraded in `v1.3.1` with 2 top 1-tap buttons inside the `▾` dropdown:** **`✓ Mark: Worked / Aim Broke`** and **`✗ Mark: Melted 1ms / Stopped`** (zero leaving the game!).
* `ui/MainViewModel.kt` & `ui/DashboardTab.kt` — Live Traffic Monitor (now showing `Down UDP`, `ISP Ping`, `EU Ping`, `Phone Temp °C`, and `Active Game Server`), Auto-Recorded QA Report Card with **`✓ Mark Worked` / `✗ Mark Melted 1ms`** + **`Send to AI` / `Copy` / `Clear`**, 1-Tap `Pull AI Profiles`, and In-App Updater.
* `app/src/test/.../SimModelsTest.kt` — Kotlin unit tests covering `v1.3.1` config round-trip, `downUdpPps`/`topUdpServer`, X-Ray, 30s forensic slices, `WORKED`/`MELTED` markers, and report formatting (all passing).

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

