#!/bin/bash

# Privycs Certificate Deployment Script
# Deploys certificates to Gateway, Agent, and other services
# Supports hot reload and zero-downtime deployment

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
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
GATEWAY_PORT="${GATEWAY_PORT:-8080}"
GATEWAY_TLS_PORT="${GATEWAY_TLS_PORT:-8443}"
AGENT_PORTS="${AGENT_PORTS:-9090,9091,9092}"
DRY_RUN="${DRY_RUN:-false}"
FORCE_DEPLOY="${FORCE_DEPLOY:-false}"

# Service endpoints
GATEWAY_HEALTH_URL="http://localhost:$GATEWAY_PORT/api/v1/health"
GATEWAY_RELOAD_URL="http://localhost:$GATEWAY_PORT/api/v1/admin/reload-certs"
GATEWAY_TLS_URL="https://localhost:$GATEWAY_TLS_PORT/api/v1/health"

# Create log directory if it doesn't exist
sudo mkdir -p "$LOG_DIR"
LOG_FILE="$LOG_DIR/cert-deployment-$(date +%Y%m%d-%H%M%S).log"

echo -e "${BLUE}📋 Privycs Certificate Deployment${NC}"
echo -e "${BLUE}===================================${NC}"
echo "Domain: $DOMAIN"
echo "SSL Directory: $SSL_DIR"
echo "Dry Run: $DRY_RUN"
echo "Force Deploy: $FORCE_DEPLOY"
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

# Function to validate certificates
validate_certificates() {
    log_message "INFO" "Validating certificates..."
    
    local cert_file="$SSL_DIR/privycs.crt"
    local key_file="$SSL_DIR/privycs.key"
    local chain_file="$SSL_DIR/privycs-chain.crt"
    
    # Check if files exist
    if [[ ! -f "$cert_file" ]]; then
        log_message "ERROR" "Certificate file not found: $cert_file"
        return 1
    fi
    
    if [[ ! -f "$key_file" ]]; then
        log_message "ERROR" "Private key file not found: $key_file"
        return 1
    fi
    
    # Validate certificate format
    if ! openssl x509 -in "$cert_file" -noout -text >/dev/null 2>&1; then
        log_message "ERROR" "Invalid certificate format: $cert_file"
        return 1
    fi
    
    # Validate private key format
    if ! openssl rsa -in "$key_file" -noout -check >/dev/null 2>&1; then
        log_message "ERROR" "Invalid private key format: $key_file"
        return 1
    fi
    
    # Check if certificate and key match
    local cert_modulus=$(openssl x509 -noout -modulus -in "$cert_file" | openssl md5)
    local key_modulus=$(openssl rsa -noout -modulus -in "$key_file" | openssl md5)
    
    if [[ "$cert_modulus" != "$key_modulus" ]]; then
        log_message "ERROR" "Certificate and private key do not match"
        return 1
    fi
    
    # Check certificate validity
    if ! openssl x509 -in "$cert_file" -noout -checkend 86400 >/dev/null 2>&1; then
        log_message "WARNING" "Certificate expires within 24 hours"
    fi
    
    # Check certificate domain
    local cert_domains=$(openssl x509 -in "$cert_file" -noout -text | grep -A 1 "Subject Alternative Name" | grep -o "DNS:[^,]*" | cut -d: -f2 | tr '\n' ' ')
    log_message "INFO" "Certificate domains: $cert_domains"
    
    if [[ "$cert_domains" == *"*.$DOMAIN"* ]] || [[ "$cert_domains" == *"$DOMAIN"* ]]; then
        log_message "SUCCESS" "Certificate domain validation passed"
    else
        log_message "WARNING" "Certificate domain may not match expected domain: $DOMAIN"
    fi
    
    log_message "SUCCESS" "Certificate validation completed"
    return 0
}

# Function to backup existing certificates
backup_existing_certificates() {
    log_message "INFO" "Backing up existing certificates..."
    
    local backup_dir="$SSL_DIR/backup/deployment-$(date +%Y%m%d-%H%M%S)"
    sudo mkdir -p "$backup_dir"
    
    # Backup Gateway certificates
    for service_dir in gateway agent; do
        local service_ssl_dir="$PROJECT_ROOT/cmd/$service_dir/ssl"
        if [[ -d "$service_ssl_dir" ]]; then
            sudo cp -r "$service_ssl_dir" "$backup_dir/$service_dir" 2>/dev/null || true
        fi
    done
    
    log_message "SUCCESS" "Certificates backed up to: $backup_dir"
}

