#!/bin/bash
# Repair veth IP addresses that have wrong format (3-octet instead of 4-octet)
# This fixes the bug where IPs like 10.242.61/30 were set instead of 10.242.60.1/30

set -e

echo "=== Repairing Veth IP Addresses ==="
echo "Date: $(date)"
echo ""

REPAIRED=0
SKIPPED=0
ERRORS=0

# Get all veth interfaces on host
for VETH in $(ip link show | grep -oP 'v0-\d+' | sort -u); do
    PEER_ID=${VETH#v0-}

    # Get current IP
    CURRENT_IP=$(ip addr show "$VETH" 2>/dev/null | grep -oP 'inet \K[0-9.]+/[0-9]+' | head -1)

    if [ -z "$CURRENT_IP" ]; then
        echo "SKIP: $VETH has no IP"
        SKIPPED=$((SKIPPED+1))
        continue
    fi

    # Check if IP has wrong format (x.x.x.0/30 instead of x.x.x.1/30)
    if [[ ! $CURRENT_IP =~ \.1/30$ ]]; then
        echo "REPAIR: $VETH has wrong IP: $CURRENT_IP"

        # Calculate correct subnet using peer ID
        UNIQUE_INDEX=$((PEER_ID % 9984))
        THIRD_OCTET=$((100 + UNIQUE_INDEX / 64))
        FOURTH_OCTET=$(((UNIQUE_INDEX % 64) * 4))

        NEW_HOST_IP="10.${THIRD_OCTET}.${FOURTH_OCTET}.1/30"
        NEW_NS_IP="10.${THIRD_OCTET}.${FOURTH_OCTET}.2/30"
        NEW_SUBNET="10.${THIRD_OCTET}.${FOURTH_OCTET}.0/30"
        NEW_HOST_IP_NO_MASK="10.${THIRD_OCTET}.${FOURTH_OCTET}.1"

        echo "  Correct IPs: host=$NEW_HOST_IP ns=$NEW_NS_IP"

        # Find namespace
        NS=$(ip link show "$VETH" 2>/dev/null | grep -oP 'link-netns \K\S+' || echo "")
        V1_VETH="v1-${PEER_ID}"

        if [ -z "$NS" ]; then
            echo "  ERROR: Could not find namespace for $VETH"
            ERRORS=$((ERRORS+1))
            continue
        fi

        echo "  Namespace: $NS"

        # Flush old IPs
        sudo ip addr flush dev "$VETH" 2>/dev/null || true
        sudo ip netns exec "$NS" ip addr flush dev "$V1_VETH" 2>/dev/null || true

        # Add new IPs
        sudo ip addr add "$NEW_HOST_IP" dev "$VETH"
        sudo ip netns exec "$NS" ip addr add "$NEW_NS_IP" dev "$V1_VETH"

        # Update routes in namespace
        VPN_ENDPOINTS=$(sudo ip netns exec "$NS" ip route | grep "via 10\." | awk '{print $1}')
        for EP in $VPN_ENDPOINTS; do
            sudo ip netns exec "$NS" ip route del "$EP" 2>/dev/null || true
            sudo ip netns exec "$NS" ip route add "$EP" via "$NEW_HOST_IP_NO_MASK" dev "$V1_VETH" 2>/dev/null || true
        done

        # Add NAT rule if not exists
        if ! sudo iptables -t nat -C POSTROUTING -s "$NEW_SUBNET" -j MASQUERADE 2>/dev/null; then
            sudo iptables -t nat -A POSTROUTING -s "$NEW_SUBNET" -j MASQUERADE
        fi

        echo "  REPAIRED!"
        REPAIRED=$((REPAIRED+1))
    else
        SKIPPED=$((SKIPPED+1))
    fi
done

echo ""
echo "=== Summary ==="
echo "Repaired: $REPAIRED"
echo "Skipped (already correct): $SKIPPED"
echo "Errors: $ERRORS"
echo ""
echo "Done!"
