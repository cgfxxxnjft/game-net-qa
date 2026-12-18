# GameNet QA — Project State & Complete Code Map

> Updated: 2026-12-17 | Current App Version: **`GameNet QA v1.3.3` (`versionCode: 8`)** | Live Pack: **Pack v13 (Untouched Levers + Continuous 4-Phase Morph)**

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

* **Samsung A15 APK (`v1.3.3`, build 8 — 1-tap In-App Update over `v1.3.2`, ZERO uninstall!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/GameNetQA-arm64.apk`
* **In-App Auto-Updater Manifest (cache-busted):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/latest.json`
* **1-Tap Cloud AI Presets Pack (currently Pack v13 — cache-busted 1-second sync, zero APK rebuild needed!):**
  `https://raw.githubusercontent.com/cgfxxxnjft/game-net-qa/releases/ai_profiles.json`
* **Direct 1-Tap & Automated Match-End `Send to AI` Channel:**
  `https://github.com/cgfxxxnjft/game-net-qa/issues/1` — App posts full X-Ray + **10-Second Forensic Logs (with real `L30%/L60%`, Morph Phase `[M1]..[M4]`, `Up/Down` pps, `Drop/s`, direct `1.1.1.1` ISP & `ec2.eu-central-1` EU ping, A15 temp `°C`, live game server `IP:port`) + `✓ Worked` / `✗ Melted 1ms` Markers** + Chronological Preset Switch Timeline straight as comments on Issue `#1` (using a private Fine-Grained GitHub Token saved ONLY on the phone, **NEVER** in git or APK!). Read latest reports in 1 second via `gh api "repos/cgfxxxnjft/game-net-qa/issues/1/comments?per_page=100"`.

### Important Signing, Token Security & Shizuku Notes for New Chats
* **Release Keystore (`v1.3.2` & `v1.3.3`):** Both signed with the SAME release keystore (`SHA-256: ef9c85241a08b1b5725bdf9937487861015e77afe6729a66b7a43c3f3a276122`, gitignored from public repo). Updating `v1.3.2` → `v1.3.3` is **1-tap inside the app with ZERO uninstall**! A brand-new VM without that keystore would require a 1-time reinstall for a new APK — **so prefer `ai_profiles.json` cloud updates (1-second sync, ZERO uninstall!) unless a real Go/Android code upgrade is needed!**
* **NEVER bake a GitHub PAT into git or APK** (`cgfxxxnjft/game-net-qa` is PUBLIC — GitHub immediately revokes exposed tokens!).
* **ZERO Shizuku dependency:** `GameNet QA` runs purely via Android `VpnService` + `libnetengine.so` (Go binary).

---

## 3. Complete Code Map (`cgfxxxnjft/game-net-qa`)

### A. Go Packet-Shaping Engine (`go-engine/`) — Upgraded in `v1.3.3` (24/24 Go Unit Tests Passing)
Cross-compiled static ELF binary lives in `app/src/main/jniLibs/arm64-v8a/libnetengine.so`.
* `go-engine/raw_udp.go` — **Fast-Path Raw IPv4 UDP NAT Relay:** Bypasses `gVisor` for standard non-fragmented IPv4 UDP gameplay traffic (`256KB` OS socket buffers, RFC-exact IPv4 & UDP checksums). `Normal` baseline = `+0ms`.
* `go-engine/impairment.go` — Core packet shaper, controller & real-time telemetry:
  * **NEW in `v1.3.3` — 4-Phase Continuous Anti-Adapt Morph Engine (`morphMode = true`, `MorphPhase = 1..4`):** Continuously rotates every `12–18s` (randomized, ZERO `0%` cooling!) across 4 distinct low-MS regimes (`P1` Wild Clump `+0ms` / `~32%` → `P2` Micro-OOO + Clump `+11ms` / `~29%` → `P3` Rapid + 25% Out-of-Order Ghost Dup `+0ms` / `~31%` → `P4` Backwards Micro-Reverse Snap + 18% Drops + 15% Dup `+10ms` / `~15%`; overall avg **`~27%` loss, `+5ms` avg ping**!). Cleanly flushes held packets on `P4 → P1` rotation.
  * **FIXED in `v1.3.3` — Asymmetric Wild-Top ON Jitter (`nextPulseOnDurLocked`):** Caps downward shrink at `-20%` (zero weak `25–45ms` duds!), while preserving **FULL `+pulseJitterMs` upward wild punches** (e.g. `75ms ± 30ms` swings freely across `60..105ms`, restoring Pack v8 `#7`'s peak unpredictable punch!).
  * **UPGRADED in `v1.3.3` — Out-of-Order Ghost-Echo Duplication (`dupPercent` up to `40%`):** When `preserveOrder = false`, duplicates land `18–36ms` AFTER the original packet (arriving behind 1–2 newer packets!) while the original packet flies at **`+0ms`** and duplicate clones (`isDup = true`) do NOT falsely inflate real ping stats!
  * **Real 30s/60s Rolling Upload Loss Ring Buffer (`RollingLoss30s`, `RollingLoss60s`)** + `AutoGuardMaxLoss60s` (kept `0.0` disabled on continuous packs!) + `blackout`, `bufferStall`, `flushReverse`, `stallKeepLatest`, `layerPulseOnBase`, `bimodalJitter`, `maxAddedDelayMs`, `lossPercent`, `burstCorrelation`, `minPacketBytes`/`maxPacketBytes`, `udpOnly`, `DownUdpPps`, `TopUdpServer`, and 4-bucket UDP X-Ray.
* `go-engine/impairment_test.go` — **24 Go unit tests** (including `TestAsymmetricWildClumpNeverShrinksWeakAndPunchesUp`, `TestMorphModeAllFourPhasesCleanRotation`, and `TestGhostEchoDupZeroAddedPingStats`, all passing).

### B. Android App, 10s Forensic Recorder, Smart Auto-Send & Overlay (`app/src/main/java/com/fieldnetsim/app/`)
* `model/SimModels.kt` — `ImpairmentConfig` (now with `morphMode`), `EngineStats` (now with `morphPhase`, `rollingLoss30s`, `rollingLoss60s`, `autoGuardCooling`, `downUdpPps`, `topUdpServer`).
* `model/QaSessionRecorder.kt` — **10-Second Forensic Slices (`MAX_FORENSIC_ENTRIES = 120`, prints last `55`)** + `WORKED`/`MELTED` markers logging `[M1]..[M4]`, `L30%/L60%`, `Up/Down pps`, `Drop/s`, `ISP/EU ping`, `temp °C`, and `server IP:port`.
* `overlay/FloatingOverlayManager.kt` — Fixed non-scrolling top **`✓ Worked` / `✗ Melted 1ms`** bar (outside `ScrollView` + scroll reset — can NEVER switch presets!). Pill always shows **real preset name** + live **`M1..M4` / `L60:%` / `+ms`**, clean Purple (`Morph`) / Amber (active), and ONLY warns RED if `L60 >= 36%` (the real bullet-eating cliff!).
* `vpn/FieldNetVpnService.kt` — **Smart Match-End Auto-Send** (uploads ONCE after `45s+` gameplay followed by `25s` lobby idle, OR on Stop; zero mid-match spam) + 12s outside-VPN `1.1.1.1` / `eu-central-1` / temp probes.
* `app/src/test/.../SimModelsTest.kt` — Full Kotlin unit tests for `v1.3.3` (all passing).

---

## 4. Rebuild Commands & Hard Laws (NEVER VIOLATE!)

```bash
cd go-engine && go test -v ./... && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
cd .. && ./gradlew testReleaseUnitTest assembleRelease --no-daemon && bash verify_apk.sh
```

1. **Keep Quick Dock IDs intact** (`smooth_desync_med` at #3, `fast_micro_hitch` at #4, `jiggle_clump` at #5).
2. **Keep Download 100% clean** (`direction = "upload"`, `udpOnly = true`).
3. **NEVER add heavy ping** (`> +15ms` avg ping or `+80ms+` steady delay/waves hurts Team B).
4. **NEVER cross `35%+` upload loss** (`35–42%` in Pack v3/v9/v12 eats Team B's shots and feels weak from minute 1!).
5. **NEVER use 30s `0%`-drop cooling pauses (`AutoGuard`) or `Clean Baseline` fake presets!**
6. **ALWAYS simulate every new pack in Go before pushing, AND rank presets STRONGEST → MILDEST in plain English!**
