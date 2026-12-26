# CHAT 2 TASK #3 — Build & Verify `Pack v26` (1-Tap Cloud Update — ZERO APK Rebuild!)

> **STRICT BUILDER RULES (SAVE USAGE — DO NOT READ OLD HANDOFFS!):**
> 1. Work ONLY inside `/home/antigravity/cgfxxxnjft/game-net-qa`. **NEVER touch `field-net-sim`**, never touch `go-engine/impairment.go` (no APK rebuild needed!), never touch `releases` yet, never spawn subagents, and never print/commit any secret, token, or `.jks` file.
> 2. Read ONLY the 4 files you need to edit:
>    - `app/src/main/java/com/fieldnetsim/app/model/SimModels.kt` (around `SimPresets.BUILT_IN`, lines 450–710)
>    - `app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt`
>    - `go-engine/impairment_test.go` (only the Pack v25 sim test at the bottom, ~lines 4930–5210)
>    - `handoff/pack_v25_ai_profiles.json` (template for `handoff/pack_v26_ai_profiles.json`)
> 3. **DO NOT** run `assembleRelease`, **DO NOT** rebuild `libnetengine.so`, and **DO NOT** push to `releases`! Push ONLY to `main` and write `handoff/CHAT2_RESULT.md`, then STOP and wait for Chat 1's Two-Part Fresh-Eyes `flash` Audit approval!

---

## GOAL OF PACK v26 (10 Presets: Keep `#1..#4` Exact Old Winners + 6 Clean Scientific A/B & Untested-Lever Presets `#5..#10`)

Every new preset (`#5..#10`) MUST obey ALL live kill-rules:
- **ZERO** `>130B` hold/reverse/swap/bandwidth/wave (`maxPacketBytes = 130` on all Upload-shaping presets!).
- **ZERO** `73–77B` bypass (`bypassMinBytes = 0`, `bypassMaxBytes = 0` everywhere!).
- **ZERO** `serverAdaptive` (`serverAdaptive = false` everywhere!) and **ZERO** `splitFirstFast` (`splitFirstFast = false` everywhere!).
- **ZERO** giant `>180ms` clean `OFF` gaps on any new preset (`#5` has NO periodic timer; `#6..#10` stay `98–155ms` OFF!).
- **Keep ALL 4 exact old winners `#1..#4` 100% verbatim** (`classic_v14_4_exact`, `classic_v15_6_locked`, `classic_v8_7_exact`, `smooth_desync_med`).
- **Keep ALL 3 Quick Dock IDs** (`smooth_desync_med`, `fast_micro_hitch`, `jiggle_clump`).
- **Honest plain-English descriptions** (NO fake hype, NO "strongest ever", NO guarantees the shaper cannot prove; clearly state what each preset tests & its honest tradeoff!).

---

## EXACT 10-PRESET SPEC FOR `SimPresets.BUILT_IN` & `handoff/pack_v26_ai_profiles.json`

### Presets `#1`–`#4` (KEEP 100% VERBATIM FROM PACK v25!)
1. `classic_v14_4_exact` (`#1 v14 #4 ★`) — verbatim
2. `classic_v15_6_locked` (`#2 v15 1.22x`) — verbatim
3. `classic_v8_7_exact` (`#3 v8 #7 ★`) — verbatim
4. `smooth_desync_med` (`#4 v18 #7 ★` — Quick Dock) — verbatim

### Presets `#5`–`#10` (6 BRAND-NEW SCIENTIFIC / UNTESTED-LEVER PRESETS — Ranked Mildest/Experimental `#5` → Most Aggressive `#10`)

#### `#5` — `new_congestion_pipe_22k` (NEW LEVER A: Organic Wireless Congestion Pipe — ZERO Repeating Timer!)
- `id`: `"new_congestion_pipe_22k"`
- `name`: `"5. 22K Wireless Congestion Pipe (<=130B, Zero Timer)"`
- `shortTag`: `"#5 Pipe22K"`
- `badgeColorHex`: `0xFF14B8A6`
- `presetName`: `"Congestion Pipe 22K"`
- `plainEnglishDesc`: `"EXPERIMENTAL LEVER A (Zero repeating timer, >130B reloads clean +0ms): Squeezes 42-130B upload through a tight 22 Kbps pipe (110ms backlog) to create natural, non-repeating congestion clumps + organic drops so smoothers have no rhythm to learn. Tradeoff: adds steady queue delay (~35-55ms avg) during heavy movement."`
- `config`:
  - `enabled = true`, `udpOnly = true`, `direction = TrafficDirection.UPLOAD`
  - `minPacketBytes = 42`, `maxPacketBytes = 130`, `bypassMinBytes = 0`, `bypassMaxBytes = 0`
  - `upBandwidthKbps = 22`, `queueBacklogMs = 110`, `preserveOrder = true`
  - All pulse/blackout/bufferStall/morph/loss/wave/split/asymmetric fields = `0` / `false` (`serverAdaptive = false`).
