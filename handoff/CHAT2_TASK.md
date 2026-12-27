# CHAT 2 TASK #4A (PHASE 1 OF 2) — `v1.3.12` Engine Bug Fixes, `131–255B` Split Telemetry, & Anti-Fade Auto-Reset Engine

> **PHASED BUILD RULE (SAVE USAGE & ZERO SHORTCUTS!):**
> - This is **PHASE 1 ONLY**: Go engine fixes + Kotlin schema/telemetry updates + full Go `-race` & Kotlin unit tests on **`main` ONLY**.
> - **DO NOT** edit `SimPresets.BUILT_IN` presets yet, **DO NOT** bump `versionCode` / build `libnetengine.so` / run `assembleRelease` yet, and **DO NOT** touch `releases`! (Phase 2 will add `Pack v27` + build/sign `v1.3.12` APK AFTER Chat 1 audits Phase 1!)
> - Work strictly inside `/home/antigravity/cgfxxxnjft/game-net-qa`. **NEVER touch `field-net-sim`**, never print/commit secrets/tokens/`.jks`.
> - **MANDATORY ANTI-SHORTCUT CHECK:** After your tests pass, invoke **ONE** fast read-only `research` subagent (`Model: "flash"`) to audit your diff for bugs, shortcuts, ping bloat, or privacy leaks BEFORE pushing to `main`!

---

## PART 1 — Fix 5 Real Engine Bugs (`go-engine/impairment.go` & `go-engine/raw_udp.go`)

1. **Fix BiDir + Morph Conflict (`go-engine/impairment.go:1751`):**
   - Inside `morphPhaseConfig(base Config, phase int)`, remove the unconditional `eff.AsymmetricMode = false` clear!
   - When `base.AsymmetricMode == true`, preserve `eff.AsymmetricMode = true`, `eff.Direction = "both"`, and ALL `Down*` fields (`DownMinPacketBytes`, `DownMaxPacketBytes`, `DownLatencyMs`, `DownJitterMs`, `DownLossPercent`, `DownBurstCorr`, `DownBandwidthKbps`) across every morph phase! (Existing non-asymmetric presets with `base.AsymmetricMode == false` behave 100% identically to before.)
2. **Fix `FlushNowEpoch` Scheduled Heap Cross-Preset Leakage (`go-engine/impairment.go:596`):**
   - Add `epoch uint64` to `scheduledPacket`.
   - When `FlushNowEpoch(maxEpoch)` drains `p.heap`: if `maxEpoch == 0`, drain all (existing behavior); if `maxEpoch > 0`, drain ONLY packets with `pkt.epoch <= maxEpoch` and keep packets with `pkt.epoch > maxEpoch` intact in `p.heap`!
3. **Real Emission Deadline-Error Lag (`go-engine/impairment.go:1195-1425`):**
   - Track real packet scheduling error (`errUs := time.Since(pkt.releaseAt).Microseconds()`) right when each delayed packet is emitted in the shaper loop (clamp `<0` to `0`, track rolling max per 10s window) and report `max(watchdogLagMs, realEmitDeadlineErrMs)` in `SchedulerLagMs` so lag never under-reports real delayed-packet jitter!
4. **Eliminate Raw IP:Port From Local JSON Broadcast + Count Raw UDP Write Failures (`go-engine/impairment.go:138,3499`, `go-engine/raw_udp.go:110-145`):**
   - Inside `go-engine/impairment.go`, map each seen game UDP server `ip:port` strictly in-memory to an anonymous session tag `"s1"`, `"s2"`, `"s3"`... (never emit raw IPv4 digits or real port numbers in `TopUdpServer` or `TopUdpPort` over the local JSON socket!). Ensure `QaSessionRecorder.kt` continues mapping `"s1"`..`"sN"` cleanly into `"Srv #1"`..`"Srv #N"`!
   - In `go-engine/raw_udp.go`, track atomic `WriteErrors` on failed UDP socket writes and verify/log buffer size errors safely (without spamming logs or breaking forwarding).
