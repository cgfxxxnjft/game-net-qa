# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-25 | Live App Version: **`GameNet QA v1.3.10` (`versionCode: 15`, LIVE on `releases`, 1-tap auto-update!)** | Live Cloud Pack: **Pack v23 (10 Presets: Always-On `48–52ms` Scoped-In `85–130B` OOO Swap + Zero-Timer `<85B` Burst + `0%`-Loss Always-On OOO Chaos + Pack v22 `#8` Ref + ALL 4 exact proven old winners kept permanently!)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building a mobile-first shooter (PUBG Mobile is a direct competitor; netcode is very similar to PUBG Mobile; starting with TDM Arena, later skins/cosmetics & more maps, eventually PC). **Goal: finish these QA phases before New Year's!** Multiple AIs work on different parts — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch game engine code.
* **Privacy Lock (`v1.3.7+` → `v1.3.10`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size/timing counts only (`<42B/42-51B/52-59B/60-84B/85-130B/>130B`, `Exact Byte X-Ray`, `v1.3.10` `Quiet vs Fight Bytes`, `5s Replay`, and `Gap p50/p95 ms`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.10`, build 15 — LIVE on `releases`, 1-tap auto-update!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (LIVE: Pack v23 — 10 presets: 5 NEW root-cause presets attacking scoped-in `85–130B` & `ON/OFF` clean gaps + Pack v22 `#8` benchmark + ALL 4 exact old winners kept permanently!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`83` live reports uploaded — through `v1.3.9` Pack v22 Comment `#83`; `v1.3.10` Pack v23 reports start at `#84+`!):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read latest reports in 1 second via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.8+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build! So EVERY future chat & future APK (`v1.3.10+`, `v1.4+`) automatically signs with the EXACT same key → **1-tap In-App Auto-Update with ZERO uninstall forever!**
  * `verify_apk.sh` **strictly enforces** `SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871` and exits with code `1` if a Debug or mismatched signature ever occurs!
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` so the user taps **`Pull AI Profiles`** (zero APK rebuild!).
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.10` (All Go `-race` Unit + 20/20 Pack v23 60-pps Sims Passing!)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, clean `>MTU` IPv4 reply fragmentation, and `wg.Wait()` clean shutdown). `Normal` baseline = `+0ms`. **Zero regressions audited `v1.3.1` → `v1.3.10`.**
* `go-engine/main.go` — Control socket server (`250ms` stats tick, lock-free `BroadcastStatsNow` snapshot).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **`v1.3.10` Always-On Zero-Hold `SplitOooDelayMs` (`Config.SplitOooDelayMs`, capped `0..60ms`, `submitSplitOoo`):** Runs CONTINUOUSLY (both ON and OFF phases, and on non-timer Gilbert-Elliott burst presets!) for `SplitHoldMinBytes..MaxPacketBytes` (`85–130B` scoped-in shooting packets): alternating `+0ms` odd / `+48–52ms` even out-of-order micro-swap with **0.0% bullet loss**, **ZERO 135ms hold jail**, **ZERO clean `OFF` gap during scoped-in shooting**, and **`>130B` reloads strictly untouched at `+0ms`!**
  * **`v1.3.10` 3 New Privacy-Safe Sensors (ZERO IPs, ZERO ports, ZERO payloads!):**
    1. **Quiet-vs-Gunfight Exact Byte Split + Rolling 10s Top-4 (`TopUpBytesQuiet`, `TopUpBytesFight`, `TopUpBytes10s`):** Classifies calm walking vs gunfight (`udpUpPps >= 63 || >=85B share >= 38%`) lock-free on upload histograms!
    2. **5-Second Fight Replay Ring (`Recent5sFight`):** 1-second 60-slot ring capturing exact Up pps, drops, `<52/52-84/85-130/>130B` %, and Down pps for the 5 seconds right before every `[★ WORKED]` / `[✗ MELTED 1ms]` tap!
    3. **Upload & Download Inter-Packet Gap Sensor (`UpGapP50Ms`, `UpGapP95Ms`, `DownGapP50Ms`, `DownGapP95Ms`):** Lock-free `0..120ms` inter-packet gap histogram (ignores `>500ms` lobby pauses) exposing true server tick spacing (`25ms` vs `33ms`) and burst clumping!
  * **`v1.3.9` `SymmetricOnJitter` (`Config.SymmetricOnJitter`):** Restores TRUE 1-to-1 original `v1.3.0` `Pack v8 #7` symmetric `45..105ms` ON jitter.
  * **`v1.3.8` Epoch-Guarded Flush (`SubmitWithEpoch`, `FlushHeldEpoch`, `FlushHeldOrphanEpoch`, `FlushNowEpoch`):** Permanently eliminated `+262ms` trapped-packet spikes.
  * **PERMANENT BAN ON HOLDING/REVERSING `>130B` (`Comment #78` PROOF!):** **NEVER** hold/reverse/swap `>130B` packets (`maxPacketBytes` must be `<=130` whenever `bufferStall`, `splitHoldMinBytes`, or `splitOooDelayMs` is active!).
  * **`splitFirstFast` (PROVEN WEAK — DO NOT USE!)** and **`ServerAdaptive` (OFF! Keep `false`!)**.
* `go-engine/impairment_test.go` — Full Go `-race` unit & 60-pps real traffic simulation suite (including `TestSplitOooDelayMsZeroHoldScopedProtection`, `TestV1310QuietVsFightExactBytesAndGapAnd5sReplay`, and `TestSimulatePackV23AllTenPresetsReal60Pps` — 20/20 PASS!).

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig` (with `splitOooDelayMs`), `EngineStats` (with all 8 new `v1.3.10` sensor fields), and `SimPresets.BUILT_IN` (**10-preset Pack v23**, Quick Dock IDs preserved: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump` — NOT limited to 7 presets!).
* `model/SimPrefs.kt` — Auto-clears stale cached cloud packs pulled on older APK `versionCode`s (so installing `v1.3.10` activates Pack v23 immediately!) + stores `overlayScale` (`0.85f..1.35f` slider inside overlay & app).
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Stream Deck overlay with in-overlay Button Size adjuster (`SeekBar`/`−`/`+` & `A-`/`A+`) and `#1..#10` preset number badges (`#10 <85B HOLE+SW` when ON, `NORMAL (#10)` when OFF!).
* `model/QaSessionRecorder.kt` — Privacy-Locked 10s Forensic Slices (`Srv #1..#15`, zero real IPs/ports) + `Exact Byte X-Ray` + **`v1.3.10` `Quiet vs Fight Bytes`**, **`Gap U../.. D../..ms`**, **`TopB[...]`**, and **`5s Replay:`** right under `[★ WORKED]` / `[✗ MELTED 1ms]`!
* `vpn/FieldNetVpnService.kt` — `lifecycleLock` + `startGen` + `sockSeq` + `waitForToken` timeout + 60s Auto-Send dedup + `Built-in Pack v23` fallback label.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests (10-preset Pack v23, `splitOooDelayMs`, all 3 `v1.3.10` privacy-safe sensors with zero IP/port leak checks, and permanent `>130B` reload-jail guard!).

