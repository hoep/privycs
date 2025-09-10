#!/bin/bash

# Privycs SSL Certificate Generator
# Creates self-signed certificates for WSS connections

set -e

CERT_DIR="./ssl"
DOMAIN="localhost"
VALIDITY_DAYS=365

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -d|--domain)
            DOMAIN="$2"
            shift 2
            ;;
        -v|--validity)
            VALIDITY_DAYS="$2"
            shift 2
            ;;
        -h|--help)
            echo "Usage: $0 [OPTIONS]"
            echo "Options:"
            echo "  -d, --domain DOMAIN     Domain name (default: localhost)"
            echo "  -v, --validity DAYS     Certificate validity in days (default: 365)"
            echo "  -h, --help             Show this help message"
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            exit 1
            ;;
    esac
done

# Create SSL directory
mkdir -p "$CERT_DIR"

echo "🔐 Creating SSL certificates for domain: $DOMAIN"
echo "📅 Validity period: $VALIDITY_DAYS days"

# Generate private key
openssl genrsa -out "$CERT_DIR/privycs.key" 2048
echo "✅ Private key generated: $CERT_DIR/privycs.key"

# Create certificate signing request configuration
cat > "$CERT_DIR/csr.conf" <<EOF
[req]
default_bits = 2048
prompt = no
distinguished_name = dn
req_extensions = v3_req

[dn]
CN=$DOMAIN
O=Privycs Enterprise VPN
OU=IT Department
L=Berlin
ST=Berlin
C=DE

[v3_req]
basicConstraints = CA:FALSE
keyUsage = nonRepudiation, digitalSignature, keyEncipherment
subjectAltName = @alt_names

[alt_names]
DNS.1 = $DOMAIN
DNS.2 = localhost
DNS.3 = *.privycs.local
IP.1 = 127.0.0.1
IP.2 = ::1
EOF

# Generate certificate signing request
openssl req -new -key "$CERT_DIR/privycs.key" -out "$CERT_DIR/privycs.csr" -config "$CERT_DIR/csr.conf"
echo "✅ Certificate signing request generated"

# Generate self-signed certificate
openssl x509 -req -in "$CERT_DIR/privycs.csr" -signkey "$CERT_DIR/privycs.key" -out "$CERT_DIR/privycs.crt" -days "$VALIDITY_DAYS" -extensions v3_req -extfile "$CERT_DIR/csr.conf"
echo "✅ Self-signed certificate generated: $CERT_DIR/privycs.crt"

# Create PEM bundle (certificate + private key)
cat "$CERT_DIR/privycs.crt" "$CERT_DIR/privycs.key" > "$CERT_DIR/privycs.pem"
echo "✅ PEM bundle created: $CERT_DIR/privycs.pem"

# Set proper permissions
chmod 600 "$CERT_DIR/privycs.key"
chmod 644 "$CERT_DIR/privycs.crt"
chmod 644 "$CERT_DIR/privycs.pem"

# Display certificate information
echo ""
echo "📋 CERTIFICATE INFORMATION:"
openssl x509 -in "$CERT_DIR/privycs.crt" -text -noout | grep -A2 "Subject:"
openssl x509 -in "$CERT_DIR/privycs.crt" -text -noout | grep -A10 "Subject Alternative Name"
openssl x509 -in "$CERT_DIR/privycs.crt" -noout -dates

echo ""
echo "🔧 INTEGRATION INSTRUCTIONS:"
echo "Gateway TLS Config:"
echo "  CertFile: \"$CERT_DIR/privycs.crt\""
echo "  KeyFile:  \"$CERT_DIR/privycs.key\""
echo ""
echo "Agent WSS Config:"
echo "  URL: \"wss://$DOMAIN:443/ws/metrics\""
echo "  TLSInsecureSkipVerify: true  // für self-signed certificates"

# Cleanup temporary files
rm -f "$CERT_DIR/csr.conf" "$CERT_DIR/privycs.csr"

echo ""
echo "🎉 SSL certificates successfully created in $CERT_DIR/"