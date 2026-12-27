# CHAT 2 TASK QUEUE — PAUSED BY USER (2026-12-26)

> **STATUS: PAUSED!** Do **NOT** execute Task #4A (`v1.3.12`) until the brand-new **Chat 1** finishes its fresh root-cause audit of `Comments #116`–`#122` (`Pack v26` & `Pack v26b` live failures) and aligns with the user on a new plan!
>
> **Why Paused:**
> - Live test of `Pack v26b` (`Comment #122`, `0ce0852`) proved:
>   1. Holding/reversing `131–255B` (`maxPacketBytes = 255`) **broke gun-switching taps** (just like Pack v20 broke reloads!).
>   2. `10%` burst + `48ms` jitter across ALL Download UDP (`256+B` snapshots) **caused heavy local stuttering** while still failing to break Team A's aim assist (even against a non-flagship opponent!).
>   3. Even old winners (`#4`, `#3`, `#1`) struggled across `#117–#122`, so building `v1.3.12` before diagnosing **WHY** everything stopped working would waste usage!
>
> **Note:** Old `Task #4A` engine-bug fix list (fixing `morphPhaseConfig` clearing `AsymmetricMode`, `FlushNowEpoch` heap isolation, real deadline lag, `TopUdpServer` local IP removal, circular `Fight` classifier, `EchoPing` `45B` noise, per-preset `OutU` header, and `131–255B` vs `>=256B` split) is preserved in git commit `482af6f` whenever Chat 1 + user decide to resume a clean APK upgrade.
