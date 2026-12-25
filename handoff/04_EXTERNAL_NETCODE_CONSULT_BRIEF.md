# External First-Principles Netcode Research Brief (Cross-Region Mobile Shooter Interpolation & Jitter-Buffer Stress Test)

> **Purpose of This Document:** Independent technical consulting brief for an outside Multiplayer Netcode / Distributed Systems / UDP Transport Architect.
> **Scope:** Pure network-layer packet shaping & telemetry analysis inside this repo (`cgfxxxnjft/game-net-qa`). We do **NOT** inspect or modify game engine binaries/code; all testing occurs strictly at the Android `VpnService` IPv4/UDP packet-forwarding layer (`go-engine/`).
> **Privacy Lock:** Zero packet payloads, zero real server IPs/ports, zero app names. All measurements below are strictly packet byte lengths, packet rates, and millisecond timings.

---

## 1. Exact Repo Files to Inspect First

Before brainstorming, inspect the actual live packet-shaping implementation in this repo:
1. **`go-engine/impairment.go`** — Full UDP/IPv4 packet shaper (`ShaperPipe`, `SubmitWithEpoch`, `submitSplitOoo`, `shouldDropLocked`, `FlushHeldEpoch`, `morphPhaseConfig`, `SnapshotStats`).
2. **`go-engine/raw_udp.go`** — Fast-path raw IPv4 UDP NAT relay (`256KB` OS socket buffers, RFC checksums, `>MTU` IPv4 fragmentation).
3. **`go-engine/main.go`** — TUN read/write loop & control socket (`250ms` stats tick).
4. **`app/src/main/java/com/fieldnetsim/app/model/SimModels.kt`** — Current test suite (`SimPresets.BUILT_IN`, Pack v23, 10 profiles).

---

## 2. System Topology & Measured Live Wire Profile (`426,000+` Live UDP Packets)

We are stress-testing the **remote entity interpolation, extrapolation, jitter-buffer smoothing, and aim-tracking stability** of a mobile-first Third-Person Shooter (TPP, TDM Arena) whose UDP networking architecture closely resembles **PUBG Mobile / Unreal Engine mobile networking**:

