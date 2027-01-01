# GameNet QA — Compact Test Data & Proven Winners Summary (`#1`–`#195`)

> **Data Scope:** `195` live TDM reports on GitHub Issue `#1` (through `2026-12-31`, including full Pack v36 `#177–#180`, Pack v37 `#181–#193`, and `79s` unmarked Pack v38 `#195`). **Live Cloud Pack:** **`Pack v39` (`Sub-140ms Anti-Freeze — Tight-Ceiling BiDir`, commit `6dd3d07`)**. Pull full raw reports anytime with:
> `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`

---

## 1. Key Empirical Findings Across All `195` Live Reports

* **`OutUmax >= 140ms` Upload Freeze Cliff (120-Fight Forensics `#131–#195`):**
  * **`OutUmax < 140ms`**: **`13 WORKED / 8 MELTED`**
  * **`OutUmax >= 140ms`**: **`12 WORKED / 87 MELTED`** (`6W/43M` at `140–169ms`, `2W/22M` at `170–219ms`, `4W/22M` at `220ms+`)
  * Hostile-checked: even in the **previous 10s slice BEFORE the fight**, `<140ms` went `13W/27M` vs `140–169ms` at `5W/32M`. Same split inside identical presets (`BiDir TinyACK DblTap`: `5W/2M` vs `2W/14M`; `Pack v37 #9`: `2W/2M` vs `1W/6M`; `Pack v37 #10`: `1W/0M` vs `2W/8M`). `OutU p95 70–94ms` went `6W/8M` vs `116ms+` at `1W/22M`.
  * Root cause: blind wall-clock pulses (`82±26 = up to 108ms`, `88±24 = up to 112ms`) + A15 `30–35ms` spacing leaked `140–208ms` holes in `109/136` slices of Pack v37 `#10` and `61/83` slices of `#9` → froze Team B into a sitting duck for Team A's aim assist (1ms melts) and ratcheted the adaptive smoother upward.
* **Clean-Gap Wall (`v1.3.12` `3s Strip(100ms)`):** Whenever `maxCln >= 300ms`, live score is **`0 WORKED / 15 MELTED`** (**ZERO wins**!). Every `v1.3.12` win happened strictly at `maxCln <= 200ms` (`100–200ms`).
* **Download BiDir & Super-Bullet Check (`#177–#195`):**
  * Removing `downJitterMs = 50` → `0` dropped `OutD p95` from `78–85ms → 54–56ms` and fixed Team B's aim assist breaking.
  * Pack v37 final scores (`#181–#193`): **`#10 Safe88` `3W / 8M`** (`0.0a/s` bullet drops) and **`#9 v8+0Jit` `3W / 8M`** (`2W/0M` for `4m 55s` past Min 6:30 on `27ms` `Srv #63`).
  * Pack v39 combines Sub-140ms Upload ceilings (`56–70ms ±10–12ms`) with clean `16%` (`0%` burst, `0ms` jitter) vs `0%` Download A/B controls.
* **Debunked Approaches & Known Sensor Bugs:**
  * Old `v1.3.13` "Two-Tier `145–175ms` punches" **DEBUNKED** (pushes straight into the `12W/87M` freeze cliff!).
  * Naive `45B` `EchoRttMs` swap **TRAP** (`45B/46B` is `45–55%` of all Upload traffic every ~35ms -> bogus collisions).
  * Packet-size "combat detection / auto-quiet" **DEBUNKED** (`>130B` appears in `430/437` = `98%` of 10s slices).
  * `v1.3.12` Sensor #4 bugs (`impairment.go:660-696`): `React Srv` `350ms` overwrite / `10s` rollover artifact; `EchoRttMs` filters `50B`.

---

## 2. Presets That Previously Worked (Exact Configs & Raw Counts)

