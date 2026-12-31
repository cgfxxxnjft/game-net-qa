# GameNet QA — Compact Test Data & Proven Winners Summary (`#1`–`#177`)

> **Data Scope:** `177` live TDM reports on GitHub Issue `#1` (through `2026-12-31`, including first live **Pack v36** run in `#177`). Pull full raw reports anytime with:
> `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`

---

## 1. Big-Picture Data Patterns Across All `177` Live Reports

* **Two Distinct Failure Modes Causing Inconsistency:**
  1. **Clean-Gap Coin Flip (`v1.3.12` `3s Strip(100ms)` sensor across all `22` live marks in `#168–#177`):**
     * Longest clean gap `maxCln <= 200ms`: **`4 WORKED / 6 MELTED`** (ALL 4 `v1.3.12` wins happened here!).
     * Longest clean gap `maxCln >= 300ms`: **`0 WORKED / 12 MELTED`** (**ZERO wins out of 12 fights** whenever a `>=300ms` clean gap occurred!).
  2. **1–6 Minute Fade / Adaptive Smoother Stretch (Still Unsolved by Flat 24/7 Presets!):**
     * Elapsed-time cliff across historical marks: `0–60s` = **`19 WORKED / 40 MELTED`** vs `60–120s` = **`7 WORKED / 35 MELTED`**.
     * **Report `#163` (Minute 6):** Pack v33b worked early, then at `5m 57s → 7m 05s` of nonstop `31–34%` loss suffered **5 consecutive `<1ms` melts in 68 seconds** while the A15 was ice-cold (`27.4°C / Th0`, `0ms` Lag, `655–695M` RAM).
     * **Report `#177` (Minute 4:19 — Pack v36):** After `2m 01s` on `#10 TightRenew` + `2m 17s` on `#9 v8+BiDir` (continuous `31–36%` loss on `Srv #14`), `#9` won at `46s` (`23:29:24`), hit a brief ISP/scheduler spike (`23:30:09–49`: `ISP 75ms / EU 172ms`, `Lag 15–20ms`), and then even AFTER ISP & Lag returned to normal (`28.4°C / Th0`, `Lag 2–4ms`, `ISP 27ms / EU 136ms`, `maxCln=100–200ms`), suffered **3 consecutive `<1ms` melts in 29 seconds** (`23:30:55`, `23:31:13`, `23:31:24`)!
* **Server Tick Rate & Download BiDir Effect:**
  * Fast servers (`Down gap <36ms`, ~`30–37 Hz`): **`11 WORKED / 67 MELTED`** historically (much harder!).
  * Slower servers (`Down gap >=36ms`, ~`25 Hz`): **`15 WORKED / 28 MELTED`**.
  * **Strict `32–55B` Download BiDir** (shaping ONLY tiny `32–55B` ACKs, leaving `>=56B` / `256+B` visuals 100% untouched) accounted for **9 of 10** fast-server wins and **6 of 7** wins past `90s`.
* **Observed Live Traffic Signature (`5s Replay` Across `128+` Fights):**
  * Upload rate at locked 60 FPS: `~50–60 pps` (`~16–18ms` median gap, `~33–38ms` p95).
  * Download rate: `~27–40 pps` (`D=27ms` on fast servers, `D=36–39ms` on slow servers).
  * Real game echo packets: **`45B` (~55%) / `46B` (~15%)** (NOT `50B`).
  * In `128 / 128` marked fights, `>=85B` packets (`>=20%`) appear `1–4s` before the fight ends (`120 / 124` had `>130B >= 5%` in `-4s..-1s`).
  * During death/respawn lull, `<60B` tiny packets jump to **`~88%`** with near-zero `>=85B` traffic.
* **Device Health vs Outcome:** Across all reports, phone temperature (`26–31°C / Th0`), RAM (`520–690M`), and base EU ping (`135–155ms`) showed no consistent separation between wins and melts (except brief transient ISP spikes like `23:30:19` in `#177`).

---

## 2. Presets That Previously Worked (Exact Configs & Raw Counts)

