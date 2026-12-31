# GameNet QA — Compact Test Data & Proven Winners Summary (`#1`–`#192`)

> **Data Scope:** `192` live TDM reports on GitHub Issue `#1` (through `2026-12-31`, including full Pack v36 `#177–#180` & Pack v37 `#181–#192`). **Live Cloud Pack:** **`Pack v38` (`Super-Bullet Fix — Low-Burst 0ms-Jit BiDir`)**. Pull full raw reports anytime with:
> `gh api --paginate "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`

---

## 1. Key Empirical Findings Across All `192` Live Reports

* **Clean-Gap Wall (`v1.3.12` `3s Strip(100ms)`):** Whenever `maxCln >= 300ms`, live score is **`0 WORKED / 15 MELTED`** (**ZERO wins**!). Every `v1.3.12` win happened strictly at `maxCln <= 200ms` (`100–200ms`).
* **Download BiDir Discovery (3-Step Evolution):**
  1. `32–55B` Download ACK drops genuinely help (`#3` Upload-only felt weak while `#9` with BiDir won; early `v1.3.0` git audit proved zero engine regression on `#3`).
  2. Removing `downJitterMs = 50` → `0` in Pack v37 dropped `OutD p95` from `78–85ms → 54ms` and eliminated cross-tick out-of-order Download stuttering.
  3. Pack v37 still used heavy bursty `38% / 68%` Download ACK drops (`4–5` ACKs dropped in a row, `OutD` spikes up to `78–132ms`), and the user reported sudden enemy damage clumps ("hits all at once in 1ms"). **Pack v38 (LIVE now)** tests cutting Download to **light scattered `16% / 0%` burst, `10% / 0%` burst, and `0%` Download control**.
* **Shot-Safe `<=130B` vs `ALL UDP` Tradeoff (`#181–#192`):**
  * **`#10 Safe88` (`88/162 <=130B`, `UpDrp Act = 0.0a/s`):** **`3W / 7M`** (`22m 49s`, `14m` straight with `1W/0M`, then `1W/4M` on fast `27ms` `Srv #63`). Fixed Team B's aim assist breaking and improved hit registration.
  * **`#9 v8+0Jit` (`82/162 ALL`, `UpDrp Act = 1.7–4.3a/s`):** **`3W / 7M`** (`13m 08s` — `1W/7M` earlier, then **`2W / 0M` for `4m 55s` straight** past Minute 6:30 on ultra-fast `27ms` `Srv #63`!). Stronger raw enemy aim-assist break, at the cost of dropping `2–4` big `>130B` action packets/sec.
* **Cloud Ceiling & Late-Match Fade:**
  * Pack v32 (`7W/16M`), Pack v35 (`2W/4M`), Pack v36 (`2W/4M`), Pack v37 (`#10` `3W/7M`, `#9` `3W/7M`).
  * Across `240` active slices in `#181–#189`, phone hardware was completely healthy (`26.3–29.3°C`, `0/240 Th>0`, `RAM 574M`, `Lag 3ms`, `Gap U95 34ms`, `ISP 31ms`). Yet after `4m 03s` of `#6 SplitMorph` faded, switching straight to `#10` made `#10` feel dead immediately — the game's adaptive smoother stayed stretched past `150ms`.
* **Debunked Approaches & Known Sensor Bugs:**
  * **Packet-size "combat detection / auto-quiet" DEBUNKED (`437` live `10s` slices):** `>130B` appears in **`430 / 437` (`98%`)** of slices (even walking/reloading), and `<60B >= 75%` appeared in only **`1 / 437`** slices!
  * **`v1.3.12` Sensor #4 bugs (`impairment.go:660-696`):** `React Srv` has a `350ms` overwrite / `10s` rollover math artifact; `EchoRttMs` filters `50B` instead of real `45B/46B` echo packets.

---

## 2. Presets That Previously Worked (Exact Configs & Raw Counts)

