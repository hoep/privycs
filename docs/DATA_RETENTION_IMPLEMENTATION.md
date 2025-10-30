# Data Retention Implementation Guide

## Quick Start

### 1. Install pg_cron Extension

```bash
# Install pg_cron package (Debian/Ubuntu)
sudo apt-get install postgresql-17-cron

# Apply migration
sudo -u postgres psql -d privycs -f migrations/sql/014_data_retention_setup.sql
```

### 2. Verify Installation

```bash
# Check status
./scripts/manage-data-retention.sh status

# Check scheduled jobs
./scripts/manage-data-retention.sh jobs
```

### 3. Test Aggregation (Dry Run)

```bash
# Test without modifying data
./scripts/manage-data-retention.sh test
```

### 4. Manual First Run (Optional)

```bash
# Manually aggregate existing data
./scripts/manage-data-retention.sh aggregate

# Check results
./scripts/manage-data-retention.sh status
```

---

## PostgreSQL Configuration

### Enable pg_cron in postgresql.conf

```bash
# Edit PostgreSQL config
sudo nano /etc/postgresql/17/main/postgresql.conf

# Add or update:
shared_preload_libraries = 'pg_cron'
cron.database_name = 'privycs'
```

### Restart PostgreSQL

```bash
sudo systemctl restart postgresql
```

---

## Monitoring and Maintenance

### Daily Health Check

```bash
# Run verification
./scripts/manage-data-retention.sh verify

# Check job execution history
./scripts/manage-data-retention.sh jobs
```

### Weekly Review

```bash
# Check storage trends
./scripts/manage-data-retention.sh status

# Review pg_cron logs
sudo tail -100 /var/log/postgresql/postgresql-17-main.log | grep cron
```

---

## Expected Results

### Storage Growth (Without Retention)

| Time Period | Raw Data Size | Growth Rate |
|-------------|---------------|-------------|
| 1 day       | 0.6 MB        | N/A         |
| 1 week      | 4.4 MB        | +3.8 MB     |
| 1 month     | 19 MB         | +14.6 MB    |
| 1 year      | 228 MB        | +209 MB     |

### Storage with Multi-Tier Retention

| Tier | Data Age | Size | Retention |
|------|----------|------|-----------|
| Raw  | 0-24h    | 0.6 MB (constant) | 24 hours |
| 5min | 1-30d    | 3.8 MB (constant) | 30 days  |
| Hourly | 30-365d | 4.5 MB (constant) | 365 days |
| **Total** | **1 year** | **8.9 MB** | **97% reduction** |

---

## Troubleshooting

### Problem: Jobs Not Running

**Check 1: pg_cron Extension**
```sql
SELECT extname, extversion FROM pg_extension WHERE extname = 'pg_cron';
```

**Check 2: Scheduled Jobs**
```sql
SELECT * FROM cron.job WHERE active = true;
```

**Check 3: Job Execution Log**
```sql
SELECT * FROM cron.job_run_details
WHERE status = 'failed'
ORDER BY start_time DESC
LIMIT 5;
```

**Solution:**
```bash
# Re-enable jobs if disabled
./scripts/manage-data-retention.sh enable

# Check PostgreSQL logs
sudo tail -f /var/log/postgresql/postgresql-17-main.log
```

### Problem: Data Not Being Aggregated

**Check 1: Raw Data Age**
```sql
SELECT
    MIN(timestamp) as oldest,
    MAX(timestamp) as newest,
    EXTRACT(EPOCH FROM (NOW() - MAX(timestamp)))/3600 as hours_ago
FROM security_metrics_common;
```

**Check 2: Aggregation Function**
```bash
# Test manually
./scripts/manage-data-retention.sh test
./scripts/manage-data-retention.sh aggregate
```

**Check 3: Verify Results**
```bash
./scripts/manage-data-retention.sh verify
```

### Problem: High Storage Usage

**Check 1: Table Sizes**
```bash
./scripts/manage-data-retention.sh status
```

**Check 2: Orphaned Data**
```sql
SELECT
    COUNT(*) as orphaned_count,
    pg_size_pretty(
        pg_total_relation_size('security_metrics_common')
    ) as raw_table_size
FROM security_metrics_common
WHERE timestamp < NOW() - INTERVAL '24 hours';
```

**Solution:**
```bash
# Force cleanup (after verification)
./scripts/manage-data-retention.sh cleanup
```

### Problem: Query Performance Degradation

**Check 1: Index Usage**
```sql
SELECT
    indexrelname as index_name,
    idx_scan as times_used,
    idx_tup_read as tuples_read,
    idx_tup_fetch as tuples_fetched
FROM pg_stat_user_indexes
WHERE tablename LIKE 'security_metrics%'
ORDER BY idx_scan DESC;
```

