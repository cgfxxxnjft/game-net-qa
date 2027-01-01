# GameNet QA — Compact Test Data & Proven Winners Summary (`#1`–`#199`)

> **Data Scope:** `199` live TDM reports on GitHub Issue `#1` (through `2026-12-31`, including Pack v37 `#181–#193`, Pack v38 `#195–#198`, and Pack v39 `#199`). **Live Cloud Pack:** **`Pack v40` (`Strong-BiDir Restore — High-ACK 0ms-Jit + Full Punch`, commit `1ef2c54`)**. Pull full raw reports anytime with:
> `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`

---

## 1. Key Empirical Findings Across All `199` Live Reports

* **STRONG `32–55B` Download BiDir (`DnShp > 3.0/s`, `0ms` Jitter) Is Essential (`#196–#199` Proof):**
  * Across all **`49` tight-gap `v1.3.12` fights (`#168–#199`)**:
    * `DnShp 0.1–1.5/s` (Pack v38 & Pack v39 `16%` Download): **`2 WORKED / 20 MELTED`** (Pack v38 `0W/4M` + Pack v39 `0W/5M` = **`0W / 9M`**!)
    * `DnShp 1.6–3.0/s`: **`3 WORKED / 10 MELTED`**
    * **`DnShp > 3.0/s` (Pack v37 strong `38%/68%` Download): `5 WORKED / 6 MELTED`**
  * Across `597` live `v1.3.12` slices, `<56B` Download only arrives at **`4.3/s` median** (`p25=3.1/s`, `p75=6.4/s`). Lifting strict `32–55B` Download (`0ms` jitter, `0%` `>=56B` touch) to **`55–62%`** brings `DnShp` into the winning `~2.4–5.3/s` zone across ALL servers.
* **Shrinking Upload ON to `66–70ms` FAILED (`#199` Post-Mortem):**
  * Pack v39 (`66–70ms` ON) went **`0W / 5M`** on slow `41ms` `Srv #8` (only cleared `1.3–1.9` ticks AND still leaked `144–178ms` `OutUmax` spikes because unmodified A15 baseline already has `85–111ms` random frame gaps). Keep normal ON at **`82–94ms`**.
* **Clean-Gap Wall (`v1.3.12` `3s Strip(100ms)`):** Whenever `maxCln >= 300ms`, live score is **`0 WORKED / 16 MELTED`** (**ZERO wins**!). Every `v1.3.12` win happened strictly at `maxCln <= 200ms` (`100–200ms`).
* **Debunked Approaches & Known Sensor Bugs:**
  * Light `10–16%` Download (`0W/9M`), short `56–70ms` ON (`0W/5M`), old "Two-Tier `145–175ms` punches", naive `45B` `EchoRttMs` swap (`45B` is `45–55%` of Upload every ~35ms), packet-size combat-detection (`>130B` in `98%` of slices), `React Srv` `350ms` overwrite / `50B` `EchoRttMs` bugs (`impairment.go:660-696`).

---

## 2. Presets That Previously Worked (Exact Configs & Raw Counts)

| Pack / Preset | Exact Core Wire Settings | Live Track Record |
|---|---|---|
| **Pack v37 `#9 v8+0Jit★`** *(Locked as `#5` in v40)* | `ALL UDP`, `blackout 82/162 ±26ms`, `+0ms` Up + `0ms`-jit `32–55B` BiDir (`38%/68%`) | **`3W / 8M`** (`2W/0M` for `4m 55s` past Min 6:30 on `27ms` `Srv #63`!) |
| **Pack v37 `#10 Safe88★`** (`#181–#193`) | `<=130B`, `blackout 88/162 ±24ms`, `+0ms` Up + `0ms`-jit `32–55B` BiDir (`38%/68%`) | **`3W / 8M`** (`0.0a/s` bullet drops fixed Team B aim assist & hit-reg, `14m` `1W/0M` streak) |
| **Pack v36 `#9 v8+BiDir★`** (`#177–#180`) | `ALL UDP`, `75/165 ±30ms`, `+0ms` Up + `50ms`-jit `32–55B` BiDir | **`2W / 4M`** (`14m 55s`; stuttered from `+50ms` Download jitter, faded at `4m 19s`) |
| **Pack v35 `#7 BiDir-Drift`** (`#168–#172`) | `ALL UDP`, `morphStyle="bidir_drift"` + `32–55B` BiDir | **`2W / 4M`** (`4m 13s` on fast `Srv #13`, opened `300ms` gaps) |
| **Pack v32 `BiDir TinyACK DblTap`** (`#148–#163`) | `<=255B`, `78/48/82/385 ±20ms` + `32–55B` BiDir | **`7W / 16M`** (`4W/1M` on slow `Srv #12` up to `4m 26s`) |
| **Pack v28 `#8 Organic 30/76`** *(Locked `#8`)* | `42–255B`, `loss=30%`, `burstCorr=76%`, Up only | **`6W / 2M`** slow servers, **`0W / 9M`** fast servers |
| **Early Pack v8 `#7`** *(Locked `#3`)* | `ALL UDP`, `75/165 ±30ms`, `+0ms` Up only | **`4W / 1M`** early (`#4–#9`), weak vs BiDir in `#180` |

