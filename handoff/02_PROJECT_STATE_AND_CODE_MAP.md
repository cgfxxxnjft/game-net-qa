# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-24 | Live App Version: **`GameNet QA v1.3.8` (`versionCode: 13`, LIVE on `releases`)** | Live Cloud Pack: **Pack v20 (`49767ca` — FAILED LIVE in Comment `#78`! DO NOT hold/reverse `>130B`! Ready for approved `v1.3.9` + Pack v21!)**

---

## 1. Repositories, Studio Context & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

* **Studio & Roadmap Context (Do NOT make user repeat):** Indie developer studio building a mobile-first shooter (starting with TDM Arena, later adding skins/cosmetics & more maps, and eventually expanding to PC). Multiple AIs work on different parts — **this track owns ONLY `GameNet QA` / Network QA.** Never ask for or touch game engine code.
* **Privacy Lock (`v1.3.7+`):** Because the game is unreleased, `QaSessionRecorder` strips ALL real game server IPs & UDP ports — replacing them with anonymous local session tags **`Srv #1`, `Srv #2`, `Srv #3`...** and blind byte-size counts only (`<42B / 42-51B / 52-59B / 60-84B / 85-130B / >130B`). Zero packet payloads, zero app/package names, zero real IPs/ports ever leave the phone.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.8`, build 13 — LIVE on `releases`!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v20 `49767ca` — failed Comment `#78`, replacing in `v1.3.9` / Pack v21!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel (`78` live reports uploaded — through `v1.3.8` Pack v20 Comment `#78`!):**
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

### A. Go Packet-Shaping Engine (`go-engine/`) — `v1.3.8` (All Go `-race` Unit + 60-pps Sims Passing!)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay + MTU Fragmentation:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums, clean `>MTU` IPv4 reply fragmentation, and `wg.Wait()` clean shutdown). `Normal` baseline = `+0ms`.
* `go-engine/main.go` — Control socket server (`250ms` stats tick, lock-free `BroadcastStatsNow` snapshot).
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **`v1.3.8` Epoch-Guarded Flush (`SubmitWithEpoch`, `FlushHeldEpoch`, `FlushHeldOrphanEpoch`, `FlushNowEpoch`):** Permanently eliminated the `v1.3.7` `+262ms` trapped-packet bug (proven live in Comments `#75`–`#78`!).
  * **CRITICAL `v1.3.3` vs `v1.3.0` JITTER DIFFERENCE (PROVEN VIA GIT AUDIT!):** Original `Pack v8 #7` (`v1.3.0`/`v1.3.1`) used symmetric `nextPulseDurLocked(75, 30)` = **`45..105ms`** ON (avg `75ms`). Starting in `v1.3.3`, `nextPulseOnDurLocked` changed to asymmetric **`60..105ms`** (avg `82.5ms`, chopping off `45..59ms`). Add `symmetricOnJitter: true` in `v1.3.9` to restore TRUE 1-to-1 `Pack v8 #7`!
  * **PERMANENT BAN ON HOLDING/REVERSING `>130B` (`Comment #78` PROOF!):** Holding `>130B` (`maxPacketBytes = 0` + `splitHoldMinBytes = 85` + `flushReverse = true`) jailed Team B's Reload/action/shooting packets for `+148–184ms` (`~330ms` effective lag!) and broke Reload taps while drops collapsed to `24–25%` during gunfights (`<60B` falls to `42–46%` in combat!). **NEVER hold/reverse `>130B` again!**
  * **`splitFirstFast` (PROVEN WEAK IN PACK v19 `#5` — DO NOT USE!)** and **`ServerAdaptive` (OFF! Keep `false`!)**.
* `go-engine/impairment_test.go` — Full Go `-race` unit & 60-pps real traffic simulation suite.

