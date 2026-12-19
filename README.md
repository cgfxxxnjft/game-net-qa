# GameNet QA — On-Device Mobile Multiplayer Network QA Simulator

For the Galaxy A15 cross-region TDM investigation, read the [lag shield handoff](handoff/04_NA_EU_TDM_LAG_SHIELD.md) first.

Zero-root Android network-condition simulator (`com.gamenetqa.app`, `minSdk 26`, `targetSdk 34`, `compileSdk 35`) built specifically for **Adverse Network QA** on mobile multiplayer shooters.

Installs **side-by-side** with `FieldNet Sim` without interfering with the construction field app or its updater.

## What's Inside
- **Upgraded Go Packet Engine (`go-engine/`)**:
  - **Game Traffic Only (`UDP Only`) Filter**: Impairs live gameplay UDP packets while leaving TCP session heartbeats and DNS clean so the test phone stays connected in-match.
  - **Hold & Dump Stall Mode**: Holds packets in memory during a freeze window and burst-dumps them as a clump (simulating real bad Wi-Fi / 5G hitches), alongside classic **Silent Drop**.
  - **Auto-Repeating Hitch Loop**: Automatically pulses bad-network windows ON and OFF hands-free during a match (`pulseOnMs` / `pulseOffMs`).
  - **Separate Upload & Download Controls**: Independently shape upload vs. download latency, jitter, bursty loss, and bandwidth.
  - **Mobile-Shooter Bandwidth Scale**: `5 Kbps` granularity below `200 Kbps` (`30k–150k`) to actually saturate real `30–90 Kbps` game uplinks.
  - **Packet Order Toggle & Packet Duplication**: Test clumping (`Keep Order ON`), out-of-order arrival (`Keep Order OFF`), and duplicate packets.
- **Floating On-Screen Overlay**:
  - Supports **Tap Toggle** (stays running continuously) and **Push-to-Hold** (finger down = ON, finger up = instant Normal), **Lock Position**, **Click-Through Combo**, **Per-App Targeting**, and **QA Quick Dock**.
- **7 One-Tap Game QA Presets**:
  1. Mild Shaky Baseline
  2. Choppy Upload (Aim-Assist)
  3. Out-of-Order Upload (Snap)
  4. Hold & Dump Loop (Hitch)
  5. Micro-Drop Loop (Gaps)
  6. Squeezed Upload (50 Kbps)
  7. Heavy Upload Chaos (Stress)

## Rebuild Commands
```bash
cd go-engine
go test -v ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/arm64-v8a/libnetengine.so .
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o ../app/src/main/jniLibs/armeabi-v7a/libnetengine.so .

cd ..
./gradlew testReleaseUnitTest assembleRelease
```
