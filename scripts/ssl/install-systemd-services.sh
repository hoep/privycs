#!/bin/bash

# Privycs Certificate Auto-Renewal Systemd Service Installation
# Installs and enables systemd services for automated certificate renewal

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SYSTEMD_DIR="$PROJECT_ROOT/systemd"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}⚙️  Privycs Certificate Auto-Renewal Setup${NC}"
echo -e "${BLUE}===========================================${NC}"
echo ""

# Check if running as root
if [[ $EUID -ne 0 ]]; then
   echo -e "${RED}❌ This script must be run as root${NC}"
   echo "Please run: sudo $0"
   exit 1
fi

# Function to log messages
log_message() {
    local level="$1"
    local message="$2"
    
    case "$level" in
        "INFO")
            echo -e "${BLUE}ℹ️  $message${NC}"
            ;;
        "SUCCESS")
            echo -e "${GREEN}✅ $message${NC}"
            ;;
        "WARNING")
            echo -e "${YELLOW}⚠️  $message${NC}"
            ;;
        "ERROR")
            echo -e "${RED}❌ $message${NC}"
            ;;
    esac
}

# Function to validate systemd files
validate_systemd_files() {
    log_message "INFO" "Validating systemd service files..."
    
    local service_file="$SYSTEMD_DIR/privycs-cert-renewal.service"
    local timer_file="$SYSTEMD_DIR/privycs-cert-renewal.timer"
    
    if [[ ! -f "$service_file" ]]; then
        log_message "ERROR" "Service file not found: $service_file"
        return 1
    fi
    
    if [[ ! -f "$timer_file" ]]; then
        log_message "ERROR" "Timer file not found: $timer_file"
        return 1
    fi
    
    # Check if renewal script exists and is executable
    local renewal_script="$PROJECT_ROOT/scripts/ssl/renew-certificates.sh"
    if [[ ! -f "$renewal_script" ]]; then
        log_message "ERROR" "Renewal script not found: $renewal_script"
        return 1
    fi
    
    if [[ ! -x "$renewal_script" ]]; then
        log_message "WARNING" "Making renewal script executable: $renewal_script"
        chmod +x "$renewal_script"
    fi
    
    log_message "SUCCESS" "Systemd files validation passed"
    return 0
}

# Function to install systemd service files
install_service_files() {
    log_message "INFO" "Installing systemd service files..."
    
    local service_files=(
        "$SYSTEMD_DIR/privycs-cert-renewal.service"
        "$SYSTEMD_DIR/privycs-cert-renewal.timer"
        "$SYSTEMD_DIR/privycs-cert-watcher.service"
        "$SYSTEMD_DIR/privycs-cert-management.target"
    )
    
    for service_file in "${service_files[@]}"; do
        if [[ -f "$service_file" ]]; then
            local filename=$(basename "$service_file")
            cp "$service_file" /etc/systemd/system/
            chmod 644 "/etc/systemd/system/$filename"
            log_message "SUCCESS" "Installed: /etc/systemd/system/$filename"
        else
            log_message "WARNING" "Service file not found: $service_file"
        fi
    done
    
    log_message "SUCCESS" "Service files installed successfully"
}

