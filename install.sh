#!/bin/bash
# ============================================================================
# Privycs Enterprise VPN Management Platform - Installation Script
# ============================================================================
# Supports: Debian 12+, Ubuntu 22.04+, RHEL 9+, CentOS Stream 9+, Rocky 9+
# Usage: curl -sL -u 'dl:TOKEN' https://www.privycs.com/downloads/install.sh | sudo bash -s -- --token TOKEN
#    or: sudo bash install.sh --token TOKEN
# ============================================================================

set -e

# --- Colors ---
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# --- Defaults ---
PRIVYCS_USER="privycs"
PRIVYCS_HOME="/opt/privycs"
PRIVYCS_CONFIG="/etc/privycs"
PRIVYCS_LOG="/var/log/privycs"
PRIVYCS_DATA="/var/lib/privycs"
DOWNLOAD_BASE="https://www.privycs.com/downloads"
FRONTEND_DIR="/var/www/html"
WEB_DIR="/var/www/privycs"
DOWNLOAD_TOKEN=""
CURL_AUTH=""

# --- Parse arguments ---
while [ $# -gt 0 ]; do
    case "$1" in
        --token)
            DOWNLOAD_TOKEN="$2"
            shift 2
            ;;
        --token=*)
            DOWNLOAD_TOKEN="${1#*=}"
            shift
            ;;
        *)
            shift
            ;;
    esac
done

if [ -n "$DOWNLOAD_TOKEN" ]; then
    CURL_AUTH="-u dl:$DOWNLOAD_TOKEN"
fi

# --- Generated secrets ---
DB_PASSWORD=$(openssl rand -base64 24 | tr -d '/+=' | head -c 24)
JWT_SECRET=$(openssl rand -base64 48 | tr -d '/+=' | head -c 64)
MASTER_KEY=$(openssl rand -hex 32)
ADMIN_PASSWORD=$(openssl rand -base64 12 | tr -d '/+=' | head -c 16)

# ============================================================================
# Helper Functions
# ============================================================================

log_info() { echo -e "${BLUE}[INFO]${NC} $1"; }
log_ok() { echo -e "${GREEN}[OK]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_err() { echo -e "${RED}[ERROR]${NC} $1"; }
log_step() { echo -e "\n${CYAN}=== $1 ===${NC}"; }

check_root() {
    if [ "$EUID" -ne 0 ]; then
        log_err "This script must be run as root (use sudo)"
        exit 1
    fi
}

detect_os() {
    if [ -f /etc/os-release ]; then
        . /etc/os-release
        OS_ID="$ID"
        OS_VERSION="$VERSION_ID"
        OS_NAME="$PRETTY_NAME"
    else
        log_err "Cannot detect operating system"
        exit 1
    fi

    case "$OS_ID" in
        debian|ubuntu|linuxmint)
            PKG_MANAGER="apt-get"
            PKG_INSTALL="apt-get install -y"
            PKG_UPDATE="apt-get update -qq"
            OS_FAMILY="debian"
            ;;
        rhel|centos|rocky|almalinux|fedora)
            PKG_MANAGER="dnf"
            PKG_INSTALL="dnf install -y"
            PKG_UPDATE="dnf makecache -q"
            OS_FAMILY="rhel"
            ;;
        *)
            log_err "Unsupported OS: $OS_ID. Supported: Debian, Ubuntu, RHEL, CentOS, Rocky, AlmaLinux"
            exit 1
            ;;
    esac

    ARCH=$(uname -m)
    case "$ARCH" in
        x86_64) ARCH_GO="amd64" ;;
        aarch64) ARCH_GO="arm64" ;;
        *) log_err "Unsupported architecture: $ARCH"; exit 1 ;;
    esac

    log_ok "Detected: $OS_NAME ($OS_FAMILY/$ARCH_GO)"
}

prompt_yes_no() {
    local prompt="$1"
    local default="${2:-y}"
    local answer
    if [ "$default" = "y" ]; then
        read -p "$(echo -e "${CYAN}$prompt [Y/n]:${NC} ")" answer
        answer="${answer:-y}"
    else
        read -p "$(echo -e "${CYAN}$prompt [y/N]:${NC} ")" answer
        answer="${answer:-n}"
    fi
    [[ "$answer" =~ ^[Yy] ]]
}

prompt_input() {
    local prompt="$1"
    local default="$2"
    local answer
    if [ -n "$default" ]; then
        read -p "$(echo -e "${CYAN}$prompt [$default]:${NC} ")" answer
        echo "${answer:-$default}"
    else
        read -p "$(echo -e "${CYAN}$prompt:${NC} ")" answer
        echo "$answer"
    fi
}

# ============================================================================
# Step 1: Collect User Input
# ============================================================================

