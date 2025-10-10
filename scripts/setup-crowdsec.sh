#!/bin/bash
#
# CrowdSec Setup Script for Privycs 2.0
# This script installs and configures CrowdSec with ipset mode for optimal integration
#
# CRITICAL: This fixes the design flaw where CrowdSec bouncer in ipset mode does NOT
#           automatically create the iptables rules that reference the ipsets.
#
# Usage: sudo ./scripts/setup-crowdsec.sh
#

set -e

# Color output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
if [[ $EUID -ne 0 ]]; then
   log_error "This script must be run as root (use sudo)"
   exit 1
fi

log_info "Starting CrowdSec setup for Privycs 2.0..."

# Detect OS
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$ID
    VERSION=$VERSION_ID
else
    log_error "Cannot detect operating system"
    exit 1
fi

log_info "Detected OS: $OS $VERSION"

# Install CrowdSec and firewall bouncer
install_crowdsec() {
    log_info "Installing CrowdSec and firewall bouncer..."

    case "$OS" in
        ubuntu|debian)
            if ! command -v cscli &> /dev/null; then
                log_info "Adding CrowdSec repository..."
                curl -s https://packagecloud.io/install/repositories/crowdsec/crowdsec/script.deb.sh | bash
                apt-get update
                apt-get install -y crowdsec crowdsec-firewall-bouncer-iptables
                log_success "CrowdSec installed"
            else
                log_info "CrowdSec already installed"
            fi
            ;;
        centos|rhel|fedora)
            if ! command -v cscli &> /dev/null; then
                log_info "Adding CrowdSec repository..."
                curl -s https://packagecloud.io/install/repositories/crowdsec/crowdsec/script.rpm.sh | bash
                yum install -y crowdsec crowdsec-firewall-bouncer-iptables
                log_success "CrowdSec installed"
            else
                log_info "CrowdSec already installed"
            fi
            ;;
        *)
            log_error "Unsupported operating system: $OS"
            exit 1
            ;;
    esac
}

# Configure CrowdSec bouncer for ipset mode
configure_ipset_mode() {
    log_info "Configuring CrowdSec firewall bouncer for ipset mode..."

    local config_file="/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"

    if [ ! -f "$config_file" ]; then
        log_error "Bouncer config file not found: $config_file"
        exit 1
    fi

    # Backup original config
    if [ ! -f "${config_file}.backup" ]; then
        cp "$config_file" "${config_file}.backup"
        log_info "Created backup: ${config_file}.backup"
    fi

    # Check if already in ipset mode
    if grep -q "^mode: ipset" "$config_file"; then
        log_info "Already configured for ipset mode"
    else
        log_info "Switching to ipset mode..."
        sed -i 's/^mode:.*/mode: ipset/' "$config_file"
        log_success "Switched to ipset mode"
    fi

    # Ensure INPUT chain is configured
    if ! grep -q "^iptables_chains:" "$config_file"; then
        log_info "Adding iptables_chains configuration..."
        cat >> "$config_file" <<EOF

# Chains to add iptables rules to
iptables_chains:
  - INPUT
EOF
    fi

    log_success "Bouncer configured for ipset mode"
}

# Install ipset infrastructure initialization script
install_ipset_init_script() {
    log_info "Installing ipset infrastructure initialization script..."

    local script_path="/usr/local/bin/crowdsec-ipset-init.sh"

    cat > "$script_path" <<'EOFSCRIPT'
#!/bin/bash
# CrowdSec ipset Infrastructure Initialization Script
# This script ensures ipsets and iptables rules exist before the bouncer starts
#
# This fixes the design flaw where CrowdSec bouncer in ipset mode does NOT
# automatically create the iptables rules that reference the ipsets.

set -e

# Configuration from bouncer config
IPSET_IPV4="crowdsec-blacklists"
IPSET_IPV6="crowdsec6-blacklists"
IPSET_TYPE="hash:ip"

echo "[CrowdSec Init] Creating ipset infrastructure..."

# Create IPv4 ipset if it doesn't exist
if ! ipset list "$IPSET_IPV4" &>/dev/null; then
    echo "[CrowdSec Init] Creating IPv4 ipset: $IPSET_IPV4"
    ipset create "$IPSET_IPV4" "$IPSET_TYPE" timeout 0 2>/dev/null || true
else
    echo "[CrowdSec Init] IPv4 ipset already exists: $IPSET_IPV4"
fi

# Create IPv6 ipset if it doesn't exist
if ! ipset list "$IPSET_IPV6" &>/dev/null; then
    echo "[CrowdSec Init] Creating IPv6 ipset: $IPSET_IPV6"
    ipset create "$IPSET_IPV6" "$IPSET_TYPE" family inet6 timeout 0 2>/dev/null || true
else
    echo "[CrowdSec Init] IPv6 ipset already exists: $IPSET_IPV6"
fi

# Add iptables rule for IPv4 if it doesn't exist
if ! iptables -C INPUT -m set --match-set "$IPSET_IPV4" src -j DROP 2>/dev/null; then
    echo "[CrowdSec Init] Adding IPv4 iptables rule for ipset: $IPSET_IPV4"
    iptables -I INPUT 1 -m set --match-set "$IPSET_IPV4" src -j DROP
else
    echo "[CrowdSec Init] IPv4 iptables rule already exists"
fi

# Add ip6tables rule for IPv6 if it doesn't exist
if ! ip6tables -C INPUT -m set --match-set "$IPSET_IPV6" src -j DROP 2>/dev/null; then
    echo "[CrowdSec Init] Adding IPv6 ip6tables rule for ipset: $IPSET_IPV6"
    ip6tables -I INPUT 1 -m set --match-set "$IPSET_IPV6" src -j DROP
else
    echo "[CrowdSec Init] IPv6 ip6tables rule already exists"
fi

echo "[CrowdSec Init] ipset infrastructure ready"
exit 0
EOFSCRIPT

    chmod +x "$script_path"
    log_success "Installed ipset init script: $script_path"
}

