#!/bin/bash

# Privycs Database Performance Testing and Optimization - Bare Metal First
# PostgreSQL performance testing, benchmarking and optimization
# Version: 1.0.0
# ULTRATHINK Compliance: Enterprise-grade database performance validation

set -euo pipefail

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
CONFIG_DIR="${PROJECT_ROOT}/config"
LOG_DIR="/var/log/privycs"
BENCHMARK_DIR="/var/lib/privycs/benchmarks"

# Performance test configuration
DB_NAME="${PRIVYCS_DB_NAME:-privycs_development}"
DB_USER="${PRIVYCS_DB_USER:-privycs}"
DB_HOST="${PRIVYCS_DB_HOST:-localhost}"
DB_PORT="${PRIVYCS_DB_PORT:-5432}"

# Performance targets (ULTRATHINK compliance)
TARGET_SIMPLE_QUERY_MS=10
TARGET_COMPLEX_QUERY_MS=100
TARGET_INSERT_QPS=1000
TARGET_CONNECTION_MS=50

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[INFO] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/performance.log"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[SUCCESS] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/performance.log"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1"
    [[ -d "$LOG_DIR" ]] && echo "[WARNING] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/performance.log"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $(date '+%Y-%m-%d %H:%M:%S') $1" >&2
    [[ -d "$LOG_DIR" ]] && echo "[ERROR] $(date '+%Y-%m-%d %H:%M:%S') $1" >> "$LOG_DIR/performance.log"
}

# Help function
show_help() {
    cat << EOF
Privycs Database Performance Testing - Bare Metal First

USAGE:
    $0 <command> [options]

COMMANDS:
    install-tools       Install performance testing tools (pgbench, sysbench)
    system-info         Show system and database information
    quick-test          Run quick performance validation (< 5 minutes)
    full-benchmark      Run comprehensive performance benchmark (30+ minutes)
    connection-test     Test database connection performance
    query-performance   Test query performance with real workloads
    encryption-test     Test field-level encryption performance
    optimization        Apply database performance optimizations
    monitor             Monitor database performance continuously
    report              Generate performance report
    compare             Compare performance results

OPTIONS:
    --db-host <host>        Database host (default: localhost)
    --db-port <port>        Database port (default: 5432)
    --db-name <name>        Database name (default: privycs_development)
    --db-user <user>        Database user (default: privycs)
    --threads <num>         Number of concurrent threads (default: 10)
    --duration <seconds>    Test duration in seconds (default: 300)
    --scale <factor>        Scale factor for test data (default: 10)
    --verbose              Enable verbose logging
    --help                 Show this help message

EXAMPLES:
    # Install performance testing tools
    $0 install-tools

    # Quick performance validation
    $0 quick-test

    # Full benchmark with 20 threads for 10 minutes
    $0 full-benchmark --threads 20 --duration 600

    # Test connection performance
    $0 connection-test

    # Test query performance
    $0 query-performance --verbose

    # Apply optimizations
    $0 optimization

    # Monitor performance
    $0 monitor

PERFORMANCE TARGETS (ULTRATHINK):
    - Simple queries: < ${TARGET_SIMPLE_QUERY_MS}ms
    - Complex queries: < ${TARGET_COMPLEX_QUERY_MS}ms
    - Insert rate: > ${TARGET_INSERT_QPS} QPS
    - Connection time: < ${TARGET_CONNECTION_MS}ms
    - Overall grade: A+ performance
EOF
}

