# GameNet QA — Project State & Complete Code Map

> **Updated:** `2026-12-31` | **Live App Version:** **`GameNet QA v1.3.12` (`versionCode: 18`, clean rebuild, `0 DEX errors`, LIVE on `releases`, signed with permanent project keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`)** | **Live Cloud Pack:** **`Pack v36` (`Zero-300ms-Gap Tight-BiDir` — LIVE on `releases/ai_profiles.json`; ZERO APK rebuild!)** | **Telemetry:** **`175` live reports on Issue `#1` (`139` deduped marks: `39W / 100M`; `17` live `v1.3.12` marks: `3W / 14M`, `maxCln <= 200ms` `3W/3M` vs `>= 300ms` `0W/11M`)** | **Active Workflow:** Two-Chat Boss (Chat 1) + Independent Peer Challenger (Chat 2 — paused until Path B `v1.3.13` approval)

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building an unreleased mobile-first Third-Person Shooter (PUBG Mobile is a direct competitor; netcode works closely like **PUBG Mobile / Unreal Engine 4**; TDM Arena first, later heavy skins/cosmetics & maps, eventually PC). Never tell the user to wait on studio devs or lecture about private rooms — live instant-respawn TDM is intentionally the proving ground. Multiple AIs work on different systems — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch custom game engine code.
* **Privacy Lock (`v1.3.12`):** BOTH Go (`go-engine/main.go`) AND Kotlin (`QaSessionRecorder`) anonymize real game server IPs & UDP ports into anonymous session tags **`Srv #1`, `Srv #2`, `Srv #3`...** — zero real IPs or ports ever leave Go or reach GitHub Issue `#1`.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`, 4GB RAM, GFX tool smoothly locking 60 FPS, North America → EU servers at `~135–160ms` real ping)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.12`, Build 18 — LIVE on `releases`):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest:**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (LIVE on `releases/ai_profiles.json` — `Pack v36`):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`175` live reports through `2026-12-30T04:44:34Z`):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read all reports cleanly via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**

### Current Live `Pack v36` Lineup (`releases/ai_profiles.json` == `handoff/pack_v36_ai_profiles.json` == `SimPresets.BUILT_IN`)
*(Slots `#1–#4` & `#8` are 100% byte-identical to `Pack v28`; `#7` is kept intact as the Pack v35 benchmark; `#5, #6, #9, #10` are brand-new Zero-300ms-Gap + strict `32–55B` BiDir slots!)*