- **Go 60-pps Sim Tuning Guardrail:** Measure real `TotL%` and `All avg ms` on 60 pps (`~38 Kbps` real traffic mix). Target **`15% <= TotL <= 33%`** and **`>130B` delivery `100%` (`pk <= 5ms`)**. If `22 Kbps` lands outside `15..33%` loss, adjust `upBandwidthKbps` inside `18..26` (and update name/desc/JSON/Kotlin/Go-test 1-to-1 to match!).

#### `#6` — `new_zero_loss_rev_clump` (NEW LEVER B: 0%-Loss Short-Gap Backwards Clump — Anti-Fade Test!)
- `id`: `"new_zero_loss_rev_clump"`
- `name`: `"6. 0%-Loss Backwards Clump 88/122 (48ms Rev, <=130B)"`
- `shortTag`: `"#6 0L-Rev"`
- `badgeColorHex`: `0xFF6366F1`
- `presetName`: `"0%-Loss RevClump 88/122"`
- `plainEnglishDesc`: `"EXPERIMENTAL LEVER B (0% packet loss, short 122ms gap, >130B clean +0ms): Holds 42-130B for 88ms and dumps backwards over 48ms (2 server ticks) with ZERO drops, testing if 0% loss stops the game's loss-based smoother from widening/fading. Tradeoff: adds ~+25-35ms avg delay on <=130B."`
- `config`:
  - `enabled = true`, `blackout = false`, `bufferStall = true`, `stallKeepLatest = 0`
  - `flushReverse = true`, `flushTailDelayMs = 48`, `preserveOrder = false`
  - `udpOnly = true`, `direction = TrafficDirection.UPLOAD`
  - `minPacketBytes = 42`, `maxPacketBytes = 130`, `bypassMinBytes = 0`, `bypassMaxBytes = 0`
  - `pulseOnMs = 88L`, `pulseOffMs = 122L`, `pulseJitterMs = 16L`, `symmetricOnJitter = false`
  - `serverAdaptive = false`, `morphMode = false`

#### `#7` — `jiggle_clump` (Quick Dock — DIRECT A/B CONTROL vs `#4`: In-Order Short-Gap Split!)
- `id`: `"jiggle_clump"`
- `name`: `"7. A/B Test: #4 Short-Gap IN-ORDER 92/130 (<=130B, 85B+ FIFO)"`
- `shortTag`: `"#7 InOrd 92"`
- `badgeColorHex`: `0xFFA855F7`
- `presetName`: `"AB InOrder 92/130"`
- `plainEnglishDesc`: `"A/B CONTROL vs #4 (Same ~92/130ms short gap & 85-130B split, but IN-ORDER instead of Reverse, >130B +0ms): Drops 42-84B and flushes held 85-130B in 1-2-3 order (0ms tail) so live TDM proves whether #4's power comes from short gaps OR backwards reverse-flushing! Tradeoff: ~+10-15ms avg delay."`
- `config`:
  - `enabled = true`, `blackout = true`, `bufferStall = false`
  - `splitHoldMinBytes = 85`, `splitFirstFast = false`, `flushReverse = false`, `flushTailDelayMs = 0`, `preserveOrder = true`
  - `udpOnly = true`, `direction = TrafficDirection.UPLOAD`
  - `minPacketBytes = 42`, `maxPacketBytes = 130`, `bypassMinBytes = 0`, `bypassMaxBytes = 0`
  - `pulseOnMs = 92L`, `pulseOffMs = 130L`, `pulseJitterMs = 18L`, `symmetricOnJitter = false`
  - `serverAdaptive = false`, `morphMode = false` *(NOTE: intentionally non-morph because `split_morph` hardcodes `FlushReverse = true` in `impairment.go:2022`!)*

