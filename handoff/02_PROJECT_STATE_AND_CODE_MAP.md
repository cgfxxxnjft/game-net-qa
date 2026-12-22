# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-21 | Current App Version: **`GameNet QA v1.3.4` (`versionCode: 9`)** | Live Pack: **Pack v14 (2-Gear Combat-Surge + Double-Tap + Bullet Fast-Lane)**

---

## 1. Repositories & Separation Rule

| Repo | Purpose | Status |
|---|---|---|
| `https://github.com/cgfxxxnjft/game-net-qa` | **Active Game QA Android App (`GameNet QA`)** — `applicationId = "com.gamenetqa.app"` | **ACTIVE — safe to edit & update** |
| `https://github.com/cgfxxxnjft/field-net-sim` | Original Construction / Field VPN (`FieldNet Sim v1.2.1`) — `applicationId = "com.fieldnetsim.app"` | **DO NOT TOUCH** (live client uses it + its updater) |

*Note:* The custom TPP game engine codebase is **not** in this GitHub workspace (managed by separate agents). Do NOT ask to inspect or rewrite game engine code here.

---

## 2. Live Downloads, Direct Send-to-AI Channel & Cloud Sync URLs (`releases` Branch)

All live files for Team B's **Samsung Galaxy A15 (`SM-A156U`, `arm64-v8a`)** sit on the `releases` branch of `cgfxxxnjft/game-net-qa`:

* **Samsung A15 APK (`v1.3.4`, build 9):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v14 — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel:**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — App posts full X-Ray + **10-Second Forensic Logs (with real `L30%/L60%`, Gear `[G1]/[G2]`, Morph `[M1]..[M3]`, `Up/Down` pps, `Drop/s`, direct `1.1.1.1` ISP & DNS-fixed `ec2.eu-central-1` EU ping, A15 temp `°C`, live game server `IP:port`) + `✓ Worked` / `✗ Melted 1ms` Markers** + Chronological Preset Switch Timeline straight as comments on Issue `#1` (using a private Fine-Grained GitHub Token saved ONLY on the phone, **NEVER** in git or APK!). Read latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`.

### Important Signing, Token Security & Shizuku Notes for New Chats
* **Release Keystore (`v1.3.4`):** Signed with release keystore (`SHA-256: 31209f4701bd1be0e25279e4c1290895cea7e8c5f3577598a0e47e7a7a78f733`, gitignored from public repo). Updating from `v1.3.3` -> `v1.3.4` is a **1-time uninstall/reinstall** (since `v1.3.3`'s keystore was on an older VM). Once `v1.3.4` is installed, prefer `ai_profiles.json` cloud updates (1-second sync, ZERO uninstall!) unless a real Go/Android code upgrade is needed!
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC — GitHub immediately revokes exposed tokens!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Upgraded in `v1.3.4` (27/27 Go Tests Passing With `-race`)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums). `Normal` baseline = `+0ms`.
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **NEW in `v1.3.4` — 2-Gear Self-Calibrating Combat-Surge Engine (`combatSurgeMode = true`, `CombatGear = 1..2`):** Watches live traffic every `100ms` (300ms sliding window + self-calibrating EMA baseline that adapts automatically to `28/s` AND `40/s` servers!).
    * **Gear 1 (Stealth Cruise, walking/spawning):** `~15–17%` spaced punches (`72/430ms`, `+0ms` ping) — NEVER `0%` naked like broken AutoGuard, while keeping 60s server loss low (`~17–24%`) so the server's smoother stays tight and never adapts!
    * **Gear 2 (COMBAT SURGE, `<100ms` auto-trigger + Instant-Snap):** Triggers on Upload rate jump (`+16%` / `+8.5 pps`), combat packet size burst (`>=4` pkts `>130B` or `>=10` pkts `>=85B` in `300ms`, with cleaner hold hysteresis), OR enemy-shoots-first Download burst (`+45%` Down Kbps). Immediately cancels Gear 1's sleep timer and snaps into Double-Tap ON #1 (`<1ms`, guarded against gluing back-to-back drops!). Includes `8s` continuous cap + soft `L60 >= 29% -> Gear 1` safety guard so loss NEVER hits the `35%+` bullet-eating cliff!
  * **NEW in `v1.3.4` — Asymmetric Double-Tap 1-2 Stutter (`doubleTapOn2Ms`, `doubleTapGapMs`, `pulseStep = 0..3`):** Fires `ON #1 (75–80ms) -> tiny glimpse (48ms, ~2–3 pkts) -> ON #2 (85–92ms) -> irregular recovery gap` at **`+0ms` ping** — breaking Flagship aim assist TWICE inside one `~220ms` spray!
  * **FIXED in `v1.3.4` — Critical `v1.3.3` Morph Zombie-Timer Bug (`pulseGen uint64`):** `v1.3.3` `rotateMorphPhase` failed to invalidate in-flight `togglePulse` timers, causing 2 overlapping timers to explode drops from `31%` to **`61.7%`** live (Comment `#26`). Now `startPulseLoopLocked` increments `pulseGen++` on every timer reset — overlapping timers are mathematically impossible!
  * **UPGRADED in `v1.3.4` — Bug-Free 3-Phase Continuous Combat Morph (`morphMode = true`, `MorphPhase = 1..3`):** Replaced weak `M4` (`50ms` reverse hold) and useless `GhostDup` with 3 sharp regimes (`Double-Tap 0ms` → `Wild 78/185 0ms` → `Rapid + Tight 24ms Micro-OOO +5ms`), inheriting `maxPacketBytes = 130`!
  * **FIXED in `v1.3.4` — True `+0ms` Fast-Lane Emit in Out-of-Order Mode:** Immediate `+0ms` packets with `preserveOrder = false` emit directly without waiting behind delayed packets/clones in `p.heap`.
