# Privycs 2.0 Installation Guide

**Version:** 1.0.0
**Date:** October 23, 2025
**Status:** Production Installation Documentation
**Compliance:** Enterprise Deployment Standards

---

## Executive Summary

Privycs 2.0 is an enterprise VPN management platform combining WireGuard, Suricata IDS, CrowdSec threat intelligence, and advanced routing capabilities. This guide provides comprehensive installation procedures for production deployments.

**Installation Methods:**
1. Package Installation (Recommended) - .deb, .rpm, snap packages
2. Docker Deployment - Containerized services
3. Source Installation - Manual compilation and setup

**Related Documentation:**
- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [Configuration Management](CONFIGURATION_MANAGEMENT.md) - Post-installation setup
- [Database Schema](DATABASE_SCHEMA.md) - Database initialization

---

## System Requirements

### Minimum Requirements

```yaml
Operating System:
  - Ubuntu 20.04 LTS, 22.04 LTS, 24.04 LTS
  - Debian 11 (Bullseye), 12 (Bookworm)
  - RHEL 8, 9
  - CentOS Stream 8, 9
  - Rocky Linux 8, 9
  - AlmaLinux 8, 9
  - Fedora 35, 36, 37, 38, 39

Architecture:
  - x86_64 (amd64)
  - aarch64 (ARM64)

Hardware:
  - CPU: 2 cores minimum (4+ recommended)
  - RAM: 2GB minimum (4GB+ recommended)
  - Storage: 10GB minimum (50GB+ recommended)
  - Network: Static IP address (recommended)

Network Ports:
  - 8080: Gateway HTTP API
  - 8443: Gateway HTTPS (optional)
  - 51820: WireGuard VPN (default, configurable)
  - 5432: PostgreSQL (internal)
```

### Recommended Requirements

```yaml
Production Deployment:
  CPU: 8+ cores
  RAM: 16GB+
  Storage: 100GB+ SSD
  Network: 1 Gbps+ dedicated interface

High-Availability:
  Load Balancer: HAProxy or nginx
  Database: PostgreSQL cluster with replication
  Storage: NFS or shared storage for configuration
```

### Required Software

**Dependencies (Automatically Installed):**
- WireGuard kernel module and tools
- PostgreSQL 16+
- iptables and ip6tables
- systemd init system
- CoreDNS (optional, for DNS services)
- Suricata IDS (optional, for threat detection)
- CrowdSec (optional, for threat intelligence)

**File Locations:**
- Installation scripts: `scripts/prepare_system.sh`
- Package specifications: `packaging/`

---

## Quick Start Installation

### 1. System Preparation

**Download and run system preparation script:**
```bash
# Download preparation script
wget https://releases.privycs.com/scripts/prepare_system.sh

# Review script contents (recommended)
less prepare_system.sh

# Execute with sudo
sudo bash prepare_system.sh
```

**What prepare_system.sh does:**
- Detects Linux distribution and version
- Installs WireGuard kernel module and tools
- Configures iptables/ip6tables with persistence
- Installs PostgreSQL database server
- Enables IP forwarding (sysctl configuration)
- Creates privycs system user and directories
- Sets correct file permissions
- Validates installation success

**Script Output:**
```
[INFO] Distribution detected: Ubuntu 24.04 LTS
[INFO] Installing WireGuard...
[INFO] Installing PostgreSQL 16...
[INFO] Configuring IP forwarding...
[INFO] Creating privycs user...
[INFO] System preparation completed successfully
```

### 2. Package Installation

#### Debian/Ubuntu

```bash
# Download package
wget https://releases.privycs.com/packages/privycs_2.0.0_amd64.deb

# Install package and dependencies
sudo dpkg -i privycs_2.0.0_amd64.deb
sudo apt-get install -f

# Verify installation
dpkg -l | grep privycs
```

#### RHEL/CentOS/Rocky/Alma

```bash
# Download package
wget https://releases.privycs.com/packages/privycs-2.0.0-1.x86_64.rpm

# Install package
sudo rpm -i privycs-2.0.0-1.x86_64.rpm

# Or with yum/dnf (handles dependencies)
sudo yum localinstall privycs-2.0.0-1.x86_64.rpm
# or
sudo dnf localinstall privycs-2.0.0-1.x86_64.rpm

# Verify installation
rpm -qa | grep privycs
```

