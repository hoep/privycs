#!/bin/bash

# Privycs PostgreSQL Replication Setup - Bare Metal First
# Master-Slave replication configuration for high availability
# Version: 1.0.0
# ULTRATHINK Compliance: Enterprise-grade database replication

set -euo pipefail

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
CONFIG_DIR="${PROJECT_ROOT}/config"
LOG_DIR="/var/log/privycs"

# PostgreSQL configuration
PG_VERSION="${PG_VERSION:-16}"
PG_DATA_DIR="${PG_DATA_DIR:-/var/lib/postgresql/${PG_VERSION}/main}"
PG_CONFIG_DIR="${PG_CONFIG_DIR:-/etc/postgresql/${PG_VERSION}/main}"
PG_USER="${PG_USER:-postgres}"
REPLICATION_USER="${REPLICATION_USER:-privycs_replicator}"
PRIVYCS_DB_NAME="${PRIVYCS_DB_NAME:-privycs_production}"

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[INFO] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/replication.log"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[SUCCESS] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/replication.log"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[WARNING] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/replication.log"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1" >&2
    [[ -d "$LOG_DIR" ]] && echo "[ERROR] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/replication.log"
}

# Help function
show_help() {
    cat << EOF
Privycs PostgreSQL Replication Setup - Bare Metal First

USAGE:
    $0 <command> [options]

COMMANDS:
    setup-master        Configure master server for replication
    setup-slave <host>  Configure slave server (specify master host)
    create-replica      Create replication slot and user
    start-replication   Start replication process
    stop-replication    Stop replication process
    status             Show replication status
    failover           Promote slave to master (emergency)
    test               Test replication functionality
    monitor            Monitor replication lag continuously

OPTIONS:
    --master-host <host>    Master server hostname/IP
    --slave-host <host>     Slave server hostname/IP
    --repl-user <user>      Replication user (default: privycs_replicator)
    --repl-password <pwd>   Replication password
    --db-name <name>        Database name (default: privycs_production)
    --pg-version <ver>      PostgreSQL version (default: 16)
    --dry-run              Show what would be done without executing
    --verbose              Enable verbose logging
    --help                 Show this help message

EXAMPLES:
    # Setup master server
    $0 setup-master

    # Setup slave server (run on slave machine)
    $0 setup-slave --master-host 10.0.1.100

    # Create replication user and slots
    $0 create-replica --repl-password "secure_password"

    # Check replication status
    $0 status

    # Monitor replication lag
    $0 monitor

    # Emergency failover
    $0 failover --slave-host 10.0.1.101

CONFIGURATION:
    - Master server: Configured for streaming replication
    - Slave server: Hot standby with read-only access
    - Replication method: PostgreSQL streaming replication
    - Authentication: MD5/SCRAM-SHA-256 with secure passwords
    - Monitoring: Real-time lag monitoring and alerts

For more information, visit PostgreSQL replication documentation.
EOF
}

# Check if PostgreSQL is installed and running
check_postgresql() {
    if ! command -v psql &> /dev/null; then
        log_error "PostgreSQL is not installed. Please install PostgreSQL $PG_VERSION first."
        return 1
    fi

    if ! systemctl is-active --quiet postgresql; then
        log_error "PostgreSQL service is not running. Please start PostgreSQL service."
        return 1
    fi

    log_success "PostgreSQL service is running"
    return 0
}

# Generate secure replication password
generate_replication_password() {
    if [[ -z "${REPL_PASSWORD:-}" ]]; then
        REPL_PASSWORD=$(openssl rand -base64 32)
        log_info "Generated secure replication password"
    fi
}

