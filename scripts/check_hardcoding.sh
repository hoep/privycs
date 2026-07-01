#!/usr/bin/env bash
# Hardcoding regression gate.
#
# Fails the build if the ONE unambiguous, ~zero-legitimate-use hardcoding creeps
# back into shipped source: an absolute reference to a developer's checkout tree
# (/home/privycs/projects/privycs), which breaks on every real install. Kept
# deliberately narrow (functional lines only -- comments and tests excluded) so
# it stays low-noise and nobody disables it. Broader judgement-heavy patterns
# (brand domains, subnets, product-default DNS suffixes) are left to periodic
# audits, not this gate. Run from anywhere; scans the repo root.
set -uo pipefail
cd "$(dirname "$0")/.."

# Functional occurrences only: drop comment lines (// # *) and test files.
hits=$(grep -rn "/home/privycs/projects/privycs" \
  --include='*.go' --include='*.vue' --include='*.js' --include='*.ts' --include='*.sh' --include='Makefile' \
  cmd internal pkg frontend/src scripts Makefile install.sh update.sh uninstall.sh 2>/dev/null \
  | grep -vE "scripts/check_hardcoding\.sh|_test\.go|\.spec\.|:[[:space:]]*(//|#|\*)" || true)

if [ -n "$hits" ]; then
  echo "[hardcoding-gate] FAIL: dev-tree path '/home/privycs/projects/privycs' in shipped source:"
  echo "$hits"
  echo "[hardcoding-gate] Derive from os.Executable()/privycsBasePath()/\$0 or an env override instead."
  exit 1
fi

echo "[hardcoding-gate] PASS -- no dev-tree paths in shipped source"
exit 0
