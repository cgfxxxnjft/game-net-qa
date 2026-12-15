# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-15 | Current App Version: **`GameNet QA v1.1.0` (`versionCode: 2`)**

---

## 1. Repositories & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

*Note:* The custom TPP game engine codebase is **not** in this GitHub workspace yet (it is currently worked on separately with Claude).

---

## 2. Live Downloads & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.1.0`, 3.4 MB):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest:**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (updates presets without rebuilding APK!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`

### Important Signing Note for Future Chats
* `v1.0.0` and `v1.1.0` were both signed with the Android debug keystore in the original build VM (`SHA-256: fd9f8865ffc73cc1b809345685420e95a45bb2b49d16fcb089a071a87e48495b`).
* **Updating presets (`ai_profiles.json`):** Needs **ZERO APK rebuild** and works in 1 tap (`Control tab → Pull AI Profiles`) from ANY chat/VM!
* **Building a new APK (`v1.2.0+`) from a NEW VM:** Because a new VM generates a different debug keystore, installing a new APK from a different VM requires uninstalling the old `GameNet QA` first (unless you commit/provide a persistent keystore in `signing/gamenetqa-release.jks`).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`)
Cross-compiled static ELF binaries live in `app/src/main/jniLibs/{arm64-v8a,armeabi-v7a}/libnetengine.so`.
* `go-engine/impairment.go` — Core packet shaper & controller:
  * **Normal Shaper:** Latency, triangular Jitter (`±ms`), independent or Gilbert-Elliott burst Packet Loss (`0–100%`, correlation `0–85%`), Bandwidth Cap (virtual wire + configurable queue backlog, default `900 ms`), `PreserveOrder` (`true` = clumping, `false` = out-of-order arrival), Packet Duplication (`0–25%`).
  * **Direction & Asymmetric Mode:** `upload`, `download`, `both` (note: in `both` mode, latency & jitter split 50/50 up/down, while `lossPercent` applies per pipe; `asymmetricMode = true` sets Upload and Download completely independently).
  * **Game Traffic Only (`udpOnly`):** Inspects IPv4/IPv6 headers (`proto == 17`, skips DNS port 53) so TCP session heartbeats & DNS stay clean while UDP gameplay packets are shaped.
  * **Stall Modes:** `bufferStall` (**Hold & Dump** — buffers up to 512 packets and dumps them in a burst when the stall ends) vs. `blackout` (**Silent Drop** — deletes 100% silently while Wi-Fi/5G stays connected).
  * **Auto-Repeating Pulse Loop (`pulseOnMs` / `pulseOffMs`):** Hands-free repeating ON/OFF cycle; dumps held packets at the end of every ON phase when `bufferStall = true`.
  * **Auto-Recovery Timer (`autoRecoverMs`):** `0` = stays running continuously; `> 0` = auto-stops after exact ms.
* `go-engine/netstack.go` — `gVisor` userspace TUN forwarder (TCP proxy + per-flow UDP forwarder with 60s idle timeout, 15s for DNS). Passes `(cfg, pulseOn)` into `Upload.Submit` and `Download.Submit`.
* `go-engine/main.go` — Unix control socket (`set_config`, `get_stats`, `stop`) + 120 ms live stats streamer.
* `go-engine/protect.go` — Android `VpnService.protect(fd)` and TUN `SCM_RIGHTS` handoff.
* `go-engine/impairment_test.go` — 8 Go unit tests (all passing).

### B. Android App & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
*(Internal Kotlin package remains `com.fieldnetsim.app`, while Android `applicationId` is `com.gamenetqa.app` so it runs cleanly side-by-side with `FieldNet Sim`.)*
* `model/SimModels.kt` — `ImpairmentConfig`, `SimPreset`, `AiProfilePack`, `SimPresets` (7 built-in presets + live cloud override list), `EngineStats`.
* `model/SimPrefs.kt` — SharedPreferences (`gamenetqa_prefs`), saves selected preset, Custom Lab config, synced Cloud AI Profile Pack, overlay position/opacity/scale/mode, and per-app target packages.
* `update/AppUpdater.kt` — Fetches `releases/latest.json`, downloads/installs APK in-app, and fetches `releases/ai_profiles.json` for 1-tap preset sync.
* `vpn/FieldNetVpnService.kt` — Local `VpnService` (`GameNet QA`), launches `libnetengine.so`, manages per-app targeting, foreground notifications, and overlay lifecycle.
* `overlay/FloatingOverlayManager.kt` — High-speed floating overlay:
  * **QA Pill Mode:** Scrollable `▾` preset menu (auto-refreshes when new AI profiles are pulled!), Lock Position (0 ms touch-down), **Tap Toggle** (stays ON), **Push-to-Hold** (finger down = ON, finger up = instant Normal), and optional **Click-Through Combo**.
  * **QA Quick Dock Mode:** 4 instant buttons (`NORM`, `SMOOTH`, `HITCH`, `CLUMP`).
* `ui/MainViewModel.kt` — Auto-checks for updates on launch, handles `pullAiProfiles()`, `resetBuiltInPresets()`, and `importCustomConfigJson()`.
* `ui/DashboardTab.kt` — Control tab with Top Auto-Update Banner, Power Card, Live Traffic Monitor (`Download`, `Upload`, `Passed`, `Dropped`), 1-Tap **Pull Latest AI Test Profiles** card, Preset Cards, and In-App Updater.
* `ui/CustomLabTab.kt` — Full manual lab + **Paste & Import AI Setting** JSON box + fine `5 Kbps` upload slider below `200 Kbps`.
* `ui/AppsAndOverlayTab.kt` — Overlay settings + Per-App Targeting picker.
* `ui/SimpleGuideTab.kt` — Plain-English Game QA guide.
* `app/src/test/.../SimModelsTest.kt` — Kotlin unit tests (all passing).

---

## 4. Rebuild Commands (Inside `cgfxxxnjft/game-net-qa`)

```bash
# 1. Test & rebuild Go engine (only needed if editing go-engine/)
cd go-engine
go test -v ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .

# 2. Run Android unit tests & build Samsung A15 arm64 release APK
cd ..
./gradlew testReleaseUnitTest assembleRelease --no-daemon
bash verify_apk.sh
```

### Samsung Galaxy A15 Setup Notes
* **Android Single-VPN Rule:** Android only allows ONE `VpnService` at a time. Never run a second commercial VPN alongside `GameNet QA`.
* **Optional Accessibility "Restricted Setting" Unlock (Samsung One UI):**
  `Settings → Apps → GameNet QA → top-right ⋮ menu → Allow restricted settings`, then `Settings → Accessibility → Installed apps → GameNet QA → ON`. *(Only required for Click-Through Combo; normal Tap Toggle & Push-to-Hold do not need Accessibility.)*