# Function to compile certificate watcher
compile_cert_watcher() {
    log_message "INFO" "Compiling certificate watcher..."
    
    local watcher_dir="$PROJECT_ROOT/cmd/cert-watcher"
    local bin_dir="$PROJECT_ROOT/bin"
    
    if [[ ! -d "$watcher_dir" ]]; then
        log_message "WARNING" "Certificate watcher source not found: $watcher_dir"
        return 1
    fi
    
    # Create bin directory
    mkdir -p "$bin_dir"
    
    # Create privycs user if it doesn't exist
    if ! id "privycs" &>/dev/null; then
        log_message "INFO" "Creating privycs user..."
        useradd -r -s /bin/false -d /home/privycs/projects/privycs privycs
        usermod -a -G privycs $(logname) 2>/dev/null || true
    fi
    
    # Compile cert-watcher
    cd "$watcher_dir"
    if command -v go &> /dev/null; then
        log_message "INFO" "Building certificate watcher with Go..."
        go mod tidy
        go build -o "$bin_dir/cert-watcher" .
        chmod +x "$bin_dir/cert-watcher"
        chown privycs:privycs "$bin_dir/cert-watcher"
        log_message "SUCCESS" "Certificate watcher compiled: $bin_dir/cert-watcher"
    else
        log_message "ERROR" "Go compiler not found - cannot build certificate watcher"
        return 1
    fi
    
    cd "$PROJECT_ROOT"
    return 0
}

# Function to reload systemd and enable services
enable_services() {
    log_message "INFO" "Reloading systemd daemon..."
    systemctl daemon-reload
    
    log_message "INFO" "Enabling certificate management target..."
    systemctl enable privycs-cert-management.target
    
    log_message "INFO" "Enabling certificate renewal timer..."
    systemctl enable privycs-cert-renewal.timer
    
    log_message "INFO" "Enabling certificate watcher service..."
    systemctl enable privycs-cert-watcher.service
    
    log_message "INFO" "Starting certificate management target..."
    systemctl start privycs-cert-management.target
    
    log_message "SUCCESS" "All certificate management services enabled and started"
}

# Function to test the service
test_service() {
    log_message "INFO" "Testing certificate renewal service..."
    
    # Run a dry-run test
    log_message "INFO" "Running dry-run test..."
    if DRY_RUN=true /home/privycs/projects/privycs/scripts/ssl/renew-certificates.sh --dry-run; then
        log_message "SUCCESS" "Dry-run test passed"
    else
        log_message "WARNING" "Dry-run test failed - check configuration"
        return 1
    fi
    
    # Test systemd service syntax
    log_message "INFO" "Validating systemd service syntax..."
    if systemctl --dry-run start privycs-cert-renewal.service >/dev/null 2>&1; then
        log_message "SUCCESS" "Systemd service syntax valid"
    else
        log_message "ERROR" "Systemd service syntax validation failed"
        return 1
    fi
    
    return 0
}

# Function to show status information
show_status() {
    echo ""
    echo -e "${BLUE}📊 Service Status:${NC}"
    echo ""
    
    echo -e "${BLUE}Timer Status:${NC}"
    systemctl status privycs-cert-renewal.timer --no-pager -l
    
    echo ""
    echo -e "${BLUE}Next Scheduled Runs:${NC}"
    systemctl list-timers privycs-cert-renewal.timer --no-pager
    
    echo ""
    echo -e "${BLUE}Service Logs (last 10 lines):${NC}"
    journalctl -u privycs-cert-renewal.service -n 10 --no-pager || echo "No logs yet"
}

# Function to create log directory
create_log_directory() {
    log_message "INFO" "Creating log directory..."
    
    mkdir -p /var/log/privycs
    chown privycs:privycs /var/log/privycs 2>/dev/null || chown $(logname):$(logname) /var/log/privycs 2>/dev/null || true
    chmod 755 /var/log/privycs
    
    log_message "SUCCESS" "Log directory created: /var/log/privycs"
}

