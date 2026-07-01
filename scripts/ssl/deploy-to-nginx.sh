#!/bin/bash

# Privycs SSL Certificate Deployment to Nginx
# Deploys certificates from Let's Encrypt to Nginx reverse proxy

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DOMAIN="${1:?domain argument required}"
NGINX_CERT_DIR="/etc/nginx/ssl"
LETSENCRYPT_DIR="/etc/letsencrypt/live"

log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] SSL-NGINX: $*"
}

error() {
    log "ERROR: $*"
    exit 1
}

# Check if running with sufficient privileges
if [[ $EUID -ne 0 ]] && ! sudo -n true 2>/dev/null; then
    error "This script requires root privileges or passwordless sudo"
fi

log "Deploying SSL certificates for $DOMAIN to Nginx..."

# Check if Let's Encrypt certificates exist
CERT_PATH="$LETSENCRYPT_DIR/$DOMAIN"
if [[ ! -d "$CERT_PATH" ]]; then
    error "Let's Encrypt certificates not found at $CERT_PATH"
fi

if [[ ! -f "$CERT_PATH/fullchain.pem" ]] || [[ ! -f "$CERT_PATH/privkey.pem" ]]; then
    error "Certificate files missing in $CERT_PATH"
fi

# Create Nginx SSL directory if it doesn't exist
log "Creating Nginx SSL directory..."
sudo mkdir -p "$NGINX_CERT_DIR"

# Copy certificates to Nginx directory with proper permissions
log "Copying certificates to Nginx..."
sudo cp "$CERT_PATH/fullchain.pem" "$NGINX_CERT_DIR/$DOMAIN.crt"
sudo cp "$CERT_PATH/privkey.pem" "$NGINX_CERT_DIR/$DOMAIN.key"
sudo cp "$CERT_PATH/chain.pem" "$NGINX_CERT_DIR/$DOMAIN-chain.crt" 2>/dev/null || true

# Set proper permissions
sudo chown root:root "$NGINX_CERT_DIR/$DOMAIN".*
sudo chmod 644 "$NGINX_CERT_DIR/$DOMAIN.crt"
sudo chmod 600 "$NGINX_CERT_DIR/$DOMAIN.key"
sudo chmod 644 "$NGINX_CERT_DIR/$DOMAIN-chain.crt" 2>/dev/null || true

# Update Nginx configuration to use the certificates
log "Updating Nginx configuration..."
NGINX_CONFIG="/etc/nginx/sites-available/privycs"

if [[ -f "$NGINX_CONFIG" ]]; then
    # Create backup
    sudo cp "$NGINX_CONFIG" "$NGINX_CONFIG.backup.$(date +%s)"

    # Update certificate paths in Nginx config
    sudo sed -i \
        -e "s|ssl_certificate .*|ssl_certificate $NGINX_CERT_DIR/$DOMAIN.crt;|" \
        -e "s|ssl_certificate_key .*|ssl_certificate_key $NGINX_CERT_DIR/$DOMAIN.key;|" \
        "$NGINX_CONFIG"

    log "Nginx configuration updated"
else
    log "WARNING: Nginx configuration file not found at $NGINX_CONFIG"
fi

# Test Nginx configuration
log "Testing Nginx configuration..."
if ! sudo nginx -t; then
    error "Nginx configuration test failed"
fi

# Reload Nginx
log "Reloading Nginx..."
sudo systemctl reload nginx

# Verify SSL certificate deployment
log "Verifying SSL certificate deployment..."
if command -v openssl >/dev/null 2>&1; then
    CERT_INFO=$(sudo openssl x509 -in "$NGINX_CERT_DIR/$DOMAIN.crt" -text -noout)
    EXPIRY_DATE=$(echo "$CERT_INFO" | grep "Not After" | cut -d: -f2- | xargs)
    SUBJECT=$(echo "$CERT_INFO" | grep "Subject:" | cut -d: -f2- | xargs)

    log "Certificate deployed successfully!"
    log "Subject: $SUBJECT"
    log "Expires: $EXPIRY_DATE"
else
    log "Certificate deployed successfully! (openssl not available for verification)"
fi

# Log to syslog for monitoring
logger -t privycs-ssl "SSL certificate deployed for $DOMAIN to Nginx"

# Send notification to Privycs API (if available)
if curl -f -s http://localhost:8080/health >/dev/null 2>&1; then
    log "Notifying Privycs Gateway about certificate deployment..."
    curl -X POST http://localhost:8080/api/v1/ssl/events \
        -H "Content-Type: application/json" \
        -d "{
            \"domain\": \"$DOMAIN\",
            \"event_type\": \"certificate_deployed\",
            \"event_level\": \"info\",
            \"event_message\": \"SSL certificate deployed to Nginx reverse proxy\",
            \"source\": \"nginx_deployment_script\"
        }" 2>/dev/null || true
fi

log "SSL certificate deployment to Nginx completed successfully!"