# Create systemd service override
create_systemd_override() {
    log_info "Creating systemd service override for crowdsec-firewall-bouncer..."

    local override_dir="/etc/systemd/system/crowdsec-firewall-bouncer.service.d"
    local override_file="$override_dir/ipset-init.conf"

    mkdir -p "$override_dir"

    cat > "$override_file" <<'EOF'
[Service]
# ipset Infrastructure Initialization (MUST run before bouncer starts)
# CrowdSec bouncer in ipset mode does NOT create the iptables rules automatically
# This script creates ipsets and iptables rules that reference them
ExecStartPre=/usr/local/bin/crowdsec-ipset-init.sh
EOF

    log_success "Created systemd override: $override_file"
}

# Install CrowdSec collections
install_collections() {
    log_info "Installing CrowdSec collections..."

    # Install basic collections
    cscli collections install crowdsecurity/linux || true
    cscli collections install crowdsecurity/sshd || true

    log_success "CrowdSec collections installed"
}

# Reload and restart services
reload_services() {
    log_info "Reloading systemd daemon..."
    systemctl daemon-reload

    log_info "Enabling services..."
    systemctl enable crowdsec.service
    systemctl enable crowdsec-firewall-bouncer.service

    log_info "Restarting CrowdSec services..."
    systemctl restart crowdsec.service
    systemctl restart crowdsec-firewall-bouncer.service

    # Wait for services to start
    sleep 3

    log_success "Services restarted"
}

# Verify installation
verify_installation() {
    log_info "Verifying CrowdSec installation..."

    # Check services
    if systemctl is-active --quiet crowdsec.service; then
        log_success "CrowdSec service is running"
    else
        log_error "CrowdSec service is not running"
        return 1
    fi

    if systemctl is-active --quiet crowdsec-firewall-bouncer.service; then
        log_success "Firewall bouncer service is running"
    else
        log_error "Firewall bouncer service is not running"
        return 1
    fi

    # Check ipsets
    if ipset list crowdsec-blacklists &>/dev/null; then
        log_success "IPv4 ipset created: crowdsec-blacklists"
    else
        log_warning "IPv4 ipset not found (will be created on first use)"
    fi

    if ipset list crowdsec6-blacklists &>/dev/null; then
        log_success "IPv6 ipset created: crowdsec6-blacklists"
    else
        log_warning "IPv6 ipset not found (will be created on first use)"
    fi

    # Check iptables rules
    if iptables -L INPUT -n | grep -q "match-set crowdsec-blacklists"; then
        log_success "IPv4 iptables rule exists"
    else
        log_warning "IPv4 iptables rule not found"
    fi

    if ip6tables -L INPUT -n | grep -q "match-set crowdsec6-blacklists"; then
        log_success "IPv6 ip6tables rule exists"
    else
        log_warning "IPv6 ip6tables rule not found"
    fi

    # Show status
    echo ""
    log_info "CrowdSec Status:"
    cscli metrics

    return 0
}

# Main installation flow
main() {
    install_crowdsec
    configure_ipset_mode
    install_ipset_init_script
    create_systemd_override
    install_collections
    reload_services
    verify_installation

    echo ""
    log_success "CrowdSec setup completed successfully!"
    echo ""
    log_info "Next steps:"
    echo "  - Check status: sudo cscli metrics"
    echo "  - View decisions: sudo cscli decisions list"
    echo "  - View alerts: sudo cscli alerts list"
    echo "  - Check bouncer logs: sudo tail -f /var/log/crowdsec-firewall-bouncer.log"
    echo ""
}

main "$@"
