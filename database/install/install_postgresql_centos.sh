#!/bin/bash
# =============================================================================
# Privycs Database Setup - PostgreSQL 16 Installation for CentOS/RHEL/Rocky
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

# Function to install PostgreSQL 16 on CentOS/RHEL
install_postgresql_centos() {
    print_status "Installing PostgreSQL $PG_VERSION on CentOS/RHEL..."
    
    # Install EPEL repository if not already installed
    print_status "Installing EPEL repository..."
    sudo dnf install -y epel-release 2>/dev/null || sudo yum install -y epel-release
    
    # Install PostgreSQL official repository
    print_status "Adding PostgreSQL official repository..."
    sudo dnf install -y https://download.postgresql.org/pub/repos/yum/reporpms/EL-$(rpm -E %{rhel})-x86_64/pgdg-redhat-repo-latest.noarch.rpm 2>/dev/null || \
    sudo yum install -y https://download.postgresql.org/pub/repos/yum/reporpms/EL-$(rpm -E %{rhel})-x86_64/pgdg-redhat-repo-latest.noarch.rpm
    
    # Install PostgreSQL 16
    print_status "Installing PostgreSQL $PG_VERSION..."
    sudo dnf install -y postgresql$PG_VERSION-server postgresql$PG_VERSION postgresql$PG_VERSION-contrib 2>/dev/null || \
    sudo yum install -y postgresql$PG_VERSION-server postgresql$PG_VERSION postgresql$PG_VERSION-contrib
    
    # Initialize database
    print_status "Initializing PostgreSQL database..."
    sudo /usr/pgsql-$PG_VERSION/bin/postgresql-$PG_VERSION-setup initdb
    
    # Start and enable PostgreSQL service
    print_status "Starting PostgreSQL service..."
    sudo systemctl start postgresql-$PG_VERSION
    sudo systemctl enable postgresql-$PG_VERSION
    
    # Open firewall for PostgreSQL (optional, for local connections)
    if systemctl is-active --quiet firewalld; then
        print_status "Configuring firewall for PostgreSQL..."
        sudo firewall-cmd --permanent --add-service=postgresql
        sudo firewall-cmd --reload
    fi
    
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
    PG_DATA_DIR="/var/lib/pgsql/$PG_VERSION/data"
    
    # Backup original configuration
    sudo cp "$PG_DATA_DIR/postgresql.conf" "$PG_DATA_DIR/postgresql.conf.backup"
    sudo cp "$PG_DATA_DIR/pg_hba.conf" "$PG_DATA_DIR/pg_hba.conf.backup"
    
    # Update postgresql.conf for performance
    print_status "Optimizing PostgreSQL configuration..."
    sudo tee -a "$PG_DATA_DIR/postgresql.conf" > /dev/null <<EOF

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
log_directory = 'log'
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
    sudo sed -i '/^local.*all.*all.*peer$/a local   '$DB_NAME'    '$DB_USER'                     md5' "$PG_DATA_DIR/pg_hba.conf"
    
    # Restart PostgreSQL to apply configuration
    print_status "Restarting PostgreSQL to apply configuration..."
    sudo systemctl restart postgresql-$PG_VERSION
    
    print_success "PostgreSQL configuration completed"
}

# Function to verify installation
verify_installation() {
    print_status "Verifying PostgreSQL installation..."
    
    # Check service status
    if systemctl is-active --quiet postgresql-$PG_VERSION; then
        print_success "PostgreSQL service is running"
    else
        print_error "PostgreSQL service is not running"
        return 1
    fi
    
    # Test database connection
    export PGPASSWORD="$DB_PASSWORD"
    if /usr/pgsql-$PG_VERSION/bin/psql -h localhost -U "$DB_USER" -d "$DB_NAME" -c "SELECT version();" > /dev/null 2>&1; then
        print_success "Database connection test successful"
        VERSION=$(/usr/pgsql-$PG_VERSION/bin/psql -h localhost -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT version();" | grep -oP 'PostgreSQL \K[0-9]+\.[0-9]+')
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

# Main execution
main() {
    echo "=================================="
    echo "Privycs PostgreSQL 16 Installation"
    echo "=================================="
    echo ""
    
    check_root
    detect_os
    
    # Validate OS
    if [[ "$OS" != "centos" && "$OS" != "rhel" && "$OS" != "rocky" && "$OS" != "almalinux" ]]; then
        print_error "This script is for CentOS/RHEL/Rocky/AlmaLinux only"
        print_status "For other distributions, use the appropriate script"
        exit 1
    fi
    
    install_postgresql_centos
    configure_postgresql
    verify_installation
    
    echo ""
    print_success "PostgreSQL 16 bare metal installation completed!"
}

# Execute main function
main "$@"