# Function to setup environment file
setup_environment() {
    log_message "INFO" "Setting up environment configuration..."
    
    local env_file="/etc/privycs/cert-renewal.conf"
    mkdir -p /etc/privycs
    
    if [[ ! -f "$env_file" ]]; then
        cat > "$env_file" << EOF
# Privycs Certificate Renewal Configuration
# This file contains environment variables for certificate renewal

# Domain configuration
PRIVYCS_DOMAIN=privycs.com
PRIVYCS_EMAIL=admin@privycs.com

# DNS provider (cloudflare, route53, digitalocean)
DNS_PROVIDER=cloudflare

# Gateway configuration
GATEWAY_PORT=8080
GATEWAY_RELOAD_URL=http://localhost:8080/api/v1/admin/reload-certs

# Notification webhook (optional)
# WEBHOOK_URL=https://hooks.slack.com/services/YOUR/WEBHOOK/URL

# Debugging (set to true for testing)
DRY_RUN=false
FORCE_RENEW=false
EOF
        
        chmod 600 "$env_file"
        log_message "SUCCESS" "Environment configuration created: $env_file"
        log_message "WARNING" "Please review and customize the configuration in $env_file"
    else
        log_message "INFO" "Environment configuration already exists: $env_file"
    fi
}

# Main installation process
main() {
    log_message "INFO" "Starting systemd service installation..."
    
    # Validate systemd files
    if ! validate_systemd_files; then
        log_message "ERROR" "Systemd files validation failed"
        exit 1
    fi
    
    # Create log directory
    create_log_directory
    
    # Setup environment configuration
    setup_environment
    
    # Compile certificate watcher
    compile_cert_watcher
    
    # Install service files
    install_service_files
    
    # Enable and start services
    enable_services
    
    # Test the service
    if ! test_service; then
        log_message "WARNING" "Service test failed - review configuration before production use"
    fi
    
    # Show status
    show_status
    
    echo ""
    echo -e "${GREEN}🎉 Certificate auto-renewal setup completed successfully!${NC}"
    echo ""
    echo -e "${BLUE}Management Commands:${NC}"
    echo "  Start timer:    sudo systemctl start privycs-cert-renewal.timer"
    echo "  Stop timer:     sudo systemctl stop privycs-cert-renewal.timer"
    echo "  Enable timer:   sudo systemctl enable privycs-cert-renewal.timer"
    echo "  Disable timer:  sudo systemctl disable privycs-cert-renewal.timer"
    echo "  Check status:   sudo systemctl status privycs-cert-renewal.timer"
    echo "  View logs:      sudo journalctl -u privycs-cert-renewal.service -f"
    echo "  Manual run:     sudo systemctl start privycs-cert-renewal.service"
    echo "  Test run:       sudo DRY_RUN=true systemctl start privycs-cert-renewal.service"
    echo ""
    echo -e "${BLUE}Configuration:${NC}"
    echo "  Environment:    /etc/privycs/cert-renewal.conf"
    echo "  Service file:   /etc/systemd/system/privycs-cert-renewal.service"
    echo "  Timer file:     /etc/systemd/system/privycs-cert-renewal.timer"
    echo "  Logs:           /var/log/privycs/"
    echo ""
    echo -e "${BLUE}Schedule:${NC}"
    echo "  Runs twice daily at 06:00 and 18:00 (with random delay up to 1 hour)"
    echo "  Check next run: sudo systemctl list-timers privycs-cert-renewal.timer"
    echo ""
}

# Parse command line arguments
case "${1:-install}" in
    install)
        main
        ;;
    uninstall)
        log_message "INFO" "Uninstalling certificate renewal services..."
        systemctl stop privycs-cert-renewal.timer 2>/dev/null || true
        systemctl disable privycs-cert-renewal.timer 2>/dev/null || true
        rm -f /etc/systemd/system/privycs-cert-renewal.service
        rm -f /etc/systemd/system/privycs-cert-renewal.timer
        systemctl daemon-reload
        log_message "SUCCESS" "Certificate renewal services uninstalled"
        ;;
    status)
        show_status
        ;;
    test)
        test_service
        ;;
    *)
        echo "Usage: $0 {install|uninstall|status|test}"
        echo ""
        echo "Commands:"
        echo "  install    Install and enable certificate renewal services (default)"
        echo "  uninstall  Remove certificate renewal services"
        echo "  status     Show service status and logs"
        echo "  test       Test service configuration"
        echo ""
        exit 1
        ;;
esac