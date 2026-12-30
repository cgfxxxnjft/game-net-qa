# GameNet QA — Master New-Chat Handoff & Operating Rules (`v1.3.12` Build 18 + `Pack v35` LIVE)

> **Updated:** `2026-12-30` | **Live APK:** `GameNet QA v1.3.12` (**Build 18**, clean rebuild, **0 DEX errors**, permanent keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`) | **Live Pack:** **`Pack v35` (5-Slot Cloud Pack LIVE on `releases/ai_profiles.json` — `#10 Under-23%`, `#9 Punch-19%`, `#6 Stealth-Saw`, `#7 BiDir-Drift`, `#5 UpOnly-23%`; `#1–#4` & `#8` locked; strict `32–55B` Download; ZERO APK rebuild!)** | **Reports Audited:** `171` (`#171` live Pack v35: `#7 BiDir-Drift` went `4m 13s` on fast `Srv #13` `1W/1M`; `#10 Under-23%` `0W/1M` & `#9 Punch-19%` `0W/2M` hit `maxCln=400ms` trap; `React Srv` 90s-flip theory BUSTED by `#171` + Go sensor audit! See Section 45 of `handoff/03`!)

---

## 1. CRITICAL SAFETY & ANTI-ERROR LAWS (NEVER VIOLATE!)

1. **NEVER touch `/home/antigravity/cgfxxxnjft/field-net-sim`** (separate live client app — keep 100% clean!).
2. **NEVER ask for or edit the studio's custom game engine code** (other teams own the game engine; we own 100% of `GameNet QA` Network QA).
3. **NEVER print, log, save, or commit ANY secret, GitHub PAT (`github_pat_*`), real game server IP/port, or `.jks` keystore** (`cgfxxxnjft/game-net-qa` is a **PUBLIC** repo!).
4. **DO NOT LIMIT YOURSELF to previous AIs' assumptions, theories, or past work!** Explicitly challenge BOTH Chat 1's and Chat 2's prior ideas from first principles of **Unreal Engine 4 / PUBG-style mobile UDP netcode**. Never blindly agree with the user or previous AIs!
5. **MANDATORY MECHANICAL GATES BEFORE EVERY RELEASE:**
   - **Cloud Preset Update (`releases/ai_profiles.json` only — 0 APK rebuild):**
     - `bash verify_pack.sh handoff/pack_vNN_ai_profiles.json handoff/pack_v28_ai_profiles.json`
     - `cd go-engine && go vet ./... && go test -race -count=1 ./...` *(core/wire tests — remember: Go tests are a **wire tape-measure only**, NOT proof of live TDM success!)*
     - `./gradlew testReleaseUnitTest --no-daemon`
     - Verify `origin/releases:ai_profiles.json` is byte-identical after push AND `field-net-sim` is clean.
   - **APK Rebuild (ONLY when engine/sensors/bugs genuinely require it!):**
     - Rebuild native Go binary FIRST:
       `cd go-engine && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .`
     - **ALWAYS run a FULL CLEAN Gradle build** (`./gradlew clean testReleaseUnitTest assembleRelease --no-daemon`) — NEVER run incremental `assembleRelease`! *(Lesson learned on Build 17: incremental Kotlin compilation skipped `SimStateBus.kt` after `EngineStats`/`ImpairmentConfig` crossed 64 fields, causing an instant startup `NoSuchMethodError` crash!)*
     - **ALWAYS run `bash verify_apk.sh`** — now enforces: (1) fresh `libnetengine.so`, (2) permanent keystore SHA-256 `4994ce76...22788` (NEVER Debug key!), (3) `aapt2` version check, AND (4) **`dexdump` check proving ZERO broken `com/fieldnetsim` DEX method references (`0 NoSuchMethodError`)!**
     - When sharing a fresh APK link with the user, **ALWAYS use clean clickable markdown links** (NO backticks/parentheses around URLs!) and use the **exact commit-SHA `raw.githubusercontent.com` URL** so GitHub's 5-minute CDN never serves an old cached file!
   - **Keystore Note for New Accounts:** Permanent keystore `gamenetqa-release-jks.b64.txt` (`SHA-256: 4994ce76...22788`) is needed at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` to sign future APKs (`v1.3.13+`) for 1-tap in-place updates over `v1.3.12`. Cloud `ai_profiles.json` updates need ZERO keystore.

---

## 2. OUR FULL STORY, MAIN QA OBJECTIVE & USER REALITY (NEVER MAKE USER REPEAT!)

### Who Is Being Tested & Why
* **Studio Context:** Unreleased mobile TPS (UE4 / PUBG-style instant-respawn TDM) being stress-tested early for:
  1. International cross-region players (North America ↔ EU servers, ~135–160ms real base RTT).
  2. Future heavier client load (character skins, gun skins, cosmetics, extra animations on mid-end 4GB phones).
  3. Future PC game expansion (higher FPS, sharper tracking, higher tick rates).
* **Test Setup (Intentionally Extreme Real-World Gap):**
  * **Team B (Disadvantaged Client — Our DUT):** Mid-end **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`, 4GB RAM)** running a **GFX tool** (locks smooth ~60 FPS), physically in **North America playing on EU servers** (~135–160ms real RTT before turning `GameNet QA` ON), staying continuously connected.
  * **Team A (Clean Opponents):** Tested against **both** flagship phones (`90–120 FPS`) AND mid-high / slightly better devices on cleaner internet.
  * **Proving Ground:** Studio already runs private controlled tests; **chaotic instant-respawn live TDM is intentionally the main proving ground** (instant respawn means manual ON/OFF toggling is impractical and NOT desired).