**Check 2: Table Bloat**
```sql
SELECT
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS total_size,
    pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)) AS table_size,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) -
                   pg_relation_size(schemaname||'.'||tablename)) AS index_size
FROM pg_tables
WHERE tablename LIKE 'security_metrics%';
```

**Solution:**
```sql
-- Analyze tables for query planner
ANALYZE security_metrics_common;
ANALYZE security_metrics_common_5min;
ANALYZE security_metrics_common_hourly;

-- Vacuum if needed
VACUUM ANALYZE security_metrics_common;
```

---

## Rollback Procedure

### Emergency Disable (Issues Detected)

```bash
# Immediately stop all automated jobs
./scripts/manage-data-retention.sh rollback
```

This will:
- Disable all pg_cron jobs
- Preserve all existing data (no deletions)
- Allow raw data collection to continue

### Re-enable After Fix

```bash
# After resolving issues
./scripts/manage-data-retention.sh enable
```

### Complete Rollback (Remove Retention System)

```sql
-- 1. Disable and remove scheduled jobs
SELECT cron.unschedule('aggregate-metrics-5min');
SELECT cron.unschedule('cleanup-raw-metrics');
SELECT cron.unschedule('aggregate-5min-hourly');
SELECT cron.unschedule('cleanup-5min-metrics');
SELECT cron.unschedule('cleanup-hourly-metrics');

-- 2. Drop archive tables (optional - keeps data if not dropped)
-- DROP TABLE security_metrics_common_5min CASCADE;
-- DROP TABLE security_metrics_common_hourly CASCADE;

-- 3. Drop aggregation functions
DROP FUNCTION IF EXISTS aggregate_metrics_to_5min();
DROP FUNCTION IF EXISTS cleanup_raw_metrics();
DROP FUNCTION IF EXISTS aggregate_5min_to_hourly();
DROP FUNCTION IF EXISTS cleanup_5min_metrics();
DROP FUNCTION IF EXISTS cleanup_hourly_metrics();

-- 4. Drop unified view
DROP VIEW IF EXISTS security_metrics_unified;
```

---

## Performance Considerations

### Query Optimization

**Use Unified View for Time-Range Queries:**

```go
// GOOD: Uses unified view (auto-selects tier)
query := `
    SELECT time, agent_id, source, alerts_generated
    FROM security_metrics_unified
    WHERE agent_id = $1
      AND time >= $2 AND time <= $3
    ORDER BY time DESC
`

// AVOID: Manually querying each tier
query := `
    SELECT * FROM security_metrics_common WHERE ...
    UNION ALL
    SELECT * FROM security_metrics_common_5min WHERE ...
    UNION ALL
    SELECT * FROM security_metrics_common_hourly WHERE ...
`
```

**Filter by Time First:**

```go
// GOOD: Time filter applied first
WHERE time >= $1 AND time <= $2
  AND agent_id = $3

// LESS EFFICIENT: Agent filter before time
WHERE agent_id = $1
  AND time >= $2 AND time <= $3
```

### Index Recommendations

The migration creates these indexes:

```sql
-- Raw table
CREATE INDEX idx_common_timestamp ON security_metrics_common(timestamp DESC);
CREATE INDEX idx_common_agent_source ON security_metrics_common(agent_id, source, timestamp DESC);

-- 5min aggregates
CREATE INDEX idx_5min_time ON security_metrics_common_5min(time_bucket DESC);
CREATE INDEX idx_5min_agent_source ON security_metrics_common_5min(agent_id, source, time_bucket DESC);

-- Hourly aggregates
CREATE INDEX idx_hourly_time ON security_metrics_common_hourly(time_bucket DESC);
CREATE INDEX idx_hourly_agent_source ON security_metrics_common_hourly(agent_id, source, time_bucket DESC);
```

**Additional Indexes (if needed):**

```sql
-- If querying frequently by source only
CREATE INDEX idx_common_source ON security_metrics_common(source, timestamp DESC);
CREATE INDEX idx_5min_source ON security_metrics_common_5min(source, time_bucket DESC);
CREATE INDEX idx_hourly_source ON security_metrics_common_hourly(source, time_bucket DESC);
```

---

## Alternative: Without pg_cron

If pg_cron cannot be installed, use systemd timers:

### Create Systemd Service Files

**1. Aggregation Service**

```bash
# /etc/systemd/system/privycs-metrics-aggregate.service
[Unit]
Description=Privycs Security Metrics Aggregation
After=postgresql.service

[Service]
Type=oneshot
User=postgres
ExecStart=/usr/bin/psql -d privycs -c "SELECT * FROM aggregate_metrics_to_5min(); SELECT * FROM aggregate_5min_to_hourly();"
```

