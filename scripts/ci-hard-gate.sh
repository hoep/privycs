#!/usr/bin/env bash
#
# CI Hard Gate -- local pre-push enforcement.
# Production-Readiness Plan, Massnahme 1.1 (see docs/production_readiness_plan.md).
#
# Side-effect-free verification run before every push: it compiles and
# type-checks every package, checks formatting, runs the same gosec
# HIGH+MEDIUM gate the CI security-gate job runs, and runs `go test` on the
# packages the push actually touches. Blocks the push when any of these fail.
# Server-side branch protection is unavailable on the current GitHub plan
# (private repo, Free tier), so this hook is the local enforcement layer.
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

# --- Fast-path: skip the gate for a pure tag push of already-gated commits ---
# Git feeds the pre-push hook one line per ref on stdin:
#   <local-ref> <local-sha> <remote-ref> <remote-sha>
# A release tag points at the same commit that was gated on its `main` push
# moments earlier, so re-running the full gate here is pure waste -- and worse,
# since no package differs from origin/main, gosec falls back to a whole-module
# scan that takes minutes. Skip ONLY when every pushed ref is a tag whose commit
# is already reachable from origin/main. Any branch ref, any not-yet-on-main
# commit, or no stdin at all (running this script by hand -> stdin is a tty)
# falls through to the full gate below.
if [ ! -t 0 ]; then
  pushed_refs="$(cat || true)"
  if [ -n "$pushed_refs" ]; then
    only_gated_tags=1
    saw_ref=0
    while read -r _local_ref local_sha remote_ref _remote_sha; do
      [ -z "${remote_ref:-}" ] && continue
      saw_ref=1
      case "$remote_ref" in
        refs/tags/*)
          # A deletion (all-zero local sha) has nothing to gate.
          case "$local_sha" in
            *[!0]*)
              # Real commit: it must already be an ancestor of origin/main.
              if ! git merge-base --is-ancestor "$local_sha" origin/main 2>/dev/null; then
                only_gated_tags=0
              fi
              ;;
          esac
          ;;
        *)
          only_gated_tags=0
          ;;
      esac
    done <<< "$pushed_refs"
    if [ "$saw_ref" = 1 ] && [ "$only_gated_tags" = 1 ]; then
      echo "[ci-hard-gate] PASS -- tag push of already-gated commit(s); full gate ran on the main push"
      exit 0
    fi
  fi
fi

echo "[ci-hard-gate] 1/5 go vet ./... ..."
go vet ./...

echo "[ci-hard-gate] 2/5 gofmt check ..."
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
echo "[ci-hard-gate] 3/5 gosec HIGH+MEDIUM gate ..."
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
echo "[ci-hard-gate] 4/5 hardcoding gate ..."
if ! "$(dirname "$0")/check_hardcoding.sh"; then
  echo "[ci-hard-gate] FAIL -- hardcoding gate found dev-tree path(s) in shipped source" >&2
  exit 1
fi

# --- 5/5: changed-package unit tests -------------------------------------
# Runs `go test -short -race` on exactly the packages this push touches (same
# change-detection as the gosec scope above: commits ahead of origin/main plus
# working-tree and untracked Go changes). The full `make test-unit` still runs
# server-side in CI (.github/workflows/ci.yml "Go Tests" job); scoping the
# *pre-push* copy to changed packages catches regressions the compile-only vet
# step cannot -- e.g. a sqlmock row-shape drift after a SELECT column change --
# without paying for the whole suite on every push. Skips only when nothing Go
# changed (first push / detached state), where the diff base is unavailable.
echo "[ci-hard-gate] 5/5 changed-package tests (go test -short -race) ..."
TEST_DIRS=""
if git rev-parse --verify -q origin/main >/dev/null 2>&1; then
  raw_dirs="$(
    {
      git diff --name-only origin/main...HEAD -- '*.go' 2>/dev/null
      git diff --name-only HEAD -- '*.go' 2>/dev/null
      git ls-files --others --exclude-standard -- '*.go' 2>/dev/null
    } | xargs -r -n1 dirname 2>/dev/null | sort -u | sed 's#^#./#;s#^\./\.$#.#'
  )"
  # Keep only dirs that still contain Go files (a dir whose only change was a
  # deleted .go file would otherwise fail `go test` with "no Go files").
  for d in $raw_dirs; do
    if ls "$d"/*.go >/dev/null 2>&1; then
      TEST_DIRS="$TEST_DIRS $d"
    fi
  done
fi
if [ -z "${TEST_DIRS// /}" ]; then
  echo "[ci-hard-gate]   no changed Go packages -- skipping targeted tests"
else
  # shellcheck disable=SC2086
  set -- $TEST_DIRS
  echo "[ci-hard-gate]   testing $# changed package(s) (full suite runs in CI)"
  # -short -race mirrors the CI "Go Tests" job (make test-unit); -count=1 avoids
  # a stale test cache; -timeout guards against a hung test blocking the push.
  # shellcheck disable=SC2086
  if ! go test -short -race -count=1 -timeout=300s $TEST_DIRS; then
    echo "[ci-hard-gate] FAIL -- tests failed in a changed package (see output above)" >&2
    exit 1
  fi
fi

echo "[ci-hard-gate] PASS -- go vet, gofmt, gosec H+M, hardcoding, changed-package tests clean"