---

## 3. Current Live `Pack v40` Lineup (`releases/ai_profiles.json` — Ready for `#200+`)

Slots `#1–#4` & `#8` locked verbatim to `pack_v28`. Active 5 slots (`symmetricOnJitter=true, downJitterMs=0, bimodalJitter=false, strict 32–55B Download`):
* **`#10 v8+62%★` (`all_traffic_195`):** `82/162 ±26ms ALL UDP` + Strong `62% / 68%` burst `32–55B` BiDir.
* **`#9 Safe+62%★` (`strong_ooo_0loss`):** Shot-Safe `88/162 ±24ms <=130B` (`0%` bullet drop) + Strong `62% / 68%` burst `32–55B` BiDir.
* **`#7 Deep94+62★` (`jiggle_clump`):** Slow-Server Shot-Safe `94/180 ±20ms <=130B` (`0%` bullet drop) + Strong `62% / 68%` burst `32–55B` BiDir.
* **`#6 v8+55%0B★` (`new_deep_wall_130_ctrl`):** `82/162 ±26ms ALL UDP` + High Scattered `55% / 0%` burst `32–55B` BiDir.
* **`#5 v37 #9★` (`new_zero_loss_deep_165`):** Exact Pack v37 `#9` Benchmark (`82/162 ALL` + `38% / 68%` `32–55B` BiDir).

---

## 4. Proven Dead Ends (Short List)

* Light `10–16%` Download (`0W/9M`) | Short `56–70ms` ON (`0W/5M`) | Upload holding / `bufferStall` (`0W/~24M`) | Download `>55B` (`0W/5M` + stutter) | `>=38%` total Upload loss (bullet loss) | `maxCln >= 300ms` (`0W/16M`) | Existing `CombatSurgeMode` (`0W/6M`) | `flushReverse >130B` (breaks reloads) | `doubleTapGapMs <= 36ms` (`0W/5M`) | Unbounded `burstCorr 78%` ALL (`0W/5M`) | `DupPercent` / `SplitOoo`+`Blackout` / `serverAdaptive` / heavy full-time Sawtooth (`1W/5M`) / `4–6s` 0%-naked breaths / packet-size combat-detection.

---

## 5. `v1.3.13` APK Backlog (Only If Pack v40 Still Hits the `~3W / 7M` Ceiling & User Approves)

1. **Zero-Bullet-Drop `>130B` Short In-Order Defer (`<=55ms` cap):** Full `82–94ms` punch with `0%` bullet loss and zero mid-fight position leak.
2. **Steady Target-Rate `32–55B` Download ACK Shaper (`0ms` jitter):** Hold `DnShp` steady at `3–5/s` across both low-`<56B` and high-`<56B` servers.
3. **Runaway Frame-Hitch Cap (`HardMaxHoleMs ~150–160ms`):** Stop `180–250ms+` glued frame-hitch freezes without shrinking normal `82–94ms` punches.
4. **Clean Wire Diagnostics:** Replace broken `React Srv` / `50B EchoRtt` with an exact Upload hole histogram + `>130B` held/dropped counter.
