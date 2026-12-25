# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-24 | Live App Version: **`GameNet QA v1.3.9` (`versionCode: 14`, LIVE on `releases`, 1-tap auto-update!)** | Live Cloud Pack: **Pack v22 (11 Presets: 7 NEW Surgical `45–46B` / `<60B` / `<85B` Big-Hole `140–220ms`, Keep-Latest Snap, & `0%`-Loss Reverse presets with `0%` bullet & reload drop + ALL 4 exact proven old winners kept permanently!)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building a mobile-first shooter (PUBG Mobile is a direct competitor; netcode is very similar to PUBG Mobile; starting with TDM Arena, later skins/cosmetics & more maps, eventually PC). **Goal: finish these QA phases before New Year's!** Multiple AIs work on different parts — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch game engine code.
* **Privacy Lock (`v1.3.7+`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size counts only (`<42B/42-51B/52-59B/60-84B/85-130B/>130B` + `v1.3.9` Exact Byte X-Ray `Up [...] | Down [...]`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.9`, build 14 — LIVE on `releases`, 1-tap auto-update!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (LIVE: Pack v22 — 11 presets: 7 NEW surgical `42–50B`/`42–59B`/`42–84B` Big-Hole, Keep-Latest & `0%`-Loss Reverse presets + ALL 4 exact old winners kept permanently!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`80` live reports uploaded — through `v1.3.9` Pack v21 Comment `#80`; Pack v22 reports start at `#81+`!):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — User's private Fine-Grained GitHub Token is saved locally on their Samsung A15 (Auto-Send ON + Notification Bar `"Send to AI"` works mid-match without leaving the game!). Read latest reports in 1 second via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`. **NEVER bake a PAT into git or APK (public repo)!**

### Important Signing, Auto-Update & Keystore Continuity Notes
* **Permanent Project-Attached Release Keystore (`v1.3.8+` FOREVER!):**
  * Signed with `signing/gamenetqa-release.jks` (**`SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871`**).
  * **Attached privately to this Cloud Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (NEVER in public git!)** — `app/build.gradle.kts` automatically decodes it into gitignored `signing/gamenetqa-release.jks` on every release build! So EVERY future chat & future APK (`v1.3.9+`, `v1.4+`) automatically signs with the EXACT same key → **1-tap In-App Auto-Update with ZERO uninstall forever!**
  * `verify_apk.sh` **strictly enforces** `SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871` and exits with code `1` if a Debug or mismatched signature ever occurs!
* **1-Second Cloud Pack Updates (`releases/ai_profiles.json`):** Whenever no Go/Kotlin engine change is needed, update ONLY `releases/ai_profiles.json` so the user taps **`Pull AI Profiles`** (zero APK rebuild!).
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.9` (All Go `-race` Unit + 60-pps Sims Passing!)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, clean `>MTU` IPv4 reply fragmentation, and `wg.Wait()` clean shutdown). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick, lock-free `BroadcastStatsNow` snapshot).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **`v1.3.9` `SymmetricOnJitter` (`Config.SymmetricOnJitter`):** Restores TRUE 1-to-1 original `v1.3.0` `Pack v8 #7` symmetric `45..105ms` ON jitter (`nextPulseOnDurLocked` routes to `nextPulseDurLocked` when true, avoiding `v1.3.3`'s asymmetric `60..105ms` chop!).
  * **`v1.3.9` `v8_v15_fusion` MorphStyle:** Pure `+0ms avg / +0ms pk` 3-phase anti-fade morph (`6–10s`, ALL UDP, symmetric, zero hold/reverse): `M1` TRUE `v8 #7` (`75/165 ± 30ms`) <-> `M2` Tight V8 (`70/158 ± 24ms`) <-> `M3` Symmetric Double-Tap (`72/48/78/295 ± 20ms`).
  * **`v1.3.9` Privacy-Safe Exact Byte X-Ray (`udpExactSizes [257]atomic.Uint64`, `formatTopExactSizes(8)`):** Lock-free exact byte-size histogram (0..255B + `256+B` overflow) reporting `TopUpByteSizes` & `TopDownByteSizes` with ZERO IPs, ZERO ports, and ZERO payloads!
  * **`v1.3.8` Epoch-Guarded Flush (`SubmitWithEpoch`, `FlushHeldEpoch`, `FlushHeldOrphanEpoch`, `FlushNowEpoch`):** Permanently eliminated the `v1.3.7` `+262ms` trapped-packet bug (proven live in Comments `#75`–`#79`!).
  * **PERMANENT BAN ON HOLDING/REVERSING `>130B` (`Comment #78` PROOF!):** Holding `>130B` (`maxPacketBytes = 0` + `splitHoldMinBytes = 85` + `flushReverse = true`) jailed Team B's Reload/action/shooting packets for `+148–184ms` (`~330ms` effective lag!) and broke Reload taps while drops collapsed to `24–25%` during gunfights (`<60B` falls to `42–46%` in combat!). **NEVER hold/reverse `>130B` again!**
  * **`splitFirstFast` (PROVEN WEAK IN PACK v19 `#5` — DO NOT USE!)** and **`ServerAdaptive` (OFF! Keep `false`!)**.
* `go-engine/impairment_test.go` — Full Go `-race` unit & 60-pps real traffic simulation suite (including `TestSymmetricOnJitterMatchesV130`, `TestExactByteSizeXRayPrivacySafe`, and `TestSimulatePackV21AllNinePresetsReal60Pps`!).

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig` (with `symmetricOnJitter`), `EngineStats` (with `topUpByteSizes` / `topDownByteSizes`), and `SimPresets.BUILT_IN` (**9-preset Pack v21**, Quick Dock IDs preserved: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump` — NOT limited to 7 presets!).
* `model/SimPrefs.kt` — Auto-clears stale cached cloud packs pulled on older APK `versionCode`s + stores `overlayScale` (`0.85f..1.35f` slider inside overlay & app).
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Stream Deck overlay: **`v1.3.9` in-overlay Button Size adjuster** (SeekBar + `−`/`+` inside Field Pill dropdown with `keepDrawerOpen`, plus `A-`/`A+` on Stream Deck header, 100% isolated from presets!) AND **`#1..#9` preset number badges** (`#8 EXACT V8 #7` when ON, `NORMAL (#8)` when OFF!).
* `model/QaSessionRecorder.kt` — Privacy-Locked 10s Forensic Slices (`Srv #1..#12`, zero real IPs/ports, fixed Normal drop-bleed & `0%`-drop marker bug) + **`v1.3.9` Exact Byte X-Ray line** (`Exact Byte X-Ray: Up [...] | Down [...]`).
* `vpn/FieldNetVpnService.kt` — `lifecycleLock` + `startGen` + `sockSeq` + `waitForToken` timeout + 60s Auto-Send dedup + `Built-in Pack v21` fallback label.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests (9-preset Pack v21, `symmetricOnJitter`, Exact Byte X-Ray, and permanent `>130B` reverse-jail guard test!).

---

## 4. Shipped in `v1.3.9` + Live Cloud Pack v22 & Next-Level Telemetry Roadmap

* **LIVE NOW (`v1.3.9` build 14 APK + 1-Tap Cloud Pack v22 — 11 Presets):**
  1. Comment `#80` Exact Byte X-Ray proved **`45B` (`41%`) + `46B` (`10%`) = `51%` of all upload packets** (pure bare movement heartbeat!), while `>=51B` (`57B`, `81B`, `82B`, `93B`, `95B`, `256+B`) carry combat/action/reloads.
  2. Pack v22 breaks out of the proven-dead `~30%` upload-drop rut by testing **7 brand-new UNTESTED presets** with **BIG `140–220ms` holes PAST PUBG's `100–130ms` smoothing cushion**, **`165ms` Keep-Latest Snap**, and **`0%`-Loss Split-Tick Reverse** strictly on `42–50B` (`45–46B` ONLY), `42–59B`, and `42–84B` — leaving **100% of bullets (`>=85B`) & reloads (`>130B`) untouched at `+0ms` and `0.0%` loss** — while permanently keeping **all 4 exact old winners (`#1`–`#4`)**!
* **HIGH-VALUE NEXT-LEVEL TELEMETRY UPGRADES (`v1.3.10` Candidates — Ask User Before Building APK!):**
  1. **Per-10-Second Exact Byte X-Ray + Quiet-vs-Gunfight Byte Split:** Shows top byte sizes separately when walking vs. when shooting/fighting (proves instantly which exact byte sizes carry strafing vs. shooting vs. reloading!).
  2. **5-Second Fight Replay Around Every `✓ Worked` / `✗ Melted` Mark:** 1-second ring buffer printing the exact 5 seconds right before each tap (`Up pps`, `Drop/s`, `45–46B%`, `>=85B%`, `Down pps`, `+ms`) so we see the EXACT difference between aim-assist breaking vs. getting melted!
  3. **Inter-Packet Timing / Clump-Spacing Sensor (`p50`/`p95` ms between Upload & Download packets):** Exposes the server's true tick spacing (`25ms` vs `33ms`) and whether packets arrive evenly or in clumps!
  4. **Untested Engine Levers If `45–46B` Pure Holes Still Need More Power:** Pure `<=50B` / `<=84B` micro-bandwidth pacing (`upBandwidthKbps` starving ONLY small movement packets while `>=85B` shots fly at `+0ms`), selective `<=50B` dynamic morph across `140–220ms` holes + Keep-Latest snaps, and careful two-way micro-desync tests!

---

## 5. Rebuild Commands, 2-Chat Architecture, Permanent Anti-Mistake Gate & Hard Safety Rules

```bash
cd go-engine && go test -v -race ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

* **Recommended 2-Chat Heavy-Lifting Split (Quota-Smart!):**
  * **Chat 1 (Boss / Netcode Strategist / Hostile Auditor — Flagship model):** Analyzes live GitHub Issue `#1` reports, designs exact netcode blueprints & presets, writes lean exact build specs for Chat 2, and runs hostile Two-Part Audits on Chat 2's commits.
  * **Chat 2 (Heavy-Lifting Coder — `Gemini Helium (Extra)` or `High`, ZERO heavy subagents!):** Strictly executes Chat 1's exact coding spec (Go/Kotlin edits, unit tests, 60-pps sims, APK release builds, `verify_apk.sh`, git push) — `Gemini Helium` beats `Gemini Hydrogen` on both intelligence & speed while using >40% fewer tokens!

**Hard Technical & Quality Safety Rules (NEVER VIOLATE):**
1. **MANDATORY TWO-PART FRESH-EYES AUDIT BEFORE EVERY PUSH:**
   - **Part A (Code Audit):** Verify Go `-race` tests, 1-to-1 JSON-vs-Go-sim parity (using real Comment `#80` `45B/46B` byte ratios!), Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`), `serverAdaptive = false`, and keystore SHA-256 (`6f225e36...230871` via `verify_apk.sh` when APK changes).
   - **Part B (Proven-Winner vs Proven-Failure Kill-Check — AUTO-REJECT IF IT FAILS!):** Explicitly check every preset against ALL proven winners (`Pack v8 #7`, `Pack v14 #4`, `Pack v15 #6`, `Pack v18 #7`) AND ALL proven failures (`Pack v2, v3, v6, v9, v12, v16, v17, v19, v20, v21 #9`). **NEVER** hold/reverse `>130B`, **NEVER** repeat a proven failure (`SplitFirstFast`, `0ms` same-tick reverse dumps on `31 Hz` servers, `>=35%` ALL-UDP bullet-eating drops, `0%` cooling, steady `+120ms` delay, or tiny `~30%` upload-drop tweaks), and ALWAYS keep the 4 proven winners clearly labeled in the pack!
2. **ZERO LIMITS / ZERO DEFEATIST EXCUSES + ALWAYS SIMPLE ENGLISH + TECHNICAL DETAILS:** Never tell the user "physics makes this impossible." Never box future AIs into one narrow idea — actively hunt for flaws and invent stronger untested ideas! Keep all hard technical numbers AND always explain what they mean in super simple everyday English!
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps BEFORE pushing**, **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **ALWAYS update `handoff/01`, `02`, and `03`** before handing off to any newer chat!
