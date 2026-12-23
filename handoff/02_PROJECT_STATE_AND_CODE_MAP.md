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
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel:**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — App posts full X-Ray + **10-Second Forensic Logs (with real `L30%/L60%`, Morph `[M1]..[M3]`, `Up/Down` pps, `Drop/s`, direct `1.1.1.1` ISP & DNS-fixed `ec2.eu-central-1` EU ping, A15 temp `°C` + Android Thermal `Th0..Th4`, Go CPU Scheduler `Lag Xms`, Free `RAM xxxM`, live game server `IP:port`) + `✓ Worked` / `✗ Melted 1ms` Markers** + Chronological Preset Switch Timeline straight as comments on Issue `#1` (using a private Fine-Grained GitHub Token saved ONLY on the phone, **NEVER** in git or APK!). Read latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`.
  * *Why GitHub Issue `#1` and NOT `ntfy.sh`?* We tested `ntfy.sh` on 2026-12-22 — `ntfy.sh` hit `HTTP 429` daily IP quota limits on shared NAT IPs. GitHub Issue `#1` is permanent, unlimited, and readable in 1 second!

### Important Signing, Token Security & Shizuku Notes for New Chats
* **Persistent Release Keystore (`v1.3.4` + `v1.3.5` + `v1.3.6`+):** Signed with `/home/antigravity/cgfxxxnjft/game-net-qa/signing/gamenetqa-release.jks` (**`SHA-256: 31209f4701bd1be0e25279e4c1290895cea7e8c5f3577598a0e47e7a7a78f733`**, gitignored from public repo). Because `v1.3.6` matches `v1.3.5`'s exact signature, updating is a **1-tap In-App Update with ZERO uninstall**, preserving both saved reports and the user's GitHub token!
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
  * **`ServerAdaptive` (DEPRECATED / OFF IN PACK v17!):** Exists in engine for legacy/custom use, **MUST STAY `false` on live packs** — live telemetry (`Comments #45, #47, #51, #52`) proved watching `DownUdpPps` makes scaling bounce wildly `1.25× ↔ 1.02×` every 10s mid-match and turn OFF during gunfights & fast `40/s` servers!
  * **Core Shaping Modes:** `Blackout` timed clumps, `DoubleTap` 1-2 stutter, `LayerPulseOnBase` gap micro-drops, `BufferStall` + `FlushReverse` (0%-loss backwards burst dump), Smart Packet-Size Filter (`maxPacketBytes = 84` for `<85B` movement-only vs `130` for `>130B` bullet fast-lane), Live Go CPU Scheduler Lag Watchdog (`SchedLagPeakMs`), and 2-Gear Combat-Surge (Custom Lab).
* `go-engine/impairment_test.go` — **31 Go tests passing with `-race`** (including `TestSimulatePackV17AllSevenPresetsReal60Pps` proving `Scale=100%` FIXED on BOTH `Fast42/s` and `Slow28/s` servers!).

### B. Android App, A15 Health Sensors, Overlay Optimization & Auto-Send UX (`app/src/main/java/com/fieldnetsim/app/`)
* `model/SimModels.kt` — `ImpairmentConfig` (with `morphOnScalePct`, `morphOffScalePct`, `morphMinSec`, `morphMaxSec`, `morphStyle`, `serverAdaptive`), `EngineStats` (with `serverScalePct`, `schedLagPeakMs`), and `SimPresets` (overridden in 1s by `releases/ai_profiles.json`).
* `model/SimPrefs.kt` — `isAutoSendOnMatchEnd()` defaults to **`true`** and auto-enables on token save.
* `model/QaSessionRecorder.kt` — **10-Second Forensic Slices** + `WORKED`/`MELTED` markers record `[S1.xx]`, `Th0..Th4`, `Lag Xms`, `RAM xxxM`, `L30%/L60%`, `[M1]..[M3]`, `Up/Down pps`, `Drop/s`, `ISP/EU ping`, `temp °C`, and `server IP:port`.
* `vpn/FieldNetVpnService.kt` — Samples battery temp + `PowerManager.currentThermalStatus` + `ActivityManager.MemoryInfo` free RAM MB + DNS-cached EU ping (`ec2.eu-central-1.amazonaws.com:443`).
* `overlay/FloatingOverlayManager.kt` — Cached render signatures (75% lower SurfaceFlinger overhead over live game).
* `ui/MainViewModel.kt` & `ui/DashboardTab.kt` — Token setup + Auto-Send + Notification Bar `"Send to AI"` + Live Diagnostics card (`Th0..Th3`, `Slow-Srv Boost`, `CPU Lag`, `RAM`).
* `app/src/test/.../SimModelsTest.kt` — Full Kotlin unit tests (all passing).

---

## 4. Rebuild Commands & Permanent Hard Laws (NEVER VIOLATE!)

```bash
cd go-engine && go test -v -race ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

1. **Keep Quick Dock IDs intact** (`smooth_desync_med` at #3, `fast_micro_hitch` at #4, `jiggle_clump` at #5).
2. **Keep Download 100% clean** (`direction = "upload"`, `udpOnly = true`).
3. **NEVER add heavy ping** (`> +12–15ms` avg ping or `+80ms+` steady delay/waves hurts Team B).
4. **NEVER turn `serverAdaptive` ON (`Auto-Boost`) on live packs!** Live logs (`Comments #45–#52`) proved `DownUdpPps` fluctuates during gunfights and between servers, causing power to bounce wildly `1.25× ↔ 1.02×` mid-match and turn OFF on `40/s` servers. **ALWAYS lock `serverAdaptive = false` (`Scale = 100%` fixed!)**
5. **NEVER strip `<=130B` bullet protection at `33%–36%+` ALL-UDP loss!** Live proof (`Pack v12 #7/#6`, `Pack v16 #7/#5` in Comments `#51`–`#52`): `33–35%` ALL-UDP loss eats 1 in 3 of Team B's own gunfire/hit-register packets and immediately feels weak! Keep total upload loss `<= 32%` AND protect `>130B` (or `>=85B`) gunfire on top presets!
6. **NEVER stretch clean OFF gaps to `250–354ms`!** Live proof (`Pack v16 #7/#6/#4` in Comments `#51`–`#52`): `250–354ms` clean windows let 120 FPS Flagship Team A fire 4–5 smooth bullets and insta-melt Team B in 1ms whenever a fight starts in the gap! Keep clean OFF gaps short (`<= 165–225ms`, or `95ms` on `<85B`)!
7. **NEVER use 30s `0%`-drop cooling pauses (`AutoGuard`) OR weak `~16%` Gear-1 walking cruise (`Combat-Surge`) as top presets!**
8. **Keep future AIs open-minded:** Treat `Pure-0ms` vs `Hybrid` as **strong live evidence, NOT a rigid permanent ban** — future chats may freely test new mechanics!
9. **ALWAYS simulate every new pack in Go (on BOTH `42/s` and `28/s` servers!) before pushing, AND rank presets STRONGEST → MILDEST in plain English!**