| Pack / Preset | Exact Core Wire Settings | Live Track Record |
|---|---|---|
| **Pack v37 `#9 v8+0Jit★`** (`#181–#193`) | `ALL UDP`, `blackout 82/162 ±26ms`, `+0ms` Up + `0ms`-jit `32–55B` BiDir (`38%/68%`) | **`3W / 8M`** (`2W/0M` for `4m 55s` past Min 6:30 on `27ms` `Srv #63` when `OutUmax=133–134ms`!) |
| **Pack v37 `#10 Safe88★`** (`#181–#193`) | `<=130B`, `blackout 88/162 ±24ms`, `+0ms` Up + `0ms`-jit `32–55B` BiDir (`38%/68%`) | **`3W / 8M`** (`0.0a/s` bullet drops fixed Team B aim assist & hit-reg, `14m` `1W/0M` streak) |
| **Pack v36 `#9 v8+BiDir★`** (`#177–#180`) | `ALL UDP`, `75/165 ±30ms`, `+0ms` Up + `50ms`-jit `32–55B` BiDir | **`2W / 4M`** (`14m 55s`; stuttered from `+50ms` Download jitter, faded at `4m 19s`) |
| **Pack v35 `#7 BiDir-Drift`** (`#168–#172`) | `ALL UDP`, `morphStyle="bidir_drift"` + `32–55B` BiDir | **`2W / 4M`** (`4m 13s` on fast `Srv #13`, opened `300ms` gaps) |
| **Pack v32 `BiDir TinyACK DblTap`** (`#148–#163`) | `<=255B`, `78/48/82/385 ±20ms` + `32–55B` BiDir | **`7W / 16M`** (`5W/2M` at `OutUmax<140ms` vs `2W/14M` at `>=140ms`!) |
| **Pack v28 `#8 Organic 30/76`** *(Locked `#8`)* | `42–255B`, `loss=30%`, `burstCorr=76%`, Up only | **`6W / 2M`** slow servers, **`0W / 9M`** fast servers (`300–1500ms` gaps + `330ms` freezes) |
| **Early Pack v8 `#7`** *(Locked `#3`)* | `ALL UDP`, `75/165 ±30ms`, `+0ms` Up only | **`4W / 1M`** early (`#4–#9`), weak vs BiDir in `#180` |

---

## 3. Current Live `Pack v39` Lineup (`releases/ai_profiles.json` — Ready for `#196+`)

Slots `#1–#4` & `#8` locked verbatim to `pack_v28`. Active 5 slots (`symmetricOnJitter=true, downJitterMs=0, downBurstCorr=0.0, bimodalJitter=false`; Go `-race` verified `MaxAllGap=88–106ms`, `maxCln<=100ms`, `+0ms` Up):
* **`#10 Sub140-ALL★` (`all_traffic_195`):** `66/132 ±12ms ALL UDP` + light scattered `16%` (`0%` burst) `32–55B` BiDir.
* **`#9 Sub140-Safe★` (`strong_ooo_0loss`):** Shot-Safe `70/130 ±12ms <=130B` + light scattered `16%` (`0%` burst) `32–55B` BiDir.
* **`#7 Sub140-Dbl★` (`jiggle_clump`):** Ultra-Tight Double-Tap `56/60/60/154 ±10ms <=130B` + light scattered `16%` (`0%` burst) `32–55B` BiDir.
* **`#6 Sub140-ALL0★` (`new_deep_wall_130_ctrl`):** `66/132 ±12ms ALL UDP` Pure-Upload Control (`0%` Download).
* **`#5 Sub140-Saf0★` (`new_zero_loss_deep_165`):** Shot-Safe `70/130 ±12ms <=130B` Pure-Upload Control (`0%` Download + `0%` bullet drop).

---

## 4. Proven Dead Ends (Short List)

* Upload holding / `bufferStall` (`0W/~24M`) | Download `>55B` (`0W/5M` + stutter) | `>=38%` total Upload loss (bullet loss) | `maxCln >= 300ms` (`0W/15M`) | `OutUmax >= 140ms` (`12W/87M` freeze cliff) | Existing `CombatSurgeMode` (`0W/6M`) | `flushReverse >130B` (breaks reloads) | `doubleTapGapMs <= 36ms` (`0W/5M`, glues stalls) | Unbounded `burstCorr 78%` ALL (`0W/5M`, `573ms` freezes) | `DupPercent` / `SplitOoo`+`Blackout` / `serverAdaptive` / heavy full-time Sawtooth `280/36ms` (`1W/5M`) / `4–6s` 0%-naked breaths / packet-size combat-detection (`>130B` in `98%` of slices).

---

## 5. Upgraded `v1.3.13` APK Plan (Only If Pack v39 Still Hits a Ceiling & User Approves)

1. **Packet-Aware `HardMaxHoleMs` (`115–125ms` Ceiling):** Check `now - lastUdpOutNs` before every drop and force-emit at `+0ms` if dropping would cross `115–125ms` (stops frame-hitch freezes & smoother ratchet).
2. **Zero-Bullet-Drop `>130B` Short In-Order Defer:** Drop `<=130B` during `60–75ms` ON blackout, hold ONLY `>130B` strictly in-order capped at `<=45–55ms` (`+1–3ms` avg, `0%` bullet loss, zero mid-fight position leak, zero reload breaks).
3. **Clean Wire Diagnostics:** Replace broken `React Srv` / `50B EchoRtt` with an exact Upload hole histogram (`<100 / 100–139 / 140+ms`) and `>130B` held/dropped counters.
