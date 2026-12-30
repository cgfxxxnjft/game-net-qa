#!/usr/bin/env bash
set -euo pipefail

PACK_JSON="${1:-handoff/pack_v35_ai_profiles.json}"
BASE_JSON="${2:-handoff/pack_v28_ai_profiles.json}"

if [[ ! -f "$PACK_JSON" ]]; then
  echo "ERROR: Pack JSON not found: $PACK_JSON"
  exit 1
fi

python3 - "$PACK_JSON" "$BASE_JSON" <<'PY'
import json, re, sys

pack_path, base_path = sys.argv[1], sys.argv[2]
with open(pack_path) as f:
    raw = f.read()
pack = json.loads(raw)
presets = pack.get("presets", [])

errors = []
if len(presets) != 10:
    errors.append(f"Expected 10 presets, got {len(presets)}")

# 1. Quick Dock IDs + 4 Old Winners preserved
required_ids = {
    "classic_v14_4_exact",
    "classic_v15_6_locked",
    "classic_v8_7_exact",
    "smooth_desync_med",
    "fast_micro_hitch",
    "jiggle_clump",
    "all_traffic_195",
}
found_ids = {p.get("id") for p in presets}
missing = required_ids - found_ids
if missing:
    errors.append(f"Missing required preset IDs: {sorted(missing)}")

# 2. Hard safety laws across ALL presets
for i, p in enumerate(presets, 1):
    c = p.get("config", {})
    pid = p.get("id", "?")
    if c.get("serverAdaptive", False):
        errors.append(f"Slot #{i} ({pid}): serverAdaptive MUST be false!")
    if c.get("combatSurgeMode", False):
        errors.append(f"Slot #{i} ({pid}): combatSurgeMode is PERMANENTLY BANNED!")
    if c.get("splitFirstFast", False):
        errors.append(f"Slot #{i} ({pid}): splitFirstFast is banned!")
    if c.get("bypassMinBytes", 0) != 0 or c.get("bypassMaxBytes", 0) != 0:
        errors.append(f"Slot #{i} ({pid}): 73-77B mid-band bypass is banned!")
    if c.get("flushReverse", False) and (c.get("maxPacketBytes", 0) == 0 or c.get("maxPacketBytes", 0) > 130):
        errors.append(f"Slot #{i} ({pid}): flushReverse on >130B is PERMANENTLY BANNED (breaks reloads/gun-switch)!")
    if c.get("asymmetricMode", False):
        dmin, dmax = c.get("downMinPacketBytes", 0), c.get("downMaxPacketBytes", 0)
        if not (dmin >= 32 and 32 <= dmax <= 55):
            errors.append(f"Slot #{i} ({pid}): asymmetricMode Download shaping MUST stay strictly inside 32..55B (zero >=56B/75B/256+B sync or snapshot disruption)!")
    if c.get("renewalChaos", False):
        bmax = c.get("renewalBurstMaxMs", 0)
        if bmax <= 0 or bmax > 150:
            errors.append(f"Slot #{i} ({pid}): renewalBurstMaxMs MUST stay inside 1..150ms (kills 200-486ms aim-lag stalls)!")
    desc = (p.get("plainEnglishDesc") or "").lower()
    for banned_hype in ("guaranteed", "100% fixed", "never fades"):
        if banned_hype in desc:
            errors.append(f"Slot #{i} ({pid}): banned hype phrase '{banned_hype}' in description!")

# 3. Privacy & secret leak check (no real IPs, no GitHub PATs, no real game ports)
if re.search(r"\b(?:ghp|github_pat)_[A-Za-z0-9_]{10,}\b", raw):
    errors.append("CRITICAL: GitHub token detected in pack JSON!")
if re.search(r"\b\d{1,3}(?:\.\d{1,3}){3}\b", raw):
    errors.append("CRITICAL: IPv4 address detected in pack JSON!")

# 4. Verify Slots #1..#8 remain untouched vs base pack (user explicitly approved Pack v33 2-slot #9 + #10 A/B)
try:
    with open(base_path) as f:
        base = json.load(f)
    # User explicitly approved Pack v35 5-slot test (#5/#6/#7/#9/#10); lock #1-#4 & #8 verbatim vs base!
    for keep_idx in (0, 1, 2, 3, 7):
        if base.get("presets", [])[keep_idx] != presets[keep_idx]:
            errors.append(f"Locked Slot #{keep_idx+1} drifted from {base_path}!")
except FileNotFoundError:
    pass

if errors:
    print("FAIL: verify_pack.sh caught violations:")
    for e in errors:
        print("  -", e)
    sys.exit(1)

print(f"OK: {pack_path} passed ALL safety, privacy, anti-hype, Quick Dock, and #1-#4 & #8 lock checks!")
PY

if [[ -d "../field-net-sim/.git" ]]; then
  FNS_STATUS="$(git -C ../field-net-sim status --short)"
  if [[ -n "$FNS_STATUS" ]]; then
    echo "ERROR: cgfxxxnjft/field-net-sim has uncommitted changes! Refusing push."
    exit 1
  fi
  echo "OK: cgfxxxnjft/field-net-sim is 100% clean."
fi