**2. Cleanup Service**

```bash
# /etc/systemd/system/privycs-metrics-cleanup.service
[Unit]
Description=Privycs Security Metrics Cleanup
After=postgresql.service

[Service]
Type=oneshot
User=postgres
ExecStart=/usr/bin/psql -d privycs -c "SELECT * FROM cleanup_raw_metrics(); SELECT * FROM cleanup_5min_metrics();"
```

**3. Hourly Timer**

```bash
# /etc/systemd/system/privycs-metrics-aggregate.timer
[Unit]
Description=Run Privycs metrics aggregation hourly

[Timer]
OnCalendar=hourly
Persistent=true

[Install]
WantedBy=timers.target
```

**4. Cleanup Timer**

```bash
# /etc/systemd/system/privycs-metrics-cleanup.timer
[Unit]
Description=Run Privycs metrics cleanup hourly

[Timer]
OnCalendar=*-*-* *:10:00
Persistent=true

[Install]
WantedBy=timers.target
```

### Enable Timers

```bash
sudo systemctl daemon-reload
sudo systemctl enable privycs-metrics-aggregate.timer
sudo systemctl enable privycs-metrics-cleanup.timer
sudo systemctl start privycs-metrics-aggregate.timer
sudo systemctl start privycs-metrics-cleanup.timer

# Check status
sudo systemctl list-timers | grep privycs
```

---

## Compliance and Audit

### Data Retention Policy Documentation

For compliance purposes (GDPR, SOC2, ISO27001), document:

1. **Metrics vs Audit Data**:
   - Metrics (aggregatable): `security_metrics_*` tables
   - Audit records (preserved): `crowdsec_decisions`, `suricata_auto_bans`

2. **Retention Periods**:
   - Raw metrics: 24 hours (operational monitoring)
   - 5min aggregates: 30 days (trend analysis)
   - Hourly aggregates: 365 days (capacity planning)
   - Audit records: Unlimited (compliance requirement)

3. **Data Integrity**:
   - Aggregation functions preserve data accuracy
   - No information loss for time-series analysis
   - Sample counts tracked for transparency

### Verification Procedure

Run monthly verification:

```bash
./scripts/manage-data-retention.sh verify > /var/log/privycs/retention-verification-$(date +%Y%m).log
```

---

## Advanced Configuration

### Adjust Retention Periods

```sql
-- Extend raw data retention to 48 hours
-- Modify cleanup_raw_metrics() function:
WHERE timestamp < NOW() - INTERVAL '48 hours'  -- Changed from 24h

-- Extend 5min retention to 60 days
WHERE time_bucket < NOW() - INTERVAL '60 days'  -- Changed from 30d
```

### Custom Aggregation Intervals

```sql
-- Create 15-minute aggregates instead of 5-minute
-- Modify aggregate_metrics_to_5min():
(floor(extract(minute from timestamp) / 15) * interval '15 minute')  -- Changed from 5
```

### Per-Agent Retention Policies

```sql
-- Example: Keep high-priority agents longer
DELETE FROM security_metrics_common
WHERE timestamp < NOW() - INTERVAL '24 hours'
  AND agent_id NOT IN ('production-agent-1', 'production-agent-2');
```

---

## Migration Path

### From Existing System

If you already have significant historical data:

```sql
-- Step 1: Install retention system (without cleanup jobs)
\i migrations/sql/014_data_retention_setup.sql

-- Step 2: Disable cleanup jobs temporarily
UPDATE cron.job SET active = false
WHERE jobname IN ('cleanup-raw-metrics', 'cleanup-5min-metrics');

-- Step 3: Backfill aggregates for historical data
SELECT aggregate_metrics_to_5min();  -- Will process all 24h+ data
SELECT aggregate_5min_to_hourly();   -- Will process all 30d+ data

-- Step 4: Verify aggregation
SELECT * FROM security_metrics_unified ORDER BY time DESC LIMIT 100;

-- Step 5: Enable cleanup (after verification)
UPDATE cron.job SET active = true
WHERE jobname IN ('cleanup-raw-metrics', 'cleanup-5min-metrics');
```

---

## Resources

- **Documentation**: `/docs/DATA_RETENTION_STRATEGY.md`
- **Migration SQL**: `/migrations/sql/014_data_retention_setup.sql`
- **Management Script**: `/scripts/manage-data-retention.sh`
- **PostgreSQL pg_cron**: https://github.com/citusdata/pg_cron
- **TimescaleDB Alternative**: https://www.timescale.com/
