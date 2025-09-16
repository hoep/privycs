#!/bin/bash

# Privycs Nginx Reverse Proxy Setup Script
# Installs and configures Nginx with SSL termination for Privycs

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*" >&2
}

error() {
    log "ERROR: $*"
    exit 1
}

# Check if running as root
if [[ $EUID -eq 0 ]]; then
    error "This script should not be run as root. Run as regular user with sudo access."
fi

log "Installing Nginx reverse proxy for Privycs..."

# Update package lists
log "Updating package lists..."
sudo apt update

# Install Nginx if not already installed
if ! command -v nginx >/dev/null 2>&1; then
    log "Installing Nginx..."
    sudo apt install -y nginx
else
    log "Nginx already installed"
fi

# Install Certbot for Let's Encrypt if not already installed
if ! command -v certbot >/dev/null 2>&1; then
    log "Installing Certbot for Let's Encrypt..."
    sudo apt install -y certbot python3-certbot-nginx
else
    log "Certbot already installed"
fi

# Create necessary directories
log "Creating directories..."
sudo mkdir -p /etc/nginx/sites-available
sudo mkdir -p /etc/nginx/sites-enabled
sudo mkdir -p /var/www/certbot
sudo mkdir -p /var/log/nginx

# Backup existing Nginx configuration
if [[ -f /etc/nginx/sites-available/default ]]; then
    log "Backing up existing Nginx configuration..."
    sudo cp /etc/nginx/sites-available/default /etc/nginx/sites-available/default.backup.$(date +%s)
fi

# Copy Privycs Nginx configuration
log "Installing Privycs Nginx configuration..."
sudo cp "$PROJECT_ROOT/config/nginx/privycs.conf" /etc/nginx/sites-available/privycs

# Enable the site
log "Enabling Privycs site..."
sudo ln -sf /etc/nginx/sites-available/privycs /etc/nginx/sites-enabled/privycs

# Disable default site if it exists
if [[ -L /etc/nginx/sites-enabled/default ]]; then
    log "Disabling default Nginx site..."
    sudo unlink /etc/nginx/sites-enabled/default
fi

# Test Nginx configuration
log "Testing Nginx configuration..."
sudo nginx -t

# Create systemd service for automatic SSL certificate deployment
log "Creating SSL deployment service..."
sudo tee /etc/systemd/system/privycs-ssl-deploy.service > /dev/null << 'EOF'
[Unit]
Description=Privycs SSL Certificate Deployment
After=network.target

[Service]
Type=oneshot
User=root
ExecStart=/usr/local/bin/deploy-privycs-ssl.sh
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

# Create SSL deployment script
log "Creating SSL deployment script..."
sudo tee /usr/local/bin/deploy-privycs-ssl.sh > /dev/null << 'EOF'
#!/bin/bash

# Privycs SSL Certificate Deployment Script
# Automatically deploys renewed certificates to Nginx

set -euo pipefail

log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*" | logger -t privycs-ssl-deploy
}

# Check if certificates exist
if [[ ! -f /etc/letsencrypt/live/privycs.com/fullchain.pem ]]; then
    log "ERROR: SSL certificates not found"
    exit 1
fi

# Test Nginx configuration
if ! nginx -t; then
    log "ERROR: Nginx configuration test failed"
    exit 1
fi

# Reload Nginx
log "Reloading Nginx with new certificates..."
systemctl reload nginx

log "SSL certificate deployment completed successfully"
EOF

sudo chmod +x /usr/local/bin/deploy-privycs-ssl.sh

# Create Certbot renewal hook
log "Creating Certbot renewal hook..."
sudo mkdir -p /etc/letsencrypt/renewal-hooks/deploy
sudo tee /etc/letsencrypt/renewal-hooks/deploy/privycs-nginx.sh > /dev/null << 'EOF'
#!/bin/bash
systemctl restart privycs-ssl-deploy.service
EOF
sudo chmod +x /etc/letsencrypt/renewal-hooks/deploy/privycs-nginx.sh

# Start and enable services
log "Starting and enabling services..."
sudo systemctl daemon-reload
sudo systemctl enable nginx
sudo systemctl enable privycs-ssl-deploy.service

# Check if we should obtain SSL certificates
if [[ "${1:-}" == "--obtain-ssl" ]]; then
    log "Obtaining SSL certificates..."
    
    # Check if domain is properly configured
    read -p "Enter your domain (default: privycs.com): " DOMAIN
    DOMAIN=${DOMAIN:-privycs.com}
    
    read -p "Enter your email for Let's Encrypt: " EMAIL
    
    if [[ -z "$EMAIL" ]]; then
        error "Email is required for Let's Encrypt"
    fi
    
    # Start Nginx to handle ACME challenge
    sudo systemctl start nginx
    
    # Obtain certificate
    log "Requesting SSL certificate for $DOMAIN..."
    sudo certbot certonly \
        --webroot \
        --webroot-path=/var/www/certbot \
        --email "$EMAIL" \
        --agree-tos \
        --no-eff-email \
        -d "$DOMAIN" \
        -d "*.${DOMAIN}"
    
    # Deploy the certificate
    sudo systemctl start privycs-ssl-deploy.service
    
    log "SSL certificate obtained and deployed successfully!"
else
    # Start Nginx without SSL first
    log "Starting Nginx..."
    sudo systemctl start nginx
    
    log "Nginx proxy setup completed!"
    log ""
    log "Next steps:"
    log "1. Configure your DNS to point to this server"
    log "2. Run this script with --obtain-ssl to get SSL certificates:"
    log "   sudo $0 --obtain-ssl"
    log "3. Start your Privycs services (frontend on port 3000, backend on port 8080)"
fi

log "Nginx reverse proxy setup completed successfully!"
log ""
log "Service URLs:"
log "- HTTP:  http://$(hostname -I | awk '{print $1}')"
log "- HTTPS: https://$(hostname -I | awk '{print $1}') (after SSL setup)"
log ""
log "Configuration files:"
log "- Nginx config: /etc/nginx/sites-available/privycs"
log "- SSL deploy script: /usr/local/bin/deploy-privycs-ssl.sh"