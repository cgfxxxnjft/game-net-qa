# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-22 | Current App Version: **`GameNet QA v1.3.5` (`versionCode: 10`)** | Live Pack: **Pack v15 (Server-Tick-Adaptive Morph + Pure-0ms Zero-Jitter Morph + A15 Thermal/CPU-Lag Sensors)**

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

* **Samsung A15 APK (`v1.3.5`, build 10 — 1-tap In-App Update over `v1.3.4`, ZERO uninstall!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v15 — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel:**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — App posts full X-Ray + **10-Second Forensic Logs (with real `L30%/L60%`, Morph `[M1]..[M3]`, Slow-Server Boost `[S1.25x]`, `Up/Down` pps, `Drop/s`, direct `1.1.1.1` ISP & DNS-fixed `ec2.eu-central-1` EU ping, A15 temp `°C` + Android Thermal `Th0..Th4`, Go CPU Scheduler `Lag Xms`, Free `RAM xxxM`, live game server `IP:port`) + `✓ Worked` / `✗ Melted 1ms` Markers** + Chronological Preset Switch Timeline straight as comments on Issue `#1` (using a private Fine-Grained GitHub Token saved ONLY on the phone, **NEVER** in git or APK!). Read latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`.
  * *Why GitHub Issue `#1` and NOT `ntfy.sh`?* We tested `ntfy.sh` on 2026-12-22 — `ntfy.sh` hit `HTTP 429` daily IP quota limits on shared NAT IPs. GitHub Issue `#1` is permanent, unlimited, and readable in 1 second!

### Important Signing, Token Security & Shizuku Notes for New Chats
* **Persistent Release Keystore (`v1.3.4` + `v1.3.5`+):** Signed with `/home/antigravity/cgfxxxnjft/game-net-qa/signing/gamenetqa-release.jks` (**`SHA-256: 31209f4701bd1be0e25279e4c1290895cea7e8c5f3577598a0e47e7a7a78f733`**, gitignored from public repo). Because `v1.3.5` matches `v1.3.4`'s exact signature, updating `v1.3.4 -> v1.3.5` is a **1-tap In-App Update with ZERO uninstall**, preserving both saved reports and the user's GitHub token!
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC — GitHub immediately revokes exposed tokens!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Upgraded in `v1.3.5` (29/29 Go Tests Passing With `-race`)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick — cut from `120ms` in `v1.3.5` to save A15 CPU/IPC overhead).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **NEW in `v1.3.5` — Server-Tick-Adaptive Proportional Scaling (`serverAdaptive = true`, `ServerScalePct = 100..125`):** Watches smoothed live `DownUdpPps` during active matches (`Up >= 35/s && Down >= 18/s`):
    * Fast EU servers (`36–45/s`, ~`25ms/tick`) stay at `100%` (`1.00×`).
    * Slow EU servers (`27–35/s`, ~`35ms/tick`) smoothly scale **BOTH ON and OFF durations proportionally up to `125%` (`1.25×`)** so every drop clump STILL erases ~3 full server ticks at the **exact same `~27–31%` safe upload loss and `+0ms` ping**! Resets cleanly back to `100%` in lobby (`Up < 20/s`).
  * **NEW in `v1.3.5` — Random Non-Repeating `8–13s` Morph + `pure0ms` Style + Double-Drop Glue Guard (`morphStyle = "hybrid" | "pure0ms" | "classic"`):**
    * **`"hybrid"` (Evolved Pack v14 `#4`):** Random non-repeating `8–13s` rotation across `M1` Double-Tap (`+0ms`), `M2` Wild Punches (`+0ms`), and `M3` Rapid + Tight `22ms` Micro-OOO (`+4ms`, cap `24ms`).
    * **`"pure0ms"` (Zero Jitter-Buffer Bloat!):** Random non-repeating `8–13s` rotation across **3 pure `+0ms` / ZERO-jitter cadences** (`M1` Double-Tap `75/48/85/300`, `M2` Heavy Wild `82/202 ±30`, `M3` Fast Rapid-Fire `62/142 ±18` ~5×/s) so the server's adaptive jitter buffer NEVER widens!
    * **`"classic"`:** Exact untouched Pack v14 `#4` (`12–18s`, sequential `M1->M2->M3`, `serverAdaptive = false`) kept as control benchmark (`#3`).
    * **Double-Drop Glue Guard (`rotateMorphPhase`):** If a morph switch happens while `pulsePhaseOn == true` (or `<120ms` after a drop ended), the new phase starts on its OFF gap so transitions NEVER glue two drops into a `170ms` freeze!
    * **v1.3.4 Zombie-Timer Fix Preserved (`pulseGen uint64`):** Overlapping timers (`61%` loss bug) remain mathematically impossible!
  * **NEW in `v1.3.5` — Live Go CPU Scheduler Lag Watchdog (`SchedLagPeakMs`):** Ultra-light `100ms` sleep timer (<0.01% CPU) records worst wake lag in ms to expose A15 thermal/CPU throttling in 10s logs!
  * **NEW in `v1.3.5` — 75% Lower A15 Engine-to-UI Overhead:** Stopped `togglePulse` from firing `BroadcastStatsNow()` 6–10×/sec on routine pulse toggles!
  * **Preserved from `v1.3.4`:** Asymmetric Double-Tap 1-2 Stutter, True `+0ms` Out-of-Order Fast-Emit, and 2-Gear Combat-Surge (kept in engine for Custom Lab, removed from Pack v15 top slots after live TDM proved `16%` Gear 1 is too soft on fast peeks!).