* **Device Under Test (DUT):** Mid-range Android arm64 phone (`SM-A156U`), located in North America, connected to a European dedicated game server (`~135–160ms` real baseline RTT; local ISP RTT `~25–38ms`). Runs `GameNet QA` (`VpnService` + Go `libnetengine.so`).
* **Observer Peer:** Clean-network high-FPS (`90–120 FPS`) mobile client in the exact same TDM match observing and engaging the DUT.
* **Core Research Question:**
  > Under what exact **continuous** network-layer UDP impairment conditions (applied cleanly at the DUT's IPv4/UDP forwarding layer) does a PUBG-Mobile-style server + clean-network observer **fail to maintain smooth, predictable interpolation/tracking** on the DUT — **without** causing severe visible teleportation, **without** breaking DUT hit-registration/reloads/controls, and **without** inflating DUT round-trip latency into unplayable rubberbanding?

### Live Wire Measurements (`v1.3.10` Live Sensors — Comment `#92`, `Srv #1`, `38–44 Hz` Server)

* **Upload Cadence (DUT → Server):**
  * Steady **`58–62 pps`** (`Avg 75–79B`).
  * Measured Inter-Packet Spacing: **`Gap U p50 = 16ms / p95 = 20–25ms`** (rock-steady **60 Hz** client send loop!).
* **Download Cadence (Server → DUT):**
  * Match-to-match server rate varies **`28–44 pps`** (most matches `37–40 pps`, `35–60 Kbps`; slower instances `28–32 pps`).
  * Measured Inter-Packet Spacing on `38–40 pps` server: **`Gap D p50 = 27ms / p95 = 31–38ms`**, with occasional **`54–56ms`** (`2×27ms` single skipped tick) spikes!
* **Exact Upload IPv4 Packet Length Distribution (`426,268` live packets):**
  * `<42B`: `0%`
  * **`42–51B`: `53%`** — overwhelmingly **`45B` (`42–48%`)** + **`46B` (`3–10%`)** (= `17–18B` UDP payload after 28B IPv4+UDP header).
  * **`52–59B`: `3%`** — notably `57B` (`1–4%` during combat).
  * **`60–84B`: `12%`** — spread across `73B, 78B, 79B, 81B, 82B, 83B, 84B`.
  * **`85–130B`: `25–28%`** — spread across `86B, 87B, 91B, 93B, 94B, 95B, 96B, 107B, 108B, 109B, 110B, 111B, 112B`.
  * **`>130B`: `6–8%`** — `256+B` spikes to `5–7%` in heavy 10s combat/reload slices.
* **Live Quiet vs. Gunfight Exact Upload Byte Split (First-Ever Measurement, Comment `#92`):**
  * `Quiet`: `[45B:46% 46B:11% 82B:2% 81B:2% 93B:1% 95B:1%]`
  * `Fight`: `[45B:39% 46B:9% 256+B:2% 57B:2% 94B:2% 95B:1%]`
  * Sample 10s heavy combat slices (`Down 39–44/s`, `45–60 Kbps`):
    * `TopB[45B:31% 46B:9% 83B:7% 84B:5%]`
    * `TopB[45B:26% 46B:8% 256+B:6% 73B:5%]`
    * `TopB[45B:35% 46B:14% 108B:7% 107B:4%]`
    * `TopB[45B:41% 46B:12% 112B:3% 111B:2%]`
    * `TopB[45B:41% 46B:8% 256+B:7% 57B:4%]`
* **Exact Download IPv4 Packet Length Distribution:**
  * `Down [256+B:12–17% 36B:3% 34B:3% 33B:3% 45B:2% 50B:2% 47B:2% 75B:2% 76B:2% 74B:2%]`
* **Engine Health Verified (Zero App Bottlenecks):**
  * Go scheduler lag: `0–1ms` (rare peak `5ms`).
  * Thermal status: `30.0–31.7°C / Th0` (zero thermal throttling).
  * Note: DUT free RAM occasionally dropped to `345–467MB` due to unrelated background apps (caused local FPS stutters, unrelated to VPN throughput).

---

## 3. Empirical Experimental Matrix (23 Iterations Tested Live)

All testing below occurred in live chaotic TDM matches across `92` automated telemetry reports (`Normal` baseline verified at `+0ms` added delay, `0` drops).

### A. Patterns That Produced Intermittent Measurable Destabilization (Earlier Builds / Some Matches)
| Pattern | Exact Mechanism | Measured Wire Stats | Observed Result |
|---|---|---|---|
| **Periodic ALL-UDP Upload Blackout** | `75ms ON / 165ms OFF ± 30ms` symmetric (`ALL UDP`, `+0ms`) | `~30–32%` upload loss, `+0ms` delay | Measurable observer tracking disruption in several earlier runs, but **highly inconsistent** across matches & weak on fast `38–44 Hz` servers. |
| **3-Phase Upload Morph (`<=130B`)** | Rotating `6–18s` across Double-Tap / Wild-Drop / Micro-OOO (`<=130B`) | `~30%` upload loss, `+0–2ms` delay | Most consistent early duration, but faded/weakened in recent `38–44 Hz` tests. |
| **Split-Size Shield Morph (`<=130B`)** | Drop `<85B`, Hold & Reverse-Flush `85–130B` with `+34ms` tail (`>130B` `+0ms`) | `~29–31%` total loss, `+8–10ms` avg (`pk +150ms`), `0%` bullet/reload drop | Preserved DUT controls/reloads, intermittent effect, inconsistent across fights. |

### B. Patterns That Were COMPLETELY ABSORBED or Degraded DUT Controls (Recent Live Tests)
| Pattern | Exact Mechanism | Measured Live Stats (Comments `#78`–`#92`) | Observed Result |
|---|---|---|---|
| **Holding/Reversing `>130B`** | `SplitHoldMinBytes=85`, `MaxPacketBytes=0` (included `>130B`), `+148–184ms` peak | `24–28%` loss, `pk +184ms` (`~330ms` effective RTT) | **CATASTROPHIC FOR DUT:** Broke reload/action taps, severely hurt DUT survivability. |
| **Pure `45–46B` Big Drop Holes (`<=50B`)** | `165–220ms ON / 110–115ms OFF`, `0%` drop on `>50B` | `24–36%` total loss, `+0ms` delay | **MOSTLY ABSORBED:** `220ms` felt poor; `52–84B` & `85–130B` still carried continuous movement/action state. |
| **`<85B` Big Hole (`140ms`) & Keep-Latest Snap (`165ms`)** | Drop or Keep-Latest on `42–84B` ONLY (`>=85B` untouched at `+0ms`) | `24–33%` total loss, `+0–2ms` delay | Best of `<85B`-only tests, but **still mediocre & inconsistent**; during ADS/shooting (`85–130B` active), observer tracking locked cleanly! |
| **`v1.3.10` Pack v23 `#10/#9/#8/#7` (Live Comment `#92`)** | `<85B` `115/115ms` Drop, `135/92ms` Keep-Latest, `48%/62%` Gilbert-Elliott Zero-Timer Burst, OR Double-Tap **PLUS Always-On `48–52ms` alternating OOO Micro-Swap on `85–130B`** (`>130B` `+0ms`) | `Up 58–62/s`, `Drop 17–20/s` (`28–33%`), `+10–13ms` avg (`pk +53–100ms`), `Gap U16/24 D27/32ms`, `Lag 0ms` | **ZERO MEASURABLE DIFFERENCE!** Completely absorbed by the game's netcode/interpolation — observer tracking remained rock-solid! |
| **High Steady Delay / `>=35%` ALL-UDP Loss** | Steady `+120ms+` or `>=35%` drops across all packet sizes | `>35%` loss or `+120ms` RTT | Hurts DUT hit-reg / dying behind cover / red connection warning. |
| **`0ms`-Tail Reverse Flush** | Reversed held packets emitted in the same millisecond | `+10ms` avg | Re-sorted by server inside the same `27–33ms` tick (no-op). |

---

## 4. Our Team's Current Diagnosis & Game Plan (Critique This Harshly!)

After Comment `#92` showed that **even `<85B` big holes + Zero-Timer bursts + Always-On `52ms` `85–130B` OOO micro-swaps produced ZERO observable difference**, our team suspects we hit a **fundamental protocol/architecture blind spot**:

1. **Redundant Move Piggybacking (`SavedMove` / Delta Compression):** In Unreal Engine / PUBG-Mobile-style `UCharacterMovementComponent`, every newer client UDP packet bundles redundant recent unacked moves (`OldMove` / `PendingMove`) or full compressed state deltas. Dropping `<85B` packets while letting `85–130B` / `>130B` pass cleanly at `+0ms` (or `+52ms` OOO) allows the server to reconstruct the missing movement ticks immediately and simply drop out-of-order older sequence numbers!
2. **Jitter Buffer Absorption Window:** With `~145ms` baseline NA→EU RTT and a `37–40 Hz` server (`27ms` tick), the server + remote observer interpolation buffer (`~100–150ms`) easily absorbs `52ms` alternating delays and short `115ms` partial-size drops without ever starving the observer's interpolation queue!
3. **100% Upload-Only Tunnel Vision:** Almost all 23 test packs ONLY modified **Upload** (`DUT → Server`) using binary drop pulses, leaving:
   * **0%-Loss Continuous Velocity/Phase Warping (`#6` Bimodal OOO — not yet tested live!)**,
   * **Sawtooth / Asymmetric Ramp Delay Waves (`WavePeriodMs` / `WavePeakMs` already in `go-engine/impairment.go`!)**,
   * **Packet Duplication / Stale Ghost-Sequence Injection (`DupPercent`!)**,
   * **Micro-Bandwidth Queueing / Burst-Clumping (`UpBandwidthKbps`!)**,
   * **Bidirectional (Upload + Download) Phase-Coupled Shaping** (shaping how server snapshots/ACKs return to the DUT so the client's own `ACK` / `SavedMove` window or adaptive send clock shifts!),
   * **Packet-size boundary & UDP header / socket behaviors** inside `go-engine/raw_udp.go` & `go-engine/impairment.go`
   largely **UNEXPLORED or abandoned early**!

---

## 5. Specific Questions for You (Think Completely Outside the Box!)

Please analyze our actual Go code (`go-engine/impairment.go`, `go-engine/raw_udp.go`) + the live wire data above from **first principles of UDP multiplayer netcode (Unreal Engine / PUBG Mobile / RakNet / custom reliable-UDP)** — do **NOT** limit yourself to our previous ideas:

1. **First-Principles Root Cause:** Given the exact live wire profile (`60 Hz / 16ms` upload, `37 Hz / 27ms` download, `45–46B = 53%`, `85–130B = 25–28%`, `>130B = 6–8%`, `~145ms` NA→EU RTT), **WHY** did a `30%` `<85B` drop + `52ms` `85–130B` OOO swap produce literally ZERO perturbation on remote observer interpolation? What is the server + remote client interpolation state machine actually doing with those packets?
2. **Code Audit of `go-engine/impairment.go` & `go-engine/raw_udp.go`:** Are there any subtle engine flaws, timing bugs, checksum/fragmentation issues, or missed levers in our Go shaper itself?
3. **5–7 Genuinely Outside-the-Box Network-Layer Hypotheses:** What **completely different** packet-shaping mechanisms (NOT another `30%` upload drop duty-cycle tweak!) could meaningfully stress remote observer interpolation/extrapolation **without** breaking DUT controls/reloads or creating unplayable steady lag? Explicitly evaluate:
   - **Continuous Non-Drop Phase/Velocity Warping** (e.g., sawtooth / asymmetric delay ramps, clock-drift / time-dilation waves that distort perceived acceleration/velocity without dropping packets or triggering loss recovery!).
   - **Packet Clumping / Micro-Bursting (`Hold-and-Dump` vs. `Bandwidth Token Bucket` vs. `Synchronized Tick-Boundary Aliasing` against the exact `27ms` server tick!)**.
   - **Bidirectional / Download-Side ACK Manipulation** (e.g., selectively delaying tiny `33–50B` download ACKs vs. `256+B` snapshots — how does delaying server ACKs affect UE4/PUBG `SavedMove` bundling, client prediction error corrections, or server congestion control?).
   - **Stale Packet Duplication / Sequence Replay Windows** (can replayed/delayed copies or non-monotonic spacing confuse jitter estimators or interpolation buffers, or are they always discarded by sequence numbers?).
   - **Why did `ALL-UDP` `75/165ms` work intermittently earlier while `<85B`-filtered pulses failed completely?** What is the exact mechanistic difference between dropping **EVERY** packet size for a tight `75–105ms` window vs. letting `85–130B` / `>130B` leak through during the hole?
4. **What New Blind (Privacy-Safe) Telemetry Should We Add Next?** Without inspecting payloads or IPs, what exact wire metrics (e.g., upload burstiness after download stalls, exact per-byte-size inter-arrival spacing, size transition sequences like `45B -> 94B -> 256+B`, packet-size autocorrelation) would instantly reverse-engineer how the game's reliable/unreliable UDP channels work?
5. **Ranked Top 3–5 Concrete Test Experiments:** Give exact testable parameter blueprints (either using existing knobs in `go-engine/impairment.go` or clean new Go engine mechanics), clearly stating the hypothesis, expected effect on remote observer interpolation, expected tradeoff on DUT ping/controls, and what exact question each test settles.