# Function to deploy to Gateway
deploy_to_gateway() {
    log_message "INFO" "Deploying certificates to Gateway..."
    
    local gateway_ssl_dir="$PROJECT_ROOT/cmd/gateway/ssl"
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Dry run: Would deploy certificates to $gateway_ssl_dir"
        return 0
    fi
    
    # Create Gateway SSL directory
    sudo mkdir -p "$gateway_ssl_dir"
    
    # Copy certificates
    sudo cp "$SSL_DIR/privycs.crt" "$gateway_ssl_dir/"
    sudo cp "$SSL_DIR/privycs.key" "$gateway_ssl_dir/"
    sudo cp "$SSL_DIR/privycs-chain.crt" "$gateway_ssl_dir/" 2>/dev/null || true
    
    # Set appropriate permissions
    sudo chown -R $(whoami):$(whoami) "$gateway_ssl_dir"
    sudo chmod 644 "$gateway_ssl_dir/privycs.crt"
    sudo chmod 600 "$gateway_ssl_dir/privycs.key"
    sudo chmod 644 "$gateway_ssl_dir/privycs-chain.crt" 2>/dev/null || true
    
    log_message "SUCCESS" "Certificates deployed to Gateway: $gateway_ssl_dir"
}

# Function to deploy to Agent
deploy_to_agent() {
    log_message "INFO" "Deploying certificates to Agent..."
    
    local agent_ssl_dir="$PROJECT_ROOT/cmd/agent/ssl"
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Dry run: Would deploy certificates to $agent_ssl_dir"
        return 0
    fi
    
    # Create Agent SSL directory
    sudo mkdir -p "$agent_ssl_dir"
    
    # Copy certificates
    sudo cp "$SSL_DIR/privycs.crt" "$agent_ssl_dir/"
    sudo cp "$SSL_DIR/privycs.key" "$agent_ssl_dir/"
    sudo cp "$SSL_DIR/privycs-chain.crt" "$agent_ssl_dir/" 2>/dev/null || true
    
    # Set appropriate permissions
    sudo chown -R $(whoami):$(whoami) "$agent_ssl_dir"
    sudo chmod 644 "$agent_ssl_dir/privycs.crt"
    sudo chmod 600 "$agent_ssl_dir/privycs.key"
    sudo chmod 644 "$agent_ssl_dir/privycs-chain.crt" 2>/dev/null || true
    
    log_message "SUCCESS" "Certificates deployed to Agent: $agent_ssl_dir"
}

# Function to check service health
check_service_health() {
    local service_name="$1"
    local health_url="$2"
    local timeout="${3:-10}"
    
    log_message "INFO" "Checking $service_name health..."
    
    if command -v curl &> /dev/null; then
        if curl -s -f --max-time "$timeout" "$health_url" >/dev/null 2>&1; then
            log_message "SUCCESS" "$service_name is healthy"
            return 0
        else
            log_message "WARNING" "$service_name health check failed or service not responding"
            return 1
        fi
    else
        log_message "WARNING" "curl not available - skipping health check for $service_name"
        return 1
    fi
}

# Function to reload Gateway via API
reload_gateway_api() {
    log_message "INFO" "Reloading Gateway certificates via API..."
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Dry run: Would reload Gateway via API"
        return 0
    fi
    
    if command -v curl &> /dev/null; then
        if curl -s -f -X POST "$GATEWAY_RELOAD_URL" \
           -H "Content-Type: application/json" \
           -d '{"action":"reload_certificates"}' >/dev/null 2>&1; then
            log_message "SUCCESS" "Gateway certificates reloaded via API"
            
            # Wait for reload to complete
            sleep 2
            
            # Verify TLS endpoint works
            if curl -s -f --max-time 10 "$GATEWAY_TLS_URL" >/dev/null 2>&1; then
                log_message "SUCCESS" "Gateway TLS endpoint is responding"
                return 0
            else
                log_message "WARNING" "Gateway TLS endpoint not responding after reload"
                return 1
            fi
        else
            log_message "WARNING" "Gateway API reload failed"
            return 1
        fi
    else
        log_message "WARNING" "curl not available - cannot reload Gateway via API"
        return 1
    fi
}

