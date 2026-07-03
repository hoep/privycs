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
echo "[ci-hard-gate] 3/4 gosec HIGH+MEDIUM gate ..."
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
# Same -no-fail + parse-Issues pattern as CI's security-gate job.
# gosec exits 1 on parser warnings even when Issues=0; we want a
# clean pass when there are no real H+M findings.
# Scope gosec to the packages this push actually touches (commits ahead of
# origin/main + any working-tree/untracked Go changes). The full-module gosec
# scan still runs in GitHub CI (.github/workflows/ci.yml security job); scoping
# the *pre-push* copy keeps the local gate fast as the codebase grows. Falls
# back to the whole module when the diff base is unavailable or nothing Go
# changed (so a first push / detached state is still fully scanned).
GOSEC_TARGETS="./..."
if git rev-parse --verify -q origin/main >/dev/null 2>&1; then
  changed_dirs="$(
    {
      git diff --name-only origin/main...HEAD -- '*.go' 2>/dev/null
      git diff --name-only HEAD -- '*.go' 2>/dev/null
      git ls-files --others --exclude-standard -- '*.go' 2>/dev/null
    } | xargs -r -n1 dirname 2>/dev/null | sort -u | sed 's#^#./#;s#^\./\.$#.#'
  )"
  if [ -n "$changed_dirs" ]; then
    # shellcheck disable=SC2086
    set -- $changed_dirs
    GOSEC_TARGETS="$*"
    echo "[ci-hard-gate]   gosec scope: $# changed package(s) (full scan runs in CI)"
  fi
fi
gosec_out="$(mktemp)"
# shellcheck disable=SC2086
"$GOSEC_BIN" -severity=medium -confidence=medium -no-fail $GOSEC_TARGETS > "$gosec_out" 2>&1 || true
# Strip ANSI color codes before parsing (gosec adds them around the count).
issues=$(sed -r 's/\x1B\[[0-9;]*[a-zA-Z]//g' "$gosec_out" 2>/dev/null \
  | grep -E '^[[:space:]]*Issues[[:space:]]*:[[:space:]]*[0-9]+' \
  | tail -1 \
  | grep -oE '[0-9]+' \
  | tail -1 || true)
if [ -z "$issues" ]; then
  echo "[ci-hard-gate] FAIL -- could not parse gosec Issues count; full output:" >&2
  cat "$gosec_out" >&2
  rm -f "$gosec_out"
  exit 1
fi
if [ "$issues" -gt 0 ]; then
  echo "[ci-hard-gate] FAIL -- gosec found $issues HIGH/MEDIUM finding(s):" >&2
  cat "$gosec_out" >&2
  rm -f "$gosec_out"
  exit 1
fi
rm -f "$gosec_out"

# --- 4/4: hardcoding regression gate -------------------------------------
# Blocks the one unambiguous hardcoding (dev-tree checkout path) from re-entering
# shipped source. Cheap grep; see scripts/check_hardcoding.sh for the rationale.
echo "[ci-hard-gate] 4/4 hardcoding gate ..."
if ! "$(dirname "$0")/check_hardcoding.sh"; then
  echo "[ci-hard-gate] FAIL -- hardcoding gate found dev-tree path(s) in shipped source" >&2
  exit 1
fi

echo "[ci-hard-gate] PASS -- go vet, gofmt, gosec H+M, hardcoding clean"
