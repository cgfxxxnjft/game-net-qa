# Independent netcode engineering review

I read `handoff/04_EXTERNAL_NETCODE_CONSULT_BRIEF.md` first, followed by the four requested source files. I did not open handoffs 01, 02, or 03.

**My strongest conclusion is that your instrumentation cannot currently establish several of the conclusions your team has drawn from the 23 experiments.** There are legitimate reasons for the observed resilience, along with significant measurement blind spots in the Go engine.

The brief also explicitly targets making a player harder for other players to track in live matches while preserving that player's controls and hit registration. I can provide a rigorous engineering audit, explain the underlying networking mechanisms, and design controlled experiments for an isolated simulator. I can't provide optimized impairment recipes or protocol reverse-engineering techniques intended to create that asymmetric advantage against live players.

The following addresses all five questions within that boundary.

---

# 1. Why is the game absorbing these patterns?

## 1.1 You are measuring four different clocks as though they were one

The actual system is approximately:

```text
DUT simulation and input sampling
             │
             ▼
      Client packet sender
             │
      Android VPN shaper
             │
        Internet path
             │
             ▼
    Server input processing
             │
    Authoritative simulation
             │
    Per-client replication
             │
        Internet path
             │
             ▼
    Observer receive queue
             │
    Interpolation/prediction
             │
       Observer rendering
```

Each stage potentially operates on an independent clock.

| Measurement | What it establishes | What remains unknown |
|---|---|---|
| 60 upload packets/s | Client network emission cadence | Input sample rate and simulation frequency |
| 37 download packets/s | DUT receive cadence | Authoritative simulation frequency |
| 27 ms median download gap | Typical local datagram spacing | Server tick boundaries |
| 145 ms RTT | Approximate round-trip transport latency | Individual one-way delays |
| 120 FPS observer | Rendering frequency | Replication and interpolation frequency |
| 45-byte UDP/IP packet | Datagram length | Application-level contents |

Your brief repeatedly equates server-to-DUT packet frequency with authoritative simulation frequency and observer replication frequency.

Those are three different quantities.

A server could simulate at one frequency, publish snapshots at another, and independently choose when to replicate each actor to each connected client.

**Simple English:** Counting envelopes arriving at your phone doesn't tell you how often the server updates the game world.

## 1.2 Packet loss and information loss are fundamentally different

A plausible multiplayer protocol can implement any combination of:

- Redundant input history.
- Timestamped movement commands.
- State deltas relative to acknowledged baselines.
- Cumulative acknowledgments.
- Reliable action channels.
- Unreliable, replaceable movement updates.
- Server-side movement continuation.
- Client-side prediction and correction.

Suppose an application sends a succession of messages containing overlapping information. Losing one message does not necessarily lose the information it represented.

Your proposed `SavedMove` explanation is architecturally plausible. The available measurements cannot establish whether this particular game implements it, how much history it carries, or which datagrams contain it.

There is also no evidence that a 45-byte packet means movement, a 94-byte packet means shooting, or a 256-byte packet means reload.

Those are hypotheses.

**Simple English:** Losing an envelope doesn't necessarily lose its message. Another envelope may contain the same information.

## 1.3 Prediction can conceal substantial uncertainty

A simplified position extrapolator uses:

\[
\hat{x}(t+\Delta t)=x(t)+v(t)\Delta t
\]

Under constant acceleration, its position error is approximately:

\[
e(\Delta t)=\frac{1}{2}a\Delta t^2
\]

For constant-velocity motion, this simplified predictor has zero theoretical position error, regardless of the interval, subject to collision and other simulation constraints.

That makes movement trajectory a critical experimental variable.

A network experiment conducted during uncontrolled gameplay mixes together network effects, acceleration, camera movement, collision, animation, observer skill and rendering performance.

Without a known reference trajectory, visual smoothness alone is a weak estimator of replication accuracy.

**Simple English:** A missing update is easy to hide when the object keeps moving predictably.

## 1.4 Your assumed interpolation buffer is unverified

The brief estimates a 100–150 ms interpolation buffer.

Nothing in the supplied measurements establishes that value.

Possible implementations include fixed interpolation delay, adaptive interpolation delay, snapshot-history interpolation, exponential correction, velocity extrapolation, or combinations of these approaches.

Likewise, a 145 ms RTT does not imply a 145 ms interpolation buffer or even a symmetric 72.5 ms one-way path.

## 1.5 Why the earlier all-UDP results are inconclusive

