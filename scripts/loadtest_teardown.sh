#!/usr/bin/env bash
#
# loadtest_teardown.sh
#
# Stops the isolated load-test gateway started by loadtest_start_gateway.sh and
# reminds the operator to drop the throwaway database. It NEVER runs dropdb itself
# (destructive DB command -- operator's call, guard-hook territory).

set -euo pipefail

PIDFILE="${PRIVYCS_LOADTEST_PIDFILE:-/tmp/loadtest-gateway.pid}"
DB="${DB:-privycs_loadtest}"

if [ -f "$PIDFILE" ]; then
    PID="$(cat "$PIDFILE" 2>/dev/null || true)"
    if [ -n "${PID:-}" ] && kill -0 "$PID" 2>/dev/null; then
        echo "Stopping load-test gateway (pid $PID)..."
        kill "$PID"
        # Give it a moment to exit; escalate to SIGKILL if still alive.
        for _ in 1 2 3 4 5 6 7 8 9 10; do
            if kill -0 "$PID" 2>/dev/null; then
                sleep 1
            else
                break
            fi
        done
        if kill -0 "$PID" 2>/dev/null; then
            echo "Process $PID still running; sending SIGKILL."
            kill -9 "$PID" 2>/dev/null || true
        fi
        echo "Stopped."
    else
        echo "No running load-test gateway for pid '${PID:-}' (already stopped)."
    fi
    rm -f "$PIDFILE"
    echo "Removed pidfile $PIDFILE."
else
    echo "No pidfile at $PIDFILE; nothing to stop."
fi

echo
echo "REMINDER: this script does NOT drop the database."
echo "          Run this yourself to reclaim the scratch DB:"
echo
echo "    dropdb $DB"
echo
