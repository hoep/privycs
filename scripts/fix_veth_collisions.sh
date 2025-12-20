#!/bin/bash
# Fix veth subnet collisions by reconfiguring all veths with new unique subnets
# New formula: thirdOctet = 100 + (peerID / 64), fourthOctet = (peerID % 64) * 4

set -e

echo "=== Fixing Veth Subnet Collisions ==="
echo "Date: $(date)"
echo ""

# Find all colliding subnets
echo "Step 1: Finding subnet collisions..."
COLLISIONS=$(ip route | grep "10\." | grep "/30" | awk '{print $1}' | sort | uniq -c | awk '$1 > 1 {print $2}')

if [ -z "$COLLISIONS" ]; then
    echo "No collisions found!"
    exit 0
fi

echo "Found collisions in subnets:"
echo "$COLLISIONS"
echo ""

# For each collision, find the veth interfaces and fix them
for SUBNET in $COLLISIONS; do
    echo "--- Fixing subnet $SUBNET ---"

    # Find all veth interfaces using this subnet
    VETHS=$(ip route | grep "$SUBNET" | awk '{print $3}')

    for VETH in $VETHS; do
        if [[ ! $VETH =~ ^v0-[0-9]+$ ]]; then
            continue
        fi

        # Extract peer_id from veth name (v0-PEERID)
        PEER_ID=${VETH#v0-}
        echo "  Processing veth $VETH (peer_id: $PEER_ID)"

        # Calculate new unique subnet using fixed formula with modulo wrap
        UNIQUE_INDEX=$((PEER_ID % 9984))
        THIRD_OCTET=$((100 + UNIQUE_INDEX / 64))
        FOURTH_OCTET=$(((UNIQUE_INDEX % 64) * 4))

        NEW_SUBNET="10.${THIRD_OCTET}.${FOURTH_OCTET}/30"
        NEW_HOST_IP="10.${THIRD_OCTET}.$((FOURTH_OCTET + 1))/30"
        NEW_NS_IP="10.${THIRD_OCTET}.$((FOURTH_OCTET + 2))/30"

        echo "    Old subnet: $SUBNET"
        echo "    New subnet: $NEW_SUBNET"

        # Find the namespace for this veth
        V1_VETH="v1-${PEER_ID}"
        NS=$(ip link show "$VETH" 2>/dev/null | grep -oP 'link-netns \K\S+' || echo "")

        if [ -z "$NS" ]; then
            echo "    Warning: Could not find namespace for $VETH, skipping"
            continue
        fi

        echo "    Namespace: $NS"

        # Remove old IP addresses
        sudo ip addr flush dev "$VETH" 2>/dev/null || true
        sudo ip netns exec "$NS" ip addr flush dev "$V1_VETH" 2>/dev/null || true

        # Add new IP addresses
        sudo ip addr add "$NEW_HOST_IP" dev "$VETH"
        sudo ip netns exec "$NS" ip addr add "$NEW_NS_IP" dev "$V1_VETH"

        # Get VPN endpoints for this namespace and update routes
        VPN_ENDPOINTS=$(sudo ip netns exec "$NS" ip route | grep "via 10\." | awk '{print $1}')
        NEW_HOST_IP_NO_MASK="10.${THIRD_OCTET}.$((FOURTH_OCTET + 1))"

        for EP in $VPN_ENDPOINTS; do
            sudo ip netns exec "$NS" ip route del "$EP" 2>/dev/null || true
            sudo ip netns exec "$NS" ip route add "$EP" via "$NEW_HOST_IP_NO_MASK" dev "$V1_VETH" 2>/dev/null || true
        done

        # Add NAT rule for new subnet (if not exists)
        if ! sudo iptables -t nat -C POSTROUTING -s "$NEW_SUBNET" -j MASQUERADE 2>/dev/null; then
            sudo iptables -t nat -A POSTROUTING -s "$NEW_SUBNET" -j MASQUERADE
        fi

        echo "    Fixed!"
    done
done

echo ""
echo "=== Verifying no more collisions ==="
REMAINING=$(ip route | grep "10\." | grep "/30" | awk '{print $1}' | sort | uniq -c | awk '$1 > 1 {print $2}')

if [ -z "$REMAINING" ]; then
    echo "All collisions fixed!"
else
    echo "Warning: Some collisions remain:"
    echo "$REMAINING"
fi

echo ""
echo "Done!"