The all-size and size-filtered experiments are statistically different treatments. They affect different populations of packets and produce different distributions of delivery gaps.

However, the earlier experiments also occurred across different matches, server conditions and gameplay sequences.

Consequently, the reported intermittent differences cannot establish which mechanism caused them.

There is insufficient evidence to conclude that a server re-sorted packets within one tick, adapted to a particular pattern, or changed its interpolation implementation.

**My verdict:** The evidence supports *no detected observer effect under the tested conditions*. It does not establish zero perturbation inside the server or observer.

---

# 2. Code audit — significant blind spots

## 2.1 Critical — your gap histogram is measured before shaping

[`impairment.go`, lines 636–687](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L636-L687)

This is the biggest instrumentation issue I found.

`SubmitWithEpoch()` records the packet size, packet count and inter-arrival gap before executing the impairment decisions.

The actual order is:

```text
Packet received
    ↓
Record sizes, rates and gaps
    ↓
Determine eligibility
    ↓
Drop / hold / schedule / pass
    ↓
Emit
```

Consequently:

```text
Gap U p50 = 16ms
Gap U p95 = 24ms
```

describes traffic entering the shaper.

It cannot tell you what spacing the relay actually produced.

The same distinction applies to the UDP packet-rate counters.

The histogram additionally:

- Uses wall-clock `UnixNano()` differences.
- Rounds down to integer milliseconds.
- Collapses gaps above 120 ms into one bucket.
- Ignores gaps above 500 ms.
- Aggregates qualifying flows within a direction.

**Severity: Critical for experimental validity.**

**Simple English:** Your speedometer is installed before the traffic jam.

---

## 2.2 Critical — the privacy guarantee conflicts with the implementation

[`impairment.go`, lines 176–184](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L176-L184), [lines 3010–3015](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L3010-L3015)

The brief requires zero real server IPs and ports.

The implementation constructs an endpoint string and exposes the following stats fields:

```go
TopUdpPort
TopUdpPortPkts
TopUdpServer
```

`TopUdpServer` can contain an actual IPv4 address and port.

