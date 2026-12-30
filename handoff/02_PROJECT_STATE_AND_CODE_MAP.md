> UPDATE Dec 30 (163 reports): **LIVE NOW — `GameNet QA v1.3.12` (`versionCode: 18 (clean build, 0 DEX errors)`, permanent keystore `4994ce76...22788`) + `Pack v34` on `releases`!** Slot `#9` = `BiDir Drift 3-Phase Morph (6-10s)` (`M1-Renew` / `M2-DblTap 54ms` / `M3-Saw 280/28` + strict `32-55B` BiDir); Slot `#10` = `Bounded Renewal Chaos (68-132/155-275)` (`+0ms` Up, hard `<=150ms` clamp, zero notif flap, strict `32-55B` BiDir); `#1-#8` byte-identical to Pack v28. Includes 4 new privacy-safe sensors (`3s 100ms Fight Strip`, live `DnShp/DnSz`, `UpDrp Mov/Act + PhaseTag`, `50B EchoRtt + SrvReact`) + all 6 bug fixes. See Section 42 of `handoff/03`.

# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-28 | Live App Version: **`GameNet QA v1.3.11` (`versionCode: 16`, LIVE on `releases`, signed with permanent project keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`)** | Live Cloud Pack: **`Pack v31` (LIVE on `releases/ai_profiles.json` — Slot `#10` tested live in `#141`: `0W/3M` on `49–62/s` `Srv #3` at locked 60 FPS!)** | Telemetry: **`141` live reports on Issue `#1` through `2026-12-29T00:03:56Z` (`74` deduped marks: `23W / 51M`)** | Active Workflow: **Two-Chat Boss (Chat 1) + Independent Peer Challenger (Chat 2 — ACTIVE on Mission #1 in `handoff/CHAT2_TASK.md`, skill `gamenet-qa-chat2-challenger`)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building an unreleased mobile-first Third-Person Shooter (PUBG Mobile is a direct competitor; netcode works closely like **PUBG Mobile / Unreal Engine 4**; TDM Arena first, later heavy skins/cosmetics & maps, eventually PC). User is testing over Christmas break to solve this before devs return — **never tell the user to wait on studio devs or lecture about private rooms.** Multiple AIs work on different systems — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch custom game engine code.
* **Privacy Lock (`v1.3.7+` → `v1.3.11`):** `QaSessionRecorder` strips ALL real game server IPs & UDP ports from GitHub reports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size/timing counts only. *(Note for `v1.3.12`: also strip `TopUdpServer` / `TopUdpPort` from local `control.sock` JSON so even local IPC carries zero real IPs/ports!)*

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`, 4GB RAM, GFX tool smoothly locking 60 FPS, North America → EU servers at `~135–160ms` real ping)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.11`, build 16 — LIVE on `releases` @ `0fa3843`):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (LIVE on `releases/ai_profiles.json` — `Pack v31`):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`141` live reports through `2026-12-29T00:03:56Z`):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read all reports cleanly via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**

### Current Live `Pack v31` Lineup (`releases/ai_profiles.json` == `handoff/pack_v31_ai_profiles.json`)
*(Slots `#1–#9` are 100% byte-identical to Pack v28/v30; ONLY Slot `#10` changed in Pack v31.)*

