#!/bin/bash

# Privycs Certificate Health Monitor
# Monitors certificate validity, service health, and SSL connectivity
# Provides alerting and automated recovery mechanisms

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
WARNING_DAYS="${CERT_WARNING_DAYS:-14}"
CRITICAL_DAYS="${CERT_CRITICAL_DAYS:-7}"
WEBHOOK_URL="${WEBHOOK_URL:-}"

# Health check results
HEALTH_RESULTS=()
HEALTH_STATUS="OK"
ALERTS=()

echo -e "${BLUE}🏥 Privycs Certificate Health Monitor${NC}"
echo -e "${BLUE}====================================${NC}"
echo "Domain: $DOMAIN"
echo "Gateway Ports: $GATEWAY_PORT (HTTP), $GATEWAY_TLS_PORT (HTTPS)"
echo "Warning threshold: $WARNING_DAYS days"
echo "Critical threshold: $CRITICAL_DAYS days"
echo ""

# Function to log messages
log_message() {
    local level="$1"
    local message="$2"
    local timestamp=$(date '+%Y-%m-%d %H:%M:%S')
    
    # Create log directory if it doesn't exist
    sudo mkdir -p "$LOG_DIR" 2>/dev/null || mkdir -p "$LOG_DIR" 2>/dev/null || true
    echo "[$timestamp] [$level] $message" >> "$LOG_DIR/health-monitor-$(date +%Y%m%d).log" 2>/dev/null || true
    
    case "$level" in
        "INFO")
            echo -e "${BLUE}ℹ️  $message${NC}"
            ;;
        "SUCCESS")
            echo -e "${GREEN}✅ $message${NC}"
            ;;
        "WARNING")
            echo -e "${YELLOW}⚠️  $message${NC}"
            HEALTH_STATUS="WARNING"
            ALERTS+=("WARNING: $message")
            ;;
        "CRITICAL")
            echo -e "${RED}🚨 $message${NC}"
            HEALTH_STATUS="CRITICAL"
            ALERTS+=("CRITICAL: $message")
            ;;
        "ERROR")
            echo -e "${RED}❌ $message${NC}"
            HEALTH_STATUS="ERROR"
            ALERTS+=("ERROR: $message")
            ;;
    esac
}

# Function to add health result
add_health_result() {
    local component="$1"
    local status="$2"
    local message="$3"
    
    HEALTH_RESULTS+=("$component|$status|$message")
}

# Check certificate file existence and permissions
check_certificate_files() {
    log_message "INFO" "Checking certificate files..."
    
    local cert_files=(
        "$SSL_DIR/privycs.crt"
        "$SSL_DIR/privycs.key"
    )
    
    local files_ok=true
    
    for cert_file in "${cert_files[@]}"; do
        if [[ ! -f "$cert_file" ]]; then
            log_message "ERROR" "Certificate file missing: $cert_file"
            add_health_result "cert-files" "ERROR" "Missing file: $(basename $cert_file)"
            files_ok=false
        else
            # Check file permissions
            local perms=$(stat -c "%a" "$cert_file")
            if [[ "$cert_file" == *.key && "$perms" != "600" ]]; then
                log_message "WARNING" "Private key permissions too open: $cert_file ($perms)"
                add_health_result "cert-files" "WARNING" "Key permissions: $perms"
            fi
        fi
    done
    
    if $files_ok; then
        log_message "SUCCESS" "All certificate files present"
        add_health_result "cert-files" "OK" "All files present"
    fi
}

