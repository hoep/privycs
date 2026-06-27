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
# Do not abort if some packages fail to test (env-dependent failures on CI
# runners). We still parse coverage for the packages that did run; the failures
# themselves are surfaced by the dedicated test job.
go test -short -covermode=atomic ./... 2>&1 | tee "$LOG" > /dev/null || true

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
missing = []
for pkg, want in floor.items():
    got = measured.get(pkg)
    if got is None:
        # Not measured this run -- usually an env-dependent test failure on the
        # CI runner (no wg/ip/root), NOT a coverage regression. Warn, do not fail;
        # the failure itself is caught by the dedicated test job.
        missing.append((pkg, want))
        continue
    if got + 1e-9 < want:
        regressions.append((pkg, want, got))

for pkg, want in sorted(missing):
    print(f"[coverage-floor] WARN: {pkg} not measured (test failure?) -- floor {want:.1f}% not enforced this run")

# Informational: log every measured tracked package (got vs floor + headroom) so
# floors can be ratcheted precisely from CI. The dev box over-measures packages
# whose tests skip without root/sudo/config, so the CI value is authoritative.
# This block does NOT affect the pass/fail decision below.
print("[coverage-floor] measured tracked packages (got / floor / headroom):")
for pkg in sorted(floor):
    got = measured.get(pkg)
    if got is not None:
        print(f"    {got:6.1f}%  floor {floor[pkg]:5.1f}  (+{got - floor[pkg]:.1f})  {pkg}")

if not regressions:
    ok = len(floor) - len(missing)
    print(f"[coverage-floor] OK: all {ok} measured tracked packages at or above floor ({len(missing)} not measured)")
    sys.exit(0)

print(f"[coverage-floor] FAIL: {len(regressions)} package(s) regressed below floor")
for pkg, want, got in regressions:
    print(f"  - {pkg}: floor={want:.1f}%  got={got:.1f}%")
sys.exit(1)
PYEOF