| Pack / Preset | Exact Core Wire Settings | Live Track Record & Why It Mattered |
|---|---|---|
| **Pack v36 `#9 v8+BiDir★`** *(LIVE now, `#177–#179`)* | Exact old Pack v8 `#7` (`ALL UDP`, `blackout`, `75/165 ±30ms`, `+0ms` Up) + strict `32–55B` BiDir | **`2W / 3M`** across `9m 09s` (won at `46s` in `#177`, survived `3m 45s` with `0` melts in `#178`, won at `23:53:22` in `#179`, faded with `3M` in 29s at minute `4:19` of `#177`). Best of Pack v36 so far, but causes stuttering, ghost damage (`UpDrp 4.6a/s`), and late-match fade. |
| **Pack v36 `#10 TightRen★`** *(LIVE now, `#177–#179`)* | `ALL UDP`, `renewalChaos` `54–102ms` drop / `134–184ms` clean, `+0ms` Up + strict `32–55B` BiDir | **`0W / 3M`** across `5m 01s` (survived `2m 27s` on fast `27ms` `Srv #10` with `0` melts, then `1M` in `#177` and `2M` inside `33s` in `#178/#179`). |
| **Pack v35 `#7 BiDir-Drift`** *(Benchmark in v36 `#7`)* | `ALL UDP`, `morphMode="bidir_drift"` (`6–10s` rotating `M1-Renew` / `M2-DblTap` / `M3-Saw`) + strict `32–55B` BiDir | **`2W / 3M`** in Pack v35 (`2W / 4M` incl. `#168`). Best of Pack v35 (`4m 13s` on fast `Srv #13`, `1W/1M`), *but* opened `300ms` clean gaps (`0W/2M` when `maxCln=300ms`) and felt weaker than early Pack v8. |
| **Pack v32 `BiDir TinyACK DblTap`** (`#148–#152`, `#163`) | `<=255B`, Double-Tap `78/48/82/385 ±20ms`, `+0ms` Up + strict `32–55B` BiDir | **`6W / 10M`** (`4W / 1M` on slow `Srv #12` across `5m 20s` — winning at `54s`, `3m 10s`, `3m 19s`, `4m 26s`; `2W / 4M` on fast `Srv #18`). Failed past Minute 6 in `#163` (`5M` in 68s) and had wide `385ms` clean gaps. |
| **Pack v28 `#8 Zero-Timer Organic 30/76`** *(Locked in `#8`)* | `42–255B`, `loss=30%`, `burstCorr=76%`, `+0ms` Up, Upload only | **`6W / 2M`** on slow servers (`D >= 35ms`), **`0W / 6M`** on fast servers (`D < 35ms`, opens `400–1500ms` clean gaps & `330–566ms` freezes). |
| **Early Pack v8 `#7`** *(Locked in `#3`)* | `ALL UDP`, `blackout`, `75/165 ±30ms`, `+0ms` Up, Upload only (NO BiDir) | **`4W / 1M`** historically — user reports early v8/v10 felt **much stronger** in raw aim-assist break than v32–v35, *but* inconsistent/faded over time. Never opened `>=200ms` clean gaps (`135–195ms`). |
| **Early Winners (`#1`, `#2`, `#4` locked)** | `#1`: Pack v14 `#4` Classic Morph (`<=130B`, `+2ms`); `#2`: Pack v15 `#6` Locked `1.22x` (`<=130B`, `+0ms`); `#4`: Pack v18 `#7` Split Morph (`<=130B`, `34ms` tail) | Earlier baseline winners kept locked in slots `#1–#4` for A/B checks (note: all Upload-only, no Download BiDir). |

---

## 3. Current Live `Pack v36` Lineup (`releases/ai_profiles.json` — Through `#179`)

* **Slots `#1–#4` & `#8`:** Locked historical baselines (byte-identical to `handoff/pack_v28_ai_profiles.json`).
* **5 Active Pack v36 Slots** (all use strict `32–55B` Download BiDir; verified `Dn260B=118/118 del=0` & `Dn56B=59/59 del=0` in `go-engine/pack_v36_wire_test.go`):
  * **`#10 TightRen★` (`all_traffic_195`):** Renewal `54–102 / 134–184ms`, `+0ms` Up (`UpLoss ~34.9%`, `maxCln=100ms`). **Tested (`#177–#179`, `5m 01s`): `0W / 3M`.**
  * **`#9 v8+BiDir★` (`strong_ooo_0loss`):** Blackout `75/165 ±30ms`, `+0ms` Up (`UpLoss ~31.9%`, `maxCln=100ms`). **Tested (`#177–#179`, `9m 09s`): `2W / 3M` (faded at `4m 19s`).**
  * **`#6 TightLayer` (`new_deep_wall_130_ctrl`):** Blackout `66/165 ±22ms` + `5%` scatter (`layerPulseOnBase`), `+0ms` Up (`UpLoss ~33.2%`, `maxCln=200ms`). **UNTESTED (`0s`).**
  * **`#5 Deep132★` (`new_zero_loss_deep_165`):** Renewal `84–132 / 195–245ms`, `+0ms` Up (`UpLoss ~34.0%`, `maxCln=200ms`). **UNTESTED (`0s`).**
  * **`#7 BiDir-Drift` (`jiggle_clump`):** Pack v35 3-phase morph (`M1-Renew` / `M2-DblTap` / `M3-Saw`) kept as benchmark.

