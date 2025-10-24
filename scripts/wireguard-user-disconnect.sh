#!/bin/bash
# WireGuard User Disconnect Hook
# Called when a WireGuard peer disconnects
# Environment variables provided by WireGuard:
# - PEER_PUBLIC_KEY: Public key of disconnecting peer
# - PEER_ENDPOINT: Endpoint IP:port of peer

set -e

# Configuration
GATEWAY_API_URL="${GATEWAY_API_URL:-http://localhost:8080}"
INTERFACE_ID="${WG_INTERFACE_ID:-1}"
LOG_FILE="/var/log/privycs/wireguard-hooks.log"
CLEAR_RULES_ON_DISCONNECT="${CLEAR_RULES_ON_DISCONNECT:-true}"

# Logging function
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] [DISCONNECT] $*" | tee -a "$LOG_FILE"
}

# Error handling
error_exit() {
    log "ERROR: $1"
    exit 1
}

# Validate environment variables
if [ -z "$PEER_PUBLIC_KEY" ]; then
    error_exit "PEER_PUBLIC_KEY environment variable not set"
fi

log "Peer disconnecting with public key: $PEER_PUBLIC_KEY"

# Query database to get user ID for this public key
RESPONSE=$(curl -s -X GET \
    "$GATEWAY_API_URL/api/v1/vpn/peers/lookup?public_key=$PEER_PUBLIC_KEY&interface_id=$INTERFACE_ID" \
    -H "Content-Type: application/json" 2>&1)

if [ $? -ne 0 ]; then
    log "WARNING: Failed to query gateway API: $RESPONSE"
    exit 0  # Don't fail on disconnect
fi

# Parse response to get user_id and vpn_ip
USER_ID=$(echo "$RESPONSE" | jq -r '.data.user_id // empty')
VPN_IP=$(echo "$RESPONSE" | jq -r '.data.vpn_ip // empty')

if [ -z "$USER_ID" ]; then
    log "WARNING: Could not find user for public key $PEER_PUBLIC_KEY"
    exit 0  # Don't fail on disconnect
fi

log "User identified: $USER_ID with VPN IP: $VPN_IP"

# Clear firewall rules if configured
if [ "$CLEAR_RULES_ON_DISCONNECT" = "true" ]; then
    log "Clearing firewall rules for user $USER_ID"

    FIREWALL_RESPONSE=$(curl -s -X DELETE \
        "$GATEWAY_API_URL/api/v1/firewall/rules/$USER_ID" \
        -H "Content-Type: application/json" 2>&1)

    if [ $? -ne 0 ]; then
        log "WARNING: Failed to clear firewall rules: $FIREWALL_RESPONSE"
    else
        FIREWALL_SUCCESS=$(echo "$FIREWALL_RESPONSE" | jq -r '.success // false')
        if [ "$FIREWALL_SUCCESS" = "true" ]; then
            log "Firewall rules cleared successfully for user $USER_ID"
        else
            log "WARNING: Firewall rule clear failed: $(echo "$FIREWALL_RESPONSE" | jq -r '.message')"
        fi
    fi
else
    log "Firewall rules kept (CLEAR_RULES_ON_DISCONNECT=false)"
fi

# Log disconnection event to audit log
curl -s -X POST \
    "$GATEWAY_API_URL/api/v1/audit/network-access" \
    -H "Content-Type: application/json" \
    -d "{\"user_id\":\"$USER_ID\",\"source_ip\":\"$VPN_IP\",\"action\":\"disconnect\",\"interface_id\":$INTERFACE_ID}" \
    >> "$LOG_FILE" 2>&1

log "User $USER_ID disconnected from $VPN_IP"
exit 0