#### `#8` — `fast_micro_hitch` (Quick Dock — NEW LEVER C: True BiDir `#4` Upload + ALL-Download Micro-Disruption!)
- `id`: `"fast_micro_hitch"`
- `name`: `"8. BiDir #4 Split + ALL-Download Micro-Stutter (6% + 38ms)"`
- `shortTag`: `"#8 BiDir #4"`
- `badgeColorHex`: `0xFFF97316`
- `presetName`: `"BiDir #4 + AllDown"`
- `plainEnglishDesc`: `"NEW LEVER C (Exact #4 Upload + first clean ALL-Download test, >130B Up +0ms): Runs exact #4 Split Morph on Upload PLUS 6% burst drops (45% corr) + 38ms jitter across ALL Download UDP (snapshots + ACKs) to test bidirectional prediction disruption. Tradeoff: enemies may feel slightly choppier on Team B's screen too."`
- `config`:
  - Exact `#4` Upload settings: `enabled = true`, `blackout = true`, `flushReverse = true`, `flushTailDelayMs = 34`, `splitHoldMinBytes = 85`, `splitFirstFast = false`, `udpOnly = true`, `minPacketBytes = 42`, `maxPacketBytes = 130`, `bypassMinBytes = 0`, `bypassMaxBytes = 0`, `direction = TrafficDirection.BOTH`, `preserveOrder = false`, `serverAdaptive = false`, `morphMode = true`, `morphStyle = "split_morph"`, `morphMinSec = 6`, `morphMaxSec = 10`
  - Independent Download shaping: `asymmetricMode = true`, `downMinPacketBytes = 0`, `downMaxPacketBytes = 0`, `downLatencyMs = 0`, `downJitterMs = 38`, `downLossPercent = 6.0`, `downBurstCorr = 45.0`

#### `#9` — `strong_ooo_0loss` (`#4` UPGRADE A: Double-Wide `58ms` 2-Tick Reverse Tail!)
- `id`: `"strong_ooo_0loss"`
- `name`: `"9. #4 Split Morph + 58ms 2-Tick Reverse Tail (<=130B)"`
- `shortTag`: `"#9 Rev58ms"`
- `badgeColorHex`: `0xFFEC4899`
- `presetName`: `"v18 #7 + 58ms Tail"`
- `plainEnglishDesc`: `"#4 UPGRADE A (Same exact #4 short 120-155ms gaps & 85-130B split, >130B +0ms): Widens M1 & M3 backwards reverse-flush tail from 34ms to 58ms (spanning 2 full 27ms server ticks; M2 safely auto-caps at 24ms) to test stronger aim-smoothing disruption. Tradeoff: ~+12-16ms avg delay on 85-130B."`
- `config`:
  - Identical to `#4` (`smooth_desync_med`) EXCEPT `minPacketBytes = 42`, `flushTailDelayMs = 58`, `presetId = "strong_ooo_0loss"`, `presetName = "v18 #7 + 58ms Tail"`!

#### `#10` — `all_traffic_195` (`#4` UPGRADE B: Ultra-Tight `98–127ms` Short OFF Gap at `~5.5×/sec`!)
- `id`: `"all_traffic_195"`
- `name`: `"10. #4 Tight-Gap 0.82x Split Morph (98-127ms OFF, <=130B)"`
- `shortTag`: `"#10 Tight#4"`
- `badgeColorHex`: `0xFFEF4444`
- `presetName`: `"v18 #7 Tight 0.82x"`
- `plainEnglishDesc`: `"#4 UPGRADE B (Same exact #4 85-130B 34ms Split-Reverse, >130B +0ms): Tightens clean OFF gaps from 120-155ms down to 98-127ms (~5.5 hits/sec) so Team A has less smooth spray time between hitches. Tradeoff: slightly higher upload loss (~31-34%) than #4's ~27%."`
- `config`:
  - Identical to `#4` (`smooth_desync_med`) EXCEPT `minPacketBytes = 42`, `morphOffScalePct = 82`, `presetId = "all_traffic_195"`, `presetName = "v18 #7 Tight 0.82x"`!
- **Go 60-pps Sim Tuning Guardrail:** If `morphOffScalePct = 82` pushes total upload loss above `34.5%` on either `27ms` or `41ms` server, bump `morphOffScalePct` cleanly into `84..88` (and update name/desc/JSON/Kotlin/Go-test 1-to-1) so `TotL <= 34.5%`!

---

## EXACT CODE CHANGES REQUIRED

1. **`app/src/main/java/com/fieldnetsim/app/model/SimModels.kt`:**
   - Update `SimPresets.BUILT_IN` to the exact 10-preset **Pack v26** above.
