#!/bin/bash
# =============================================================================
# Privycs Database Setup - PgBouncer Connection Pooling Installation
# Bare Metal Installation Script for Ubuntu/Debian and CentOS/RHEL
# =============================================================================

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
DB_NAME="privycs"
DB_USER="privycs"
DB_PASSWORD=""
PGBOUNCER_PORT="6432"
PGBOUNCER_USER="pgbouncer"
PGBOUNCER_PASSWORD=""

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check if running as root
check_root() {
    if [[ $EUID -eq 0 ]]; then
        print_error "This script should not be run as root"
        print_status "Please run as regular user with sudo privileges"
        exit 1
    fi
}

# Function to detect OS
detect_os() {
    if [[ -f /etc/os-release ]]; then
        . /etc/os-release
        OS=$ID
        VERSION=$VERSION_ID
    else
        print_error "Cannot detect operating system"
        exit 1
    fi
    
    print_status "Detected OS: $OS $VERSION"
}

# Function to load database credentials
load_db_credentials() {
    if [[ -f ~/.privycs_db_credentials ]]; then
        DB_PASSWORD=$(grep "Database Password:" ~/.privycs_db_credentials | cut -d' ' -f3)
        print_status "Loaded database credentials from ~/.privycs_db_credentials"
    else
        print_error "Database credentials not found"
        print_status "Please run PostgreSQL installation script first"
        exit 1
    fi
}

# Function to install PgBouncer on Ubuntu/Debian
install_pgbouncer_ubuntu() {
    print_status "Installing PgBouncer on Ubuntu/Debian..."
    
    sudo apt-get update -qq
    sudo apt-get install -y pgbouncer
    
    print_success "PgBouncer installed successfully"
}

# Function to install PgBouncer on CentOS/RHEL
install_pgbouncer_centos() {
    print_status "Installing PgBouncer on CentOS/RHEL..."
    
    # Install from EPEL or PostgreSQL repository
    if command -v dnf &> /dev/null; then
        sudo dnf install -y pgbouncer
    else
        sudo yum install -y pgbouncer
    fi
    
    print_success "PgBouncer installed successfully"
}

# Function to configure PgBouncer
configure_pgbouncer() {
    print_status "Configuring PgBouncer..."
    
    # Generate PgBouncer password if not provided
    if [[ -z "$PGBOUNCER_PASSWORD" ]]; then
        PGBOUNCER_PASSWORD=$(openssl rand -base64 24)
        print_status "Generated PgBouncer password: $PGBOUNCER_PASSWORD"
        echo "PgBouncer Password: $PGBOUNCER_PASSWORD" >> ~/.privycs_db_credentials
        chmod 600 ~/.privycs_db_credentials
    fi
    
    # Create PgBouncer configuration directory
    sudo mkdir -p /etc/pgbouncer
    
    # Create pgbouncer.ini configuration
    print_status "Creating PgBouncer configuration..."
    sudo tee /etc/pgbouncer/pgbouncer.ini > /dev/null <<EOF
;; =============================================================================
;; Privycs PgBouncer Configuration
;; =============================================================================

[databases]
$DB_NAME = host=127.0.0.1 port=5432 dbname=$DB_NAME user=$DB_USER

[pgbouncer]
listen_addr = 127.0.0.1
listen_port = $PGBOUNCER_PORT
auth_type = md5
auth_file = /etc/pgbouncer/userlist.txt

;; Pool settings
pool_mode = transaction
max_client_conn = 100
default_pool_size = 25
reserve_pool_size = 5

;; Connection settings
server_reset_query = DISCARD ALL
server_check_delay = 30
server_check_query = SELECT 1
server_lifetime = 3600
server_idle_timeout = 600

;; Client settings
client_idle_timeout = 0
client_login_timeout = 60

;; Console access
admin_users = $PGBOUNCER_USER
stats_users = $PGBOUNCER_USER

;; Logging
log_connections = 1
log_disconnections = 1
log_pooler_errors = 1
syslog = 1
syslog_ident = pgbouncer

;; Security
ignore_startup_parameters = extra_float_digits
EOF

    # Create user authentication file
    print_status "Creating user authentication file..."
    
    # Generate MD5 hash for database user
    DB_MD5_HASH=$(echo -n "$DB_PASSWORD$DB_USER" | md5sum | cut -d' ' -f1)
    
    # Generate MD5 hash for PgBouncer admin user
    PGBOUNCER_MD5_HASH=$(echo -n "$PGBOUNCER_PASSWORD$PGBOUNCER_USER" | md5sum | cut -d' ' -f1)
    
    sudo tee /etc/pgbouncer/userlist.txt > /dev/null <<EOF
"$DB_USER" "md5$DB_MD5_HASH"
"$PGBOUNCER_USER" "md5$PGBOUNCER_MD5_HASH"
EOF
    
    # Set proper permissions
    sudo chmod 640 /etc/pgbouncer/pgbouncer.ini
    sudo chmod 640 /etc/pgbouncer/userlist.txt
    sudo chown -R pgbouncer:pgbouncer /etc/pgbouncer/
    
    print_success "PgBouncer configuration created"
}

