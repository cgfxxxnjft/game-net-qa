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
printf '%s\n' "$APKSIG_OUT" | head -n 10
AAPT_OUT="$(/opt/android-sdk/build-tools/35.0.0/aapt2 dump badging "$APK")"
printf '%s\n' "$AAPT_OUT" | head -n 4
