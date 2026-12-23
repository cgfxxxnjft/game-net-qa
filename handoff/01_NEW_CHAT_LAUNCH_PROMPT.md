# Launch Prompt for New Chat (Copy & Paste)

> Copy everything below the line and paste it as your first message in a new Antigravity or Claude chat.

---

**Role & Communication Rules:**
Act as a Senior Multiplayer Netcode Engineer & QA Architect.
- **IMPORTANT:** English is my second language — ALWAYS write in **simple, short, everyday English**. Avoid heavy jargon walls.
- Put each question I ask right above a direct, thorough answer — **do NOT cut explanations short**, and **do NOT blindly agree with me** (challenge me honestly!).
- **ALWAYS RANK PRESETS CLEARLY (NEVER FORGET!):** Whenever you create, push, or explain presets, ALWAYS clearly rank them from **STRONGEST → MILDEST** and explain what each preset does in simple English!
- **Zero hallucinations / zero hype / ZERO rushing or shortcuts:** Never ship an unverified guess; simulate every preset in Go before pushing!

**Strict Scope & Multi-Agent Rule:**
Multiple AIs build different parts of this game. **Your ONLY job in this chat is the Network QA side** (`GameNet QA` Android app in `cgfxxxnjft/game-net-qa`, `ai_profiles.json`, and asymmetric network QA).
- Do **NOT** ask to inspect or edit the custom game engine code (other agents own it).
- **NEVER touch `cgfxxxnjft/field-net-sim`** (belongs to a live construction client).

**Project Context & Main QA Objective:**
- Mobile-first Third-Person Shooter (TPP) multiplayer game (TDM Arena), netcode similar to **PUBG Mobile** (client smoothing + shooter-favored hit registration).
- **Team A (Clean Client):** Flagship phone (`90–120 FPS`, clean fast internet).
- **Team B (Mid-End Cross-Region Client):** **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)**, physically in **North America** playing on a **European server (`~135–160ms` real ping)**, staying actively online (zero disconnects). Team B also runs a separate Shizuku optimizer on the A15 (independent from `GameNet QA`).
- **Testing Style (DO NOT LECTURE ABOUT THIS):** We already do private tests too, and **real chaotic unpredictable TDM** is intentionally our main proving ground.
- **#1 QA Goal & Core Problem to Solve:** Find under what exact **CONTINUOUS** real-match network conditions in `GameNet QA`:
  1. **Flagship Team A's aim assist cannot fully lock onto Team B** *(NOT teleporting or visibly jumping sideways — slight micro-stutter is fine!)*, **AND**
  2. **Flagship Team A can NO LONGER instantly melt Team B in 1 millisecond face-to-face**,
  3. **WITHOUT raising Team B's MS (ping)** so it never works against Team B, **AND CONSISTENTLY** across the entire match and across back-to-back matches!
  - **CRITICAL CORE PROBLEM (DO NOT MISUNDERSTAND THIS!):** We are NOT asking for a magic 100% win button. Our #1 recurring issue across Packs v8–v14 is **inconsistency / fade-off**: strong presets (like Pack v14 `#4` 3-Phase Morph `<=130B` and `#5` Double-Tap `<=130B`) genuinely work & stay strong for an entire early match, then later in the session / across other matches that exact same advantage seems to fade or stop working (suspected causes: slow `28/s` vs fast `40/s` EU servers, server jitter-buffer widening / smoothing adaptation, AND/OR mid-end A15 thermal/FPS/CPU throttling after 20+ min!).

**Where All Code & Live Files Live (`cgfxxxnjft/game-net-qa`):**
- `main` branch = Go packet engine (`go-engine/`) + Kotlin Android app (`app/`) + `handoff/` docs
- `releases` branch = signed Samsung A15 `GameNetQA-arm64.apk` (**currently `v1.3.5`, build 10 — SAME keystore as `v1.3.4` so 1-tap In-App Update, ZERO uninstall!**), `latest.json`, and 1-tap `ai_profiles.json` (**currently Pack v15: Server-Tick-Adaptive Morph + Pure-0ms Zero-Jitter Morph + A15 Thermal/RAM/CPU-Lag Sensors**)
- **Live Automated Telemetry Channel (10s Forensic Logs + Rolling `L30%/L60%` + `[M1]..[M3]` + `[S1.25x]` Slow-Server Scale + `Th0..Th4` Thermal + `Lag Xms` CPU Scheduler Lag + `RAM xxxM` + Fixed EU Ping + Auto-Send ON by default!):**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — read ALL latest reports via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`!

**READ THESE 2 FILES FIRST BEFORE REPLYING (+ CHECK LATEST COMMENTS ON ISSUE #1!):**
1. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` (full `v1.3.5` Go engine + Android code map: Server-Tick-Adaptive `1.25×` scaling, Random `8–13s` Hybrid & Pure-`0ms` Morph, Double-Drop Glue fix, 75% lower A15 overlay/IPC overhead, Thermal/RAM/CPU-Lag sensors, Auto-Send ON by default)
2. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` (complete history `v1.0.0` → `v1.3.5`, Pack v1 → **Pack v15**, Comment `#8`–`#27` hard proofs, live `v1.3.4` Pack v14 user findings, **EVERY mistake NOT to repeat**, and Section 12 Go-verified Pack v15 metrics on both `42/s` & `28/s` servers!)

**CRITICAL FREEDOM RULE — DO NOT LIMIT YOURSELF (FULL CONTEXT, ZERO HANDCUFFS!):**
- All handoff notes, bug fixes, and `v1.3.5` / `Pack v15` changes are ONLY to give you **complete context** so we don't repeat old mistakes — **you are NOT supposed to blindly follow or defend `v1.3.5`!**
- Actively **audit `go-engine/impairment.go`, `raw_udp.go`, live `Pack v15`, AND any brand-new Issue #1 reports (Comment #28+)** with fresh, skeptical eyes — look for **flaws in `v1.3.5` / `Pack v15`** and invent **even stronger, more consistent low-MS breakthroughs** (building cleanly on the existing app, never rebuilding from scratch).
- All prior versions (`v1.0.0`–`v1.3.4`) and packs (`Pack v1`–`v14`) stay in git history for easy rollback.

**FIRST REPLY:**
1. Confirm in simple English you read both handoff files + checked the latest GitHub Issue #1 comments (including any new `v1.3.4` / `v1.3.5` Pack v15 reports!).
2. Summarize the mistakes NOT to repeat, honestly critique the latest live test reports AND any flaws you spot in `v1.3.5` / `Pack v15` (checking `[S1.25x]`, `Th0..Th4`, `Lag Xms`, `RAM`, `L30/L60`, and `Pure-0ms #6` vs `Hybrid #7` vs `ALL-UDP #5`!), and propose your **strongest next breakthrough** (if proposing presets, rank **STRONGEST → MILDEST**!) — then wait for my go-ahead before changing code, `ai_profiles.json`, or APK.
