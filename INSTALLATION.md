# PRIVYCS 2.0 INSTALLATION GUIDE - ULTRATHINK

**Enterprise VPN Management Platform - Professional Package Installation**

---

## 🚀 **QUICK START**

### **1. SYSTEM PREPARATION**
```bash
# Download and run system preparation script
wget https://releases.privycs.com/prepare_system.sh
sudo bash prepare_system.sh
```

### **2. PACKAGE INSTALLATION**

#### **Debian/Ubuntu:**
```bash
# Download package
wget https://releases.privycs.com/privycs_2.0.0_amd64.deb

# Install package
sudo dpkg -i privycs_2.0.0_amd64.deb
sudo apt-get install -f  # Fix dependencies if needed
```

#### **RHEL/CentOS/Fedora:**
```bash
# Download package
wget https://releases.privycs.com/privycs-2.0.0-1.x86_64.rpm

# Install package
sudo rpm -i privycs-2.0.0-1.x86_64.rpm
# or
sudo yum localinstall privycs-2.0.0-1.x86_64.rpm
```

#### **Universal (Snap):**
```bash
# Install from Snap Store (when published)
sudo snap install privycs

# Or install local package
sudo snap install privycs_2.0.0_amd64.snap --dangerous
```

### **3. INITIAL SETUP**
```bash
# Interactive setup wizard
sudo privycs setup --interactive

# Or quick setup with defaults
sudo privycs setup \
  --admin-email admin@company.com \
  --admin-password "SecurePassword123!" \
  --domain vpn.company.com \
  --generate-certs
```

### **4. START SERVICES**
```bash
# Start all Privycs services
sudo systemctl start privycs.target

# Check service status
sudo systemctl status privycs.target

# Enable automatic startup
sudo systemctl enable privycs.target
```

### **5. ACCESS WEB INTERFACE**
```
Default URL: https://localhost:8443
Username: admin@company.com
Password: [as configured in setup]
```

---

## 📋 **SYSTEM REQUIREMENTS**

### **MINIMUM REQUIREMENTS:**
- **OS:** Ubuntu 20.04+, Debian 11+, RHEL 8+, CentOS 8+, Fedora 35+
- **Architecture:** x86_64, aarch64 
- **Memory:** 512MB RAM (2GB+ recommended)
- **Storage:** 1GB free space (10GB+ for logs and data)
- **Network:** Static IP address recommended

### **RECOMMENDED REQUIREMENTS:**
- **Memory:** 4GB+ RAM for enterprise deployments
- **Storage:** 50GB+ SSD for high-performance
- **CPU:** 2+ cores for multiple concurrent VPN connections

### **NETWORK REQUIREMENTS:**
- **Ports:** 443 (Web UI), 51820 (WireGuard), 1194 (OpenVPN), 500 (IKEv2)
- **Firewall:** Allow inbound connections on VPN ports
- **DNS:** Access to public DNS servers for updates

---

## 🔧 **DETAILED INSTALLATION**

### **STEP 1: SYSTEM PREPARATION SCRIPT**

The `prepare_system.sh` script installs system-level dependencies:

**What it installs:**
- WireGuard kernel module and tools
- iptables/ip6tables with persistence
- PostgreSQL database server
- CoreDNS server
- SSL/TLS certificates management
- System users and directories
- Required network tools

**What it configures:**
- IP forwarding (IPv4/IPv6)
- WireGuard kernel module loading
- PostgreSQL database initialization
- System user `privycs` with proper permissions
- Directory structure and permissions
- Basic firewall rules

**Multi-Distribution Support:**
- ✅ Ubuntu 20.04, 22.04, 24.04
- ✅ Debian 11, 12
- ✅ RHEL 8, 9
- ✅ CentOS 8, 9
- ✅ Rocky Linux 8, 9
- ✅ AlmaLinux 8, 9
- ✅ Fedora 35, 36, 37, 38, 39
- ✅ Arch Linux
- ✅ openSUSE Leap, Tumbleweed