| Slot | Preset ID | Short Tag | Exact Key Config (`v1.3.12` Wire) | Wire Tape-Measure (`pack_v36_wire_test.go`) & Role |
|---:|---|---|---|---|
| `#1` | `classic_v14_4_exact` | `#1 v14 #4 ★` | `<=130B`, `morphStyle="classic"`, `+2ms`, Up only | Locked old winner (byte-identical to v28) |
| `#2` | `classic_v15_6_locked` | `#2 v15 1.22x` | `<=130B`, `morphStyle="pure0ms"` (`122%`), `+0ms`, Up only | Locked old winner (byte-identical to v28) |
| `#3` | `classic_v8_7_exact` | `#3 v8 #7 ★` | `ALL UDP`, `blackout`, `75/165 ±30ms`, `+0ms`, Up only | Locked old winner (`4W/1M` historically — strongest raw feel, no BiDir) |
| `#4` | `smooth_desync_med` *(Quick Dock)* | `#4 v18 #7 ★` | `<=130B`, `morphStyle="split_morph"`, `flushReverse`, `34ms`, Up only | Locked old winner (byte-identical to v28) |
| `#5` | `new_zero_loss_deep_165` | `#5 Deep132★` | `ALL UDP`, `renewalChaos` `84–132 / 195–245ms`, `+0ms` Up + strict `32–55B` BiDir | **4TH:** `UpLoss=34.0%`, `+0.0ms`, `MaxGap=157ms`, `maxCln=200ms`, `Dn260B/56B=100% clean` |
| `#6` | `new_deep_wall_130_ctrl` | `#6 TightLayer` | `ALL UDP`, `blackout` `66/165 ±22ms` + `5%` scatter (`layerPulseOnBase`), `+0ms` Up + strict `32–55B` BiDir | **3RD:** `UpLoss=33.2%`, `+0.1ms`, `MaxGap=122ms`, `maxCln=200ms`, `Dn260B/56B=100% clean` |
| `#7` | `jiggle_clump` *(Quick Dock)* | `#7 BiDir-Drift` | `ALL UDP`, `morphMode="bidir_drift"` (`6–10s`: `M1-Renew` / `M2-DblTap` / `M3-Saw`) + strict `32–55B` BiDir | **BENCHMARK:** Pack v35 best (`2W/3M`, `4m 13s` on fast `Srv #13`) kept intact for A/B comparison |
| `#8` | `fast_micro_hitch` *(Quick Dock)* | `#8 Org76%` | `42–255B`, `loss=30%`, `burstCorr=76%`, `+0ms`, Up only | Locked old winner (`6W/2M` slow, `0W/6M` fast — byte-identical to v28) |
| `#9` | `strong_ooo_0loss` | `#9 v8+BiDir★` | `ALL UDP`, exact old `Pack v8 #7` (`75/165 ±30ms`), `+0ms` Up + strict `32–55B` BiDir | **2ND:** `UpLoss=31.9%`, `+0.0ms`, `MaxGap=123ms`, **`maxCln=100ms`**, `Dn260B/56B=100% clean` |
| `#10` | `all_traffic_195` *(Default)* | `#10 TightRen★` | `ALL UDP`, `renewalChaos` `54–102 / 134–184ms`, `+0ms` Up + strict `32–55B` BiDir | **STRONGEST:** `UpLoss=34.9%`, `+0.0ms`, `MaxGap=124ms`, **`maxCln=100ms`**, `Dn260B/56B=100% clean` |

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.11+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build!
  * `verify_apk.sh` **strictly enforces** fresh `libnetengine.so`, `SHA-256: 4994ce76...22788`, `aapt2` version match, and `dexdump` zero broken method refs (`0 NoSuchMethodError`).
  * `verify_pack.sh` **strictly enforces** Pack safety laws (`serverAdaptive`, `combatSurgeMode`, `splitFirstFast`, `bufferStall`, `flushReverse >130B`, strict `32–55B` Download BiDir, `renewalBurstMaxMs <= 150ms`), Quick Dock IDs, `#1–#4 & #8` verbatim lock vs `pack_v28`, zero hype strings, zero IPs/tokens, and `field-net-sim` cleanliness before every cloud publish.
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` via a temporary git worktree on `origin/releases`.
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so`.

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`) & Path B (`v1.3.13`) Backlog

### A. Go Packet-Shaping Engine (`go-engine/`) — Live in `v1.3.12` Build 18
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — Non-blocking Fast-Path Raw IPv4 UDP NAT Relay (`129µs` flow dial), global atomic IPv4 fragment ID, `0x3fff` fragment mask.
* `go-engine/netstack.go` — gVisor fallback & `tunReadLoop`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick, Go-side server IP anonymization `#1`, `#2`, ...).
* `go-engine/impairment.go` — Core packet shaper, controller & `v1.3.12` telemetry:
  * **Live Cloud-Configurable Weapons (`v1.3.12`):** Bounded Millisecond Renewal Chaos (`renewalChaos`, `renewalBurstMin/MaxMs <= 150ms`, `renewalCleanMin/MaxMs`), Fixed 3-Phase Morph preserving `AsymmetricMode` (`morphMode`, `morphStyle="bidir_drift"`), Timed Blackout (`blackout`, `pulseOnMs/OffMs/JitterMs`, `doubleTapOn2Ms/GapMs`, `layerPulseOnBase`), Gilbert-Elliott (`lossPercent` + `burstCorrelation`), Strict `32–55B` Asymmetric Download (`asymmetricMode`, `downMin/MaxPacketBytes`), Sawtooth (`sawtoothPeriodMs/MaxMs`).
  * **Live `v1.3.12` Sensors & Known Bugs (`impairment.go:660-696`):**
    * `FightStrip3s` + `FightStripMaxCleanMs` (`3s Strip(100ms)`): **VERIFIED GOLD** (proved `0W/11M` at `maxCln >= 300ms`).
    * `DnShp / OutD / DnSz` + `UpDrp Mov/Act + ActivePhase`: **VERIFIED WORKING**.
    * `SrvReactDeltaPct` (`React Srv`): **BUGGY** (`lastHoleEmitNs` overwrites at `350ms` in a `370ms` window + `10s` rollover division by `0.25s` -> noisy artifacts; DO NOT use for auto-adjust!).
    * `EchoRttMs`: **BUGGY** (filters `len(pkt) == 50`, whereas real echo packets are `45B`/`46B`).
  * **Path B (`v1.3.13` APK) Engine Upgrade Candidates (ONLY after Pack v36 results & user approval!):**
    1. **Auto-Quiet / Respawn Shrink:** Detect quiet/respawn (`<60B` ~88%, zero `>=85B` packets for ~1s) and drop loss to `~5–8%` so the game's smoother shrinks between fights (zero manual tapping, never 0% naked).
    2. **Instant `<20ms` 1-Packet Snap Into Tight-Gap Full Power:** Pass combat packet #1 clean (`+0ms`) and immediately snap into tight-gap `maxCln <= 184ms` full power held `4–5s`, keeping rolling `L60` low (`~18–22%`).
    3. **Fix Sensor #4 Bugs:** Track real `45B`/`46B` echo packets and fix `React Srv` window overwrite/rollover math.
* `go-engine/pack_v36_wire_test.go` — Go `-race` wire tape-measure directly reading `handoff/pack_v36_ai_profiles.json` and asserting `UpLoss <= 37.5%`, `MaxGap <= 235ms`, `maxCln <= 200ms` (on `#10/#9/#6`), `+0ms` Up delay, `Dn260B=100% clean`, `Dn56B=100% clean`, and active `48B` tiny-ACK shaping.
* `go-engine/impairment_test.go`, `go-engine/savedmove_sim_test.go`, `go-engine/pack_v34_wire_test.go`, `go-engine/pack_v35_wire_test.go` — Core unit & historical wire tests.

