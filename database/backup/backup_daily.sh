#!/bin/bash
# =============================================================================
# Privycs Database Backup Script - Daily Automated Backup
# Bare Metal Backup Solution with Rotation and Compression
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
BACKUP_DIR="/var/backups/privycs"
BACKUP_RETENTION_DAYS=30
LOG_FILE="/var/log/privycs/backup.log"
NOTIFICATION_EMAIL=""

# Load configuration if exists
CONFIG_FILE="/etc/privycs/backup.conf"
if [[ -f "$CONFIG_FILE" ]]; then
    source "$CONFIG_FILE"
fi

# Function to print colored output with logging
log_message() {
    local level=$1
    local message=$2
    local timestamp=$(date '+%Y-%m-%d %H:%M:%S')
    
    case $level in
        "INFO")
            echo -e "${BLUE}[INFO]${NC} $message"
            echo "[$timestamp] [INFO] $message" >> "$LOG_FILE"
            ;;
        "SUCCESS")
            echo -e "${GREEN}[SUCCESS]${NC} $message"
            echo "[$timestamp] [SUCCESS] $message" >> "$LOG_FILE"
            ;;
        "WARNING")
            echo -e "${YELLOW}[WARNING]${NC} $message"
            echo "[$timestamp] [WARNING] $message" >> "$LOG_FILE"
            ;;
        "ERROR")
            echo -e "${RED}[ERROR]${NC} $message"
            echo "[$timestamp] [ERROR] $message" >> "$LOG_FILE"
            ;;
    esac
}

# Function to send notification
send_notification() {
    local subject=$1
    local message=$2
    
    if [[ -n "$NOTIFICATION_EMAIL" ]] && command -v mail >/dev/null 2>&1; then
        echo "$message" | mail -s "$subject" "$NOTIFICATION_EMAIL"
    fi
    
    # Also log to syslog
    logger -t "privycs-backup" "$subject: $message"
}

# Function to setup directories and logging
setup_environment() {
    log_message "INFO" "Setting up backup environment..."
    
    # Create backup directory
    if [[ ! -d "$BACKUP_DIR" ]]; then
        sudo mkdir -p "$BACKUP_DIR"
        sudo chown postgres:postgres "$BACKUP_DIR"
        sudo chmod 755 "$BACKUP_DIR"
        log_message "INFO" "Created backup directory: $BACKUP_DIR"
    fi
    
    # Create log directory
    local log_dir=$(dirname "$LOG_FILE")
    if [[ ! -d "$log_dir" ]]; then
        sudo mkdir -p "$log_dir"
        sudo chmod 755 "$log_dir"
    fi
    
    # Ensure log file exists and is writable
    if [[ ! -f "$LOG_FILE" ]]; then
        sudo touch "$LOG_FILE"
        sudo chmod 664 "$LOG_FILE"
    fi
}

# Function to load database credentials
load_credentials() {
    if [[ -f ~/.privycs_db_credentials ]]; then
        DB_PASSWORD=$(grep "Database Password:" ~/.privycs_db_credentials | cut -d' ' -f3)
        log_message "INFO" "Loaded database credentials"
    else
        log_message "ERROR" "Database credentials not found at ~/.privycs_db_credentials"
        return 1
    fi
}

# Function to test database connection
test_database_connection() {
    log_message "INFO" "Testing database connection..."
    
    export PGPASSWORD="$DB_PASSWORD"
    if pg_isready -h localhost -p 5432 -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1; then
        log_message "SUCCESS" "Database connection test successful"
        return 0
    else
        log_message "ERROR" "Database connection test failed"
        return 1
    fi
}

# Function to create full database backup
create_full_backup() {
    local backup_date=$(date '+%Y%m%d_%H%M%S')
    local backup_file="$BACKUP_DIR/privycs_full_$backup_date.sql"
    local compressed_backup="$backup_file.gz"
    
    log_message "INFO" "Starting full database backup..."
    log_message "INFO" "Backup file: $compressed_backup"
    
    export PGPASSWORD="$DB_PASSWORD"
    
    # Create backup with custom format for better performance and features
    if pg_dump -h localhost -p 5432 -U "$DB_USER" \
        --verbose \
        --format=custom \
        --no-owner \
        --no-privileges \
        --compress=9 \
        --file="$backup_file.custom" \
        "$DB_NAME" 2>/dev/null; then
        
        log_message "SUCCESS" "Custom format backup created successfully"
        
        # Also create SQL backup for easier inspection
        if pg_dump -h localhost -p 5432 -U "$DB_USER" \
            --verbose \
            --format=plain \
            --no-owner \
            --no-privileges \
            --inserts \
            "$DB_NAME" 2>/dev/null | gzip > "$compressed_backup"; then
            
            log_message "SUCCESS" "SQL backup created and compressed successfully"
            
            # Get backup size
            local backup_size=$(du -h "$compressed_backup" | cut -f1)
            local custom_size=$(du -h "$backup_file.custom" | cut -f1)
            
            log_message "INFO" "Backup sizes - SQL: $backup_size, Custom: $custom_size"
            
            # Verify backup integrity
            if verify_backup "$backup_file.custom"; then
                log_message "SUCCESS" "Backup verification successful"
                
                # Update latest backup symlink
                ln -sf "$compressed_backup" "$BACKUP_DIR/privycs_latest.sql.gz"
                ln -sf "$backup_file.custom" "$BACKUP_DIR/privycs_latest.custom"
                
                return 0
            else
                log_message "ERROR" "Backup verification failed"
                return 1
            fi
        else
            log_message "ERROR" "SQL backup creation failed"
            return 1
        fi
    else
        log_message "ERROR" "Custom backup creation failed"
        return 1
    fi
}

