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

### Step E — `GameNet QA v1.2.0` + `Pack v3` (`Anti-Aim-Assist Low-Ping Engine Upgrade`)
* *Targeted upgrade to existing Go engine + Android UI (no rebuild from scratch; 13/13 Go tests + Kotlin unit tests passing):*
  1. **Keep-Latest Micro-Hold (`stallKeepLatest`):** Holds briefly (`80–170ms`), drops stale intermediate steps, and fires only the newest 1–2 packets immediately (`0ms` trailing lag) so Team B stays responsive behind cover while Team A loses smooth tracking.
  2. **Randomized Pulse Timing (`pulseJitterMs`):** Unpredictable ON/OFF durations prevent Team A's adaptive smoother from locking onto a fixed rhythm.
  3. **Layered Pulse (`layerPulseOnBase`):** Keeps light low-ping 2-speed wobble active during short OFF gaps — eliminates `v1.1.0`'s `0.45s` completely clean spray window.
  4. **Two-Speed Bimodal Jitter (`bimodalJitter`) + Hard Delay Cap (`maxAddedDelayMs`):** Eliminates the boring bell-curve middle AND prevents `PreserveOrder` from ratcheting ping up to `+200ms`.
  5. **Live Game Traffic & Real Added-Delay Telemetry (`DashboardTab`):** Shows live `UDP Up pps (avg bytes)`, `TCP Up pps`, `Added Ping (avg ms)`, and `Peak Spike (ms)` on the Control tab.
  6. **App Quality Fixes:** Flushes held packets on direct preset switches, cache-busts `Pull AI Profiles` + Update checks for 1-second sync, and dynamically syncs Quick Dock button labels to live presets.

---

## 3. Current Next Step (Live 2-Phone QA on `v1.2.0`)

* Uninstall `v1.1.0` once on Samsung Galaxy A15 and install `v1.2.0` (`GameNetQA-arm64.apk`).
* Start with **`#3 Keep-Latest Snap — Sweet Spot ★`** (Download stays 100% clean) and note both:
  1. What **Live Traffic Monitor** reports (`UDP Up /s`, `TCP Up /s`, `Added Ping`, `Peak Spike`).
  2. How Team A's aim assist & instant-kill rate behave vs. Team B's cover survival across `#3 Snap Sweet Spot`, `#4 Random Micro-Hitch`, `#5 Two-Speed Spike`, `#6 Zero-Ping Burst Drops`, and (if live monitor shows TCP gameplay) `#7 Keep-Latest Snap (All Traffic)`.