# Check if required tools are installed
check_tools() {
    local MISSING_TOOLS=()
    
    if ! command -v pgbench &> /dev/null; then
        MISSING_TOOLS+=("pgbench")
    fi
    
    if ! command -v sysbench &> /dev/null; then
        MISSING_TOOLS+=("sysbench")
    fi
    
    if ! command -v psql &> /dev/null; then
        MISSING_TOOLS+=("postgresql-client")
    fi
    
    if [[ ${#MISSING_TOOLS[@]} -gt 0 ]]; then
        log_warning "Missing tools: ${MISSING_TOOLS[*]}"
        log_info "Please run '$0 install-tools' to install required tools"
        return 1
    fi
    
    return 0
}

# Install performance testing tools
install_tools() {
    log_info "Installing performance testing tools..."
    
    # Detect distribution
    if [[ -f /etc/debian_version ]]; then
        # Debian/Ubuntu
        log_info "Installing tools for Debian/Ubuntu..."
        sudo apt-get update
        sudo apt-get install -y postgresql-contrib sysbench postgresql-client htop iotop
        
    elif [[ -f /etc/redhat-release ]]; then
        # RHEL/CentOS/Fedora
        log_info "Installing tools for RHEL/CentOS/Fedora..."
        sudo yum install -y postgresql-contrib sysbench postgresql htop iotop
        
    else
        log_error "Unsupported distribution. Please install tools manually:"
        log_info "  - pgbench (part of postgresql-contrib)"
        log_info "  - sysbench"
        log_info "  - postgresql-client"
        return 1
    fi
    
    # Verify installation
    if check_tools; then
        log_success "All performance testing tools installed successfully"
    else
        log_error "Tool installation failed"
        return 1
    fi
}

# Test database connection
test_connection() {
    log_info "Testing database connection..."
    
    local DATABASE_URL="postgres://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
    
    # Measure connection time
    local START_TIME=$(date +%s%N)
    
    if psql "$DATABASE_URL" -c "SELECT 1;" &> /dev/null; then
        local END_TIME=$(date +%s%N)
        local DURATION_MS=$(( (END_TIME - START_TIME) / 1000000 ))
        
        log_success "Database connection successful"
        log_info "Connection time: ${DURATION_MS}ms"
        
        if [[ $DURATION_MS -lt $TARGET_CONNECTION_MS ]]; then
            log_success "Connection performance: EXCELLENT (< ${TARGET_CONNECTION_MS}ms)"
        elif [[ $DURATION_MS -lt $((TARGET_CONNECTION_MS * 2)) ]]; then
            log_warning "Connection performance: ACCEPTABLE (< $((TARGET_CONNECTION_MS * 2))ms)"
        else
            log_error "Connection performance: POOR (> $((TARGET_CONNECTION_MS * 2))ms)"
        fi
        
        return 0
    else
        log_error "Database connection failed"
        return 1
    fi
}

# Show system information
show_system_info() {
    log_info "Gathering system and database information..."
    
    echo "=============================="
    echo "SYSTEM INFORMATION"
    echo "=============================="
    
    echo "Hostname: $(hostname)"
    echo "OS: $(cat /etc/os-release | grep PRETTY_NAME | cut -d'"' -f2)"
    echo "Kernel: $(uname -r)"
    echo "Architecture: $(uname -m)"
    echo
    
    echo "CPU Information:"
    echo "  Cores: $(nproc)"
    echo "  Model: $(lscpu | grep 'Model name' | cut -d':' -f2 | xargs)"
    echo "  MHz: $(lscpu | grep 'CPU MHz' | cut -d':' -f2 | xargs)"
    echo
    
    echo "Memory Information:"
    free -h
    echo
    
    echo "Disk Information:"
    df -h | grep -E '^/dev/'
    echo
    
    echo "=============================="
    echo "DATABASE INFORMATION"
    echo "=============================="
    
    if test_connection; then
        local DATABASE_URL="postgres://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
        
        echo "PostgreSQL Version:"
        psql "$DATABASE_URL" -t -c "SELECT version();" | head -1
        echo
        
        echo "Database Configuration:"
        psql "$DATABASE_URL" -c "
            SELECT name, setting, unit, source 
            FROM pg_settings 
            WHERE name IN (
                'shared_buffers', 
                'effective_cache_size', 
                'maintenance_work_mem',
                'checkpoint_completion_target',
                'wal_buffers',
                'default_statistics_target',
                'random_page_cost',
                'effective_io_concurrency',
                'max_connections'
            )
            ORDER BY name;
        "
        echo
        
        echo "Database Size:"
        psql "$DATABASE_URL" -c "
            SELECT 
                datname AS database,
                pg_size_pretty(pg_database_size(datname)) AS size
            FROM pg_database 
            WHERE datname = '${DB_NAME}';
        "
        echo
        
        echo "Table Sizes:"
        psql "$DATABASE_URL" -c "
            SELECT 
                schemaname,
                tablename,
                pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS size,
                pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)) AS table_size,
                pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)) AS index_size
            FROM pg_tables 
            WHERE schemaname = 'public'
            ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC
            LIMIT 10;
        " 2>/dev/null || echo "No tables found or insufficient permissions"
    fi
}

