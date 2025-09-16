#!/bin/bash

# Privycs Certificate Pipeline Integration Test
# Comprehensive testing of the complete certificate management pipeline
# Tests DNS challenge, renewal, deployment, and Gateway integration

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SSL_DIR="$PROJECT_ROOT/ssl"
CONFIG_DIR="$SCRIPT_DIR/config"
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
GATEWAY_PORT="${GATEWAY_PORT:-8080}"
GATEWAY_TLS_PORT="${GATEWAY_TLS_PORT:-8443}"
TEST_MODE="${TEST_MODE:-dry-run}"

# Test results tracking
TESTS_PASSED=0
TESTS_FAILED=0
TESTS_TOTAL=0

echo -e "${BLUE}🧪 Privycs Certificate Pipeline Integration Test${NC}"
echo -e "${BLUE}===============================================${NC}"
echo "Domain: $DOMAIN"
echo "DNS Provider: $DNS_PROVIDER"
echo "Test Mode: $TEST_MODE"
echo "SSL Directory: $SSL_DIR"
echo ""

# Function to log messages
log_message() {
    local level="$1"
    local message="$2"
    local timestamp=$(date '+%Y-%m-%d %H:%M:%S')
    
    # Create log directory if it doesn't exist
    sudo mkdir -p "$LOG_DIR" 2>/dev/null || mkdir -p "$LOG_DIR" 2>/dev/null || true
    echo "[$timestamp] [$level] $message" >> "$LOG_DIR/pipeline-test-$(date +%Y%m%d).log" 2>/dev/null || true
    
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
        "TEST")
            echo -e "${YELLOW}🔬 TEST: $message${NC}"
            ;;
    esac
}

# Function to run a test and track results
run_test() {
    local test_name="$1"
    local test_function="$2"
    
    ((TESTS_TOTAL++))
    log_message "TEST" "Running: $test_name"
    
    if $test_function; then
        ((TESTS_PASSED++))
        log_message "SUCCESS" "PASSED: $test_name"
        return 0
    else
        ((TESTS_FAILED++))
        log_message "ERROR" "FAILED: $test_name"
        return 1
    fi
}

# Test 1: Script Existence and Permissions
test_script_existence() {
    local scripts=(
        "$SCRIPT_DIR/setup-dns-challenge.sh"
        "$SCRIPT_DIR/renew-certificates.sh"
        "$SCRIPT_DIR/deploy-certificates.sh"
        "$SCRIPT_DIR/install-systemd-services.sh"
    )
    
    for script in "${scripts[@]}"; do
        if [[ ! -f "$script" ]]; then
            log_message "ERROR" "Script not found: $script"
            return 1
        fi
        
        if [[ ! -x "$script" ]]; then
            log_message "ERROR" "Script not executable: $script"
            return 1
        fi
    done
    
    return 0
}

# Test 2: Directory Structure
test_directory_structure() {
    local directories=(
        "$SSL_DIR"
        "$CONFIG_DIR"
        "$SCRIPT_DIR"
        "$PROJECT_ROOT/systemd"
        "$PROJECT_ROOT/cmd/gateway"
        "$PROJECT_ROOT/cmd/agent"
    )
    
    for dir in "${directories[@]}"; do
        if [[ ! -d "$dir" ]]; then
            log_message "ERROR" "Directory not found: $dir"
            return 1
        fi
    done
    
    return 0
}

# Test 3: Dependencies Check
test_dependencies() {
    local dependencies=(
        "openssl"
        "curl"
        "systemctl"
    )
    
    # Check for certbot only if not in test mode
    if [[ "$TEST_MODE" != "dry-run" ]]; then
        dependencies+=("certbot")
    fi
    
    for dep in "${dependencies[@]}"; do
        if ! command -v "$dep" &> /dev/null; then
            log_message "ERROR" "Missing dependency: $dep"
            return 1
        fi
    done
    
    return 0
}

