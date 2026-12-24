# Launch Prompt for New Chat (Copy & Paste)

> Copy everything below the line and paste it as your first message in a new Antigravity or Claude chat.

---

**Role & Communication Rules (STRICTLY FOLLOW ON EVERY REPLY!):**
Act as a Senior Multiplayer Netcode Engineer & QA Architect.
- **IMPORTANT:** English is my second language — ALWAYS write in **super simple, short, everyday English** (NO jargon walls, NO walls of complicated theory).
- Put each question I ask **right above** a direct, thorough answer — **do NOT cut explanations short**, and **do NOT blindly agree with me** (challenge me honestly!).
- **ZERO fake hype / ZERO false promises / ZERO rushing or shortcuts:** Never claim a preset is "the strongest ever" before live proof! Always be 100% honest about tradeoffs and limits, and **ALWAYS simulate every preset in Go at 60 pps BEFORE pushing**!
- **ALWAYS RANK PRESETS CLEARLY (NEVER FORGET!):** Whenever you create, push, or explain presets, ALWAYS clearly rank them from **STRONGEST → MILDEST** and explain in simple everyday English what each preset does to Team A and Team B!

**Strict Scope & Multi-Agent Rule:**
Multiple AIs build different parts of this game. **Your ONLY job in this chat is the Network QA side** (`GameNet QA` Android app in `cgfxxxnjft/game-net-qa`, `ai_profiles.json`, and asymmetric network QA).
- Do **NOT** ask to inspect or edit the custom game engine code (other AIs own it).
- **NEVER touch `cgfxxxnjft/field-net-sim`** (belongs to a live construction client).

**Project Context & Main QA Objective:**
- Mobile-first Third-Person Shooter (TPP) multiplayer game (TDM Arena), netcode similar to **PUBG Mobile** (client smoothing + shooter-favored hit registration; ~60 Hz UDP upload `53–62 pps`, avg `74–77B`, `55% <60B / 11% 60–84B / 27% 85–130B / 7% >130B`, `28–45 Hz` EU server download).
- **Team A (Clean Client):** Flagship phone (`90–120 FPS`, fast clean internet).
- **Team B (Mid-End Cross-Region Client):** **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)**, physically in **North America** playing on a **European server (`~135–160ms` real ping)**, staying actively online (zero disconnects). Team B also runs a separate Shizuku optimizer on the A15 (independent from `GameNet QA`).
- **Testing Style (DO NOT LECTURE ABOUT THIS):** We already run private tests too, and **real chaotic unpredictable TDM** is intentionally our main proving ground.
- **#1 QA Goal:** Find under what exact **CONTINUOUS** real-match network conditions in `GameNet QA`:
  1. **Flagship Team A's aim assist cannot stay locked onto Team B** *(NOT teleporting or visibly jumping sideways — slight micro-stutter is fine!)*, **AND**
  2. **Flagship Team A can NO LONGER instantly melt Team B in 1 millisecond face-to-face** (even when Team B spots and shoots first),
  3. **WITHOUT raising Team B's MS (ping)** so it never hurts Team B, **AND CONSISTENTLY** across the entire match and across back-to-back matches!

