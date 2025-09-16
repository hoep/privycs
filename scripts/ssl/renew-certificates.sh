#!/bin/bash

# Privycs Certificate Renewal Script
# Automated certificate renewal with zero-downtime deployment
# Supports test runs and production deployment

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
CONFIG_DIR="$SCRIPT_DIR/config"
SSL_DIR="$PROJECT_ROOT/ssl"
LOG_DIR="/var/log/privycs"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
DOMAIN="${PRIVYCS_DOMAIN:-privycs.com}"
EMAIL="${PRIVYCS_EMAIL:-admin@privycs.com}"
DNS_PROVIDER="${DNS_PROVIDER:-cloudflare}"
DRY_RUN="${DRY_RUN:-false}"
FORCE_RENEW="${FORCE_RENEW:-false}"
GATEWAY_RELOAD_URL="${GATEWAY_RELOAD_URL:-http://localhost:8080/api/v1/admin/reload-certs}"

# Create log directory if it doesn't exist
sudo mkdir -p "$LOG_DIR"
LOG_FILE="$LOG_DIR/cert-renewal-$(date +%Y%m%d-%H%M%S).log"

echo -e "${BLUE}🔄 Privycs Certificate Renewal${NC}"
echo -e "${BLUE}==============================${NC}"
echo "Domain: $DOMAIN"
echo "DNS Provider: $DNS_PROVIDER"
echo "Dry Run: $DRY_RUN"
echo "Force Renew: $FORCE_RENEW"
echo "Log File: $LOG_FILE"
echo ""

# Function to log messages
log_message() {
    local level="$1"
    local message="$2"
    local timestamp=$(date '+%Y-%m-%d %H:%M:%S')
    echo "[$timestamp] [$level] $message" | sudo tee -a "$LOG_FILE" >/dev/null
    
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

# Function to check certificate expiry
check_certificate_expiry() {
    log_message "INFO" "Checking certificate expiry..."
    
    local cert_file="/etc/letsencrypt/live/$DOMAIN/fullchain.pem"
    
    if [[ ! -f "$cert_file" ]]; then
        log_message "WARNING" "Certificate file not found: $cert_file"
        return 1
    fi
    
    # Get certificate expiry date
    local expiry_date=$(openssl x509 -in "$cert_file" -noout -enddate | cut -d= -f2)
    local expiry_epoch=$(date -d "$expiry_date" +%s)
    local current_epoch=$(date +%s)
    local days_until_expiry=$(( (expiry_epoch - current_epoch) / 86400 ))
    
    log_message "INFO" "Certificate expires in $days_until_expiry days"
    
    if [[ $days_until_expiry -le 30 ]]; then
        log_message "WARNING" "Certificate expires in $days_until_expiry days - renewal needed"
        return 0
    elif [[ "$FORCE_RENEW" == "true" ]]; then
        log_message "INFO" "Force renew enabled - proceeding with renewal"
        return 0
    else
        log_message "INFO" "Certificate is still valid for $days_until_expiry days - no renewal needed"
        return 1
    fi
}

# Function to backup current certificates
backup_certificates() {
    log_message "INFO" "Backing up current certificates..."
    
    local backup_dir="$SSL_DIR/backup/$(date +%Y%m%d-%H%M%S)"
    sudo mkdir -p "$backup_dir"
    
    if [[ -f "$SSL_DIR/privycs.crt" ]]; then
        sudo cp "$SSL_DIR/privycs.crt" "$backup_dir/"
        sudo cp "$SSL_DIR/privycs.key" "$backup_dir/"
        sudo cp "$SSL_DIR/privycs-chain.crt" "$backup_dir/" 2>/dev/null || true
        log_message "SUCCESS" "Certificates backed up to: $backup_dir"
    else
        log_message "WARNING" "No existing certificates found to backup"
    fi
}

# Function to renew certificate
renew_certificate() {
    log_message "INFO" "Starting certificate renewal..."
    
    local certbot_cmd="sudo certbot renew"
    local dns_plugin_args=""
    
    case "$DNS_PROVIDER" in
        cloudflare)
            dns_plugin_args="--dns-cloudflare --dns-cloudflare-credentials $CONFIG_DIR/cloudflare.ini"
            ;;
        route53)
            dns_plugin_args="--dns-route53"
            ;;
        digitalocean)
            dns_plugin_args="--dns-digitalocean --dns-digitalocean-credentials $CONFIG_DIR/digitalocean.ini"
            ;;
    esac
    
    # Add dry run flag if requested
    if [[ "$DRY_RUN" == "true" ]]; then
        certbot_cmd="$certbot_cmd --dry-run"
        log_message "INFO" "Running in dry-run mode"
    fi
    
    # Add force renew flag if requested
    if [[ "$FORCE_RENEW" == "true" ]]; then
        certbot_cmd="$certbot_cmd --force-renewal"
    fi
    
    # Execute certbot renewal
    log_message "INFO" "Executing: $certbot_cmd $dns_plugin_args"
    
    if $certbot_cmd $dns_plugin_args --non-interactive --quiet; then
        if [[ "$DRY_RUN" == "true" ]]; then
            log_message "SUCCESS" "Dry run completed successfully - renewal would work"
            return 0
        else
            log_message "SUCCESS" "Certificate renewal completed successfully"
            return 0
        fi
    else
        log_message "ERROR" "Certificate renewal failed"
        return 1
    fi
}

