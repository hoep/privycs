#!/bin/bash
# =============================================================================
# Privycs Database Setup - PostgreSQL 16 Installation for Ubuntu/Debian
# Bare Metal Installation Script
# =============================================================================

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PG_VERSION="16"
DB_NAME="privycs"
DB_USER="privycs"
DB_PASSWORD=""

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

# Function to check if PostgreSQL is already installed
check_existing_postgresql() {
    if systemctl is-active --quiet postgresql 2>/dev/null; then
        print_warning "PostgreSQL service is already running"
        EXISTING_VERSION=$(sudo -u postgres psql -t -c "SELECT version();" 2>/dev/null | grep -oP 'PostgreSQL \K[0-9]+' || echo "unknown")
        print_status "Currently installed PostgreSQL version: $EXISTING_VERSION"
        
        read -p "Do you want to continue with installation? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_status "Installation cancelled by user"
            exit 0
        fi
    fi
}

# Function to install PostgreSQL 16
install_postgresql_ubuntu() {
    print_status "Installing PostgreSQL $PG_VERSION on Ubuntu/Debian..."
    
    # Update package list
    print_status "Updating package list..."
    sudo apt-get update -qq
    
    # Install required packages
    print_status "Installing prerequisites..."
    sudo apt-get install -y wget ca-certificates
    
    # Add PostgreSQL official APT repository
    print_status "Adding PostgreSQL official repository..."
    sudo sh -c 'echo "deb http://apt.postgresql.org/pub/repos/apt $(lsb_release -cs)-pgdg main" > /etc/apt/sources.list.d/pgdg.list'
    wget --quiet -O - https://www.postgresql.org/media/keys/ACCC4CF8.asc | sudo apt-key add -
    
    # Update package list again
    sudo apt-get update -qq
    
    # Install PostgreSQL 16
    print_status "Installing PostgreSQL $PG_VERSION..."
    sudo apt-get install -y postgresql-$PG_VERSION postgresql-client-$PG_VERSION postgresql-contrib-$PG_VERSION
    
    # Start and enable PostgreSQL service
    print_status "Starting PostgreSQL service..."
    sudo systemctl start postgresql
    sudo systemctl enable postgresql
    
    print_success "PostgreSQL $PG_VERSION installed successfully"
}

# Function to configure PostgreSQL
configure_postgresql() {
    print_status "Configuring PostgreSQL..."
    
    # Generate random password if not provided
    if [[ -z "$DB_PASSWORD" ]]; then
        DB_PASSWORD=$(openssl rand -base64 32)
        print_status "Generated database password: $DB_PASSWORD"
        echo "Database Password: $DB_PASSWORD" > ~/.privycs_db_credentials
        chmod 600 ~/.privycs_db_credentials
        print_warning "Password saved to ~/.privycs_db_credentials"
    fi
    
    # Create database and user
    print_status "Creating database and user..."
    sudo -u postgres psql -c "CREATE DATABASE $DB_NAME;" 2>/dev/null || print_warning "Database $DB_NAME already exists"
    sudo -u postgres psql -c "CREATE USER $DB_USER WITH ENCRYPTED PASSWORD '$DB_PASSWORD';" 2>/dev/null || print_warning "User $DB_USER already exists"
    sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE $DB_NAME TO $DB_USER;"
    sudo -u postgres psql -c "ALTER USER $DB_USER CREATEDB;"
    
    # Configure PostgreSQL for application access
    PG_VERSION_DIR="/etc/postgresql/$PG_VERSION/main"
    
    # Backup original configuration
    sudo cp "$PG_VERSION_DIR/postgresql.conf" "$PG_VERSION_DIR/postgresql.conf.backup"
    sudo cp "$PG_VERSION_DIR/pg_hba.conf" "$PG_VERSION_DIR/pg_hba.conf.backup"
    
    # Update postgresql.conf for performance
    print_status "Optimizing PostgreSQL configuration..."
    sudo tee -a "$PG_VERSION_DIR/postgresql.conf" > /dev/null <<EOF

# =============================================================================
# Privycs PostgreSQL Configuration
# =============================================================================

# Connection settings
listen_addresses = 'localhost'
port = 5432
max_connections = 200

# Memory settings (adjust based on available RAM)
shared_buffers = 256MB
effective_cache_size = 1GB
work_mem = 4MB
maintenance_work_mem = 64MB

# Checkpoint settings
checkpoint_completion_target = 0.7
wal_buffers = 16MB
default_statistics_target = 100

# Logging
log_destination = 'stderr'
logging_collector = on
log_directory = 'pg_log'
log_filename = 'postgresql-%Y-%m-%d_%H%M%S.log'
log_rotation_age = 1d
log_rotation_size = 10MB
log_min_duration_statement = 1000
log_line_prefix = '%t [%p]: [%l-1] user=%u,db=%d,app=%a,client=%h '
log_statement = 'ddl'

# Performance monitoring
track_activities = on
track_counts = on
track_functions = all
EOF

    # Update pg_hba.conf for local connections
    print_status "Updating authentication configuration..."
    sudo sed -i '/^local.*all.*all.*peer$/a local   '$DB_NAME'    '$DB_USER'                     md5' "$PG_VERSION_DIR/pg_hba.conf"
    
    # Restart PostgreSQL to apply configuration
    print_status "Restarting PostgreSQL to apply configuration..."
    sudo systemctl restart postgresql
    
    print_success "PostgreSQL configuration completed"
}