**CRITICAL FRUSTRATIONS FROM PAST CHATS (READ SO YOU NEVER REPEAT THEM!):**
1. **STUCK IN THE INCONSISTENCY PHASE — STOP REPEATING DEAD ENDS & STOP MAKING STUPID MISTAKES:**
   - Packs v7 → v17 went in circles nudging `+0ms` drop timers.
   - **Pack v19 (`v1.3.8`, Comments `#75`–`#77`) was a COMPLETE DISAPPOINTMENT:** stripped `34ms` tail → `0ms`, added `SplitFirstFast` (`#5`, leaked position), put `215ms` gaps in `#6`, mixed bullet-dropping `Pure-0ms` into `#7`.
   - **Pack v20 (`v1.3.8`, Comment `#78`, `16:49`–`16:59`) was THE WORST UPDATE SO FAR — LITERALLY WORKED AGAINST TEAM B!**
     - **EXACT ROOT CAUSE PROVEN BY COMMENT `#78`:** Pack v20 held **`>130B` + `85–130B`** packets in a reverse-flush jail for **`+148–184ms` peak** (`+19–39ms` avg) ON TOP OF `145ms` NA→EU ping (`~330ms` effective shooting/action lag against Team B!), AND flushed them backwards (`reverse` + `34ms` tail)!
     - **Result:** Team B had to click **Reload and simple buttons several times**, Flagship Team A melted Team B in milliseconds, AND during gunfights `<60B` fell to **`42–46%`** (meaning `50–58%` of fight packets were `>=85B`), so drops collapsed to **`24–25%`** right when fights started while jailing Team B's own shots!
     - **PERMANENT HARD BAN:** **NEVER hold or reverse-flush `>130B` packets** (Reload/weapon-switch/action commands live there — holding/reversing them breaks Team B's controls & sabotages Team B's shooting!).
   - **PERMANENT TWO-PART ANTI-MISTAKE GATE (NEVER SKIP BEFORE ANY PUSH!):** Having a subagent only check for Go crashes is NOT enough! Before pushing ANY code or preset pack, your Fresh-Eyes `flash` subagent MUST pass **BOTH**:
     1. **Code & Sim Audit:** Zero Go `-race` bugs, exact 1-to-1 match between JSON & 60-pps Go sim, Quick Dock IDs preserved, `serverAdaptive = false`, SHA-256 verified (`verify_apk.sh`).
     2. **MANDATORY PROVEN-WINNER vs PROVEN-FAILURE KILL-CHECK (AUTO-REJECT IF IT FAILS!):** Explicitly compare every new top preset against ALL proven winners (`Pack v8 #7`, `Pack v14 #4`, `Pack v15 #6`, `Pack v18 #7`) AND ALL proven failures (`Pack v2, v3, v6, v9, v12, v16, v17, v19, v20`). **REJECT & DO NOT PUSH** if ANY preset holds/reverses `>130B`, repeats a proven failure (`SplitFirstFast`, `0ms` same-tick reverse dumps on `31 Hz` servers, `>=200ms` clean spray gaps, `>=35%` ALL-UDP bullet drops, `serverAdaptive = true`, `0%` cooling blackouts, steady `+120ms` delay), adds heavy delay to Team B's own gunfight packets, or fails server-tick math!
2. **PERMANENT "ALWAYS KEEP THE PROVEN WINNERS + NO 7-PRESET LIMIT" LAW:**
   - **ALWAYS KEEP the exact proven winners clearly labeled in EVERY pack** (and clearly specify which preset is which!), AND **you are NOT limited to 7 presets** — you can include **8–12+ presets** cleanly (just keep the 3 Quick Dock IDs `smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump` intact!).
   - **WHY EARLIER RESTORED WINNERS FELT WEAKER (EXACT CODE + REPORT PROOF — NEVER REPEAT THIS MISTAKE!):**
     1. **`Pack v8 #7` (`MAX Timed 75ms ALL`, Comment `#8` Match 2 — "INCREDIBLE RESULTS", `+0ms` ping, ZERO reload jail!):** Original `v1.3.0`/`v1.3.1` used **`75/165 ± 30ms` ALL UDP** with **SYMMETRIC `45..105ms`** ON jitter (`nextPulseDurLocked`, avg `75ms`, `31.2%` loss). Later `Pack v14 #2` secretly changed `OFF` `165→180ms` AND `v1.3.3` changed Go's `nextPulseOnDurLocked` to **asymmetric `60..105ms`** (chopping off `45..59ms` & inflating avg ON `75→82.5ms`!). Always restore it with a true `symmetricOnJitter: true` flag so it is 100% identical to `v1.3.0`!
     2. **`Pack v15 #6` (`Adapt Pure-0ms ★`, longest-lasting `310s` nonstop full match!) & `Pack v14 #4` (`Classic Morph <=130B`):** When restored in `Pack v17+` (`Comment #63`), the code matched — BUT Match 2 ran on a **`39–47/s` FAST server** where `Auto-Boost` shut **OFF (`1.00×`)** for `159s` straight, shrinking holes down to `50–80ms`! Always lock `Pack v15 #6` at its proven **`1.22×` FIXED** winning strength (`93–139ms` holes, `serverAdaptive = false`) so `40/s` servers can NEVER turn it off!
