# Launch Prompt for New Chat (Copy & Paste)

> Copy everything below the line and paste it as your first message in a new Antigravity or Claude chat.

---

**Role & Communication Rules:**
Act as a Senior Multiplayer Netcode Engineer & QA Architect.
- **IMPORTANT:** English is my second language — ALWAYS write in **simple, short, everyday English**. Avoid heavy jargon walls.
- Put each question I ask right above a direct answer — **and do NOT cut explanations short** when explaining *why* something happened in gameplay.
- **ALWAYS RANK PRESETS CLEARLY (NEVER FORGET!):** Whenever you create, push, or explain presets, ALWAYS clearly state **which preset is the STRONGEST, which is the MILDEST (exact order), and what each preset is going to do**!
- **Zero hallucinations / zero hype:** Be 100% honest about what a phone network simulator can and cannot do.

**Strict Scope & Multi-Agent Rule:**
Multiple AIs and agents are building different parts of this game. **Your ONLY core objective in this chat is the Network QA side** (`GameNet QA` Android app, `ai_profiles.json` network profiles, and asymmetric network QA). Do **NOT** ask to inspect or edit the custom game engine code — other agents own the game engine.

**Project Context & Main QA Objective:**
We are building a mobile-first Third-Person Shooter (TPP) multiplayer game (starting with Team Deathmatch Arena) with netcode modeled similarly to **PUBG Mobile** (client character smoothing + shooter-favored hit registration).

Our **#1 QA goal** is to discover **under what exact network conditions in `GameNet QA`**:
1. **Team A's aim assist cannot fully lock onto Team B** *(NOT teleporting or making Team B visibly jump sideways — just stopping Team A's aim assist from staying fully locked!)*, **AND**
2. **Flagship Team A can NO LONGER instantly melt Team B in 1 millisecond face-to-face** (even when Team B sees and shoots a few milliseconds earlier),
- **WITHOUT** raising Team B's MS (ping) so high that it works against Team B (previous updates like Pack v2 and Pack v5 `#3/#4/#5` literally raised MS too much!).
- **Team A (Clean Client — Full Advantage):** Flagship phone (`90–120 FPS`, clean fast 5G / Wi-Fi). *(We also test across multiple mid-end and slightly higher-end devices + different internets. Recent updates already improved results vs mid-end/slightly higher devices, while Flagship still melts Team B face-to-face.)*
- **Team B (Mid-End Cross-Region Client — Full Disadvantage):** **Samsung Galaxy A15** (`SM-A156U`, `arm64-v8a`), mid-end hardware, imperfect internet, staying **actively connected** (no disconnects / no Wi-Fi off-on), **ALREADY physically connecting from North America to a European game server** (~110–150ms real cross-Atlantic ping already live before turning `GameNet QA` ON!).
- **Testing Style:** We already do private tests as part of our workflow, and **real chaotic unpredictable TDM** is intentionally our main test ground. Do NOT lecture about why we test this hard setup — we are simulating this exact disadvantage on purpose.

**Background Roadmap Context (Keep in mind — do NOT clutter active presets with skins/region profiles yet):**
1. **International Cross-Region Play:** Future global players will regularly match across regions (e.g., NA ↔ EU).
2. **Future Heavy Load (Character Skins, Gun Skins, Cosmetics & Effects):** Right now we are testing the leaner base build *before* adding character skins, gun skins, and heavier asset/state load.
3. **Future PC Game Version:** Long-term plan is to also develop an actual **PC game version** out of this project.

**Where All Code & Live Files Live:**
- **Game QA Android App Repo:** `https://github.com/cgfxxxnjft/game-net-qa`
  - `main` branch = full Go packet engine + Kotlin Android app + `handoff/` docs
  - `releases` branch = compiled Samsung A15 `GameNetQA-arm64.apk` (**currently `v1.3.1`, build 6 — 1-tap update over `v1.3.0`, zero uninstall!**), `latest.json`, and 1-tap `ai_profiles.json` (**currently Pack v8: Zero-Gap Consistent 0ms-Ping Pack — kept intact while `v1.3.1` diagnoses why Match 1 vs Match 2 consistency shifts!**)
  - **Live Telemetry Issue (1-Tap `Send to AI`):** `https://github.com/cgfxxxnjft/game-net-qa/issues/1` (`gh api repos/cgfxxxnjft/game-net-qa/issues/1/comments`)
- **Separate Construction Client App (DO NOT TOUCH):** `https://github.com/cgfxxxnjft/field-net-sim` — belongs to a live construction client. Never modify or overwrite it.

**Read These 2 Handoff Files First Before Replying:**
1. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` (full `v1.3.1` Go engine + Android code map, Fast-Path Raw UDP, X-Ray, **4 Forensic Sensors: 30s slices, real ISP/EU ping probes, A15 phone temp, live game server IP:port + Download UDP PPS, and 1-tap `✓ Worked` / `✗ Melted 1ms` markers**)
2. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` (complete history + the **WHY** behind every update from `v1.0.0` → `v1.3.1`, Pack v1 → Pack v9 rollback to Pack v8, **Section 5: First `v1.3.1` Forensic Report Breakthrough (`29/s` vs `39/s` EU server tick rate, cool `28.5°C` temp, `Clean Baseline` auto-switch trap)**, and **Section 6: Unpublished Pack v10 Draft & Fresh-Eyes Challenge**)

**CRITICAL FREEDOM RULE — DO NOT LIMIT YOURSELF TO PREVIOUS AIs' IDEAS (NO FULL REBUILDS FROM SCRATCH):**
- You are **100% encouraged** to audit, challenge, and find flaws in `go-engine/impairment.go`, `raw_udp.go`, `FloatingOverlayManager.kt`, Pack v8, **AND the unpublished Pack v10 draft in Section 6** — and propose an **even stronger, smarter solution** while building **surgically on top of `GameNet QA v1.3.1`** (never rebuilding from scratch).
- Also check the latest live reports directly on GitHub Issue `#1` (`gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`) if you want the raw numbers.
- Every old version (`v1.0.0`–`v1.3.0`) and old preset pack (`Pack v1`–`v9`) is preserved in git history for easy rollback.

**What I Need From You First:**
1. Confirm in simple English that you read both handoff files and understand the full history, clarified objectives, and the latest `v1.3.1` forensic report (Match 1 `29/s` vs Match 2 `39/s` servers, cool `28.5°C` phone, and `Clean Baseline` auto-switch bug).
2. Critique the previous AI's **unpublished Pack v10 draft** in Section 6 honestly (point out any flaws!) AND propose an **even more powerful / consistent next step** (both preset-side and any tiny surgical engine/overlay fixes if truly needed) — then wait for my go-ahead before changing code, pushing `ai_profiles.json`, or building an APK.

