# GameNet QA — Studio Network QA Project Brief & Code Map

> **Updated:** `2026-12-31` | **Repo:** `cgfxxxnjft/game-net-qa` (PUBLIC repo — never commit secrets, PATs, `.jks` keystores, or real IPs/ports) | **Live APK:** `GameNet QA v1.3.12` (`versionCode: 18`, `releases/GameNetQA-arm64.apk`) | **Live Cloud Pack:** `Pack v36` (`releases/ai_profiles.json`) | **Live Telemetry:** `177` reports on GitHub Issue `#1`

---

## 1. Studio Context & Main QA Objective

### Background & Authorized QA Purpose
* **Who we are:** An indie game studio building an unreleased mobile-first Third-Person Shooter (netcode architecture closely comparable to **Unreal Engine 4 / PUBG-style instant-respawn TDM**).
* **Why we built `GameNet QA`:** Before launching globally with heavier character/weapon cosmetics and an eventual PC version, our QA team is stress-testing how the game's UDP netcode, server reconciliation, lag compensation, and aim-assist tracking behave under harsh real-world cross-region mobile network conditions.
* **`GameNet QA` is our authorized internal Android `VpnService` + Go UDP packet-shaping QA harness** running strictly on our own studio test device (`Samsung Galaxy A15`). It performs zero game-client modification and zero memory tampering — it only shapes UDP packets locally on the test phone and logs anonymized packet-timing telemetry.
* **Test Environment (Intentionally Extreme Real-World Disadvantage):**
  * **Team B (Device Under Test):** Mid-end **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`, 4GB RAM)** running a GFX tool (smooth ~60 FPS), physically in **North America connected to EU servers** (`~135–160ms` real base RTT before shaping), staying continuously connected.
  * **Team A (Clean Reference Opponents):** Flagship phones (`90–120 FPS`) and stronger mid-high devices on cleaner connections.
  * **Proving Ground:** Live instant-respawn TDM is intentionally our main test bench (instant respawn means manual ON/OFF toggling mid-match is impractical and not what we want to rely on).

### Main QA Objective (Do Not Lose Any Constraint Below!)
Discover continuous, long-lasting UDP wire conditions in `GameNet QA` where:
1. **Team A's aim-assist tracking visibly loses clean lock onto Team B** *(not ugly sideways teleporting/rubber-banding — specifically breaking smooth aim-assist lock so shots drift off-target)*, **AND**
2. **Team A stops instantly eliminating Team B in `<1ms` face-to-face bursts** (including when Team B spots and fires first),

**STRICTLY WITHOUT:**
* Inflating Team B's ping (causing behind-cover deaths),
* Stuttering or freezing Team B's own screen/visuals,
* Lagging or freezing Team B's own aim/controls right in front of Team A,
* Breaking reloads or weapon switching (`>130B` action packets), or
* **Losing effect / fading away after 1–6 minutes** (inconsistency & late-match fade are currently the #1 unsolved problem!).

### Working Style
* **Think completely independently from first principles of UE4 / mobile UDP netcode.** Do **not** limit yourself to previous AIs' theories, preset designs, or assumptions — treat `02_TEST_DATA_AND_WINNERS_SUMMARY.md` as raw evidence and prior experiments, not fixed rules.
* Explain findings clearly in **simple, everyday English** with exact raw `WORKED / MELTED` counts and honest tradeoffs (no hype, never promise `"guaranteed"` or `"never fades"`).

---

## 2. Live Channels, Branches & Repository Map

### Branches (`cgfxxxnjft/game-net-qa`)
* **`main` branch:** Full Android/Kotlin app (`app/`), Go UDP shaping engine (`go-engine/`), tests, `verify_pack.sh`, `verify_apk.sh`, and `handoff/`.
* **`releases` branch:** Holds **ONLY** the 3 live phone files:
  * `GameNetQA-arm64.apk` (`v1.3.12` Build 18) — in-app 1-tap updater
  * `ai_profiles.json` (**Pack v36**) — in-app 1-tap **"Pull AI Profiles"** (zero APK reinstall needed for preset-only updates!)
  * `latest.json` — auto-updater manifest
* **Live Phone Telemetry (GitHub Issue `#1` — 177 reports and growing):**
  Pull all raw reports directly with:
  ```bash
  gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"
  ```
  *(All real game server IPs and ports are anonymized inside Go and Kotlin as `Srv #1`, `Srv #2`, ...)*

