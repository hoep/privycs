#!/usr/bin/env bash
# scripts/check_coverage_floor.sh
#
# Compare current per-package coverage to docs/coverage_floor.json.
# Exits non-zero if any tracked package regressed below its floor.
#
# Phase H acceptance criterion: this script must exit 0 on main (no
# regressions) and must exit non-zero when a PR drops coverage below
# the floor. See docs/test_coverage_plan.md.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

FLOOR="docs/coverage_floor.json"
if [[ ! -f "$FLOOR" ]]; then
  echo "FATAL: $FLOOR not found" >&2
  exit 2
fi

LOG="$(mktemp -t cov_check.XXXXXX)"
trap 'rm -f "$LOG"' EXIT

echo "[coverage-floor] running: go test -short -covermode=atomic ./..." >&2
go test -short -covermode=atomic ./... 2>&1 | tee "$LOG" > /dev/null

python3 - "$LOG" "$FLOOR" << 'PYEOF'
import json, re, sys
log_path, floor_path = sys.argv[1], sys.argv[2]
with open(floor_path) as f:
    floor_doc = json.load(f)
floor = floor_doc["packages"]
tolerance_above_5 = 0.0  # already applied during floor generation; runtime is strict

measured = {}
for line in open(log_path):
    m = re.search(r'(github\.com/hoep/privycs/[^\s]+)\s+.*?coverage:\s*([\d.]+)%', line)
    if m:
        measured[m.group(1)] = float(m.group(2))

regressions = []
for pkg, want in floor.items():
    got = measured.get(pkg)
    if got is None:
        # Package vanished or test crashed -- treat as regression
        regressions.append((pkg, want, None, "package missing from test output"))
        continue
    if got + 1e-9 < want:
        regressions.append((pkg, want, got, "below floor"))

if not regressions:
    above_floor = sum(1 for p, w in floor.items() if measured.get(p, 0) >= w)
    print(f"[coverage-floor] OK: all {above_floor}/{len(floor)} tracked packages at or above floor")
    sys.exit(0)

print(f"[coverage-floor] FAIL: {len(regressions)} package(s) regressed below floor")
for pkg, want, got, reason in regressions:
    got_str = f"{got:.1f}%" if got is not None else "n/a"
    print(f"  - {pkg}: floor={want:.1f}%  got={got_str}  ({reason})")
sys.exit(1)
PYEOF
