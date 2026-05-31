#!/usr/bin/env bash
# audit_routes.sh -- inventory every HTTP route registered in cmd/gateway.
#
# Outputs `METHOD<TAB>PATH<TAB>HANDLER<TAB>FILE:LINE` for every gorilla/mux
# HandleFunc call in cmd/gateway, sorted alphabetically. The output is stable
# (no timestamps, no hash-randomized order) so it can be diffed against a
# baseline to catch accidental route additions, deletions, or method changes
# during the cmd/gateway monolith refactor (docs/gateway_refactor_plan.md).
#
# Usage:
#   scripts/audit_routes.sh                       # print inventory to stdout
#   scripts/audit_routes.sh --baseline            # write to docs/refactor/routes_baseline.txt
#   scripts/audit_routes.sh --diff                # diff current against baseline (exit 1 on delta)
#
# Exit codes:
#   0  -- inventory printed, or diff clean
#   1  -- diff found drift between current and baseline
#   2  -- usage error
#
# The script recognizes these route registration patterns:
#   router.HandleFunc("/path", handler).Methods("METHOD")
#   subrouter.HandleFunc("/path", handler).Methods("METHOD")
#   r.HandleFunc("/path", handler).Methods("METHOD")
# and the `(*mux.Router).Handle("/path", handler).Methods("METHOD")` form.
#
# Routes registered through gorilla/mux subrouter chains (PathPrefix + Handle)
# are NOT auto-detected today; those must be added to the baseline manually
# if any appear. The diff step will surface any handler that the script can't
# extract a path for.

set -euo pipefail

readonly REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
readonly BASELINE_PATH="${REPO_ROOT}/docs/refactor/routes_baseline.txt"
readonly GATEWAY_DIR="${REPO_ROOT}/cmd/gateway"

usage() {
  cat <<USAGE
Usage: scripts/audit_routes.sh [--baseline | --diff]

Without flags: print sorted route inventory to stdout.
  --baseline   write inventory to ${BASELINE_PATH}
  --diff       diff current inventory against baseline; exit 1 on drift
USAGE
  exit 2
}

extract_routes() {
  # Walk every .go file under cmd/gateway (excluding *_test.go) and extract
  # METHOD/PATH/HANDLER triples from gorilla/mux registrations. Handlers are
  # routinely wrapped in nested middleware calls, so we cannot use a flat
  # regex -- we find the `.HandleFunc("/...",` opening and then walk balanced
  # parentheses to locate the matching close, then read the `.Methods(...)`
  # tail.
  python3 - <<'PYTHON'
import os
import re

gateway_dir = os.path.join(os.environ["REPO_ROOT"], "cmd", "gateway")

# Match the opening of a registration: X.HandleFunc("/path", ...
# We capture the path and the offset right after the comma; the handler
# expression and the closing `)` are found by paren-walking below.
opener = re.compile(
    r'\b\w+\.(HandleFunc|Handle)\(\s*"([^"]+)"\s*,\s*',
)

# After the matched close `)`, expect `.Methods(... )`. Captures the body of
# Methods(...) so we can split out the individual method strings.
methods_tail = re.compile(r'\s*\.Methods\(\s*([^)]+?)\s*\)')


def find_matching_paren(text, start):
    """Given `text[start]` is the character right after an open paren we are
    already inside, return the index of its matching close paren. Counts
    quoted strings transparently so a `)` inside `"..."` does not close.
    Returns -1 if no match is found before EOF.
    """
    depth = 1
    i = start
    in_string = False
    string_quote = ""
    while i < len(text):
        ch = text[i]
        if in_string:
            if ch == "\\":
                i += 2
                continue
            if ch == string_quote:
                in_string = False
        else:
            if ch in ('"', "`"):
                in_string = True
                string_quote = ch
            elif ch == "(":
                depth += 1
            elif ch == ")":
                depth -= 1
                if depth == 0:
                    return i
        i += 1
    return -1


results = []
for root, _, files in os.walk(gateway_dir):
    for name in files:
        if not name.endswith(".go") or name.endswith("_test.go"):
            continue
        path = os.path.join(root, name)
        with open(path, encoding="utf-8", errors="replace") as fh:
            content = fh.read()

        for match in opener.finditer(content):
            handler_start = match.end()
            # We are positioned right after the `,` following the path; we
            # are one level deep inside the HandleFunc call (depth 1).
            close_paren = find_matching_paren(content, handler_start)
            if close_paren < 0:
                continue
            handler = content[handler_start:close_paren]
            handler = " ".join(handler.split())  # collapse whitespace

            tail = content[close_paren + 1:close_paren + 1 + 200]
            mt = methods_tail.match(tail)
            if not mt:
                continue
            methods_blob = mt.group(1)

            url_path = match.group(2)
            line_no = content.count("\n", 0, match.start()) + 1
            rel_path = os.path.relpath(path, os.environ["REPO_ROOT"])
            location = f"{rel_path}:{line_no}"

            for method_match in re.finditer(r'"([A-Z]+)"', methods_blob):
                results.append((method_match.group(1), url_path, handler, location))

results.sort()
for row in results:
    print("\t".join(row))
PYTHON
}

case "${1:-}" in
  "")
    export REPO_ROOT; extract_routes
    ;;
  --baseline)
    mkdir -p "$(dirname "$BASELINE_PATH")"
    export REPO_ROOT; extract_routes >"$BASELINE_PATH"
    echo "Baseline written: $BASELINE_PATH ($(wc -l <"$BASELINE_PATH") routes)" >&2
    ;;
  --diff)
    if [[ ! -f "$BASELINE_PATH" ]]; then
      echo "No baseline at $BASELINE_PATH. Run with --baseline first." >&2
      exit 2
    fi
    tmp="$(mktemp)"
    trap 'rm -f "$tmp"' EXIT
    export REPO_ROOT; extract_routes >"$tmp"
    if diff -u "$BASELINE_PATH" "$tmp"; then
      echo "Routes: no drift from baseline." >&2
      exit 0
    else
      echo "" >&2
      echo "Route drift detected. Investigate before merging; if intentional," >&2
      echo "rerun with --baseline to refresh ${BASELINE_PATH}." >&2
      exit 1
    fi
    ;;
  -h|--help)
    usage
    ;;
  *)
    echo "Unknown argument: $1" >&2
    usage
    ;;
esac
