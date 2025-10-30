#!/bin/bash

# ============================================================================
# DATA RETENTION MANAGEMENT SCRIPT
# ============================================================================
# Manage multi-tier data retention for Privycs security metrics
#
# Usage:
#   ./manage-data-retention.sh [command]
#
# Commands:
#   status      - Show data retention status and table sizes
#   aggregate   - Manually run aggregation (all tiers)
#   cleanup     - Manually run cleanup (all tiers)
#   jobs        - Show pg_cron job status
#   test        - Test aggregation functions (dry run)
#   rollback    - Disable retention jobs (emergency)
#   enable      - Re-enable retention jobs
#   verify      - Verify data integrity across tiers

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Configuration
DB_NAME="privycs"
DB_USER="privycs"
PSQL="sudo -u postgres psql -d ${DB_NAME}"

# Helper functions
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

log_section() {
    echo ""
    echo -e "${PURPLE}========================================${NC}"
    echo -e "${PURPLE}$1${NC}"
    echo -e "${PURPLE}========================================${NC}"
}

# Command: status
cmd_status() {
    log_section "DATA RETENTION STATUS"

    log_info "Checking table sizes..."
    $PSQL <<EOF
SELECT
    tablename,
    pg_size_pretty(pg_total_relation_size('public.' || tablename)) AS size,
    pg_total_relation_size('public.' || tablename) AS bytes
FROM pg_tables
WHERE tablename LIKE 'security_metrics%'
ORDER BY bytes DESC;
EOF

    echo ""
    log_info "Checking data tier coverage..."
    $PSQL <<EOF
SELECT
    'raw' AS tier,
    MIN(timestamp) AS oldest,
    MAX(timestamp) AS newest,
    COUNT(*) AS records,
    pg_size_pretty(pg_total_relation_size('security_metrics_common')) AS size
FROM security_metrics_common
UNION ALL
SELECT
    '5min' AS tier,
    MIN(time_bucket),
    MAX(time_bucket),
    COUNT(*),
    pg_size_pretty(pg_total_relation_size('security_metrics_common_5min'))
FROM security_metrics_common_5min
UNION ALL
SELECT
    'hourly' AS tier,
    MIN(time_bucket),
    MAX(time_bucket),
    COUNT(*),
    pg_size_pretty(pg_total_relation_size('security_metrics_common_hourly'))
FROM security_metrics_common_hourly;
EOF

    echo ""
    log_info "Checking storage efficiency..."
    $PSQL <<EOF
WITH raw_stats AS (
    SELECT COUNT(*) as raw_count
    FROM security_metrics_common
),
agg_stats AS (
    SELECT
        COALESCE(SUM(sample_count), 0) as aggregated_5min_samples,
        COUNT(*) as agg_5min_count
    FROM security_metrics_common_5min
),
hourly_stats AS (
    SELECT
        COALESCE(SUM(sample_count), 0) as aggregated_hourly_samples,
        COUNT(*) as agg_hourly_count
    FROM security_metrics_common_hourly
)
SELECT
    r.raw_count as "Current Raw Records",
    a.agg_5min_count as "5min Buckets",
    a.aggregated_5min_samples as "Raw Records in 5min Agg",
    h.agg_hourly_count as "Hourly Buckets",
    h.aggregated_hourly_samples as "5min Records in Hourly Agg",
    CASE
        WHEN a.aggregated_5min_samples > 0
        THEN ROUND(a.aggregated_5min_samples::numeric / a.agg_5min_count::numeric, 1)
        ELSE 0
    END as "Avg Samples per 5min Bucket",
    CASE
        WHEN h.aggregated_hourly_samples > 0
        THEN ROUND(h.aggregated_hourly_samples::numeric / h.agg_hourly_count::numeric, 1)
        ELSE 0
    END as "Avg 5min Buckets per Hour"
FROM raw_stats r, agg_stats a, hourly_stats h;
EOF

    log_success "Status check complete"
}

# Command: aggregate
cmd_aggregate() {
    log_section "MANUAL AGGREGATION"

    log_info "Running 5-minute aggregation..."
    $PSQL <<EOF
SELECT * FROM aggregate_metrics_to_5min();
EOF

    log_success "5-minute aggregation complete"

    echo ""
    log_info "Running hourly aggregation..."
    $PSQL <<EOF
SELECT * FROM aggregate_5min_to_hourly();
EOF

    log_success "Hourly aggregation complete"
}

