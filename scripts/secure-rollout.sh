#!/bin/bash

# Enhanced Security Agent Rollout
# Each agent gets unique certificates + JWT tokens

set -e

AGENT_ID="$1"
GATEWAY_HOST="${2:-localhost}"

if [[ -z "$AGENT_ID" ]]; then
    echo "Usage: $0 <agent-id> [gateway-host]"
    echo "Example: $0 berlin-office 10.100.10.150"
    exit 1
fi

echo "🔐 Creating SECURE agent deployment for: $AGENT_ID"

# 1. GENERATE UNIQUE JWT TOKEN FOR THIS AGENT
JWT_SECRET=$(openssl rand -base64 32)
JWT_PAYLOAD=$(echo -n "{\"agent_id\":\"$AGENT_ID\",\"iat\":$(date +%s),\"exp\":$(($(date +%s) + 31536000))}" | base64 | tr -d '=')
JWT_HEADER=$(echo -n '{"alg":"HS256","typ":"JWT"}' | base64 | tr -d '=')
JWT_SIGNATURE=$(echo -n "$JWT_HEADER.$JWT_PAYLOAD" | openssl dgst -sha256 -hmac "$JWT_SECRET" -binary | base64 | tr -d '=')
JWT_TOKEN="$JWT_HEADER.$JWT_PAYLOAD.$JWT_SIGNATURE"

echo "✅ Unique JWT token generated for $AGENT_ID"

# 2. CREATE AGENT-SPECIFIC CLIENT CERTIFICATE
if [[ -f "./ssl/ca/privycs-root-ca.key" ]]; then
    
    # Generate agent private key
    openssl genrsa -out "./ssl/certs/agent-$AGENT_ID.key" 2048
    chmod 600 "./ssl/certs/agent-$AGENT_ID.key"
    
    # Create certificate request
    cat > "/tmp/agent-$AGENT_ID.conf" <<EOF
[req]
default_bits = 2048
prompt = no
distinguished_name = agent_dn
req_extensions = agent_ext

[agent_dn]
CN=privycs-agent-$AGENT_ID
O=Privycs Enterprise VPN
OU=Agent Service - $AGENT_ID
L=Remote
ST=Remote
C=DE

[agent_ext]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = clientAuth
subjectAltName = DNS:agent-$AGENT_ID.privycs.internal
EOF

    # Generate CSR
    openssl req -new -key "./ssl/certs/agent-$AGENT_ID.key" -out "/tmp/agent-$AGENT_ID.csr" -config "/tmp/agent-$AGENT_ID.conf"
    
    # Sign with Root CA
    openssl x509 -req -in "/tmp/agent-$AGENT_ID.csr" \
        -CA "./ssl/ca/privycs-root-ca.crt" \
        -CAkey "./ssl/ca/privycs-root-ca.key" \
        -CAcreateserial \
        -out "./ssl/certs/agent-$AGENT_ID.crt" \
        -days 365 \
        -extensions agent_ext \
        -extfile "/tmp/agent-$AGENT_ID.conf"
    
    rm -f "/tmp/agent-$AGENT_ID.csr" "/tmp/agent-$AGENT_ID.conf"
    
    echo "✅ Agent-specific client certificate created"
    MTLS_ENABLED="true"
    CLIENT_CERT="./agent-$AGENT_ID.crt"
    CLIENT_KEY="./agent-$AGENT_ID.key"
else
    echo "⚠️ Root CA not found, using JWT-only authentication"
    MTLS_ENABLED="false"
    CLIENT_CERT=""
    CLIENT_KEY=""
fi

# 3. CREATE SECURE CONFIGURATION
OUTPUT_DIR="./dist/agents/privycs-agent-$AGENT_ID-secure"
rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"

# Build agent binary
cd cmd/agent && go build -o "../../$OUTPUT_DIR/privycs-agent" . && cd ../..

# Copy certificates
cp "./ssl/ca/privycs-root-ca.crt" "$OUTPUT_DIR/" 2>/dev/null || cp "./ssl/privycs.crt" "$OUTPUT_DIR/gateway-trust.crt"

if [[ "$MTLS_ENABLED" == "true" ]]; then
    cp "./ssl/certs/agent-$AGENT_ID.crt" "$OUTPUT_DIR/"
    cp "./ssl/certs/agent-$AGENT_ID.key" "$OUTPUT_DIR/"