# Function to verify installation
verify_installation() {
    print_status "Verifying PostgreSQL installation..."
    
    # Check service status
    if systemctl is-active --quiet postgresql; then
        print_success "PostgreSQL service is running"
    else
        print_error "PostgreSQL service is not running"
        return 1
    fi
    
    # Test database connection
    export PGPASSWORD="$DB_PASSWORD"
    if psql -h localhost -U "$DB_USER" -d "$DB_NAME" -c "SELECT version();" > /dev/null 2>&1; then
        print_success "Database connection test successful"
        VERSION=$(psql -h localhost -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT version();" | grep -oP 'PostgreSQL \K[0-9]+\.[0-9]+')
        print_status "Connected to PostgreSQL $VERSION"
    else
        print_error "Database connection test failed"
        return 1
    fi
    
    # Display connection info
    print_success "Installation completed successfully!"
    echo ""
    echo "Database Connection Details:"
    echo "  Host: localhost"
    echo "  Port: 5432"
    echo "  Database: $DB_NAME"
    echo "  User: $DB_USER"
    echo "  Password: (saved in ~/.privycs_db_credentials)"
    echo ""
    echo "Connection string:"
    echo "  postgresql://$DB_USER:$DB_PASSWORD@localhost:5432/$DB_NAME"
}

# Function to create systemd service status check
create_status_script() {
    print_status "Creating database status script..."
    
    cat > ~/.local/bin/privycs-db-status 2>/dev/null || sudo mkdir -p ~/.local/bin && cat > ~/.local/bin/privycs-db-status <<'EOF'
#!/bin/bash
# Privycs Database Status Script

echo "=== Privycs PostgreSQL Status ==="
echo ""

# Service status
echo "Service Status:"
systemctl is-active postgresql && echo "  ✅ PostgreSQL service is running" || echo "  ❌ PostgreSQL service is stopped"

# Connection test
echo ""
echo "Connection Test:"
if [[ -f ~/.privycs_db_credentials ]]; then
    DB_PASSWORD=$(grep "Database Password:" ~/.privycs_db_credentials | cut -d' ' -f3)
    export PGPASSWORD="$DB_PASSWORD"
    if psql -h localhost -U privycs -d privycs -c "SELECT 1;" > /dev/null 2>&1; then
        echo "  ✅ Database connection successful"
        VERSION=$(psql -h localhost -U privycs -d privycs -t -c "SELECT version();" | head -1 | sed 's/^ *//')
        echo "  📊 $VERSION"
    else
        echo "  ❌ Database connection failed"
    fi
else
    echo "  ❓ Database credentials not found"
fi

echo ""
echo "Database Stats:"
if [[ -n "$DB_PASSWORD" ]]; then
    STATS=$(psql -h localhost -U privycs -d privycs -t -c "
        SELECT 
            'Tables: ' || count(*) 
        FROM information_schema.tables 
        WHERE table_schema = 'public';" 2>/dev/null)
    echo "  📈 $STATS"
fi
EOF
    
    chmod +x ~/.local/bin/privycs-db-status
    print_success "Status script created: ~/.local/bin/privycs-db-status"
}

# Main execution
main() {
    echo "=================================="
    echo "Privycs PostgreSQL 16 Installation"
    echo "=================================="
    echo ""
    
    check_root
    detect_os
    
    # Validate OS
    if [[ "$OS" != "ubuntu" && "$OS" != "debian" ]]; then
        print_error "This script is for Ubuntu/Debian only"
        print_status "For other distributions, use the appropriate script"
        exit 1
    fi
    
    check_existing_postgresql
    install_postgresql_ubuntu
    configure_postgresql
    verify_installation
    create_status_script
    
    echo ""
    print_success "PostgreSQL 16 bare metal installation completed!"
    print_status "Run 'privycs-db-status' to check database status anytime"
}

# Execute main function
main "$@"