# Function to deploy renewed certificates
deploy_certificates() {
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Skipping certificate deployment (dry run mode)"
        return 0
    fi
    
    log_message "INFO" "Deploying renewed certificates..."
    
    local cert_dir="/etc/letsencrypt/live/$DOMAIN"
    
    if [[ ! -d "$cert_dir" ]]; then
        log_message "ERROR" "Certificate directory not found: $cert_dir"
        return 1
    fi
    
    # Copy certificates to SSL directory
    sudo cp "$cert_dir/fullchain.pem" "$SSL_DIR/privycs.crt"
    sudo cp "$cert_dir/privkey.pem" "$SSL_DIR/privycs.key"
    sudo cp "$cert_dir/chain.pem" "$SSL_DIR/privycs-chain.crt" 2>/dev/null || true
    
    # Set appropriate permissions
    sudo chown $(whoami):$(whoami) "$SSL_DIR/privycs.crt" "$SSL_DIR/privycs.key"
    sudo chmod 644 "$SSL_DIR/privycs.crt"
    sudo chmod 600 "$SSL_DIR/privycs.key"
    
    log_message "SUCCESS" "Certificates deployed to: $SSL_DIR/"
    
    # Verify certificate
    local cert_info=$(openssl x509 -in "$SSL_DIR/privycs.crt" -text -noout | grep -E "(Subject:|DNS:|Not Before|Not After)")
    log_message "INFO" "Certificate verification:\n$cert_info"
    
    return 0
}

# Function to reload Gateway service
reload_gateway() {
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Skipping Gateway reload (dry run mode)"
        return 0
    fi
    
    log_message "INFO" "Reloading Gateway with new certificates..."
    
    # Try API endpoint first
    if command -v curl &> /dev/null; then
        if curl -s -f -X POST "$GATEWAY_RELOAD_URL" -H "Content-Type: application/json" >/dev/null 2>&1; then
            log_message "SUCCESS" "Gateway reloaded via API"
            return 0
        else
            log_message "WARNING" "Gateway API reload failed, trying systemd..."
        fi
    fi
    
    # Fallback to systemd restart
    if sudo systemctl is-active --quiet privycs-gateway; then
        sudo systemctl reload privycs-gateway || sudo systemctl restart privycs-gateway
        log_message "SUCCESS" "Gateway reloaded via systemd"
    else
        log_message "WARNING" "Gateway service not running or not found"
    fi
}

# Function to send notification
send_notification() {
    local status="$1"
    local message="$2"
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Notification (dry run): $status - $message"
        return 0
    fi
    
    # Try to send via notification service if available
    if command -v curl &> /dev/null && [[ -n "${WEBHOOK_URL:-}" ]]; then
        curl -s -X POST "$WEBHOOK_URL" \
            -H "Content-Type: application/json" \
            -d "{\"status\":\"$status\",\"message\":\"$message\",\"timestamp\":\"$(date -Iseconds)\",\"domain\":\"$DOMAIN\"}" \
            >/dev/null 2>&1 || true
    fi
    
    # Log to syslog
    logger -t privycs-cert-renewal "$status: $message"
    
    log_message "INFO" "Notification sent: $status - $message"
}

# Function to cleanup old backups
cleanup_old_backups() {
    log_message "INFO" "Cleaning up old certificate backups..."
    
    local backup_base="$SSL_DIR/backup"
    
    if [[ -d "$backup_base" ]]; then
        # Keep only last 10 backups
        sudo find "$backup_base" -maxdepth 1 -type d -name "20*" | sort | head -n -10 | sudo xargs rm -rf 2>/dev/null || true
        log_message "SUCCESS" "Old backups cleaned up"
    fi
}