5. **Separate Upload vs. Download Mean Residence Delay (`go-engine/impairment.go` & `SimModels.kt`):**
   - Keep `addedDelayAvgMs` / `addedDelayPeakMs` strictly reporting **Upload** mean/peak residence (so existing reports never average Upload + Download together and dilute Upload ping!), AND add `downDelayAvgMs` (`Double`, `json:"downDelayAvgMs"`) to `StatsSnapshot` & `EngineStats` so Download delay is visible cleanly on its own!

---

## PART 2 — Fix 3 Real Telemetry / Sensor Gaps (`go-engine/impairment.go`, `SimModels.kt`, `QaSessionRecorder.kt`)

1. **Split `>130B` Into `131–255B` vs `>=256B` Everywhere!**
   - Live `5s Replay` in Comments `#117–#118` proved `>130B` surges to `16–23%` in gunfights (`131–255B` combat vs `>=256B` reloads!).
   - Keep `udpSizeLarge` (`>130B` total for backward compatibility) AND add `udpSize131To255` (`131..255B`) + `udpSize256Plus` (`>=256B`) in `StatsSnapshot`, `EngineStats`, `PresetSessionStats`, `Traffic X-Ray`, per-preset `UDP Sizes`, AND `5s Replay` (`<52/52-84/85-130/131-255/256+%`, e.g. `(45/10/28/12/5%)`)!
2. **Permanent Per-Preset `OutU` & `Clump/s` Summary + Reset 10s `TopB` on Preset Switch:**
   - Inside `PresetSessionStats` (`QaSessionRecorder.kt`), accumulate real per-preset `outU` samples (avg `outUpGapP95Ms`, max `outUpMaxHoleMs`, avg `outUpClumpPerSec`, avg `downDelayAvgMs`) and print a clean summary line in every preset's permanent report block (e.g. `Wire Out: OutU p95 96ms (max 151ms) | Clump 4.9/s | Down +7ms`) so 55-line timeline rollover NEVER loses earlier presets' wire metrics again!
   - Inside `resetDelayWindow()` (`go-engine/impairment.go`), also zero `udpExactSizesWin` so a preset switch never blends two presets into the same 10s `TopB[...]`.
3. **Fix Circular `Fight` Classifier & `EchoPing` `45B` False Matches (`go-engine/impairment.go:270,748-760,3272`):**
   - Replace `inFight := inMatch && (c.udpUpPps >= 63.0 || bigSharePct >= 38)` with a **non-circular rate/activity classifier**: `inFight := inMatch && (c.udpUpPps >= 62.0 || c.downUdpPps >= 42.0)` (zero packet-size self-reference!).
   - Upgrade `pingEchoTracker` from a single `lastDownPacked` slot to a lock-free per-size timestamp table `lastDownNs [129]atomic.Int64` (checking `pktLen-2..pktLen+2` within `<= 8ms`) AND exclude steady `45–46B` walking noise (`pktLen >= 48 && pktLen <= 128`) so `Echo Ping` isolates genuine ping echoes instead of `45B:60%`!

---

## PART 3 — NEW Anti-Fade "Auto-Reset / Regime-Cycle" Engine (`go-engine/impairment.go` & `SimModels.kt`)

Add 3 clean, backward-compatible config knobs (defaults `0`, `0`, `""` = **100% OFF** so existing presets `#1..#4` are completely unaffected!):
- `AutoResetAttackSec int` (`json:"autoResetAttackSec"`) — Duration of full Attack wave (randomized `±20%` each cycle; e.g. `22` → `18–26s`).
- `AutoResetRestSec int` (`json:"autoResetRestSec"`) — Duration of Smoother-Reset Rest wave (randomized `±20%` each cycle; e.g. `10` → `8–12s`).
- `AutoResetMode string` (`json:"autoResetMode"`):
  - `"clean_down_only"` (**LOW-PING MODE — ZERO Upload ping jump!**): During Rest, Upload shaping pauses cleanly (`+0ms` Upload delay, `0%` Upload drops — flushing held Upload packets cleanly on entry so ZERO packets stick!), while **Download shaping stays active** if `AsymmetricMode == true`. Resets Upload loss/jitter so Team A's smoother shrinks back down while keeping displayed MS low!
  - `"zero_loss_rev"` (**ZERO-LOSS PRESSURE REST**): During Rest, Upload drops turn OFF (`blackout = false`, `lossPercent = 0`) and Upload runs short-gap `0%`-loss `88/122ms ±16ms` `48ms` Backwards Clumping (`bufferStall = true, flushReverse = true, flushTailDelayMs = 48, minPacketBytes = 42, maxPacketBytes = base.MaxPacketBytes`) while Download stays active if `AsymmetricMode == true`!