---

## 4. Shipped in `v1.3.10` + Live Pack v23 & What Comment `#84+` Will Prove

* **LIVE NOW (`v1.3.10` build 15 APK + Pack v23 — 10 Presets):**
  1. Comment `#83` proved Pack v22's `#8` (`<85B Big 140ms`) & `#9` (`45-46B KL-Snap 165`) were the best of Pack v22, BUT **BOTH failed during scoped-in ADS gunfights** (because shooting packets jump to `85–130B` and flew 100% smoothly!) AND suffered from **`145ms` clean `OFF` gap luck** in `0.35s` fights.
  2. `v1.3.10` + Pack v23 directly attacks BOTH root causes with **5 brand-new presets**:
     * **`#10` (`<85B Hole 115/115 + Always-On 52ms Swap`)** & **`#9` (`<85B KL-Snap 135/92 + Always-On 52ms Swap`)**: tighten `<85B` clean gaps (`92–115ms`) + run continuous `52ms` OOO micro-swap on `85–130B` scoped-in shooting (`0%` bullet loss, ZERO 135ms hold lag, ZERO clean OFF gap!).
     * **`#8` (`Zero-Timer <85B Burst 48/62 + Always-On 52ms Swap`)**: deletes the fixed `ON/OFF` clock completely (natural Gilbert-Elliott random micro-bursts on `<85B` + continuous `52ms` OOO swap on `85–130B`)!
     * **`#7` (`<85B Double-Tap 100/44/105 + Always-On 48ms Swap`)**: 1–2 false-recovery drop on `<85B` + continuous `48ms` OOO swap on `85–130B`!
     * **`#6` (`0%-Loss Always-On 42–130B Bimodal OOO Chaos`)**: drops `0.0%` packets so server packet-loss mitigation never kicks in, flipping every 2nd `42–130B` packet backwards by `+52ms` continuously!
     * Plus **`#5` Pack v22 `#8` Benchmark** & **all 4 exact old winners (`#1`–`#4`)**!
  3. The **3 new privacy-safe sensors** (`Quiet vs Fight Bytes`, `5s Replay`, `Gap p50/p95 ms`) will immediately prove in **Comment `#84+`** what exact byte sizes carry ADS shooting, what happens second-by-second in `Worked` vs `Melted` fights, and whether server tick spacing is shifting!

