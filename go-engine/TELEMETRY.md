# Shaper telemetry

The control socket publishes `uploadTelemetry` and `downloadTelemetry`. Each contains three timing summaries and engine-lifetime counters. The Android dashboard and forensic entries use the same fields. Old clients can still read the four ingress gap fields in whole milliseconds.

| Timing | Samples |
| --- | --- |
| `preGap` | Intervals between qualifying UDP submissions before policy decisions |
| `postGap` | Intervals between qualifying UDP releases immediately before the forwarding callback, including duplicates |
| `releaseLag` | Time from each scheduled heap deadline to actual dispatch, including scheduled duplicates and tails. Direct sends and forced flushes have no deadline and are excluded. |

Each summary contains `samples`, `p50Us`, `p95Us`, `p99Us` and `maxUs`. Nearest-rank percentiles use up to the last 512 observations for that metric in monotonic microseconds. Zero samples means unavailable. The first UDP packet at each boundary starts the clock. Idle gaps are included. The windows can cover different durations and span preset changes. The UDP classifier excludes DNS on port 53 and does not identify individual applications or flows.

All packet counters cover the entire pipe, including bypass traffic. At a snapshot the following relationship holds.

```
inputs = originals + dropped + overflow + pending
total callback handoffs = originals + duplicates
```

`dropped` counts policy drops, including discarded held packets. `overflow` counts originals discarded due to queue limits. `pending` is the residual number of originals without a recorded outcome, including in-flight processing. It cannot independently detect a leaked packet. `duplicates` counts emitted copies.

`writeErrors` counts failed or short raw UDP writes on upload and failed or short TUN writes on download. These are downstream observations that may include duplicates. They do not cover asynchronous forwarding through the fallback network stack. Callback timing does not establish kernel transmit time, remote delivery, RTT or application processing.

No endpoint fields or payloads are serialized in these summaries. Android ignores legacy endpoint keys when reading older records.

For the original review's line references, use the [pre-change source tree](https://github.com/cgfxxxnjft/game-net-qa/tree/1740b1d5ae6e03de6751aee87292715c6db0eabe).
