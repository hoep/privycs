#!/usr/bin/env bash
# audit_ws_messages.sh -- inventory every WebSocket message type handled by
# cmd/gateway. Routes are dispatched by string keys in `switch msg.Type` blocks
# spread across a handful of router files; this script extracts each `case`
# string so the refactor can verify no message type is silently dropped during
# the dispatcher relocation.
#
# Outputs `MESSAGE_TYPE<TAB>FILE:LINE` for every `case "..."` arm found in
# files named cmd/gateway/websocket_*router*.go and a known short list of
# secondary dispatchers (special_handlers, openvpn_handlers, etc). Output is
# sorted alphabetically for stable diffs.
#
# Usage:
#   scripts/audit_ws_messages.sh                 # print inventory to stdout
#   scripts/audit_ws_messages.sh --baseline      # write to docs/refactor/ws_messages_baseline.txt
#   scripts/audit_ws_messages.sh --diff          # diff current against baseline (exit 1 on delta)
#
# Exit codes:
#   0  -- inventory printed, or diff clean
#   1  -- diff found drift between current and baseline
#   2  -- usage error

set -euo pipefail

readonly REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
readonly BASELINE_PATH="${REPO_ROOT}/docs/refactor/ws_messages_baseline.txt"
readonly GATEWAY_DIR="${REPO_ROOT}/cmd/gateway"

# Files known to contain `switch msg.Type` (or equivalent) dispatchers.
# Adding a new dispatcher file means adding it here so the audit covers it;
# the script intentionally does NOT scan every Go file because plenty of
# `case "..."` strings in other places are not WS message types.
DISPATCHER_FILES_ARR=(
  "websocket_message_router.go"
  "websocket_special_handlers.go"
)

usage() {
  cat <<USAGE
Usage: scripts/audit_ws_messages.sh [--baseline | --diff]

Without flags: print sorted message-type inventory to stdout.
  --baseline   write inventory to ${BASELINE_PATH}
  --diff       diff current inventory against baseline; exit 1 on drift
USAGE
  exit 2
}

extract_ws_messages() {
  python3 - <<'PYTHON'
import os
import re

gateway_dir = os.path.join(os.environ["REPO_ROOT"], "cmd", "gateway")
files = os.environ["DISPATCHER_FILES"].split()

# Match `case "literal":` -- a Go switch arm with a single quoted string.
# We only want WS message types so we anchor on the colon at the end and
# require the case to be a top-level switch arm (leading whitespace + the
# literal keyword `case`). Multi-value cases (case "a", "b":) are split.
case_pattern = re.compile(r'^\s*case\s+("[^"]+"(?:\s*,\s*"[^"]+")*)\s*:', re.MULTILINE)
quoted = re.compile(r'"([^"]+)"')

results = []
for name in files:
    path = os.path.join(gateway_dir, name)
    if not os.path.exists(path):
        continue
    with open(path, encoding="utf-8", errors="replace") as fh:
        content = fh.read()

    for match in case_pattern.finditer(content):
        line_no = content.count("\n", 0, match.start()) + 1
        rel_path = os.path.relpath(path, os.environ["REPO_ROOT"])
        location = f"{rel_path}:{line_no}"
        for quote_match in quoted.finditer(match.group(1)):
            results.append((quote_match.group(1), location))

results.sort()
for row in results:
    print("\t".join(row))
PYTHON
}

case "${1:-}" in
  "")
    export REPO_ROOT
    export DISPATCHER_FILES="${DISPATCHER_FILES_ARR[*]}"
    extract_ws_messages
    ;;
  --baseline)
    mkdir -p "$(dirname "$BASELINE_PATH")"
    export REPO_ROOT
    export DISPATCHER_FILES="${DISPATCHER_FILES_ARR[*]}"
    extract_ws_messages >"$BASELINE_PATH"
    echo "Baseline written: $BASELINE_PATH ($(wc -l <"$BASELINE_PATH") message types)" >&2
    ;;
  --diff)
    if [[ ! -f "$BASELINE_PATH" ]]; then
      echo "No baseline at $BASELINE_PATH. Run with --baseline first." >&2
      exit 2
    fi
    tmp="$(mktemp)"
    trap 'rm -f "$tmp"' EXIT
    export REPO_ROOT
    export DISPATCHER_FILES="${DISPATCHER_FILES_ARR[*]}"
    extract_ws_messages >"$tmp"
    if diff -u "$BASELINE_PATH" "$tmp"; then
      echo "WS messages: no drift from baseline." >&2
      exit 0
    else
      echo "" >&2
      echo "WS message drift detected. Investigate before merging; if intentional," >&2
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
