# GameNet QA — Project State & Complete Code Map

> **Updated:** `2026-12-31` | **Live App Version:** **`GameNet QA v1.3.13` (`versionCode: 19`, FULL CLEAN rebuild, `0 DEX errors`, LIVE on `releases` commit `e46cb71`, permanent keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`)** | **Live Pack:** **`Pack v41` (`v1.3.13 Engine Reset — Fight-Burst, 0%-Loss Velocity Whip & Manual Deep-Snap`, LIVE on `releases/ai_profiles.json` commit `e46cb71`)** | **Telemetry:** **`202` live reports on Issue `#1`**

---

## 1. Studio Context & Privacy Lock

* **Repo:** `https://github.com/cgfxxxnjft/game-net-qa` (PUBLIC repo — `applicationId = "com.gamenetqa.app"`). Never commit or print any secret, GitHub PAT, real game server IP/port, or `.jks` keystore!
* **Studio & Roadmap:** Unreleased mobile-first Third-Person Shooter (UE4 / PUBG-style instant-respawn TDM; later heavy cosmetics & PC). `GameNet QA` is our authorized internal Android `VpnService` + Go UDP packet-shaping QA harness on Team B's **Samsung Galaxy A15 (`SM-A156U`, 4GB RAM, GFX tool locking ~60 FPS, North America → EU `~135–160ms` RTT)**. Never ask for or edit the studio's game engine code.
* **Privacy Lock (`v1.3.12+`):** Both Go (`go-engine/main.go`) and Kotlin (`QaSessionRecorder`) anonymize all game server IPs/ports into `Srv #1`, `Srv #2`, ...

---

## 2. Live Downloads, Telemetry & Cloud Sync URLs (`releases` Branch)

* **Live APK (`v1.3.13` Build 19):** `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/e46cb7186696dbb12ea900783106f633b5d9c58c/GameNetQA-arm64.apk`
* **Auto-Updater Manifest:** `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets (`Pack v41` LIVE):** `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Live Phone Telemetry (`202` reports on GitHub Issue `#1`):**
  `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`

### Current Live `Pack v41` Lineup (`releases/ai_profiles.json` == `handoff/pack_v41_ai_profiles.json` == `SimPresets.BUILT_IN`)
*(Slots `#1–#4` & `#8` are 100% byte-identical to `Pack v28`; `#5, #6, #7, #9, #10` introduce 5 brand-new `v1.3.13` Go Engine weapons — all protecting `>130B` gunfire/reloads at `+0ms` with `0%` Download stutter!)*

| Slot | Preset ID | Short Tag | Exact Key Config (`v1.3.12` Wire) | Role & A/B Comparison |
|---:|---|---|---|---|
| `#1` | `classic_v14_4_exact` | `#1 v14 #4 ★` | `<=130B`, `morphStyle="classic"`, `+2ms`, Up only | Locked historical baseline (byte-identical to v28) |
| `#2` | `classic_v15_6_locked` | `#2 v15 1.22x` | `<=130B`, `morphStyle="pure0ms"` (`122%`), `+0ms`, Up only | Locked historical baseline (byte-identical to v28) |
| `#3` | `classic_v8_7_exact` | `#3 v8 #7 ★` | `ALL UDP`, `blackout`, `75/165 ±30ms`, `+0ms`, Up only | Locked historical baseline (`4W/1M` early; weak in `#180` vs BiDir) |
| `#4` | `smooth_desync_med` *(Quick Dock)* | `#4 v18 #7 ★` | `<=130B`, `morphStyle="split_morph"`, `flushReverse`, `34ms`, Up only | Locked historical baseline (byte-identical to v28) |
| `#5` | `new_zero_loss_deep_165` | `#5 v37 #9★` | `ALL UDP`, `blackout 82/162 ±26ms`, `+0ms` Up + **`38% / 68%` (`0ms` jit) `32–55B` BiDir** | **5TH (Pack v37 `#9` Floor):** Exact `4m 55s` `2W/0M` `Srv #63` benchmark kept 1 tap away |
| `#6` | `new_deep_wall_130_ctrl` | `#6 v8+55%0B★` | `ALL UDP`, `blackout 82/162 ±26ms`, `+0ms` Up + **`55% / 0%` burst (`0ms` jit) `32–55B` BiDir** | **4TH (High-ACK No-Burst A/B):** High `DnShp` without consecutive Download burst chains vs `#10` |
| `#7` | `jiggle_clump` *(Quick Dock)* | `#7 Deep94+62★` | `<=130B`, `blackout 94/180 ±20ms`, `+0ms` Up + **`62% / 68%` (`0ms` jit) `32–55B` BiDir** | **3RD (Slow-Server Shot-Safe):** Deeper `74–114ms` ON clears 2–3 ticks on `41ms` servers, `0%` bullet drop |
| `#8` | `fast_micro_hitch` *(Quick Dock)* | `#8 Org76%` | `42–255B`, `loss=30%`, `burstCorr=76%`, `+0ms`, Up only | Locked historical baseline (`6W/2M` slow, `0W/9M` fast) |
| `#9` | `strong_ooo_0loss` | `#9 Safe+62%★` | `<=130B`, `blackout 88/162 ±24ms`, `+0ms` Up + **`62% / 68%` (`0ms` jit) `32–55B` BiDir** | **2ND (Shot-Safe + High-ACK):** `0%` `>130B` bullet drops + strong `62%/68%` `32–55B` BiDir |
| `#10` | `all_traffic_195` *(Default)* | `#10 v8+62%★` | `ALL UDP`, `blackout 82/162 ±26ms`, `+0ms` Up + **`62% / 68%` (`0ms` jit) `32–55B` BiDir** | **STRONGEST (ALL-UDP + High-ACK):** Restores Pack v37 `#9` punch + lifts `DnShp` into `>3/s` zone on all servers |

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Live in `v1.3.12` Build 18
Cross-compiled static ELF binary lives at `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/impairment.go` — Core UDP packet shaper, controller, preset modes, and `v1.3.12` sensors.
  * **Known `v1.3.12` Sensor Bugs (`impairment.go:660-696`):** `SrvReactDeltaPct` (`React Srv`) overwrites `lastHoleEmitNs` at `350ms` inside a `370ms` window + 10s rollover artifacts; `EchoRttMs` looks for `50B` (do NOT naively swap to `45B` — `45B` is `45–55%` of all Upload traffic every ~35ms!).
  * **Known `impairment.go` Traps:** `BimodalJitter` is global across Up/Down (`1273–1287`) and its non-spike `+0..4ms` kicks packets off the `+0ms` fast-lane (`1316`); never combine `renewalChaos: true` + `blackout: true`; keep `doubleTapGapMs >= 56–60ms`.
* `go-engine/raw_udp.go` — Non-blocking Fast-Path Raw IPv4 UDP NAT Relay (`129µs` flow dial), global atomic IPv4 fragment ID, `0x3fff` fragment mask.
* `go-engine/netstack.go` & `go-engine/main.go` — gVisor fallback, `tunReadLoop`, control socket (`250ms` tick, Go-side IP anonymization).
* `go-engine/pack_v40_wire_test.go` — `-race` wire tape-measure reading `handoff/pack_v40_ai_profiles.json` directly and asserting `Dn260B/56B=100% clean`, `Dn48B del=0`, strong `32–55B` Download drops across all 5 active slots, `UpAct160B=100% clean` on `#7/#9`, `TotLoss <= 37.5%`, `MaxGap <= 235ms`, `maxCln <= 200ms`, and `+0ms` Upload delay.

### B. Android App (`app/src/main/java/com/fieldnetsim/app/`)
* `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, `SimPresets.BUILT_IN` (Pack v40, 1-to-1 with `handoff/pack_v40_ai_profiles.json`).
* `model/SimPrefs.kt` & `model/QaSessionRecorder.kt` — `15s` debounced persistence, pack-scoped telemetry, off-UI-thread mark capture, IP redaction.
* `vpn/FieldNetVpnService.kt` — `VpnService` lifecycle, Go engine process runner, socket protect IPC.
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Quick Dock (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
* `update/AppUpdater.kt` & `update/CloudReportUploader.kt` — 1-tap APK/profile sync & Issue `#1` uploader.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Unit tests enforcing 1-to-1 `pack_v40_ai_profiles.json == SimPresets.BUILT_IN`, `#1–#4 & #8` verbatim lock vs `pack_v28`, and privacy/safety laws.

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
