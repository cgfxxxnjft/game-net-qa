#!/usr/bin/env bash
set -euo pipefail
APK="app/build/outputs/apk/release/app-arm64-v8a-release.apk"
if [[ ! -f "$APK" ]]; then
  echo "ERROR: APK not found at $APK"
  exit 1
fi
echo "=== $APK ==="
ls -lh "$APK"
unzip -l "$APK" | grep libnetengine.so
APKSIG_OUT="$(/opt/android-sdk/build-tools/35.0.0/apksigner verify --verbose --print-certs "$APK")"
printf '%s\n' "$APKSIG_OUT" | head -n 12
EXPECTED_SHA="6f225e363b9a224e28467edc6a57440eaad62cd278331eb0991d3db0da230871"
if printf '%s\n' "$APKSIG_OUT" | grep -q "CN=Android Debug"; then
  echo "ERROR: APK is signed with Android Debug key! Refusing release."
  exit 1
fi
if ! printf '%s\n' "$APKSIG_OUT" | grep -qi "$EXPECTED_SHA"; then
  echo "ERROR: APK SHA-256 does not match permanent release keystore ($EXPECTED_SHA)!"
  exit 1
fi
echo "OK: Permanent release keystore SHA-256 verified ($EXPECTED_SHA)"
AAPT_OUT="$(/opt/android-sdk/build-tools/35.0.0/aapt2 dump badging "$APK")"
printf '%s\n' "$AAPT_OUT" | head -n 4