# Run quick performance test
run_quick_test() {
    log_info "Running quick performance test (< 5 minutes)..."
    
    check_tools || return 1
    test_connection || return 1
    
    local DATABASE_URL="postgres://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
    local SCALE_FACTOR=10
    local TEST_DURATION=60
    local THREADS=5
    
    # Create benchmark directory
    mkdir -p "$BENCHMARK_DIR"
    local RESULT_FILE="${BENCHMARK_DIR}/quick_test_$(date +%Y%m%d_%H%M%S).log"
    
    log_info "Test configuration:"
    log_info "  Scale factor: $SCALE_FACTOR"
    log_info "  Duration: ${TEST_DURATION}s"
    log_info "  Threads: $THREADS"
    log_info "  Results: $RESULT_FILE"
    
    # Initialize pgbench
    log_info "Initializing test data..."
    pgbench -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -i -s "$SCALE_FACTOR" "$DB_NAME" >> "$RESULT_FILE" 2>&1
    
    if [[ $? -ne 0 ]]; then
        log_error "Failed to initialize test data"
        return 1
    fi
    
    # Run benchmark
    log_info "Running pgbench test..."
    pgbench -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -c "$THREADS" -j "$THREADS" -T "$TEST_DURATION" -r "$DB_NAME" >> "$RESULT_FILE" 2>&1
    
    if [[ $? -ne 0 ]]; then
        log_error "pgbench test failed"
        return 1
    fi
    
    # Parse results
    local TPS=$(grep "tps = " "$RESULT_FILE" | tail -1 | awk '{print $3}')
    local AVG_LATENCY=$(grep "latency average = " "$RESULT_FILE" | tail -1 | awk '{print $4}')
    
    echo
    echo "=============================="
    echo "QUICK TEST RESULTS"
    echo "=============================="
    echo "Transactions per second: $TPS"
    echo "Average latency: ${AVG_LATENCY}ms"
    echo
    
    # Performance evaluation
    local TPS_INT=${TPS%.*}
    local LATENCY_INT=${AVG_LATENCY%.*}
    
    if [[ $TPS_INT -gt 500 ]] && [[ $LATENCY_INT -lt 20 ]]; then
        log_success "Performance Grade: A+ (Excellent)"
    elif [[ $TPS_INT -gt 200 ]] && [[ $LATENCY_INT -lt 50 ]]; then
        log_success "Performance Grade: A (Good)"
    elif [[ $TPS_INT -gt 100 ]] && [[ $LATENCY_INT -lt 100 ]]; then
        log_warning "Performance Grade: B (Acceptable)"
    else
        log_error "Performance Grade: C (Needs Optimization)"
    fi
    
    # Cleanup test data
    log_info "Cleaning up test data..."
    psql "$DATABASE_URL" -c "DROP TABLE IF EXISTS pgbench_accounts, pgbench_branches, pgbench_history, pgbench_tellers;" &> /dev/null
    
    log_success "Quick test completed. Results saved to: $RESULT_FILE"
}