# Function to test certificate
test_certificate() {
    log_message "INFO" "Testing certificate functionality..."
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Skipping certificate test (dry run mode)"
        return 0
    fi
    
    local cert_file="$SSL_DIR/privycs.crt"
    local key_file="$SSL_DIR/privycs.key"
    
    if [[ ! -f "$cert_file" || ! -f "$key_file" ]]; then
        log_message "ERROR" "Certificate or key file not found"
        return 1
    fi
    
    # Test certificate and key match
    local cert_modulus=$(openssl x509 -noout -modulus -in "$cert_file" | openssl md5)
    local key_modulus=$(openssl rsa -noout -modulus -in "$key_file" | openssl md5)
    
    if [[ "$cert_modulus" == "$key_modulus" ]]; then
        log_message "SUCCESS" "Certificate and key match"
    else
        log_message "ERROR" "Certificate and key do not match"
        return 1
    fi
    
    # Test certificate validity
    if openssl x509 -in "$cert_file" -noout -checkend 86400 >/dev/null 2>&1; then
        log_message "SUCCESS" "Certificate is valid for at least 24 hours"
    else
        log_message "ERROR" "Certificate expires within 24 hours"
        return 1
    fi
    
    return 0
}

# Main renewal process
main() {
    log_message "INFO" "Starting certificate renewal process"
    
    # Check if renewal is needed
    if ! check_certificate_expiry; then
        log_message "INFO" "Certificate renewal not needed"
        if [[ "$DRY_RUN" != "true" ]]; then
            exit 0
        fi
    fi
    
    # Backup current certificates
    backup_certificates
    
    # Renew certificate
    if ! renew_certificate; then
        send_notification "ERROR" "Certificate renewal failed for $DOMAIN"
        log_message "ERROR" "Certificate renewal process failed"
        exit 1
    fi
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "SUCCESS" "Dry run completed successfully"
        send_notification "SUCCESS" "Certificate renewal dry run completed for $DOMAIN"
        exit 0
    fi
    
    # Deploy certificates
    if ! deploy_certificates; then
        send_notification "ERROR" "Certificate deployment failed for $DOMAIN"
        log_message "ERROR" "Certificate deployment failed"
        exit 1
    fi
    
    # Test certificate
    if ! test_certificate; then
        send_notification "ERROR" "Certificate validation failed for $DOMAIN"
        log_message "ERROR" "Certificate validation failed"
        exit 1
    fi
    
    # Reload Gateway
    reload_gateway
    
    # Cleanup old backups
    cleanup_old_backups
    
    # Send success notification
    send_notification "SUCCESS" "Certificate renewal completed successfully for $DOMAIN"
    
    log_message "SUCCESS" "Certificate renewal process completed successfully"
    
    echo ""
    echo -e "${GREEN}🎉 Certificate renewal completed successfully!${NC}"
    echo ""
    echo -e "${BLUE}Next steps:${NC}"
    echo "1. Verify services are running correctly"
    echo "2. Check Gateway logs for any SSL issues"
    echo "3. Test WebSocket connections: wss://$DOMAIN/"
    echo ""
    echo -e "${BLUE}Certificate information:${NC}"
    openssl x509 -in "$SSL_DIR/privycs.crt" -text -noout | grep -E "(Subject:|DNS:|Not Before|Not After)"
    echo ""
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --dry-run)
            DRY_RUN="true"
            shift
            ;;
        --force)
            FORCE_RENEW="true"
            shift
            ;;
        --domain)
            DOMAIN="$2"
            shift 2
            ;;
        --dns-provider)
            DNS_PROVIDER="$2"
            shift 2
            ;;
        --gateway-url)
            GATEWAY_RELOAD_URL="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --dry-run           Test renewal without actually renewing"
            echo "  --force             Force renewal even if not needed"
            echo "  --domain DOMAIN     Domain name (default: privycs.com)"
            echo "  --dns-provider DNS  DNS provider (cloudflare|route53|digitalocean)"
            echo "  --gateway-url URL   Gateway reload endpoint URL"
            echo "  --help              Show this help message"
            echo ""
            echo "Environment variables:"
            echo "  PRIVYCS_DOMAIN      Domain name"
            echo "  PRIVYCS_EMAIL       Email for Let's Encrypt"
            echo "  DNS_PROVIDER        DNS provider"
            echo "  WEBHOOK_URL         Notification webhook URL"
            echo ""
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Run main function
main "$@"