2. **`handoff/pack_v26_ai_profiles.json`:**
   - Create exact `AiProfilePack` JSON with:
     - `"packName": "v1.3.11 Pack v26 (Short-Gap #4 Upgrades + Congestion Pipe + 0%-Loss RevClump + True BiDir)"`
     - `"updatedAt": "2026-12-26"`
     - `"notes": "Cloud-only Pack v26 (ZERO APK rebuild): Keeps all 4 old winners (#1-#4) verbatim + 6 distinct short-gap / zero-timer / BiDir scientific tests (#5-#10). ZERO >180ms clean OFF gaps, ZERO >130B hold/reverse, ZERO 73-77B bypass!"`
     - `"presets"` matching `SimPresets.BUILT_IN` **100% 1-to-1 byte-for-field** (unsigned `badgeColorHex` longs matching Kotlin!).
3. **`app/src/main/java/com/fieldnetsim/app/vpn/FieldNetVpnService.kt` & `MainViewModel.kt`:**
   - Update fallback `"Built-in Pack v25"` strings (3 occurrences total) to `"Built-in Pack v26"`.
4. **`app/src/test/java/com/fieldnetsim/app/model/SimModelsTest.kt`:**
   - Update built-in pack test for Pack v26: verify all 10 IDs, all 4 old winners verbatim, all 3 Quick Dock IDs, `serverAdaptive == false`, `splitFirstFast == false`, `bypassMinBytes == 0 && bypassMaxBytes == 0`, `>130B` reload-jail ban (including `upBandwidthKbps > 0`!), `pulseOffMs <= 165` on all new presets `#5..#10`, and 1-to-1 `AiProfilePack.fromJson` equality directly against `handoff/pack_v26_ai_profiles.json`.
5. **`go-engine/impairment_test.go`:**
   - Add `TestSimulatePackV26AllTenPresetsReal60Pps` (keep `TestSimulatePackV25...` untouched or skip-safe; model `TestSimulatePackV26AllTenPresetsReal60Pps` cleanly after v25's 60-pps real traffic harness across BOTH Fast `37Hz/27ms` & Slow `24Hz/41ms` servers!).
   - Verify **engine fidelity** (NOT fake aim-assist scores!):
     - `ServerScale == 100` on all 10 presets.
     - `>130B` reload packets: `100%` delivered and `peak <= 5ms` on ALL presets with `maxPacketBytes == 130` (`#1, #2, #4, #5, #6, #7, #8, #9, #10`).
     - `#5` (Pipe): `15% <= TotL <= 33%`, `>130B` 100% clean.
     - `#6` (0L-Rev): `TotL == 0.0%`, `Clump/s > 0`, `>130B` 100% clean.
     - `#7` (In-Order Control): `20% <= TotL <= 34.5%`, `85–130B` `100%` delivered, `OutU max >= 80ms`.
     - `#8` (BiDir `#4`): Upload `20% <= TotL <= 34.5%`, Download `DownDrop > 0` AND `DownAvgMs > 0` (proving Download shaping actually fired!), Upload `>130B` `100%` clean.
     - `#9` (`#4` 58ms Tail): `20% <= TotL <= 34.5%`, `85–130B` `100%` delivered, `Clump/s >= 2.0/s`.
     - `#10` (`#4` Tight-Gap): `22% <= TotL <= 34.5%`, `85–130B` `100%` delivered, `Clump/s >= 2.0/s`.
   - Print the full summary table for ALL 10 presets on BOTH `27ms` & `41ms` servers (including `TotL%`, `UpAvg/Pk ms`, `OutU p95/max`, `Clump/s`, `85-130B deliv`, `>130B deliv/pk`, `DownDrop%` & `DownAvg ms`).

---

## VERIFICATION & DELIVERY (RUN ONLY THESE — DO NOT BUILD APK OR PUSH `releases`!)

```bash
cd go-engine && go test -v -race -count=1 -run TestSimulatePackV26AllTenPresetsReal60Pps ./...
cd .. && ./gradlew testReleaseUnitTest --no-daemon
```

Then:
1. Write concise receipts + the full `TestSimulatePackV26AllTenPresetsReal60Pps` output table into `handoff/CHAT2_RESULT.md`.
2. Verify `git status` has ZERO `.jks`/secrets/unwanted files.
3. Commit cleanly, `git pull --rebase origin main`, and **`git push origin main` ONLY** (DO NOT touch `releases` until Chat 1 audits your `main` commit and approves!).