---

## 4. Proven Dead Ends (Avoid Repeating Unless Mechanics Fundamentally Change)

| Mechanism Tested | Live Result | Observed Failure Reason |
|---|---|---|
| **Upload Holding / Buffer Stall (`bufferStall`, `splitHoldMinBytes`, 0%-loss Stop-and-Sprint)** | `0W / ~24M` | Server absorbs held-then-flushed batches smoothly; inflates Team B latency without breaking aim assist. |
| **Download Shaping `>55B` (`32–84B` in v33 `#10`, `AllDown` in v26b)** | `0W / 5M` + heavy stutter | Drops/delays game state snapshots & sync packets; causes visible screen stutter for Team B. Strictly stay `32–55B` if shaping Download. |
| **`>=38–40%` Total Upload Loss (Packs v3/v9/v16/v30)** | Bullet/reload failure | Eats Team B's own shots and reloads. |
| **Wide Clean Gaps `>=300ms` (v35 `#10 Under-23%` `0W/2M`, `#9 Punch-19%` `0W/2M`, `#6 Stealth-Saw` `0W/1M`)** | `0W / 12M` when `maxCln >= 300ms` | Leaves long smooth windows where Team A locks on and beams in `<1ms`. |
| **Existing `CombatSurgeMode` (`impairment.go:3140-3255`)** | `0W / 6M` | Hardcoded to wait for `>=4` `>130B` packets (or `>=10` `>=85B`) inside a `300ms` window while walking at wide `430ms` gaps — too late on fast duels/ambushes. |
| **`flushReverse` on `>130B` packets** | Broken controls | Breaks reloads & gun-switching. |
| **`doubleTapGapMs <= 36ms` (Pack v33 `#10`)** | `0W / 5M` | Below A15's `45–51ms` `Gap U95`, gluing `ON1+ON2` into `200–486ms` aim-lag stalls. |
| **Unbounded `burstCorrelation: 78%` ALL-UDP (v31 `#10`)** | `0W / 5M` | Rolls `472–573ms` freezes that lag Team B's own aim right in front of Team A. |
| **`DupPercent` / `SplitOoo`+`Blackout` / `serverAdaptive` / Full-Time Heavy Sawtooth (`280/36ms`: `1W/5M`)** | Dead / Harmful | UE4 ignores duplicate packet IDs; `SplitOoo` bypasses `Blackout`; full-time `+14–20ms` upload delay hurts fast/late duels. |

---

## 5. Crucial User Side-Effect Observations (`#177–#179`) & Open Problem Statement

* **Three Side Effects Reported Live on Pack v36 (`#10` & `#9`):**
  1. **Visible Stuttering on Team B's Screen:** Likely driven by rapid `~4×/s` `75–105ms` Upload blackouts triggering UE4 `ClientAdjustPosition` corrections AND/OR `32–55B` Download `50ms` bimodal jitter pushing `OutD` from `45ms → 82(126)ms` (can be isolated immediately by A/B testing Slot `#3` exact v8 `#7` Upload-only vs Slot `#9` v8 `#7` + BiDir!).
  2. **Team B's Own Aim Assist Breaking + Ghost Damage ("damage shows on screen, doesn't count"):** Pack v36 drops `ALL UDP` at `32–36%`, killing **`3.0–4.7/s` `>130B` action/firing packets (`UpDrp 14.7m/4.6a`)** — client shows local hit visuals, but server never receives ~1/3 of Team B's shots!
  3. **Complete End-of-Game Fade (`Minutes 4–6`):** Flat nonstop `31–36%` loss stretches the game's adaptive interpolation buffer past `150ms`, so `#9` stops working completely late-game while Team B STILL suffers stuttering & dropped shots.

* **Completely Open for Fresh First-Principles Solutions:** Prior chat noted one untested engine idea (auto-quiet/respawn shrink when `<60B` ~88% + `<20ms` 1-packet combat snap + protecting `>130B` firing packets + fixing `45B/46B` `EchoRttMs` & `React Srv` in `impairment.go:660-696`) — **treat that strictly as one optional hypothesis to challenge, improve, or completely replace!**