| Pack / Preset | Exact Core Wire Settings | Live Track Record |
|---|---|---|
| **Pack v37 `#9 v8+0Jit★`** (`#181–#192`) | `ALL UDP`, `blackout 82/162 ±26ms`, `+0ms` Up + `0ms`-jit `32–55B` BiDir (`38%/68%`) | **`3W / 7M`** (`13m 08s`; went **`2W/0M` for `4m 55s`** past Min 6:30 on ultra-fast `27ms` `Srv #63`!) |
| **Pack v37 `#10 Safe88★`** (`#181–#192`) | `<=130B`, `blackout 88/162 ±24ms`, `+0ms` Up + `0ms`-jit `32–55B` BiDir (`38%/68%`) | **`3W / 7M`** (`22m 49s`; `0.0a/s` bullet drops fixed Team B aim assist & hit-reg, `14m` `1W/0M` streak) |
| **Pack v36 `#9 v8+BiDir★`** (`#177–#180`) | `ALL UDP`, `75/165 ±30ms`, `+0ms` Up + `50ms`-jit `32–55B` BiDir | **`2W / 4M`** (`14m 55s`; stuttered from `+50ms` Download jitter, faded at `4m 19s`) |
| **Pack v35 `#7 BiDir-Drift`** (`#168–#172`) | `ALL UDP`, `morphStyle="bidir_drift"` + `32–55B` BiDir | **`2W / 4M`** (`4m 13s` on fast `Srv #13`, opened `300ms` gaps) |
| **Pack v32 `BiDir TinyACK DblTap`** (`#148–#163`) | `<=255B`, `78/48/82/385 ±20ms` + `32–55B` BiDir | **`7W / 16M`** (`4W/1M` on slow `Srv #12` up to `4m 26s`; faded at Minute 6 in `#163`) |
| **Pack v28 `#8 Organic 30/76`** *(Locked `#8`)* | `42–255B`, `loss=30%`, `burstCorr=76%`, Up only | **`6W / 2M`** slow servers, **`0W / 9M`** fast servers (`300–1500ms` gaps + `330ms` freezes) |
| **Early Pack v8 `#7`** *(Locked `#3`)* | `ALL UDP`, `75/165 ±30ms`, `+0ms` Up only | **`4W / 1M`** early (`#4–#9`), weak vs BiDir in `#180` |

---

## 3. Current Live `Pack v38` Lineup (`releases/ai_profiles.json` — Ready for `#193+`)

Slots `#1–#4` & `#8` locked verbatim to `pack_v28`. Active 5 slots (`downJitterMs=0, downBurstCorr=0.0, bimodalJitter=false`):
* **`#10 v8+16%★` (`all_traffic_195`):** `82/162 ±26ms ALL UDP` + light scattered `16%` (`0%` burst) `32–55B` BiDir.
* **`#9 Safe+16%★` (`strong_ooo_0loss`):** Shot-Safe `88/162 ±24ms <=130B` + light scattered `16%` (`0%` burst) `32–55B` BiDir.
* **`#7 Dbl+16%★` (`jiggle_clump`):** Tight Double-Tap `64/60/70/180 ±15ms <=130B` + light scattered `16%` (`0%` burst) `32–55B` BiDir.
* **`#6 v8+10%★` (`new_deep_wall_130_ctrl`):** `82/162 ±26ms ALL UDP` + ultra-light `10%` (`0%` burst) `32–55B` BiDir.
* **`#5 SafeUp0★` (`new_zero_loss_deep_165`):** Shot-Safe `88/162 ±24ms <=130B` Pure-Upload Control (`0%` Download).

---

## 4. Proven Dead Ends (Short List)

* Upload holding / `bufferStall` (`0W/~24M`) | Download `>55B` (`0W/5M` + stutter) | `>=38%` total Upload loss (bullet loss) | `maxCln >= 300ms` (`0W/15M`) | Existing `CombatSurgeMode` (`0W/6M`) | `flushReverse >130B` (breaks reloads) | `doubleTapGapMs <= 36ms` (`0W/5M`, glues stalls) | Unbounded `burstCorr 78%` ALL (`0W/5M`, `573ms` freezes) | `DupPercent` / `SplitOoo`+`Blackout` / `serverAdaptive` / heavy full-time Sawtooth `280/36ms` (`1W/5M`) / `4–6s` 0%-naked breaths / packet-size combat-detection (`>130B` in `98%` of slices).

---

## 5. Open `v1.3.13` APK Hypotheses (Challenge, Improve, or Replace!)

If Pack v38 still hits the `~3W / 7M` cloud ceiling & Minute 4–6 fade, prior chat proposed 3 untested Go engine ideas (strictly optional — tear them apart or beat them from UE4 UDP first principles!):
1. **Smart `>130B` No-Double-Shot-Drop** (never drop 2 `>130B` packets in a row -> `#9`'s strong aim-assist break without ghost damage).
2. **Two-Tier Buffer-Breaker Bursts** (`80%` crisp `65–80ms` + `20%` deep `145–175ms` surprise punches, capped `<=180ms`, to break through a stretched `140–150ms` smoother without constant lag).
3. **Fix Sensor #4 Go Bugs** (`45B/46B` EchoRtt + `React Srv` window math at `impairment.go:660-696`).
