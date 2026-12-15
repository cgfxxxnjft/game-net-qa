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
/opt/android-sdk/build-tools/35.0.0/apksigner verify --verbose --print-certs "$APK" | head -n 10
/opt/android-sdk/build-tools/35.0.0/aapt2 dump badging "$APK" | head -n 4