# Setup master server for replication
setup_master() {
    log_info "Setting up PostgreSQL master server for replication..."
    
    check_postgresql || return 1
    generate_replication_password
    
    # Backup original postgresql.conf
    if [[ ! -f "${PG_CONFIG_DIR}/postgresql.conf.backup" ]]; then
        sudo cp "${PG_CONFIG_DIR}/postgresql.conf" "${PG_CONFIG_DIR}/postgresql.conf.backup"
        log_info "Backed up original postgresql.conf"
    fi
    
    # Configure master server
    log_info "Configuring master server settings..."
    
    # Create master configuration
    cat << EOF | sudo tee "${PG_CONFIG_DIR}/postgresql.conf.replication" > /dev/null
# PostgreSQL Master Configuration for Replication
# Generated by Privycs setup script

# Connection settings
listen_addresses = '*'
port = 5432
max_connections = 200

# Replication settings
wal_level = replica
max_wal_senders = 10
max_replication_slots = 10
wal_keep_size = 1GB
synchronous_commit = off

# Archive settings
archive_mode = on
archive_command = 'cp %p /var/lib/postgresql/archive/%f'
archive_timeout = 60

# Performance settings
shared_buffers = 256MB
effective_cache_size = 1GB
maintenance_work_mem = 64MB
checkpoint_completion_target = 0.9
wal_buffers = 16MB
default_statistics_target = 100
random_page_cost = 1.1
effective_io_concurrency = 200

# Logging settings
log_destination = 'syslog,csvlog'
logging_collector = on
log_directory = 'log'
log_filename = 'postgresql-%Y-%m-%d_%H%M%S.log'
log_file_mode = 0600
log_rotation_age = 1d
log_rotation_size = 100MB
log_min_duration_statement = 1000
log_line_prefix = '%t [%p]: [%l-1] user=%u,db=%d,app=%a,client=%h '
log_checkpoints = on
log_connections = on
log_disconnections = on
log_lock_waits = on
log_statement = 'mod'

# Security settings
password_encryption = scram-sha-256
ssl = on
ssl_cert_file = 'server.crt'
ssl_key_file = 'server.key'
ssl_ca_file = 'ca.crt'
EOF
    
    # Append replication config to main config
    sudo cat "${PG_CONFIG_DIR}/postgresql.conf.backup" "${PG_CONFIG_DIR}/postgresql.conf.replication" > "${PG_CONFIG_DIR}/postgresql.conf.tmp"
    sudo mv "${PG_CONFIG_DIR}/postgresql.conf.tmp" "${PG_CONFIG_DIR}/postgresql.conf"
    
    # Configure pg_hba.conf for replication
    log_info "Configuring pg_hba.conf for replication access..."
    
    # Backup original pg_hba.conf
    if [[ ! -f "${PG_CONFIG_DIR}/pg_hba.conf.backup" ]]; then
        sudo cp "${PG_CONFIG_DIR}/pg_hba.conf" "${PG_CONFIG_DIR}/pg_hba.conf.backup"
        log_info "Backed up original pg_hba.conf"
    fi
    
    # Add replication entries
    cat << EOF | sudo tee -a "${PG_CONFIG_DIR}/pg_hba.conf" > /dev/null

# Replication connections
# TYPE  DATABASE        USER                    ADDRESS                 METHOD
host    replication     ${REPLICATION_USER}     ${SLAVE_HOST:-0.0.0.0/0}      scram-sha-256
host    replication     ${REPLICATION_USER}     ::1/128                 scram-sha-256
local   replication     ${REPLICATION_USER}                             scram-sha-256

# Privycs application connections
host    ${PRIVYCS_DB_NAME}    privycs            ${SLAVE_HOST:-0.0.0.0/0}      scram-sha-256
host    ${PRIVYCS_DB_NAME}    privycs            ::1/128                 scram-sha-256
EOF
    
    # Create archive directory
    sudo mkdir -p /var/lib/postgresql/archive
    sudo chown postgres:postgres /var/lib/postgresql/archive
    sudo chmod 700 /var/lib/postgresql/archive
    
    log_success "Master server configuration completed"
    log_info "Please restart PostgreSQL service and run 'create-replica' command"
}

# Create replication user and slot
create_replica() {
    log_info "Creating replication user and slot..."
    
    check_postgresql || return 1
    generate_replication_password
    
    # Create replication user
    log_info "Creating replication user: $REPLICATION_USER"
    
    sudo -u postgres psql << EOF
-- Create replication user
CREATE USER ${REPLICATION_USER} REPLICATION LOGIN CONNECTION LIMIT 5 PASSWORD '${REPL_PASSWORD}';

-- Grant necessary privileges
GRANT CONNECT ON DATABASE ${PRIVYCS_DB_NAME} TO ${REPLICATION_USER};

-- Create replication slot
SELECT pg_create_physical_replication_slot('privycs_replica_slot');

-- Show replication settings
SELECT name, setting FROM pg_settings WHERE name IN ('wal_level', 'max_wal_senders', 'max_replication_slots');
EOF
    
    if [[ $? -eq 0 ]]; then
        log_success "Replication user and slot created successfully"
        log_info "Replication password: $REPL_PASSWORD"
        log_warning "Please save the replication password securely!"
    else
        log_error "Failed to create replication user and slot"
        return 1
    fi
}