- Add `autoResetInRest bool` (`json:"autoResetInRest"`) to `StatsSnapshot` & `EngineStats` and show `[RST]` (when in Rest) vs `[ATK]` (when `autoResetAttackSec > 0` and in Attack) in `QaSessionRecorder` 10s logs & marked events!
- Use a dedicated generation counter (just like `pulseGen` / `morphGen`) so switching presets or stopping ALWAYS cleanly cancels the Auto-Reset timer with ZERO zombie timers and ZERO data races!

---

## PART 4 — Verification & Mandatory Subagent Self-Check (NO APK BUILD YET!)

1. Add comprehensive Go `-race` test **`TestV1312EngineFixesTelemetryAndAutoReset`** in `go-engine/impairment_test.go` verifying ALL 9 items:
   - `morphPhaseConfig` + `AsymmetricMode = true` keeps Download shaping active (`DownDrop > 0`, `DownDelayAvgMs > 0`) across morph rotations!
   - `FlushNowEpoch(e)` drains `<= e` and preserves `> e` scheduled packets!
   - `SchedulerLagMs` catches real emission deadline delay!
   - `TopUdpServer` contains ZERO IPv4 dots/colons (only `"s1"`..`"sN"`)!
   - `udpSize131To255` and `udpSize256Plus` count accurately AND appear in `Recent5sFight` (`5` buckets)!
   - `EchoPing` ignores `45B/46B` noise and catches a `75B` `3ms` Down→Up echo!
   - `autoResetMode = "clean_down_only"` cycles Attack → Rest → Attack cleanly (using short `1s/1s` test durations), flushes cleanly with zero stuck packets, keeps Download active during Rest, and keeps Upload `AddedDelayAvgMs <= 12ms`!
   - `autoResetMode = "zero_loss_rev"` cycles Attack → Rest → Attack with `0` Upload drops during Rest and `OOO > 0`!
   - Zero zombie timers across 20 rapid preset switches (`-race` clean)!
2. Add Kotlin unit tests in `SimModelsTest.kt` for the 3 new `ImpairmentConfig` fields, new `EngineStats` fields (`downDelayAvgMs`, `udpSize131To255`, `udpSize256Plus`, `autoResetInRest`), and `QaSessionRecorder` per-preset `Wire Out:` summary & `131-255B / 256+B` formatting!
3. Run:
   ```bash
   cd go-engine && go test -v -race -count=1 -skip "TestSimulatePackV(16|17|18|19|20|21|22|23|24|25)|TestSimulateRestoredClassic" ./...
   cd .. && ./gradlew testReleaseUnitTest --no-daemon
   ```
4. **MANDATORY ANTI-SHORTCUT SUBAGENT CHECK:** Invoke **ONE** read-only `research` subagent (`Model: "flash"`) to audit your entire `git diff` against this spec (checking for any shortcuts, missed assertions, raw IP leaks, zombie timers, or ping bloat). Fix anything it flags and re-run tests!
5. Write concise receipts (including the `flash` subagent's verdict!) into `handoff/CHAT2_RESULT.md`, commit cleanly, `git pull --rebase origin main`, and **`git push origin main` ONLY** (DO NOT touch `releases` and DO NOT build APK yet!). Stop and wait for Chat 1's independent audit + Phase 2 (`Task #4B`)!
