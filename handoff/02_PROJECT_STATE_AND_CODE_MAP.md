# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-23 | Current App Version: **`GameNet QA v1.3.6` (`versionCode: 11`)** | Live Cloud Pack: **Pack v17 (100% FIXED No-Boost + Short Clean Gaps + High-Duty `<85B` Shield + Layered `<=130B` + `0%`-Loss Micro Reverse-Flush)**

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

* **Samsung A15 APK (`v1.3.6`, build 11 — 1-tap In-App Update over `v1.3.4`/`v1.3.5`, ZERO uninstall!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v17 — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`59` live reports already uploaded!):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is **ALREADY saved locally on their Samsung A15** (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). App posts full X-Ray + **10-Second Forensic Logs (`L30%/L60%`, Morph `[M1]..[M3]`, `Up/Down` pps, `Drop/s`, `ISP/EU` ping, A15 temp `°C` + Android Thermal `Th0..Th4`, Go CPU `Lag Xms`, Free `RAM xxxM`, live game server `IP:port`) + Markers + Switch Timeline**. Read all latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER ask the user to re-paste a token, and NEVER bake a PAT into git or APK (public repo)!**
  * *Why GitHub Issue `#1` and NOT `ntfy.sh`?* Tested on 2026-12-22 — `ntfy.sh` hit `HTTP 429` shared-IP daily limits. GitHub Issue `#1` is permanent, unlimited, and instant!

### Important Signing, Auto-Update, Token Security & Shizuku Notes for New Chats
* **Persistent Release Keystore (`v1.3.4` + `v1.3.5` + `v1.3.6`+):** Signed with `/home/antigravity/cgfxxxnjft/game-net-qa/signing/gamenetqa-release.jks` (**`SHA-256: 31209f4701bd1be0e25279e4c1290895cea7e8c5f3577598a0e47e7a7a78f733`**, gitignored from public repo). **ALWAYS sign every future APK build with this exact keystore** (already configured in `app/build.gradle.kts`) and bump `versionCode` + `releases/latest.json` so the user gets **1-tap In-App Auto-Update with ZERO uninstall** — preserving their saved GitHub token, Auto-Send, and logs forever!
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` so the user taps **`Pull AI Profiles`** (zero APK rebuild!).
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC — GitHub immediately revokes exposed tokens!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.6` (31/31 Go Tests Passing With `-race`)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **4 Cloud-Tunable Morph JSON Knobs (`morphOnScalePct`, `morphOffScalePct`, `morphMinSec`, `morphMaxSec`):** Lets `ai_profiles.json` packs scale Morph clump widths (`60..150%`), clean gaps (`60..150%`), and random rotation timing (`3..45s`) in **1 second with ZERO APK rebuild!**
  * **Morph Styles (`pure0ms_max`, `pure0ms`, `hybrid`, `classic`)** + Random non-repeating Morph + Double-Drop Glue Guard + Zombie-Timer fix (`pulseGen uint64`).
  * **`ServerAdaptive` (OFF IN PACK v17!):** Exists in engine for legacy/custom use — **keep `false` unless you invent a genuinely stable non-bouncing design**, because live logs (`Comments #45–#52`) proved watching `DownUdpPps` caused `1.25× ↔ 1.02×` bouncing every 10s mid-match and turned OFF during fights & on `40/s` servers!
  * **Core Shaping Modes:** `Blackout` timed clumps, `DoubleTap` 1-2 stutter, `LayerPulseOnBase` gap micro-drops, `BufferStall` + `FlushReverse` (0%-loss backwards burst dump), `StallKeepLatest`, `WavePeriodMs/WavePeakMs` (sawtooth/triangle), `BimodalJitter`, `DupPercent` (ghost echo), `UpBandwidthKbps/QueueBacklogMs`, Smart Packet-Size Filter (`minPacketBytes`/`maxPacketBytes`), Live Go CPU Scheduler Lag Watchdog (`SchedLagPeakMs`), and 2-Gear Combat-Surge.
* `go-engine/impairment_test.go` — **31 Go tests passing with `-race`** (including `TestSimulatePackV17AllSevenPresetsReal60Pps` across BOTH `Fast42/s` and `Slow28/s` servers!).

### B. Android App, Auto-Updater, A15 Health Sensors, Overlay & Auto-Send UX (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig` (all Go wire fields), `EngineStats`, and `SimPresets` (overridden in 1s by `releases/ai_profiles.json`).
* `model/SimPrefs.kt` — Persists saved GitHub token, `Auto-Send` (defaults `true`), cloud pack, and logs across in-app updates.
* `model/QaSessionRecorder.kt` — **10-Second Forensic Slices** + `WORKED`/`MELTED` markers record `[S1.xx]`, `Th0..Th4`, `Lag Xms`, `RAM xxxM`, `L30%/L60%`, `[M1]..[M3]`, `Up/Down pps`, `Drop/s`, `ISP/EU ping`, `temp °C`, and `server IP:port`.
* `vpn/FieldNetVpnService.kt` — Samples battery temp + `PowerManager.currentThermalStatus` + `ActivityManager.MemoryInfo` free RAM MB + DNS-cached EU ping (`ec2.eu-central-1.amazonaws.com:443`) + Notification Bar `"Send to AI"` action.
* `overlay/FloatingOverlayManager.kt` — Cached render signatures (75% lower SurfaceFlinger overhead over live game).
* `ui/MainViewModel.kt` & `ui/DashboardTab.kt` — Auto-Update banner, `Pull AI Profiles`, Token setup, Auto-Send, Live Diagnostics card (`Th0..Th3`, `CPU Lag`, `RAM`).
* `app/src/test/.../SimModelsTest.kt` — Full Kotlin unit tests (all passing).

---

## 4. Rebuild Commands & Lessons Learned (Context, NOT Handcuffs!)

```bash
cd go-engine && go test -v -race ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

**Hard Technical Safety Rules (Keep These Always):**
1. **Keep Quick Dock IDs intact** (`smooth_desync_med` at #3, `fast_micro_hitch` at #4, `jiggle_clump` at #5) and **ALWAYS sign with `signing/gamenetqa-release.jks`** (`31209f47...78f733`) so user NEVER has to uninstall or re-enter their GitHub token!
2. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file**.
3. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps BEFORE pushing**, and **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**!

**Strong Live Evidence From 59 Reports (Learn From These Mistakes — Yet Think Outside the Box Freely!):**
4. **Auto-Boost (`serverAdaptive`) bounced wildly `1.25× ↔ 1.02×` mid-match** (`Comments #45–#52`) → don't secretly alter power behind the user's back!
5. **High steady upload delay (`+65–200ms`, Pack v2/v5/v6) hurt Team B** (behind-cover deaths) & **`33–42%` ALL-UDP loss (Pack v3/v9/v12/v16) ate Team B's own bullets/reloads**.
6. **Wide `250–354ms` clean gaps (Pack v16) let Flagship insta-melt Team B in 1ms**, **tiny `64–72ms` drops (Pack v17 `#6/#5/#4`) were too weak**, and **`<85B`-only drops (Pack v17 `#7`) leaked live position through `85–130B` packets during gunfights**.
7. **30s `0%`-drop cooling pauses (`AutoGuard`) & `~16%` Gear-1 walking cruise (`Combat-Surge`) left Team B naked on fast TDM peeks.**
8. **ZERO HANDCUFFS:** Do NOT treat past experiments as permanent bans on inventing smarter hybrids or brand-new Go engine mechanics! If you see a flaw in our assumptions (e.g., why Pack v15/v16/v17 got stuck inside pure upload blackout drops), challenge it boldly!