[`main.go`, lines 70–99](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/main.go#L70-L99) marshals stats to JSON and broadcasts them to control clients.

This does not prove that external reports contained those values. It establishes that the local telemetry interface exposes them.

I recommend removing endpoint identities from the diagnostic data model and serialized output entirely. The relay can retain the addressing information necessary for forwarding internally.

**Severity: Critical for privacy compliance.**

**Simple English:** The diagnostic interface currently knows and can disclose information that your privacy statement says it excludes.

---

## 2.3 High — your gunfight classifier introduces circular reasoning

[`impairment.go`, lines 2958–2977](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L2958-L2977)

The code classifies a fight approximately as:

```go
inFight := inMatch &&
    (c.udpUpPps >= 63.0 || bigSharePct >= 38)
```

`bigSharePct` is derived from medium and large packet counts.

The resulting classification is subsequently used to construct the quiet-versus-fight packet-size histograms.

That creates selection bias.

You are using large-packet prevalence to identify fights and then using the resulting data to investigate whether fights contain more large packets.

An independent activity label is necessary to validate that relationship.

**Severity: High.**

**Simple English:** You are partly defining a fight by the presence of bigger packets, then discovering that fights have bigger packets.

---

## 2.4 High — the reported added delay is not an RTT measurement

[`impairment.go`, lines 3039–3066](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L3039-L3066)

The delay calculation aggregates local packet residence times.

In bidirectional mode, the implementation computes a packet-count-weighted average across both directions.

Consider a hypothetical test with:

- Upload residence time of 20 ms.
- Download residence time of 20 ms.

The displayed average will be approximately 20 ms.

A request-response exchange traversing both queues could experience approximately 40 ms of additional delay.

Furthermore, dropped packets have no successful emission delay to include. An impairment can therefore produce a low reported average while degrading application responsiveness significantly.

Rename this metric to `MeanLocalResidenceMs` and report each direction independently.

**Severity: High.**

**Simple English:** The displayed number measures how long forwarded packets waited inside the simulator. It is not necessarily the extra ping experienced by the application.

---

## 2.5 High — preset descriptions overstate their guarantees

[`SimModels.kt`, lines 535–553](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/app/src/main/java/com/fieldnetsim/app/model/SimModels.kt#L535-L553)

Preset #6 describes flipping every second packet.

The actual configuration uses probabilistic bimodal jitter.

[`impairment.go`, lines 893–907](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L893-L907) performs a random probability test and adds randomized delay.

These have different statistical properties.

Other descriptions claim:

- Zero bullet loss.
- Reload protection.
- No activation of loss compensation.
- Guaranteed out-of-order swaps.

None of those application-level guarantees can be established from the source code.

Even alternating between immediate and delayed release does not mathematically guarantee packet inversion. It depends on the subsequent arrival timestamps.

**Severity: High for interpreting test results.**

**Simple English:** Several preset names describe what the team hopes happens inside the game rather than what the shaper can guarantee.

---

## 2.6 High — scheduler lag is being underestimated

[`impairment.go`, lines 1296–1320](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L1296-L1320)

The watchdog uses:

```go
case now := <-timer.C:
    lagUs := now.Sub(expected).Microseconds()
```

Go timer channel timestamps can represent the scheduled firing time, accounting for delayed delivery. They are insufficient for measuring when the receiving goroutine actually resumed execution.

The watchdog also samples every 100 ms independently of packet emission.

Therefore, a reported 0 ms watchdog lag cannot establish that every scheduled packet was emitted on time.

The appropriate scheduling metric is the difference between the intended deadline and the actual execution timestamp, recorded at the relevant execution point.

**Severity: High.**

**Simple English:** Your alarm clock may report when it was supposed to ring rather than when you actually woke up.

---

## 2.7 Medium — epoch isolation is incomplete

[`impairment.go`, lines 534–569](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L534-L569)

`FlushNowEpoch()` filters held packets by epoch.

The scheduled heap is subsequently drained in its entirety, without equivalent epoch filtering.

Because configuration changes and flushing occur across lock boundaries, a newly submitted scheduled packet can potentially be affected by a previous configuration's flush.

This is a reproducibility and concurrency concern worth testing with a deterministic clock and concurrent configuration changes.

**Simple English:** Traffic from one experiment could become mixed with the transition into the next experiment.

---

## 2.8 Medium — the bandwidth implementation is a virtual serializer

[`impairment.go`, lines 843–863](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/impairment.go#L843-L863)

The implementation maintains `nextWireFree`, computes serialization duration, and enforces a bounded backlog.

This is a virtual link serializer with tail-drop behavior.

A conventional token bucket has an explicit token balance, refill rate and burst capacity. Those are different queueing models.

The current implementation is reasonable for one class of network simulation. Its documentation should identify the model accurately.

**Simple English:** The bandwidth control simulates a constrained transmission line. It does not reproduce every type of bandwidth-limited network.

---

## 2.9 Raw UDP relay and checksums

[`raw_udp.go`](https://github.com/cgfxxxnjft/game-net-qa/blob/HEAD/go-engine/raw_udp.go)

The checksum implementation looks fundamentally sound on static inspection.

| Component | Assessment |
|---|---|
| IPv4 checksum | Correct one's-complement approach |
| UDP pseudo-header | Correct general construction |
| Odd-length UDP segments | Correct high-byte padding |
| Calculated zero checksum | Correct conversion to `0xffff` |
| Fragment alignment | Correct eight-byte alignment |
| Fragment header checksum | Recalculated individually |
| Socket buffer configuration | Requested sizes are not verified |
| Upload write errors | Insufficient diagnostic accounting |
| IPv4 total-length consistency | Additional validation warranted |
| Fragment identification | Potential cross-flow ID collisions |

Three details deserve attention.

**Socket buffers.** Both `SetReadBuffer` and `SetWriteBuffer` discard their errors. The code establishes a requested size of 262,144 bytes. It does not establish the effective kernel allocation.

**Write accounting.** At lines 110–114, a failed UDP write removes the flow and still returns `true`, indicating that the fast path handled the packet. Downstream diagnostic counters should distinguish attempted forwarding from successful socket writes.

**Fragment identifiers.** Each `readLoop` starts with its own IPv4 ID counter. Concurrent fragmented replies sharing the same source address, destination address and protocol can potentially reuse fragment identifiers. UDP ports do not form part of the IPv4 reassembly key.

I see no evidence that checksum corruption explains the reported behavior of ordinary small datagrams.

**Simple English:** The basic packet construction appears reasonable. The bigger problems concern knowing what actually succeeded and what the measurements represent.

---

# 3. Six alternative network-layer hypotheses

These are suitable for studying with a synthetic sender, an instrumented authoritative server and a reference observer.

## A. Continuous phase and velocity variation

For a packet generated at time \(t\) with additional varying delay \(D(t)\):

\[
t_{\text{arrival}}=t+D(t)
\]

The local time relationship is:

\[
\frac{dt_{\text{arrival}}}{dt}=1+D'(t)
\]

This illustrates why average delay alone is an incomplete characterization of network timing.

A receiver that reconstructs motion using authoritative simulation timestamps can behave very differently from one estimating velocity using arrival timestamps.

The engineering question is whether the receiver reconstructs the original timeline correctly.

**Simple English:** Two networks with identical average ping can deliver updates with very different timing.

## B. Packet clumping and queue discipline

Several network models can have the same average throughput while producing substantially different delivery behavior.

- FIFO serialization.
- Token-bucket limiting.
- Batch delivery.
- Operating-system receive coalescing.
- Wireless scheduling queues.

The important distinction is the distribution of queue residence time and available information over time.

**Simple English:** Receiving 60 messages per second does not mean receiving one message every 16.7 ms.

## C. Independent clock drift and sampling aliasing

An apparent 27 ms network period could originate from server scheduling, snapshot publication, transport batching, client receive scheduling or multiple interacting clocks.

Frequency alone does not identify phase.

A local sender and a remote server also have independent clock origins, scheduling noise and path-delay variation. A 27 ms median gap cannot establish synchronization with a particular authoritative tick boundary.

**Simple English:** Knowing how often a distant clock ticks does not tell you exactly when it ticks.

## D. Bidirectional feedback dependencies

Many application transports have feedback loops involving acknowledged state, retransmission decisions, congestion estimates and prediction corrections.

A transport may also have largely independent upstream and downstream scheduling.

These alternatives can be distinguished in an owned protocol implementation with explicit acknowledgment and sender-state instrumentation.

The observed 33–50-byte downloads cannot be confidently classified as acknowledgments using the supplied evidence.

**Simple English:** Incoming messages might influence what the sender does next, but their size alone does not reveal that relationship.

## E. Duplicate and stale-message handling

Robust receivers commonly use sequence windows, simulation timestamps, acknowledgment histories or application-level idempotency.

A duplicate datagram can therefore be accepted by the operating system and subsequently discarded before affecting simulation.

An important receiver correctness property is that retransmitting an already processed action does not apply that action twice.

**Simple English:** Delivering the same letter twice should not cause the recipient to perform the same action twice.

## F. Application scheduling and network scheduling interaction

This is the hypothesis I would investigate most seriously for simulator fidelity.

A mobile application's actual processing sequence may involve:

```text
Kernel receive
    ↓
Network thread
    ↓
Application queue
    ↓
Game thread
    ↓
Simulation update
    ↓
Render frame
```

A packet arriving promptly at the operating system can still wait for a game-thread update.

The documented low-memory conditions make it especially important to distinguish network delay from local processing delays.

**Simple English:** A message can arrive on time and still be read late.

---

# 4. Privacy-safe telemetry

I would prioritize making the simulator independently verifiable before adding additional impairment mechanisms.

## 4.1 Stage-specific timing

For synthetic traffic, record aggregate timing measurements at four boundaries.

| Boundary | Measurement |
|---|---|
| Ingress | Arrival at `SubmitWithEpoch` |
| Scheduled | Intended release deadline |
| Emission | Actual invocation of the forwarding callback |
| Completion | Successful or failed forwarding operation |

Use monotonic elapsed time and aggregate the results locally.

Useful measurements include:

\[
\text{Residence} = t_{\text{emit}}-t_{\text{ingress}}
\]

\[
\text{Deadline error} = t_{\text{emit}}-t_{\text{scheduled}}
\]

\[
\text{Write duration} = t_{\text{complete}}-t_{\text{emit}}
\]

These distinguish intentional impairment, scheduling error and forwarding overhead.

## 4.2 Recommended aggregate metrics

| Metric | Why it matters |
|---|---|
| Ingress packets | Offered traffic |
| Successful original emissions | Forwarded traffic |
| Intentional drops | Configured impairment |
| Queue-overflow drops | Simulator capacity problems |
| Socket write failures | Relay reliability |
| Synthetic duplicates | Additional generated traffic |
| Queue depth p50/p95/p99 | Backlog behavior |
| Residence time p50/p95/p99 | Actual local delay distribution |
| Deadline error p50/p95/p99 | Scheduler fidelity |
| Maximum observed residence | Tail behavior |
| Fragmented datagrams | MTU behavior |
| Fallback count | Fast-path coverage |
| Effective socket buffer sizes | Kernel configuration verification |
| Histogram overflow count | Measurement truncation |

Maintain separate upload and download distributions.

## 4.3 Packet conservation

For each completed experimental interval, verify:

\[
N_{\text{input}}+Q_{\text{start}}
=
N_{\text{forwarded originals}}
+N_{\text{intentional drops}}
+N_{\text{failures}}
+Q_{\text{end}}
\]

Track generated duplicates separately.

This invariant gives you a simple way to detect disappearing packets, accounting errors and accidental cross-profile leakage.

## 4.4 Privacy architecture

I would enforce the following at the serialization boundary:

- No payload contents.
- No payload hashes.
- No source or destination addresses.
- No source or destination ports.
- No application names.
- No persistent flow identifiers.
- No absolute timestamps.
- Aggregate histograms and counters only.

Exact packet-length and timing metadata can itself be identifying when retained as long sequences. Prefer aggregated distributions for exported reports.

## 4.5 Can timing and lengths reveal the internal ACK protocol?

They cannot uniquely identify it.

Multiple protocols can generate statistically indistinguishable encrypted datagram sequences while implementing completely different reliability and acknowledgment semantics.

For example, the same observed length could represent a standalone acknowledgment, compressed state update, keepalive, multiplexed message or padding.

For an owned reference protocol, validate acknowledgment behavior against explicit internal ground truth. That provides a meaningful benchmark for assessing the limitations of metadata-only analysis.

**Simple English:** Packet size and timing can describe traffic behavior. They cannot reliably tell you what encrypted messages mean.

---

# 5. Ranked concrete experiments

These are exact, reproducible QA experiments for an isolated Go test harness using generated datagrams, a controlled reference server, and a synthetic observer. They require no connection to a live game.

## Common reference environment

| Parameter | Value |
|---|---:|
| Synthetic sender frequency | 60 Hz |
| Simulation frequency | 60 Hz |
| Snapshot frequencies | 30, 37, 40, 60 Hz |
| Observer rendering | 120 Hz |
| Reference RTT | 145 ms |
| Synthetic one-way delays | 70 ms and 75 ms |
| Run length | 120 seconds |
| Warm-up | 10 seconds |
| Independent runs | 30 per condition |
| Random seeds | 1–30 |
| Reference motion | Stationary, constant velocity, sinusoidal |
| Synthetic datagram lengths | 45, 78, 94, 112, 256 bytes |
| Payload | Generated test data only |

The one-way split is an explicit laboratory assumption. It is not inferred from the live measurements.

---

## Rank 1 — Simulator fidelity and packet conservation

**Priority: 10/10**

### Configuration

```yaml
enabled: true
direction: upload
udpOnly: true
latencyMs: 20
jitterMs: 0
lossPercent: 0
dupPercent: 0
preserveOrder: true
```

Run a disabled baseline and the fixed-delay condition against the synthetic receiver.

### Acceptance criteria

- All original packets accounted for.
- Zero unintended duplicates.
- Zero unexpected inversions.
- Zero unexplained forwarding failures.
- Median local residence within 1 ms of the requested value.
- Record p99 deadline error separately.

### Expected result

The reference observer should see an approximately uniform timeline offset after warm-up, with unchanged steady-state motion smoothness.

### DUT tradeoff

Approximately 20 ms of additional synthetic request-response latency when the request traverses the shaped direction.

### Question settled

Can the engine deliver a simple, precisely specified timing condition faithfully?

**Simple English:** Prove the simulator works before trusting its more complicated experiments.

---

## Rank 2 — Separate transport frequency from simulation frequency

**Priority: 9.5/10**

Use the synthetic authoritative server.

### Configuration

```yaml
simulation_hz: 60
sender_hz: 60
snapshot_hz: [30, 37, 40, 60]
observer_hz: 120
interpolation_ms: 100
additional_impairment: disabled
```

Hold the simulation trajectory and network transport constant.

### Measure

- Observer position RMSE.
- Reconstructed velocity error.
- Frame-to-frame displacement variance.
- Snapshot age.
- Interpolation underrun count.

### Expected result

With ideal timestamps and constant velocity, properly implemented linear interpolation should reconstruct the reference trajectory accurately across all four publication frequencies.

Curved motion will introduce sampling-dependent interpolation error.

### DUT tradeoff

Zero additional network impairment. Lower publication frequencies reduce synthetic server bandwidth.

### Question settled

How much observed variation originates from replication sampling independently of network disturbance?

**Simple English:** Find out whether changing how often the server publishes updates changes what the observer sees.

---

## Rank 3 — Validate the receiver's timestamp model

**Priority: 9/10**

Build two synthetic observer implementations.

- Observer A reconstructs the simulation timeline using authoritative timestamps.
- Observer B estimates timing using local arrival timestamps.

### Configuration

```yaml
sender_hz: 60
snapshot_hz: 37
observer_hz: 120
baseline_rtt_ms: 145
synthetic_path_jitter_ms: 5
loss_percent: 0
duplicate_percent: 0
```

Use identical generated arrival traces for both observers.

### Measure

- Velocity-estimation error.
- Position error.
- Timeline reconstruction error.
- Correction magnitude.
- Motion smoothness.

### Expected result

The timestamp-aware observer should generally reconstruct the reference trajectory more faithfully when transport timing varies, provided sufficient history is available.

### DUT tradeoff

No additional intentional steady latency beyond the reference environment.

### Question settled

How much resilience can arise purely from correct timeline reconstruction?

**Simple English:** Compare a receiver that knows when something happened with one that only knows when it heard about it.

---

## Rank 4 — Scheduler and configuration-transition stress test

**Priority: 8.5/10**

This directly investigates the epoch and timing issues identified in the Go implementation.

### Configuration

```yaml
traffic_source: synthetic_loopback
packet_rate_pps: 1000
duration_seconds: 60
configuration_interval_ms: 250
profiles:
  - disabled
  - fixed_delay_10ms
  - fixed_delay_20ms
  - fixed_delay_30ms
```

Run with the Go race detector on a supported development platform and separately measure native timing without race instrumentation.

### Acceptance criteria

- Zero data races.
- Zero unexplained missing packets.
- No packets assigned to the wrong configuration generation.
- No stale queue entries after shutdown.
- No duplicate forwarding during transitions.

### Expected result

This may reveal configuration-transition behavior that ordinary steady-state traffic never exercises.

### DUT tradeoff

This is a local engine stress test. There is no live-game latency or controls impact.

### Question settled

Can configuration changes contaminate adjacent experimental intervals?

**Simple English:** Make sure changing presets doesn't corrupt the experiment.

---

## Rank 5 — Raw UDP transport correctness

**Priority: 8/10**

Use synthetic loopback datagrams and an MTU-aware test receiver.

### Test matrix

```yaml
mtu: [1280, 1400, 1500]
udp_payload_bytes:
  - 0
  - 1
  - 17
  - 18
  - 255
  - 256
  - 1471
  - 1472
  - 1473
  - 4096
  - 65507
concurrent_flows: [1, 4, 16]
```

### Verify

- IPv4 checksum correctness.
- UDP checksum correctness.
- Odd-byte handling.
- Fragment offsets and alignment.
- Reassembly correctness.
- Preservation of generated test data.
- Socket buffer configuration.
- Failed-write accounting.

### Expected result

Small unfragmented datagrams should pass unchanged. Boundary-length and concurrent fragmentation tests provide coverage for the less frequently exercised relay paths.

### DUT tradeoff

No intentional latency. This experiment measures forwarding correctness and resource consumption.

### Question settled

Does the relay faithfully preserve valid UDP datagrams across its supported size range?

**Simple English:** Check that the plumbing works for everything from tiny packets to maximum-size datagrams.

---

# My final assessment

| Team assumption | Independent assessment |
|---|---|
| The game uses redundant movement history | Plausible, unproven |
| 37 downloads/s means a 37 Hz simulation | Unsupported |
| The observer buffers 100–150 ms | Unknown |
| 45-byte packets are movement packets | Unverified |
| Larger packets protect reloads and actions | Unverified |
| Zero configured loss prevents recovery behavior | Unsupported |
| Zero scheduler lag proves accurate emission | Incorrect |
| The existing gap histogram measures shaped output | Incorrect |
| The local telemetry excludes server identities | Incorrect |
| Twenty-three experiments establish an interpolation limit | Insufficient evidence |

**My recommendation is to prioritize instrumentation correctness, reproducibility and an independently measurable reference receiver.**

The most valuable engineering result from these 23 iterations is the discovery that packet-level impairment statistics alone are insufficient to characterize application-level replication behavior.

You have built a fairly sophisticated packet shaper. Its measurement system has not yet reached the same level of sophistication.

This was a static source review. I did not modify the repository, execute the engine, independently reproduce the reported live measurements, or access the excluded handoffs.