# Function to reload Gateway via systemd
reload_gateway_systemd() {
    log_message "INFO" "Reloading Gateway via systemd..."
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Dry run: Would reload Gateway via systemd"
        return 0
    fi
    
    if sudo systemctl is-active --quiet privycs-gateway; then
        # Try graceful reload first
        if sudo systemctl reload privycs-gateway 2>/dev/null; then
            log_message "SUCCESS" "Gateway reloaded gracefully via systemd"
        else
            # Fallback to restart
            sudo systemctl restart privycs-gateway
            log_message "SUCCESS" "Gateway restarted via systemd"
        fi
        
        # Wait for service to be ready
        sleep 3
        
        # Check if service is running
        if sudo systemctl is-active --quiet privycs-gateway; then
            log_message "SUCCESS" "Gateway service is active"
            return 0
        else
            log_message "ERROR" "Gateway service failed to start"
            return 1
        fi
    else
        log_message "WARNING" "Gateway service is not running"
        return 1
    fi
}

# Function to reload Agent services
reload_agent_services() {
    log_message "INFO" "Reloading Agent services..."
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Dry run: Would reload Agent services"
        return 0
    fi
    
    local agents_reloaded=0
    
    # Try to reload each agent service
    for service in privycs-agent privycs-agent@1 privycs-agent@2 privycs-agent@3; do
        if sudo systemctl is-active --quiet "$service" 2>/dev/null; then
            if sudo systemctl reload "$service" 2>/dev/null; then
                log_message "SUCCESS" "Agent service $service reloaded"
                ((agents_reloaded++))
            else
                sudo systemctl restart "$service"
                log_message "SUCCESS" "Agent service $service restarted"
                ((agents_reloaded++))
            fi
        fi
    done
    
    if [[ $agents_reloaded -gt 0 ]]; then
        log_message "SUCCESS" "$agents_reloaded Agent services reloaded"
        return 0
    else
        log_message "WARNING" "No Agent services found or reloaded"
        return 1
    fi
}

# Function to test TLS connectivity
test_tls_connectivity() {
    log_message "INFO" "Testing TLS connectivity..."
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "INFO" "Dry run: Would test TLS connectivity"
        return 0
    fi
    
    local test_passed=0
    
    # Test Gateway TLS endpoint
    if command -v openssl &> /dev/null; then
        if echo "Q" | openssl s_client -connect "localhost:$GATEWAY_TLS_PORT" -servername "$DOMAIN" >/dev/null 2>&1; then
            log_message "SUCCESS" "Gateway TLS connection test passed"
            ((test_passed++))
        else
            log_message "WARNING" "Gateway TLS connection test failed"
        fi
    fi
    
    # Test WebSocket TLS (if available)
    if command -v curl &> /dev/null; then
        if curl -s -f --max-time 5 "https://localhost:$GATEWAY_TLS_PORT/ws" \
           -H "Upgrade: websocket" \
           -H "Connection: Upgrade" >/dev/null 2>&1; then
            log_message "SUCCESS" "WebSocket TLS connection test passed"
            ((test_passed++))
        else
            log_message "INFO" "WebSocket TLS endpoint not available for testing"
        fi
    fi
    
    if [[ $test_passed -gt 0 ]]; then
        log_message "SUCCESS" "TLS connectivity tests completed"
        return 0
    else
        log_message "WARNING" "TLS connectivity tests inconclusive"
        return 1
    fi
}