# Setup slave server
setup_slave() {
    local MASTER_HOST="$1"
    
    if [[ -z "$MASTER_HOST" ]]; then
        log_error "Master host is required for slave setup"
        return 1
    fi
    
    log_info "Setting up PostgreSQL slave server..."
    log_info "Master host: $MASTER_HOST"
    
    check_postgresql || return 1
    generate_replication_password
    
    # Stop PostgreSQL service
    log_info "Stopping PostgreSQL service..."
    sudo systemctl stop postgresql
    
    # Backup existing data directory
    if [[ -d "$PG_DATA_DIR" ]]; then
        sudo mv "$PG_DATA_DIR" "${PG_DATA_DIR}.backup.$(date +%Y%m%d_%H%M%S)"
        log_info "Backed up existing data directory"
    fi
    
    # Create base backup from master
    log_info "Creating base backup from master server..."
    
    sudo -u postgres pg_basebackup -h "$MASTER_HOST" -D "$PG_DATA_DIR" -U "$REPLICATION_USER" -W -v -P -R
    
    if [[ $? -ne 0 ]]; then
        log_error "Failed to create base backup from master"
        return 1
    fi
    
    # Configure slave server
    log_info "Configuring slave server settings..."
    
    # Create standby.signal file
    sudo -u postgres touch "${PG_DATA_DIR}/standby.signal"
    
    # Configure postgresql.conf for slave
    sudo -u postgres tee "${PG_DATA_DIR}/postgresql.auto.conf" << EOF
# Standby server configuration
primary_conninfo = 'host=${MASTER_HOST} port=5432 user=${REPLICATION_USER} password=${REPL_PASSWORD} application_name=privycs_standby'
primary_slot_name = 'privycs_replica_slot'
hot_standby = on
max_standby_streaming_delay = 30s
max_standby_archive_delay = 60s
hot_standby_feedback = on
EOF
    
    # Set proper permissions
    sudo chown -R postgres:postgres "$PG_DATA_DIR"
    sudo chmod 700 "$PG_DATA_DIR"
    
    # Start PostgreSQL service
    log_info "Starting PostgreSQL service..."
    sudo systemctl start postgresql
    
    if [[ $? -eq 0 ]]; then
        log_success "Slave server setup completed successfully"
        log_info "Slave is now streaming from master: $MASTER_HOST"
    else
        log_error "Failed to start PostgreSQL service on slave"
        return 1
    fi
}

# Start replication
start_replication() {
    log_info "Starting replication process..."
    
    check_postgresql || return 1
    
    # Check if this is master or slave
    if sudo -u postgres psql -t -c "SELECT pg_is_in_recovery();" | grep -q "t"; then
        log_info "This is a slave server - replication should start automatically"
        
        # Start streaming if not already started
        sudo systemctl restart postgresql
        
        sleep 5
        
        # Check replication status
        show_status
    else
        log_info "This is a master server - ensuring replication slots are active"
        
        # Show active replication connections
        sudo -u postgres psql -c "SELECT client_addr, state, sent_lsn, write_lsn, flush_lsn, replay_lsn FROM pg_stat_replication;"
    fi
    
    log_success "Replication process started"
}

# Stop replication
stop_replication() {
    log_warning "Stopping replication process..."
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_info "[DRY RUN] Would stop replication process"
        return 0
    fi
    
    # Check if this is a slave
    if sudo -u postgres psql -t -c "SELECT pg_is_in_recovery();" | grep -q "t"; then
        log_warning "This is a slave server - stopping will break replication!"
        
        read -p "Are you sure you want to stop replication? (yes/no): " -r
        if [[ ! $REPLY =~ ^yes$ ]]; then
            log_info "Operation cancelled"
            return 0
        fi
        
        # Stop PostgreSQL service
        sudo systemctl stop postgresql
        
        # Remove standby.signal to promote to standalone
        sudo rm -f "${PG_DATA_DIR}/standby.signal"
        
        log_warning "Slave has been stopped and promoted to standalone server"
    else
        log_info "This is a master server - stopping PostgreSQL will break replication for all slaves"
        
        read -p "Are you sure you want to stop the master server? (yes/no): " -r
        if [[ ! $REPLY =~ ^yes$ ]]; then
            log_info "Operation cancelled"
            return 0
        fi
        
        sudo systemctl stop postgresql
        log_warning "Master server stopped - all slaves will disconnect"
    fi
    
    log_success "Replication stopped"
}