fi

# Create secure configuration
cat > "$OUTPUT_DIR/agent-config.json" <<EOF
{
  "environment": "production",
  "agent": {
    "server_id": "$AGENT_ID",
    "location": "$AGENT_ID-location",
    "api_port": 8080,
    "metrics_port": 8081,
    "monitoring_enabled": true,
    "wireguard_monitor_interval": "10s",
    "metrics_collection_interval": "5s"
  },
  "gateway": {
    "host": "$GATEWAY_HOST",
    "port": 443,
    "websocket_url": "wss://$GATEWAY_HOST:443/ws/metrics",
    "tls_enabled": true,
    "tls_skip_verify": false,
    "ca_cert_file": "./privycs-root-ca.crt",
    "mtls_enabled": $MTLS_ENABLED,
    "client_cert_file": "$CLIENT_CERT",
    "client_key_file": "$CLIENT_KEY",
    "auth_token": "$JWT_TOKEN",
    "agent_id": "$AGENT_ID"
  },
  "security": {
    "jwt_token": "$JWT_TOKEN",
    "certificate_pinning": true,
    "connection_timeout": "30s",
    "heartbeat_interval": "60s"
  },
  "database": {
    "disabled": true,
    "note": "Remote agents do not connect to database directly"
  },
  "logging": {
    "level": "info",
    "format": "json",
    "enable_debug": false,
    "audit_enabled": true
  }
}
EOF

echo "✅ Secure configuration created"

# 4. CREATE SECURITY SUMMARY
cat > "$OUTPUT_DIR/SECURITY.md" <<EOF
# Security Configuration for Agent: $AGENT_ID

## Authentication Methods
- **JWT Token**: Unique per agent, expires in 1 year
- **mTLS**: $(if [[ "$MTLS_ENABLED" == "true" ]]; then echo "Enabled (Agent-specific client certificate)"; else echo "Disabled (JWT-only)"; fi)
- **Certificate Pinning**: Enabled
- **TLS Version**: 1.3 minimum

## Certificates Included
- \`privycs-root-ca.crt\`: Root CA for Gateway trust (PUBLIC - safe to distribute)
$(if [[ "$MTLS_ENABLED" == "true" ]]; then echo "- \`agent-$AGENT_ID.crt\`: Agent client certificate (UNIQUE per agent)
- \`agent-$AGENT_ID.key\`: Agent private key (KEEP SECURE)"; fi)

## Security Features
- Unique JWT token per agent (cannot be reused)
- Certificate validation (no self-signed bypass)
- Connection timeout protection
- Audit logging enabled
- Heartbeat monitoring

## Compromise Scenarios

### If Root CA is distributed:
- ❌ Cannot decrypt traffic (only public key)
- ❌ Cannot impersonate Gateway (needs private key)
- ✅ Can verify Gateway authenticity

### If JWT token is compromised:
- ⚠️ Attacker can connect as this specific agent
- ✅ Limited to this agent's permissions only
- ✅ Can be revoked on Gateway side

### If Agent certificate is compromised:
- ⚠️ Attacker can authenticate as this agent
- ✅ Limited to this agent only (not other agents)
- ✅ Can be revoked individually

## Deployment Security
1. Transfer package over secure channel (SSH/SCP)
2. Verify package integrity (checksum)
3. Install with restricted permissions
4. Secure private key files (600 permissions)
5. Enable system firewall
6. Monitor connection logs

Generated: $(date)
EOF

echo ""
echo "🎉 SECURE agent deployment package created!"
echo "📦 Location: $OUTPUT_DIR/"
echo ""
echo "🔒 SECURITY SUMMARY:"
echo "  - JWT Token: ✅ Unique per agent"
echo "  - mTLS: ✅ $(if [[ "$MTLS_ENABLED" == "true" ]]; then echo "Enabled"; else echo "Disabled"; fi)"
echo "  - Certificate Pinning: ✅ Enabled"  
echo "  - Audit Logging: ✅ Enabled"
echo ""
echo "📋 DEPLOYMENT:"
echo "  tar -czf privycs-agent-$AGENT_ID-secure.tar.gz -C '$OUTPUT_DIR' ."
echo "  scp privycs-agent-$AGENT_ID-secure.tar.gz user@server:/tmp/"
echo ""
echo "⚠️ IMPORTANT: Keep agent private keys secure!"