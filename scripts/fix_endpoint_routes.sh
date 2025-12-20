#!/bin/bash
# Fix missing endpoint routes for WireGuard namespaces
# The endpoint IP must be routed via the veth pair, not the WG interface

set -e

echo "=== Fixing Missing Endpoint Routes ==="
echo "Date: $(date)"
echo ""

FIXED=0
ALREADY_OK=0
ERRORS=0

for NS in $(sudo ip netns list | awk '{print $1}'); do
    # Get the WireGuard interface in this namespace
    WG_IF=$(sudo ip netns exec "$NS" wg show interfaces 2>/dev/null | head -1)

    if [ -z "$WG_IF" ]; then
        continue
    fi

    # Get the endpoint IP
    ENDPOINT=$(sudo ip netns exec "$NS" wg show "$WG_IF" endpoints 2>/dev/null | awk '{print $2}' | cut -d: -f1)

    if [ -z "$ENDPOINT" ]; then
        continue
    fi

    # Check if endpoint route exists via veth
    EXISTING_ROUTE=$(sudo ip netns exec "$NS" ip route get "$ENDPOINT" 2>/dev/null | grep "via 10\." || echo "")

    if [ -n "$EXISTING_ROUTE" ]; then
        ALREADY_OK=$((ALREADY_OK+1))
        continue
    fi

    # Find the veth interface and gateway in the namespace
    V1_IF=$(sudo ip netns exec "$NS" ip link show 2>/dev/null | grep -oP 'v1-\d+' | head -1)

    if [ -z "$V1_IF" ]; then
        echo "ERROR: $NS - no v1 interface found"
        ERRORS=$((ERRORS+1))
        continue
    fi

    # Get the gateway IP (host side of veth, ending in .1)
    GW_IP=$(sudo ip netns exec "$NS" ip addr show "$V1_IF" 2>/dev/null | grep -oP 'inet \K[0-9.]+' | sed 's/2$/1/')

    if [ -z "$GW_IP" ]; then
        echo "ERROR: $NS - could not determine gateway IP"
        ERRORS=$((ERRORS+1))
        continue
    fi

    echo "FIX: $NS - adding route for $ENDPOINT via $GW_IP dev $V1_IF"

    # Delete any existing route for this endpoint (might be wrong)
    sudo ip netns exec "$NS" ip route del "$ENDPOINT" 2>/dev/null || true

    # Add correct route via veth
    if sudo ip netns exec "$NS" ip route add "$ENDPOINT" via "$GW_IP" dev "$V1_IF" 2>&1; then
        FIXED=$((FIXED+1))
    else
        echo "  ERROR adding route"
        ERRORS=$((ERRORS+1))
    fi
done

echo ""
echo "=== Summary ==="
echo "Fixed: $FIXED"
echo "Already OK: $ALREADY_OK"
echo "Errors: $ERRORS"
echo ""
echo "Done!"
