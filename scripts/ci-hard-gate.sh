#!/usr/bin/env bash
#
# CI Hard Gate -- local pre-push enforcement.
# Production-Readiness Plan, Massnahme 1.1 (see docs/production_readiness_plan.md).
#
# Mirrors the HARD jobs of .github/workflows/ci.yml. It blocks a push when the
# build, `go vet`, or the gofmt check fails. Server-side branch protection is
# unavailable on the current GitHub plan (private repo, Free tier), so this
# hook is the local enforcement layer for the CI quality gate.
#
# Wired in via .pre-commit-config.yaml as a pre-push stage hook.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

# `make build-all` increments the .build-number-* files (via
# scripts/increment-build-number.sh). This hook only VERIFIES the build, so
# that bump is an unwanted side effect -- snapshot the files and restore them
# on exit (success or failure) so a push never leaves them dirty.
snapshot_dir="$(mktemp -d)"
bn_files="$(ls .build-number-* 2>/dev/null || true)"
for f in $bn_files; do
  cp -- "$f" "$snapshot_dir/"
done
restore_build_numbers() {
  for f in $bn_files; do
    if [ -f "$snapshot_dir/$(basename -- "$f")" ]; then
      cp -- "$snapshot_dir/$(basename -- "$f")" "$f"
    fi
  done
  rm -rf "$snapshot_dir"
}
trap restore_build_numbers EXIT

echo "[ci-hard-gate] 1/3 make build-all ..."
make build-all

echo "[ci-hard-gate] 2/3 go vet ./... ..."
go vet ./...

echo "[ci-hard-gate] 3/3 gofmt check ..."
unformatted="$(gofmt -l cmd internal pkg)"
if [ -n "$unformatted" ]; then
  echo "[ci-hard-gate] FAIL -- these files are not gofmt-clean:" >&2
  echo "$unformatted" >&2
  echo "[ci-hard-gate] fix with: gofmt -s -w <file>" >&2
  exit 1
fi

echo "[ci-hard-gate] PASS -- build, vet and gofmt all green"
