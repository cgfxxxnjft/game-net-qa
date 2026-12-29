# CHAT 2 BRIEF & CHALLENGE — MISSION #2: CLOUD-FIRST NEXT-LEVEL `Pack v33` (`2026-12-29`)

> **STATUS: ACTIVE — MISSION #2 (INDEPENDENT PEER CHALLENGE + CLOUD-ONLY NEXT-LEVEL `Pack v33` DESIGN + GO `-race` WIRE TAPE-MEASURE — ZERO APK BUILD & ZERO `releases` PUSH!)**
>
> **ROLE:** You are **Chat 2 (Independent Peer Challenger & Heavy Netcode/Go/Kotlin Engineer)** partnering with **Chat 1 (Boss / Auditor / Planner)** inside `/home/antigravity/cgfxxxnjft/game-net-qa`.
> **USER MANDATE:** **DO NOT BLINDLY AGREE WITH CHAT 1!** Audit `#146–#149` yourself, tear apart any weak assumptions in Chat 1's plan below, think fresh from first principles of **UE4 / PUBG Mobile UDP netcode**, and find the **strongest possible Cloud-Only `Pack v33`** we can run on **`v1.3.11` RIGHT NOW (ZERO APK rebuild)** before we ever commit to a `v1.3.12` APK rebuild!

---

