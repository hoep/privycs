#!/usr/bin/env bash
#
# CI Hard Gate -- local pre-push enforcement.
# Production-Readiness Plan, Massnahme 1.1 (see docs/production_readiness_plan.md).
#
# Side-effect-free verification run before every push: it compiles and
# type-checks every package, checks formatting, and runs the same gosec
# HIGH+MEDIUM gate the CI security-gate job runs. Blocks the push when
# any of these fail. Server-side branch protection is unavailable on the
# current GitHub plan (private repo, Free tier), so this hook is the local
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

echo "[ci-hard-gate] 1/3 go vet ./... ..."
go vet ./...

echo "[ci-hard-gate] 2/3 gofmt check ..."
unformatted="$(gofmt -l cmd internal pkg)"
if [ -n "$unformatted" ]; then
  echo "[ci-hard-gate] FAIL -- these files are not gofmt-clean:" >&2
  echo "$unformatted" >&2
  echo "[ci-hard-gate] fix with: gofmt -s -w <file>" >&2
  exit 1
fi

# Match the CI security-gate job exactly (.github/workflows/ci.yml:127):
#   gosec -severity=medium -confidence=medium ./...
# Plan §0.2 brought H+M findings to zero on 2026-05-22; this hook prevents
# regressions from reaching CI. Findings legitimately not-fixable must be
# annotated with `// #nosec G<rule> -- <one-line rationale>` (the `#` is
# mandatory). Runs in ~7s on this repo.
echo "[ci-hard-gate] 3/3 gosec HIGH+MEDIUM gate ..."
GOBIN_DIR="$(go env GOPATH)/bin"
if [ ! -x "$GOBIN_DIR/gosec" ] && ! command -v gosec >/dev/null 2>&1; then
  echo "[ci-hard-gate]   gosec not found -- installing to $GOBIN_DIR ..."
  # Pinned to v2.22.11 -- newer versions (v2.24+) require Go 1.25 and
  # their package loader fails with "no metadata for stdlib" on the
  # CI runner even after a warm build cache. v2.22.11 is the last
  # release that scans this codebase cleanly. See ci.yml comment.
  go install github.com/securego/gosec/v2/cmd/gosec@v2.22.11
fi
GOSEC_BIN="$(command -v gosec || echo "$GOBIN_DIR/gosec")"
# -quiet suppresses the per-file progress noise; findings still print.
if ! "$GOSEC_BIN" -severity=medium -confidence=medium -quiet ./... ; then
  echo "[ci-hard-gate] FAIL -- gosec found HIGH/MEDIUM findings above." >&2
  echo "[ci-hard-gate] fix the finding, or annotate intentional cases with" >&2
  echo "[ci-hard-gate]   // #nosec G<rule> -- <one-line rationale>" >&2
  exit 1
fi

echo "[ci-hard-gate] PASS -- go vet, gofmt, gosec H+M clean"
