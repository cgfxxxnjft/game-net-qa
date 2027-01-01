# GameNet QA — Project State & Complete Code Map

> **Updated:** `2026-12-31` | **Live App Version:** **`GameNet QA v1.3.12` (`versionCode: 18`, clean rebuild, `0 DEX errors`, LIVE on `releases`, permanent keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`)** | **Live Cloud Pack:** **`Pack v39` (`Sub-140ms Anti-Freeze — Tight-Ceiling BiDir`, LIVE on `releases/ai_profiles.json` commit `6dd3d07`; ZERO APK rebuild!)** | **Telemetry:** **`195` live reports on Issue `#1`**

---

## 1. Studio Context & Privacy Lock

* **Repo:** `https://github.com/cgfxxxnjft/game-net-qa` (PUBLIC repo — `applicationId = "com.gamenetqa.app"`). Never commit or print any secret, GitHub PAT, real game server IP/port, or `.jks` keystore!
* **Studio & Roadmap:** Unreleased mobile-first Third-Person Shooter (UE4 / PUBG-style instant-respawn TDM; later heavy cosmetics & PC). `GameNet QA` is our authorized internal Android `VpnService` + Go UDP packet-shaping QA harness on Team B's **Samsung Galaxy A15 (`SM-A156U`, 4GB RAM, GFX tool locking ~60 FPS, North America → EU `~135–160ms` RTT)**. Never ask for or edit the studio's game engine code.
* **Privacy Lock (`v1.3.12`):** Both Go (`go-engine/main.go`) and Kotlin (`QaSessionRecorder`) anonymize all game server IPs/ports into `Srv #1`, `Srv #2`, ...

---

## 2. Live Downloads, Telemetry & Cloud Sync URLs (`releases` Branch)

* **Live APK (`v1.3.12` Build 18):** `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **Auto-Updater Manifest:** `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets (`Pack v39` LIVE):** `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Live Phone Telemetry (`195` reports on GitHub Issue `#1`):**
  `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`

### Current Live `Pack v39` Lineup (`releases/ai_profiles.json` == `handoff/pack_v39_ai_profiles.json` == `SimPresets.BUILT_IN`)
*(Slots `#1–#4` & `#8` are 100% byte-identical to `Pack v28`; `#5, #6, #7, #9, #10` enforce tight Sub-140ms anti-freeze ON ceilings (`56–70ms ±10–12ms`) with clean `16%` vs `0%` Download A/B controls!)*

| Slot | Preset ID | Short Tag | Exact Key Config (`v1.3.12` Wire) | Role & A/B Comparison |
|---:|---|---|---|---|
| `#1` | `classic_v14_4_exact` | `#1 v14 #4 ★` | `<=130B`, `morphStyle="classic"`, `+2ms`, Up only | Locked historical baseline (byte-identical to v28) |
| `#2` | `classic_v15_6_locked` | `#2 v15 1.22x` | `<=130B`, `morphStyle="pure0ms"` (`122%`), `+0ms`, Up only | Locked historical baseline (byte-identical to v28) |
| `#3` | `classic_v8_7_exact` | `#3 v8 #7 ★` | `ALL UDP`, `blackout`, `75/165 ±30ms`, `+0ms`, Up only | Locked historical baseline (`4W/1M` early; weak in `#180` vs BiDir) |
| `#4` | `smooth_desync_med` *(Quick Dock)* | `#4 v18 #7 ★` | `<=130B`, `morphStyle="split_morph"`, `flushReverse`, `34ms`, Up only | Locked historical baseline (byte-identical to v28) |
| `#5` | `new_zero_loss_deep_165` | `#5 Sub140-Saf0★` | `<=130B`, `blackout 70/130 ±12ms`, `+0ms` Up, **`0%` Download** | **5TH (0%-Dn Shot-Safe Control):** Clean A/B vs `#9` (`16%` BiDir); `0%` bullet drop + `0%` Dn touch |
| `#6` | `new_deep_wall_130_ctrl` | `#6 Sub140-ALL0★` | `ALL UDP`, `blackout 66/132 ±12ms`, `+0ms` Up, **`0%` Download** | **4TH (0%-Dn ALL-UDP Control):** Clean A/B vs `#10` (`16%` BiDir); isolates if Download drops cause 1ms clumps |
| `#7` | `jiggle_clump` *(Quick Dock)* | `#7 Sub140-Dbl★` | `<=130B`, Double-Tap `56/60/60/154 ±10ms`, `+0ms` Up + **Light `16%` (`0%` burst, `0ms` jit) `32–55B` BiDir** | **3RD (Sub-140ms Double-Tap):** Rapid 1-2 micro-snaps (`MaxAllGap=88ms`), `0%` `>130B` drop, `maxCln <= 100–200ms` |
| `#8` | `fast_micro_hitch` *(Quick Dock)* | `#8 Org76%` | `42–255B`, `loss=30%`, `burstCorr=76%`, `+0ms`, Up only | Locked historical baseline (`6W/2M` slow, `0W/9M` fast) |
| `#9` | `strong_ooo_0loss` | `#9 Sub140-Safe★` | `<=130B`, `blackout 70/130 ±12ms`, `+0ms` Up + **Light `16%` (`0%` burst, `0ms` jit) `32–55B` BiDir** | **2ND (Sub-140ms Shot-Safe):** `ON 58–82ms` kills `150–208ms` freezes while keeping `0%` `>130B` bullet drops |
| `#10` | `all_traffic_195` *(Default)* | `#10 Sub140-ALL★` | `ALL UDP`, `blackout 66/132 ±12ms`, `+0ms` Up + **Light `16%` (`0%` burst, `0ms` jit) `32–55B` BiDir** | **STRONGEST (Sub-140ms ALL-UDP):** `ON 54–78ms / OFF 120–144ms` (`~33%` loss, `MaxAllGap=92–105ms`, `maxCln<=100–200ms`) |

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Live in `v1.3.12` Build 18
Cross-compiled static ELF binary lives at `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/impairment.go` — Core UDP packet shaper, controller, preset modes, and `v1.3.12` sensors.
  * **Known `v1.3.12` Sensor Bugs (`impairment.go:660-696`):** `SrvReactDeltaPct` (`React Srv`) overwrites `lastHoleEmitNs` at `350ms` inside a `370ms` window + 10s rollover artifacts; `EchoRttMs` looks for `50B` (note: do NOT naively swap to `45B`, since `45B` is `45–55%` of all Upload traffic every ~35ms!).
  * **Known `impairment.go` Traps:** `BimodalJitter` is global across Up/Down (`1273–1287`) and its non-spike `+0..4ms` kicks packets off the `+0ms` fast-lane (`1316`); never combine `renewalChaos: true` + `blackout: true`; keep `doubleTapGapMs >= 56–60ms`; wall-clock timers do NOT check `lastUdpOutNs` (reason `v1.3.13` `HardMaxHoleMs` is planned if cloud still leaks on frame hitches!).
* `go-engine/raw_udp.go` — Non-blocking Fast-Path Raw IPv4 UDP NAT Relay (`129µs` flow dial), global atomic IPv4 fragment ID, `0x3fff` fragment mask.
* `go-engine/netstack.go` & `go-engine/main.go` — gVisor fallback, `tunReadLoop`, control socket (`250ms` tick, Go-side IP anonymization).
* `go-engine/pack_v39_wire_test.go` — `-race` wire tape-measure reading `handoff/pack_v39_ai_profiles.json` directly and asserting `Dn260B/56B=100% clean`, `Dn48B del=0`, light `16%` Download loss on `#7/#9/#10`, `0%` Download on `#5/#6`, `UpAct160B=100% clean` on `#5/#7/#9`, `TotLoss <= 37.5%`, **`MaxAllGap < 135ms` (`88–106ms` observed!)**, `maxCln <= 200ms`, and `+0ms` Upload delay.

### B. Android App (`app/src/main/java/com/fieldnetsim/app/`)
* `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, `SimPresets.BUILT_IN` (Pack v39, 1-to-1 with `handoff/pack_v39_ai_profiles.json`).
* `model/SimPrefs.kt` & `model/QaSessionRecorder.kt` — `15s` debounced persistence, pack-scoped telemetry, off-UI-thread mark capture, IP redaction.
* `vpn/FieldNetVpnService.kt` — `VpnService` lifecycle, Go engine process runner, socket protect IPC.
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Quick Dock (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
* `update/AppUpdater.kt` & `update/CloudReportUploader.kt` — 1-tap APK/profile sync & Issue `#1` uploader.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Unit tests enforcing 1-to-1 `pack_v39_ai_profiles.json == SimPresets.BUILT_IN`, `#1–#4 & #8` verbatim lock vs `pack_v28`, and privacy/safety laws.

---

## 4. Verification, Cloud-Only Publish & Full APK Rebuild Commands

### Cloud-Only Profile Update (ZERO APK Rebuild)
```bash
bash verify_pack.sh handoff/pack_vNN_ai_profiles.json handoff/pack_v28_ai_profiles.json
(cd go-engine && go vet ./... && go test -v -race -count=1 -run TestWireTapeMeasurePackVNN ./...)
./gradlew testReleaseUnitTest --no-daemon

# Publish ONLY ai_profiles.json to releases branch via temporary worktree:
git fetch origin releases:refs/remotes/origin/releases
rm -rf /tmp/gamenetqa_releases_wt
git worktree add /tmp/gamenetqa_releases_wt origin/releases
cp handoff/pack_vNN_ai_profiles.json /tmp/gamenetqa_releases_wt/ai_profiles.json
git -C /tmp/gamenetqa_releases_wt add ai_profiles.json
git -C /tmp/gamenetqa_releases_wt commit -m "Publish Pack vNN cloud AI profiles (ZERO APK rebuild)"
git -C /tmp/gamenetqa_releases_wt push origin HEAD:releases
git worktree remove --force /tmp/gamenetqa_releases_wt
```

### Full APK Rebuild (ONLY When Go/Kotlin Engine Changes Are Approved by User — `v1.3.13`)
```bash
(cd go-engine && go vet ./... && go test -race -count=1 -run "TestV1312|TestWireTapeMeasurePackV38" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .)
./gradlew clean testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh && bash verify_pack.sh handoff/pack_vNN_ai_profiles.json handoff/pack_v28_ai_profiles.json
```
*(Keystore `/home/antigravity/upload/gamenetqa-release-jks.b64.txt`, permanent SHA-256 `4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`, auto-decoded by `app/build.gradle.kts`.)*
