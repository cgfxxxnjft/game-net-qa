# GameNet QA — Master New-Chat Handoff & Operating Rules (`v1.3.12` Build 18 + `Pack v36` LIVE)

> **Updated:** `2026-12-31` | **Live APK:** `GameNet QA v1.3.12` (**Build 18**, clean rebuild, **0 DEX errors**, permanent keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`) | **Live Pack:** **`Pack v36` (`Zero-300ms-Gap Tight-BiDir` — LIVE on `releases/ai_profiles.json`; ZERO APK rebuild!)** | **Reports Audited:** **`175`** (`139` all-time deduped marks = `39W / 100M`; `17` live `v1.3.12` marks = `3W / 14M`: `maxCln <= 200ms` = `3W / 3M` vs `maxCln >= 300ms` = **`0W / 11M`**! `React Srv` & `EchoRtt` Go bugs exposed — see Sections 45–46 of `handoff/03`!)

---

## 1. CRITICAL SAFETY & ANTI-ERROR LAWS (NEVER VIOLATE!)

1. **NEVER touch `/home/antigravity/cgfxxxnjft/field-net-sim`** (separate live client app — keep 100% clean!).
2. **NEVER ask for or edit the studio's custom game engine code** (other teams own the game engine; we own 100% of `GameNet QA` Network QA).
3. **NEVER print, log, save, or commit ANY secret, GitHub PAT (`github_pat_*`), real game server IP/port, or `.jks` keystore** (`cgfxxxnjft/game-net-qa` is a **PUBLIC** repo!).
4. **DO NOT LIMIT YOURSELF to previous AIs' assumptions, theories, or past work!** Explicitly challenge BOTH Chat 1's and Chat 2's prior ideas from first principles of **Unreal Engine 4 / PUBG-style mobile UDP netcode**. Never blindly agree with the user or previous AIs!
5. **MANDATORY MECHANICAL GATES BEFORE EVERY RELEASE:**
   - **Cloud Preset Update (`releases/ai_profiles.json` only — 0 APK rebuild):**
     - `bash verify_pack.sh handoff/pack_vNN_ai_profiles.json handoff/pack_v28_ai_profiles.json`
     - `cd go-engine && go vet ./... && go test -race -count=1 -skip "TestSimulatePackV(16|17|18|19|20|21|22|23|24|25|26|27)|TestSimulateRestoredClassic" ./...` *(Go tests are a **wire tape-measure only**, NOT proof of live TDM success!)*
     - `./gradlew testReleaseUnitTest --no-daemon`
     - Fresh-Eyes `flash` research subagent audit (code/schema/ban-list/parity check) BEFORE publishing.
     - Publish ONLY `ai_profiles.json` to `origin/releases` via temporary worktree, verify byte-identical after push, and confirm `field-net-sim` is clean.
   - **APK Rebuild (ONLY when engine/sensors/bugs genuinely require it AND user approves!):**
     - Rebuild native Go binary FIRST:
       `cd go-engine && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .`
     - **ALWAYS run a FULL CLEAN Gradle build** (`./gradlew clean testReleaseUnitTest assembleRelease --no-daemon`) — NEVER run incremental `assembleRelease`! *(Build 17 lesson: incremental Kotlin compile skipped `SimStateBus.kt` after `EngineStats`/`ImpairmentConfig` crossed 64 fields -> startup `NoSuchMethodError` crash!)*
     - **ALWAYS run `bash verify_apk.sh`** — enforces: (1) fresh `libnetengine.so`, (2) permanent keystore SHA-256 `4994ce76...22788` (NEVER Debug key!), (3) `aapt2` version check, AND (4) **`dexdump` check proving `0 NoSuchMethodError`!**
     - When sharing a fresh APK link with the user, **ALWAYS use clean clickable markdown links** (NO backticks/parentheses around URLs!) and use the **exact commit-SHA `raw.githubusercontent.com` URL** so GitHub's 5-minute CDN never serves an old cached file!
   - **Keystore Note:** Permanent keystore `gamenetqa-release-jks.b64.txt` (`SHA-256: 4994ce76...22788`) is attached at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` to sign future APKs (`v1.3.13+`) for 1-tap in-place updates over `v1.3.12`. Cloud `ai_profiles.json` updates need ZERO keystore.

---

## 2. OUR FULL STORY, MAIN QA OBJECTIVE & USER REALITY (NEVER MAKE USER REPEAT!)

### Who Is Being Tested & Why
* **Studio Context:** Indie developer studio building an unreleased mobile-first Third-Person Shooter (direct competitor to PUBG Mobile; netcode behaves closely like **Unreal Engine 4 / PUBG-style instant-respawn TDM**), stress-tested early for:
  1. International cross-region players (North America ↔ EU servers, ~135–160ms real base RTT).
  2. Future heavier client load (character skins, gun skins, cosmetics, extra animations on mid-end 4GB phones).
  3. Future PC expansion (higher FPS, sharper tracking, higher tick rates).
* **Test Setup (Intentionally Extreme Real-World Gap):**
  * **Team B (Disadvantaged Client — Our DUT):** Mid-end **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`, 4GB RAM)** running a **GFX tool** (locks smooth ~60 FPS), physically in **North America playing on EU servers** (~135–160ms real RTT before turning `GameNet QA` ON), staying continuously connected.
  * **Team A (Clean Opponents):** Tested against **both** flagship phones (`90–120 FPS`) AND mid-high / slightly better devices on cleaner internet.
  * **Proving Ground:** Studio already runs private controlled tests; **chaotic instant-respawn live TDM is intentionally the main proving ground** (instant respawn means manual ON/OFF toggling is impractical and NOT desired — never tell the user to wait for devs or run private rooms).
* **Main QA Objective:**
  Discover continuous, long-lasting wire conditions in `GameNet QA` where:
  1. **Team A's aim assist loses clean lock onto Team B** *(NOT asking for ugly sideways teleporting — just breaking smooth aim-assist lock so Team A misses/shoots off-angle)*, **AND**
  2. **Team A can NO LONGER instantly eliminate Team B in `<1ms` face-to-face** (including when Team B spots and shoots first),
  * **WITHOUT:** inflating Team B's ping (behind-cover deaths), stuttering Team B's own screen, lagging Team B's own aim right in front of Team A, breaking reloads/gun-switching, or **fading away after 1–6 minutes**!
* **User's Core Frustration & Key Feedback (Respect This 100%!):**
  * Early-project presets (e.g., `Pack v8 #7` `75/165 ±30ms ALL +0ms` [`4W/1M`] and `Pack v10 MAX Layered`) felt **incredibly stronger** than even Pack v35's `#7 BiDir-Drift`, *but* they were **inconsistent** and faded over time.
  * User was burned by previous chats over-hyping `v1.3.12` sensors, rebuilds, and presets. **"If you can't fix the inconsistency, it's all pointless."**
  * **What the user wants:** Brutal honesty, zero fake hype, real first-principles breakthroughs (not baby tweaks), thorough tool usage (Python forensics on live Issue `#1` reports, subagents, Go `-race` tape-measure), AND **background updating of `handoff/` files on `main`** so any new chat resumes seamlessly without making the user repeat themselves!

---

## 3. COMMUNICATION RULES (STRICTLY ENFORCED ON EVERY REPLY!)

* **English is the user's second language:** Use super-simple, clear, everyday English.
* **Quote-then-Answer:** Put the user's exact question clearly above each answer; never skip part of what they asked.
* **Raw Counts Only (NO Percentage Soup!):** Always state exact raw `WORKED / MELTED` counts (e.g., `3 WORKED / 3 MELTED`, `0 WORKED / 11 MELTED`), server speed splits, and elapsed time — no unreadable stats walls.
* **Zero Fake Hype:** NEVER use `"guaranteed"`, `"100% fixed"`, or `"never fades"`. Always state honest tradeoffs up front.
* **Rank Presets STRONGEST → MILDEST** when listing options.
* **Own Mistakes Plainly:** If you or a previous AI missed something, say so straight up and fix the root cause permanently.

---

## 4. COMPLETE EVIDENCE MAP THROUGH REPORT `#175` (WHAT WORKED, WHAT FAILED & WHY!)

### Proven Winners & Key Discoveries (`175` Reports, `139` Deduped Marks = `39W / 100M`)
1. **THE `3s Strip` `maxCln >= 300ms` WALL (`#168–#175`, 17 live `v1.3.12` fights = `3W / 14M`):**
   * `maxCln <= 200ms`: **`3 WORKED / 3 MELTED`** (ALL 3 `v1.3.12` wins!).
   * `maxCln >= 300ms`: **`0 WORKED / 11 MELTED`** (**ZERO wins out of 11 fights** whenever a clean gap reached `300ms` or more!).
   * **Why early Pack v8 `#7` (`4W/1M`) felt SO much stronger than Pack v32–v35:** Pack v8 `#7` (`75/165 ±30ms ALL +0ms`) NEVER opened a `>=200ms` clean gap (`135–195ms`), whereas every recent preset (`Pack v32–v35`, including `#7 BiDir-Drift` at `275–345ms`, `#10 Under-23%` at `290–430ms`, `#9 Punch-19%` at `430–610ms`) opened `300–610ms` clean highways!
2. **THE TWO ROOT CAUSES OF INCONSISTENCY (Proven Across All `175` Reports):**
   * **Cause #1 — Clean-Gap Coin Flip:** A fight that starts during a `>=300ms` clean gap melts (`0W / 11M`). *Pack v36 tests fixing Cause #1 in the cloud right now.*
   * **Cause #2 — The 60s–6min Adaptive Smoother Stretch:** Across all history, `0–60s` = `19W / 40M` vs `60–120s` = `7W / 35M`. In `#163`, flat nonstop `31–34%` loss caused 5 straight `<1ms` melts in 68 seconds at Minute 6 while the phone was ice-cold (`27.4°C / Th0`). Cloud presets run ONE flat rhythm 24/7 even while dead/respawning, so they **cannot** fix Cause #2 alone.
3. **Strict `32–55B` Download BiDir Is Proven Essential on Fast Servers & Past 90s:**
   * Server tick split: fast `<36ms` = `11W / 67M`; slow `>=36ms` = `15W / 28M`.
   * **9 of 10** fast-server wins and **6 of 7** wins past `90s` had strict `32–55B` Download BiDir ON (touches ONLY tiny 32–55B ACKs; `>=56B` / `256+B` visuals are 100% untouched -> zero screen stutter!).
   * Early `Pack v8 #7` (`4W/1M`) had **ZERO** Download BiDir; Pack v32 (`6W/10M`, `4W/1M` on `Srv #12` up to `4m 26s`) & Pack v35 `#7 BiDir-Drift` (`2W/3M`, `4m 13s` on fast `Srv #13`) had BiDir *but* had `>=300ms` clean gaps. **Pack v36 combines BOTH for the first time!**
4. **`v1.3.12` Sensor Audit — What Works vs What Has Bugs (DO NOT TRUST BUGGY SENSORS!):**
   * **`3s Strip(100ms)` (`maxCln`)** — **GOLD!** Directly exposed the `0W/11M` `>=300ms` clean-gap wall.
   * **`DnShp / OutD / DnSz`** & **`UpDrp Mov/Act + PhaseTag`** — **WORKING!** Confirmed strict `32–55B` protection and active morph phases.
   * **`5s Replay`** — **GOLD!** Proved that in **`128 / 128`** fights, `>=85B` packets (`>=20%`) appear `1–4s` before the fight ends, and during death/respawn `<60B` jumps to `~88%`.
   * **`React Srv` (Sensor #4) — BUSTED / BUGGY!** The earlier `#168` "90s flip" theory was disproved in `#171` (positive on the win, negative on the melt). Code bugs in `go-engine/impairment.go:660-696`: `lastHoleEmitNs` overwrites at `350ms` during a `370ms` window, and 10s counter resets divide `0` packets by `0.25s`. **NEVER wire an auto-adjuster to `v1.3.12` `React Srv`!**
   * **`EchoRttMs` (Sensor #4) — BUGGY!** `impairment.go:672-689` looks for `50B` packets, but real game echo packets are **`45B` (55%) / `46B` (15%)** -> only fired 3 bogus readings. Fix in `v1.3.13`.

### Permanent Dead Ends & Hard Bans (DO NOT WASTE TIME RE-TESTING!)
* **Upload Holding (`bufferStall`, `splitHoldMinBytes` holding, `0%`-loss Stop-and-Sprint / RevClump):** `0W / ~24M` — **DEAD & BANNED in `verify_pack.sh`**.
* **`CombatSurgeMode` (existing Go implementation, `0W / 6M`):** Hardcoded in `impairment.go:3140-3255` to wait for `>=4` `>130B` packets (or `>=10` `>=85B`, or `+45%` Down) inside a `300ms` (`3 × 100ms`) window while walking at wide `430ms` gaps — **BANNED in `verify_pack.sh`** (cannot be fixed via cloud JSON alone).
* **`flushReverse` on `>130B`:** Breaks reloads & gun-switching — **PERMANENTLY BANNED**.
* **`SplitOoo` (`impairment.go:831-834`) with `Blackout`:** Returns BEFORE `Blackout`, silently disabling drops on `>=85B` — **BANNED**.
* **`DupPercent`:** UE4 `UNetConnection::ReceivedRawPacket` drops duplicate `InPacketId` — **DEAD**.
* **Download Shaping `>55B` (`32–84B` in Pack v33 `#10`: `0W / 5M`; `AllDown` in Pack v26b: heavy screen stutter):** Strictly locked to **`32–55B` ONLY** in `verify_pack.sh` and `SimModelsTest.kt`!
* **`doubleTapGapMs <= 36ms` (`Pack v33 #10`: `0W / 5M`):** Glues `ON1+ON2` into `200–486ms` aim-lag stalls! Keep glimpse `>=48–54ms`.
* **`>=38–40%` Total Upload Loss Cliff (`Pack v3/v9/v16/v30`):** Eats Team B's own bullets/reloads — **DEAD**.
* **Unbounded `burstCorrelation: 78%` on ALL-UDP (`Pack v31 #10`: `0W / 5M`):** Rolled `472–573ms` aim-lag freezes — **BANNED**.
* **Full-Time Heavy Sawtooth (`Pack v33 #9` `280/36ms`: `1W / 5M`):** `+14–20ms` full-time upload delay hurt fast/late fights.
* **`serverAdaptive = true`, `73–77B` upload bypass, naive `CV=0.08` single-pulse metronomes, `22K` pipe, `4–6s` 0%-naked breaths:** All **DEAD**.

---

## 5. WHAT IS LIVE RIGHT NOW (`v1.3.12` Build 18 + `Pack v36` Cloud Pack)

* **Slots `#1–#4` & `#8`:** 100% byte-identical to `Pack v28` (4 classic old winners `#1–#4` + `#8 Zero-Timer Organic 30/76`).
* **5 Active Pack v36 Slots (ALL strict `32–55B` Download BiDir, `Dn260B=118/118 del=0` & `Dn56B=59/59 del=0` verified in `pack_v36_wire_test.go`, `+0ms` Up on `#10/#9/#6/#5`, ranked STRONGEST → MILDEST):**
  1. **`#10 TightRen★` (`all_traffic_195` — STRONGEST):** Bounded Renewal `54–102ms` drop / `134–184ms` clean (`maxCln=100ms`, `UpLoss=34.9%`, `+0.0ms` Up) + strict `32–55B` BiDir.
  2. **`#9 v8+BiDir★` (`strong_ooo_0loss` — 2ND):** Exact old `Pack v8 #7` (`75/165 ±30ms` ALL UDP, `maxCln=100ms`, `UpLoss=31.9%`, `+0.0ms` Up) + strict `32–55B` BiDir.
  3. **`#6 TightLayer` (`new_deep_wall_130_ctrl` — 3RD):** Tight Layered `66/165 ±22ms` + `5%` scatter ALL UDP (`maxCln=200ms`, `UpLoss=33.2%`, `+0.1ms` Up) + strict `32–55B` BiDir.
  4. **`#5 Deep132★` (`new_zero_loss_deep_165` — 4TH):** Deeper Renewal `84–132ms` drop / `195–245ms` clean (`maxCln=200ms`, `UpLoss=34.0%`, `+0.0ms` Up) + strict `32–55B` BiDir.
  5. **`#7 BiDir-Drift` (`jiggle_clump` — BENCHMARK):** Pack v35 best (`2W/3M`, 3-phase morph `M1-Renew`/`M2-DblTap`/`M3-Saw`) kept intact for direct comparison.
* **6 Verified Bug Fixes Live in `v1.3.12` Build 18:** Zero `2–4×/s` notification bar flapping, `15s` `SimPrefs` XML debounce, off-UI-thread mark capture, non-blocking `RawUdpRelay` (`129µs`), aligned `10s` histogram rollover + real watchdog + `0x3fff` fragment mask + Go-side IP anonymization, and pack-scoped telemetry keying.

---

## 6. NEXT-STEP GAME PLAN (PATH A LIVE → PATH B `v1.3.13` ONLY IF APPROVED!)

1. **Right Now (Path A — LIVE):** User tests **Pack v36** (`#10`, `#9`, `#6`, `#5` vs `#7` benchmark) and uploads live reports (`#176+`).
2. **Audit `#176+` Reports First:** Check whether tight `<=184ms` gaps + strict `32–55B` BiDir bring back early Pack v8 raw strength AND whether they still fade after 60s–4min (`0–60s` vs `60–120s` vs `2–4min` vs `4min+`, fast vs slow servers).
3. **Path B (`v1.3.13` APK — ONLY AFTER Pack v36 results & user approval, using Chat 2 Peer Challenger!):**
   * **Auto-Quiet / Respawn Shrink:** Automatically detect quiet/respawn (`<60B` ~88%, no `>=85B` for ~1s) and drop loss to `~5–8%` so the game's smoother shrinks back down between fights (zero manual pausing, never 0% naked).
   * **Instant `<20ms` 1-Packet Snap Into Full Power:** User explicitly liked this idea — on packet #1 of combat (`>=85B`/`>130B` Up or Down burst), pass packet #1 clean (`+0ms`) and immediately snap into tight-gap `maxCln <= 184ms` full power held `4–5s`, keeping rolling `L60` low (`~18–22%`).
   * **Fix Sensor #4 Go Bugs:** Track real `45B/46B` echo packets (not `50B`) and fix `React Srv` window overwrite/rollover math (`impairment.go:660-696`).

---

## 7. TWO-CHAT SYSTEM OPERATING GUIDE (SELF-CONTAINED — WORKS ON ANY ACCOUNT!)

We run a **Two-Chat Boss + Independent Peer Challenger** workflow on `cgfxxxnjft/game-net-qa`:
* **Chat 1 (You — Boss / Strategist / Hostile Auditor / Release Publisher):**
  * Pulls live Issue `#1` reports via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`, runs Python forensics, talks with the user in plain everyday English, writes focused briefs to `handoff/CHAT2_TASK.md`, independently audits Chat 2's code & re-runs tests (plus mandatory Fresh-Eyes `flash` subagent audit), builds/signs APKs (`./gradlew clean` + `verify_apk.sh`), and is the **ONLY** chat allowed to push to `origin/releases`!
  * Updates `handoff/01`, `handoff/02`, `handoff/03` on `main` in the background whenever important user notes, test results, or releases happen.
* **Chat 2 (Independent Peer Challenger & Heavy Go/Kotlin Engineer):**
  * **MUST be opened inside the same Antigravity Project** (otherwise `git push origin main` gets HTTP 403!).
  * Works on **`main` ONLY** — NEVER pushes to `origin/releases`, NEVER signs/publishes APKs, NEVER touches `field-net-sim`!
  * Explicitly ordered to **tear apart Chat 1's plan**, audit live Issue `#1` logs independently, implement & `-race`/Gradle test Go & Kotlin upgrades in **bite-sized turns**, write receipts to `handoff/CHAT2_RESULT.md`, push `main`, and return a **short 4-line summary** for the user to paste back to Chat 1!

### Ready-to-Use Short Launch Prompt for Chat 2 (After Chat 1 Writes `handoff/CHAT2_TASK.md`):
```text
You are Chat 2 (Independent Peer Challenger & Heavy Go/Kotlin Netcode Engineer) for `/home/antigravity/cgfxxxnjft/game-net-qa`. First run `git pull --rebase origin main` and read `handoff/CHAT2_TASK.md` + `handoff/01_NEW_CHAT_LAUNCH_PROMPT.md` (do NOT read old Dec 23 GEMINI_PACK files). Hard rules: NEVER touch `field-net-sim`, NEVER push to `origin/releases`, NEVER sign/publish APKs, NEVER print/commit secrets or real IPs/ports. Independently audit the latest Issue #1 reports, ruthlessly challenge Chat 1's plan, build and verify your solution with `go test -race`, `./gradlew testReleaseUnitTest`, and `bash verify_pack.sh` (split heavy work across turns if needed to avoid timeouts), write full receipts to `handoff/CHAT2_RESULT.md`, push `main`, and give me a short 4-line summary to paste back to Chat 1.
```

---

## 8. IMMEDIATE FIRST STEPS FOR THE NEW CHAT 1

1. Run `git pull --rebase origin main` and check `git log --oneline -5`.
2. Run `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"` to pull any **new `Pack v36` reports (`#176+`)**!
3. Run Python forensics on `#176+` (`maxCln <= 200ms` vs `>= 300ms`, elapsed-time fade buckets `0–60s / 60–120s / 2–4min / 4min+`, fast `<36ms` vs slow `>=36ms` servers, and slot-by-slot `#10 / #9 / #6 / #5 / #7` raw `WORKED / MELTED` counts).
4. Report straight up in super-simple everyday English with exact raw counts and zero hype — and if Pack v36 still fades past 60s–4min, propose launching **Path B (`v1.3.13` APK)** with Chat 2 once the user gives the green light!
