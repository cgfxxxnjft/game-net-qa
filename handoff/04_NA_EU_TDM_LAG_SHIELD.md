# Start here for the Galaxy A15 cross-region TDM test

This is one scenario in the international multiplayer project. Use it for GameNet QA and the lag shield investigation. Other teams own the game engine and other scenarios. The user wants plain English, independent judgment and continuity across chats. Read this before asking them to repeat the story.

## Where we stopped

The user tested Pack v13 on GameNet QA v1.3.3, build 8. Their verdict was **only a mild improvement**. During a five to six minute match, Team B sometimes survived close fights and appeared harder for Team A to track. At other times B felt eliminated instantly, even after seeing and firing at A first. This varied within and between matches. “1 ms” describes the experience. The reports do not measure a one millisecond kill.

The open question is whether a disadvantaged player sometimes gains an unintended advantage, how often the apparent advantage reverses and why. The lag shield team needs evidence about fairness for both players. Separate survival, hit registration and aim tracking. A win alone cannot establish that tracking changed. The user is open to abandoning previous theories.

## Why these players and matches

- Team A uses a flagship phone at 90–120 FPS on fast, stable Wi-Fi or 5G.
- Team B uses a Samsung Galaxy A15 (SM-A156U) in North America on an average connection to Europe. The recent handoff reports about 135–155 ms baseline with occasional 300–390 ms spikes. B stays connected. A separate Shizuku helper runs independently of GameNet QA.
- Unpredictable team deathmatch is the main test. Private 1v1 sessions help isolate causes. Other device tiers are also tested. Slight stutter was observed or tolerated. Obvious jumps, delayed shots, reload problems, extra latency and disconnects compromise the comparison.
- The mobile third-person shooter is still relatively light. Establish a baseline before adding skins, effects, animations and more synchronized state. Future work includes international matchmaking and a PC version.

## What has already been tried

The [historical log](03_QA_TEST_LOG_AND_NETCODE_FINDINGS.md) records the early latency, deaths behind cover and reload problems, partial gains against mid-range devices, and better diagnostics by v6. The user described promising but inconsistent periods in v7–8. V9 was rolled back. Later tests exposed accidental preset switches while marking events. V11–12 disappointed the user. V13 did not resolve consistency. Treat server adaptation as a hypothesis. Simulations verify simulator behavior and cannot establish combat outcomes.

## Evidence audit for the next chat

[Issue 1](https://github.com/cgfxxxnjft/game-net-qa/issues/1) had 25 uploads at review time. Use timestamps and links because numbering in the historical notes differs from the live thread. The five v13 headers were dated December 17, 2026, device time.

| Upload | Detailed rows | Also present verbatim in v12 | Worked or Melted markers |
|---|---:|---:|---:|
| [19:57](https://github.com/cgfxxxnjft/game-net-qa/issues/1#issuecomment-7826307787) | 55 | 32 | 0 |
| [22:02](https://github.com/cgfxxxnjft/game-net-qa/issues/1#issuecomment-7828693259) | 55 | 0 | 0 |
| [22:18](https://github.com/cgfxxxnjft/game-net-qa/issues/1#issuecomment-7828984004) | 55 | 0 | 0 |
| [22:58](https://github.com/cgfxxxnjft/game-net-qa/issues/1#issuecomment-7829662900) | 55 | 0 | 0 |
| [23:21](https://github.com/cgfxxxnjft/game-net-qa/issues/1#issuecomment-7830069849) | 55 | 0 | 0 |

Comparing complete 10-second log lines leaves 243 distinct rows after excluding known v12 repeats. The repeated rows span 19:24:12–19:35:36. The remaining rows still lack verified match boundaries and outcome labels. Five uploads cannot be counted as five independent matches. The overlap limits attribution and does not explain gameplay changes.

The [recorder](../app/src/main/java/com/fieldnetsim/app/model/QaSessionRecorder.kt) already tracks UDP/TCP, packet sizes, rates, drops, added delay, rolling loss, temperature, phase, switches and optional manual markers. It keeps 120 detailed entries and exports the latest 55. The [VPN service](../app/src/main/java/com/fieldnetsim/app/vpn/FieldNetVpnService.kt) infers a lobby return from traffic and sends a session report. Its external latency probes do not directly measure game server round trips. The [code map](02_PROJECT_STATE_AND_CODE_MAP.md) covers the existing app. Leave the separate construction client project alone.

## Next investigation

1. Preserve historical reports. Give each new test a match ID and record the active build and pack at sample time. Separate session totals from per-match figures. Check that switching packs and exporting twice cannot reassign old samples.
2. Match both clients' observations to authoritative game events when available from the game team. Compare firing, accepted damage, first visible damage and elimination times. Keep manual observations separate. Mark missing evidence as unknown.
3. Compare early, middle and late encounters across repeated TDM matches, with clean comparison runs and 1v1 checks. Report both players' outcomes and sample counts. Check performance, delayed damage display and hit registration independently before assigning a cause.

This handoff documents the investigation. No app, preset or release changes were made in this review.
