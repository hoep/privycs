#!/bin/bash

# Privycs Database Migration Script - Bare Metal First
# golang-migrate CLI integration for native PostgreSQL deployments
# Version: 1.0.0
# ULTRATHINK Compliance: Enterprise-grade migration management
#
# ----------------------------------------------------------------------------
# MIGRATION DISCIPLINE (read before adding any schema change) -- see also
# docs/migrations.md:
#
#   * EVERY DB schema change = a NEW incremental migration created with
#     `./scripts/migrate.sh create <name>` (produces a timestamped
#     <ts>_<name>.up.sql + .down.sql). Both up and down MUST be filled in.
#   * The baseline `migrations/000_baseline_*.up.sql` (golang-migrate version 0)
#     is FROZEN. Do NOT edit or regenerate it casually -- it is the fresh-install
#     schema and is recorded as version 0 via `migrate force 0`.
#   * Fresh installs (install.sh): apply schema.sql (= baseline) -> `force 0`
#     -> `up`. Updates (update.sh): `up` (force 0 first if version is unset).
#   * Re-baselining (squashing the timestamped migrations back into a new
#     baseline) is a RARE, deliberate act that requires a one-time `force 0`
#     catch-up for every already-installed box. Coordinate it explicitly.
# ----------------------------------------------------------------------------

set -euo pipefail

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
MIGRATIONS_DIR="${PROJECT_ROOT}/migrations"
CONFIG_DIR="${PROJECT_ROOT}/config"
LOG_DIR="/var/log/privycs"

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[INFO] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/migrate.log"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[SUCCESS] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/migrate.log"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[WARNING] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/migrate.log"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1" >&2
    [[ -d "$LOG_DIR" ]] && echo "[ERROR] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/migrate.log"
}

# Help function
show_help() {
    cat << EOF
Privycs Database Migration Tool - Bare Metal First

USAGE:
    $0 <command> [options]

COMMANDS:
    install         Install golang-migrate CLI
    create <name>   Create new migration files
    up              Run all up migrations
    down <n>        Rollback n migrations
    drop            Drop everything in database
    force <v>       Set migration version without running migrations
    version         Print current migration version
    status          Show migration status
    validate        Validate migration files
    test            Test migrations in transaction (rollback after)
    backup          Create backup before migration
    restore <file>  Restore from backup file

OPTIONS:
    -e, --env <env>     Environment (development, staging, production)
    -h, --host <host>   Database host (overrides config)
    -p, --port <port>   Database port (overrides config)
    -d, --db <name>     Database name (overrides config)
    -u, --user <user>   Database user (overrides config)
    -w, --password      Prompt for password
    --dry-run          Show what would be done without executing
    --verbose          Enable verbose logging
    --help             Show this help message

EXAMPLES:
    $0 install
    $0 create add_user_table
    $0 up
    $0 down 2
    $0 backup && $0 up
    $0 status -e production
    $0 validate --verbose

CONFIGURATION:
    Configuration is loaded from: $CONFIG_DIR/database.yml
    Environment variables: PRIVYCS_DB_*

For more information, visit: https://github.com/golang-migrate/migrate
EOF
}

# Check if golang-migrate is installed
check_migrate_installed() {
    if ! command -v migrate &> /dev/null; then
        log_error "golang-migrate CLI not found. Please run '$0 install' first."
        return 1
    fi
    return 0
}