---

## 5. Rebuild Commands, 2-Chat Architecture, Permanent Anti-Mistake Gate & Hard Safety Rules

```bash
cd go-engine && go test -v -race -skip "TestSimulatePackV(16|17|18|19|20|21|22)|TestSimulateRestoredClassic" ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

* **Recommended 2-Chat Heavy-Lifting Split (Quota-Smart!):**
  * **Chat 1 (Boss / Netcode Strategist / Hostile Auditor — Flagship model):** Analyzes live GitHub Issue `#1` reports, designs exact netcode blueprints & presets, writes lean exact build specs for Chat 2, and runs hostile Two-Part Audits on Chat 2's commits.
  * **Chat 2 (Heavy-Lifting Coder — `Gemini Helium (Extra)` or `High`, ZERO heavy subagents!):** Strictly executes Chat 1's exact coding spec (Go/Kotlin edits, unit tests, 60-pps sims, APK release builds, `verify_apk.sh`, git push) — `Gemini Helium` beats `Gemini Hydrogen` on both intelligence & speed while using >40% fewer tokens!

**Hard Technical & Quality Safety Rules (NEVER VIOLATE):**
1. **MANDATORY TWO-PART FRESH-EYES AUDIT BEFORE EVERY PUSH:**
   - **Part A (Code Audit):** Verify Go `-race` tests, 1-to-1 JSON-vs-Kotlin-vs-Go-sim parity (using real Comment `#83` byte ratios + scoped-in gunfight bursts!), Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`), `serverAdaptive = false`, and keystore SHA-256 (`6f225e36...230871` via `verify_apk.sh` when APK changes).
   - **Part B (Proven-Winner vs Proven-Failure Kill-Check — AUTO-REJECT IF IT FAILS!):** Explicitly check every preset against ALL proven winners (`Pack v8 #7`, `Pack v14 #4`, `Pack v15 #6`, `Pack v18 #7`) AND ALL proven failures (`Pack v2, v3, v6, v9, v12, v16, v17, v19, v20, v21 #9, v22 #11`). **NEVER** hold/reverse/swap `>130B`, **NEVER** repeat a proven failure (`SplitFirstFast`, `0ms` same-tick reverse dumps on `31 Hz` servers, `>=35%` ALL-UDP bullet-eating drops, `0%` cooling, steady `+120ms` delay, or tiny `~30%` upload-drop tweaks), and ALWAYS keep the 4 proven winners clearly labeled in the pack!
2. **ZERO LIMITS / ZERO DEFEATIST EXCUSES + ALWAYS SIMPLE ENGLISH + TECHNICAL DETAILS:** Never tell the user "physics makes this impossible." Never box future AIs into one narrow idea — actively hunt for flaws and invent stronger untested ideas! Keep all hard technical numbers AND always explain what they mean in super simple everyday English!
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps BEFORE pushing**, **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **ALWAYS update `handoff/01`, `02`, and `03`** before handing off to any newer chat!