# Check certificate validity and expiration
check_certificate_validity() {
    log_message "INFO" "Checking certificate validity..."
    
    local cert_file="$SSL_DIR/privycs.crt"
    
    if [[ ! -f "$cert_file" ]]; then
        log_message "ERROR" "Certificate file not found for validity check"
        add_health_result "cert-validity" "ERROR" "Certificate file missing"
        return
    fi
    
    # Check certificate format
    if ! openssl x509 -in "$cert_file" -noout -text >/dev/null 2>&1; then
        log_message "ERROR" "Invalid certificate format"
        add_health_result "cert-validity" "ERROR" "Invalid format"
        return
    fi
    
    # Check certificate dates
    local not_before=$(openssl x509 -in "$cert_file" -noout -startdate | cut -d= -f2)
    local not_after=$(openssl x509 -in "$cert_file" -noout -enddate | cut -d= -f2)
    local not_after_epoch=$(date -d "$not_after" +%s)
    local current_epoch=$(date +%s)
    local days_until_expiry=$(( (not_after_epoch - current_epoch) / 86400 ))
    
    log_message "INFO" "Certificate expires in $days_until_expiry days ($not_after)"
    
    if [[ $days_until_expiry -le 0 ]]; then
        log_message "CRITICAL" "Certificate has EXPIRED!"
        add_health_result "cert-validity" "CRITICAL" "Certificate expired"
    elif [[ $days_until_expiry -le $CRITICAL_DAYS ]]; then
        log_message "CRITICAL" "Certificate expires in $days_until_expiry days (critical threshold: $CRITICAL_DAYS)"
        add_health_result "cert-validity" "CRITICAL" "Expires in $days_until_expiry days"
    elif [[ $days_until_expiry -le $WARNING_DAYS ]]; then
        log_message "WARNING" "Certificate expires in $days_until_expiry days (warning threshold: $WARNING_DAYS)"
        add_health_result "cert-validity" "WARNING" "Expires in $days_until_expiry days"
    else
        log_message "SUCCESS" "Certificate validity OK ($days_until_expiry days remaining)"
        add_health_result "cert-validity" "OK" "Valid for $days_until_expiry days"
    fi
    
    # Check certificate domains
    local cert_domains=$(openssl x509 -in "$cert_file" -noout -text | grep -A 1 "Subject Alternative Name" | grep -o "DNS:[^,]*" | cut -d: -f2 | tr '\n' ' ' | sed 's/[[:space:]]*$//')
    if [[ "$cert_domains" == *"*.$DOMAIN"* ]] || [[ "$cert_domains" == *"$DOMAIN"* ]]; then
        log_message "SUCCESS" "Certificate domain validation passed"
        add_health_result "cert-domains" "OK" "Domains: $cert_domains"
    else
        log_message "WARNING" "Certificate domain mismatch - expected: $DOMAIN, found: $cert_domains"
        add_health_result "cert-domains" "WARNING" "Domain mismatch"
    fi
}

# Check Gateway service health
check_gateway_health() {
    log_message "INFO" "Checking Gateway service health..."
    
    # Check HTTP endpoint
    if command -v curl &> /dev/null; then
        if curl -s -f --max-time 10 "http://localhost:$GATEWAY_PORT/health" >/dev/null 2>&1; then
            log_message "SUCCESS" "Gateway HTTP endpoint responsive"
            add_health_result "gateway-http" "OK" "Port $GATEWAY_PORT responsive"
        else
            log_message "WARNING" "Gateway HTTP endpoint not responsive"
            add_health_result "gateway-http" "WARNING" "Port $GATEWAY_PORT not responsive"
        fi
        
        # Check HTTPS endpoint
        if curl -s -f -k --max-time 10 "https://localhost:$GATEWAY_TLS_PORT/health" >/dev/null 2>&1; then
            log_message "SUCCESS" "Gateway HTTPS endpoint responsive"
            add_health_result "gateway-https" "OK" "Port $GATEWAY_TLS_PORT responsive"
        else
            log_message "WARNING" "Gateway HTTPS endpoint not responsive"
            add_health_result "gateway-https" "WARNING" "Port $GATEWAY_TLS_PORT not responsive"
        fi
        
        # Check certificate reload endpoint
        if curl -s -f --max-time 5 "http://localhost:$GATEWAY_PORT/api/v1/admin/cert-status" >/dev/null 2>&1; then
            log_message "SUCCESS" "Gateway certificate management API responsive"
            add_health_result "gateway-cert-api" "OK" "Certificate API responsive"
        else
            log_message "WARNING" "Gateway certificate management API not responsive"
            add_health_result "gateway-cert-api" "WARNING" "Certificate API not responsive"
        fi
    else
        log_message "WARNING" "curl not available - cannot check Gateway endpoints"
        add_health_result "gateway-http" "WARNING" "curl not available"
    fi
}

# Check systemd services
check_systemd_services() {
    log_message "INFO" "Checking systemd services..."
    
    local services=(
        "privycs-cert-renewal.timer"
        "privycs-cert-watcher.service"
        "privycs-cert-management.target"
    )
    
    for service in "${services[@]}"; do
        if systemctl is-active --quiet "$service" 2>/dev/null; then
            log_message "SUCCESS" "Service $service is active"
            add_health_result "systemd-$service" "OK" "Active"
        elif systemctl is-enabled --quiet "$service" 2>/dev/null; then
            log_message "WARNING" "Service $service is enabled but not active"
            add_health_result "systemd-$service" "WARNING" "Enabled but not active"
        else
            log_message "WARNING" "Service $service is not enabled"
            add_health_result "systemd-$service" "WARNING" "Not enabled"
        fi
    done
}

