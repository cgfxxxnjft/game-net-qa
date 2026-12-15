# QA Test Log, Mission Context & Network QA Findings

> Chronological record of our mission, cross-region & future-load simulation goals, every build/preset pack tested on Flagship (Team A) vs. Samsung Galaxy A15 (Team B), and exact network-engineering takeaways.

---

## 0. Core Mission, What We Are Simulating & Future Roadmap (READ FIRST)

### Strict Role Boundary (Multi-Agent Project)
* Multiple AIs and agents are working on different parts of this game.
* **This repo (`cgfxxxnjft/game-net-qa`) and this QA track own 100% of the Network QA & `GameNet QA` side only.** Do **NOT** drift off-task or ask to take over the custom game engine codebase — other AIs own the game engine itself.

### Main QA Objective
* Discover **under what exact network conditions Team A's aim assist breaks, slips, or loses lock** — even with an extreme real-world gap between both sides:
  * **Team A (Clean Client — Full Advantage):** Flagship phone (`90–120 FPS`), fast clean 5G / Wi-Fi.
  * **Team B (Disadvantaged Client — Real-World Stress):** Mid-end **Samsung Galaxy A15** (`arm64-v8a`), weaker/imperfect internet, staying **actively connected** (zero disconnects / no Wi-Fi toggling), **AND simulating an international player located in North America playing on a European server** (cross-Atlantic latency/routing conditions on top of mid-end hardware).
