#!/usr/bin/env bash
#
# CI Hard Gate -- local pre-push enforcement.
# Production-Readiness Plan, Massnahme 1.1 (see docs/production_readiness_plan.md).
#
# Side-effect-free verification run before every push: it compiles and
# type-checks every package and checks formatting, and blocks the push when
# either fails. Server-side branch protection is unavailable on the current
# GitHub plan (private repo, Free tier), so this hook is the local
# enforcement layer.
#
# It deliberately does NOT run `make build-all`: the agent/gateway make
# targets publish binaries to /var/www/privycs/downloads (the agent
# auto-update source) via sudo -- side effects a verification hook must
# never have. `go vet ./...` compiles and type-checks every package, which
# catches build breakage without producing or publishing anything. The CI
# workflow (.github/workflows/ci.yml) still runs the full `make build-all`
# server-side, where the downloads directory does not exist.
#
# Wired in via .git/hooks/pre-push.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

echo "[ci-hard-gate] 1/2 go vet ./... ..."
go vet ./...

echo "[ci-hard-gate] 2/2 gofmt check ..."
unformatted="$(gofmt -l cmd internal pkg)"
if [ -n "$unformatted" ]; then
  echo "[ci-hard-gate] FAIL -- these files are not gofmt-clean:" >&2
  echo "$unformatted" >&2
  echo "[ci-hard-gate] fix with: gofmt -s -w <file>" >&2
  exit 1
fi

echo "[ci-hard-gate] PASS -- go vet and gofmt clean"
