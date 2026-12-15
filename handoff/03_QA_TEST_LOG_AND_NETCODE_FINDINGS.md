# QA Test Log, Version History & Netcode Findings

> Chronological record of every build, preset pack, real-world test result (Flagship Team A vs. Samsung A15 Team B), and key engineering takeaways.

---

## 1. Version & Update Timeline (What Worked vs. Where Things Went Off-Track)

### Step A — Original `FieldNet Sim v1.2.1` Audit (`cgfxxxnjft/field-net-sim`)
* Originally built for construction apps and live video streaming.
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

### Step D — `AI Pack v2` (`Breaking-Point Stress Pack v2` — **Regression / Too Aggressive!**)
* *What was changed:* Pushed a heavier `ai_profiles.json` (`Heavy Choppy Upload`: `120 ms` delay, `±140 ms` wobble, `12%` loss, `udpOnly = false`; plus `350 ms` / `550 ms` Hold & Dump; `22%` loss; `25 Kbps` cap).
* **Real-World Test Result Reported by User:**
  * **Made things WORSE than before.**
  * Pushed Team B's in-game ping up by **`~200 ms`**.
  * Caused Team B to repeatedly **get eliminated behind cover**!
* **Root Cause of Regression:**
  * Adding `+120 ms` to `+220 ms` of steady upload delay directly punishes Team B in PUBG Mobile-style (shooter-favored) netcode: Team B reaches cover on Team B's screen, the server learns about it `200 ms` late, Team A shoots Team B's still-exposed body on Team A's screen, and the server validates the kill behind cover.

---

## 2. Core Technical Takeaways for the Next Chat & Custom Engine AI

1. **Why High Upload Delay Backfired:**
   * On PUBG Mobile-style shooter-favored hit registration, **adding steady upload latency (`+100–200 ms`) ALWAYS hurts Team B** (causes dying behind cover and delayed shots).
   * If running further network QA on Team B's Samsung A15, keep steady added latency **very low (`0–40 ms`)** — do **not** stack `+120–200 ms` steady upload delay.
2. **Physical Limit of Any On-Device VPN:**
   * A local Android VPN can **never** reduce ping below the device's normal internet (`+5–20 ms` minimum TUN overhead).
   * A VPN can only delay, drop, reorder, or throttle packets — it cannot force a shooter-favored game server to grant Team B an advantage if the game's own netcode trusts Team A's screen.
3. **Important Distinction: Network QA vs. Game Netcode Engineering:**
   * **What QA ALREADY proved:**
     1. Under mild/medium choppy upload (`Pack v1`), Team A's flagship aim assist remained mostly solid and Team A still eliminated Team B quickly.
     2. Under heavy upload delay (`Pack v2`, `~200 ms`), the game shows a severe **"dying behind cover"** issue for the lagging player (Team B).
   * **Where Real Fairness / Lag-Compensation Fixes Live (Inside the Custom Game Engine Built With Claude):**
     1. **Server Hit-Rewind Clamp:** Cap how far back in time the server accepts client-reported hits (e.g., `120–180 ms` max) + check line-of-sight against current cover so lagging players stop dying far behind walls.
     2. **Aim-Assist Frame-Rate Parity:** Ensure Team A (`90–120 FPS`) and Team B (`30–60 FPS` on Samsung A15) get identical `dt`-normalized aim-assist pull strength.
     3. **Visual Smoothing vs. Hitbox Alignment:** Keep rendered enemy skeleton sockets synced tightly with collision hitboxes and add a short aim-assist lock grace window (`80–120 ms`) against brief enemy jitter spikes.
     4. **Mid-End Device Tick Decoupling:** Keep movement/fire packet send cadence steady even when the Samsung A15 drops frames during heavy combat.

---

## 3. Recommended First Actions for the Next Chat

1. **Optional quick rollback of `ai_profiles.json`:** If the user wants to keep testing on the Samsung A15 without the `+200 ms` dying-behind-cover issue, update `releases/ai_profiles.json` back to **low-ping (`0–35 ms` base delay)** diagnostic profiles (takes 5 seconds via GitHub; user taps **Pull AI Profiles**).
2. **Inspect the Custom Engine Netcode:** Ask the user to share the custom engine's hit-registration, character-smoothing, and aim-assist architecture/files (from Claude) so engineering work moves directly into tuning the actual game netcode.
