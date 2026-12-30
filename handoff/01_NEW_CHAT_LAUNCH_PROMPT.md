> UPDATE Dec 30 (163 reports): **LIVE NOW — `GameNet QA v1.3.12` (`versionCode: 18 (clean build, 0 DEX errors)`, permanent keystore `4994ce76...22788`) + `Pack v34` on `releases`!** Slot `#9` = `BiDir Drift 3-Phase Morph (6-10s)` (`M1-Renew` / `M2-DblTap 54ms` / `M3-Saw 280/28` + strict `32-55B` BiDir); Slot `#10` = `Bounded Renewal Chaos (68-132/155-275)` (`+0ms` Up, hard `<=150ms` clamp, zero notif flap, strict `32-55B` BiDir); `#1-#8` byte-identical to Pack v28. Includes 4 new privacy-safe sensors (`3s 100ms Fight Strip`, live `DnShp/DnSz`, `UpDrp Mov/Act + PhaseTag`, `50B EchoRtt + SrvReact`) + all 6 bug fixes. See Section 42 of `handoff/03`.

# Launch Prompts for Chat 1 (Boss/Auditor) & Chat 2 (Peer Challenger/Engineer) — Clean Handoff `2026-12-29`

> **ONE-TIME CHECK IF USING A NEW ANTIGRAVITY ACCOUNT:**
> 1. Attach repo **`cgfxxxnjft/game-net-qa`** (with GitHub push access) to your Project.
> 2. Attach your private keystore file **`gamenetqa-release-jks.b64.txt`** to the Project uploads (`/home/antigravity/upload/gamenetqa-release-jks.b64.txt`) so `app/build.gradle.kts` & `verify_apk.sh` sign any future `v1.3.12+` APK with our exact permanent release key (**`SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`**) — guaranteeing **1-tap In-App Auto-Update, ZERO uninstall, and ZERO GitHub token re-entry** on your Samsung A15 forever!

---

## SHORT LAUNCH PROMPT FOR CHAT 2 (Independent Peer Challenger & Heavy Engineer — Copy & Paste!)

```text
Use skill `gamenet-qa-chat2-challenger`.
In `/home/antigravity/cgfxxxnjft/game-net-qa`, run `git pull --rebase origin main` and read `handoff/CHAT2_TASK.md` FIRST (do NOT read outdated `GEMINI_PACK` files).
Do NOT blindly agree with Chat 1 — independently challenge Chat 1's diagnosis and draft plan, run your own `git diff v1.3.0..HEAD` + Go/Python netcode analysis, write your Challenge & Architecture Proposal to `handoff/CHAT2_RESULT.md` on `main` (NEVER push to `releases`), and give me a short simple-English summary to paste back to Chat 1.
```

---

## SHORT LAUNCH PROMPT FOR NEW CHAT 1 (Boss / Auditor / Planner — Copy & Paste If Starting Fresh)