* **Critical Rule (Never Repeat Pack v2's Mistake):** Our test profiles must isolate **when Team A's aim assist breaks** WITHOUT sabotaging Team B into getting killed far behind cover by stacking massive steady upload delay (`+120–220 ms`).

### Why We Are Testing Now + Long-Term Roadmap
1. **International Cross-Region Players (NA ↔ EU & Global):**
   * The game is being designed for international players who will often match into out-of-region servers (such as North America players on European servers). Understanding how cross-region jitter, micro-hitches, and packet clumps behave with PUBG-style character smoothing + aim assist is essential early.
2. **Future Heavy Load — Character Skins, Gun Skins, Cosmetics & Visual Effects:**
   * Today's test build is intentionally leaner *before* adding character skins, gun skins, cosmetics, extra animations, and additional synced state/asset load.
   * Once skins and extra systems are added, mid-end phones like the Samsung Galaxy A15 (CPU/GPU/memory pressure + frame pacing dips) combined with cross-region imperfect networks will become much more complicated. Testing clean baseline network behavior **now** lets us understand the true network thresholds before cosmetic/render load compounds everything.
3. **Future PC Game Expansion:**
   * The long-term roadmap includes taking this project and developing an **actual PC game version** as well. PC adds higher frame rates, much sharper input/tracking precision, higher packet/tick expectations, and broader cross-region play — making solid network QA foundations right now directly valuable for both mobile and future PC builds.

---

## 1. Version & Update Timeline (What Worked vs. Where Things Went Off-Track)

### Step A — Original `FieldNet Sim v1.2.1` Audit (`cgfxxxnjft/field-net-sim`)
* Originally built for construction apps and live video streaming (live client repo — **NEVER TOUCH**).
* Code audit found key limits for mobile shooter QA:
  1. `250–350 Kbps` upload caps were too wide to affect a `~30–90 Kbps` mobile shooter.
  2. `Direction = Both` halved latency/jitter (`0.5×`) per direction, while applying `lossPercent` at full strength to BOTH directions (`20%` setting = `36%` round-trip loss).
  3. `Blackout` only deleted packets (no Hold-and-Dump stall mode), and timers were one-shot (no auto-repeating loop).
  4. No protocol filter (UDP gameplay vs. TCP match heartbeats) and no independent asymmetric Up/Down sliders.

### Step B — `GameNet QA v1.0.0` (Standalone App Built & Verified)
* Built cleanly in separate repo `cgfxxxnjft/game-net-qa` (`com.gamenetqa.app`) so construction client stayed 100% untouched.
* Added to Go engine + UI: `udpOnly` filter, `bufferStall` (Hold & Dump), `pulseOnMs/pulseOffMs` repeating loop, `asymmetricMode` (separate Up/Down), `dupPercent`, fine `5 Kbps` upload caps, and 7 Game QA presets.
* **Feedback caught by user:** The `0.32s ON / 1.4s OFF` loop had too long of a normal gap (`1.4s` is long enough for a full close-range 1v1 spray to end cleanly). Also needed `arm64`-only updates for Samsung A15 + 1-tap AI profile importing.

### Step C — `GameNet QA v1.1.0` + `AI Pack v1` (`PUBG-Style Smooth-Desync Pack v1`)
* Added **1-Tap `Pull AI Profiles`** (`releases/ai_profiles.json`), **Paste & Import JSON** in Custom Lab, **Top Auto-Update Banner**, and fast `arm64-v8a` builds.
* Tuned 7 presets around PUBG Mobile-style character smoothing (short `0.18s / 0.45s` loop, Light `65ms ±45ms`, Sweet Spot `85ms ±65ms + 6% burst loss`, etc.).
* **Real-World Test Result Reported by User (Samsung A15 Team B vs. Flagship Team A):**
  * **Baseline ping note:** In-game ping increased slightly even in idle/normal mode (`~5–20 ms` expected from local TUN + gVisor userspace forwarding on Samsung A15) and increased by the preset's latency when active.
  * **Gameplay observation:** On `Smooth Desync — Sweet Spot`, Team A (Flagship) still eliminated Team B fast most of the time, though Team B did occasionally survive/win fights.
  * **UI note:** User also noticed Custom Lab still showed older saved `v1.0.0` defaults (`70ms / 75 wobble / 50 burst / 0% loss`) because `Pull AI Profiles` updates the Control tab presets & floating pill, not Custom Lab sliders.

### Step D — `AI Pack v2` (`Breaking-Point Stress Pack v2` — **Regression / Worked Against Team B!**)
* *What was changed:* Pushed a heavier `ai_profiles.json` (`Heavy Choppy Upload`: `120 ms` delay, `±140 ms` wobble, `12%` loss, `udpOnly = false`; plus `350 ms` / `550 ms` Hold & Dump; `22%` loss; `25 Kbps` cap; `220 ms ±200 ms` Extreme 4G).
* **Real-World Test Result Reported by User:**
  * **Worked directly AGAINST Team B — made things WORSE than before.**
  * Pushed Team B's in-game ping up by **`~200 ms`**.
  * Caused Team B to repeatedly **get eliminated behind cover**!
* **Exact Technical Root Causes of Pack v2 Failure (Verified in Code):**
  1. **Steady high upload delay helps Team A's aim assist and punishes Team B:** When Team B's packets arrive smoothly ~200 ms late, Team A still sees a smooth predictable target to lock onto (0.2s in the past), while Team B's "I ran behind cover" updates arrive late and Team B dies behind walls.
  2. **Hidden `PreserveOrder` ping-ratchet bug (`go-engine/impairment.go` lines 316–320):** With `preserveOrder = true` and `120 ms ± 140 ms` wobble, one slow packet (`260 ms`) holds back every packet behind it — turning `120 ms` into a steady **`~200–250 ms` ping floor**.
  3. **Turned `udpOnly` OFF on 5 of 7 presets:** Delayed TCP session/control/ping traffic too instead of keeping testing clean on UDP gameplay packets.
  4. **Renamed preset IDs broke `v1.1.0` Quick Dock mapping:** `SMOOTH`, `HITCH`, and `CLUMP` silently fell back to `Hold 350ms`, `Hold 550ms`, and `Extreme 4G (220ms)`.
  5. **Deleted Clean Baseline:** Removed the low-delay baseline reference preset.

---

## 2. Core Network-QA Engineering Principles (How We Improve Going Forward)

1. **Separate "Steady Delay (NA → EU Distance)" from "Irregularity (What Breaks Aim Assist)":**
   * **Steady high ping** does **NOT** break aim assist — it only shifts Team B's smooth ghost back in time and causes Team B to die behind cover.
   * **What actually stresses Team A's aim-assist tracking without adding `+200 ms` behind-cover deaths:**
     * **Keep base added delay LOW (`0–30 ms`)** — especially when Team B is already on a cross-region NA → EU connection (`~100–130 ms` real ping already present!).
     * Test **irregular arrival patterns** one variable at a time on **Game UDP Only (`udpOnly = true`)**:
       1. **Pure Burst Upload Drops (0 ms added delay):** Short 2–4 packet drop clumps during strafes while surviving packets still arrive fast.
       2. **Short Hold & Dump Micro-Hitches (0 ms base delay):** Fast `100–200 ms` pauses with short normal gaps (`250–400 ms`) so Team A's smoothing coasts during a strafe change then micro-snaps — without constant `+200 ms` ping bloat.
       3. **Low-Delay Out-of-Order Micro-Jitter (`Keep Order OFF`, low `15–25 ms` base):** Creates arrival-order disruption without the `PreserveOrder` ping-ratchet trap.
       4. **Controlled NA → EU Cross-Region Baseline (only when testing on a local server):** Clean balanced routing (`~45–55 ms` each way) separate from irregular aim-assist stressors.
       5. **Future Skins/Cosmetics Load Stress (Realistic Bandwidth Queue):** Moderate upload squeeze (`60–85 Kbps`) representing heavier future game packets/cosmetics load, not an unplayable `25 Kbps` brick wall.
2. **Instant Testing Inside Current `v1.1.0` APK First:**
   * All profile upgrades happen instantly via `releases/ai_profiles.json` (**1-tap `Pull AI Profiles`**) or **Custom Lab → Paste & Import JSON** — reusing `v1.1.0` Quick Dock IDs (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`) so every overlay button works cleanly with zero reinstall.
3. **Optional Future `v1.2.0` Engine + App Upgrade (Only When User Requests an APK Rebuild):**
   * Fix `PreserveOrder` ping-ratchet behavior in `go-engine/impairment.go`.
   * Flush held/queued packets on direct preset switches (`ApplyConfig`).
   * Add cache-busting to `Pull AI Profiles` (`?t=timestamp`) for instant 1-second cloud sync.
   * Add a dedicated **persistent release signing key** (`signing/gamenetqa-release.jks`) so after one clean upgrade, all future APK updates work 1-tap inside the app forever.

### Step E — `GameNet QA v1.2.0` + `Pack v3` (`Keep-Latest` Engine Upgrade — **Reload-Loop Lesson!**)
* *Engine upgrade (13/13 Go tests passing):* Added `stallKeepLatest`, `pulseJitterMs`, `layerPulseOnBase`, `bimodalJitter`, `maxAddedDelayMs`, live `UDP Up`/`TCP Up`/`Added Ping`/`Peak Spike` telemetry, cache-busted `Pull AI Profiles`, preset-switch flush, and dynamic Quick Dock labels.
* **Real-World Test Result on Pack v3 `#3 Keep-Latest Snap — Sweet Spot ★` (`stallKeepLatest = 1`, `125ms ON / 135ms OFF`):**
  * **Confirmed live server setup:** Team B (Samsung A15) is **ALREADY physically playing from North America on a European game server** (~110–150ms real ping before turning `GameNet QA` ON!).
  * **What happened:** Team B occasionally saw a tiny aim-assist benefit, **BUT repeatedly got stuck in reload loops / glitching animations with noticeable delay**, and `#3` failed completely against high-end flagship devices.
  * **Exact Root Cause:** Holding packets for `125ms` out of every `260ms` (~48% of match time) and dropping all but 1 packet (`stallKeepLatest = 1`) accidentally created **~35–40% effective upload packet loss** across the NA→EU link! That deleted Team B's reliable **Reload / Fire / Action RPCs**, forcing retransmits across the Atlantic and locking Team B into reload loops while Flagship Team A easily eliminated a glitching target.
  * **Permanent Law Learned:** NEVER use `stallKeepLatest = 1` on a fast loop on NA→EU! Keep packet drops at **`0%`** (or ultra-low `<= 3%`) so reliable Reload/Fire RPCs NEVER loop!

### Step F — `Pack v4` (`Zero-Loss NA-to-EU Pack` — **Reload Loops Fixed, But Too Mild!**)
* *What was changed:* Pushed `0%` packet loss across `#1–#5` + `#7` (`#3`: `+5ms` vs `+70ms` out-of-order `0%` loss; `#4`: `90ms` intact Hold & Dump `0%` drop; `#5`: `+85ms` OOO + `12%` dup `0%` drop; `#6`: `3%` loss + `+65ms` OOO; `#7`: exact same as `#3` but `udpOnly = false`).
* **Real-World Test Results Reported by User (tested across Flagship + upper-high-end devices & multiple pings):**
  * **Reload loops fixed!**
  * **`#3` (0% Loss OOO, `udpOnly = true`):** Not that good.
  * **`#4` (90ms Intact Hold), `#6` (3% Loss OOO), and `#7` (All-Traffic OOO):** All felt **"pretty good"** and gave Team B occasional chances, **BUT felt almost identical to each other** — and **NONE of the 7 were truly strong enough to give Flagship Team A a genuinely hard time** (inconsistent: sometimes Flagship still melted Team B instantly).
  * **Exact 3-Part Engineering Diagnosis of Why `#4`, `#6`, and `#7` Felt Nearly Identical & Too Mild:**
    1. **All three stayed BELOW PUBG's `~100–130ms` client smoothing cushion:** `#6` (`+65ms`), `#7` (`+70ms`), and `#4` (`90ms` hold) only shift a running player ~1–1.5 feet — narrower than Team A's aim-assist lock cone, so Team A's smoother absorbed almost all of it.
    2. **Natural fight-to-fight variance (`±150ms` + real NA→EU jitter) dwarfed the `~15–25ms` difference between `#4`, `#6`, and `#7`**, making them indistinguishable to human eyes during real TDM fights.
    3. **Unresolved UDP vs. TCP Question (`#7` beat `#3` despite identical numbers except `udpOnly = false`):** User had not checked Live Traffic Monitor mid-match yet — so we still need one match of recorded `UDP Up` vs `TCP Up` telemetry to prove 100% whether the game sends movement/combat on UDP, TCP, or both!

### Step G — `GameNet QA v1.2.1` (`versionCode: 4`) + `Pack v5` (`Zero-Loss Aim-Assist Break Ladder` — **CURRENT LIVE BUILD**)
* **New App Features in `v1.2.1` (1-tap in-app Update over `v1.2.0` — same persistent signing key!):**
  1. **Automatic Per-Preset Telemetry Recorder (`QaSessionRecorder.kt`):** Silently records `"Normal"` + every preset run (`duration`, avg/peak `UDP Up pps + avg bytes`, avg/peak `TCP Up pps`, real `Added Ping avg/peak ms`, Up/Down Kbps, Passed/Dropped) and persists to `SimPrefs` even after closing the game or stopping the VPN!
  2. **1-Tap `Copy Report` Directly in the Android Notification Bar** (alongside `Normal` and `Stop`) + **Auto-Recorded QA Report Card** on the Control tab (`Copy Report` / `Share` / `Clear`) so the tester NEVER has to glance at stats mid-match!
* **New `Pack v5` (`Zero-Loss Aim-Assist Break Ladder` — Built-in & pushed to `releases/ai_profiles.json`):**
  * Steps cleanly right through the **previously untested middle zone** (`0%` packet loss so reloads stay 100% safe, `5ms` base ping so no Pack v2 `+200ms` behind-cover wall, short layered gaps so no `0.45s` clean spray window):
    1. `#1 Clean Baseline (0% Loss)` — `+5ms` NA→EU reference
    2. `#2 Ladder 1: 145ms Intact Hold (0% Drop)` — `115–175ms` hold (first step past ~120ms smoothing)
    3. `#3 Ladder 2: 195ms Intact Hold ★ (0% Drop)` — `160–230ms` hold (~3–4ft strafe jump — **START HERE!**)
    4. `#4 Ladder 3: 245ms Intact Hold (0% Drop)` — `205–285ms` hold (~4–5ft strafe jump)
    5. `#5 Ladder 4: 290ms Max Hold (0% Drop)` — `245–335ms` upper ceiling test (still 0% loss!)
    6. `#6 Big Out-of-Order +145ms (0% Drop)` — Pure 2-speed out-of-order (`+5ms` vs `+145ms`, `10%` dup, `0%` loss, no holds)
    7. `#7 Ladder 2 (195ms) — ALL Traffic (UDP+TCP)` — Exact A/B twin of `#3` to directly prove UDP vs TCP!

---

## 3. Master Summary of Tested Zones (Do NOT Repeat Broken Zones!)

| Zone Tested | Pack / Build | Result on Team B (Samsung A15, NA→EU) vs Team A (Flagship) | Verdict |
|---|---|---|---|
| Steady `+120–220ms` upload delay | Pack v2 | Ping jumped `+200ms`; Team B died behind cover while Team A stayed locked on | **BANNED — hurts Team B** |
| `Keep-Latest = 1` fast loop (`~40%` loss) | Pack v3 `#3` | Reload loops + glitching animations; failed vs high-end devices | **BANNED — breaks reloads** |
| Mild `0%–3%` loss, `65–90ms` holds/spikes | Pack v4 | Reload loops fixed, slight help on `#4/#6/#7`, but too mild (under ~120ms smoothing) | **TOO MILD** |
| **`0%` loss Intact Hold Ladder (`145 → 195 → 245 → 290ms`) + Big OOO (`+145ms`)** | **Pack v5 (`v1.2.1`)** | **READY TO TEST NEXT** (with Auto-Recorded QA Report!) | **ACTIVE TEST** |

---

## 4. Exact Next Steps for the New Chat

1. User taps **`Update`** inside `GameNet QA v1.2.0` → upgrades in 1 tap to **`v1.2.1`** (and taps **`Pull AI Profiles`** if needed so **Pack v5** is active).
2. User tests **`#3 (195ms ★)` → `#4 (245ms)` → `#5 (290ms)` → `#6 (Big OOO +145ms)` → `#7 (All Traffic 195ms)`**, then swipes down the notification bar (or opens `GameNet QA` after closing the game) and taps **`Copy Report`** → pastes it into the new chat!
3. **First thing the new chat AI checks from the pasted report:**
   * **`UDP Up` vs `TCP Up`:** If `UDP Up` is `~20–60/s`, UDP is confirmed and we stay `udpOnly = true`. If `UDP Up` is `0/s` and `TCP Up` carries the game, switch all future profiles to `udpOnly = false`!
   * **Exact ladder breaking point:** Compare which step (`145ms`, `195ms`, `245ms`, or `290ms`) finally breaks Flagship Team A's aim assist vs where Team B starts feeling too much cover/hit lag, then fine-tune via 1-tap `Pull AI Profiles` (`ai_profiles.json`)!