collect_input() {
    log_step "Privycs Installation Configuration"

    echo -e "${GREEN}"
    echo "  ____       _                       "
    echo " |  _ \ _ __(_)_   _  ___ ___       "
    echo " | |_) | '__| \ \ / / / __/ __|      "
    echo " |  __/| |  | |\ V / | (__\__ \      "
    echo " |_|   |_|  |_| \_/   \___|___/      "
    echo ""
    echo " Enterprise VPN Management Platform   "
    echo -e "${NC}"

    # FQDN
    PRIVYCS_FQDN=$(prompt_input "Server FQDN (e.g., vpn.example.com)" "")
    if [ -z "$PRIVYCS_FQDN" ]; then
        log_err "FQDN is required"
        exit 1
    fi

    # Admin email
    ADMIN_EMAIL=$(prompt_input "Admin email address" "admin@${PRIVYCS_FQDN}")

    # Cloudflare
    echo ""
    if prompt_yes_no "Configure Cloudflare DNS for automatic SSL certificates?" "y"; then
        USE_CLOUDFLARE=true
        CF_API_TOKEN=$(prompt_input "Cloudflare API Token (DNS edit permission)" "")
        CF_ZONE_ID=$(prompt_input "Cloudflare Zone ID" "")
        if [ -z "$CF_API_TOKEN" ] || [ -z "$CF_ZONE_ID" ]; then
            log_warn "Cloudflare credentials incomplete - SSL will need manual setup"
            USE_CLOUDFLARE=false
        fi
    else
        USE_CLOUDFLARE=false
    fi

    # VPN protocols
    echo ""
    log_info "VPN Protocol Selection:"
    INSTALL_WIREGUARD=false
    INSTALL_OPENVPN=false
    INSTALL_STRONGSWAN=false
    prompt_yes_no "  Install WireGuard?" "y" && INSTALL_WIREGUARD=true
    prompt_yes_no "  Install OpenVPN?" "y" && INSTALL_OPENVPN=true
    prompt_yes_no "  Install strongSwan (IPSec/IKEv2)?" "y" && INSTALL_STRONGSWAN=true

    # Security tools
    echo ""
    log_info "Security Tools:"
    INSTALL_CROWDSEC=false
    INSTALL_SURICATA=false
    prompt_yes_no "  Install CrowdSec (behavioral threat detection)?" "y" && INSTALL_CROWDSEC=true
    prompt_yes_no "  Install Suricata (IDS/IPS)?" "y" && INSTALL_SURICATA=true

    # Summary
    echo ""
    log_step "Installation Summary"
    echo "  FQDN:        $PRIVYCS_FQDN"
    echo "  Admin:       $ADMIN_EMAIL"
    echo "  Cloudflare:  $([ "$USE_CLOUDFLARE" = true ] && echo 'Yes' || echo 'No')"
    echo "  WireGuard:   $([ "$INSTALL_WIREGUARD" = true ] && echo 'Yes' || echo 'No')"
    echo "  OpenVPN:     $([ "$INSTALL_OPENVPN" = true ] && echo 'Yes' || echo 'No')"
    echo "  strongSwan:  $([ "$INSTALL_STRONGSWAN" = true ] && echo 'Yes' || echo 'No')"
    echo "  CrowdSec:    $([ "$INSTALL_CROWDSEC" = true ] && echo 'Yes' || echo 'No')"
    echo "  Suricata:    $([ "$INSTALL_SURICATA" = true ] && echo 'Yes' || echo 'No')"
    echo ""

    if ! prompt_yes_no "Proceed with installation?" "y"; then
        log_info "Installation cancelled"
        exit 0
    fi
}

# ============================================================================
# Step 2: Install System Dependencies
# ============================================================================