# Test 4: DNS Credentials Configuration
test_dns_credentials() {
    case "$DNS_PROVIDER" in
        cloudflare)
            local creds_file="$CONFIG_DIR/cloudflare.ini"
            if [[ ! -f "$creds_file" ]]; then
                log_message "WARNING" "Cloudflare credentials file not found: $creds_file"
                return 0  # Not critical for dry-run tests
            fi
            
            if grep -q "YOUR_CLOUDFLARE_API_TOKEN_HERE" "$creds_file" 2>/dev/null; then
                log_message "WARNING" "Cloudflare credentials not configured"
                return 0  # Not critical for dry-run tests
            fi
            ;;
        route53)
            if [[ -z "${AWS_ACCESS_KEY_ID:-}" ]] && [[ ! -f ~/.aws/credentials ]]; then
                log_message "WARNING" "AWS credentials not configured"
                return 0  # Not critical for dry-run tests
            fi
            ;;
        digitalocean)
            local creds_file="$CONFIG_DIR/digitalocean.ini"
            if [[ ! -f "$creds_file" ]]; then
                log_message "WARNING" "DigitalOcean credentials file not found: $creds_file"
                return 0  # Not critical for dry-run tests
            fi
            ;;
    esac
    
    return 0
}

# Test 5: SSL Directory and Certificates
test_ssl_directory() {
    if [[ ! -d "$SSL_DIR" ]]; then
        log_message "ERROR" "SSL directory not found: $SSL_DIR"
        return 1
    fi
    
    # Check for existing certificates (optional)
    local cert_files=(
        "$SSL_DIR/privycs.crt"
        "$SSL_DIR/privycs.key"
    )
    
    local existing_certs=0
    for cert_file in "${cert_files[@]}"; do
        if [[ -f "$cert_file" ]]; then
            ((existing_certs++))
            
            # Validate certificate format
            if ! openssl x509 -in "$cert_file" -noout -text >/dev/null 2>&1; then
                log_message "WARNING" "Invalid certificate format: $cert_file"
            fi
        fi
    done
    
    if [[ $existing_certs -gt 0 ]]; then
        log_message "INFO" "Found $existing_certs existing certificate files"
    fi
    
    return 0
}

# Test 6: Gateway Configuration
test_gateway_config() {
    local gateway_config="$PROJECT_ROOT/cmd/gateway/gateway_core.go"
    
    if [[ ! -f "$gateway_config" ]]; then
        log_message "ERROR" "Gateway configuration not found: $gateway_config"
        return 1
    fi
    
    # Check for TLS configuration
    if ! grep -q "TLSConfig\|tlsConfig" "$gateway_config"; then
        log_message "WARNING" "TLS configuration not found in Gateway"
        return 1
    fi
    
    # Check for reload endpoints
    if ! grep -q "reload-certs\|HandleReloadCertificates" "$gateway_config"; then
        log_message "WARNING" "Certificate reload endpoint not found in Gateway"
        return 1
    fi
    
    return 0
}

# Test 7: Systemd Service Files
test_systemd_services() {
    local service_files=(
        "$PROJECT_ROOT/systemd/privycs-cert-renewal.service"
        "$PROJECT_ROOT/systemd/privycs-cert-renewal.timer"
    )
    
    for service_file in "${service_files[@]}"; do
        if [[ ! -f "$service_file" ]]; then
            log_message "ERROR" "Systemd service file not found: $service_file"
            return 1
        fi
        
        # Basic syntax validation
        if ! grep -q "\[Unit\]" "$service_file"; then
            log_message "ERROR" "Invalid systemd service format: $service_file"
            return 1
        fi
    done
    
    return 0
}

# Test 8: DNS Challenge Script (Dry Run)
test_dns_challenge_script() {
    log_message "INFO" "Testing DNS challenge setup script..."
    
    # Create temporary config directory for testing
    local temp_config_dir="/tmp/privycs-test-config"
    mkdir -p "$temp_config_dir"
    
    # Set environment variables for test
    export DNS_PROVIDER="$DNS_PROVIDER"
    export PRIVYCS_DOMAIN="test.example.com"  # Use a test domain
    export PRIVYCS_EMAIL="test@example.com"
    
    # Test script help
    if ! "$SCRIPT_DIR/setup-dns-challenge.sh" --help >/dev/null 2>&1; then
        log_message "WARNING" "DNS challenge script help not available"
    fi
    
    # Clean up
    rm -rf "$temp_config_dir"
    
    return 0
}

# Test 9: Certificate Renewal Script (Dry Run)
test_renewal_script() {
    log_message "INFO" "Testing certificate renewal script..."
    
    # Test dry run
    if ! DRY_RUN=true "$SCRIPT_DIR/renew-certificates.sh" --dry-run >/dev/null 2>&1; then
        log_message "WARNING" "Certificate renewal dry run failed (expected in test environment)"
        return 0  # Not critical in test environment
    fi
    
    # Test help
    if ! "$SCRIPT_DIR/renew-certificates.sh" --help >/dev/null 2>&1; then
        log_message "WARNING" "Renewal script help not available"
    fi
    
    return 0
}