### B. Android App, Privacy-Safe Telemetry, Auto-Updater & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `update/AppUpdater.kt` — Built-in **1-tap In-App APK Auto-Updater** (`releases/latest.json` → `GameNetQA-arm64.apk`) + **1-tap Cloud `Pull AI Profiles`** (`releases/ai_profiles.json`, cache-busted!).
* `model/SimModels.kt` — `ImpairmentConfig`, `EngineStats`, and `SimPresets.BUILT_IN` (Quick Dock IDs preserved: `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump` — NOT limited to 7 presets!).
* `model/SimPrefs.kt` — Auto-clears stale cached cloud packs pulled on older APK `versionCode`s + stores `overlayScale` (`0.70f..1.40f`).
* `overlay/FloatingOverlayManager.kt` — Floating Field Pill & Stream Deck overlay (`renderStats`, `buildFieldPillView`, `buildStreamDeckView`).
* `model/QaSessionRecorder.kt` — Privacy-Locked 10s Forensic Slices (`Srv #1..#12`, zero real IPs/ports, fixed Normal drop-bleed & `0%`-drop marker bug).
* `vpn/FieldNetVpnService.kt` — `lifecycleLock` + `startGen` + `sockSeq` + `waitForToken` timeout + 60s Auto-Send dedup.
* `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt` — Full Kotlin unit tests passing with zero warnings.

---

## 4. Approved Next Build Blueprint (`v1.3.9`, build 14 + Pack v21 — Build ONLY After User Green Light!)

1. **Overlay Live Size Adjuster (Inside the Floating Overlay):** Add the exact same `0.70×–1.40×` scale adjuster right inside the floating overlay menu (reads/writes `prefs.setOverlayScale`, calls `show(currentStyle, lastStats)` + `onOverlayPrefsChanged()`, 100% isolated from preset configs!).
2. **Clear Preset Number (`#1..#N`) Right on the Active Overlay Pill & Dock Header:** Show `#7 • ...` when ON and `NORMAL • Next #7` when OFF so testers always know at a glance which exact preset number is active!
3. **Built-In Privacy-Safe Exact Byte-Size Fingerprinter + 1-Second Fight Snapshots:**
   * Zero IPs, zero ports, zero payloads — logs exact top UDP upload/download byte sizes + pps (e.g. `46B: 28/s, 51B: 5/s, 96B: 12/s, 148B: 3/s`) AND captures 1-second rolling snapshots around every `Worked` / `Melted` mark!
4. **TRUE Restored Old Winners + New `+0ms` Fusion (NO 7-Preset Cap — 8–10 Presets Allowed!):**
   * Add `symmetricOnJitter: bool` in Go `Config` so **`TRUE Original Pack v8 #7`** (`75/165 ± 30ms` ALL UDP, symmetric `45..105ms`, `+0ms` ping) matches `v1.3.0` 1-to-1!
   * Keep **`Locked 1.22× Pack v15 #6`** (`93–139ms` holes FIXED `serverAdaptive=false`, `<=130B`, `+0ms`), **`Exact Pack v14 #4`** (`Classic Morph <=130B`), and **`Pack v18 #7`** (`Split Morph <=130B`, `34ms` tail) permanently in the pack alongside new **`+0ms` `v8+v15` Fusion** & fresh ideas!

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
   - **Part A (Code Audit):** Verify Go `-race` tests, 1-to-1 JSON-vs-Go-sim parity, Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`), `serverAdaptive = false`, and keystore SHA-256 (`6f225e36...230871` via `verify_apk.sh`).
   - **Part B (Proven-Winner vs Proven-Failure Kill-Check — AUTO-REJECT IF IT FAILS!):** Explicitly check every preset against ALL proven winners (`Pack v8 #7`, `Pack v14 #4`, `Pack v15 #6`, `Pack v18 #7`) AND ALL proven failures (`Pack v2, v3, v6, v9, v12, v16, v17, v19, v20`). **NEVER** hold/reverse `>130B`, **NEVER** repeat a proven failure (`SplitFirstFast`, `0ms` same-tick reverse dumps on `31 Hz` servers, `>=200ms` gaps on top presets, `>=35%` ALL-UDP bullet drops, `0%` cooling, steady `+120ms` delay), and ALWAYS keep the proven winners clearly labeled in the pack!
2. **NO DEFEATIST EXCUSES / ZERO LIMITS:** Never tell the user "physics makes this impossible." Live proof already showed **`Pack v8 #7`** achieved incredible peak power AND **`Pack v15 #6` / `Pack v14 #4`** achieved long-lasting consistency.
3. **NEVER touch `cgfxxxnjft/field-net-sim`**, and **NEVER commit/print any GitHub PAT or `.jks` file** into the public repo.
4. **ALWAYS simulate every new pack/mechanic in Go at real 60 pps BEFORE pushing**, **ALWAYS rank presets STRONGEST → MILDEST in plain everyday English**, and **ALWAYS update `handoff/01`, `02`, and `03`** before handing off to any newer chat!