# Command: cleanup
cmd_cleanup() {
    log_section "MANUAL CLEANUP"

    log_warning "This will delete aggregated data from lower tiers!"
    read -p "Are you sure? (yes/no): " confirm

    if [ "$confirm" != "yes" ]; then
        log_info "Cleanup cancelled"
        exit 0
    fi

    log_info "Cleaning up raw metrics (24h+)..."
    $PSQL <<EOF
SELECT * FROM cleanup_raw_metrics();
EOF

    log_success "Raw metrics cleanup complete"

    echo ""
    log_info "Cleaning up 5min metrics (30d+)..."
    $PSQL <<EOF
SELECT * FROM cleanup_5min_metrics();
EOF

    log_success "5min metrics cleanup complete"

    echo ""
    log_info "Cleaning up hourly metrics (365d+)..."
    $PSQL <<EOF
SELECT * FROM cleanup_hourly_metrics();
EOF

    log_success "Hourly metrics cleanup complete"
}

# Command: jobs
cmd_jobs() {
    log_section "PG_CRON JOB STATUS"

    log_info "Showing scheduled jobs..."
    $PSQL <<EOF
SELECT
    jobid,
    schedule,
    command,
    active,
    jobname
FROM cron.job
WHERE command LIKE '%metrics%'
ORDER BY jobid;
EOF

    echo ""
    log_info "Showing recent job executions..."
    $PSQL <<EOF
SELECT
    jobid,
    runid,
    job_pid,
    database,
    username,
    command,
    status,
    return_message,
    start_time,
    end_time,
    end_time - start_time as duration
FROM cron.job_run_details
WHERE command LIKE '%metrics%'
ORDER BY start_time DESC
LIMIT 10;
EOF

    log_success "Job status retrieved"
}

# Command: test
cmd_test() {
    log_section "TEST AGGREGATION (DRY RUN)"

    log_info "Testing 5-minute aggregation query..."
    $PSQL <<EOF
EXPLAIN ANALYZE
SELECT
    date_trunc('hour', timestamp) +
        (floor(extract(minute from timestamp) / 5) * interval '5 minute') AS time_bucket,
    agent_id,
    source,
    SUM(alerts_generated) AS alerts_generated_sum,
    COUNT(*) AS sample_count
FROM security_metrics_common
WHERE timestamp < NOW() - INTERVAL '24 hours'
  AND timestamp >= NOW() - INTERVAL '48 hours'
GROUP BY time_bucket, agent_id, source
LIMIT 5;
EOF

    log_success "Test complete"
}

# Command: rollback
cmd_rollback() {
    log_section "EMERGENCY ROLLBACK"

    log_warning "This will disable all automated retention jobs!"
    read -p "Are you sure? (yes/no): " confirm

    if [ "$confirm" != "yes" ]; then
        log_info "Rollback cancelled"
        exit 0
    fi

    log_info "Disabling pg_cron jobs..."
    $PSQL <<EOF
UPDATE cron.job SET active = false
WHERE command LIKE '%metrics%';

SELECT 'Disabled jobs:' as msg;
SELECT jobid, jobname, active FROM cron.job WHERE command LIKE '%metrics%';
EOF

    log_success "All retention jobs disabled"
    log_warning "Raw data will continue to accumulate. Re-enable with: $0 enable"
}

# Command: enable
cmd_enable() {
    log_section "RE-ENABLE RETENTION JOBS"

    log_info "Enabling pg_cron jobs..."
    $PSQL <<EOF
UPDATE cron.job SET active = true
WHERE command LIKE '%metrics%';

SELECT 'Enabled jobs:' as msg;
SELECT jobid, jobname, active FROM cron.job WHERE command LIKE '%metrics%';
EOF

    log_success "All retention jobs enabled"
}