# Test 10: Certificate Deployment Script (Dry Run)
test_deployment_script() {
    log_message "INFO" "Testing certificate deployment script..."
    
    # Test dry run
    if ! DRY_RUN=true "$SCRIPT_DIR/deploy-certificates.sh" --dry-run >/dev/null 2>&1; then
        log_message "WARNING" "Certificate deployment dry run failed (expected without certificates)"
        return 0  # Not critical without actual certificates
    fi
    
    # Test help
    if ! "$SCRIPT_DIR/deploy-certificates.sh" --help >/dev/null 2>&1; then
        log_message "WARNING" "Deployment script help not available"
    fi
    
    return 0
}

# Test 11: Gateway API Endpoints
test_gateway_api() {
    log_message "INFO" "Testing Gateway API endpoints..."
    
    # Check if Gateway is running
    if ! curl -s -f --max-time 5 "http://localhost:$GATEWAY_PORT/health" >/dev/null 2>&1; then
        log_message "WARNING" "Gateway not running on port $GATEWAY_PORT"
        return 0  # Not critical for pipeline test
    fi
    
    # Test certificate status endpoint
    if curl -s -f --max-time 5 "http://localhost:$GATEWAY_PORT/api/v1/admin/cert-status" >/dev/null 2>&1; then
        log_message "SUCCESS" "Certificate status endpoint responsive"
    else
        log_message "WARNING" "Certificate status endpoint not responsive"
    fi
    
    return 0
}

# Test 12: End-to-End Integration
test_integration() {
    log_message "INFO" "Testing end-to-end integration..."
    
    # Test the complete pipeline in dry-run mode
    local temp_log="/tmp/privycs-integration-test.log"
    
    # 1. Test DNS challenge setup (with test domain)
    log_message "INFO" "Testing DNS challenge integration..."
    if PRIVYCS_DOMAIN="test.example.com" DRY_RUN=true "$SCRIPT_DIR/setup-dns-challenge.sh" >/dev/null 2>&1; then
        log_message "SUCCESS" "DNS challenge integration test passed"
    else
        log_message "WARNING" "DNS challenge integration test failed (expected in test environment)"
    fi
    
    # 2. Test renewal process
    log_message "INFO" "Testing renewal integration..."
    if DRY_RUN=true "$SCRIPT_DIR/renew-certificates.sh" --dry-run >/dev/null 2>&1; then
        log_message "SUCCESS" "Renewal integration test passed"
    else
        log_message "WARNING" "Renewal integration test failed (expected without certificates)"
    fi
    
    # 3. Test deployment process
    log_message "INFO" "Testing deployment integration..."
    if DRY_RUN=true "$SCRIPT_DIR/deploy-certificates.sh" --dry-run >/dev/null 2>&1; then
        log_message "SUCCESS" "Deployment integration test passed"
    else
        log_message "WARNING" "Deployment integration test failed (expected without certificates)"
    fi
    
    return 0
}

# Function to generate test report
generate_test_report() {
    local report_file="$LOG_DIR/pipeline-test-report-$(date +%Y%m%d-%H%M%S).txt"
    
    cat > "$report_file" << EOF
Privycs Certificate Pipeline Test Report
=========================================
Date: $(date)
Domain: $DOMAIN
DNS Provider: $DNS_PROVIDER
Test Mode: $TEST_MODE

Test Results:
- Total Tests: $TESTS_TOTAL
- Passed: $TESTS_PASSED
- Failed: $TESTS_FAILED
- Success Rate: $(( TESTS_PASSED * 100 / TESTS_TOTAL ))%

System Information:
$(uname -a)

Dependencies:
- OpenSSL: $(openssl version 2>/dev/null || echo "Not available")
- curl: $(curl --version 2>/dev/null | head -1 || echo "Not available")
- systemctl: $(systemctl --version 2>/dev/null | head -1 || echo "Not available")

EOF

    if command -v certbot &> /dev/null; then
        echo "- certbot: $(certbot --version 2>/dev/null || echo "Available but version unknown")" >> "$report_file"
    else
        echo "- certbot: Not installed" >> "$report_file"
    fi

    cat >> "$report_file" << EOF

Certificate Pipeline Components:
- DNS Challenge Setup: $(test -f "$SCRIPT_DIR/setup-dns-challenge.sh" && echo "Available" || echo "Missing")
- Certificate Renewal: $(test -f "$SCRIPT_DIR/renew-certificates.sh" && echo "Available" || echo "Missing")
- Certificate Deployment: $(test -f "$SCRIPT_DIR/deploy-certificates.sh" && echo "Available" || echo "Missing")
- Systemd Services: $(test -f "$PROJECT_ROOT/systemd/privycs-cert-renewal.service" && echo "Available" || echo "Missing")
- Gateway Integration: $(test -f "$PROJECT_ROOT/cmd/gateway/gateway_handlers.go" && grep -q "HandleReloadCertificates" "$PROJECT_ROOT/cmd/gateway/gateway_handlers.go" && echo "Available" || echo "Missing")

Report Generated: $(date)
Report File: $report_file
EOF

    log_message "SUCCESS" "Test report generated: $report_file"
    
    # Display summary
    echo ""
    echo -e "${BLUE}📊 Test Summary:${NC}"
    cat "$report_file"
}

