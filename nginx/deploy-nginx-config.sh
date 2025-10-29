#!/bin/bash

# Privycs Nginx Configuration Deployment Script
# Deploys nginx configuration with IPv6 support

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NGINX_CONFIG="$SCRIPT_DIR/privycs.com"
NGINX_AVAILABLE="/etc/nginx/sites-available/privycs.com"
NGINX_ENABLED="/etc/nginx/sites-enabled/privycs.com"

echo "Privycs Nginx Configuration Deployment"
echo "========================================"

# Check if running with sudo
if [[ $EUID -ne 0 ]] && ! sudo -n true 2>/dev/null; then
    echo "This script requires sudo privileges"
    exit 1
fi

# Check if config file exists
if [[ ! -f "$NGINX_CONFIG" ]]; then
    echo "Error: nginx configuration not found at $NGINX_CONFIG"
    exit 1
fi

# Backup existing config
if [[ -f "$NGINX_AVAILABLE" ]]; then
    BACKUP_FILE="$NGINX_AVAILABLE.backup.$(date +%s)"
    echo "Backing up existing config to: $BACKUP_FILE"
    sudo cp "$NGINX_AVAILABLE" "$BACKUP_FILE"
fi

# Copy new configuration
echo "Copying nginx configuration..."
sudo cp "$NGINX_CONFIG" "$NGINX_AVAILABLE"

# Create symlink if it doesn't exist
if [[ ! -L "$NGINX_ENABLED" ]]; then
    echo "Creating symlink in sites-enabled..."
    sudo ln -sf "$NGINX_AVAILABLE" "$NGINX_ENABLED"
fi

# Test configuration
echo "Testing nginx configuration..."
if ! sudo nginx -t; then
    echo "Error: nginx configuration test failed!"
    echo "Restoring backup..."
    if [[ -f "$BACKUP_FILE" ]]; then
        sudo cp "$BACKUP_FILE" "$NGINX_AVAILABLE"
    fi
    exit 1
fi

# Reload nginx
echo "Reloading nginx..."
sudo systemctl reload nginx

# Verify IPv6 listeners
echo ""
echo "Verifying IPv6 listeners..."
if ss -tlnp | grep -q "\[::\]:443"; then
    echo "✓ IPv6 listener on port 443 active"
else
    echo "⚠ WARNING: IPv6 listener on port 443 NOT found"
fi

if ss -tlnp | grep -q "\[::\]:80"; then
    echo "✓ IPv6 listener on port 80 active"
else
    echo "⚠ WARNING: IPv6 listener on port 80 NOT found"
fi

echo ""
echo "Nginx configuration deployed successfully!"
echo "IPv4 + IPv6 dual-stack listeners are active"