# Function to verify backup integrity
verify_backup() {
    local backup_file=$1
    
    log_message "INFO" "Verifying backup integrity..."
    
    # Use pg_restore to verify the backup without actually restoring
    if pg_restore --list "$backup_file" >/dev/null 2>&1; then
        log_message "SUCCESS" "Backup integrity verification passed"
        return 0
    else
        log_message "ERROR" "Backup integrity verification failed"
        return 1
    fi
}

# Function to cleanup old backups
cleanup_old_backups() {
    log_message "INFO" "Cleaning up backups older than $BACKUP_RETENTION_DAYS days..."
    
    local deleted_count=0
    
    # Find and delete old backup files
    while IFS= read -r -d '' file; do
        rm "$file"
        ((deleted_count++))
        log_message "INFO" "Deleted old backup: $(basename "$file")"
    done < <(find "$BACKUP_DIR" -name "privycs_full_*.sql.gz" -type f -mtime +$BACKUP_RETENTION_DAYS -print0 2>/dev/null)
    
    # Also cleanup custom format backups
    while IFS= read -r -d '' file; do
        rm "$file"
        ((deleted_count++))
        log_message "INFO" "Deleted old backup: $(basename "$file")"
    done < <(find "$BACKUP_DIR" -name "privycs_full_*.custom" -type f -mtime +$BACKUP_RETENTION_DAYS -print0 2>/dev/null)
    
    if [[ $deleted_count -gt 0 ]]; then
        log_message "SUCCESS" "Cleaned up $deleted_count old backup files"
    else
        log_message "INFO" "No old backups to clean up"
    fi
}

# Function to generate backup report
generate_backup_report() {
    local backup_status=$1
    local start_time=$2
    local end_time=$3
    
    local duration=$((end_time - start_time))
    local backup_count=$(find "$BACKUP_DIR" -name "privycs_full_*.sql.gz" -type f | wc -l)
    local total_size=$(du -sh "$BACKUP_DIR" | cut -f1)
    
    local report="Privycs Database Backup Report
========================

Date: $(date '+%Y-%m-%d %H:%M:%S')
Status: $backup_status
Duration: ${duration} seconds
Total Backups: $backup_count
Total Size: $total_size
Retention: $BACKUP_RETENTION_DAYS days

Backup Directory: $BACKUP_DIR
Log File: $LOG_FILE"

    echo "$report"
    log_message "INFO" "Backup completed in ${duration} seconds"
    
    if [[ "$backup_status" == "SUCCESS" ]]; then
        send_notification "Privycs Backup Successful" "$report"
    else
        send_notification "Privycs Backup FAILED" "$report"
    fi
}

# Main backup function
main() {
    local start_time=$(date +%s)
    local backup_status="FAILED"
    
    log_message "INFO" "=== Privycs Database Backup Started ==="
    
    # Setup environment
    if ! setup_environment; then
        log_message "ERROR" "Environment setup failed"
        exit 1
    fi
    
    # Load credentials
    if ! load_credentials; then
        log_message "ERROR" "Failed to load database credentials"
        exit 1
    fi
    
    # Test database connection
    if ! test_database_connection; then
        log_message "ERROR" "Database connection failed"
        exit 1
    fi
    
    # Create backup
    if create_full_backup; then
        log_message "SUCCESS" "Database backup completed successfully"
        backup_status="SUCCESS"
    else
        log_message "ERROR" "Database backup failed"
        exit 1
    fi
    
    # Cleanup old backups
    cleanup_old_backups
    
    local end_time=$(date +%s)
    generate_backup_report "$backup_status" "$start_time" "$end_time"
    
    log_message "INFO" "=== Privycs Database Backup Completed ==="
}

# Handle script arguments
case "${1:-}" in
    --test)
        log_message "INFO" "Running backup test..."
        load_credentials
        test_database_connection
        log_message "SUCCESS" "Backup test completed successfully"
        ;;
    --cleanup)
        log_message "INFO" "Running cleanup only..."
        setup_environment
        cleanup_old_backups
        ;;
    --verify)
        if [[ -n "${2:-}" && -f "$2" ]]; then
            verify_backup "$2"
        else
            log_message "ERROR" "Please provide backup file path for verification"
            exit 1
        fi
        ;;
    *)
        main
        ;;
esac