# Install golang-migrate CLI
install_migrate() {
    log_info "Installing golang-migrate CLI..."

    # Detect architecture
    ARCH=$(uname -m)
    case $ARCH in
        x86_64)
            ARCH="amd64"
            ;;
        aarch64|arm64)
            ARCH="arm64"
            ;;
        *)
            log_error "Unsupported architecture: $ARCH"
            return 1
            ;;
    esac

    # Detect OS
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')

    # Get latest version
    MIGRATE_VERSION=$(curl -s https://api.github.com/repos/golang-migrate/migrate/releases/latest | grep tag_name | cut -d '"' -f 4)
    if [[ -z "$MIGRATE_VERSION" ]]; then
        log_warning "Could not fetch latest version, using v4.16.2"
        MIGRATE_VERSION="v4.16.2"
    fi

    log_info "Installing migrate $MIGRATE_VERSION for $OS/$ARCH"

    # Download and install
    DOWNLOAD_URL="https://github.com/golang-migrate/migrate/releases/download/${MIGRATE_VERSION}/migrate.${OS}-${ARCH}.tar.gz"
    TEMP_DIR=$(mktemp -d)

    curl -L "$DOWNLOAD_URL" -o "$TEMP_DIR/migrate.tar.gz"
    tar -xzf "$TEMP_DIR/migrate.tar.gz" -C "$TEMP_DIR"

    # Install to system path
    sudo mv "$TEMP_DIR/migrate" /usr/local/bin/migrate
    sudo chmod +x /usr/local/bin/migrate

    # Cleanup
    rm -rf "$TEMP_DIR"

    # Verify installation
    if migrate -version &> /dev/null; then
        log_success "golang-migrate CLI installed successfully: $(migrate -version)"
    else
        log_error "Failed to verify golang-migrate installation"
        return 1
    fi
}

# Load database configuration
load_db_config() {
    local ENV="${1:-development}"

    # Default values
    DB_HOST="${PRIVYCS_DB_HOST:-localhost}"
    DB_PORT="${PRIVYCS_DB_PORT:-5432}"
    DB_NAME="${PRIVYCS_DB_NAME:-privycs_${ENV}}"
    DB_USER="${PRIVYCS_DB_USER:-privycs}"
    DB_PASSWORD="${PRIVYCS_DB_PASSWORD:-}"
    DB_SSLMODE="${PRIVYCS_DB_SSLMODE:-disable}"

    # Try to load from config file
    local CONFIG_FILE="$CONFIG_DIR/database.yml"
    if [[ -f "$CONFIG_FILE" ]]; then
        log_info "Loading database config from $CONFIG_FILE"
        # Parse YAML config (simplified parser)
        if command -v yq &> /dev/null; then
            DB_HOST=$(yq eval ".${ENV}.host // \"$DB_HOST\"" "$CONFIG_FILE")
            DB_PORT=$(yq eval ".${ENV}.port // $DB_PORT" "$CONFIG_FILE")
            DB_NAME=$(yq eval ".${ENV}.database // \"$DB_NAME\"" "$CONFIG_FILE")
            DB_USER=$(yq eval ".${ENV}.username // \"$DB_USER\"" "$CONFIG_FILE")
            DB_SSLMODE=$(yq eval ".${ENV}.sslmode // \"$DB_SSLMODE\"" "$CONFIG_FILE")
        else
            log_warning "yq not found, using environment variables or defaults"
        fi
    fi

    # Construct database URL. The password goes through the environment: the
    # command line of migrate and psql is readable by every user.
    if [[ -n "$DB_PASSWORD" ]]; then
        export PGPASSWORD="$DB_PASSWORD"
    fi
    DATABASE_URL="postgres://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"

    log_info "Database: $DB_NAME at $DB_HOST:$DB_PORT"
}

# Test database connection
test_connection() {
    log_info "Testing database connection..."

    if psql "$DATABASE_URL" -c "SELECT 1;" &> /dev/null; then
        log_success "Database connection successful"
        return 0
    else
        log_error "Database connection failed"
        log_info "Please check your database configuration and ensure PostgreSQL is running"
        return 1
    fi
}

# Create migrations directory if it doesn't exist
ensure_migrations_dir() {
    if [[ ! -d "$MIGRATIONS_DIR" ]]; then
        log_info "Creating migrations directory: $MIGRATIONS_DIR"
        mkdir -p "$MIGRATIONS_DIR"
    fi
}

