# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-23 | Current App Version: **`GameNet QA v1.3.6` (`versionCode: 11`)** | Live Pack: **Pack v16 (MAX Pure-0ms Morph + Teleport-Safe `112%`/`142ms` Cap + Cloud-Tunable Morph Knobs)**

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
* **1-Tap Cloud AI Presets Pack (currently Pack v16 — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel:**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — App posts full X-Ray + **10-Second Forensic Logs (with real `L30%/L60%`, Morph `[M1]..[M3]`, Slow-Server Boost `[S1.12x]`/`[S1.25x]`, `Up/Down` pps, `Drop/s`, direct `1.1.1.1` ISP & DNS-fixed `ec2.eu-central-1` EU ping, A15 temp `°C` + Android Thermal `Th0..Th4`, Go CPU Scheduler `Lag Xms`, Free `RAM xxxM`, live game server `IP:port`) + `✓ Worked` / `✗ Melted 1ms` Markers** + Chronological Preset Switch Timeline straight as comments on Issue `#1` (using a private Fine-Grained GitHub Token saved ONLY on the phone, **NEVER** in git or APK!). Read latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`.
  * *Why GitHub Issue `#1` and NOT `ntfy.sh`?* We tested `ntfy.sh` on 2026-12-22 — `ntfy.sh` hit `HTTP 429` daily IP quota limits on shared NAT IPs. GitHub Issue `#1` is permanent, unlimited, and readable in 1 second!

### Important Signing, Token Security & Shizuku Notes for New Chats
* **Persistent Release Keystore (`v1.3.4` + `v1.3.5` + `v1.3.6`+):** Signed with `/home/antigravity/cgfxxxnjft/game-net-qa/signing/gamenetqa-release.jks` (**`SHA-256: 31209f4701bd1be0e25279e4c1290895cea7e8c5f3577598a0e47e7a7a78f733`**, gitignored from public repo). Because `v1.3.6` matches `v1.3.5`'s exact signature, updating `v1.3.5 -> v1.3.6` is a **1-tap In-App Update with ZERO uninstall**, preserving both saved reports and the user's GitHub token!
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC — GitHub immediately revokes exposed tokens!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Upgraded in `v1.3.6` (30/30 Go Tests Passing With `-race`)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **NEW in `v1.3.6` — `morphStyle = "pure0ms_max"` (MAX Power on Fast `40/s` AND Slow `28/s` Servers, Strict `+0ms / +0ms pk`):**
    * Eliminates Pack v15 `#6`'s weak `M3` (`50–80ms`) AND its fast-server `1.00×` power drop!
    * **3 Heavy Pure-`0ms` Phases:**
      * `M1`: Heavy Double-Tap `84/48/92/330ms ±24ms` (two heavy `67–116ms` back-to-back stutters, `+0ms`).
      * `M2`: Heavy Asymmetric Wild `96/218ms ±32ms` (`77–128ms` wild top — delivers the exact `1.24×` power of slow-server `#6` EVEN AT `Scale=1.00×` on fast `40/s` servers!).
      * `M3`: Tight Heavy Punch `82/182ms ±24ms` (`66–106ms` punches `~3.7×/sec`, ZERO weak `50ms` duds!).
  * **NEW in `v1.3.6` — 4 Cloud-Tunable Morph JSON Knobs (`morphOnScalePct`, `morphOffScalePct`, `morphMinSec`, `morphMaxSec`):**
    * Lets future `ai_profiles.json` packs scale Morph clump widths (`60..150%`), clean gaps (`60..150%`), and random rotation timing (`3..45s`) in **1 second with ZERO APK rebuild!**
  * **NEW in `v1.3.6` — Teleport-Safe Slow-Server Cap (`effectiveAdaptiveScalePct` + `142ms` ON cap):**
    * Heavy presets (`pure0ms_max` or `PulseOnMs >= 84ms`) cap slow-server boost at **`112%`** (vs `125%` on lighter presets like Pack v15 `#6`), AND any `ServerAdaptive` ON clump is hard-capped at **`142ms`** (proven 100% teleport-free across 88 live slices hitting `139ms` in Comments `#28`–`#46`!). `SnapshotStats` reports the exact effective `ServerScalePct`.
  * **Preserved from `v1.3.5`:** Random non-repeating Morph + Double-Drop Glue Guard, `"pure0ms"` / `"hybrid"` / `"classic"` styles, Zombie-Timer fix (`pulseGen uint64`), Go CPU Scheduler Lag Watchdog (`SchedLagPeakMs`), 75% lower A15 overlay/IPC overhead, Double-Tap 1-2 Stutter, True `+0ms` OOO Fast-Emit, and 2-Gear Combat-Surge (Custom Lab).
* `go-engine/impairment_test.go` — **30 Go tests passing with `-race`** (including `TestPure0msMaxCloudTunableAndTeleportCap` and `TestSimulatePackV16AllSevenPresetsReal60Pps` across BOTH `Fast42/s` and `Slow28/s` EU servers!).

### B. Android App, A15 Health Sensors, Overlay Optimization & Auto-Send UX (`app/src/main/java/com/fieldnetsim/app/`)
* `model/SimModels.kt` — `ImpairmentConfig` (with `morphOnScalePct`, `morphOffScalePct`, `morphMinSec`, `morphMaxSec`, `morphStyle`, `serverAdaptive`), `EngineStats` (with `serverScalePct`, `schedLagPeakMs`), and Go-verified **Pack v16** built directly into `SimPresets.BUILT_IN`.
* `model/SimPrefs.kt` — `isAutoSendOnMatchEnd()` defaults to **`true`** and auto-enables on token save.
* `model/QaSessionRecorder.kt` — **10-Second Forensic Slices** + `WORKED`/`MELTED` markers record `[S1.xx]`, `Th0..Th4`, `Lag Xms`, `RAM xxxM`, `L30%/L60%`, `[M1]..[M3]`, `Up/Down pps`, `Drop/s`, `ISP/EU ping`, `temp °C`, and `server IP:port`.
* `vpn/FieldNetVpnService.kt` — Samples battery temp + `PowerManager.currentThermalStatus` + `ActivityManager.MemoryInfo` free RAM MB + DNS-cached EU ping (`ec2.eu-central-1.amazonaws.com:443`).
* `overlay/FloatingOverlayManager.kt` — Cached render signatures (75% lower SurfaceFlinger overhead over live game); shows `S28•` on the pill when slow-server boost is active.
* `ui/MainViewModel.kt` & `ui/DashboardTab.kt` — Token setup + Auto-Send + Notification Bar `"Send to AI"` + Live Diagnostics card (`Th0..Th3`, `Slow-Srv Boost`, `CPU Lag`, `RAM`).
* `app/src/test/.../SimModelsTest.kt` — Full Kotlin unit tests for `v1.3.6` + Pack v16 (all passing).

---

## 4. Rebuild Commands & Hard Laws (NEVER VIOLATE!)

```bash
cd go-engine && go test -v -race ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

1. **Keep Quick Dock IDs intact** (`smooth_desync_med` at #3, `fast_micro_hitch` at #4, `jiggle_clump` at #5).
2. **Keep Download 100% clean** (`direction = "upload"`, `udpOnly = true`).
3. **NEVER add heavy ping** (`> +12–15ms` avg ping or `+80ms+` steady delay/waves hurts Team B).
4. **NEVER cross `36%+` upload loss** (`36–42%` in Pack v3/v9/v12 or `v1.3.3` 61% crash eats Team B's shots!).
5. **NEVER use 30s `0%`-drop cooling pauses (`AutoGuard`) OR weak `~16%` Gear-1 walking cruise (`Combat-Surge`) as top presets!**
6. **Keep future AIs open-minded:** Treat `Pure-0ms` vs `Hybrid` as **strong live evidence, NOT a rigid permanent ban** — future chats may freely test new mechanics!
7. **ALWAYS simulate every new pack in Go (on BOTH `42/s` and `28/s` servers!) before pushing, AND rank presets STRONGEST → MILDEST in plain English!**