### **STEP 2: PACKAGE CONTENTS**

**Installed Binaries:**
```
/usr/bin/privycs                    # CLI management tool
/usr/sbin/privycs-api-gateway       # API Gateway service
/usr/sbin/privycs-user-service      # User management
/usr/sbin/privycs-vpn-service       # VPN protocol management  
/usr/sbin/privycs-security-service  # Firewall & security
/usr/sbin/privycs-monitoring        # System monitoring
/usr/sbin/privycs-analytics         # Traffic analytics
/usr/sbin/privycs-notifications     # Alert notifications
/usr/sbin/privycs-worker           # Background jobs
```

**Configuration Files:**
```
/etc/privycs/config.yaml           # Main configuration
/etc/privycs/api-gateway.yaml      # API Gateway settings
/etc/privycs/database.yaml         # Database connection
/etc/privycs/services/            # Service-specific configs
```

**Web Interface:**
```
/usr/share/privycs/web/           # Vue.js frontend assets
/usr/share/privycs/templates/     # Config templates
/usr/share/privycs/sql/          # Database migrations
```

**Systemd Services:**
```
/etc/systemd/system/privycs.target                  # Main target
/etc/systemd/system/privycs-api-gateway.service     # API Gateway
/etc/systemd/system/privycs-user-service.service    # User management
/etc/systemd/system/privycs-vpn-service.service     # VPN management
/etc/systemd/system/privycs-security-service.service # Security management
/etc/systemd/system/privycs-monitoring.service      # Monitoring
/etc/systemd/system/privycs-analytics.service       # Analytics  
/etc/systemd/system/privycs-notifications.service   # Notifications
/etc/systemd/system/privycs-worker.service         # Background worker
```

---

## ⚙️ **CONFIGURATION**

### **INTERACTIVE SETUP WIZARD:**
```bash
sudo privycs setup --interactive
```

**Wizard prompts for:**
1. **Admin Account:** Email and password
2. **Domain Configuration:** Server FQDN or IP
3. **SSL Certificates:** Generate self-signed or provide existing
4. **Database:** PostgreSQL connection details
5. **Network Configuration:** Interface and port settings
6. **VPN Protocols:** Enable WireGuard, OpenVPN, IKEv2
7. **DNS Settings:** Internal DNS configuration
8. **Firewall Rules:** Basic security policies

### **MANUAL CONFIGURATION:**

**Main Configuration (`/etc/privycs/config.yaml`):**
```yaml
# Privycs 2.0 Main Configuration
server:
  domain: "vpn.company.com"
  bind_address: "0.0.0.0"
  web_port: 8443
  api_port: 8080
  
database:
  host: "localhost"
  port: 5432
  name: "privycs"
  user: "privycs"
  password: "auto-generated"
  
protocols:
  wireguard:
    enabled: true
    port: 51820
    interface: "wg0"
  openvpn:
    enabled: false
    port: 1194
  ikev2:
    enabled: false
    port: 500

dns:
  enabled: true
  port: 53
  upstream: ["1.1.1.1", "8.8.8.8"]
  split_dns: true
  
security:
  firewall_enabled: true
  fail2ban_enabled: true
  rate_limiting: true
  
logging:
  level: "info"
  file: "/var/log/privycs/privycs.log"
  max_size: "100MB"
  max_files: 10
```

---

## 🔐 **POST-INSTALLATION SECURITY**

### **SSL/TLS CERTIFICATES:**

**Option 1: Generate Self-Signed (Development):**
```bash
sudo privycs setup --generate-certs
```

**Option 2: Use Let's Encrypt (Production):**
```bash
# Install certbot
sudo apt install certbot  # Debian/Ubuntu
sudo yum install certbot  # RHEL/CentOS

# Obtain certificate
sudo certbot certonly --standalone -d vpn.company.com

# Configure Privycs to use certificates
sudo privycs config ssl \
  --cert /etc/letsencrypt/live/vpn.company.com/fullchain.pem \
  --key /etc/letsencrypt/live/vpn.company.com/privkey.pem
```