# Show replication status
show_status() {
    log_info "Checking replication status..."
    
    check_postgresql || return 1
    
    echo "=================="
    echo "REPLICATION STATUS"
    echo "=================="
    
    # Check if this is master or slave
    if sudo -u postgres psql -t -c "SELECT pg_is_in_recovery();" | grep -q "t"; then
        echo "Server Role: SLAVE (Standby)"
        echo
        
        # Show slave status
        echo "Replication Status:"
        sudo -u postgres psql -c "
            SELECT 
                CASE 
                    WHEN pg_is_in_recovery() THEN 'Standby'
                    ELSE 'Master'
                END AS server_status,
                pg_is_wal_replay_paused() AS replay_paused,
                pg_last_wal_receive_lsn() AS receive_lsn,
                pg_last_wal_replay_lsn() AS replay_lsn,
                pg_last_xact_replay_timestamp() AS last_replay_timestamp;
        "
        
        echo
        echo "Replication Lag:"
        sudo -u postgres psql -c "
            SELECT 
                EXTRACT(EPOCH FROM (now() - pg_last_xact_replay_timestamp()))::INT AS lag_seconds,
                pg_size_pretty(pg_wal_lsn_diff(pg_last_wal_receive_lsn(), pg_last_wal_replay_lsn())) AS lag_bytes;
        "
        
    else
        echo "Server Role: MASTER (Primary)"
        echo
        
        # Show master status
        echo "Connected Slaves:"
        sudo -u postgres psql -c "
            SELECT 
                client_addr,
                application_name,
                state,
                sent_lsn,
                write_lsn,
                flush_lsn,
                replay_lsn,
                sync_state
            FROM pg_stat_replication;
        "
        
        echo
        echo "Replication Slots:"
        sudo -u postgres psql -c "
            SELECT 
                slot_name,
                slot_type,
                active,
                wal_status,
                safe_wal_size
            FROM pg_replication_slots;
        "
        
        echo
        echo "WAL Status:"
        sudo -u postgres psql -c "
            SELECT 
                pg_current_wal_lsn() AS current_wal_lsn,
                pg_walfile_name(pg_current_wal_lsn()) AS current_wal_file;
        "
    fi
    
    echo
    echo "PostgreSQL Version:"
    sudo -u postgres psql -c "SELECT version();"
    
    echo
    echo "Database Size:"
    sudo -u postgres psql -c "
        SELECT 
            datname,
            pg_size_pretty(pg_database_size(datname)) AS size
        FROM pg_database 
        WHERE datname = '${PRIVYCS_DB_NAME}';
    "
}

# Emergency failover
failover() {
    log_warning "EMERGENCY FAILOVER: Promoting slave to master"
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_info "[DRY RUN] Would perform emergency failover"
        return 0
    fi
    
    # Check if this is a slave
    if ! sudo -u postgres psql -t -c "SELECT pg_is_in_recovery();" | grep -q "t"; then
        log_error "This server is not a slave - failover not applicable"
        return 1
    fi
    
    log_warning "This will promote the slave to master and break replication!"
    read -p "Are you sure you want to proceed with failover? (yes/no): " -r
    if [[ ! $REPLY =~ ^yes$ ]]; then
        log_info "Failover cancelled"
        return 0
    fi
    
    read -p "Type 'PROMOTE TO MASTER' to confirm: " -r
    if [[ "$REPLY" != "PROMOTE TO MASTER" ]]; then
        log_info "Failover cancelled - confirmation text mismatch"
        return 0
    fi
    
    # Promote slave to master
    log_info "Promoting slave to master..."
    
    sudo -u postgres psql -c "SELECT pg_promote();"
    
    if [[ $? -eq 0 ]]; then
        # Remove standby.signal file
        sudo rm -f "${PG_DATA_DIR}/standby.signal"
        
        # Restart PostgreSQL to complete promotion
        sudo systemctl restart postgresql
        
        sleep 5
        
        log_success "Slave promoted to master successfully"
        log_warning "Please update application configurations to point to this server"
        log_warning "Please setup new slaves if high availability is required"
        
        # Show new master status
        show_status
    else
        log_error "Failed to promote slave to master"
        return 1
    fi
}

