#!/bin/bash

# Privycs SSL Auto-Renewal Script
# This script handles automatic SSL certificate renewal for Privycs setup
# Usage: auto-renew.sh [domain] - if domain specified, renew only that domain

DOMAIN="$1"
# Paths are env-overridable, never the dev tree. Certbot state lives under the
# config dir; the Cloudflare creds file is where install.sh writes it.
PRIVYCS_CONFIG="${PRIVYCS_CONFIG:-/etc/privycs}"
LOG_FILE="${PRIVYCS_LOG_DIR:-/var/log/privycs}/ssl-auto-renewal.log"
CONFIG_DIR="${PRIVYCS_CERTBOT_CONFIG:-$PRIVYCS_CONFIG/certbot/config}"
WORK_DIR="${PRIVYCS_CERTBOT_WORK:-$PRIVYCS_CONFIG/certbot}"
# Must match cmd/gateway/cloudflare_credentials.go and install.sh: the gateway
# runs as the privycs user and rewrites this file when the API token is rotated,
# which it cannot do under root-owned /etc/letsencrypt.
CLOUDFLARE_INI="${PRIVYCS_CLOUDFLARE_INI:-/etc/privycs/cloudflare.ini}"

# Ensure log directory exists
mkdir -p "$(dirname "$LOG_FILE")"

# Function to log with timestamp
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1" | tee -a "$LOG_FILE"
}

if [ -n "$DOMAIN" ]; then
    log "=== Privycs SSL Auto-Renewal Started for domain: $DOMAIN ==="
else
    log "=== Privycs SSL Auto-Renewal Started for all domains ==="
fi

# Check if Cloudflare credentials exist
if [ ! -f "$CLOUDFLARE_INI" ]; then
    log "ERROR: Cloudflare credentials not found at $CLOUDFLARE_INI"
    exit 1
fi

# Ensure our logs directory exists and is writable
mkdir -p "$WORK_DIR/logs"

# Run certbot renew with our custom configuration - no sudo needed
if [ -n "$DOMAIN" ]; then
    log "Running certbot renew for specific domain: $DOMAIN..."
    /usr/bin/certbot renew \
        --config-dir "$CONFIG_DIR" \
        --work-dir "$WORK_DIR" \
        --logs-dir "$WORK_DIR/logs" \
        --dns-cloudflare \
        --dns-cloudflare-credentials "$CLOUDFLARE_INI" \
        --cert-name "$DOMAIN" \
        --quiet \
        --no-random-sleep-on-renew >> "$LOG_FILE" 2>&1
else
    log "Running certbot renew for all domains..."
    /usr/bin/certbot renew \
        --config-dir "$CONFIG_DIR" \
        --work-dir "$WORK_DIR" \
        --logs-dir "$WORK_DIR/logs" \
        --dns-cloudflare \
        --dns-cloudflare-credentials "$CLOUDFLARE_INI" \
        --quiet \
        --no-random-sleep-on-renew >> "$LOG_FILE" 2>&1
fi

CERTBOT_EXIT_CODE=$?

if [ $CERTBOT_EXIT_CODE -eq 0 ]; then
    log "Certbot renew completed successfully"

    # Check if any certificates were actually renewed
    RENEWED_CERTS=$(grep "renewed" "$LOG_FILE" | tail -1)
    if [ -n "$RENEWED_CERTS" ]; then
        log "Certificates renewed: $RENEWED_CERTS"

        # Reload Nginx if certificates were renewed
        if command -v nginx >/dev/null 2>&1; then
            log "Reloading Nginx configuration..."
            nginx -t >> "$LOG_FILE" 2>&1
            if [ $? -eq 0 ]; then
                nginx -s reload >> "$LOG_FILE" 2>&1
                log "Nginx reloaded successfully"
            else
                log "ERROR: Nginx configuration test failed"
            fi
        fi

        # Optionally notify Gateway about renewal
        if pgrep -f "gateway" >/dev/null; then
            log "Notifying Gateway about certificate renewal..."
            curl -s -X POST "http://localhost:8090/api/v1/ssl/notification/renewed" \
                 -H "Content-Type: application/json" \
                 -d '{"domain": "privycs.com", "action": "auto_renewed"}' >> "$LOG_FILE" 2>&1 || true
        fi
    else
        log "No certificates were due for renewal"
    fi
else
    log "ERROR: Certbot renew failed with exit code $CERTBOT_EXIT_CODE"
fi

log "=== Privycs SSL Auto-Renewal Completed ==="

# Clean up old log entries (keep last 100 lines)
tail -n 100 "$LOG_FILE" > "$LOG_FILE.tmp" && mv "$LOG_FILE.tmp" "$LOG_FILE"

exit $CERTBOT_EXIT_CODE