install_dependencies() {
    log_step "Installing System Dependencies"

    export DEBIAN_FRONTEND=noninteractive

    $PKG_UPDATE

    if [ "$OS_FAMILY" = "debian" ]; then
        $PKG_INSTALL \
            curl wget ca-certificates gnupg lsb-release \
            iproute2 iptables ipset conntrack \
            iputils-ping dnsutils net-tools \
            openssl sudo bash jq tar gzip \
            logrotate procps psmisc util-linux \
            dnsmasq nginx \
            postgresql postgresql-contrib \
            certbot python3-certbot-dns-cloudflare \
            coreutils hostname kmod

    elif [ "$OS_FAMILY" = "rhel" ]; then
        $PKG_INSTALL epel-release 2>/dev/null || true
        $PKG_INSTALL \
            curl wget ca-certificates gnupg \
            iproute iptables ipset conntrack-tools \
            iputils bind-utils net-tools \
            openssl sudo bash jq tar gzip \
            logrotate procps-ng psmisc util-linux \
            dnsmasq nginx \
            postgresql-server postgresql-contrib \
            certbot python3-certbot-dns-cloudflare \
            coreutils hostname kmod
    fi

    log_ok "Base dependencies installed"

    # VPN packages
    if [ "$INSTALL_WIREGUARD" = true ]; then
        log_info "Installing WireGuard..."
        $PKG_INSTALL wireguard wireguard-tools 2>/dev/null || $PKG_INSTALL wireguard-tools
        log_ok "WireGuard installed"
    fi

    if [ "$INSTALL_OPENVPN" = true ]; then
        log_info "Installing OpenVPN..."
        $PKG_INSTALL openvpn easy-rsa 2>/dev/null || $PKG_INSTALL openvpn
        log_ok "OpenVPN installed"
    fi

    if [ "$INSTALL_STRONGSWAN" = true ]; then
        log_info "Installing strongSwan..."
        if [ "$OS_FAMILY" = "debian" ]; then
            $PKG_INSTALL strongswan strongswan-swanctl libcharon-extra-plugins
        else
            $PKG_INSTALL strongswan
        fi
        log_ok "strongSwan installed"
    fi

    # Security tools
    if [ "$INSTALL_CROWDSEC" = true ]; then
        log_info "Installing CrowdSec..."
        if [ "$OS_FAMILY" = "debian" ]; then
            curl -s https://install.crowdsec.net | bash
            $PKG_INSTALL crowdsec crowdsec-firewall-bouncer-iptables 2>/dev/null || log_warn "CrowdSec install failed - can be installed later from the dashboard"
        else
            curl -s https://install.crowdsec.net | bash
            $PKG_INSTALL crowdsec crowdsec-firewall-bouncer-iptables 2>/dev/null || log_warn "CrowdSec install failed"
        fi
        log_ok "CrowdSec installed"
    fi

    if [ "$INSTALL_SURICATA" = true ]; then
        log_info "Installing Suricata..."
        $PKG_INSTALL suricata 2>/dev/null || log_warn "Suricata install failed - can be installed later from the dashboard"
        log_ok "Suricata installed"
    fi
}

# ============================================================================
# Step 3: Create User and Directories
# ============================================================================

setup_user_and_dirs() {
    log_step "Creating Privycs User and Directories"

    # Create user
    if ! id "$PRIVYCS_USER" &>/dev/null; then
        useradd -m -s /bin/bash -d "/home/$PRIVYCS_USER" "$PRIVYCS_USER"
        log_ok "User '$PRIVYCS_USER' created"
    else
        log_info "User '$PRIVYCS_USER' already exists"
    fi

    # Add to sudo group
    if [ "$OS_FAMILY" = "debian" ]; then
        usermod -aG sudo "$PRIVYCS_USER"
    else
        usermod -aG wheel "$PRIVYCS_USER"
    fi

    # Passwordless sudo for VPN commands
    cat > /etc/sudoers.d/privycs << 'SUDOERS'
privycs ALL=(ALL) NOPASSWD: /usr/bin/wg, /usr/bin/wg-quick, /usr/sbin/wg, /usr/sbin/wg-quick
privycs ALL=(ALL) NOPASSWD: /usr/bin/ip, /usr/sbin/ip
privycs ALL=(ALL) NOPASSWD: /usr/sbin/iptables, /usr/sbin/ip6tables, /usr/sbin/ipset
privycs ALL=(ALL) NOPASSWD: /usr/bin/conntrack, /usr/sbin/conntrack
privycs ALL=(ALL) NOPASSWD: /usr/bin/systemctl, /usr/sbin/sysctl
privycs ALL=(ALL) NOPASSWD: /usr/bin/tee, /usr/bin/mkdir, /usr/bin/mv, /usr/bin/cp, /usr/bin/chmod, /usr/bin/chown, /usr/bin/rm
privycs ALL=(ALL) NOPASSWD: /usr/bin/ping, /usr/bin/bash
privycs ALL=(ALL) NOPASSWD: /usr/sbin/swanctl, /usr/sbin/ipsec
privycs ALL=(ALL) NOPASSWD: /usr/sbin/openvpn
privycs ALL=(ALL) NOPASSWD: /usr/bin/cscli, /usr/bin/suricata, /usr/bin/suricata-update
privycs ALL=(ALL) NOPASSWD: /usr/bin/tail, /usr/bin/cat, /usr/bin/head
SUDOERS
    chmod 0440 /etc/sudoers.d/privycs

    # Create directories
    mkdir -p "$PRIVYCS_HOME"/{bin,config,logs}
    mkdir -p "$PRIVYCS_CONFIG"/{signing-cert,connect}
    mkdir -p "$PRIVYCS_LOG"
    mkdir -p "$PRIVYCS_DATA"/{agent-state,cache}
    mkdir -p "$FRONTEND_DIR"
    mkdir -p "$WEB_DIR"/downloads
    mkdir -p /etc/wireguard
    mkdir -p /etc/coredns/zones
    mkdir -p /etc/dnsmasq.d

    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_HOME"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_CONFIG"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_LOG"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_DATA"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$WEB_DIR"

    log_ok "Directories created"
}

# ============================================================================
# Step 4: Setup PostgreSQL
# ============================================================================