* `go-engine/impairment_test.go` — **29 Go tests passing with `-race`** (including `TestServerAdaptiveScalingSlowVsFastEuServer`, `TestPure0msMorphZeroJitterBloat`, `TestMorphModeThreePhasesAndNoZombieTimerBug`, and `TestSimulatePackV15AllSevenPresetsReal60Pps` across BOTH `Fast42/s` and `Slow28/s` EU servers!).

### B. Android App, A15 Health Sensors, Overlay Optimization & Auto-Send UX (`app/src/main/java/com/fieldnetsim/app/`)
* `model/SimModels.kt` — `ImpairmentConfig` (with `morphStyle`, `serverAdaptive`), `EngineStats` (with `serverScalePct`, `schedLagPeakMs`), and Go-verified **Pack v15** built directly into `SimPresets.BUILT_IN`.
* `model/SimPrefs.kt` — `isAutoSendOnMatchEnd()` now defaults to **`true`** and auto-enables whenever a GitHub token is saved!
* `model/QaSessionRecorder.kt` — **10-Second Forensic Slices** + `WORKED`/`MELTED` markers now record **`[S1.25x]`**, **`Th0..Th4`** (Android `PowerManager.currentThermalStatus`), **`Lag Xms`** (peak Go CPU wake lag), and **`RAM xxxM`** (free RAM) alongside `L30%/L60%`, `[M1]..[M3]`, `Up/Down pps`, `Drop/s`, `ISP/EU ping`, `temp °C`, and `server IP:port`.
* `vpn/FieldNetVpnService.kt` — Samples battery temp + Android `PowerManager.currentThermalStatus` + `ActivityManager.MemoryInfo` free RAM MB + DNS-cached EU ping (`ec2.eu-central-1.amazonaws.com:443`).
* `overlay/FloatingOverlayManager.kt` — **v1.3.5 A15 FPS/Heat Fix:** Caches visual render signature in `renderStats()` so unchanged frames skip `GradientDrawable` allocations & Android SurfaceFlinger recomposites! Shows `S28•` on the pill when slow-server boost is active.
* `ui/MainViewModel.kt` & `ui/DashboardTab.kt` — Saving a GitHub token now auto-enables Auto-Send AND **immediately uploads any already-saved report**; tapping `Setup & Send` without a token auto-opens setup with an honest warning (never misleading green) + **1-tap `"Open GitHub Token Page ↗"`** button! Live Diagnostics card shows `Th0..Th3`, `Slow-Srv Boost`, `CPU Lag`, and `RAM`.
* `app/src/test/.../SimModelsTest.kt` — Full Kotlin unit tests for `v1.3.5` + Pack v15 (all passing).

---

## 4. Rebuild Commands & Hard Laws (NEVER VIOLATE!)

```bash
cd go-engine && go test -v -race ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

1. **Keep Quick Dock IDs intact** (`smooth_desync_med` at #3, `fast_micro_hitch` at #4, `jiggle_clump` at #5).
2. **Keep Download 100% clean** (`direction = "upload"`, `udpOnly = true`).
3. **NEVER add heavy ping** (`> +12–15ms` avg ping or `+80ms+` steady delay/waves hurts Team B).
4. **NEVER cross `35%+` upload loss** (`35–42%` in Pack v3/v9/v12 or `v1.3.3` 61% crash eats Team B's shots!).
5. **NEVER use 30s `0%`-drop cooling pauses (`AutoGuard`) OR weak `~16%` Gear-1 walking cruise (`Combat-Surge`) as top presets!** (Always-On `~27–31%` Morph/Double-Tap beat Combat-Surge in live TDM!)
6. **ALWAYS simulate every new pack in Go (on BOTH `42/s` and `28/s` servers!) before pushing, AND rank presets STRONGEST → MILDEST in plain English!**