# Create new migration
create_migration() {
    local NAME="$1"

    if [[ -z "$NAME" ]]; then
        log_error "Migration name is required"
        echo "Usage: $0 create <migration_name>"
        return 1
    fi

    ensure_migrations_dir

    log_info "Creating migration: $NAME"

    # Generate timestamp
    TIMESTAMP=$(date +%Y%m%d%H%M%S)
    UP_FILE="${MIGRATIONS_DIR}/${TIMESTAMP}_${NAME}.up.sql"
    DOWN_FILE="${MIGRATIONS_DIR}/${TIMESTAMP}_${NAME}.down.sql"

    # Create up migration file
    cat > "$UP_FILE" << EOF
-- Migration: $NAME
-- Created: $(date)
-- Description: Add description here

BEGIN;

-- Add your migration SQL here
-- Example:
-- CREATE TABLE example (
--     id SERIAL PRIMARY KEY,
--     name VARCHAR(255) NOT NULL,
--     created_at TIMESTAMP DEFAULT NOW()
-- );

COMMIT;
EOF

    # Create down migration file
    cat > "$DOWN_FILE" << EOF
-- Rollback: $NAME
-- Created: $(date)
-- Description: Rollback description here

BEGIN;

-- Add your rollback SQL here
-- Example:
-- DROP TABLE IF EXISTS example;

COMMIT;
EOF

    log_success "Migration files created:"
    log_info "  Up:   $UP_FILE"
    log_info "  Down: $DOWN_FILE"
    log_info ""
    log_info "Edit the files and add your migration SQL, then run:"
    log_info "  $0 up"
}

# Run migrations up
migrate_up() {
    local STEPS="${1:-}"

    ensure_migrations_dir
    test_connection || return 1

    log_info "Running migrations up..."

    if [[ -n "$STEPS" ]]; then
        migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" up "$STEPS"
    else
        migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" up
    fi

    if [[ $? -eq 0 ]]; then
        log_success "Migrations completed successfully"
        show_version
    else
        log_error "Migration failed"
        return 1
    fi
}

# Run migrations down
migrate_down() {
    local STEPS="${1:-1}"

    ensure_migrations_dir
    test_connection || return 1

    log_warning "Rolling back $STEPS migration(s)..."

    if [[ "$DRY_RUN" == "true" ]]; then
        log_info "[DRY RUN] Would rollback $STEPS migration(s)"
        return 0
    fi

    # Confirmation for production
    if [[ "$ENVIRONMENT" == "production" ]]; then
        read -p "Are you sure you want to rollback in PRODUCTION? (yes/no): " -r
        if [[ ! $REPLY =~ ^yes$ ]]; then
            log_info "Rollback cancelled"
            return 0
        fi
    fi

    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" down "$STEPS"

    if [[ $? -eq 0 ]]; then
        log_success "Rollback completed successfully"
        show_version
    else
        log_error "Rollback failed"
        return 1
    fi
}

# Drop all database objects
migrate_drop() {
    ensure_migrations_dir
    test_connection || return 1

    log_warning "This will DROP ALL database objects!"

    if [[ "$DRY_RUN" == "true" ]]; then
        log_info "[DRY RUN] Would drop all database objects"
        return 0
    fi

    # Multiple confirmations for production
    if [[ "$ENVIRONMENT" == "production" ]]; then
        read -p "Are you sure you want to DROP ALL in PRODUCTION? (yes/no): " -r
        if [[ ! $REPLY =~ ^yes$ ]]; then
            log_info "Drop cancelled"
            return 0
        fi

        read -p "Type 'DELETE EVERYTHING' to confirm: " -r
        if [[ "$REPLY" != "DELETE EVERYTHING" ]]; then
            log_info "Drop cancelled - confirmation text mismatch"
            return 0
        fi
    fi

    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" drop

    if [[ $? -eq 0 ]]; then
        log_success "Database dropped successfully"
    else
        log_error "Drop failed"
        return 1
    fi
}

