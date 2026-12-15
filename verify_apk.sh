#!/usr/bin/env bash
set -euo pipefail
for APK in \
  "app/build/outputs/apk/release/app-arm64-v8a-release.apk" \
  "app/build/outputs/apk/release/app-armeabi-v7a-release.apk" \
  "app/build/outputs/apk/release/app-universal-release.apk"; do
  if [[ ! -f "$APK" ]]; then
    echo "ERROR: APK not found at $APK"
    exit 1
  fi
  echo "=== $APK ==="
  ls -lh "$APK"
  unzip -l "$APK" | grep libnetengine.so
  /opt/android-sdk/build-tools/35.0.0/apksigner verify --verbose "$APK" | head -n 6
done
