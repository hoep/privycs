#!/bin/bash
# Quick health report for the Iteration 3 Phase A observation window.
# Run periodically between 2026-05-05 and 2026-05-12 to decide go/no-go
# on the Phase B enforcement flip. See docs/PHASE_A_OBSERVATION.md for
# the full review protocol.

set -u

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
GW_LOG="$REPO_ROOT/logs/gateway.log"
AG_LOG="$REPO_ROOT/logs/agent.log"
DEPLOY_DATE="2026-04-21"

bold() { printf '\033[1m%s\033[0m' "$1"; }
green() { printf '\033[32m%s\033[0m' "$1"; }
yellow() { printf '\033[33m%s\033[0m' "$1"; }
red() { printf '\033[31m%s\033[0m' "$1"; }

echo
echo "$(bold "Phase A marker report — deployed $DEPLOY_DATE")"
echo "==============================================="

status_for() {
    local count=$1
    local marker=$2
    case "$marker" in
        P0-1|P1-2)
            if [ "$count" -eq 0 ]; then echo "$(green OK)"
            elif [ "$count" -lt 10 ]; then echo "$(yellow "$count hits — inspect")"
            else echo "$(red "$count hits — block Phase B")"
            fi
            ;;
        P1-5)
            if [ "$count" -lt 50 ]; then echo "$(green "$count — OK")"
            else echo "$(yellow "$count — high but acceptable")"
            fi
            ;;
    esac
}

for MARKER in "WOULD-REJECT\[P0-1\]:gateway.log:P0-1" "WOULD-REJECT\[P1-2\]:agent.log:P1-2" "WOULD-500\[P1-5\]:gateway.log:P1-5"; do
    IFS=':' read -r pattern logname code <<< "$MARKER"
    logfile="$REPO_ROOT/logs/$logname"
    if [ ! -f "$logfile" ]; then
        echo "$code: $(yellow "log file not found: $logfile")"
        continue
    fi
    count=$(grep -c "$pattern" "$logfile" 2>/dev/null | head -1 | tr -d '[:space:]')
    count=${count:-0}
    echo "$code ($logname): count=$count — $(status_for "$count" "$code")"
done

echo
echo "$(bold "Recent sample of each marker (last 5 entries):")"
echo "-----------------------------------------------"
for PAIR in "WOULD-REJECT\[P0-1\]:$GW_LOG" "WOULD-REJECT\[P1-2\]:$AG_LOG" "WOULD-500\[P1-5\]:$GW_LOG"; do
    IFS=':' read -r pattern logfile <<< "$PAIR"
    [ -f "$logfile" ] || continue
    hits=$(grep "$pattern" "$logfile" 2>/dev/null | tail -5)
    if [ -n "$hits" ]; then
        echo
        echo "$pattern:"
        echo "$hits" | sed 's/^/  /'
    fi
done

echo
echo "$(bold "Next steps:")"
echo "  - Review docs/PHASE_A_OBSERVATION.md for go/no-go criteria"
echo "  - If all green: proceed to Phase B enforcement commits"
echo "  - If yellow/red: investigate before any enforcement flip"