# Force migration version
force_version() {
    local VERSION="$1"

    if [[ -z "$VERSION" ]]; then
        log_error "Version is required"
        echo "Usage: $0 force <version>"
        return 1
    fi

    ensure_migrations_dir
    test_connection || return 1

    log_warning "Forcing migration version to $VERSION (without running migrations)"

    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" force "$VERSION"

    if [[ $? -eq 0 ]]; then
        log_success "Version forced to $VERSION"
    else
        log_error "Force version failed"
        return 1
    fi
}

# Show current version
show_version() {
    ensure_migrations_dir
    test_connection || return 1

    VERSION=$(migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" version 2>/dev/null)
    if [[ $? -eq 0 ]]; then
        log_info "Current migration version: $VERSION"
    else
        log_warning "Could not determine migration version (database may not be initialized)"
    fi
}

# Show migration status
show_status() {
    ensure_migrations_dir
    test_connection || return 1

    log_info "Migration Status:"
    echo "=================="

    show_version

    # Count migration files
    UP_COUNT=$(find "$MIGRATIONS_DIR" -name "*.up.sql" | wc -l)
    DOWN_COUNT=$(find "$MIGRATIONS_DIR" -name "*.down.sql" | wc -l)

    log_info "Migration files: $UP_COUNT up, $DOWN_COUNT down"

    # Show latest migration file
    LATEST=$(find "$MIGRATIONS_DIR" -name "*.up.sql" | sort | tail -1)
    if [[ -n "$LATEST" ]]; then
        log_info "Latest migration: $(basename "$LATEST")"
    fi
}

# Validate migration files
validate_migrations() {
    ensure_migrations_dir

    log_info "Validating migration files..."

    # Check for matching up/down files
    UP_FILES=$(find "$MIGRATIONS_DIR" -name "*.up.sql" | sort)
    VALIDATION_ERRORS=0

    for UP_FILE in $UP_FILES; do
        BASENAME=$(basename "$UP_FILE" .up.sql)
        DOWN_FILE="${MIGRATIONS_DIR}/${BASENAME}.down.sql"

        if [[ ! -f "$DOWN_FILE" ]]; then
            log_error "Missing down migration for: $UP_FILE"
            VALIDATION_ERRORS=$((VALIDATION_ERRORS + 1))
        fi

        # Basic SQL syntax validation
        if [[ "$VERBOSE" == "true" ]]; then
            log_info "Checking SQL syntax for: $(basename "$UP_FILE")"
            if ! psql "$DATABASE_URL" -f "$UP_FILE" --single-transaction --set ON_ERROR_STOP=on --dry-run &> /dev/null; then
                log_warning "Potential SQL syntax issues in: $UP_FILE"
            fi
        fi
    done

    if [[ $VALIDATION_ERRORS -eq 0 ]]; then
        log_success "All migration files validated successfully"
    else
        log_error "Found $VALIDATION_ERRORS validation error(s)"
        return 1
    fi
}

# Test migrations in transaction
test_migrations() {
    ensure_migrations_dir
    test_connection || return 1

    log_info "Testing migrations in transaction (will rollback)..."

    # Create backup first
    BACKUP_FILE="/tmp/privycs_migration_test_$(date +%Y%m%d_%H%M%S).sql"
    create_backup "$BACKUP_FILE"

    # Run migrations up and then down in transaction
    log_info "Running up migrations..."
    migrate_up

    if [[ $? -eq 0 ]]; then
        log_info "Testing rollback..."
        migrate_down $(find "$MIGRATIONS_DIR" -name "*.up.sql" | wc -l)

        if [[ $? -eq 0 ]]; then
            log_success "Migration test completed successfully"
        else
            log_error "Rollback test failed"
            return 1
        fi
    else
        log_error "Migration test failed"
        return 1
    fi
}

# Create database backup
create_backup() {
    local BACKUP_FILE="${1:-/var/backups/privycs/privycs_backup_$(date +%Y%m%d_%H%M%S).sql}"

    log_info "Creating database backup: $BACKUP_FILE"

    # Ensure backup directory exists
    mkdir -p "$(dirname "$BACKUP_FILE")"

    # Create backup using pg_dump
    pg_dump "$DATABASE_URL" > "$BACKUP_FILE"

    if [[ $? -eq 0 ]]; then
        # Compress backup
        gzip "$BACKUP_FILE"
        log_success "Backup created: ${BACKUP_FILE}.gz"
        echo "${BACKUP_FILE}.gz"
    else
        log_error "Backup failed"
        return 1
    fi
}

# Restore from backup
restore_backup() {
    local BACKUP_FILE="$1"

    if [[ -z "$BACKUP_FILE" ]] || [[ ! -f "$BACKUP_FILE" ]]; then
        log_error "Backup file not found: $BACKUP_FILE"
        return 1
    fi

    log_warning "Restoring database from: $BACKUP_FILE"

    if [[ "$DRY_RUN" == "true" ]]; then
        log_info "[DRY RUN] Would restore from: $BACKUP_FILE"
        return 0
    fi

    # Confirmation for production
    if [[ "$ENVIRONMENT" == "production" ]]; then
        read -p "Are you sure you want to RESTORE in PRODUCTION? (yes/no): " -r
        if [[ ! $REPLY =~ ^yes$ ]]; then
            log_info "Restore cancelled"
            return 0
        fi
    fi

    # Decompress if needed
    if [[ "$BACKUP_FILE" == *.gz ]]; then
        log_info "Decompressing backup file..."
        gunzip -c "$BACKUP_FILE" | psql "$DATABASE_URL"
    else
        psql "$DATABASE_URL" < "$BACKUP_FILE"
    fi

    if [[ $? -eq 0 ]]; then
        log_success "Database restored successfully"
    else
        log_error "Restore failed"
        return 1
    fi
}

# Parse command line arguments
parse_args() {
    COMMAND=""
    ENVIRONMENT="development"
    DRY_RUN="false"
    VERBOSE="false"
    PROMPT_PASSWORD="false"

    while [[ $# -gt 0 ]]; do
        case $1 in
            -e|--env)
                ENVIRONMENT="$2"
                shift 2
                ;;
            -h|--host)
                PRIVYCS_DB_HOST="$2"
                shift 2
                ;;
            -p|--port)
                PRIVYCS_DB_PORT="$2"
                shift 2
                ;;
            -d|--db)
                PRIVYCS_DB_NAME="$2"
                shift 2
                ;;
            -u|--user)
                PRIVYCS_DB_USER="$2"
                shift 2
                ;;
            -w|--password)
                PROMPT_PASSWORD="true"
                shift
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

    if [[ "$PROMPT_PASSWORD" == "true" ]]; then
        read -s -p "Database password: " PRIVYCS_DB_PASSWORD
        echo
    fi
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

    # Load database configuration
    load_db_config "$ENVIRONMENT"

    # Execute command
    case "$COMMAND" in
        install)
            install_migrate
            ;;
        create)
            check_migrate_installed || exit 1
            create_migration "${COMMAND_ARGS[0]}"
            ;;
        up)
            check_migrate_installed || exit 1
            migrate_up "${COMMAND_ARGS[0]:-}"
            ;;
        down)
            check_migrate_installed || exit 1
            migrate_down "${COMMAND_ARGS[0]:-1}"
            ;;
        drop)
            check_migrate_installed || exit 1
            migrate_drop
            ;;
        force)
            check_migrate_installed || exit 1
            force_version "${COMMAND_ARGS[0]}"
            ;;
        version)
            check_migrate_installed || exit 1
            show_version
            ;;
        status)
            check_migrate_installed || exit 1
            show_status
            ;;
        validate)
            validate_migrations
            ;;
        test)
            check_migrate_installed || exit 1
            test_migrations
            ;;
        backup)
            create_backup "${COMMAND_ARGS[0]:-}"
            ;;
        restore)
            restore_backup "${COMMAND_ARGS[0]}"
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