# Function to create systemd service
create_systemd_service() {
    print_status "Creating PgBouncer systemd service..."
    
    sudo tee /etc/systemd/system/pgbouncer.service > /dev/null <<EOF
[Unit]
Description=PgBouncer connection pooler for Privycs
Documentation=man:pgbouncer(1)
After=network.target postgresql.service
Requires=postgresql.service

[Service]
Type=forking
User=pgbouncer
Group=pgbouncer
ExecStart=/usr/bin/pgbouncer -d /etc/pgbouncer/pgbouncer.ini
ExecReload=/bin/kill -HUP \$MAINPID
PIDFile=/var/run/pgbouncer/pgbouncer.pid
RuntimeDirectory=pgbouncer
RuntimeDirectoryMode=0755
LimitNOFILE=65536

# Security settings
NoNewPrivileges=yes
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=yes
ReadWritePaths=/var/run/pgbouncer /var/log
CapabilityBoundingSet=CAP_NET_BIND_SERVICE

[Install]
WantedBy=multi-user.target
EOF
    
    # Reload systemd and enable service
    sudo systemctl daemon-reload
    sudo systemctl enable pgbouncer
    
    print_success "PgBouncer systemd service created"
}

# Function to start and verify PgBouncer
start_pgbouncer() {
    print_status "Starting PgBouncer service..."
    
    sudo systemctl start pgbouncer
    
    # Wait for service to start
    sleep 2
    
    # Check service status
    if systemctl is-active --quiet pgbouncer; then
        print_success "PgBouncer service is running"
    else
        print_error "PgBouncer service failed to start"
        sudo systemctl status pgbouncer
        return 1
    fi
}

# Function to test connection
test_connection() {
    print_status "Testing PgBouncer connection..."
    
    # Test connection through PgBouncer
    export PGPASSWORD="$DB_PASSWORD"
    if psql -h localhost -p $PGBOUNCER_PORT -U "$DB_USER" -d "$DB_NAME" -c "SELECT 'PgBouncer connection successful' as status;" > /dev/null 2>&1; then
        print_success "PgBouncer connection test successful"
        
        # Display pool statistics
        print_status "PgBouncer pool statistics:"
        export PGPASSWORD="$PGBOUNCER_PASSWORD"
        psql -h localhost -p $PGBOUNCER_PORT -U "$PGBOUNCER_USER" -d pgbouncer -c "SHOW POOLS;" 2>/dev/null || print_warning "Could not fetch pool statistics"
    else
        print_error "PgBouncer connection test failed"
        return 1
    fi
}

# Function to create monitoring script
create_monitoring_script() {
    print_status "Creating PgBouncer monitoring script..."
    
    mkdir -p ~/.local/bin
    cat > ~/.local/bin/privycs-pgbouncer-status <<'EOF'
#!/bin/bash
# Privycs PgBouncer Status Script

echo "=== Privycs PgBouncer Status ==="
echo ""

# Service status
echo "Service Status:"
systemctl is-active pgbouncer && echo "  ✅ PgBouncer service is running" || echo "  ❌ PgBouncer service is stopped"

# Load credentials
if [[ -f ~/.privycs_db_credentials ]]; then
    PGBOUNCER_PASSWORD=$(grep "PgBouncer Password:" ~/.privycs_db_credentials | cut -d' ' -f3 2>/dev/null || echo "")
    
    if [[ -n "$PGBOUNCER_PASSWORD" ]]; then
        echo ""
        echo "Connection Pool Stats:"
        export PGPASSWORD="$PGBOUNCER_PASSWORD"
        psql -h localhost -p 6432 -U pgbouncer -d pgbouncer -c "SHOW POOLS;" 2>/dev/null && {
            echo ""
            echo "Database Stats:"
            psql -h localhost -p 6432 -U pgbouncer -d pgbouncer -c "SHOW DATABASES;" 2>/dev/null
        } || echo "  ❌ Could not connect to PgBouncer admin interface"
    else
        echo "  ❓ PgBouncer admin credentials not found"
    fi
else
    echo "  ❓ Credentials file not found"
fi

echo ""
echo "Connection Info:"
echo "  Application connection: postgresql://privycs:PASSWORD@localhost:6432/privycs"
echo "  Direct PostgreSQL: postgresql://privycs:PASSWORD@localhost:5432/privycs"
EOF
    
    chmod +x ~/.local/bin/privycs-pgbouncer-status
    print_success "Monitoring script created: ~/.local/bin/privycs-pgbouncer-status"
}

# Main execution
main() {
    echo "================================="
    echo "Privycs PgBouncer Installation"
    echo "================================="
    echo ""
    
    check_root
    detect_os
    load_db_credentials
    
    # Install PgBouncer based on OS
    case "$OS" in
        ubuntu|debian)
            install_pgbouncer_ubuntu
            ;;
        centos|rhel|rocky|almalinux)
            install_pgbouncer_centos
            ;;
        *)
            print_error "Unsupported operating system: $OS"
            exit 1
            ;;
    esac
    
    configure_pgbouncer
    create_systemd_service
    start_pgbouncer
    test_connection
    create_monitoring_script
    
    echo ""
    print_success "PgBouncer bare metal installation completed!"
    echo ""
    echo "Connection Details:"
    echo "  PgBouncer Port: $PGBOUNCER_PORT"
    echo "  Application Connection: postgresql://$DB_USER:$DB_PASSWORD@localhost:$PGBOUNCER_PORT/$DB_NAME"
    echo "  Admin User: $PGBOUNCER_USER"
    echo ""
    echo "Management Commands:"
    echo "  Status: privycs-pgbouncer-status"
    echo "  Service: sudo systemctl {start|stop|restart|status} pgbouncer"
    echo "  Logs: sudo journalctl -u pgbouncer -f"
}

# Execute main function
main "$@"