setup_database() {
    log_step "Setting Up PostgreSQL Database"

    # Initialize DB if RHEL
    if [ "$OS_FAMILY" = "rhel" ]; then
        postgresql-setup --initdb 2>/dev/null || true
    fi

    systemctl enable postgresql
    systemctl start postgresql

    # Create database and user
    sudo -u postgres psql -tc "SELECT 1 FROM pg_roles WHERE rolname='$PRIVYCS_USER'" | grep -q 1 || \
        sudo -u postgres psql -c "CREATE USER $PRIVYCS_USER WITH PASSWORD '$DB_PASSWORD' CREATEDB;"
    sudo -u postgres psql -tc "SELECT 1 FROM pg_database WHERE datname='privycs'" | grep -q 1 || \
        sudo -u postgres psql -c "CREATE DATABASE privycs OWNER $PRIVYCS_USER;"

    # Install pg_cron extension (needed for scheduled aggregation/cleanup jobs)
    if [ "$OS_FAMILY" = "debian" ]; then
        PG_VERSION=$(pg_config --version 2>/dev/null | grep -oP '\d+' | head -1)
        $PKG_INSTALL "postgresql-${PG_VERSION}-cron" 2>/dev/null || log_warn "pg_cron package not available"
    fi
    # Add pg_cron to shared_preload_libraries
    PG_CONF=$(sudo -u postgres psql -t -c "SHOW config_file;" 2>/dev/null | tr -d ' ')
    if [ -n "$PG_CONF" ] && [ -f "$PG_CONF" ]; then
        if ! grep -q "pg_cron" "$PG_CONF" 2>/dev/null; then
            echo "shared_preload_libraries = 'pg_cron'" >> "$PG_CONF"
            echo "cron.database_name = 'privycs'" >> "$PG_CONF"
            systemctl restart postgresql
            sleep 2
        fi
    fi
    sudo -u postgres psql -d privycs -c "CREATE EXTENSION IF NOT EXISTS pg_cron;" 2>/dev/null || \
        log_warn "pg_cron extension not available - scheduled cleanup will use application-level jobs"

    # Enable SSL
    sudo -u postgres psql -c "ALTER SYSTEM SET ssl = 'on';" 2>/dev/null || true
    systemctl restart postgresql

    log_ok "PostgreSQL configured (user: $PRIVYCS_USER, db: privycs)"
}

# ============================================================================
# Step 5: Download Privycs Binaries
# ============================================================================