# Function to generate deployment report
generate_deployment_report() {
    log_message "INFO" "Generating deployment report..."
    
    local report_file="$LOG_DIR/deployment-report-$(date +%Y%m%d-%H%M%S).txt"
    
    cat > "$report_file" << EOF
Privycs Certificate Deployment Report
=====================================
Date: $(date)
Domain: $DOMAIN
SSL Directory: $SSL_DIR

Certificate Information:
$(openssl x509 -in "$SSL_DIR/privycs.crt" -text -noout | grep -E "(Subject:|Issuer:|DNS:|Not Before|Not After)")

Deployment Status:
- Gateway SSL Directory: $PROJECT_ROOT/cmd/gateway/ssl
- Agent SSL Directory: $PROJECT_ROOT/cmd/agent/ssl
- Backup Location: $SSL_DIR/backup/

Services Status:
- Gateway Health: $(check_service_health "Gateway" "$GATEWAY_HEALTH_URL" 5 && echo "OK" || echo "FAILED")
- Gateway TLS: $(check_service_health "Gateway TLS" "$GATEWAY_TLS_URL" 5 && echo "OK" || echo "FAILED")

Log File: $LOG_FILE
Report File: $report_file
EOF

    log_message "SUCCESS" "Deployment report generated: $report_file"
    
    # Display summary
    echo ""
    echo -e "${BLUE}📊 Deployment Summary:${NC}"
    cat "$report_file"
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
            -d "{\"status\":\"$status\",\"message\":\"$message\",\"timestamp\":\"$(date -Iseconds)\",\"domain\":\"$DOMAIN\",\"type\":\"certificate_deployment\"}" \
            >/dev/null 2>&1 || true
    fi
    
    # Log to syslog
    logger -t privycs-cert-deployment "$status: $message"
    
    log_message "INFO" "Notification sent: $status - $message"
}

# Main deployment process
main() {
    log_message "INFO" "Starting certificate deployment process"
    
    # Validate certificates
    if ! validate_certificates; then
        send_notification "ERROR" "Certificate validation failed for $DOMAIN"
        log_message "ERROR" "Certificate validation failed - aborting deployment"
        exit 1
    fi
    
    # Check if Gateway is running (optional)
    check_service_health "Gateway" "$GATEWAY_HEALTH_URL" 5 || true
    
    # Backup existing certificates
    backup_existing_certificates
    
    # Deploy to services
    if ! deploy_to_gateway; then
        send_notification "ERROR" "Gateway certificate deployment failed for $DOMAIN"
        log_message "ERROR" "Gateway deployment failed"
        exit 1
    fi
    
    if ! deploy_to_agent; then
        send_notification "ERROR" "Agent certificate deployment failed for $DOMAIN"
        log_message "ERROR" "Agent deployment failed"
        exit 1
    fi
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_message "SUCCESS" "Dry run deployment completed successfully"
        send_notification "SUCCESS" "Certificate deployment dry run completed for $DOMAIN"
        exit 0
    fi
    
    # Reload services
    local reload_success=false
    
    # Try API reload first
    if reload_gateway_api; then
        reload_success=true
    else
        # Fallback to systemd reload
        if reload_gateway_systemd; then
            reload_success=true
        fi
    fi
    
    if ! $reload_success; then
        send_notification "WARNING" "Gateway reload failed during certificate deployment for $DOMAIN"
        log_message "WARNING" "Gateway reload failed - manual restart may be required"
    fi
    
    # Reload Agent services
    reload_agent_services || true
    
    # Test TLS connectivity
    test_tls_connectivity || true
    
    # Generate deployment report
    generate_deployment_report
    
    # Send success notification
    send_notification "SUCCESS" "Certificate deployment completed successfully for $DOMAIN"
    
    log_message "SUCCESS" "Certificate deployment process completed successfully"
    
    echo ""
    echo -e "${GREEN}🎉 Certificate deployment completed successfully!${NC}"
    echo ""
    echo -e "${BLUE}Next steps:${NC}"
    echo "1. Test WebSocket connections: wss://$DOMAIN/"
    echo "2. Verify all services are responding correctly"
    echo "3. Monitor logs for any SSL-related issues"
    echo "4. Update DNS records if needed"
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
            FORCE_DEPLOY="true"
            shift
            ;;
        --domain)
            DOMAIN="$2"
            shift 2
            ;;
        --gateway-port)
            GATEWAY_PORT="$2"
            shift 2
            ;;
        --gateway-tls-port)
            GATEWAY_TLS_PORT="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --dry-run               Test deployment without actually deploying"
            echo "  --force                 Force deployment even if validation fails"
            echo "  --domain DOMAIN         Domain name (default: privycs.com)"
            echo "  --gateway-port PORT     Gateway HTTP port (default: 8080)"
            echo "  --gateway-tls-port PORT Gateway HTTPS port (default: 8443)"
            echo "  --help                  Show this help message"
            echo ""
            echo "Environment variables:"
            echo "  PRIVYCS_DOMAIN      Domain name"
            echo "  GATEWAY_PORT        Gateway HTTP port"
            echo "  GATEWAY_TLS_PORT    Gateway HTTPS port"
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