# Command: verify
cmd_verify() {
    log_section "DATA INTEGRITY VERIFICATION"

    log_info "Checking for gaps in 5min aggregates..."
    $PSQL <<EOF
WITH expected_buckets AS (
    SELECT
        generate_series(
            date_trunc('hour', NOW() - INTERVAL '30 days'),
            date_trunc('hour', NOW() - INTERVAL '24 hours'),
            interval '5 minutes'
        ) AS time_bucket
)
SELECT
    COUNT(*) as missing_buckets
FROM expected_buckets e
WHERE NOT EXISTS (
    SELECT 1 FROM security_metrics_common_5min
    WHERE time_bucket = e.time_bucket
);
EOF

    echo ""
    log_info "Checking for orphaned raw data (not aggregated)..."
    $PSQL <<EOF
SELECT
    COUNT(*) as orphaned_records,
    MIN(timestamp) as oldest_orphan,
    MAX(timestamp) as newest_orphan
FROM security_metrics_common
WHERE timestamp < NOW() - INTERVAL '24 hours'
  AND NOT EXISTS (
      SELECT 1 FROM security_metrics_common_5min
      WHERE date_trunc('hour', security_metrics_common.timestamp) +
            (floor(extract(minute from security_metrics_common.timestamp) / 5) * interval '5 minute')
            = time_bucket
        AND security_metrics_common.agent_id = security_metrics_common_5min.agent_id
        AND security_metrics_common.source = security_metrics_common_5min.source
  );
EOF

    echo ""
    log_info "Checking for data consistency..."
    $PSQL <<EOF
SELECT
    'Tier Transition Validation' as check_name,
    CASE
        WHEN MAX(s5.time_bucket) >= MIN(sr.timestamp)
        THEN 'WARNING: Overlap between raw and 5min tiers'
        ELSE 'OK: Clean tier separation'
    END as status
FROM security_metrics_common sr, security_metrics_common_5min s5;
EOF

    log_success "Verification complete"
}

# Command: help
cmd_help() {
    cat <<EOF
${CYAN}Data Retention Management Tool${NC}

${YELLOW}Usage:${NC}
  $0 [command]

${YELLOW}Commands:${NC}
  ${GREEN}status${NC}      - Show data retention status and table sizes
  ${GREEN}aggregate${NC}   - Manually run aggregation (all tiers)
  ${GREEN}cleanup${NC}     - Manually run cleanup (all tiers) ${RED}[DESTRUCTIVE]${NC}
  ${GREEN}jobs${NC}        - Show pg_cron job status and execution history
  ${GREEN}test${NC}        - Test aggregation functions (dry run with EXPLAIN)
  ${GREEN}rollback${NC}    - Disable retention jobs (emergency) ${RED}[CRITICAL]${NC}
  ${GREEN}enable${NC}      - Re-enable retention jobs after rollback
  ${GREEN}verify${NC}      - Verify data integrity across tiers
  ${GREEN}help${NC}        - Show this help message

${YELLOW}Examples:${NC}
  # Check current state
  $0 status

  # Manually trigger aggregation
  $0 aggregate

  # Check automated job execution
  $0 jobs

  # Verify data integrity
  $0 verify

${YELLOW}Retention Tiers:${NC}
  Tier 1: Raw data (10s intervals)  - 24 hours
  Tier 2: 5min aggregates           - 30 days
  Tier 3: Hourly aggregates         - 365 days

${YELLOW}Automated Schedule:${NC}
  - Aggregate to 5min: Every hour at :00
  - Cleanup raw data:  Every hour at :10
  - Aggregate to hour: Daily at 2:00 AM
  - Cleanup 5min:      Daily at 2:30 AM
  - Cleanup hourly:    Monthly on 1st at 3:00 AM

${YELLOW}Storage Reduction:${NC}
  - Raw → 5min:   30:1 compression ratio
  - 5min → Hourly: 12:1 compression ratio
  - Overall:       97% storage reduction for 1-year retention
EOF
}

# Main command dispatcher
main() {
    local command="${1:-help}"

    case "$command" in
        status)
            cmd_status
            ;;
        aggregate)
            cmd_aggregate
            ;;
        cleanup)
            cmd_cleanup
            ;;
        jobs)
            cmd_jobs
            ;;
        test)
            cmd_test
            ;;
        rollback)
            cmd_rollback
            ;;
        enable)
            cmd_enable
            ;;
        verify)
            cmd_verify
            ;;
        help|--help|-h)
            cmd_help
            ;;
        *)
            log_error "Unknown command: $command"
            echo ""
            cmd_help
            exit 1
            ;;
    esac
}

main "$@"