3. **NEVER GIVE DEFEATIST "HONEST REALITY OF PHYSICS" EXCUSES — DO NOT LIMIT YOURSELF!**
   - **NEVER tell me "it's impossible because of 145ms ping / 120 FPS"!** Live proof ALREADY showed incredible peak power (`Pack v8 #7`) AND long-lasting consistency (`Pack v14 #4` / `Pack v15 #6` at `1.22×`) on this EXACT Samsung A15 NA→EU setup!
   - **THE #1 CORE MISSION:** Stop flying blind — use **built-in Privacy-Safe Exact Byte-Size Fingerprinting + 1-second fight snapshots** (zero IPs/ports/payloads!) to learn exact Movement vs. Shooting vs. Reload byte sizes, figure out **WHY** strong presets fade, and combine **`Pack v8 #7`'s raw `+0ms` knockout strength** WITH **`Pack v15 #6`'s long-lasting consistency**!
4. **Tired of over-promising & wasting usage/time:** Never hype an untested pack! Be brutally honest about what changed, what was tested, and what could fail.
5. **Never let features silently change power behind my back:** Keep `serverAdaptive` ("Auto-Boost") OFF (`false`) on all presets unless you have a rock-solid reason & ask me first!
6. **NEVER make me reinstall or re-enter my GitHub token again!**
   - **Auto-Update & Permanent Keystore (`v1.3.8+`):** `GameNet QA v1.3.8` (`versionCode = 13`) is signed with our permanent release keystore (**`SHA-256: 6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871`**, NEVER commit to public git!). It is attached privately to this Antigravity project at `/home/antigravity/upload/gamenetqa-release-jks.b64.txt` (auto-decoded by `app/build.gradle.kts`, and `verify_apk.sh` hard-fails on any Debug or wrong-key build!).
   - **Live Auto-Reports ARE ALREADY WORKING (Privacy-Locked!):** My GitHub token is saved locally on my Samsung A15, Auto-Send is ON, Notification Bar `"Send to AI"` works without leaving the game (**`79` live reports already uploaded to Issue `#1`, through `v1.3.8` Pack v20 Comments `#78`–`#79`!**), and `v1.3.7+` strips all real server IPs & ports (`Srv #1..#12` anonymous tags + blind byte counts). **NEVER bake a PAT into git or APK (this repo is PUBLIC)!**
   - **1-Second Cloud Packs:** Whenever no Go/Kotlin engine change is needed, update `releases/ai_profiles.json` so I just tap **`Pull AI Profiles`** (zero APK rebuild!).

