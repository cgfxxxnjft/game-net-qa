# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-17 | Current App Version: **`GameNet QA v1.3.2` (`versionCode: 7`)** | Live Pack: **Pack v12 (100% Continuous Anti-Adapt 0ms-Ping)**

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

* **Samsung A15 APK (`v1.3.2`, build 7):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v12 `f8b6997` — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel:**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — App posts full X-Ray + **10-Second Forensic Logs (with real `L30%/L60%` rolling upload loss, `[COOL]` tag, `Up/Down` pps, `Drop/s`, direct `1.1.1.1` ISP & `ec2.eu-central-1` EU ping, A15 temp `°C`, live game server `IP:port`) + `✓ Worked` / `✗ Melted 1ms` Markers** + Chronological Preset Switch Timeline straight as comments on Issue `#1` (using a private Fine-Grained GitHub Token saved ONLY on the phone, **NEVER** in git or APK!). Read latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`.

### Important Signing, Token Security & Shizuku Notes for New Chats
* **Release Keystore (`v1.3.2`):** Signed with `signing/gamenetqa-release.jks` (`SHA-256: ef9c85241a08b1b5725bdf9937487861015e77afe6729a66b7a43c3f3a276122`, gitignored from public repo). Note that a brand-new VM without that keystore requires a 1-time uninstall/reinstall when building a new APK — **so prefer `ai_profiles.json` cloud updates (1-second sync, ZERO uninstall!) unless a real Go/Android code upgrade is needed!**
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC — GitHub immediately revokes exposed tokens!). The token stays privately inside `SimPrefs` on the user's phone.
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary). User also runs a separate Shizuku optimizer on the A15; Shizuku closing cannot stop `GameNet QA`.

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Upgraded in `v1.3.2` (22/22 Go Unit Tests Passing)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, fallback to `gVisor` for TCP/IPv6/fragments). Eliminates hidden `+80–135ms` Samsung A15 spikes (`Normal` = `+0ms`).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **NEW in `v1.3.2` — Real 30s/60s Rolling Upload Loss Ring Buffer (`RollingLoss30s`, `RollingLoss60s`):** 60-slot 1-second ring buffer tracking exact upload drops ÷ seen UDP across BOTH active presets and `Normal` rest (zero hot-path lock overhead).
  * **NEW in `v1.3.2` — `nextPulseOnDurLocked` (`impairment.go:871` — IMPORTANT AUDIT NOTE!):** Caps ON pulse variation to `±10%` of `pulseOnMs` (`minFloor = baseMs - baseMs/10`) while OFF gap gets full `±pulseJitterMs`. **CAVEAT CAUGHT IN COMMENT #12:** This ALSO caps upward ON spikes to `+10%`, so to hit `90–110ms` punches you must set `pulseOnMs = 95–100` (not `75 ± 30`)! If building `v1.3.3` later, consider allowing **asymmetric ON jitter** (floor at `90%` of `pulseOnMs`, allow upward spikes to `+30%` for wild anti-adapt chaos!).
  * **NEW in `v1.3.2` — `AutoGuardMaxLoss60s` / `AutoGuardResumeLoss60s`:** Automatic `0%`-drop cooling hysteresis + `<25 pps` idle pause. **PROVEN FLAW IN COMMENT #12:** Setting `24% → 15%` on a 60s window caused `30–35s` straight `0%`-drop shutoffs, leaving Team B naked for half the match! Disabled (`0.0`) on all Pack v12 presets.
  * **Existing proven controls:** `blackout`, `pulseOnMs/OffMs/JitterMs`, `layerPulseOnBase`, `lossPercent`, `burstCorrelation` (Gilbert-Elliott 2-state Markov burst drops — ZERO timer!), `minPacketBytes` / `maxPacketBytes`, `udpOnly` (skips DNS port 53), `direction`, `asymmetricMode`, `bufferStall`, `stallKeepLatest`, `flushReverse`, `wavePeriodMs/PeakMs/Shape`, `bimodalJitter`, `maxAddedDelayMs`, `dupPercent`, `upBandwidthKbps/downBandwidthKbps`, **4-bucket UDP X-Ray**, and live-window `DownUdpPps` + `TopUdpServer`.
* `go-engine/netstack.go` — Routes IPv4 UDP through `RawUdpRelay` first, `gVisor` fallback for TCP/IPv6/ICMP.
* `go-engine/main.go` — Unix control socket + 120ms live stats streamer + `debug.SetGCPercent(200)` & `Setpriority(-5)`.
* `go-engine/protect.go` — Android `VpnService.protect(fd)` and TUN `SCM_RIGHTS` handoff.
* `go-engine/impairment_test.go` — **22 Go unit tests** (including `TestClumpLockNeverShrinksBelow90Percent` and `TestRollingLossAndAutoGuardHysteresis`, all passing).

### B. Android App, 10s Forensic Recorder, Smart Auto-Send & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
*(Internal Kotlin package remains `com.fieldnetsim.app`, while Android `applicationId` is `com.gamenetqa.app` so it runs cleanly side-by-side with `FieldNet Sim`.)*
* `model/SimModels.kt` — `ImpairmentConfig` (with `autoGuardMaxLoss60s/ResumeLoss60s`), `EngineStats` (with `rollingLoss30s`, `rollingLoss60s`, `autoGuardCooling`, `downUdpPps`, `topUdpServer`).
* `model/QaSessionRecorder.kt` — **(Upgraded in `v1.3.2`)** Records per-preset stats, Packet-Size X-Ray, Preset Switch Timeline, **AND `10-second` Forensic Slices (`MAX_FORENSIC_ENTRIES = 120`, prints last `55`) + `WORKED`/`MELTED` markers** with `L30%/L60%`, `[COOL]`, `Up/Down pps`, `Drop/s`, `ISP/EU ping`, `temp °C`, and `server IP:port`.
* `overlay/FloatingOverlayManager.kt` — **(Upgraded in `v1.3.2`)**:
  * **Fixed `✓ Worked` / `✗ Melted 1ms` switch bug permanently:** Moved into a fixed non-scrolling top row (`markRow`) **outside** `ScrollView` + calls `scrollTo(0, 0)` on open!
  * **Live 60s Rolling-Loss Color Gauge on the Pill:** Always displays the **real preset name** (never hidden behind `DROP STALL`!) + `60s: XX% • ON/OFF/COOLING`, glowing GREEN (`<15%`) / YELLOW (`15–24%`) / RED (`>=25%`).
* `vpn/FieldNetVpnService.kt` — **(Upgraded in `v1.3.2`)**:
  * **Smart Match-End Auto-Send (VERIFIED WORKING IN COMMENT #12!):** Removed mid-match Tap-OFF spam; automatically uploads report ONCE after `45s+` of real gameplay (`Up >= 35/s`) followed by `25s` in lobby (`Up < 15/s`, `120s` cooldown) OR on `Stop Engine`.
  * Runs 12-second background probes outside VPN (`1.1.1.1:443` ISP RTT, `ec2.eu-central-1.amazonaws.com:443` EU RTT, battery temp `°C`).
* `ui/MainViewModel.kt` & `ui/DashboardTab.kt` — Live Traffic Monitor (now showing `Loss 30s`, `Loss 60s`, `Heat Zone`, `Auto-Guard`, `Down UDP`, `ISP/EU Ping`, `Phone Temp`, `Active Game Server`), QA Report Card, `Pull AI Profiles`, and In-App Updater.
* `app/src/test/.../SimModelsTest.kt` — Full Kotlin unit tests for `v1.3.2` (all passing).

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

### Permanent Rules for All Future `ai_profiles.json` Updates
1. Keep **Quick Dock IDs** intact (`smooth_desync_med` at slot #3, `fast_micro_hitch` at slot #4, `jiggle_clump` at slot #5).
2. Always keep **Download 100% clean** (`direction = "upload"`) and `udpOnly = true` (game is ~98% pure UDP at `58–63 Hz`).
3. **ZERO added ping (`latencyMs = 0, jitterMs = 0, wavePeakMs = 0, bufferStall = false`)** — every delay/wave/jitter experiment raised MS and helped Flagship melt Team B!
4. **Keep total upload loss strictly under `~36–37%`** (`40%+` in Pack v3/v9 eats Team B's own shots and causes reload loops on NA→EU).
5. **NEVER use 30s `0%`-drop cooling pauses (`AutoGuard`) or `Clean Baseline` fake presets** — shutting drops OFF for 30s leaves Team B naked and gets them melted in 1ms!
6. **ALWAYS rank presets clearly STRONGEST → MILDEST** in simple English whenever explaining or pushing a pack!
