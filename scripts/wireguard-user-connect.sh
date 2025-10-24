#!/bin/bash
# WireGuard User Connect Hook
# Called when a WireGuard peer establishes connection
# Environment variables provided by WireGuard:
# - PEER_PUBLIC_KEY: Public key of connecting peer
# - PEER_ENDPOINT: Endpoint IP:port of peer

set -e

# Configuration
GATEWAY_API_URL="${GATEWAY_API_URL:-http://localhost:8080}"
INTERFACE_ID="${WG_INTERFACE_ID:-1}"
LOG_FILE="/var/log/privycs/wireguard-hooks.log"

# Logging function
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] [CONNECT] $*" | tee -a "$LOG_FILE"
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

log "Peer connecting with public key: $PEER_PUBLIC_KEY"
log "Peer endpoint: ${PEER_ENDPOINT:-unknown}"

# Query database to get user ID and VPN IP for this public key
# This would typically be done via the gateway API
RESPONSE=$(curl -s -X GET \
    "$GATEWAY_API_URL/api/v1/vpn/peers/lookup?public_key=$PEER_PUBLIC_KEY&interface_id=$INTERFACE_ID" \
    -H "Content-Type: application/json" 2>&1)

if [ $? -ne 0 ]; then
    error_exit "Failed to query gateway API: $RESPONSE"
fi

# Parse response to get user_id and vpn_ip
USER_ID=$(echo "$RESPONSE" | jq -r '.data.user_id // empty')
VPN_IP=$(echo "$RESPONSE" | jq -r '.data.vpn_ip // empty')

if [ -z "$USER_ID" ] || [ -z "$VPN_IP" ]; then
    error_exit "Could not find user for public key $PEER_PUBLIC_KEY"
fi

log "User identified: $USER_ID with VPN IP: $VPN_IP"

# Update last handshake timestamp
HANDSHAKE_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
curl -s -X PATCH \
    "$GATEWAY_API_URL/api/v1/vpn/peers/handshake" \
    -H "Content-Type: application/json" \
    -d "{\"public_key\":\"$PEER_PUBLIC_KEY\",\"interface_id\":$INTERFACE_ID,\"handshake_time\":\"$HANDSHAKE_TIME\"}" \
    >> "$LOG_FILE" 2>&1

# Trigger firewall rule synchronization
log "Triggering firewall rule sync for user $USER_ID"
FIREWALL_RESPONSE=$(curl -s -X POST \
    "$GATEWAY_API_URL/api/v1/firewall/sync/$USER_ID" \
    -H "Content-Type: application/json" \
    -d "{\"interface_id\":$INTERFACE_ID}" 2>&1)

if [ $? -ne 0 ]; then
    error_exit "Failed to sync firewall rules: $FIREWALL_RESPONSE"
fi

# Check if firewall sync was successful
FIREWALL_SUCCESS=$(echo "$FIREWALL_RESPONSE" | jq -r '.success // false')
if [ "$FIREWALL_SUCCESS" != "true" ]; then
    FIREWALL_ERROR=$(echo "$FIREWALL_RESPONSE" | jq -r '.message // "Unknown error"')
    error_exit "Firewall sync failed: $FIREWALL_ERROR"
fi

RULES_COUNT=$(echo "$FIREWALL_RESPONSE" | jq -r '.rules_applied_count // 0')
log "Firewall rules applied successfully: $RULES_COUNT rules for user $USER_ID"

# Log connection event to audit log
curl -s -X POST \
    "$GATEWAY_API_URL/api/v1/audit/network-access" \
    -H "Content-Type: application/json" \
    -d "{\"user_id\":\"$USER_ID\",\"source_ip\":\"$VPN_IP\",\"action\":\"connect\",\"interface_id\":$INTERFACE_ID}" \
    >> "$LOG_FILE" 2>&1

log "User $USER_ID connected successfully from $VPN_IP"
exit 0