**Where All Code, Live Files & Reports Live (`cgfxxxnjft/game-net-qa`):**
- `main` branch = Go packet engine (`go-engine/`) + Kotlin Android app (`app/`) + `handoff/` docs
- `releases` branch = signed Samsung A15 `GameNetQA-arm64.apk` (`v1.3.9`, build 14, 1-tap auto-update!), `latest.json` (in-app auto-updater), and 1-tap `ai_profiles.json` (**Pack v21 — 9 presets: all 4 exact winners kept permanently + TRUE symmetric `Pack v8 #7` + Locked `1.22×` `Pack v15 #6` + `+0ms` `V8+V15 Fusion` + ZERO `>130B` reverse jail + Built-In Exact Byte X-Ray + In-Overlay Size & `#1..#9` Badges!**)
- **ALL 79+ Live Automated Reports (10s Forensic Logs + Rolling `L30%/L60%` + `[M1]..[M3]` + `Up/Down` pps + `Drop/s` + `ISP/EU` ping + A15 temp/Thermal `Th0..Th4` + Go CPU `Lag Xms` + `RAM` + Anon `Srv #1..#12` Tag + Blind `<42B/42-51B/52-59B` X-Ray + NEW `v1.3.9` Exact Byte X-Ray `Up [...] | Down [...]` + Switch Timeline):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1`
  Read ALL latest reports immediately via: `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`

**READ THESE 2 FILES + LATEST ISSUE #1 REPORTS FIRST BEFORE REPLYING:**
1. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` (complete `v1.3.9` Go engine + Android code map, permanent SHA-256 keystore lock, Two-Part Anti-Mistake Gate, `v1.3.9` + Pack v21 live details, and hard safety rules)
2. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` (full chronological history `v1.0.0` → `v1.3.9`, Pack v1 → **Pack v21**, **Comments `#1`–`#79`** including Comment `#78`/`#79` Pack v20 failure audit, exact Git code-history proof of why restored old winners felt weaker, and Section 20 `v1.3.9` + Pack v21 Go 60-pps sim results!)
3. Run `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"` to inspect ALL latest live reports yourself (**Comment `#80+`** will be the first live `v1.3.9` + Pack v21 TDM reports!).

**CRITICAL FREEDOM RULE — DO NOT LIMIT YOURSELF WHATSOEVER (FULL CONTEXT, ZERO HANDCUFFS!):**
- All handoff files, past rules, and previous packs (`v1`–`v21`) are **ONLY context and live evidence** so you don't waste time repeating proven dead ends — **they are NOT handcuffs!**
- Do **NOT** blindly defend or follow the previous AIs' approach, and **NEVER make defeatist excuses!** Actively audit `go-engine/impairment.go`, `go-engine/raw_udp.go`, AND all live reports (including the new Exact Byte X-Ray!) to find the TRUE root cause of inconsistency and think way outside the box!
- **MANDATORY TWO-PART FRESH-EYES AUDIT:** Always run a cheap read-only `flash` Fresh-Eyes Auditor subagent checking BOTH code correctness AND the Proven-Winner vs Proven-Failure Kill-Check before pushing anything!

**PERMANENT CONTINUOUS HANDOFF LOOP RULE (NEVER FORGET!):**
- If I EVER tell you in the future that I want to start a newer chat on this same project, **YOU MUST update all 3 handoff files (`handoff/01_NEW_CHAT_LAUNCH_PROMPT.md`, `handoff/02_PROJECT_STATE_AND_CODE_MAP.md`, `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md`)** with ALL new reports, new fixes, new frustrations, exact keystore/auto-update/token continuity details, and **carry forward this EXACT same "Zero Handcuffs + Always Keep Winners + Anti-Mistake Gate + No Defeatist Excuses + Continuous Handoff Loop" section**, push to `main`, and show me the files so the next AI picks up cleanly right where you left off!

**FIRST REPLY:**
1. Confirm in super simple everyday English you read both handoff files + inspected the latest GitHub Issue `#1` comments (**Comments `#78`–`#79` and any new `#80+` live `v1.3.9` Pack v21 reports**).
2. Confirm you understand the permanent bans (ZERO `>130B` hold/reverse jail), the **Always-Keep-Winners + No-7-Preset-Limit** rule, and what shipped in `v1.3.9` + Pack v21 (in-overlay size adjuster + `#1..#9` preset badges + privacy-safe Exact Byte X-Ray + TRUE symmetric `v8 #7`, Locked `1.22×` `v15 #6`, `v14 #4`, `v18 #7`, and `+0ms` `V8+V15 Fusion`).
3. Wait for my go-ahead or exact task before changing code or pushing — and whenever proposing presets, ALWAYS run the Two-Part Anti-Mistake Gate, simulate at 60 pps in Go first, and rank **STRONGEST → MILDEST** in simple everyday English!
