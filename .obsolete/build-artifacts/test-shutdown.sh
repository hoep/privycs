#!/bin/bash
set -e
echo "=== Starting fresh agent ==="
./bin/agent > /tmp/agent-test.log 2>&1 &
APID=$!
echo "Started agent PID: $APID"
sleep 6
echo ""
echo "=== Sending SIGTERM to PID $APID ==="
kill -TERM $APID
sleep 1
if ps -p $APID > /dev/null 2>&1; then
    echo "⚠ Still running after 1s"
else
    echo "✓ Stopped after 1s"
fi
sleep 2
if ps -p $APID > /dev/null 2>&1; then
    echo "✗ HANGING after 3s - investigating..."
    echo "Stack trace:"
    sudo gdb -p $APID -batch -ex "thread apply all bt" 2>&1 | head -100
    kill -9 $APID
    echo "Force killed."
else
    echo "✓ Clean exit within 3s"
fi
echo ""
echo "=== Last shutdown logs ==="
tail -30 /tmp/agent-test.log | grep -E "shutdown|Stopping|DEBUG|Received" || echo "No shutdown logs found"
