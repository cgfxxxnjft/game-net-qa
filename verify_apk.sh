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
EXPECTED_SHA="4994ce76eb3187739d5f849eb467dd71ee07872e627ac52a4c8bed6ff7f22788"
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

echo "=== Verifying DEX method references (Zero NoSuchMethodError check) ==="
python3 - "$APK" <<'PY'
import re, subprocess, sys
out = subprocess.check_output(["/opt/android-sdk/build-tools/35.0.0/dexdump", "-d", sys.argv[1]], stderr=subprocess.STDOUT)
txt = out.decode("utf-8", errors="replace")
defined = set()
cur_cls = cur_name = None
for line in txt.splitlines():
    m = re.match(r"\s*Class descriptor\s*:\s*'([^']+)'", line)
    if m: cur_cls = m.group(1); continue
    m = re.match(r"\s*name\s*:\s*'([^']+)'", line)
    if m: cur_name = m.group(1); continue
    m = re.match(r"\s*type\s*:\s*'(\([^']*\).+)'", line)
    if m and cur_cls and cur_name:
        defined.add((cur_cls, cur_name, m.group(1)))

missing = set()
for line in txt.splitlines():
    m = re.search(r"invoke-[a-z/]+\s+\{[^}]+\},\s+(Lcom/fieldnetsim/[^;]+;)\.([^:]+):(\([^ ]+)", line)
    if m:
        key = (m.group(1), m.group(2), m.group(3))
        if key not in defined:
            missing.add(key)

if missing:
    print(f"ERROR: Found {len(missing)} broken com/fieldnetsim method reference(s) in DEX (stale incremental build -> NoSuchMethodError!):")
    for cls, name, desc in sorted(missing):
        print(f"  - {cls}.{name}:{desc[:100]}")
    sys.exit(1)
print("OK: Zero broken com/fieldnetsim DEX method references (0 NoSuchMethodError risk!)")
PY