# Test replication functionality
test_replication() {
    log_info "Testing replication functionality..."
    
    check_postgresql || return 1
    
    if sudo -u postgres psql -t -c "SELECT pg_is_in_recovery();" | grep -q "t"; then
        log_error "This is a slave server - tests must be run from master"
        return 1
    fi
    
    # Create test table and data
    log_info "Creating test data on master..."
    
    sudo -u postgres psql -d "$PRIVYCS_DB_NAME" << EOF
-- Create test table for replication testing
CREATE TABLE IF NOT EXISTS replication_test (
    id SERIAL PRIMARY KEY,
    test_data TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Insert test data
INSERT INTO replication_test (test_data) VALUES 
    ('Replication test 1 - $(date)'),
    ('Replication test 2 - $(date)'),
    ('Replication test 3 - $(date)');

-- Show inserted data
SELECT COUNT(*) as test_rows FROM replication_test WHERE test_data LIKE 'Replication test%';
EOF
    
    log_info "Test data created on master"
    log_info "Please verify the data appears on slave servers within a few seconds"
    
    # Show replication lag
    show_status
}

# Monitor replication continuously
monitor_replication() {
    log_info "Starting continuous replication monitoring..."
    log_info "Press Ctrl+C to stop monitoring"
    
    while true; do
        clear
        echo "Privycs Replication Monitor - $(date)"
        echo "========================================"
        
        if sudo -u postgres psql -t -c "SELECT pg_is_in_recovery();" | grep -q "t"; then
            # Slave monitoring
            echo "Mode: SLAVE MONITORING"
            echo
            
            sudo -u postgres psql -c "
                SELECT 
                    'Lag (seconds)' AS metric,
                    COALESCE(EXTRACT(EPOCH FROM (now() - pg_last_xact_replay_timestamp()))::INT, 0) AS value
                UNION ALL
                SELECT 
                    'Lag (bytes)' AS metric,
                    COALESCE(pg_wal_lsn_diff(pg_last_wal_receive_lsn(), pg_last_wal_replay_lsn())::BIGINT, 0) AS value
                UNION ALL
                SELECT 
                    'Last Replay' AS metric,
                    EXTRACT(EPOCH FROM (now() - COALESCE(pg_last_xact_replay_timestamp(), now())))::INT AS value;
            " -t
            
        else
            # Master monitoring
            echo "Mode: MASTER MONITORING"
            echo
            
            echo "Active Slaves:"
            sudo -u postgres psql -c "
                SELECT 
                    client_addr,
                    application_name,
                    state,
                    pg_wal_lsn_diff(sent_lsn, flush_lsn) AS lag_bytes
                FROM pg_stat_replication;
            " -t
        fi
        
        sleep 5
    done
}

# Parse command line arguments
parse_args() {
    COMMAND=""
    MASTER_HOST=""
    SLAVE_HOST=""
    REPL_PASSWORD=""
    DRY_RUN="false"
    VERBOSE="false"
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            --master-host)
                MASTER_HOST="$2"
                shift 2
                ;;
            --slave-host)
                SLAVE_HOST="$2"
                shift 2
                ;;
            --repl-user)
                REPLICATION_USER="$2"
                shift 2
                ;;
            --repl-password)
                REPL_PASSWORD="$2"
                shift 2
                ;;
            --db-name)
                PRIVYCS_DB_NAME="$2"
                shift 2
                ;;
            --pg-version)
                PG_VERSION="$2"
                PG_DATA_DIR="/var/lib/postgresql/${PG_VERSION}/main"
                PG_CONFIG_DIR="/etc/postgresql/${PG_VERSION}/main"
                shift 2
                ;;
            --dry-run)
                DRY_RUN="true"
                shift
                ;;
            --verbose)
                VERBOSE="true"
                shift
                ;;
            --help)
                show_help
                exit 0
                ;;
            *)
                if [[ -z "$COMMAND" ]]; then
                    COMMAND="$1"
                else
                    COMMAND_ARGS+=("$1")
                fi
                shift
                ;;
        esac
    done
}

# Main function
main() {
    # Initialize command args array
    COMMAND_ARGS=()
    
    # Parse arguments
    parse_args "$@"
    
    if [[ -z "$COMMAND" ]]; then
        show_help
        exit 1
    fi
    
    # Setup logging directory
    if [[ ! -d "$LOG_DIR" ]]; then
        sudo mkdir -p "$LOG_DIR"
        sudo chown "$(whoami)" "$LOG_DIR"
    fi
    
    # Execute command
    case "$COMMAND" in
        setup-master)
            setup_master
            ;;
        setup-slave)
            setup_slave "${COMMAND_ARGS[0]:-$MASTER_HOST}"
            ;;
        create-replica)
            create_replica
            ;;
        start-replication)
            start_replication
            ;;
        stop-replication)
            stop_replication
            ;;
        status)
            show_status
            ;;
        failover)
            failover
            ;;
        test)
            test_replication
            ;;
        monitor)
            monitor_replication
            ;;
        *)
            log_error "Unknown command: $COMMAND"
            show_help
            exit 1
            ;;
    esac
}

# Run main function with all arguments
main "$@"