### B. Android App, Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — 1-tap In-App APK Auto-Updater + 1-tap Cloud `Pull AI Profiles`.
* `update/CloudReportUploader.kt` — Posts reports to Issue `#1` using local device PAT.
* `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, and `SimPresets.BUILT_IN` (**10-preset Pack v36**, Quick Dock IDs preserved: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
* `model/SimPrefs.kt` & `model/QaSessionRecorder.kt` — Debounced (`15s`) persistence, pack-scoped `(packName, presetId)` telemetry, off-UI-thread mark capture, privacy-locked report formatting.
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Stream Deck overlay.
* `vpn/FieldNetVpnService.kt` — VPN lifecycle, Go binary launcher, protect IPC server, notification bar (no `blackoutActive` flapping).
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Kotlin unit tests (`13/13 PASS`) enforcing 1-to-1 `handoff/pack_v36_ai_profiles.json == SimPresets.BUILT_IN`, `#1–#4 & #8` verbatim lock vs `pack_v28_ai_profiles.json`, and all permanent safety laws.

---

## 4. Complete `handoff/` Directory Index (`main` Branch)

1. `handoff/01_NEW_CHAT_LAUNCH_PROMPT.md` — **READ FIRST!** Complete up-to-date (`2026-12-31`) studio story, QA objective, rules, evidence map through `#175`, live `v1.3.12` Build 18 + `Pack v36` lineup, Path B backlog, and Two-Chat operating guide.
2. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` — **This file** (live `v1.3.12` Build 18 + `Pack v36` state, all 10 live slots, code map, Path B backlog, verification & publish commands).
3. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` — Full chronological record Pack v1 → v36, Comments `#1`–`#175` (**new chats: read Sections 42–46 only!**).
4. `handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md` & `handoff/05_INDEPENDENT_NETCODE_REVIEW.md` — Earlier external review archive.
5. `handoff/CHAT2_TASK.md` & `handoff/CHAT2_RESULT.md` — Two-Chat Bridge (currently holding completed `v1.3.12` Mission #3 receipts; Chat 1 writes fresh `CHAT2_TASK.md` when user approves Path B `v1.3.13`).
6. `handoff/pack_v24_ai_profiles.json` … `handoff/pack_v36_ai_profiles.json` — Historical pack archives + **`pack_v36_ai_profiles.json` (LIVE on `releases`)**.
7. `verify_pack.sh` & `verify_apk.sh` — Permanent mechanical pre-release gates.
8. `handoff/GEMINI_PACK_1_PROJECT_AND_CODE.txt` & `handoff/GEMINI_PACK_2_LIVE_REPORTS.txt` — **OUTDATED Dec 23 snapshots — DO NOT waste tokens reading!**

---

## 5. Verification, Cloud-Only Publish & Full APK Rebuild Commands

### Cloud-Only Profile Update (ZERO APK Rebuild — Standard for Preset Changes)
```bash
# 1. Automated safety, privacy, anti-hype, Quick Dock, #1-#4 & #8 lock & field-net-sim gate
bash verify_pack.sh handoff/pack_v36_ai_profiles.json handoff/pack_v28_ai_profiles.json
# 2. Verify Go engine core + Pack wire tape-measure with -race (dummy UDP port 40001, NEVER a real port!)
cd go-engine && go vet ./... && go test -v -race -count=1 -run TestWireTapeMeasurePackV36 ./...
go test -race -count=1 -skip "TestSimulatePackV(16|17|18|19|20|21|22|23|24|25|26|27)|TestSimulateRestoredClassic" ./...
# 3. Verify Kotlin unit tests & 1-to-1 JSON/Kotlin parity
cd .. && ./gradlew testReleaseUnitTest --no-daemon
# 4. After Fresh-Eyes `flash` subagent PASS & main push, publish ONLY ai_profiles.json to releases:
git fetch origin releases:refs/remotes/origin/releases
rm -rf /tmp/gamenetqa_releases_wt
git worktree add /tmp/gamenetqa_releases_wt origin/releases
cp handoff/pack_vNN_ai_profiles.json /tmp/gamenetqa_releases_wt/ai_profiles.json
git -C /tmp/gamenetqa_releases_wt add ai_profiles.json
git -C /tmp/gamenetqa_releases_wt commit -m "Publish Pack vNN cloud AI profiles (ZERO APK rebuild)"
git -C /tmp/gamenetqa_releases_wt push origin HEAD:releases
git worktree remove --force /tmp/gamenetqa_releases_wt
```

### Full APK Rebuild (ONLY When Go/Kotlin Engine Changes Are Approved by User — Path B `v1.3.13`)
```bash
cd go-engine && go vet ./... && go test -race -count=1 -skip "TestSimulatePackV(16|17|18|19|20|21|22|23|24|25|26|27)|TestSimulateRestoredClassic" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew clean testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh && bash verify_pack.sh handoff/pack_vNN_ai_profiles.json handoff/pack_v28_ai_profiles.json
```