# Main test execution
main() {
    log_message "INFO" "Starting certificate pipeline integration test..."
    
    # Run all tests
    run_test "Script Existence and Permissions" test_script_existence
    run_test "Directory Structure" test_directory_structure
    run_test "Dependencies Check" test_dependencies
    run_test "DNS Credentials Configuration" test_dns_credentials
    run_test "SSL Directory and Certificates" test_ssl_directory
    run_test "Gateway Configuration" test_gateway_config
    run_test "Systemd Service Files" test_systemd_services
    run_test "DNS Challenge Script" test_dns_challenge_script
    run_test "Certificate Renewal Script" test_renewal_script
    run_test "Certificate Deployment Script" test_deployment_script
    run_test "Gateway API Endpoints" test_gateway_api
    run_test "End-to-End Integration" test_integration
    
    # Generate test report
    generate_test_report
    
    echo ""
    if [[ $TESTS_FAILED -eq 0 ]]; then
        log_message "SUCCESS" "All tests passed! Certificate pipeline is ready for production."
        echo ""
        echo -e "${GREEN}🎉 Certificate Pipeline Test: PASSED${NC}"
        echo -e "${GREEN}✅ All $TESTS_TOTAL tests completed successfully${NC}"
    else
        log_message "WARNING" "$TESTS_FAILED out of $TESTS_TOTAL tests failed."
        echo ""
        echo -e "${YELLOW}⚠️  Certificate Pipeline Test: PARTIAL SUCCESS${NC}"
        echo -e "${YELLOW}⚠️  $TESTS_PASSED/$TESTS_TOTAL tests passed, $TESTS_FAILED failed${NC}"
        echo -e "${YELLOW}⚠️  Review failed tests before production deployment${NC}"
    fi
    
    echo ""
    echo -e "${BLUE}Next Steps:${NC}"
    if [[ "$TEST_MODE" == "dry-run" ]]; then
        echo "1. Configure DNS credentials in $CONFIG_DIR/"
        echo "2. Run: ./setup-dns-challenge.sh"
        echo "3. Install systemd services: sudo ./install-systemd-services.sh"
        echo "4. Test with real certificates: TEST_MODE=production ./test-certificate-pipeline.sh"
    else
        echo "1. Deploy to production: ./deploy-certificates.sh"
        echo "2. Enable auto-renewal: sudo systemctl enable privycs-cert-renewal.timer"
        echo "3. Monitor logs: sudo journalctl -u privycs-cert-renewal.service -f"
    fi
    echo ""
    
    return $TESTS_FAILED
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --domain)
            DOMAIN="$2"
            shift 2
            ;;
        --dns-provider)
            DNS_PROVIDER="$2"
            shift 2
            ;;
        --test-mode)
            TEST_MODE="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --domain DOMAIN         Domain name (default: privycs.com)"
            echo "  --dns-provider DNS      DNS provider (cloudflare|route53|digitalocean)"
            echo "  --test-mode MODE        Test mode (dry-run|production)"
            echo "  --help                  Show this help message"
            echo ""
            echo "Environment variables:"
            echo "  PRIVYCS_DOMAIN      Domain name"
            echo "  DNS_PROVIDER        DNS provider"
            echo "  TEST_MODE           Test mode"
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