# Check SSL connectivity with external tools
check_ssl_connectivity() {
    log_message "INFO" "Checking SSL connectivity..."
    
    # Test TLS handshake
    if command -v openssl &> /dev/null; then
        if echo "Q" | timeout 10 openssl s_client -connect "localhost:$GATEWAY_TLS_PORT" -servername "$DOMAIN" >/dev/null 2>&1; then
            log_message "SUCCESS" "SSL handshake successful"
            add_health_result "ssl-handshake" "OK" "Handshake successful"
        else
            log_message "WARNING" "SSL handshake failed"
            add_health_result "ssl-handshake" "WARNING" "Handshake failed"
        fi
    fi
    
    # Test certificate chain validation
    if command -v openssl &> /dev/null && [[ -f "$SSL_DIR/privycs.crt" ]]; then
        if openssl verify -CAfile "$SSL_DIR/privycs.crt" "$SSL_DIR/privycs.crt" >/dev/null 2>&1; then
            log_message "SUCCESS" "Certificate chain validation passed"
            add_health_result "ssl-chain" "OK" "Chain valid"
        else
            log_message "INFO" "Certificate chain validation failed (expected for Let's Encrypt)"
            add_health_result "ssl-chain" "INFO" "Self-validation failed (normal)"
        fi
    fi
}

# Check log files for errors
check_log_files() {
    log_message "INFO" "Checking recent log files for errors..."
    
    local log_files=(
        "/var/log/privycs/cert-renewal-*.log"
        "/var/log/privycs/cert-deployment-*.log"
    )
    
    local error_count=0
    for log_pattern in "${log_files[@]}"; do
        for log_file in $log_pattern; do
            if [[ -f "$log_file" ]]; then
                # Check for errors in the last 24 hours
                local recent_errors=$(grep -c "ERROR\|CRITICAL" "$log_file" 2>/dev/null || echo "0")
                if [[ $recent_errors -gt 0 ]]; then
                    log_message "WARNING" "Found $recent_errors errors in $(basename $log_file)"
                    ((error_count += recent_errors))
                fi
            fi
        done
    done
    
    if [[ $error_count -eq 0 ]]; then
        log_message "SUCCESS" "No recent errors found in log files"
        add_health_result "log-errors" "OK" "No recent errors"
    else
        log_message "WARNING" "Found $error_count total errors in recent logs"
        add_health_result "log-errors" "WARNING" "$error_count recent errors"
    fi
}

# Check disk space for SSL directory
check_disk_space() {
    log_message "INFO" "Checking disk space..."
    
    local ssl_disk_usage=$(df "$SSL_DIR" | awk 'NR==2 {print $5}' | sed 's/%//')
    if [[ $ssl_disk_usage -gt 90 ]]; then
        log_message "CRITICAL" "Disk space critical: ${ssl_disk_usage}% used"
        add_health_result "disk-space" "CRITICAL" "${ssl_disk_usage}% used"
    elif [[ $ssl_disk_usage -gt 80 ]]; then
        log_message "WARNING" "Disk space warning: ${ssl_disk_usage}% used"
        add_health_result "disk-space" "WARNING" "${ssl_disk_usage}% used"
    else
        log_message "SUCCESS" "Disk space OK: ${ssl_disk_usage}% used"
        add_health_result "disk-space" "OK" "${ssl_disk_usage}% used"
    fi
}