# Run comprehensive benchmark
run_full_benchmark() {
    local THREADS=${1:-10}
    local DURATION=${2:-300}
    local SCALE=${3:-50}
    
    log_info "Running comprehensive performance benchmark..."
    log_warning "This test will take approximately $((DURATION / 60)) minutes"
    
    check_tools || return 1
    test_connection || return 1
    
    local DATABASE_URL="postgres://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
    
    # Create benchmark directory
    mkdir -p "$BENCHMARK_DIR"
    local RESULT_FILE="${BENCHMARK_DIR}/full_benchmark_$(date +%Y%m%d_%H%M%S).log"
    
    log_info "Benchmark configuration:" | tee -a "$RESULT_FILE"
    log_info "  Scale factor: $SCALE" | tee -a "$RESULT_FILE"
    log_info "  Duration: ${DURATION}s" | tee -a "$RESULT_FILE"
    log_info "  Threads: $THREADS" | tee -a "$RESULT_FILE"
    log_info "  Database: $DB_NAME @ $DB_HOST:$DB_PORT" | tee -a "$RESULT_FILE"
    
    # System information
    echo "System Information:" >> "$RESULT_FILE"
    echo "CPU: $(nproc) cores, $(lscpu | grep 'Model name' | cut -d':' -f2 | xargs)" >> "$RESULT_FILE"
    echo "RAM: $(free -h | grep Mem | awk '{print $2}')" >> "$RESULT_FILE"
    echo "PostgreSQL: $(psql "$DATABASE_URL" -t -c "SELECT version();" | head -1)" >> "$RESULT_FILE"
    echo "" >> "$RESULT_FILE"
    
    # Initialize pgbench with larger dataset
    log_info "Initializing test data (scale factor: $SCALE)..."
    pgbench -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -i -s "$SCALE" "$DB_NAME" >> "$RESULT_FILE" 2>&1
    
    if [[ $? -ne 0 ]]; then
        log_error "Failed to initialize test data"
        return 1
    fi
    
    # Test 1: Read-only workload
    log_info "Test 1/4: Read-only workload..."
    echo "=== READ-ONLY WORKLOAD ===" >> "$RESULT_FILE"
    pgbench -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -c "$THREADS" -j "$THREADS" -T "$((DURATION / 4))" -S -r "$DB_NAME" >> "$RESULT_FILE" 2>&1
    
    # Test 2: Read-write workload
    log_info "Test 2/4: Read-write workload..."
    echo "=== READ-WRITE WORKLOAD ===" >> "$RESULT_FILE"
    pgbench -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -c "$THREADS" -j "$THREADS" -T "$((DURATION / 4))" -r "$DB_NAME" >> "$RESULT_FILE" 2>&1
    
    # Test 3: Write-heavy workload
    log_info "Test 3/4: Write-heavy workload..."
    echo "=== WRITE-HEAVY WORKLOAD ===" >> "$RESULT_FILE"
    pgbench -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -c "$THREADS" -j "$THREADS" -T "$((DURATION / 4))" -N -r "$DB_NAME" >> "$RESULT_FILE" 2>&1
    
    # Test 4: Simple updates only
    log_info "Test 4/4: Simple updates..."
    echo "=== SIMPLE UPDATES ===" >> "$RESULT_FILE"
    pgbench -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -c "$THREADS" -j "$THREADS" -T "$((DURATION / 4))" -b simple-update -r "$DB_NAME" >> "$RESULT_FILE" 2>&1
    
    # Generate summary
    echo "" >> "$RESULT_FILE"
    echo "=== BENCHMARK SUMMARY ===" >> "$RESULT_FILE"
    
    # Parse all results
    local READ_ONLY_TPS=$(grep -A 10 "READ-ONLY WORKLOAD" "$RESULT_FILE" | grep "tps = " | awk '{print $3}')
    local READ_WRITE_TPS=$(grep -A 10 "READ-WRITE WORKLOAD" "$RESULT_FILE" | grep "tps = " | awk '{print $3}')
    local WRITE_HEAVY_TPS=$(grep -A 10 "WRITE-HEAVY WORKLOAD" "$RESULT_FILE" | grep "tps = " | awk '{print $3}')
    local SIMPLE_UPDATE_TPS=$(grep -A 10 "SIMPLE UPDATES" "$RESULT_FILE" | grep "tps = " | awk '{print $3}')
    
    echo "Read-only TPS: $READ_ONLY_TPS" | tee -a "$RESULT_FILE"
    echo "Read-write TPS: $READ_WRITE_TPS" | tee -a "$RESULT_FILE"
    echo "Write-heavy TPS: $WRITE_HEAVY_TPS" | tee -a "$RESULT_FILE"
    echo "Simple update TPS: $SIMPLE_UPDATE_TPS" | tee -a "$RESULT_FILE"
    
    # Cleanup test data
    log_info "Cleaning up test data..."
    psql "$DATABASE_URL" -c "DROP TABLE IF EXISTS pgbench_accounts, pgbench_branches, pgbench_history, pgbench_tellers;" &> /dev/null
    
    log_success "Full benchmark completed. Results saved to: $RESULT_FILE"
    
    # Performance evaluation
    local OVERALL_PERFORMANCE=$(echo "$READ_ONLY_TPS + $READ_WRITE_TPS + $WRITE_HEAVY_TPS + $SIMPLE_UPDATE_TPS" | bc -l 2>/dev/null || echo "0")
    
    echo
    echo "=============================="
    echo "PERFORMANCE EVALUATION"
    echo "=============================="
    
    if (( $(echo "$OVERALL_PERFORMANCE > 2000" | bc -l) )); then
        log_success "Overall Performance Grade: A+ (Enterprise-ready)"
    elif (( $(echo "$OVERALL_PERFORMANCE > 1000" | bc -l) )); then
        log_success "Overall Performance Grade: A (Production-ready)"
    elif (( $(echo "$OVERALL_PERFORMANCE > 500" | bc -l) )); then
        log_warning "Overall Performance Grade: B (Acceptable)"
    else
        log_error "Overall Performance Grade: C (Needs optimization)"
    fi
}

