#!/bin/bash

# Privycs Certificate Authority Infrastructure
# Creates CA and issues certificates for Gateway + Agents

set -e

CA_DIR="./ssl/ca"
CERTS_DIR="./ssl/certs"
VALIDITY_DAYS=3650  # 10 years for CA
CERT_VALIDITY=365   # 1 year for server certificates

mkdir -p "$CA_DIR" "$CERTS_DIR"

echo "🏛️ Creating Privycs Certificate Authority Infrastructure"

# 1. CREATE ROOT CA PRIVATE KEY
openssl genrsa -out "$CA_DIR/privycs-root-ca.key" 4096
chmod 600 "$CA_DIR/privycs-root-ca.key"
echo "✅ Root CA private key created"

# 2. CREATE ROOT CA CERTIFICATE
cat > "$CA_DIR/ca.conf" <<EOF
[req]
default_bits = 4096
prompt = no
distinguished_name = ca_dn
x509_extensions = ca_ext

[ca_dn]
CN=Privycs Enterprise Root CA
O=Privycs Enterprise VPN
OU=Security Infrastructure
L=Berlin
ST=Berlin
C=DE

[ca_ext]
basicConstraints = critical,CA:TRUE
keyUsage = critical,keyCertSign,cRLSign
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid:always,issuer
EOF

openssl req -new -x509 -key "$CA_DIR/privycs-root-ca.key" -out "$CA_DIR/privycs-root-ca.crt" -days "$VALIDITY_DAYS" -config "$CA_DIR/ca.conf" -extensions ca_ext
echo "✅ Root CA certificate created (valid for $VALIDITY_DAYS days)"

# 3. CREATE GATEWAY CERTIFICATE
openssl genrsa -out "$CERTS_DIR/gateway.key" 2048
chmod 600 "$CERTS_DIR/gateway.key"

cat > "$CERTS_DIR/gateway.conf" <<EOF
[req]
default_bits = 2048
prompt = no
distinguished_name = gateway_dn
req_extensions = gateway_ext

[gateway_dn]
CN=privycs-gateway
O=Privycs Enterprise VPN
OU=Gateway Service
L=Berlin
ST=Berlin
C=DE

[gateway_ext]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth, clientAuth
subjectAltName = @alt_names

[alt_names]
DNS.1 = localhost
DNS.2 = privycs-gateway
DNS.3 = *.privycs.local
DNS.4 = gateway.privycs.internal
IP.1 = 127.0.0.1
IP.2 = ::1
EOF

# Generate Gateway CSR
openssl req -new -key "$CERTS_DIR/gateway.key" -out "$CERTS_DIR/gateway.csr" -config "$CERTS_DIR/gateway.conf"

# Sign Gateway Certificate with Root CA
openssl x509 -req -in "$CERTS_DIR/gateway.csr" -CA "$CA_DIR/privycs-root-ca.crt" -CAkey "$CA_DIR/privycs-root-ca.key" -CAcreateserial -out "$CERTS_DIR/gateway.crt" -days "$CERT_VALIDITY" -extensions gateway_ext -extfile "$CERTS_DIR/gateway.conf"
echo "✅ Gateway certificate created and signed"

# 4. CREATE AGENT CERTIFICATE TEMPLATE FUNCTION
create_agent_cert() {
    local agent_id="$1"
    local agent_hostname="$2"
    
    echo "📡 Creating certificate for Agent: $agent_id ($agent_hostname)"
    
    openssl genrsa -out "$CERTS_DIR/agent-$agent_id.key" 2048
    chmod 600 "$CERTS_DIR/agent-$agent_id.key"

    cat > "$CERTS_DIR/agent-$agent_id.conf" <<EOF
[req]
default_bits = 2048
prompt = no
distinguished_name = agent_dn
req_extensions = agent_ext

[agent_dn]
CN=privycs-agent-$agent_id
O=Privycs Enterprise VPN
OU=Agent Service
L=Remote
ST=Remote
C=DE

[agent_ext]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = clientAuth, serverAuth
subjectAltName = @alt_names

[alt_names]
DNS.1 = $agent_hostname
DNS.2 = privycs-agent-$agent_id
DNS.3 = agent-$agent_id.privycs.internal
EOF

    # Generate Agent CSR
    openssl req -new -key "$CERTS_DIR/agent-$agent_id.key" -out "$CERTS_DIR/agent-$agent_id.csr" -config "$CERTS_DIR/agent-$agent_id.conf"
    
    # Sign Agent Certificate with Root CA
    openssl x509 -req -in "$CERTS_DIR/agent-$agent_id.csr" -CA "$CA_DIR/privycs-root-ca.crt" -CAkey "$CA_DIR/privycs-root-ca.key" -CAcreateserial -out "$CERTS_DIR/agent-$agent_id.crt" -days "$CERT_VALIDITY" -extensions agent_ext -extfile "$CERTS_DIR/agent-$agent_id.conf"
    
    # Cleanup CSR
    rm -f "$CERTS_DIR/agent-$agent_id.csr" "$CERTS_DIR/agent-$agent_id.conf"
    
    echo "✅ Agent certificate created: agent-$agent_id.crt"
}

# Create default agent certificate
create_agent_cert "001" "localhost"

# Cleanup temporary files
rm -f "$CERTS_DIR/gateway.csr" "$CERTS_DIR/gateway.conf"

echo ""
echo "🎉 Certificate Authority Infrastructure Created!"
echo ""
echo "📋 FILES CREATED:"
echo "Root CA:"
echo "  - $CA_DIR/privycs-root-ca.crt (distribute to ALL agents)"
echo "  - $CA_DIR/privycs-root-ca.key (KEEP SECURE on main server)"
echo ""
echo "Gateway:"
echo "  - $CERTS_DIR/gateway.crt (Gateway TLS certificate)"
echo "  - $CERTS_DIR/gateway.key (Gateway private key)"
echo ""
echo "Agent Example:"
echo "  - $CERTS_DIR/agent-001.crt (Agent client certificate)"
echo "  - $CERTS_DIR/agent-001.key (Agent private key)"
echo ""
echo "🔧 DEPLOYMENT INSTRUCTIONS:"
echo "1. Main Server (Gateway):"
echo "   - Use: gateway.crt + gateway.key"
echo "   - Keep: privycs-root-ca.key (for signing new agent certificates)"
echo ""
echo "2. Remote Agent Servers:"
echo "   - Copy: privycs-root-ca.crt (to trust Gateway certificates)"
echo "   - Copy: agent-XXX.crt + agent-XXX.key (for mTLS authentication)"
echo ""
echo "📝 To create additional agent certificates:"
echo "   create_agent_cert \"server-02\" \"192.168.1.100\""
echo "   create_agent_cert \"berlin-office\" \"office.company.com\""