### Core Code Map
* **`go-engine/`** (cross-compiled to `app/src/main/jniLibs/arm64-v8a/libnetengine.so`):
  * `go-engine/impairment.go` — Core UDP packet shaper, controller, preset modes (`renewalChaos`, `morphMode`, `blackout`, `doubleTap`, `layerPulseOnBase`, `lossPercent/burstCorrelation`, `asymmetricMode`, `sawtooth`), and live telemetry sensors.
    * **Known `v1.3.12` Sensor Bugs in `impairment.go:660-696`:**
      1. `SrvReactDeltaPct` (`React Srv`): `lastHoleEmitNs` overwrites at `350ms` during a `370ms` measurement window, and 10s counter rollovers divide `0` packets by `0.25s` -> noisy artifacts (do not trust as a server-adaptation signal!).
      2. `EchoRttMs`: filters for `len(pkt) == 50`, whereas real game echo packets in live logs are **`45B` (55%) / `46B` (15%)** -> almost never triggers cleanly.
  * `go-engine/raw_udp.go` — Non-blocking raw IPv4 UDP NAT relay (`129µs` flow dial), IPv4 fragment handling (`0x3fff`).
  * `go-engine/netstack.go` — gVisor fallback & `tunReadLoop`.
  * `go-engine/main.go` — Local Unix control socket (`250ms` stats tick, IP anonymization).
  * `go-engine/pack_v36_wire_test.go` & `go-engine/v1312_engine_test.go` — `-race` wire tape-measure & engine tests.
* **`app/src/main/java/com/fieldnetsim/app/`**:
  * `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, and `SimPresets.BUILT_IN` (10 presets; must stay 1-to-1 with active pack JSON).
  * `model/QaSessionRecorder.kt` & `model/SimPrefs.kt` — Privacy-safe report builder, pack-scoped telemetry, `15s` debounced prefs.
  * `vpn/FieldNetVpnService.kt` — Android `VpnService` lifecycle, Go engine process runner, socket protection IPC.
  * `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Quick Dock (Quick Dock IDs: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
  * `update/AppUpdater.kt` & `update/CloudReportUploader.kt` — 1-tap APK/profile sync and Issue `#1` uploader.
  * `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Unit tests enforcing JSON/Kotlin parity & safety constraints.

---

## 3. Build, Signing & Release Verification Commands

### Permanent Release Keystore (Required for 1-Tap In-Place APK Updates!)
* `v1.3.11+` APKs are signed with permanent keystore SHA-256: `4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`.
* If building an APK, `app/build.gradle.kts` auto-decodes `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` into gitignored `signing/gamenetqa-release.jks`. Never commit `.jks` or base64 keystore files.
* Cloud-only `releases/ai_profiles.json` updates need **zero** keystore and **zero** APK rebuild.

### Cloud-Only Preset Update (`releases/ai_profiles.json`)
```bash
bash verify_pack.sh handoff/pack_vNN_ai_profiles.json handoff/pack_v28_ai_profiles.json
(cd go-engine && go vet ./... && go test -v -race -count=1 -run "TestWireTapeMeasurePackV36|TestV1312" ./...)
./gradlew testReleaseUnitTest --no-daemon

# Publish ONLY ai_profiles.json to releases branch via temporary worktree:
git fetch origin releases:refs/remotes/origin/releases
rm -rf /tmp/gamenetqa_releases_wt
git worktree add /tmp/gamenetqa_releases_wt origin/releases
cp handoff/pack_vNN_ai_profiles.json /tmp/gamenetqa_releases_wt/ai_profiles.json
git -C /tmp/gamenetqa_releases_wt add ai_profiles.json
git -C /tmp/gamenetqa_releases_wt commit -m "Publish Pack vNN cloud AI profiles"
git -C /tmp/gamenetqa_releases_wt push origin HEAD:releases
git worktree remove --force /tmp/gamenetqa_releases_wt
```

### Full APK Build (ONLY When Go/Kotlin Engine Code Changes!)
```bash
# 1. Cross-compile arm64 Go binary FIRST:
(cd go-engine && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .)

# 2. ALWAYS run a FULL CLEAN Gradle build (NEVER incremental assembleRelease — incremental Kotlin skipped SimStateBus on Build 17 and caused a startup NoSuchMethodError!):
./gradlew clean testReleaseUnitTest assembleRelease --no-daemon

# 3. Verify fresh libnetengine.so, keystore SHA-256, versionCode, and 0 DEX NoSuchMethodError:
bash verify_apk.sh
```
*(When sharing a newly pushed APK link, use the exact commit-SHA `raw.githubusercontent.com` URL so GitHub's 5-minute CDN cache doesn't serve an older APK.)*