download_binaries() {
    log_step "Downloading Privycs Binaries"

    cd "$PRIVYCS_HOME/bin"

    # Gateway
    log_info "Downloading gateway..."
    curl -fsSL $CURL_AUTH -o gateway "$DOWNLOAD_BASE/privycs-gateway-linux-$ARCH_GO"
    chmod +x gateway
    log_ok "Gateway downloaded"

    # Agent
    log_info "Downloading agent..."
    curl -fsSL $CURL_AUTH -o agent "$DOWNLOAD_BASE/privycs-agent-linux-$ARCH_GO"
    chmod +x agent
    log_ok "Agent downloaded"

    # Frontend
    log_info "Downloading frontend..."
    curl -fsSL $CURL_AUTH -o /tmp/frontend-latest.tar.gz "$DOWNLOAD_BASE/frontend-latest.tar.gz" 2>/dev/null || \
        curl -fsSL $CURL_AUTH -o /tmp/frontend-latest.tar.gz "$(curl -sL $CURL_AUTH "$DOWNLOAD_BASE/" 2>/dev/null | grep -o 'frontend-[0-9.]*\.tar\.gz' | head -1 | sed "s|^|$DOWNLOAD_BASE/|")" 2>/dev/null || \
        log_warn "Frontend archive not found - deploy manually with deploy-frontend.sh"

    if [ -f /tmp/frontend-latest.tar.gz ]; then
        rm -rf "$FRONTEND_DIR"/*
        tar xzf /tmp/frontend-latest.tar.gz -C "$FRONTEND_DIR"
        chown -R www-data:www-data "$FRONTEND_DIR" 2>/dev/null || chown -R nginx:nginx "$FRONTEND_DIR"
        rm /tmp/frontend-latest.tar.gz
        log_ok "Frontend deployed"
    fi

    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_HOME/bin"
}

# ============================================================================
# Step 6: Create Configuration
# ============================================================================

create_config() {
    log_step "Creating Configuration Files"

    DATABASE_URL="postgres://$PRIVYCS_USER:$DB_PASSWORD@localhost:5432/privycs?sslmode=require"

    # Main config
    cat > "$PRIVYCS_HOME/config/privycs.json" << CONF
{
    "agent": {
        "api_port": 8080,
        "gateway_url": "wss://$PRIVYCS_FQDN/ws/agent",
        "location": "$(hostname)",
        "metrics_collection_interval": "5s",
        "server_id": "agent-$(hostname | tr '.' '-')",
        "vpn_monitor_interval": "5s"
    },
    "database": {
        "connection_timeout": "30s",
        "host": "localhost",
        "max_connections": 25,
        "name": "privycs",
        "password": "$DB_PASSWORD",
        "port": 5432,
        "ssl_mode": "require",
        "username": "$PRIVYCS_USER"
    },
    "environment": "production",
    "frontend": {
        "api_base_url": "https://$PRIVYCS_FQDN",
        "host": "0.0.0.0"
    },
    "gateway": {
        "cors_origins": [
            "https://$PRIVYCS_FQDN"
        ],
        "host": "127.0.0.1",
        "port": 8090,
        "tls_enabled": false,
        "websocket_enabled": true
    },
    "security": {
        "jwt_secret": "$JWT_SECRET",
        "agent_encryption_master_key": "$MASTER_KEY"
    }
}
CONF
    chmod 0600 "$PRIVYCS_HOME/config/privycs.json"

    # Secrets environment file
    cat > "$PRIVYCS_CONFIG/secrets.env" << SECRETS
PRIVYCS_DB_PASSWORD=$DB_PASSWORD
PRIVYCS_JWT_SECRET=$JWT_SECRET
PRIVYCS_MASTER_KEY=$MASTER_KEY
SECRETS
    chmod 0600 "$PRIVYCS_CONFIG/secrets.env"

    # Frontend runtime config
    cat > "$FRONTEND_DIR/config/runtime-config.js" << RTCFG
window.__PRIVYCS_CONFIG__ = {
    API_BASE_URL: 'https://$PRIVYCS_FQDN',
    WS_BASE_URL: 'wss://$PRIVYCS_FQDN',
    APP_NAME: 'Privycs',
    APP_VERSION: 'latest'
};
RTCFG

    # Symlink config for gateway
    ln -sf "$PRIVYCS_HOME/config" "$PRIVYCS_HOME/bin/config" 2>/dev/null || \
        cp -r "$PRIVYCS_HOME/config" "$PRIVYCS_HOME/bin/config"

    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_HOME/config"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_CONFIG"

    log_ok "Configuration created"
}

# ============================================================================
# Step 7: Setup nginx
# ============================================================================

setup_nginx() {
    log_step "Configuring nginx"

    # Disable default site
    rm -f /etc/nginx/sites-enabled/default 2>/dev/null || true

    # App server (frontend + API proxy)
    cat > /etc/nginx/sites-available/privycs.conf << 'NGINX_CONF'
server {
    listen 80;
    server_name PRIVYCS_FQDN_PLACEHOLDER;

    # Redirect to HTTPS (after SSL is configured)
    location / {
        return 301 https://$host$request_uri;
    }

    # ACME challenge for Let's Encrypt
    location /.well-known/acme-challenge/ {
        root /var/www/html;
    }
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name PRIVYCS_FQDN_PLACEHOLDER;

    # SSL (placeholder - will be updated after certbot)
    ssl_certificate /etc/ssl/certs/ssl-cert-snakeoil.pem;
    ssl_certificate_key /etc/ssl/private/ssl-cert-snakeoil.key;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;

    # Security headers
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload" always;
    add_header X-Frame-Options DENY always;
    add_header X-Content-Type-Options nosniff always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;
    add_header Content-Security-Policy "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob: https:; connect-src 'self' wss://PRIVYCS_FQDN_PLACEHOLDER; frame-ancestors 'none';" always;

    # Frontend (Vue SPA)
    root /var/www/html;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    # API proxy to gateway
    location /api/ {
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # CORS
        add_header Access-Control-Allow-Origin https://PRIVYCS_FQDN_PLACEHOLDER always;
        add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS" always;
        add_header Access-Control-Allow-Headers "Authorization, Content-Type, X-Requested-With" always;
        add_header Access-Control-Allow-Credentials true always;

        if ($request_method = 'OPTIONS') {
            add_header Access-Control-Allow-Origin https://PRIVYCS_FQDN_PLACEHOLDER;
            add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS";
            add_header Access-Control-Allow-Headers "Authorization, Content-Type, X-Requested-With";
            add_header Access-Control-Allow-Credentials true;
            add_header Access-Control-Max-Age 3600;
            add_header Content-Length 0;
            return 204;
        }
    }

    # WebSocket proxy
    location /ws/ {
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
    }

    # Health check
    location /health {
        proxy_pass http://127.0.0.1:8090;
    }

    # Metrics
    location /metrics {
        proxy_pass http://127.0.0.1:8090;
    }

    # Agent binary downloads
    location /downloads/ {
        proxy_pass http://127.0.0.1:8090;
    }

    # Gzip
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml text/markdown;
    gzip_min_length 256;
}
NGINX_CONF

    # Replace placeholder with actual FQDN
    sed -i "s/PRIVYCS_FQDN_PLACEHOLDER/$PRIVYCS_FQDN/g" /etc/nginx/sites-available/privycs.conf

    # Enable site
    ln -sf /etc/nginx/sites-available/privycs.conf /etc/nginx/sites-enabled/privycs.conf 2>/dev/null || \
        cp /etc/nginx/sites-available/privycs.conf /etc/nginx/conf.d/privycs.conf

    nginx -t && systemctl enable nginx && systemctl restart nginx
    log_ok "nginx configured for $PRIVYCS_FQDN"
}

# ============================================================================
# Step 8: Setup SSL Certificates
# ============================================================================

setup_ssl() {
    log_step "Setting Up SSL Certificates"

    if [ "$USE_CLOUDFLARE" = true ]; then
        # Cloudflare DNS challenge
        mkdir -p /etc/letsencrypt
        cat > /etc/letsencrypt/cloudflare.ini << CF_INI
dns_cloudflare_api_token = $CF_API_TOKEN
CF_INI
        chmod 0600 /etc/letsencrypt/cloudflare.ini

        log_info "Requesting SSL certificate via Cloudflare DNS challenge..."
        certbot certonly --dns-cloudflare \
            --dns-cloudflare-credentials /etc/letsencrypt/cloudflare.ini \
            -d "$PRIVYCS_FQDN" \
            -d "*.$PRIVYCS_FQDN" \
            --email "$ADMIN_EMAIL" \
            --agree-tos --non-interactive 2>&1 || {
            log_warn "Certificate request failed - using self-signed certificate"
            return
        }

        # Update nginx with real certificate
        sed -i "s|/etc/ssl/certs/ssl-cert-snakeoil.pem|/etc/letsencrypt/live/$PRIVYCS_FQDN/fullchain.pem|" /etc/nginx/sites-available/privycs.conf
        sed -i "s|/etc/ssl/private/ssl-cert-snakeoil.key|/etc/letsencrypt/live/$PRIVYCS_FQDN/privkey.pem|" /etc/nginx/sites-available/privycs.conf
        nginx -t && systemctl reload nginx

        log_ok "SSL certificate installed for $PRIVYCS_FQDN"
    else
        log_warn "Skipping SSL - using self-signed certificate. Configure manually later."
    fi
}

# ============================================================================
# Step 9: Create systemd Services
# ============================================================================

create_services() {
    log_step "Creating systemd Services"

    # Gateway service
    cat > /etc/systemd/system/privycs-gateway.service << SERVICE
[Unit]
Description=Privycs VPN Management Gateway
After=network.target postgresql.service
Wants=postgresql.service

[Service]
Type=simple
User=$PRIVYCS_USER
Group=$PRIVYCS_USER
WorkingDirectory=$PRIVYCS_HOME/bin
ExecStart=$PRIVYCS_HOME/bin/gateway
Restart=always
RestartSec=5
EnvironmentFile=$PRIVYCS_CONFIG/secrets.env
Environment=DATABASE_URL=postgres://$PRIVYCS_USER:$DB_PASSWORD@localhost:5432/privycs?sslmode=require
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
SERVICE

    # Agent service
    cat > /etc/systemd/system/privycs-agent.service << SERVICE
[Unit]
Description=Privycs VPN Management Agent
After=network.target privycs-gateway.service
Wants=privycs-gateway.service

[Service]
Type=simple
User=$PRIVYCS_USER
Group=$PRIVYCS_USER
WorkingDirectory=$PRIVYCS_HOME/bin
ExecStart=$PRIVYCS_HOME/bin/agent
Restart=always
RestartSec=5
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
SERVICE

    # dnsmasq FD limit override
    mkdir -p /etc/systemd/system/dnsmasq.service.d
    cat > /etc/systemd/system/dnsmasq.service.d/fd-limit.conf << FD
[Service]
LimitNOFILE=65535
FD

    systemctl daemon-reload
    systemctl enable privycs-gateway privycs-agent
    log_ok "systemd services created"
}

# ============================================================================
# Step 10: Configure Kernel Parameters
# ============================================================================

configure_kernel() {
    log_step "Configuring Kernel Parameters"

    cat > /etc/sysctl.d/99-privycs.conf << SYSCTL
# Privycs VPN - IP forwarding
net.ipv4.ip_forward = 1
net.ipv6.conf.all.forwarding = 1

# Connection tracking for traffic flow logging
net.netfilter.nf_conntrack_acct = 1

# Loose reverse path filter (needed for VPN routing)
net.ipv4.conf.all.rp_filter = 2
net.ipv4.conf.default.rp_filter = 2
SYSCTL

    sysctl -p /etc/sysctl.d/99-privycs.conf 2>/dev/null || true
    log_ok "Kernel parameters configured"
}

# ============================================================================
# Step 11: Run Database Migrations
# ============================================================================

run_migrations() {
    log_step "Running Database Migrations"

    # Download and apply the COMPLETE database schema.
    # This is a pg_dump --schema-only export from the production database,
    # containing all 230+ tables, indexes, functions, and constraints.
    # Using the full schema dump instead of individual migrations ensures
    # no tables are missing (54 tables are created by gateway Go code and
    # not covered by SQL migration files).

    log_info "Downloading database schema..."

    if curl -fsSL $CURL_AUTH -o /tmp/privycs-schema.sql "$DOWNLOAD_BASE/schema.sql" 2>/dev/null; then
        TABLE_COUNT=$(grep -c "CREATE TABLE" /tmp/privycs-schema.sql)
        log_info "Applying complete schema ($TABLE_COUNT tables)..."

        # Apply schema as privycs user (tables will be owned by privycs)
        PGPASSWORD="$DB_PASSWORD" psql -U "$PRIVYCS_USER" -h localhost -d privycs \
            -f /tmp/privycs-schema.sql > /dev/null 2>&1 || {
            # Fallback: apply as postgres and grant ownership
            sudo -u postgres psql -d privycs -f /tmp/privycs-schema.sql > /dev/null 2>&1
            sudo -u postgres psql -d privycs -c "
                DO \$\$ DECLARE r RECORD;
                BEGIN
                    FOR r IN SELECT tablename FROM pg_tables WHERE schemaname = 'public' LOOP
                        EXECUTE 'ALTER TABLE public.' || r.tablename || ' OWNER TO $PRIVYCS_USER';
                    END LOOP;
                END \$\$;" 2>/dev/null || true
        }

        rm -f /tmp/privycs-schema.sql
        log_ok "Database schema applied"
    else
        log_warn "Schema download failed. Trying individual migrations..."

        # Fallback: download and apply migration files
        if curl -fsSL $CURL_AUTH -o /tmp/migrations.tar.gz "$DOWNLOAD_BASE/migrations-latest.tar.gz" 2>/dev/null; then
            mkdir -p /tmp/privycs-mig
            tar xzf /tmp/migrations.tar.gz -C /tmp/privycs-mig
            for sql_file in $(ls /tmp/privycs-mig/migrations/*.sql /tmp/privycs-mig/migrations/sql/*.sql 2>/dev/null | sort); do
                sudo -u postgres psql -d privycs -f "$sql_file" > /dev/null 2>&1 || true
            done
            rm -rf /tmp/privycs-mig /tmp/migrations.tar.gz
            log_ok "Migration files applied"
        else
            log_err "Cannot download schema or migrations. Database will be incomplete."
            log_err "Manually apply: psql -U privycs -d privycs -f schema.sql"
        fi
    fi

    # Run gateway briefly to create auth tables (11 tables created by Go code)
    log_info "Running gateway initialization (auth tables, indexes)..."
    cd "$PRIVYCS_HOME/bin"
    sudo -u "$PRIVYCS_USER" bash -c "
        export PRIVYCS_MASTER_KEY='$MASTER_KEY'
        export PRIVYCS_JWT_SECRET='$JWT_SECRET'
        timeout 20 $PRIVYCS_HOME/bin/gateway 2>&1 || true
    " 2>&1 | grep -iE "migration|table|success|ready" | head -5 || true

    # Apply seed data (threat taxonomy, default configs)
    if curl -fsSL $CURL_AUTH -o /tmp/seed_data.sql "$DOWNLOAD_BASE/seed_data.sql" 2>/dev/null; then
        PGPASSWORD="$DB_PASSWORD" psql -U "$PRIVYCS_USER" -h localhost -d privycs \
            -f /tmp/seed_data.sql > /dev/null 2>&1 || \
            sudo -u postgres psql -d privycs -f /tmp/seed_data.sql > /dev/null 2>&1 || true
        rm -f /tmp/seed_data.sql
        log_info "Seed data applied"
    fi

    # Verify critical tables exist
    CRITICAL_TABLES="users wireguard_interfaces wireguard_peers agent_configurations system_metrics_timeseries"
    MISSING=0
    for tbl in $CRITICAL_TABLES; do
        if ! PGPASSWORD="$DB_PASSWORD" psql -U "$PRIVYCS_USER" -h localhost -d privycs -t \
            -c "SELECT 1 FROM pg_tables WHERE tablename='$tbl'" 2>/dev/null | grep -q 1; then
            log_warn "Critical table missing: $tbl"
            MISSING=$((MISSING + 1))
        fi
    done

    if [ $MISSING -eq 0 ]; then
        TOTAL=$(PGPASSWORD="$DB_PASSWORD" psql -U "$PRIVYCS_USER" -h localhost -d privycs -t \
            -c "SELECT COUNT(*) FROM pg_tables WHERE schemaname='public'" 2>/dev/null | tr -d ' ')
        log_ok "Database fully initialized ($TOTAL tables)"
    else
        log_warn "Database incomplete ($MISSING critical tables missing). Check logs."
    fi
}

# ============================================================================
# Step 12: Create Admin User
# ============================================================================

create_admin_user() {
    log_step "Creating Admin User"

    # Hash password with bcrypt (using the gateway's auth service)
    ADMIN_HASH=$(python3 -c "
import hashlib, os, base64
try:
    import bcrypt
    h = bcrypt.hashpw('$ADMIN_PASSWORD'.encode(), bcrypt.gensalt(12))
    print(h.decode())
except ImportError:
    # Fallback: create user via API after gateway starts
    print('API')
" 2>/dev/null || echo "API")

    if [ "$ADMIN_HASH" != "API" ]; then
        sudo -u postgres psql -d privycs -c "
            INSERT INTO users (id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at)
            VALUES ('admin', '$ADMIN_EMAIL', '$ADMIN_HASH', 'Admin', 'User', 'admin', true, NOW(), NOW())
            ON CONFLICT (email) DO NOTHING;
        " 2>/dev/null || log_warn "Admin user creation via DB failed - create via API"
        log_ok "Admin user created: $ADMIN_EMAIL"
    else
        log_info "Admin user will be created via API after gateway starts"
        # Install bcrypt for next time
        pip3 install bcrypt 2>/dev/null || true
    fi
}

# ============================================================================
# Step 13: Start Services
# ============================================================================

start_services() {
    log_step "Starting Privycs Services"

    systemctl start dnsmasq 2>/dev/null || true
    systemctl start privycs-gateway
    sleep 5
    systemctl start privycs-agent
    sleep 3

    # Create admin user via API if DB insert didn't work
    if [ "$ADMIN_HASH" = "API" ]; then
        curl -s -X POST "http://127.0.0.1:8090/api/v1/auth/register" \
            -H "Content-Type: application/json" \
            -d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\",\"first_name\":\"Admin\",\"last_name\":\"User\"}" 2>/dev/null || true

        # Activate user and set admin role
        sudo -u postgres psql -d privycs -c "
            UPDATE users SET is_active = true, role = 'admin' WHERE email = '$ADMIN_EMAIL';
        " 2>/dev/null || true
    fi

    # Verify
    if systemctl is-active --quiet privycs-gateway; then
        log_ok "Gateway is running"
    else
        log_err "Gateway failed to start - check: journalctl -u privycs-gateway"
    fi

    if systemctl is-active --quiet privycs-agent; then
        log_ok "Agent is running"
    else
        log_warn "Agent not running yet - may need gateway to be fully initialized first"
    fi
}

# ============================================================================
# Step 14: Print Summary
# ============================================================================

print_summary() {
    echo ""
    echo -e "${GREEN}============================================================================${NC}"
    echo -e "${GREEN} Privycs Installation Complete${NC}"
    echo -e "${GREEN}============================================================================${NC}"
    echo ""
    echo -e "  ${CYAN}Dashboard:${NC}     https://$PRIVYCS_FQDN/"
    echo -e "  ${CYAN}Admin Email:${NC}   $ADMIN_EMAIL"
    echo -e "  ${CYAN}Admin Password:${NC} $ADMIN_PASSWORD"
    echo ""
    echo -e "  ${CYAN}Database:${NC}"
    echo -e "    Host:      localhost:5432"
    echo -e "    Database:  privycs"
    echo -e "    User:      $PRIVYCS_USER"
    echo -e "    Password:  $DB_PASSWORD"
    echo ""
    echo -e "  ${CYAN}Secrets File:${NC}  $PRIVYCS_CONFIG/secrets.env"
    echo -e "  ${CYAN}Config File:${NC}   $PRIVYCS_HOME/config/privycs.json"
    echo -e "  ${CYAN}Logs:${NC}          $PRIVYCS_LOG/"
    echo ""
    echo -e "  ${CYAN}Services:${NC}"
    echo -e "    Gateway:   systemctl status privycs-gateway"
    echo -e "    Agent:     systemctl status privycs-agent"
    echo ""
    echo -e "  ${CYAN}Installed Components:${NC}"
    [ "$INSTALL_WIREGUARD" = true ] && echo "    - WireGuard"
    [ "$INSTALL_OPENVPN" = true ] && echo "    - OpenVPN"
    [ "$INSTALL_STRONGSWAN" = true ] && echo "    - strongSwan (IPSec/IKEv2)"
    [ "$INSTALL_CROWDSEC" = true ] && echo "    - CrowdSec"
    [ "$INSTALL_SURICATA" = true ] && echo "    - Suricata IDS/IPS"
    echo ""
    if [ "$USE_CLOUDFLARE" = true ]; then
        echo -e "  ${CYAN}SSL:${NC}           Let's Encrypt via Cloudflare DNS (auto-renewal)"
    else
        echo -e "  ${CYAN}SSL:${NC}           Self-signed (configure Let's Encrypt manually)"
    fi
    echo ""
    echo -e "${YELLOW}  IMPORTANT: Save your admin credentials above!${NC}"
    echo -e "${YELLOW}  Change your admin password after first login.${NC}"
    echo ""
    echo -e "${GREEN}============================================================================${NC}"
}

# ============================================================================
# Main
# ============================================================================

main() {
    check_root
    detect_os
    collect_input
    install_dependencies
    setup_user_and_dirs
    setup_database
    download_binaries
    create_config
    setup_nginx
    setup_ssl
    create_services
    configure_kernel
    run_migrations
    create_admin_user
    start_services
    print_summary
}

main "$@"