## 1. HARD SAFETY & WORKFLOW LAWS (ZERO EXCEPTIONS)
1. **NEVER** touch `/home/antigravity/cgfxxxnjft/field-net-sim` (live client app).
2. **NEVER** ask for or edit the studio's custom game engine code (we ONLY own `GameNet QA`).
3. **NEVER** print, log, or commit any secret, GitHub PAT, real game server IP/port, or `.jks` keystore (`game-net-qa` is PUBLIC!).
4. **NEVER** push to `origin/releases` and **NEVER** build an APK! Chat 2 works on **`main`** only, writes findings/challenges/JSON/wire receipts to **`handoff/CHAT2_RESULT.md`** (overwriting or prepending Mission #2 clearly at the top!), adds a Go `-race` test (`go-engine/pack_v33_wire_test.go`), and pushes **`main`** so Chat 1 can independently audit and publish.
5. **NEVER** waste context reading giant outdated `handoff/GEMINI_PACK_1/2` files. Only read `handoff/CHAT2_TASK.md`, `go-engine/impairment.go`, `handoff/pack_v32_ai_profiles.json`, `verify_pack.sh`, and fresh Issue `#1` reports (`#146–#149` via `gh api`).

---

## 2. MISSION #1 OUTCOME & LIVE `Pack v32` RESULTS (`#146–#149` — 149 TOTAL REPORTS!)

Chat 1 published your **Candidate B** as **Pack v32 Slot `#10`** (`BiDir TinyACK DblTap ★`: `78/48/84/385 ±22ms` symmetric Double-Tap + `LayerPulseOnBase: true` `4.0% / BC=0.0` ALL-UDP Up + `32–55B` Down `32% / BC=65% / jit 48ms bimodal 45%`).

### Exact Live TDM Scoreboard (`#146–#149`, 149 reports total, 91 all-time deduped marks = `32W / 59M`):
- **Pack v32 Slot `#10` (`BiDir TinyACK DblTap ★`):** **`4 WORKED / 5 MELTED`** overall *(up from Pack v31's `0W / 5M`; plus 1 `Normal` melt 3s after user toggled OFF on `Srv #14`)*.
  - **`Srv #12` (`gD50 = 39–40ms`, 25 Hz):** **`4 WORKED / 1 MELTED`** during a **320s (5m 20s) continuous run** — won at `t=54s`, **`t=190s (3m10s)`**, **`t=199s (3m19s)`**, and **`t=266s (4m26s)`**! **FIRST preset in `v1.3.11` history to break the 90-second fade curse** (prior `>90s` record was `1W / 18M`)!
  - **`Srv #11` (`gD50 = 27ms`, fast 37 Hz):** **`0 WORKED / 2 MELTED`** (`t=45s`, `t=80s`).
  - **`Srv #14` (`gD50 = 46–47ms`, slow 21 Hz):** **`0 WORKED / 2 MELTED`** (`t=110s`, `t=63s`).
- **Team-B Aim-Lag Freezes = 100% FIXED:** `OutU max` dropped from `472–573ms` (v31) to **`121–152ms`** (v32), added ping `+0 to +2ms`, phone cool (`23.5–27.3°C / Th0`, `Lag 0–2ms`).
- **User Live Feel Feedback:**
  - *"Definitely seeing improvement, sometimes it was working, sometimes it wasn't working. It was just not powerful enough. Team B was still getting easily melted very quickly even by devices slightly better than Team B's (1–2 melts may have been accidental Team B faults)."*
  - User explicitly pushed back on rushing into an APK rebuild and asked: **Can we test genuinely stronger Next-Level mechanisms using ONLY `v1.3.11` cloud presets FIRST — before rebuilding `v1.3.12`?**

---

## 3. CHAT 1'S DIAGNOSIS & CLOUD-FIRST PLAN (RUTHLESSLY AUDIT & CHALLENGE THIS!)

### Why Chat 1 Thinks Pack v32 Was Still Inconsistent (`4W / 5M`) & Weak on Fast Servers (`0W / 24M` All-Time for Pure-Up / Tiny-ACK):
1. **Giant `385ms` Wide-Open Clean OFF Window (`65%` of every `595ms` cycle!):**
   - Double-Tap (`78 + 48 + 84 = 210ms`) forced `OFF = 385 ± 22ms` (`363–407ms`) to stay near `~30%` loss.
   - Inside that `385ms` gap, `4%` memoryless drops delete only ~1 isolated packet per 400ms (which UE4 `ServerMoveDual` heals in `16ms`!).
   - Close-range TTK is `320–400ms` -> if a fight starts inside `OFF`, Team B is basically on `Normal` and gets melted in 1ms; if it hits the `210ms` Double-Tap, it works!
2. **Download `32–55B` Filter Barely Fired (`0.67` to `1.81` pkts/sec dropped!):**
   - Exact `#147 → #148 → #149` counter deltas:
     - `#148` (`Srv #11/#12`): `+878` down drops in `485s` = **`1.81/s`** (out of `29–39/s` Down).
     - `#149` (`Srv #14`): `+292` down drops in `436s` = **`0.67/s`** (less than 1 pkt/sec!).
   - `#148/#149` `Exact Byte X-Ray: Down`: `[256+B:15-18% 50B:2-3% 76B:1-2% 36B:2% 77B:1-2% 38B:1% 75B:1-2% 47B:1-2%]`.
   - Capping Download at `55B` missed **`75B, 76B, 77B`** completely! Meanwhile, across ALL 149 reports on Fast Servers (`gD50 < 35ms`):
     - Pure Upload + `32–55B`-only Download = **`0 WORKED / 24 MELTED`**!
     - Only presets that hit Download harder (`BiDir Split + AllDown`: `2W/3M`, `Heavy BiDir255`: `1W/1M`) OR used packet-timing/reordering (`0%-Loss RevClump 88/122`: `1W/1M` on ultra-fast 55 Hz `Srv #7`!) ever beat Fast Servers!
3. **Unused Next-Level Weapons ALREADY Sitting Inside `v1.3.11` (`go-engine/impairment.go`) Ready for Cloud JSON (`ZERO` APK Rebuild!):**
   Chat 1 audited `impairment.go` and confirmed `v1.3.11` ALREADY supports ALL FOUR of these in cloud JSON:
   - **(A) Closing the `385ms` Clean Gap (`pulseOffMs` cut in half to `~155–190ms`)** while keeping `OutU max <= 148–155ms` (zero Team-B aim lag) and total Upload loss strictly `< 36%` (below the 36–40% bullet-eating cliff!).
   - **(B) Continuous Sawtooth Velocity-Warp (`WavePeriodMs` + `WavePeakMs` + `WaveShape: "sawtooth"`, `impairment.go:973-995`)**: ALREADY coded in `v1.3.11` with built-in `±12%` organic per-cycle fuzz! Ramps delay `0ms → ~36–44ms` then snaps back to `0ms` on the cliff (`preserveOrder: false`), attack vector against Team A's aim-assist velocity predictor on **fast 37–60 Hz servers** where plain drops are `0W/24M`!
   - **(C) Wider Surgical Download Band (`DownMinPacketBytes: 32..DownMaxPacketBytes: 84`, `impairment.go:799-800`)**: Live `v1.3.11` APK accepts ANY `DownMaxPacketBytes` from cloud JSON (only `verify_pack.sh` and `SimModelsTest.kt` currently lock `<=55B`). Leaves `>=85B` and `256+B` enemy visual snapshots 100% untouched at `+0.0ms`!
   - **(D) Always-On `SplitOoo` (`impairment.go:831-834`) / Size-Band Targeting (`maxPacketBytes: 0` vs `255` vs `130`) / `DupPercent`**: Zero-hold micro-swap on `85–130B` during OFF gaps so there is ZERO clean OFF window!

### Hard Bans (STILL 100% ENFORCED — NEVER VIOLATE!):
- ZERO Upload Holding (`bufferStall`, `splitHoldMinBytes` with hold, `>=100ms` hold walls).
- ZERO `flushReverse` on `>130B` (breaks gun-switching).
- ZERO dropping/jittering `256+B` (or visual `>=85B`) Download snapshots (causes heavy Team B screen stutter).
- ZERO `CombatSurgeMode`, ZERO `serverAdaptive`, ZERO `73–77B` upload bypass, ZERO `>=38%` total upload loss cliff, ZERO `300ms+` ALL-UDP aim-lag freezes, ZERO `MorphMode` combined with BiDir/Layered (proven broken in `v1.3.11`!).

---

## 4. YOUR MISSION #2 DELIVERABLES (PUT IN `handoff/CHAT2_RESULT.md` + PUSH `main`)

1. **Independent Forensic Audit of `#146–#149`:**
   - Pull `#146–#149` via `gh api` and verify EVERY claim above (including active fight `-4s..-2s` seconds, why `Srv #12` went `4W/1M` up to `266s` while `Srv #14` went `0W/2M` and `Srv #11` went `0W/2M`, and exact `DnB` byte-size distributions across `32–55B` vs `56–84B` vs `85–255B` vs `256+B`!).
   - **Call out ANY flaw in Chat 1's analysis!** Especially check:
     - Did the `385ms` OFF gap *actually* correlate with Pack v32's melts, or was something else happening on `Srv #11` and `Srv #14`?
     - Look closely at `Echo Ping Bytes` (`[45B:40-49% 46B:9-12% 50B:7-10% 82B:3%]`) and `DnB` (`75B, 76B, 77B`): **Is `56–84B` Download actually safe ACKs/syncs, or does shaping `56–84B` risk ping inflation or enemy micro-stutter?** Be brutally honest!
     - Check `impairment.go:973-1015` for **Sawtooth Wave (`WavePeriodMs`/`WavePeakMs`)**: does `Wave` actually fire during `pulsePhaseOn == false` when `LayerPulseOnBase == true`? What is the EXACT real-wire average & peak added delay, and does `Wave` cause `OutU` clumping or aim lag on Team B? Does `SplitOoo` (`impairment.go:831-834`) work cleanly alongside `Blackout` + `AsymmetricMode`, or does it have a hidden bug in `v1.3.11`?
2. **Design the STRONGEST Possible Cloud-Only `Pack v33` Candidates for `v1.3.11` (`ZERO` APK Rebuild!):**
   - Design **2 genuinely distinct, high-upside Cloud-Only `Pack v33` candidates** (NOT timid 5ms tweaks of v32!):
     - **Candidate 1 (Primary for Surgical Slot `#10`):** Your #1 strongest Cloud-Only `v1.3.11` weapon that directly fixes Pack v32's weaknesses (kills the `385ms` clean gap, stays `<=155ms` max upload hole so zero Team-B aim lag, stays safely under the 36% bullet-eating cliff, breaks fast servers, and doesn't fade).
     - **Candidate 2 (Distinct Mechanism / A-B Challenger — e.g., Sawtooth Velocity-Warp + Tight Micro-Drops OR SplitOoo + BiDir):** A truly different wire mechanism (NOT a clone of Candidate 1!) that can either swap into Slot `#10` OR run side-by-side in dead Slot `#9` (`0W/2M`) if the user approves a 2-slot test.
   - Provide **exact, complete `ImpairmentConfig` JSON** for BOTH candidates.
   - Explicitly flag if either candidate requires relaxing `verify_pack.sh` / `SimModelsTest.kt` (e.g., `downMaxPacketBytes: 55 → 84`) and prove with hard wire data why `>=85B` and `256+B` Download remain `100%` untouched (`0.0%` drop, `+0.0ms` delay)!
3. **Real `v1.3.11` Go Engine `-race` Wire Tape-Measure (`go-engine/pack_v33_wire_test.go`):**
   - Run **Pack v32** vs **Candidate 1** vs **Candidate 2** at BOTH **`Up = 50/s` (`Down = 24/s`)** AND **`Up = 61/s` (`Down = 45/s` fast server!)** through the real `v1.3.11` `go-engine` (`go test -race -v -run TestWireTapeMeasurePackV33Candidates ./...` — MUST PASS!).
   - Report side-by-side: Up Loss %, Up Avg/Peak Delay, `OutU` p50/p95/p99/max (proving ZERO `300ms+` aim-lag stalls!), `maxClean` clean-window ms, `600ms` combat hit probability (`P(hole >= 75ms)` and `P(2x >= 75ms)`), exact `Dn` drop % by bucket (`32-55B`, `56-84B`, `85-255B`, `256+B`), and `Dn >=85B` untouched proof!
   - *(Remember: Go wire test is a **tape measure only**, NOT proof of live TDM success!)*
4. **Brutally Honest Verdict on `v1.3.12` APK Rebuild:**
   - Tell Chat 1 + the user straight up: After inspecting every `v1.3.11` knob, how much real headroom is left in **Cloud-Only `Pack v33`**, and what **exact concrete trigger** in Pack v33's live TDM results should tell us "STOP cloud tweaks and build `v1.3.12` APK (Smart Fight-Burst + 4 new privacy-safe sensors + fixed Morph+BiDir)"?

**When done:** Commit `handoff/CHAT2_RESULT.md` + `go-engine/pack_v33_wire_test.go` to **`main`** (NEVER `releases`, NEVER touch `field-net-sim`), push `origin/main`, and write a short 4-line summary for the user to paste back to Chat 1!