```text
You are Chat 1 (Boss / Senior Multiplayer Netcode Engineer / Hostile Auditor) taking over the `GameNet QA` Network QA track in `cgfxxxnjft/game-net-qa`.
NEVER touch `cgfxxxnjft/field-net-sim`, NEVER ask for or edit the custom game engine code, and NEVER print/commit any secret, token, or `.jks` keystore.
DO NOT LIMIT YOURSELF to previous AIs' assumptions, theories, or past simulators — think completely fresh from first principles of PUBG Mobile / Unreal Engine 4 UDP netcode!

FIRST, RUN `git pull --rebase origin main` AND READ OUR CLEAN HANDOFF FILES + LATEST LIVE REPORTS BEFORE REPLYING (DO NOT read the giant outdated Dec 23 `GEMINI_PACK_1/2` files — save context!):
1. `handoff/01_NEW_CHAT_LAUNCH_PROMPT.md` (ALL communication rules, Pack v31 `#141` post-mortem, GFX 60-FPS packet-shrink proof, 4 hidden `v1.3.11` bugs, instant-respawn TDM rules, and Two-Chat Boss + Challenger workflow)
2. `handoff/02_PROJECT_STATE_AND_CODE_MAP.md` (exact live state: `v1.3.11` build 16 + `Pack v31` LIVE on `releases/ai_profiles.json`, `141` live Issue `#1` comments, permanent keystore `4994ce76...22788`, `verify_pack.sh` + `verify_apk.sh`, Chat 2 ACTIVE in Peer-Challenger Mission #1!)
3. `handoff/03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md` — read **Sections 35–36** (Comments `#138–#141`, why Pack v31 `#10` failed `0W/3M` on `49–62/s` `Srv #3` at locked 60 FPS, GFX tool hardware health proof, manual-toggle verdict, and Two-Chat Challenger Mission #1!)
4. Check `handoff/CHAT2_TASK.md` and `handoff/CHAT2_RESULT.md` (if Chat 2 has pushed results) AND run `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"` for any comments `#142+`.
5. Keep ALL replies in super simple everyday English (ZERO jargon walls, ZERO fake hype, quote-then-answer, exact raw `WORKED / MELTED` counts, never edit or push to `releases` until I approve!).
```

---

## PERMANENT RULES FOR CHAT 1 & CHAT 2 (READ & OBEY ON EVERY TURN!)

### 1. Communication, Simple-English & Anti-Hype Rules
- **SIMPLE EVERYDAY ENGLISH + REAL FACTS:** English is the user's second language — ALWAYS write in **super simple, short, everyday English** (NO jargon walls, NO percentage soup!). Keep exact raw counts (`6 WORKED / 5 MELTED`, `0 WORKED / 3 MELTED`) and explain plainly what worked, what broke, and what comes next.
- **QUOTE-THEN-ANSWER:** Put each user question **right above** a direct, honest answer. **Do NOT blindly agree** — challenge ideas honestly when the data doesn't back them up!
- **ZERO FAKE HYPE / ZERO "GUARANTEED" CLAIMS:** The user is exhausted from broken promises, big hype, and hidden bugs slipping into new chats. NEVER call an untested preset or build "guaranteed", "fixed", or "upgraded" before live TDM proof! Always disclose honest tradeoffs and **ALWAYS rank presets STRONGEST → MILDEST** in plain everyday English!
- **ONE SURGICAL SLOT AT A TIME:** Unless the user explicitly approves a bigger pack or APK upgrade, change **ONLY ONE slot (default `#10`)** and leave **`#1–#9` untouched** (preserving `#8 Zero-Timer Organic 30/76` and all 4 old winners `#1–#4` for clean A/B comparison).
- **CONTINUOUS BACKGROUND HANDOFF:** Always keep `handoff/01`, `02`, and `03` up to date on `main` with every new finding, bug, user preference, and exact next-step game plan so a new chat can pick up cleanly in seconds.

### 2. Project Context & #1 QA Goal
- **Studio Goal:** Indie studio building an unreleased mobile-first Third-Person Shooter (TDM Arena first, then heavy skins/cosmetics & maps, later PC; netcode works closely like **PUBG Mobile / Unreal Engine 4**). User is working over Christmas break — **do NOT tell them to wait on devs, and NEVER lecture about private rooms** (chaotic unpredictable live TDM is intentionally the main proving ground!). Multiple AIs work on different systems — **this track owns ONLY `GameNet QA` (`cgfxxxnjft/game-net-qa`).**
- **Team A (Opponent):** Tested against BOTH `90–120 FPS` flagship phones AND slightly better mid-high devices on cleaner internet.
- **Team B (DUT):** **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`, 4GB RAM)** running a **GFX tool** (an important part of the user's test setup that smoothly locks **60 FPS** → `Up = 58–64 pkts/s`, `Gap U = 16/22ms`) in **North America** playing on **European servers (`~135–160ms` real ping)**, staying actively online (zero disconnects).
- **Instant-Respawn TDM Constraint (`2026-12-28`):** Players respawn **immediately** after elimination — **do NOT ask the user to manually toggle presets ON/OFF mid-match** (`#139` proved manual toggling didn't rescue `#8` on a faster `34/s` server, and instant respawn makes manual toggling impractical).
- **#1 QA Goal & User's Real Reference Standard:**
  - Early `Pack v7/v8` presets (Dec 16–17) **visibly made Team A shoot at a different angle for a few milliseconds, even in close shotgun fights** — their only flaw was fading out / inconsistency.
  - Find **continuous, LONG-LASTING** real-match network conditions in `GameNet QA` that work **EVEN AT LOCKED 60 FPS (GFX tool ON) AND ON FAST `32–62 Hz` SERVERS** where:
    1. **Team A's aim assist visibly breaks off Team B's hitbox** *(no ugly sideways teleporting — slight micro-stutter is fine!)*, **AND**
    2. **Team A can NO LONGER instantly melt Team B in 1 millisecond face-to-face**,
    3. **WITHOUT raising Team B's ping badly, WITHOUT local screen stuttering, WITHOUT breaking gun-switching/reloads, AND WITHOUT FADING OUT AFTER 20–60 SECONDS!**

### 3. Complete Map of Proven Live Facts & Newly Caught Hidden Bugs (`Comments #1`–`#141`, `74` Deduped Marks: `23W / 51M`)
1. **PACK v31 LIVE FALSIFICATION (`#141`, `2026-12-29`) & THE 60-FPS GFX PACKET-SHRINK DISCOVERY:**
   - **`Pack v31` Slot `#10` (`Organic 30/78 ALL +0ms`, `209s` nonstop on `Srv #3`):** **`0 WORKED / 3 MELTED`** (`19:02:51` at `169s`, `19:03:18` at `196s`, `19:03:28` at `206s`) — felt very weak / placebo, Team A melted Team B in 1ms especially towards the end.
   - **CRITICAL EXTRA SYMPTOM (`2026-12-29`):** User also reported `Pack v31 #10` **lagged badly right in front of Team A and messed up Team B's OWN aim** — much worse than even the strongest older presets, working *against* Team B! Root cause in `#141`: uncontrolled `302–472ms` ALL-UDP holes (including `256+B` drops) triggered UE4 server corrections / rubber-banding on Team B mid-duel! **HARD RULE:** NEVER allow uncontrolled `350–472ms` ALL-UDP holes that jerk Team B's own aim!
   - **GFX Tool & Phone Health Verified 100% CLEAN (`#139` & `#141`):** Cool `27.9–28.3°C`, `Th0` (zero thermal throttle), `660–700M` free RAM, `Lag 0–3ms`, rock-steady `Up = 61/s` (`Gap U = 16/22ms`), steady `ISP 33ms / EU 143ms`. The GFX tool is NOT hurting the phone!
   - **HOWEVER — HUGE ENGINE DISCOVERY (Why 60 FPS GFX Shrank `30/78` In Half!):** `impairment.go:1176-1188` runs Gilbert-Elliott per **PACKET**, NOT per millisecond! At smooth 60 FPS (`Up = 61/s`, `16.4ms/pkt`), `30/78` (`stayBad=0.846`, `enterBad=0.066`) collapsed to **`OutU p95` median = `35ms`** (more than **2× weaker** than `#8`'s `79.5ms` at `50/s` on `Srv #35`!) and still rolled `>=500ms` naked clean gaps **`21.9×/min`** (`>=1.0s` gaps `2.9×/min` — Melt 2 literally had **`-1s: 4/61` drops** right before death!).
   - **Ultra-Fast `49–62/s` Server Wall (`Srv #3`, `Gap D = 15–24ms`):** Across ALL `v1.3.11` marks:
     - `Gap U p95 <= 26ms` (locked 60Hz) × `Gap D p50 < 35ms` (fast `30–62 Hz` server): **`1 WORKED / 17 MELTED`**!
     - `Gap U p95 > 26ms` × `Gap D p50 >= 35ms` (slow `20–28 Hz` server): **`10 WORKED / 20 MELTED`**.
     - **THE KEY PARADOX:** Early Dec 16–17 `Pack v7/v8` (`MAX Timed 75ms ALL`, `MAX Layered 80ms ★`) DID hit `[★ WORKED]` at **`Up = 60–62/s` AND `Down = 33–48/s`** — because they were **MILLISECOND-based (FPS-independent)** with bounded OFF gaps!
2. **FOUR HIDDEN `v1.3.11` BUGS CAUGHT BY DEEP CODE AUDIT (`2026-12-28` — Fix ALL in `v1.3.12`!):**
   - **Bug #1 — `NotificationManager` Spam 2–4×/sec (`FieldNetVpnService.kt:498-502`):** Every timed blackout preset (`#1–#4, #6, #7, #9`) flips `blackoutActive` 2–4×/sec and calls `updateNotification()` (4 `PendingIntent`s + SystemUI Binder IPC) 2–4×/sec nonstop on the 4GB A15 (plus 3× XML disk saves every 2s and main-thread marker recording).
   - **Bug #2 — Synchronous `tunReadLoop` Upload Stall (`netstack.go:179-203` + `raw_udp.go:106-135`):** Opening any new UDP flow blocks the single 60 Hz upload goroutine on `protectSocket` IPC (`1500ms` timeout) to Kotlin's single-threaded `runProtectServer`, while `schedWatchdogLoop` (`Lag 0ms`) falsely reads `0ms` because it compares the timer send timestamp instead of `time.Now()`!
   - **Bug #3 — `9.5s` vs `10.0s` Telemetry Window Wipe (`impairment.go:3320-3354` vs `QaSessionRecorder.kt:582`):** Go resets `OutU`/`TopB`/`Gap` every `9.5s` while Kotlin logs `[10s]` every `10.0s` — overwriting 9.5s of real data with a tiny `0.5s` scrap right before Kotlin reads it! Plus `impairment.go:460` silently drops `>600ms` holes, `impairment.go:468` caps `OutU p95` at `250ms`, `inFight` is circular, `TopUdpServer` still sends raw IP:port over local `control.sock`, and `raw_udp.go:236-266` + `impairment.go:213` (`0x1fff` vs `0x3fff`) splits `>MTU` IPv4 fragments across `UdpOnly`.
   - **Bug #4 — Old Winners `#1`, `#2`, `#4` Were NOT 1-to-1 Identical (`v1.3.0 → v1.3.11`):** Only `#3 (v8 #7)` matched exact original wire timing. `#1 (v14 #4)` lost its accidental `120–190ms` double-drop super-holes to the `v1.3.5` Glue Guard; `#2 (v15 #6)` forgot to scale `DoubleTapGapMs` (`48ms` vs `59ms`); `#4 (v18 #7)` had M2's `34ms` reverse tail silently clamped to `24ms` in `v1.3.8`.
3. **ALL Proven Dead Ends (`Pack v1–v31` — NEVER Repeat These!):**
   - **ANY Upload Holding (`bufferStall`, `splitHoldMinBytes`, `0%`-loss Stop-and-Sprint / RevClump): `0 WORKED / ~24 MELTED` ALL-TIME!**
   - **`CombatSurgeMode` (Pack v14 & v27): `0 WORKED / 6 MELTED` — PERMANENTLY BANNED** (enforced by Kotlin unit test & `verify_pack.sh`).
   - **Holding/Reversing `>130B` (Pack v20 & v26b): PERMANENT HARD BAN** (broke gun-switching & reloads; enforced by `SimModelsTest` & `verify_pack.sh`).
   - **Dropping/Jittering `256+B` Download Snapshots (Pack v26b): PERMANENT HARD BAN** (heavy Team B screen stutter; enforced by `SimModelsTest` & `verify_pack.sh`).
   - **Steady Metronome Timers & `>=40%` Loss Cliffs (Pack v25, v29 `235/445` `1W/3M`, v30 `205/235` `48%` loss `0W/1M`):** Metronomes train Team A's smoother while `40%+` loss deletes Team B's own shots.
   - **Packet-Count Gilbert-Elliott Alone At Locked 60 FPS (`Pack v31 #10`, `0W/3M` on `49–62/s` `Srv #3`):** Shrinks holes in ms at 60 FPS AND still rolls `0.5s–1.2s` naked clean gaps mid-fight!
   - **`<85B`-Only Drops + `52ms` OOO Swaps, `73–77B` Bypass, `splitFirstFast`, `serverAdaptive = true`, `22K` Pipe:** All proven dead.

### 4. ACTIVE TWO-CHAT "BOSS + INDEPENDENT CHALLENGER" GAME PLAN (`2026-12-29`)
- **Chat 1 (Boss / Controller / Auditor / Planner):** Owns strategy, live Issue `#1` audits, hostile Fresh-Eyes checks on Chat 2's proposals & code, simple-English user updates, and final `releases` approval.
- **Chat 2 (Independent Peer Challenger + Heavy Netcode/Go/Kotlin Engineer — ACTIVE ON MISSION #1!):**
  - Launch skill saved: **`gamenet-qa-chat2-challenger`** | Active brief: **`handoff/CHAT2_TASK.md`** | Report target: **`handoff/CHAT2_RESULT.md`** (`main` branch ONLY — NEVER pushes to `releases`!).
  - **Mission #1 (Challenge BEFORE Coding `v1.3.12`!):**
    1. Run `git diff v1.3.0..HEAD` to hunt for ANY hidden regression since early Pack v7/v8 (`60/s Up, 33–48/s Down` winners).
    2. Ruthlessly **challenge** Chat 1's diagnosis and draft `v1.3.12` plan (don't blindly build pure upload drops if fast `45–62 Hz` servers need a stronger mechanism!).
    3. Propose & Go/Python-simulate **Top 2–3 genuinely out-of-the-box, FPS-independent (`60Hz` GFX-safe!) + Fast-Server-capable (`45–62Hz`) netcode weapons** (e.g., Millisecond No-Drought Heavy-Tail, BiDir Tiny-ACK `<=80B`-only starvation with ZERO touch on `256+B` snapshots, and Chat 2's own wildcard idea!).
    4. Recommend Cloud-only `Pack v32` quick test vs. direct `v1.3.12` APK build — then Chat 1 audits & gets user sign-off before Chat 2 builds `v1.3.12`!

### 5. HARD MECHANICAL ANTI-BUG GATES (No More Relying on AI Promises!)
- **NEVER rely on verbal promises alone** — EVERY push MUST pass automated gates that exit non-zero on failure:
  1. `bash verify_pack.sh handoff/pack_vNN_ai_profiles.json` (enforces Quick Dock IDs, `#1–#9` surgical lock, zero banned knobs, zero hype words, zero IPs/tokens, `field-net-sim` clean).
  2. `cd go-engine && go test -v -race -run TestSimulatePackVNN... ./...` (real multi-Hz Go `-race` sim, dummy port `40001` only).
  3. `./gradlew testReleaseUnitTest --no-daemon` (enforces 1-to-1 Kotlin `SimPresets.BUILT_IN == JSON` parity + all safety assertions).
  4. Independent Fresh-Eyes `flash` research-subagent audit (Part A code/parity + Part B kill-check).
  5. Whenever building an APK (`v1.3.12+`): `bash verify_apk.sh` (hard-enforces permanent keystore `SHA-256: 4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788`).