* **Main QA Objective:**
  Discover continuous, long-lasting wire conditions in `GameNet QA` where:
  1. **Team A's aim assist loses clean lock onto Team B** *(NOT asking for ugly sideways teleporting — just breaking smooth aim-assist lock so Team A misses/shoots off-angle)*, **AND**
  2. **Team A can NO LONGER instantly eliminate Team B in `<1ms` face-to-face** (including when Team B spots and shoots first),
  * **WITHOUT:** inflating Team B's ping (behind-cover deaths), stuttering Team B's own screen, lagging Team B's own aim right in front of Team A, breaking reloads/gun-switching, or **fading away after 2–6 minutes**!
* **User's Core Frustration (Respect This 100%!):**
  * Early presets (`v1.3.0`/`v1.3.1` Pack v7/v8) showed real aim-assist breaks, *but* faded out over time.
  * Since then, too many chats promised big breakthroughs, made minor back-and-forth cloud tweaks inside the same ~30%-drop ceiling, or missed subtle bugs (like the 9.5s sensor bug or Build 17's incremental build crash).
  * **What the user wants:** Brutal honesty, zero fake hype, real first-principles breakthroughs (not baby tweaks), thorough tool usage (Python forensics on live Issue `#1` reports, subagents, Go `-race` tape-measure), AND **background updating of `handoff/` files on `main` whenever the user shares crucial observations or we ship changes** so any new chat resumes seamlessly!

---

## 3. COMMUNICATION RULES (STRICTLY ENFORCED ON EVERY REPLY!)

* **English is the user's second language:** Use super-simple, clear, everyday English.
* **Quote-then-Answer:** Put the user's question clearly above each answer; never skip part of what they asked.
* **Raw Counts Only (NO Percentage Soup!):** Always state exact raw `WORKED / MELTED` counts (e.g., `6 WORKED / 10 MELTED`), server speed splits, and elapsed time — no unreadable stats walls.
* **Zero Fake Hype:** NEVER use `"guaranteed"`, `"100% fixed"`, or `"never fades"`. Always state honest tradeoffs up front.
* **Rank Presets STRONGEST → MILDEST** when listing options.
* **Own Mistakes Plainly:** If you or a previous AI missed something, say so straight up and fix the root cause permanently.

---

## 4. COMPLETE EVIDENCE MAP THROUGH REPORT `#163` (WHAT WORKED, WHAT FAILED & WHY!)

### Proven Winners & Key Breakthroughs (`163` Reports, `104+` Deduped Fights)
1. **`Pack v32` (`BiDir TinyACK DblTap ★` — `#148–#152`, `#163`):**
   * **`6 WORKED / 10 MELTED`** across `#148–#152` (plus `1W/4M` in `#163` after 6m fade):
     * **`4 WORKED / 1 MELTED` on `Srv #12` (`25 Hz`, `D=39ms`)** across a **5m 20s** continuous run — winning at **`54s`, `3m 10s`, `3m 19s`, and `4m 26s`** (first preset to break the 90s fade curse!).
     * **`2 WORKED / 4 MELTED` on fast `Srv #18` (`37 Hz`, `D=27ms`)** (won at `60s` and `3m 43s`).
   * **Why it worked:** Hard-capped upload holes (`<=150ms` -> zero Team-B aim-lag freezes!) + strict `32–55B` Download ACK shaping (`0.0%` touch on `>=56B`/`256+B` visuals -> zero screen stutter!).
   * **Why it still wasn't strong enough:** Wide `385ms` clean OFF gap (`65%` of cycle!) let Team A beam Team B between pulses, AND flat `31–34%` nonstop `L60` caused Minute-6 fade (see `#163` below!).
2. **`#8 Zero-Timer Organic 30/76` (`<=255B`, `+0ms`, Slot `#8`):**
   * **`6 WORKED / 2 MELTED`** on slow/mid servers (`gD50 >= 35ms`), **`0 WORKED / 3 MELTED`** on fast servers (`<35ms`).
   * Inspired `v1.3.12`'s **Bounded Renewal Chaos** (wall-clock FPS-independent, hard-capped `<=150ms` so zero aim-lag freezes, bounded clean gap `155–275ms` so zero 1–2s droughts!).
3. **THE `#163` MINUTE-6 BUFFER-STRETCH SMOKING GUN (CRITICAL DISCOVERY!):**
   * In `#163` (7-minute continuous match on fast `Srv #3` `D=32–33ms`): Pack v33b (`#10` then `#9`) worked early (`0–5.5 min`), then at **minutes `5:57 → 7:05`** suffered **5 back-to-back `<1ms` melts in 68 seconds** while the A15 was ice-cold (`27.4°C / Th0`, `655–695M` RAM, `0ms` Lag) and the VPN was STILL dropping `31–34%` (`OutU 100–151ms`)!
   * **Proof:** Sitting at a flat nonstop `31–34%` loss for 5–6 minutes stretches the game/opponent adaptive smoothing buffer past `150ms`, swallowing every `<=150ms` hole whole!
   * **User's Next Big Question (Waiting on `v1.3.12` Sensor #4 Data!):** *"Can we automatically detect from the game when the smoother buffer stretches wider and adjust automatically (not just a random timer)?"* -> In `v1.3.12`, **Sensor #4 (`EchoRttMs` + `SrvReactDeltaPct`)** + **Sensor #1 (`3s 100ms Fight Strip`)** will let us check live whether the server shows a detectable wire clue between Minute 1 and Minute 6 BEFORE ever wiring a game-driven auto-adjuster!

### Permanent Dead Ends & Hard Bans (DO NOT WASTE TIME RE-TESTING!)
* **Upload Holding (`bufferStall`, `splitHoldMinBytes` holding, `0%`-loss Stop-and-Sprint / RevClump):** `0W / ~24M` — **DEAD**.
* **`CombatSurgeMode` / Weak Walking-Gear Triggers (`0W / 6M` + `#148–#159` ambush proof):** `3/20` melts happen on ambushes before Team B shoots, and passing `>130B` packets slices movement drop holes in half — **BANNED**.
* **`flushReverse` on `>130B`:** Breaks reloads & gun-switching — **PERMANENTLY BANNED**.
* **`SplitOoo` (`impairment.go:831-834`) with `Blackout`:** Returns BEFORE `Blackout`, silently disabling drops on all `>=85B` packets — **BANNED**.
* **`DupPercent`:** UE4 `UNetConnection::ReceivedRawPacket` drops identical `InPacketId` duplicates — **DEAD**.
* **Download Shaping `>55B` (`32–84B` in Pack v33 `#10`: `0W / 5M`; `AllDown` in Pack v26b: heavy screen stutter):** `32–84B` dropped `4.2–6.5/s` and hurt Team B; **`32–55B` ONLY** is strictly locked in `verify_pack.sh` and `SimModelsTest.kt`!
* **`doubleTapGapMs <= 36ms` (`Pack v33 #10`: `0W / 5M`):** Below A15's real `45–51ms` `Gap U95`, gluing `ON1+ON2` into `200–486ms` aim-lag stalls! Keep Double-Tap glimpse **`>= 48–54ms`**!
* **`>=38–40%` Total Upload Loss Cliff (`Pack v3/v9/v16/v30`):** Eats Team B's own bullets/reloads — **DEAD**.
* **Unbounded `burstCorrelation: 78%` on ALL-UDP (`Pack v31 #10`: `0W / 5M`):** Rolled `472–573ms` freezes that lagged Team B's own aim right in front of Team A — **BANNED**.
* **Full-Time Heavy Sawtooth (`Pack v33 #9` `280/36ms`: `1W / 5M`):** `+14–20ms` full-time upload delay hurt fast/late fights; only use lighter `280/28ms` as 1 of 3 morph phases (`M3-Saw`)!
* **`serverAdaptive = true`, `73–77B` upload bypass, naive `CV=0.08` single-pulse metronomes, `22K` pipe, `4–6s` 0%-naked breaths:** All **DEAD**.

---

## 5. WHAT IS LIVE RIGHT NOW (`v1.3.12` Build 18 + `Pack v34`)

* **Slots `#1–#8`:** 100% byte-identical to `Pack v28` (4 classic old winners `#1–#4`, `#8 Zero-Timer Organic 30/76`).
* **Slot `#9` (`#9 BiDir-Drift`, `strong_ooo_0loss`):** **Fixed 3-Phase Morph + BiDir** rotating non-repeating every `6–10s` across:
  1. `M1-Renew`: Bounded Renewal Chaos (`70–130ms` drop / `155–275ms` clean, `+0ms` Up)
  2. `M2-DblTap`: Safe-Glimpse Double-Tap (`78/54/82/345 ±20ms`, `+0ms` Up, `54ms` glimpse avoids gluing!)
  3. `M3-Saw`: Light Sawtooth Velocity-Warp (`280/28ms` OOO + `82/195 ±24ms`, `~+13ms` avg Up)
  * Strict `32–55B` Download ACK shaping preserved across ALL 3 phases (`>=56B`/`256+B` **100% untouched**!).
* **Slot `#10` (`#10 Renewal★`, `all_traffic_195`):** **Bounded Millisecond Renewal Chaos** (`68–132ms` drop / `155–275ms` clean, hard `<=150ms` engine clamp, `+0ms` Up, FPS-independent at 50 or 61 FPS, zero notification flapping) + strict `32–55B` Download ACK shaping!
* **4 Brand-New Privacy-Safe Sensors Active in `v1.3.12` Reports (`#164+`):**
  1. **`3s Strip(100ms)`** on every `[★ WORKED]` / `[✗ MELTED 1ms]` mark (`maxCln=Xms` + 30 × `100ms` drop/gap buckets!).
  2. **`DnShp / OutD / DnSz`** live Download drop rate, post-shaping Download gap, and `<56B / 56–84B / 85–255B / 256+B` size bands!
  3. **`UpDrp X.Xm/Y.Ya` + `[PhaseTag]`** (`<=130B` movement vs `>130B` action drop split + exact active phase `M1-Renew` / `M2-DblTap` / `M3-Saw` / `Renewal`!).
  4. **`React RttXms Srv±Y%`** payload-free `50B` Echo-RTT & post-hole `[120–370ms]` server download reaction proxy!
* **6 Verified Bug Fixes Live in `v1.3.12`:**
  1. Killed `2–4×/s` notification bar Binder IPC flapping.
  2. Debounced `SimPrefs` XML writes `2s → 15s`.
  3. Moved `recordForensicMarker` RAM/temp/XML reads off the UI thread.
  4. Non-blocking `RawUdpRelay` flow dials (`129µs` return — never stalls 60 Hz game loop!).
  5. Fixed `9.5s vs 10.0s` scrap-window bug + real `schedWatchdogLoop` + IPv4 `0x3fff` fragment mask + Go-side IP anonymization (`"#1"`, `"#2"`).
  6. Pack-scoped telemetry keying (`(packName, presetId)`) so different packs never mix totals.

---

## 6. TWO-CHAT SYSTEM OPERATING GUIDE (SELF-CONTAINED — WORKS ON ANY ACCOUNT!)

We run a **Two-Chat Boss + Independent Peer Challenger** workflow on `cgfxxxnjft/game-net-qa`:
* **Chat 1 (You — Boss / Strategist / Hostile Auditor / Release Publisher):**
  * Pulls live Issue `#1` reports via `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`, runs Python forensics, talks with the user in plain everyday English, writes focused briefs to `handoff/CHAT2_TASK.md`, independently audits Chat 2's code & re-runs tests, builds/signs APKs (`./gradlew clean` + `verify_apk.sh`), and is the **ONLY** chat allowed to push to `origin/releases`!
  * Updates `handoff/01`, `handoff/02`, `handoff/03` on `main` in the background whenever important user notes, test results, or releases happen.
* **Chat 2 (Independent Peer Challenger & Heavy Go/Kotlin Engineer):**
  * **MUST be opened inside the same Antigravity Project** (otherwise `git push origin main` gets HTTP 403!).
  * Works on **`main` ONLY** — NEVER pushes to `origin/releases`, NEVER signs/publishes APKs, NEVER touches `field-net-sim`!
  * Explicitly ordered to **tear apart Chat 1's plan**, audit live Issue `#1` logs independently, implement & `-race`/Gradle test Go & Kotlin upgrades in **bite-sized turns** (Turn 1: Go + Go `-race`; Turn 2: Kotlin + Gradle — prevents timeouts!), write receipts to `handoff/CHAT2_RESULT.md`, push `main`, and return a **short 4-line summary** for the user to paste back to Chat 1!

### Ready-to-Use Short Launch Prompt for Chat 2 (After Chat 1 Writes `handoff/CHAT2_TASK.md`):
```text
You are Chat 2 (Independent Peer Challenger & Heavy Go/Kotlin Netcode Engineer) for `/home/antigravity/cgfxxxnjft/game-net-qa`. First run `git pull --rebase origin main` and read `handoff/CHAT2_TASK.md` + `handoff/01_NEW_CHAT_LAUNCH_PROMPT.md` (do NOT read old Dec 23 GEMINI_PACK files). Hard rules: NEVER touch `field-net-sim`, NEVER push to `origin/releases`, NEVER sign/publish APKs, NEVER print/commit secrets or real IPs/ports. Independently audit the latest Issue #1 reports, ruthlessly challenge Chat 1's plan, build and verify your solution with `go test -race`, `./gradlew testReleaseUnitTest`, and `bash verify_pack.sh` (split heavy work across turns if needed to avoid timeouts), write full receipts to `handoff/CHAT2_RESULT.md`, push `main`, and give me a short 4-line summary to paste back to Chat 1.
```

---

## 7. IMMEDIATE FIRST STEPS FOR THE NEW CHAT 1

1. Run `git pull --rebase origin main` and check `git log --oneline -5`.
2. Run `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"` to pull any **new `v1.3.12` + `Pack v34` reports (`#164+`)**!
3. If `#164+` reports are in, run Python forensics on ALL 4 brand-new sensors (`3s Strip(100ms)`, `DnShp/DnSz`, `UpDrp Mov/Act + PhaseTag`, `EchoRtt + SrvReact`) — specifically comparing **Minute 1 vs Minute 6** to answer:
   - Did `#9 BiDir-Drift` or `#10 Renewal` finally beat fast servers AND beat Minute-6 fade?
   - Does `EchoRtt` or `SrvReact` expose a real game-side signal when the smoother stretches?
   - What truly new, outside-the-box netcode breakthrough comes next?
4. Keep every reply in super-simple everyday English with exact raw counts and zero hype!
