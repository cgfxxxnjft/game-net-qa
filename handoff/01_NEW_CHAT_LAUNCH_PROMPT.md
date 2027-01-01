# GameNet QA — Master New-Chat Handoff & Operating Rules (`v1.3.13` Build 19 + `Pack v41` LIVE)

> **Updated:** `2026-12-31` | **Live APK:** **`GameNet QA v1.3.13` (`versionCode: 19`, FULL CLEAN rebuild, `0 DEX errors`, permanent keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`, LIVE on `origin/releases` commit `e46cb71`)** | **Live Pack:** **`Pack v41` (`v1.3.13 Engine Reset — Fight-Burst, 0%-Loss Velocity Whip & Manual Deep-Snap`, built-in + `origin/releases:ai_profiles.json` commit `e46cb71`)** | **Reports Audited:** **`202`** (`#200–#202`: Pack v40 went `1W/3M` on `#10`/`#9` + `1W/1M` on `#8 Organic`; full 197-mark audit `#116–#202` proved ALL nonstop-drop cloud presets combined = `39W/149M`, WORSE than `Normal (Baseline)` = `4W/5M`! Built `v1.3.13` with 3 brand-new Go weapons: `FightBurstMode`, `VelocityWhipMode` [OOO + In-Order], and `HardMaxHoleMs`. Fresh-Eyes audit PASS, `2× go test -race` PASS, `verify_apk.sh` PASS! See Section 51 & 52 of `handoff/03`!)

---

## 1. CRITICAL SAFETY, PRIVACY & ANTI-ERROR GATES (NEVER VIOLATE!)

1. **NEVER edit the studio's custom game engine code** (we own ONLY `GameNet QA` — authorized internal studio Android `VpnService` + Go UDP packet-shaping QA harness).
2. **NEVER print, log, save, or commit ANY secret, GitHub PAT (`github_pat_*`), real game server IP/port, or `.jks` keystore** (`cgfxxxnjft/game-net-qa` is a **PUBLIC** repo!).
3. **DO NOT LIMIT YOURSELF to previous AIs' assumptions, theories, or past work!** Explicitly challenge EVERYTHING prior chats tried — find flaws in our presets and our `v1.3.13` ideas, inspect the real `go-engine/` + `app/` code and live Issue `#1` logs from first principles of **Unreal Engine 4 / PUBG-style mobile UDP netcode**, and propose genuinely stronger solutions! Never blindly agree with the user or previous AIs!
4. **MANDATORY MECHANICAL GATES BEFORE EVERY RELEASE:**
   - **Cloud Preset Update (`releases/ai_profiles.json` only — 0 APK rebuild):**
     - `bash verify_pack.sh handoff/pack_vNN_ai_profiles.json handoff/pack_v28_ai_profiles.json`
     - `cd go-engine && go vet ./... && go test -v -race -count=2 -run TestWireTapeMeasurePackVNN ./...` *(Go tests are a **wire tape-measure only**, NOT proof of live TDM success!)*
     - `./gradlew testReleaseUnitTest --no-daemon`
     - Fresh-Eyes `flash` research subagent audit (code/schema/ban-list/parity + live wire test) BEFORE publishing.
     - Publish ONLY `ai_profiles.json` to `origin/releases` via temporary worktree, verify byte-identical (`cmp -s`) after push.
   - **APK Rebuild (ONLY when engine/sensors/bugs genuinely require it AND user approves!):**
     - Rebuild arm64 Go binary FIRST:
       `cd go-engine && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .`
     - **ALWAYS run a FULL CLEAN Gradle build** (`./gradlew clean testReleaseUnitTest assembleRelease --no-daemon`) — NEVER run incremental `assembleRelease`! *(Build 17 lesson: incremental Kotlin compile skipped `SimStateBus.kt` after `EngineStats`/`ImpairmentConfig` crossed 64 fields -> instant startup `NoSuchMethodError` crash!)*
     - **ALWAYS run `bash verify_apk.sh`** — enforces fresh `libnetengine.so`, permanent keystore `SHA-256: 4994ce76...22788`, `aapt2` version match, and `dexdump` `0 NoSuchMethodError`!
     - When sharing a fresh APK link, **ALWAYS use clean clickable markdown links** (NO backticks/parentheses around URLs) and the **exact commit-SHA `raw.githubusercontent.com` URL** so GitHub's 5-minute CDN never serves a stale APK!
   - **Keystore Note:** Permanent keystore `gamenetqa-release-jks.b64.txt` (`SHA-256: 4994ce76...22788`) is attached at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (`app/build.gradle.kts` auto-decodes it for `v1.3.13+` 1-tap in-place updates). Cloud `ai_profiles.json` updates need ZERO keystore.

---

## 2. STUDIO STORY, MAIN QA OBJECTIVE & COMMUNICATION STYLE

* **Studio Context:** Indie developer studio building an unreleased mobile-first Third-Person Shooter (netcode works closely like **Unreal Engine 4 / PUBG-style instant-respawn TDM**), stress-tested early for cross-region NA↔EU players (`~135–160ms` RTT), heavier future cosmetics on 4GB phones, and eventual PC expansion.
* **Test Setup:**
  * **Team B (DUT):** Mid-end **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`, 4GB RAM)** running a GFX tool (smooth ~60 FPS), physically in **North America playing on EU servers** (`~135–160ms` base RTT), continuously connected.
  * **Team A (Clean Opponents):** Tested against **both** flagship phones (`90–120 FPS`) AND slightly better mid-high devices on cleaner connections.
  * **Proving Ground:** Chaotic instant-respawn live TDM is intentionally the proving ground (manual ON/OFF toggling mid-match is impractical; never tell the user to wait on studio devs or run private rooms).
* **Main QA Objective (Keep EVERY Constraint Below!):**
  Discover continuous, long-lasting UDP wire conditions in `GameNet QA` where:
  1. **Team A's aim assist loses clean lock onto Team B** *(breaking smooth aim-assist lock so shots drift off-angle, NOT ugly sideways teleporting)*, **AND**
  2. **Team A can NO LONGER instantly eliminate Team B in `<1ms` face-to-face** (including when Team B spots and shoots first — early strong presets DID achieve both, proving it IS achievable!),
  * **STRICTLY WITHOUT:** inflating Team B's ping (behind-cover deaths), stuttering Team B's screen, breaking Team B's own aim assist or hit registration ("damage shows on screen without counting"), breaking reloads/gun-switching, or **fading away after 1–6 minutes**!
* **How to Talk to the User:** Simple, clear, everyday English (English is the user's second language). Give exact raw `WORKED / MELTED` counts (no percentage soup, no jargon walls), quote-then-answer their questions directly, rank presets **STRONGEST → MILDEST**, own mistakes plainly, and NEVER hype or promise (`"guaranteed"`, `"100% fixed"`, `"never fades"`). Keep updating `handoff/` on `main` in the background so the user never has to repeat themselves.

---

## 3. COMPLETE VERIFIED EVIDENCE MAP THROUGH REPORT `#199` (PURE DATA — NO BOX-IN!)

### Key Empirical Discoveries Across `199` Reports
1. **STRONG `32–55B` Download BiDir (`DnShp > 3.0/s`, `0ms` Jitter) Is Essential — Cutting to `16%` Caused `0W / 9M` Regression (`#196–#199`):**
   * Across all **`49` tight-gap `v1.3.12` fights (`#168–#199`)**:
     * **`DnShp 0.1–1.5/s`** (Pack v38 & v39 `16%` Download): **`2 WORKED / 20 MELTED`** (Pack v38 `0W/4M` + Pack v39 `0W/5M` = **`0W / 9M`**!)
     * **`DnShp 1.6–3.0/s`**: **`3 WORKED / 10 MELTED`**
     * **`DnShp > 3.0/s`** (Pack v37 strong `38%/68%` Download): **`5 WORKED / 6 MELTED`**
   * **597-Slice Live `<56B` Rate Audit (`#168–#199`):** Median `<56B` Download arrival rate is only **`4.3/s`** (`p25 = 3.1/s`, `p75 = 6.4/s`, `p90 = 8.6/s`). At `16%`, median `DnShp` was `0.7/s` (dead). Even at `38%`, median was `1.6/s` (only crossed `>3/s` on high-`<56B` servers like `Srv #63`!). Lifting strict `32–55B` Download to **`55–62%` (`0ms` jitter, `0%` touch on `>=56B` visuals)** pushes `DnShp` to `~2.4–5.3/s` across BOTH slow and fast servers!
2. **Shrinking Upload ON to `66–70ms` FAILED on Slow Servers (`#199` Post-Mortem):**
   * Pack v39 shrunk `ON` from `82–88ms` down to `66–70ms` (`54–78ms` ON). On slow `41ms` `Srv #8` (`#199`), `54–78ms` only cleared `1.3–1.9` ticks (too weak to break aim assist!), AND because unmodified A15 baseline already has `85–111ms` random frame spikes (`19:35:47 Normal: max 111ms`), `OutUmax` STILL spiked to `144–178ms`! **Do NOT shrink normal ON below `80ms`!**
3. **`maxCln >= 300ms` Clean-Gap Wall (`v1.3.12` `3s Strip(100ms)` sensor):**
   * Whenever a preset opens `>=300ms` clean gaps (`Under23`, `MaxPunch19`, `#8 Organic` on fast servers, wide `385ms` Double-Taps), score on `v1.3.12` is **`0 WORKED / 16 MELTED`** (**ZERO wins**!). Every `v1.3.12` win happened strictly at **`maxCln <= 200ms` (`100–200ms`)**.
4. **Already-Debunked Ideas & Sensor Bugs (Do NOT Waste Time Repeating!):**
   * **Light `10–16%` `32–55B` Download (`DnShp < 1.5/s`):** **`0W / 9M`** in Pack v38/v39 (`2W / 20M` overall).
   * **Short `56–70ms` ON pulses (`Pack v39`):** **`0W / 5M`** on slow `41ms` `Srv #8` (too weak + still leaked `144–178ms` frame-hitch spikes).
   * **Old `v1.3.13` "Two-Tier `145–175ms` punches":** Debunked (`OutUmax >= 140ms` hurts when caused by runaway spikes).
   * **Naive `45B` `EchoRttMs` swap:** Trap (`45B/46B` is `45–55%` of all Upload traffic every ~35ms -> bogus collisions).
   * **Packet-Size "Combat Detection / Auto-Quiet":** Debunked (`>130B` appears in `430/437` = `98%` of 10s slices).
   * **Permanent Dead Ends (`0W`):** Upload holding (`bufferStall`, `0W/~24M`), existing `CombatSurgeMode` (`0W/6M`), Download `>55B` (`32–84B`: `0W/5M`, `AllDown`: heavy stutter), `flushReverse` on `>130B` (breaks reloads), `doubleTapGapMs <= 36ms` (`0W/5M`), `>=38–40%` total Upload loss (eats bullets), unbounded `burstCorrelation: 78%` ALL-UDP (`0W/5M`), `#8 Organic` on fast servers (`0W/9M`), `DupPercent`, `SplitOoo`+`Blackout`, `serverAdaptive`, full-time heavy Sawtooth (`1W/5M`), `4–6s` 0%-naked breaths.

---

## 4. WHAT IS LIVE RIGHT NOW (`v1.3.12` Build 18 + `Pack v40` Cloud Pack)

* **Slots `#1–#4` & `#8`:** Byte-identical to `Pack v28` (4 historical baselines + `#8 Organic 30/76`).
* **5 Active Pack v40 Slots (`symmetricOnJitter=true, downJitterMs=0, bimodalJitter=false, strict 32–55B Download`, ranked STRONGEST → MILDEST; 2× Go `-race` verified `+0.0ms` Up, `maxCln <= 200ms`, `Dn260B/56B=100% clean`, `Dn48B del=0`):**
  1. **`#10 v8+62%★` (`all_traffic_195`):** Proven `82/162 ±26ms ALL UDP` + **Strong `62% / 68%` burst** (`0ms` jit) `32–55B` BiDir.
  2. **`#9 Safe+62%★` (`strong_ooo_0loss`):** Proven Shot-Safe `88/162 ±24ms <=130B` (`0%` `>130B` bullet drop!) + **Strong `62% / 68%` burst** (`0ms` jit) `32–55B` BiDir.
  3. **`#7 Deep94+62★` (`jiggle_clump`, Quick Dock):** Slow-Server Shot-Safe `94/180 ±20ms <=130B` (`ON 74–114ms`, `OFF 160–200ms`, `0%` `>130B` drop!) + **Strong `62% / 68%` burst** (`0ms` jit) `32–55B` BiDir.
  4. **`#6 v8+55%0B★` (`new_deep_wall_130_ctrl`):** `82/162 ±26ms ALL UDP` + **High Scattered `55% / 0%` burst** (`0ms` jit, NO consecutive Download burst chains!) `32–55B` BiDir.
  5. **`#5 v37 #9★` (`new_zero_loss_deep_165`):** **Exact Pack v37 `#9` Benchmark** (`82/162 ±26ms ALL UDP` + `38% / 68%` burst `0ms`-jit `32–55B`, our `4m 55s` `2W/0M` `Srv #63` safety floor).

---

## 5. `v1.3.13` APK BACKLOG (ONLY IF PACK v40 STILL HITS THE `~3W / 7M` CLOUD CEILING & USER APPROVES!)

1. **Zero-Bullet-Drop `>130B` Short In-Order Defer (`<=55ms` cap):** Run full `82–94ms` punch while NEVER dropping `>130B` firing/reload packets (`0.0a/s` bullet loss) and NEVER leaking position mid-blackout during gunfights (strictly in-order, avg ping `+1–3ms`, zero reload breaks).
2. **Steady Target-Rate `32–55B` Download ACK Shaper (`0ms` jitter):** Keep Download ACK drops steady in the `3–5/s` sweet spot across *both* low-`<56B` servers (`Srv #8`, `Srv #72`) and high-`<56B` servers (`Srv #63`).
3. **Runaway Frame-Hitch Cap (`HardMaxHoleMs ~150–160ms`):** Cap runaway `180–250ms+` glued frame-hitch freezes WITHOUT shrinking normal `82–94ms` punches.
4. **Clean Wire Diagnostics:** Replace broken `React Srv` / `50B EchoRtt` with an exact Upload hole histogram + `>130B` held/dropped counter.

---

## 6. ORGANIZED `handoff/` FILE INDEX (`main` Branch)

* **`handoff/01_NEW_CHAT_LAUNCH_PROMPT.md`** — **READ FIRST!** Complete master brief, QA objective, verified evidence through `#199`, live `Pack v40`, and `v1.3.13` backlog.
* **`handoff/02_PROJECT_STATE_AND_CODE_MAP.md`** — Exact live `v1.3.12` + `Pack v40` 10-slot table, full Go/Kotlin code map, keystore, and build/test/publish commands.
* **`handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md`** — Full chronological log (`#1–#199`, Pack v1–v40). **New chats: read ONLY Sections 45–50** to save context!
* **`handoff/claude_code/`** — Standalone streamlined brief (`01_PROJECT_BRIEF_AND_OBJECTIVE.md` + `02_TEST_DATA_AND_WINNERS_SUMMARY.md`).
* **`handoff/pack_v24..pack_v40_ai_profiles.json`** — Exact pack JSON archives (`pack_v40_ai_profiles.json` is LIVE on `releases/ai_profiles.json`).
* **`handoff/GEMINI_PACK_1_*.txt` & `GEMINI_PACK_2_*.txt`** — **OUTDATED Dec 23 dumps — DO NOT read!**

---

## 7. IMMEDIATE FIRST STEPS FOR THE NEW CHAT

1. Run `git pull --rebase origin main` and check `git log --oneline -5`.
2. Pull all live Issue `#1` reports (`#200+` Pack v40 results!) via:
   `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`
3. Run Python forensics on `#200+`:
   - Did restoring `82–94ms` punch + `55–62%` `0ms`-jit `32–55B` Download push `DnShp` above `3.0/s` across slow & fast servers and restore/beat Pack v37?
   - Compare `#10` (`82/162 ALL + 62%/68%`) vs `#6` (`82/162 ALL + 55%/0%`) vs `#9` (`88/162 Safe + 62%/68%`) vs `#7` (`94/180 Safe + 62%/68%`) vs `#5` (exact Pack v37 `#9`).
4. Decide honestly from UE4/PUBG UDP netcode first principles whether Pack v40 broke the cloud ceiling or if it's time to build `v1.3.13` APK (only with user approval!).