#### Universal Snap Package

```bash
# Install from Snap Store (when published)
sudo snap install privycs

# Or install local package
wget https://releases.privycs.com/packages/privycs_2.0.0_amd64.snap
sudo snap install privycs_2.0.0_amd64.snap --dangerous

# Verify installation
snap list | grep privycs
```

### 3. Initial Configuration

**Interactive setup wizard:**
```bash
# Run setup with interactive prompts
sudo privycs setup --interactive
```

**Wizard Steps:**
1. Database configuration (host, port, credentials)
2. Admin account creation (email, password)
3. Domain configuration (FQDN or IP address)
4. SSL certificate setup (generate, import, or Let's Encrypt)
5. Network interface selection
6. VPN protocol enablement (WireGuard, OpenVPN, IKEv2)
7. DNS configuration (internal DNS, upstream servers)
8. Firewall rules initialization

**Non-Interactive setup:**
```bash
# Quick setup with command-line parameters
sudo privycs setup \
  --admin-email admin@example.com \
  --admin-password 'SecurePassword123!' \
  --domain vpn.example.com \
  --db-host localhost \
  --db-port 5432 \
  --db-name privycs \
  --generate-certs \
  --enable-wireguard \
  --enable-suricata \
  --enable-crowdsec
```

### 4. Service Management

**Start all services:**
```bash
# Start Privycs services
sudo systemctl start privycs.target

# Check status
sudo systemctl status privycs.target

# Enable automatic startup
sudo systemctl enable privycs.target
```

**Individual service control:**
```bash
# Gateway service
sudo systemctl status privycs-gateway
sudo systemctl restart privycs-gateway

# Agent service (if co-located)
sudo systemctl status privycs-agent
sudo systemctl restart privycs-agent

# Database service
sudo systemctl status postgresql
```

### 5. Access Web Interface

**Default Access:**
```
URL: https://localhost:8443
Username: admin@example.com (as configured)
Password: [configured during setup]
```

**First Login:**
1. Navigate to https://your-server:8443
2. Accept self-signed certificate (if generated)
3. Login with admin credentials
4. Complete initial configuration wizard
5. Add first VPN interface
6. Configure agents

**File Locations:**
- Web interface: `/usr/share/privycs/web/`
- Configuration: `/etc/privycs/config.yaml`
- Logs: `/var/log/privycs/`

---

## Detailed Installation Steps

### Step 1: Pre-Installation Checks

**Verify system compatibility:**
```bash
# Check OS version
lsb_release -a
# or
cat /etc/os-release

# Check architecture
uname -m

# Check available disk space
df -h

# Check available memory
free -h

# Check kernel version (for WireGuard compatibility)
uname -r
```

**Network configuration check:**
```bash
# List network interfaces
ip addr show

# Check default gateway
ip route show

# Test internet connectivity
ping -c 4 1.1.1.1

# Check DNS resolution
nslookup github.com
```

### Step 2: System Preparation Script

**Detailed script execution:**
```bash
# Download script
wget https://releases.privycs.com/scripts/prepare_system.sh

# Make executable
chmod +x prepare_system.sh

# Run with logging
sudo bash prepare_system.sh 2>&1 | tee /var/log/privycs-setup.log
```

**Script Components:**

**WireGuard Installation:**
```bash
# Ubuntu/Debian
apt-get update
apt-get install -y wireguard wireguard-tools

# RHEL/CentOS
dnf install -y wireguard-tools

# Load kernel module
modprobe wireguard
echo 'wireguard' >> /etc/modules-load.d/wireguard.conf
```

**PostgreSQL Installation:**
```bash
# Ubuntu/Debian
apt-get install -y postgresql-16 postgresql-contrib

# RHEL/CentOS
dnf install -y postgresql16-server postgresql16-contrib

# Initialize database cluster
postgresql-setup --initdb

# Start and enable service
systemctl enable postgresql
systemctl start postgresql
```

**IP Forwarding Configuration:**
```bash
# Enable IPv4 forwarding
sysctl -w net.ipv4.ip_forward=1
echo 'net.ipv4.ip_forward=1' >> /etc/sysctl.conf

# Enable IPv6 forwarding
sysctl -w net.ipv6.conf.all.forwarding=1
echo 'net.ipv6.conf.all.forwarding=1' >> /etc/sysctl.conf

# Apply changes
sysctl -p
```

**iptables Persistence:**
```bash
# Ubuntu/Debian
apt-get install -y iptables-persistent

# RHEL/CentOS
dnf install -y iptables-services
systemctl enable iptables
systemctl enable ip6tables
```

**User and Directory Creation:**
```bash
# Create privycs system user
useradd --system --shell /bin/false privycs

# Create directories
mkdir -p /etc/privycs
mkdir -p /var/lib/privycs
mkdir -p /var/log/privycs
mkdir -p /usr/share/privycs

# Set ownership
chown -R privycs:privycs /etc/privycs
chown -R privycs:privycs /var/lib/privycs
chown -R privycs:privycs /var/log/privycs

# Set permissions
chmod 750 /etc/privycs
chmod 750 /var/lib/privycs
chmod 755 /var/log/privycs
```

### Step 3: Package Installation Details

**Package Contents:**

**Installed Binaries:**
```
/usr/bin/privycs                    # CLI management tool
/usr/sbin/privycs-gateway           # Gateway service
/usr/sbin/privycs-agent             # Agent service
```

**Configuration Files:**
```
/etc/privycs/config.yaml            # Main configuration
/etc/privycs/gateway.yaml           # Gateway-specific config
/etc/privycs/agent.yaml             # Agent-specific config
/etc/privycs/database.yaml          # Database connection
```

**Web Interface:**
```
/usr/share/privycs/web/             # Vue.js frontend assets
/usr/share/privycs/sql/             # Database migrations
/usr/share/privycs/templates/       # Configuration templates
```

**Systemd Services:**
```
/etc/systemd/system/privycs.target
/etc/systemd/system/privycs-gateway.service
/etc/systemd/system/privycs-agent.service
```

**Log Files:**
```
/var/log/privycs/gateway.log        # Gateway service logs
/var/log/privycs/agent.log          # Agent service logs
/var/log/privycs/audit.log          # Security audit log
```

### Step 4: Database Initialization

**PostgreSQL Configuration:**
```bash
# Switch to postgres user
sudo -u postgres psql

# Create database and user
CREATE DATABASE privycs;
CREATE USER privycs WITH ENCRYPTED PASSWORD 'generated_password';
GRANT ALL PRIVILEGES ON DATABASE privycs TO privycs;

# Enable required extensions
\c privycs
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "timescaledb";

\q
```

**Run Migrations:**
```bash
# Automatic migration during setup
sudo privycs migrate --up

# Or manual migration
sudo -u privycs /usr/sbin/privycs-gateway migrate \
  --config /etc/privycs/gateway.yaml
```

**Verify Database:**
```bash
# Check tables
sudo -u postgres psql privycs -c "\dt"

# Check migrations
sudo -u postgres psql privycs -c "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 5;"
```

**File Locations:**
- Migrations: `/usr/share/privycs/sql/migrations/`
- Database: Data directory varies by OS

### Step 5: Configuration Files

**Main Configuration (/etc/privycs/config.yaml):**
```yaml
# Privycs 2.0 Main Configuration
version: 2.0.0

server:
  domain: "vpn.example.com"
  bind_address: "0.0.0.0"
  http_port: 8080
  https_port: 8443
  tls_enabled: true
  cert_file: "/etc/privycs/ssl/cert.pem"
  key_file: "/etc/privycs/ssl/key.pem"

database:
  host: "localhost"
  port: 5432
  database: "privycs"
  user: "privycs"
  password: "${DB_PASSWORD}"  # From environment variable
  ssl_mode: "require"
  max_connections: 100
  connection_timeout: 30

authentication:
  jwt_secret: "${JWT_SECRET}"  # Generated during setup
  token_expiry: "24h"
  refresh_expiry: "7d"
  mfa_enabled: true
  password_policy:
    min_length: 12
    require_uppercase: true
    require_lowercase: true
    require_numbers: true
    require_special: true

protocols:
  wireguard:
    enabled: true
    default_port: 51820
    config_path: "/etc/wireguard"
    ip_pool: "10.8.0.0/16"

  openvpn:
    enabled: false
    default_port: 1194
    config_path: "/etc/openvpn"

  ikev2:
    enabled: false
    default_port: 500

dns:
  enabled: true
  listen_port: 53
  upstream_servers:
    - "1.1.1.1"
    - "8.8.8.8"
  split_dns: true
  internal_domain: "vpn.local"

security:
  firewall_enabled: true
  fail2ban_enabled: true
  rate_limiting:
    enabled: true
    requests_per_minute: 60
  cors:
    enabled: true
    allowed_origins:
      - "https://vpn.example.com"

monitoring:
  metrics_enabled: true
  metrics_port: 9090
  prometheus_enabled: true
  health_check_interval: 30

logging:
  level: "info"  # debug, info, warn, error
  format: "json"
  output: "/var/log/privycs/privycs.log"
  max_size: "100MB"
  max_files: 10
  max_age: 30
```

**Gateway Configuration (/etc/privycs/gateway.yaml):**
```yaml
gateway:
  listen_address: "0.0.0.0:8080"
  websocket_address: "0.0.0.0:8081"
  tls_enabled: true
  cert_file: "/etc/privycs/ssl/gateway-cert.pem"
  key_file: "/etc/privycs/ssl/gateway-key.pem"

  database:
    connection_string: "postgres://privycs:${DB_PASSWORD}@localhost:5432/privycs?sslmode=require"
    max_idle_connections: 10
    max_open_connections: 100
    connection_max_lifetime: "1h"

  authentication:
    jwt_signing_key: "${JWT_SECRET}"
    oauth_providers:
      google:
        enabled: true
        client_id: "${GOOGLE_CLIENT_ID}"
        client_secret: "${GOOGLE_CLIENT_SECRET}"
        redirect_url: "https://vpn.example.com/api/v1/auth/oauth/google/callback"

      github:
        enabled: true
        client_id: "${GITHUB_CLIENT_ID}"
        client_secret: "${GITHUB_CLIENT_SECRET}"
        redirect_url: "https://vpn.example.com/api/v1/auth/oauth/github/callback"

  websocket:
    max_connections: 10000
    ping_interval: 30s
    pong_timeout: 60s
    write_timeout: 10s
    read_timeout: 60s

  routing:
    sync_on_connect: true
    sync_interval: 300
    route_discovery: true
```

**Agent Configuration (/etc/privycs/agent.yaml):**
```yaml
agent:
  id: "${AGENT_ID}"  # Generated during setup
  location: "datacenter-01"
  gateway_url: "wss://vpn.example.com:8081"
  token: "${AGENT_TOKEN}"
  skip_tls_verify: false

  reconnect_interval: 30
  heartbeat_interval: 60
  metrics_interval: 30

wireguard:
  config_path: "/etc/wireguard"
  interface_prefix: "wg"
  monitor_interval: 10

suricata:
  enabled: true
  config_path: "/etc/suricata/suricata.yaml"
  eve_log_path: "/var/log/suricata/eve.json"
  rules_path: "/var/lib/suricata/rules"
  update_rules: true
  update_interval: "24h"

crowdsec:
  enabled: true
  lapi_url: "http://localhost:8080"
  api_key: "${CROWDSEC_API_KEY}"
  bouncer_enabled: true
  decision_stream: true
  update_interval: 60

monitoring:
  collect_system_metrics: true
  collect_vpn_metrics: true
  collect_security_metrics: true
```

**File Locations:**
- Configuration: `/etc/privycs/*.yaml`
- Templates: `/usr/share/privycs/templates/`

---

## Advanced Installation Options

### Docker Deployment

**Docker Compose Configuration:**
```yaml
version: '3.8'

services:
  gateway:
    image: privycs/gateway:2.0.0
    container_name: privycs-gateway
    restart: unless-stopped
    ports:
      - "8080:8080"
      - "8443:8443"
      - "8081:8081"
    environment:
      - DB_HOST=postgres
      - DB_PASSWORD=${DB_PASSWORD}
      - JWT_SECRET=${JWT_SECRET}
    volumes:
      - /etc/privycs:/etc/privycs:ro
      - /var/log/privycs:/var/log/privycs
    depends_on:
      - postgres
    networks:
      - privycs

  agent:
    image: privycs/agent:2.0.0
    container_name: privycs-agent
    restart: unless-stopped
    privileged: true
    network_mode: host
    cap_add:
      - NET_ADMIN
      - SYS_MODULE
    environment:
      - GATEWAY_URL=wss://gateway:8081
      - AGENT_TOKEN=${AGENT_TOKEN}
    volumes:
      - /etc/privycs/agent.yaml:/etc/privycs/agent.yaml:ro
      - /etc/wireguard:/etc/wireguard
      - /var/log/privycs:/var/log/privycs
    depends_on:
      - gateway

  postgres:
    image: timescale/timescaledb:latest-pg16
    container_name: privycs-postgres
    restart: unless-stopped
    environment:
      - POSTGRES_DB=privycs
      - POSTGRES_USER=privycs
      - POSTGRES_PASSWORD=${DB_PASSWORD}
    volumes:
      - postgres-data:/var/lib/postgresql/data
      - /usr/share/privycs/sql/migrations:/docker-entrypoint-initdb.d
    networks:
      - privycs

volumes:
  postgres-data:

networks:
  privycs:
    driver: bridge
```

**Deploy with Docker Compose:**
```bash
# Set environment variables
export DB_PASSWORD=$(openssl rand -base64 32)
export JWT_SECRET=$(openssl rand -base64 64)
export AGENT_TOKEN=$(openssl rand -base64 32)

# Start services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f gateway
```

### Source Installation

**Prerequisites:**
```bash
# Install Go 1.25.1
wget https://go.dev/dl/go1.25.1.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.25.1.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Install Node.js 20.x
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt-get install -y nodejs

# Install build tools
sudo apt-get install -y build-essential git
```

**Clone and Build:**
```bash
# Clone repository
git clone https://github.com/hoep/privycs.git
cd privycs

# Build backend
cd cmd/gateway
go build -o /usr/sbin/privycs-gateway
cd ../agent
go build -o /usr/sbin/privycs-agent

# Build frontend
cd ../../frontend
npm install
npm run build
sudo cp -r dist/* /usr/share/privycs/web/

# Install systemd services
sudo cp packaging/systemd/*.service /etc/systemd/system/
sudo systemctl daemon-reload
```

**File Locations:**
- Source: `https://github.com/hoep/privycs`
- Binary output: `/usr/sbin/privycs-*`

---

## SSL/TLS Certificate Configuration

### Option 1: Self-Signed Certificates (Development)

```bash
# Generate self-signed certificate
sudo privycs setup --generate-certs

# Manual generation
openssl req -x509 -newkey rsa:4096 -sha256 -days 365 \
  -nodes -keyout /etc/privycs/ssl/key.pem \
  -out /etc/privycs/ssl/cert.pem \
  -subj "/CN=vpn.example.com" \
  -addext "subjectAltName=DNS:vpn.example.com,DNS:localhost,IP:10.0.0.1"

# Set permissions
chmod 600 /etc/privycs/ssl/key.pem
chmod 644 /etc/privycs/ssl/cert.pem
```

### Option 2: Let's Encrypt (Production)

```bash
# Install certbot
sudo apt-get install -y certbot

# Obtain certificate (standalone mode)
sudo certbot certonly --standalone \
  -d vpn.example.com \
  --agree-tos \
  --email admin@example.com

# Configure Privycs to use Let's Encrypt certs
sudo privycs config ssl \
  --cert /etc/letsencrypt/live/vpn.example.com/fullchain.pem \
  --key /etc/letsencrypt/live/vpn.example.com/privkey.pem

# Setup automatic renewal
sudo crontab -e
# Add: 0 0 * * * certbot renew --quiet && systemctl restart privycs-gateway
```

### Option 3: Existing Certificates

```bash
# Copy certificates to Privycs directory
sudo cp /path/to/certificate.pem /etc/privycs/ssl/cert.pem
sudo cp /path/to/private-key.pem /etc/privycs/ssl/key.pem

# Set ownership and permissions
sudo chown privycs:privycs /etc/privycs/ssl/*.pem
sudo chmod 600 /etc/privycs/ssl/key.pem
sudo chmod 644 /etc/privycs/ssl/cert.pem

# Update configuration
sudo privycs config ssl \
  --cert /etc/privycs/ssl/cert.pem \
  --key /etc/privycs/ssl/key.pem
```

**File Locations:**
- SSL directory: `/etc/privycs/ssl/`
- Let's Encrypt: `/etc/letsencrypt/live/`

---

## Firewall Configuration

### Basic Firewall Setup (ufw)

```bash
# Allow SSH (change port if customized)
sudo ufw allow 22/tcp

# Allow Privycs web interface
sudo ufw allow 8080/tcp
sudo ufw allow 8443/tcp

# Allow WireGuard
sudo ufw allow 51820/udp

# Allow OpenVPN (if enabled)
sudo ufw allow 1194/udp

# Allow IKEv2 (if enabled)
sudo ufw allow 500/udp
sudo ufw allow 4500/udp

# Enable firewall
sudo ufw --force enable

# Check status
sudo ufw status verbose
```

### Advanced Firewall (iptables)

```bash
# Allow established connections
iptables -A INPUT -m state --state ESTABLISHED,RELATED -j ACCEPT

# Allow loopback
iptables -A INPUT -i lo -j ACCEPT

# Allow SSH
iptables -A INPUT -p tcp --dport 22 -j ACCEPT

# Allow Privycs
iptables -A INPUT -p tcp --dport 8080 -j ACCEPT
iptables -A INPUT -p tcp --dport 8443 -j ACCEPT
iptables -A INPUT -p tcp --dport 8081 -j ACCEPT

# Allow WireGuard
iptables -A INPUT -p udp --dport 51820 -j ACCEPT

# Drop all other input
iptables -P INPUT DROP
iptables -P FORWARD DROP

# Save rules
sudo iptables-save > /etc/iptables/rules.v4
sudo ip6tables-save > /etc/iptables/rules.v6
```

### Managed Firewall (Privycs CLI)

```bash
# View current firewall status
sudo privycs firewall status

# Add custom rule
sudo privycs firewall add-rule \
  --action allow \
  --protocol tcp \
  --port 8080 \
  --source 192.168.1.0/24 \
  --comment "Allow office network to API"

# Remove rule
sudo privycs firewall remove-rule --id <rule-id>

# List all rules
sudo privycs firewall list
```

**File Locations:**
- iptables rules: `/etc/iptables/rules.v4`, `/etc/iptables/rules.v6`

---

## Post-Installation Verification

### Service Health Checks

```bash
# Check all Privycs services
sudo systemctl status privycs.target

# Individual service checks
sudo systemctl status privycs-gateway
sudo systemctl status privycs-agent
sudo systemctl status postgresql

# View service logs
sudo journalctl -u privycs-gateway -f
sudo journalctl -u privycs-agent -f
```

### Network Connectivity

```bash
# Test API endpoint
curl -k https://localhost:8443/api/v1/health

# Test WebSocket connection
wscat -c wss://localhost:8081 \
  -H "Authorization: Bearer ${AGENT_TOKEN}"

# Test database connection
sudo -u postgres psql privycs -c "SELECT version();"
```

### Configuration Validation

```bash
# Validate configuration files
sudo privycs config validate

# Check for syntax errors
sudo privycs config check

# Display current configuration
sudo privycs config show
```

### Performance Baseline

```bash
# System resource usage
sudo privycs status --detailed

# Database performance
sudo privycs database benchmark

# Network throughput
sudo privycs network test
```

**File Locations:**
- Health check logs: `/var/log/privycs/health.log`

---

## Troubleshooting

### Common Installation Issues

**1. Package Installation Fails:**
```bash
# Check for dependency issues
sudo apt-get install -f

# Clear package cache
sudo apt-get clean
sudo apt-get update

# Reinstall package
sudo dpkg -i --force-all privycs_2.0.0_amd64.deb
```

**2. Database Connection Fails:**
```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Test connection manually
sudo -u postgres psql privycs

# Reset database password
sudo -u postgres psql -c "ALTER USER privycs WITH PASSWORD 'new_password';"

# Update configuration
sudo nano /etc/privycs/database.yaml
```

**3. Service Won't Start:**
```bash
# Check service status
sudo systemctl status privycs-gateway

# View detailed logs
sudo journalctl -xe -u privycs-gateway

# Check configuration errors
sudo privycs config validate

# Reset service
sudo systemctl reset-failed privycs-gateway
sudo systemctl restart privycs-gateway
```

**4. Web Interface Not Accessible:**
```bash
# Check if service is listening
sudo netstat -tlpn | grep 8443

# Check firewall rules
sudo ufw status
sudo iptables -L -n

# Test local connection
curl -k https://localhost:8443

# Check SSL certificate
openssl s_client -connect localhost:8443
```

**5. WireGuard Module Not Loading:**
```bash
# Check kernel module
lsmod | grep wireguard

# Load module manually
sudo modprobe wireguard

# Add to autoload
echo 'wireguard' | sudo tee -a /etc/modules-load.d/wireguard.conf

# Verify installation
wg --version
```

### Log File Locations

```bash
# Gateway logs
/var/log/privycs/gateway.log
/var/log/privycs/gateway-error.log

# Agent logs
/var/log/privycs/agent.log
/var/log/privycs/agent-error.log

# Security audit log
/var/log/privycs/audit.log

# Database logs
/var/log/postgresql/postgresql-16-main.log

# System logs
journalctl -u privycs-gateway
journalctl -u privycs-agent
```

### Debug Mode

```bash
# Enable debug logging
sudo privycs config set logging.level debug

# Restart services
sudo systemctl restart privycs.target

# View debug logs
sudo tail -f /var/log/privycs/gateway.log | grep DEBUG
```

**File Locations:**
- Troubleshooting guide: `docs/TROUBLESHOOTING.md`

---

## Backup and Recovery

### Configuration Backup

```bash
# Backup configuration
sudo privycs backup config \
  --output /backup/privycs-config-$(date +%Y%m%d).tar.gz

# Manual backup
sudo tar -czf /backup/privycs-config.tar.gz \
  /etc/privycs \
  /etc/wireguard \
  /etc/systemd/system/privycs*
```

### Database Backup

```bash
# Automated backup
sudo privycs backup database \
  --output /backup/privycs-db-$(date +%Y%m%d).sql.gz

# Manual backup with pg_dump
sudo -u postgres pg_dump privycs | gzip > /backup/privycs-db.sql.gz

# Backup with point-in-time recovery
sudo -u postgres pg_basebackup -D /backup/pg_backup \
  -F tar -z -P
```

### Full System Backup

```bash
# Complete backup
sudo privycs backup full \
  --output /backup/privycs-full-$(date +%Y%m%d).tar.gz \
  --include-logs \
  --include-database
```

### Restore Procedures

```bash
# Restore configuration
sudo privycs restore config \
  --input /backup/privycs-config-20251023.tar.gz

# Restore database
sudo privycs restore database \
  --input /backup/privycs-db-20251023.sql.gz

# Manual database restore
gunzip < /backup/privycs-db.sql.gz | sudo -u postgres psql privycs
```

**File Locations:**
- Backup directory: `/var/backups/privycs/`
- Backup scripts: `scripts/backup.sh`

---

## Upgrade Procedures

### Package Upgrade

```bash
# Backup before upgrade
sudo privycs backup full --output /backup/pre-upgrade.tar.gz

# Download new package
wget https://releases.privycs.com/packages/privycs_2.1.0_amd64.deb

# Stop services
sudo systemctl stop privycs.target

# Upgrade package
sudo dpkg -i privycs_2.1.0_amd64.deb
sudo apt-get install -f

# Run migrations
sudo privycs migrate --up

# Start services
sudo systemctl start privycs.target

# Verify upgrade
sudo privycs version
```

### Rolling Back

```bash
# Stop services
sudo systemctl stop privycs.target

# Restore previous package
sudo dpkg -i privycs_2.0.0_amd64.deb

# Restore database
sudo privycs restore database --input /backup/pre-upgrade-db.sql.gz

# Restore configuration
sudo privycs restore config --input /backup/pre-upgrade-config.tar.gz

# Start services
sudo systemctl start privycs.target
```

**File Locations:**
- Upgrade logs: `/var/log/privycs/upgrade.log`

---

## Security Hardening

### System Security

```bash
# Disable root SSH login
sudo sed -i 's/PermitRootLogin yes/PermitRootLogin no/' /etc/ssh/sshd_config
sudo systemctl restart sshd

# Enable automatic security updates
sudo apt-get install -y unattended-upgrades
sudo dpkg-reconfigure -plow unattended-upgrades

# Install fail2ban
sudo apt-get install -y fail2ban
sudo systemctl enable fail2ban
sudo systemctl start fail2ban
```

### Application Security

```bash
# Enable rate limiting
sudo privycs config set security.rate_limiting.enabled true

# Enable fail2ban for Privycs
sudo privycs config set security.fail2ban_enabled true

# Configure strong password policy
sudo privycs config set authentication.password_policy.min_length 16

# Enable audit logging
sudo privycs config set security.audit_logging true
```

### Network Security

```bash
# Configure firewall with restrictive rules
sudo privycs firewall enable --strict

# Enable DDoS protection
sudo privycs config set security.ddos_protection true

# Limit API rate
sudo privycs config set security.rate_limiting.requests_per_minute 30
```

**File Locations:**
- Security configuration: `/etc/privycs/security.yaml`
- fail2ban filters: `/etc/fail2ban/filter.d/privycs.conf`

---

## Multi-Server Deployment

### Gateway Server

```bash
# Install gateway only
sudo privycs setup --mode gateway \
  --admin-email admin@example.com \
  --domain vpn.example.com \
  --db-host postgres.internal.local

# Configure high availability
sudo privycs config set gateway.ha_enabled true
sudo privycs config set gateway.cluster_nodes "gateway1,gateway2,gateway3"
```

### Agent Servers

```bash
# Install agent only
sudo privycs setup --mode agent \
  --gateway-url wss://gateway.example.com:8081 \
  --agent-id datacenter-01 \
  --location "US East"

# Register with gateway
sudo privycs agent register \
  --token ${AGENT_TOKEN}
```

### Load Balancer Configuration

**HAProxy Example:**
```
frontend privycs_frontend
    bind *:443 ssl crt /etc/ssl/privycs/
    default_backend privycs_backend

backend privycs_backend
    balance roundrobin
    option httpchk GET /api/v1/health
    server gateway1 10.0.1.10:8443 check ssl verify none
    server gateway2 10.0.1.11:8443 check ssl verify none
    server gateway3 10.0.1.12:8443 check ssl verify none
```

**File Locations:**
- HAProxy config: `/etc/haproxy/haproxy.cfg`

---

## Production Checklist

### Pre-Production

- [ ] System requirements verified
- [ ] All dependencies installed
- [ ] Database initialized and migrated
- [ ] SSL certificates configured
- [ ] Firewall rules configured
- [ ] Backup system tested
- [ ] Monitoring configured
- [ ] High availability tested (if applicable)

### Post-Installation

- [ ] All services running
- [ ] Web interface accessible
- [ ] Admin account created
- [ ] First VPN interface configured
- [ ] Agent registration successful
- [ ] Metrics collection working
- [ ] Log rotation configured
- [ ] Backup schedule active

### Security

- [ ] Strong passwords enforced
- [ ] MFA enabled for admin
- [ ] Rate limiting configured
- [ ] fail2ban enabled
- [ ] Audit logging active
- [ ] Security updates enabled
- [ ] SSL/TLS verified

### Compliance

- [ ] Data retention policies configured
- [ ] Audit logs accessible
- [ ] Backup retention policy defined
- [ ] Disaster recovery tested
- [ ] Security monitoring active

---

## Support Resources

### Documentation

- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [Configuration Management](CONFIGURATION_MANAGEMENT.md) - Configuration guide
- [WireGuard Management](WIREGUARD_MANAGEMENT.md) - VPN operations
- [Routing Architecture](ROUTING_CONCEPTS.md) - Network routing
- [Database Schema](DATABASE_SCHEMA.md) - Database structure

### Community

- Documentation: https://docs.privycs.com
- Community Forum: https://community.privycs.com
- Issue Tracker: https://github.com/hoep/privycs/issues

### Commercial Support

- Enterprise Support: support@privycs.com
- Professional Services: sales@privycs.com

---

## Related Documentation

- [Platform Overview](PLATFORM_OVERVIEW.md) - Complete system architecture
- [WireGuard Interface Types](WIREGUARD_INTERFACE_TYPES.md) - Interface specifications
- [Routing Architecture](ROUTING_CONCEPTS.md) - 4-layer routing system
- [Authentication System](AUTHENTICATION.md) - Security and access control
- [Database Schema](DATABASE_SCHEMA.md) - Data models and structure

---

**Version:** 1.0.0
**Last Updated:** October 23, 2025
**Status:** Production Documentation

For development standards, see [CLAUDE.md](../CLAUDE.md) (MANDATORY compliance).