* `go-engine/impairment_test.go` — **27 Go tests passing with `-race`** (including `TestMorphModeThreePhasesAndNoZombieTimerBug`, `TestDoubleTapAsymmetricOneTwoCadenceAndBulletFastLane`, `TestCombatSurgeTwoGearWalkingVsGunfightAndInstantSnap`, and `TestSimulatePackV14AllSevenPresetsReal60Pps`).

### B. Android App, 10s Forensic Recorder, Fixed EU Ping & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `model/SimModels.kt` — `ImpairmentConfig` (with `doubleTapOn2Ms`, `doubleTapGapMs`, `combatSurgeMode`, `cruiseOnMs`, `cruiseOffMs`, `surgeHoldMs`), `EngineStats` (with `combatGear`), and Go-verified **Pack v14** built directly into `SimPresets.BUILT_IN`.
* `model/QaSessionRecorder.kt` — **10-Second Forensic Slices** + `WORKED`/`MELTED` markers now also log **`[G1]` / `[G2]`** alongside `[M1]..[M3]`, `L30%/L60%`, `Up/Down pps`, `Drop/s`, `ISP/EU ping`, `temp °C`, and `server IP:port`.
* `overlay/FloatingOverlayManager.kt` — Fixed non-scrolling top `✓ Worked` / `✗ Melted 1ms` bar. Floating pill now shows live **`G1 • L60:%`** (Stealth Cyan) → **`⚡G2 • L60:%`** (Bright Orange when Combat Surge fires!) or **`M1..M3`** (Purple), and ONLY turns RED if `L60 >= 36%`.
* `ui/DashboardTab.kt` — Live `Heat Zone` (`36%+` cliff) + `Engine Mode` (`⚡ GEAR 2` / `G1 CRUISE` / `MORPH M1..M3`).
* `vpn/FieldNetVpnService.kt` — **FIXED fake `300–390ms` EU ping spikes!** Resolves & caches `ec2.eu-central-1.amazonaws.com` IP *before* starting `System.nanoTime()` so EU ping measures true transatlantic RTT instead of DNS TTL lookups!
* `app/src/test/.../SimModelsTest.kt` — Full Kotlin unit tests for `v1.3.4` + Pack v14 (all passing).

---

## 4. Rebuild Commands & Hard Laws (NEVER VIOLATE!)

```bash
cd go-engine && go test -v -race ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

1. **Keep Quick Dock IDs intact** (`smooth_desync_med` at #3, `fast_micro_hitch` at #4, `jiggle_clump` at #5).
2. **Keep Download 100% clean** (`direction = "upload"`, `udpOnly = true`).
3. **NEVER add heavy ping** (`> +12–15ms` avg ping or `+80ms+` steady delay/waves hurts Team B).
4. **NEVER cross `35%+` upload loss** (`35–42%` in Pack v3/v9/v12 or `v1.3.3` 61% crash eats Team B's shots!).
5. **NEVER use 30s `0%`-drop cooling pauses (`AutoGuard`) or `Clean Baseline` fake presets!**
6. **ALWAYS simulate every new pack in Go before pushing, AND rank presets STRONGEST → MILDEST in plain English!**