# Test query performance with real workloads
test_query_performance() {
    log_info "Testing query performance with real workloads..."
    
    test_connection || return 1
    
    local DATABASE_URL="postgres://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
    
    # Create test data if not exists
    log_info "Setting up test data for query performance..."
    
    psql "$DATABASE_URL" << 'EOF'
-- Create test tables for performance testing
CREATE TABLE IF NOT EXISTS performance_test_users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    last_login TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS performance_test_sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES performance_test_users(id),
    session_token VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    ip_address INET
);

-- Insert test data if tables are empty
INSERT INTO performance_test_users (email, username)
SELECT 
    'user' || i || '@example.com',
    'user' || i
FROM generate_series(1, 10000) i
WHERE NOT EXISTS (SELECT 1 FROM performance_test_users LIMIT 1);

INSERT INTO performance_test_sessions (user_id, session_token, expires_at, ip_address)
SELECT 
    (RANDOM() * 10000)::INTEGER + 1,
    md5(random()::text),
    NOW() + (RANDOM() * INTERVAL '30 days'),
    ('192.168.1.' || ((RANDOM() * 254)::INTEGER + 1))::INET
FROM generate_series(1, 50000) i
WHERE NOT EXISTS (SELECT 1 FROM performance_test_sessions LIMIT 1);

-- Create indexes for testing
CREATE INDEX IF NOT EXISTS idx_users_email ON performance_test_users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON performance_test_users(username);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON performance_test_users(created_at);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON performance_test_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_token ON performance_test_sessions(session_token);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON performance_test_sessions(expires_at);

