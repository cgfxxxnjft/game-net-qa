# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-23 | Live App Version: **`GameNet QA v1.3.7` (`versionCode: 12`, LIVE on `releases`)** | Live Cloud Pack: **Pack v18 (Split-Size Shield + Split-Tick Reverse-Flush + Fixed Pure-0ms Heavy Morph + Privacy `Srv #1/#2` Lock!)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building a mobile-first shooter (starting with TDM Arena, later adding skins/cosmetics & more maps, and eventually expanding to PC). Multiple AIs work on different parts — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch game engine code.
* **Privacy Lock (`v1.3.7+`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`** and blind byte-size counts only (`<42B / 42-51B / 52-59B / 60-84B / 85-130B / >130B`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.7`, build 12 — LIVE on `releases`!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v18 — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`65` live reports uploaded — including first live `v1.3.7` Pack v18 reports `#64` & `#65`!):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.7+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`**).
  * **Saved privately in this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build! So EVERY future chat & future APK (`v1.3.8+`, `v1.4+`) automatically signs with the EXACT same key → **1-tap In-App Auto-Update with ZERO uninstall forever!**
  * Always confirm `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788` via `bash verify_apk.sh` before pushing ANY APK to `releases`!
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` so the user taps **`Pull AI Profiles`** (zero APK rebuild!).
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.7` (All Go `-race` Unit + Pack v18 60-pps Sims Passing!)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **NEW `v1.3.7` Split-Size Shield (`splitHoldMinBytes`):** Inside a Blackout ON pulse, drops `<85B` pure movement (`+0ms` on passed `<60B` ping probes!), **HOLDS & Split-Tick Reverse-Flushes `85–130B` shooting+movement (`0.0%` loss!)**, and passes `>130B` big combat bursts at `+0ms`. Also protects `>= splitHoldMinBytes` from `LayerPulseOnBase` OFF-gap drops (`0.0%` bullet loss everywhere!).
  * **NEW `v1.3.7` True Split-Tick Reverse-Flush (`flushTailDelayMs`, e.g. `34ms`):** Fixes the old same-tick `FlushHeld` bug! Fires the newest held packet IMMEDIATELY on Server Tick `N` (snapping position forward), and schedules older held packets `34ms` later onto Tick `N+1` so the server cannot re-sort them back into smooth motion — while keeping **`0.0%` packet loss** on held shooting packets!
  * **NEW `v1.3.7` Morph Styles:** `"split_morph"` (Random `6–10s` 3-phase Split-Size Shield Morph: `90/120` Short-Gap → `74/48/84/155` Double-Tap → `96/145` Heavy Wild, `100%` FIXED No-Boost!) and `"pure0ms_fixed"` (Strict `+0ms / +0ms` peak Heavy Morph with ZERO weak `62ms` M3, ZERO `330ms` gap, ZERO Auto-Boost!).
  * **NEW `v1.3.7` Blind Sub-60B Byte Counters (`udpSizeMicro` `<42B`, `udpSizeSub52` `42–51B`, `udpSizeSub60` `52–59B`):** Pure anonymous byte counts to spot UDP ping-probe sizes on the next match.
  * **`ServerAdaptive` (OFF IN PACK v18!):** Keep `false` — live logs (`Comments #45–#63`) proved watching `DownUdpPps` bounced `1.25× ↔ 1.02×` mid-match and shut OFF on `40/s` servers.
* `go-engine/impairment_test.go` — Includes `TestSplitTickReverseFlushTimingAndOrder`, `TestSplitSizeShieldProtectsBulletsAndCountsSub60Buckets`, and `TestSimulatePackV18AllSevenPresetsReal60Pps` (all passing with `-race`, verifying `<60B Ping = +0ms (pk +0ms)`, `85–130B = 65/65`, `>130B = 17/17`, and `Scale = 100%` FIXED on BOTH `Fast42/s` & `Slow28/s` servers!).

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig` (now includes `flushTailDelayMs`, `splitHoldMinBytes`), `EngineStats` (includes `udpSizeMicro/Sub52/Sub60`), and `SimPresets.BUILT_IN` (**Pack v18**, 100% FIXED, Quick Dock IDs preserved!).
* `model/QaSessionRecorder.kt` — **Privacy-Locked 10s Forensic Slices (`v1.3.7`):** Maps real server endpoints in-memory to anonymous **`Srv #1`, `Srv #2`, `Srv #3`** tags (with restart-safe counter & defense-in-depth sanitizer), strips `Top Port` completely, and adds blind `[<42B / 42-51B / 52-59B]` X-Ray breakdown.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests including strict IP/port privacy assertions (all passing!).

---

## 4. Rebuild Commands & Hard Safety Rules

```bash
cd go-engine && go test -v -race -run "TestSplit|TestSimulatePackV18" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

**Hard Technical Safety Rules (Keep These Always):**
1. **Keep Quick Dock IDs intact** (`smooth_desync_med` at #3, `fast_micro_hitch` at #4, `jiggle_clump` at #5) and **verify keystore SHA-256** (`bash verify_apk.sh`) before pushing ANY APK to `releases`!
2. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
3. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps BEFORE pushing**, run a **Fresh-Eyes `flash` subagent audit**, and **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**!
4. **ZERO HANDCUFFS & CONTINUOUS HANDOFF LOOP:** Treat past experiments as evidence, never handcuffs — and always update `handoff/01`, `02`, and `03` before handing off to any newer chat!