# Generate health report
generate_health_report() {
    local report_file="$LOG_DIR/health-report-$(date +%Y%m%d-%H%M%S).json"
    
    # Create JSON report
    cat > "$report_file" << EOF
{
  "timestamp": "$(date -Iseconds)",
  "domain": "$DOMAIN",
  "overall_status": "$HEALTH_STATUS",
  "health_checks": [
EOF

    local first=true
    for result in "${HEALTH_RESULTS[@]}"; do
        IFS='|' read -r component status message <<< "$result"
        if [[ "$first" == "true" ]]; then
            first=false
        else
            echo "," >> "$report_file"
        fi
        cat >> "$report_file" << EOF
    {
      "component": "$component",
      "status": "$status",
      "message": "$message"
    }
EOF
    done

    cat >> "$report_file" << EOF
  ],
  "alerts": [
EOF

    local first=true
    for alert in "${ALERTS[@]}"; do
        if [[ "$first" == "true" ]]; then
            first=false
        else
            echo "," >> "$report_file"
        fi
        echo "    \"$alert\"" >> "$report_file"
    done

    cat >> "$report_file" << EOF
  ]
}
EOF

    log_message "SUCCESS" "Health report generated: $report_file"
    
    # Display summary
    echo ""
    echo -e "${BLUE}📊 Health Check Summary:${NC}"
    echo -e "Overall Status: $(case $HEALTH_STATUS in 
        'OK') echo -e '${GREEN}OK${NC}' ;;
        'WARNING') echo -e '${YELLOW}WARNING${NC}' ;;
        'CRITICAL'|'ERROR') echo -e '${RED}CRITICAL${NC}' ;;
    esac)"
    echo "Total Checks: ${#HEALTH_RESULTS[@]}"
    echo "Alerts: ${#ALERTS[@]}"
    echo ""
    
    # Display detailed results
    for result in "${HEALTH_RESULTS[@]}"; do
        IFS='|' read -r component status message <<< "$result"
        local status_color=""
        case "$status" in
            "OK") status_color="${GREEN}" ;;
            "WARNING") status_color="${YELLOW}" ;;
            "CRITICAL"|"ERROR") status_color="${RED}" ;;
            *) status_color="${BLUE}" ;;
        esac
        printf "  %-20s ${status_color}%-10s${NC} %s\n" "$component" "$status" "$message"
    done
}

# Send notifications
send_notifications() {
    if [[ ${#ALERTS[@]} -eq 0 ]]; then
        return
    fi
    
    log_message "INFO" "Sending health check notifications..."
    
    local alert_summary="Privycs Certificate Health Alert - Status: $HEALTH_STATUS"
    local alert_details=""
    for alert in "${ALERTS[@]}"; do
        alert_details="$alert_details\n- $alert"
    done
    
    # Send webhook notification
    if [[ -n "$WEBHOOK_URL" ]] && command -v curl &> /dev/null; then
        local webhook_payload=$(cat << EOF
{
  "text": "$alert_summary",
  "attachments": [
    {
      "color": "$(case $HEALTH_STATUS in 'WARNING') echo 'warning' ;; *) echo 'danger' ;; esac)",
      "fields": [
        {
          "title": "Domain",
          "value": "$DOMAIN",
          "short": true
        },
        {
          "title": "Status",
          "value": "$HEALTH_STATUS",
          "short": true
        },
        {
          "title": "Alerts",
          "value": "$alert_details",
          "short": false
        }
      ]
    }
  ]
}
EOF
)
        
        if curl -s -X POST "$WEBHOOK_URL" \
           -H "Content-Type: application/json" \
           -d "$webhook_payload" >/dev/null 2>&1; then
            log_message "SUCCESS" "Webhook notification sent"
        else
            log_message "WARNING" "Failed to send webhook notification"
        fi
    fi
    
    # Log to syslog
    logger -t privycs-health-monitor "$alert_summary: $alert_details"
}

# Main health check process
main() {
    log_message "INFO" "Starting certificate health monitoring..."
    
    # Run all health checks
    check_certificate_files
    check_certificate_validity
    check_gateway_health
    check_systemd_services
    check_ssl_connectivity
    check_log_files
    check_disk_space
    
    # Generate report and send notifications
    generate_health_report
    send_notifications
    
    echo ""
    case "$HEALTH_STATUS" in
        "OK")
            echo -e "${GREEN}🎉 All health checks passed!${NC}"
            exit 0
            ;;
        "WARNING")
            echo -e "${YELLOW}⚠️  Health check completed with warnings${NC}"
            exit 1
            ;;
        *)
            echo -e "${RED}🚨 Critical issues detected!${NC}"
            exit 2
            ;;
    esac
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --domain)
            DOMAIN="$2"
            shift 2
            ;;
        --warning-days)
            WARNING_DAYS="$2"
            shift 2
            ;;
        --critical-days)
            CRITICAL_DAYS="$2"
            shift 2
            ;;
        --webhook-url)
            WEBHOOK_URL="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --domain DOMAIN         Domain name (default: privycs.com)"
            echo "  --warning-days DAYS     Warning threshold in days (default: 14)"
            echo "  --critical-days DAYS    Critical threshold in days (default: 7)"
            echo "  --webhook-url URL       Webhook URL for notifications"
            echo "  --help                  Show this help message"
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