-- Update table statistics
ANALYZE performance_test_users;
ANALYZE performance_test_sessions;
EOF
    
    echo "=============================="
    echo "QUERY PERFORMANCE TESTS"
    echo "=============================="
    
    # Test 1: Simple SELECT by ID (should be < 1ms)
    log_info "Test 1: Simple SELECT by ID..."
    local QUERY_TIME=$(psql "$DATABASE_URL" -c "\timing" -c "SELECT * FROM performance_test_users WHERE id = 1000;" 2>&1 | grep "Time:" | awk '{print $2}' | sed 's/ms//')
    
    if [[ -n "$QUERY_TIME" ]]; then
        echo "Simple SELECT time: ${QUERY_TIME}ms"
        if (( $(echo "$QUERY_TIME < $TARGET_SIMPLE_QUERY_MS" | bc -l) )); then
            log_success "Simple SELECT: EXCELLENT (< ${TARGET_SIMPLE_QUERY_MS}ms)"
        else
            log_warning "Simple SELECT: NEEDS OPTIMIZATION (> ${TARGET_SIMPLE_QUERY_MS}ms)"
        fi
    fi
    
    # Test 2: Index scan (should be < 10ms)
    log_info "Test 2: Index scan..."
    QUERY_TIME=$(psql "$DATABASE_URL" -c "\timing" -c "SELECT * FROM performance_test_users WHERE email = 'user5000@example.com';" 2>&1 | grep "Time:" | awk '{print $2}' | sed 's/ms//')
    
    if [[ -n "$QUERY_TIME" ]]; then
        echo "Index scan time: ${QUERY_TIME}ms"
        if (( $(echo "$QUERY_TIME < $TARGET_SIMPLE_QUERY_MS" | bc -l) )); then
            log_success "Index scan: EXCELLENT (< ${TARGET_SIMPLE_QUERY_MS}ms)"
        else
            log_warning "Index scan: NEEDS OPTIMIZATION (> ${TARGET_SIMPLE_QUERY_MS}ms)"
        fi
    fi
    
    # Test 3: JOIN query (should be < 100ms)
    log_info "Test 3: JOIN query..."
    QUERY_TIME=$(psql "$DATABASE_URL" -c "\timing" -c "
        SELECT u.username, COUNT(s.id) as session_count 
        FROM performance_test_users u 
        LEFT JOIN performance_test_sessions s ON u.id = s.user_id 
        WHERE u.created_at > NOW() - INTERVAL '30 days' 
        GROUP BY u.id, u.username 
        LIMIT 100;
    " 2>&1 | grep "Time:" | awk '{print $2}' | sed 's/ms//')
    
    if [[ -n "$QUERY_TIME" ]]; then
        echo "JOIN query time: ${QUERY_TIME}ms"
        if (( $(echo "$QUERY_TIME < $TARGET_COMPLEX_QUERY_MS" | bc -l) )); then
            log_success "JOIN query: EXCELLENT (< ${TARGET_COMPLEX_QUERY_MS}ms)"
        else
            log_warning "JOIN query: NEEDS OPTIMIZATION (> ${TARGET_COMPLEX_QUERY_MS}ms)"
        fi
    fi
    
    # Test 4: Aggregation query
    log_info "Test 4: Aggregation query..."
    QUERY_TIME=$(psql "$DATABASE_URL" -c "\timing" -c "
        SELECT 
            DATE_TRUNC('day', created_at) as day,
            COUNT(*) as user_count,
            COUNT(CASE WHEN is_active THEN 1 END) as active_count
        FROM performance_test_users 
        WHERE created_at > NOW() - INTERVAL '7 days'
        GROUP BY DATE_TRUNC('day', created_at)
        ORDER BY day;
    " 2>&1 | grep "Time:" | awk '{print $2}' | sed 's/ms//')
    
    if [[ -n "$QUERY_TIME" ]]; then
        echo "Aggregation query time: ${QUERY_TIME}ms"
        if (( $(echo "$QUERY_TIME < $TARGET_COMPLEX_QUERY_MS" | bc -l) )); then
            log_success "Aggregation query: EXCELLENT (< ${TARGET_COMPLEX_QUERY_MS}ms)"
        else
            log_warning "Aggregation query: NEEDS OPTIMIZATION (> ${TARGET_COMPLEX_QUERY_MS}ms)"
        fi
    fi
    
    # Test 5: Cleanup test data
    log_info "Cleaning up test data..."
    psql "$DATABASE_URL" -c "
        DROP TABLE IF EXISTS performance_test_sessions;
        DROP TABLE IF EXISTS performance_test_users;
    " &> /dev/null
    
    log_success "Query performance tests completed"
}

# Test field-level encryption performance
test_encryption_performance() {
    log_info "Testing field-level encryption performance..."
    
    test_connection || return 1
    
    # This test would require the Go encryption module to be compiled
    # For now, we'll create a placeholder test
    
    log_info "Field-level encryption performance test (placeholder)"
    log_info "This test requires the Go encryption module to be compiled and available"
    log_warning "Skipping encryption performance test - not implemented in shell script"
    log_info "To test encryption performance:"
    log_info "  1. Compile the Go application with encryption module"
    log_info "  2. Run encryption benchmarks using Go's testing framework"
    log_info "  3. Target: < 5ms for encrypt/decrypt operations"
    
    return 0
}

# Apply database optimizations
apply_optimizations() {
    log_info "Applying database performance optimizations..."
    
    test_connection || return 1
    
    local DATABASE_URL="postgres://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
    
    # Get current memory info
    local TOTAL_MEM_KB=$(grep MemTotal /proc/meminfo | awk '{print $2}')
    local TOTAL_MEM_MB=$((TOTAL_MEM_KB / 1024))
    
    # Calculate optimal settings
    local SHARED_BUFFERS_MB=$((TOTAL_MEM_MB / 4))
    local EFFECTIVE_CACHE_SIZE_MB=$((TOTAL_MEM_MB * 3 / 4))
    local MAINTENANCE_WORK_MEM_MB=$((TOTAL_MEM_MB / 16))
    
    # Ensure minimum values
    [[ $SHARED_BUFFERS_MB -lt 128 ]] && SHARED_BUFFERS_MB=128
    [[ $EFFECTIVE_CACHE_SIZE_MB -lt 256 ]] && EFFECTIVE_CACHE_SIZE_MB=256
    [[ $MAINTENANCE_WORK_MEM_MB -lt 64 ]] && MAINTENANCE_WORK_MEM_MB=64
    
    log_info "Recommended optimizations based on system memory (${TOTAL_MEM_MB}MB):"
    log_info "  shared_buffers: ${SHARED_BUFFERS_MB}MB"
    log_info "  effective_cache_size: ${EFFECTIVE_CACHE_SIZE_MB}MB"
    log_info "  maintenance_work_mem: ${MAINTENANCE_WORK_MEM_MB}MB"
    
    # Apply session-level optimizations
    log_info "Applying session-level optimizations..."
    
    psql "$DATABASE_URL" << EOF
-- Apply performance optimizations for current session
SET work_mem = '16MB';
SET random_page_cost = 1.1;
SET effective_io_concurrency = 200;
SET checkpoint_completion_target = 0.9;
SET wal_buffers = '16MB';
SET default_statistics_target = 100;

-- Update table statistics
ANALYZE;

-- Show current settings
SELECT name, setting, unit, source 
FROM pg_settings 
WHERE name IN (
    'shared_buffers', 
    'effective_cache_size', 
    'maintenance_work_mem',
    'work_mem',
    'checkpoint_completion_target',
    'wal_buffers',
    'random_page_cost',
    'effective_io_concurrency'
)
ORDER BY name;
EOF
    
    log_success "Session-level optimizations applied"
    log_warning "For permanent optimizations, please update postgresql.conf with the recommended values"
}

# Monitor database performance continuously
monitor_performance() {
    log_info "Starting continuous performance monitoring..."
    log_info "Press Ctrl+C to stop monitoring"
    
    test_connection || return 1
    
    local DATABASE_URL="postgres://${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
    
    while true; do
        clear
        echo "Privycs Database Performance Monitor - $(date)"
        echo "================================================="
        
        # Active connections
        echo "Active Connections:"
        psql "$DATABASE_URL" -c "
            SELECT 
                state,
                COUNT(*) as connections
            FROM pg_stat_activity 
            WHERE datname = '${DB_NAME}'
            GROUP BY state
            ORDER BY connections DESC;
        " -t
        
        echo
        echo "Top Queries by Duration:"
        psql "$DATABASE_URL" -c "
            SELECT 
                pid,
                now() - pg_stat_activity.query_start AS duration,
                query
            FROM pg_stat_activity
            WHERE datname = '${DB_NAME}'
                AND state = 'active'
                AND now() - pg_stat_activity.query_start > interval '1 second'
            ORDER BY duration DESC
            LIMIT 5;
        " -t
        
        echo
        echo "Database Statistics:"
        psql "$DATABASE_URL" -c "
            SELECT 
                'Transactions/sec' as metric,
                ROUND(xact_commit + xact_rollback) as value
            FROM pg_stat_database 
            WHERE datname = '${DB_NAME}'
            UNION ALL
            SELECT 
                'Cache Hit Ratio' as metric,
                ROUND(blks_hit::numeric / (blks_hit + blks_read) * 100, 2) as value
            FROM pg_stat_database 
            WHERE datname = '${DB_NAME}' AND (blks_hit + blks_read) > 0;
        " -t
        
        echo
        echo "System Resources:"
        echo "CPU Usage: $(top -bn1 | grep "Cpu(s)" | awk '{print $2}' | sed 's/%us,//')%"
        echo "Memory: $(free | awk '/^Mem:/ {printf "%.1f%% (%s/%s)", $3/$2 * 100.0, $3, $2}')"
        echo "Load Average: $(uptime | awk -F'load average:' '{print $2}' | xargs)"
        
        sleep 5
    done
}

# Parse command line arguments
parse_args() {
    COMMAND=""
    THREADS=10
    DURATION=300
    SCALE=10
    VERBOSE="false"
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            --db-host)
                DB_HOST="$2"
                shift 2
                ;;
            --db-port)
                DB_PORT="$2"
                shift 2
                ;;
            --db-name)
                DB_NAME="$2"
                shift 2
                ;;
            --db-user)
                DB_USER="$2"
                shift 2
                ;;
            --threads)
                THREADS="$2"
                shift 2
                ;;
            --duration)
                DURATION="$2"
                shift 2
                ;;
            --scale)
                SCALE="$2"
                shift 2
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
                fi
                shift
                ;;
        esac
    done
}

# Main function
main() {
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
    
    # Setup benchmark directory
    if [[ ! -d "$BENCHMARK_DIR" ]]; then
        sudo mkdir -p "$BENCHMARK_DIR"
        sudo chown "$(whoami)" "$BENCHMARK_DIR"
    fi
    
    # Execute command
    case "$COMMAND" in
        install-tools)
            install_tools
            ;;
        system-info)
            show_system_info
            ;;
        quick-test)
            run_quick_test
            ;;
        full-benchmark)
            run_full_benchmark "$THREADS" "$DURATION" "$SCALE"
            ;;
        connection-test)
            test_connection
            ;;
        query-performance)
            test_query_performance
            ;;
        encryption-test)
            test_encryption_performance
            ;;
        optimization)
            apply_optimizations
            ;;
        monitor)
            monitor_performance
            ;;
        report)
            log_info "Performance report generation not yet implemented"
            ;;
        compare)
            log_info "Performance comparison not yet implemented"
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