**Option 3: Use Existing Certificates:**
```bash
sudo privycs config ssl \
  --cert /path/to/certificate.pem \
  --key /path/to/private-key.pem
```

### **FIREWALL CONFIGURATION:**

**Basic Firewall Setup:**
```bash
# Allow SSH (change port if needed)
sudo ufw allow 22/tcp

# Allow Privycs web interface
sudo ufw allow 8443/tcp

# Allow VPN protocols
sudo ufw allow 51820/udp  # WireGuard
sudo ufw allow 1194/udp   # OpenVPN (if enabled)
sudo ufw allow 500/udp    # IKEv2 (if enabled)

# Enable firewall
sudo ufw --force enable
```

**Advanced iptables Rules (managed by Privycs):**
```bash
# View current rules
sudo privycs firewall status

# Add custom rule
sudo privycs firewall add-rule \
  --action allow \
  --protocol tcp \
  --port 80 \
  --source 192.168.1.0/24
```

---

## 📊 **SERVICE MANAGEMENT**

### **SERVICE COMMANDS:**
```bash
# Check all services
sudo systemctl status privycs.target

# Start/Stop all services
sudo systemctl start privycs.target
sudo systemctl stop privycs.target

# Individual service management
sudo systemctl status privycs-api-gateway
sudo systemctl restart privycs-vpn-service
sudo systemctl logs -f privycs-monitoring

# Enable/Disable automatic startup
sudo systemctl enable privycs.target
sudo systemctl disable privycs.target
```

### **CLI MANAGEMENT:**
```bash
# Service status
sudo privycs status

# View system information
sudo privycs info

# Restart specific service
sudo privycs service restart api-gateway

# View logs
sudo privycs logs --service vpn-service --tail 100

# Backup configuration
sudo privycs backup --output /backup/privycs-$(date +%Y%m%d).tar.gz
```

---

## 🔧 **TROUBLESHOOTING**

### **COMMON ISSUES:**

**1. Service Won't Start:**
```bash
# Check service status
sudo systemctl status privycs-api-gateway

# View detailed logs
sudo journalctl -u privycs-api-gateway -f

# Check configuration
sudo privycs config validate
```

**2. Web Interface Not Accessible:**
```bash
# Check if service is running
sudo netstat -tulpn | grep 8443

# Check firewall
sudo ufw status
sudo iptables -L

# Check SSL certificates
sudo privycs config ssl --check
```

**3. VPN Connections Failing:**
```bash
# Check WireGuard status
sudo wg show

# Check iptables rules
sudo privycs firewall status

# Test DNS resolution
dig @localhost google.com
```

**4. Database Connection Issues:**
```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Test database connection
sudo -u privycs psql -h localhost -d privycs -c "\dt"

# Reset database (WARNING: destroys data)
sudo privycs database reset --confirm
```

### **LOG LOCATIONS:**
```
/var/log/privycs/api-gateway.log      # API Gateway logs
/var/log/privycs/vpn-service.log      # VPN service logs  
/var/log/privycs/security-service.log # Firewall logs
/var/log/privycs/system.log          # System events
/var/log/privycs/audit.log           # Security audit log
```

### **SUPPORT:**
- **Documentation:** https://docs.privycs.com
- **Community Forum:** https://community.privycs.com  
- **Issue Tracker:** https://github.com/hoep/privycs/issues
- **Enterprise Support:** support@privycs.com

---

## 🚀 **NEXT STEPS**

After successful installation:

1. **Access Web Interface:** https://your-server:8443
2. **Create VPN Servers:** Add your VPN server endpoints
3. **Configure Users:** Set up user accounts and permissions
4. **Generate VPN Configs:** Create client configuration files
5. **Monitor Performance:** Use the built-in dashboard
6. **Set Up Alerts:** Configure monitoring and notifications

**Welcome to Privycs 2.0 - Enterprise VPN Management Made Simple!**