| Slot | Preset ID | Name | Exact Key Config (`v1.3.11` Wire) | Live Track Record (`#1–#141`) |
|---:|---|---|---|---|
| `#1` | `classic_v14_4_exact` | `OLD WINNER: Pack v14 #4 Classic Morph` | `<=130B`, `morphStyle="classic"`, `+2ms` | Old winner *(note: lost `v1.3.4` double-drop glue holes in `v1.3.5`)* |
| `#2` | `classic_v15_6_locked` | `OLD WINNER: Pack v15 #6 Locked 1.22x` | `<=130B`, `morphStyle="pure0ms"` (`122%` scale), `+0ms` | Old winner *(note: `DoubleTapGapMs` not scaled by `122%`)* |
| `#3` | `classic_v8_7_exact` | `OLD WINNER: Exact Pack v8 #7 (75/165 ALL)` | `ALL UDP`, `blackout`, `75/165 ±30ms`, `+0ms` | **`3W / 1M`** (true 1-to-1 wire timing; worked at `60/s Up` & `35/s Down` in `#8`!) |
| `#4` | `smooth_desync_med` *(Quick Dock)* | `OLD WINNER: Pack v18 #7 Split Morph` | `<=130B`, `morphStyle="split_morph"`, `flushReverse`, `34ms` | Old winner *(note: M2 tail silently clamped `34→24ms` in `v1.3.8`; `0W/2M` recent)* |
| `#5` | `new_zero_loss_deep_165` | `0%-Loss Deep Stop-and-Sprint 165/135` | `<=255B`, `bufferStall`, `165/135 ±20ms`, `IN-ORDER` | **`0W / 2M`** (upload holding dead!) |
| `#6` | `new_deep_wall_130_ctrl` | `A/B Control: Deep Wall 155/145 <=130B` | `<=130B`, split-hold `85–130B`, `155/145 ±22ms` | **`0W / 2M`** (upload holding dead!) |
| `#7` | `jiggle_clump` *(Quick Dock)* | `Pure +0ms Deep Punch 105/165 <=255B` | `<=255B`, `blackout`, `105/165 ±22ms`, `+0ms` | **`0W / 1M`** (`256+B` leaked!) |
| `#8` | `fast_micro_hitch` *(Quick Dock)* | `Zero-Timer Deep Organic Chaos (30/76)` | `42–255B`, `loss=30%`, `burstCorr=76%`, `+0ms`, `blackout=false` | **`6W / 5M`** (**#1 all-time!** `6W/2M` slow `20–24Hz`, `0W/3M` fast `Srv #29`; `#139` manual toggling on `34/s` `Srv #1` yielded `0W/0M`) |
| `#9` | `strong_ooo_0loss` | `Snappy Wall 125/120 IN-ORDER <=255B` | `<=255B`, split-hold `85–255B`, `125/120 ±18ms` | **`0W / 2M`** (upload holding dead!) |
| `#10` | `all_traffic_195` | `Organic Chaos 30/78 ALL (+0ms, Zero 256+B Leak!)` | `ALL UDP` (`0..0`), `loss=30%`, `burstCorr=78%`, `+0ms`, `blackout=false` | **`0W / 3M`** (`#141` `209s` on ultra-fast `49–62/s` `Srv #3` at locked 60 FPS — `OutU p95` collapsed to `35ms`, `-1s 4/61d` naked clean gaps!) |

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.11+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build!
  * `verify_apk.sh` **strictly enforces** `SHA-256: 4994ce76...22788` and exits `1` on any mismatch.
  * `verify_pack.sh` **strictly enforces** Pack safety laws, Quick Dock IDs, `#1–#9` surgical lock, zero hype strings, zero IPs/tokens, and `field-net-sim` cleanliness before every cloud publish.
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` via a temporary git worktree on `origin/releases`.
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so`.

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`) & `v1.3.12` Fix Backlog

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.11`
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation. *(v1.3.12 fixes needed: check `SetRead/WriteBuffer` errors, count write errors, global atomic IPv4 fragment ID, and match `0x3fff` fragment mask in `impairment.go:213`!)*
* `go-engine/netstack.go` — gVisor fallback & `tunReadLoop`. *(v1.3.12 fix needed: stop synchronous `getOrCreateFlow → protectSocket` from stalling `tunReadLoop` on 60 Hz gameplay packets!)*
* `go-engine/main.go` — Control socket server (`250ms` stats tick).
* `go-engine/impairment.go` — Core packet shaper, controller & telemetry:
  * **Cloud-Only Shaping Weapons Today (`v1.3.11`):** Gilbert-Elliott (`lossPercent` + `burstCorrelation`), Timed Blackout (`blackout`, `pulseOnMs/OffMs/JitterMs`, `doubleTapOn2Ms/GapMs`, `layerPulseOnBase`), Multi-phase Morphs (`morphMode` — note `morphPhaseConfig` clears `AsymmetricMode=false`), Asymmetric Download (`downMinPacketBytes..downMaxPacketBytes`), Dup/Bandwidth/Latency/Wave.
  * **ALL Verified `v1.3.11` Bugs & New Engine Features Queued for Step 2 (`v1.3.12` APK Upgrade):**
    1. **NEW Engine Weapon #1 — "No-Drought Heavy-Tail Chaos" (`ALL UDP`, `+0ms`, `~30%` loss):** Independent bounded clean gap (`120–270ms`, ZERO `1–2s` dead droughts!) + heavy-tail hole mixture (`70%` light `30–65ms` keeping `OutU p95` LOW + `30%` deep surprise `220–380ms`, capped `<=400ms` so zero rubber-band freezes!).
    2. **NEW Engine Weapon #2 — Smart Between-Fight Clean Breath (`4–6s`) + Optional Multi-Style Auto-Switch:** Runs full power ~25–30s → waits for a calm respawn/walking lull (NEVER mid-gunfight!) → takes a `4–6s` `0%`-loss clean reset breath to drain Team A's smoother → snaps back full power or rotates distinct styles (aborts breath immediately on combat!).
    3. **Kill `NotificationManager` 2–4×/s Spam (`FieldNetVpnService.kt:498-502`):** Stop calling `updateNotification()` on `blackoutActive` pulse edges (only update on preset/enable changes!), batch `SimPrefs` disk writes (every 10s instead of 3× every 2s), and move `recordForensicMarker` off Main Thread.
    4. **Fix `tunReadLoop` Socket-Protect Stall + True `time.Now()` Scheduler Watchdog + `0x3fff` IPv4 Fragment Guard + `TUN MTU` safety.**
    5. **Fix Telemetry Lies:** Synchronize Go/Kotlin 10s snapshot window (eliminate `9.5s` vs `10.0s` wipe bug!), remove `<=600ms` silent hole truncation, raise `OutU` histogram cap above `250ms`, use monotonic `time.Since` under clean sync (exclude `isDup` from `OutU`/`packetsPassed`), strip `TopUdpServer`/`TopUdpPort` from local `control.sock` JSON, fix circular `inFight` classifier, reset `udpExactSizesWin`/`gapHistMs` on preset switch & `Clear`, add `131–255B` vs `>=256B` split, and isolate `QaSessionRecorder` stats across cloud packs!
    6. **Fix `FlushNowEpoch` heap epoch filtering & `morphPhaseConfig` `AsymmetricMode` clear + restore exact `DoubleTapGapMs` scaling.**
* `go-engine/impairment_test.go` & `go-engine/savedmove_sim_test.go` — Go `-race` tests including `TestSimulatePackV31Slot10Real60Pps` (`20/24/37/60Hz`, `17%` `256+B` gunfight recovery traffic, dummy port `40001`).

### B. Android App, Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — 1-tap In-App APK Auto-Updater + 1-tap Cloud `Pull AI Profiles`.
* `update/CloudReportUploader.kt` — Posts reports to Issue `#1` using local device PAT.
* `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, and `SimPresets.BUILT_IN` (**10-preset Pack v31**, Quick Dock IDs preserved: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
* `model/SimPrefs.kt` & `model/QaSessionRecorder.kt` — Persistence & Privacy-Locked forensic logging.
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Stream Deck overlay.
* `vpn/FieldNetVpnService.kt` — VPN lifecycle, Go binary launcher, protect IPC server, notification bar.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Kotlin unit tests enforcing 1-to-1 `handoff/pack_v31_ai_profiles.json == SimPresets.BUILT_IN`, `#1..#9` byte-equality with `pack_v28_ai_profiles.json`, and all permanent safety laws.

---

## 4. Complete `handoff/` Directory Index (`main` Branch)

1. `handoff/01_NEW_CHAT_LAUNCH_PROMPT.md` — **READ FIRST!** Up-to-date (`2026-12-28`) launch prompt, communication rules, newly caught bugs, `Pack v31` → `v1.3.12` game plan, and mechanical gates.
2. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` — **This file** (live `v1.3.11` + `Pack v31` state, all 10 live slots, `v1.3.12` fix backlog, verification commands).
3. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` — Full chronological record Pack v1 → v31, Comments `#1`–`#138` (**read Sections 33–35 first**).
4. `handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md` & `handoff/05_INDEPENDENT_NETCODE_REVIEW.md` — Earlier external review archive.
5. `handoff/CHAT2_TASK.md` & `handoff/CHAT2_RESULT.md` — **ACTIVE Two-Chat Bridge** (`Chat 2` Peer Challenger Mission #1 live in `CHAT2_TASK.md`; launch skill `gamenet-qa-chat2-challenger`).
6. `handoff/pack_v24_ai_profiles.json` … `handoff/pack_v31_ai_profiles.json` — Historical pack archives + **`pack_v31_ai_profiles.json` (LIVE on `releases`)**.
7. `verify_pack.sh` & `verify_apk.sh` — Permanent mechanical pre-release gates (zero verbal-only promises!).
8. `handoff/GEMINI_PACK_1_PROJECT_AND_CODE.txt` & `handoff/GEMINI_PACK_2_LIVE_REPORTS.txt` — **OUTDATED Dec 23 snapshots — DO NOT waste tokens reading!**

---

## 5. Verification, Cloud-Only Publish & Full APK Rebuild Commands

### Cloud-Only Profile Update (ZERO APK Rebuild — Standard for Preset Changes)
```bash
# 1. Automated safety, privacy, anti-hype, #1-#9 surgical lock & field-net-sim gate
bash verify_pack.sh handoff/pack_v31_ai_profiles.json handoff/pack_v28_ai_profiles.json
# 2. Verify Go engine sim with -race (use dummy UDP port 40001, NEVER a real port!)
cd go-engine && go test -v -race -run TestSimulatePackV31Slot10Real60Pps ./...
# 3. Verify Kotlin unit tests & 1-to-1 JSON/Kotlin parity
cd .. && ./gradlew testReleaseUnitTest --no-daemon
# 4. After Fresh-Eyes `flash` subagent PASS & main push, publish ONLY ai_profiles.json to releases:
git fetch origin releases:refs/remotes/origin/releases
rm -rf /tmp/gamenetqa_releases_wt
git worktree add /tmp/gamenetqa_releases_wt origin/releases
cp handoff/pack_vNN_ai_profiles.json /tmp/gamenetqa_releases_wt/ai_profiles.json
git -C /tmp/gamenetqa_releases_wt add ai_profiles.json
git -C /tmp/gamenetqa_releases_wt commit -m "Publish Pack vNN cloud AI profiles (Surgical #10 only, ZERO APK rebuild)"
git -C /tmp/gamenetqa_releases_wt push origin HEAD:releases
git worktree remove --force /tmp/gamenetqa_releases_wt
```

### Full APK Rebuild (ONLY When Go/Kotlin Engine Changes Are Approved by User — Step 2 `v1.3.12`)
```bash
cd go-engine && go test -v -race -skip "TestSimulatePackV(16|17|18|19|20|21|22|23|24|25|26|27)|TestSimulateRestoredClassic" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh && bash verify_pack.sh handoff/pack_vNN_ai_profiles.json
```

**Hard Technical & Quality Safety Rules (NEVER VIOLATE):**
1. **MANDATORY MECHANICAL + FRESH-EYES GATES BEFORE EVERY PUSH TO `releases`:** `verify_pack.sh` + Go `-race` (`20/24/37/60Hz`, dummy port `40001`) + `./gradlew testReleaseUnitTest` + Fresh-Eyes `flash` subagent audit (Part A parity/safety + Part B kill-check) + `verify_apk.sh` whenever APK changes.
2. **SURGICAL DISCIPLINE:** Change **ONE slot at a time** (default `#10`) unless the user explicitly asks for more, keeping `#8 Zero-Timer Organic 30/76` and all 4 old winners (`#1–#4`) untouched for clean comparison.
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, NEVER ask for or touch game engine code, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **CONTINUOUSLY update `handoff/01`, `02`, and `03`** at every milestone!
