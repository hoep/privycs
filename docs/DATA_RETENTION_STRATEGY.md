# Data Retention and Compaction Strategy

## Current State Analysis

### Data Volume Overview (as of 2025-10-30)

| Table | Size | Records | Timespan | Collection Frequency |
|-------|------|---------|----------|---------------------|
| crowdsec_metrics | 69 MB | 13,219 | 21 days | ~10 seconds |
| suricata_alerts | 43 MB | - | - | On alert |
| crowdsec_decisions | 12 MB | 8,794 | 20 days | On decision |
| security_metrics_source_specific | 9.5 MB | - | 3 days | ~10 seconds |
| suricata_status | 8.3 MB | - | - | ~10 seconds |
| crowdsec_alerts | 4.9 MB | - | - | On alert |
| suricata_auto_bans | 4.7 MB | - | - | On ban |
| security_metrics_common | 1.9 MB | 4,028 | 3 days | **~10 seconds** |

### Key Findings

1. **High-Frequency Collection**: Metrics collected every ~10 seconds (0.167 minutes)
2. **Rapid Growth**: security_metrics_common grows ~1.9 MB per 3 days = ~19 MB/month
3. **Granularity Mismatch**:
   - 10-second intervals useful for: Real-time monitoring (last hour)
   - 5-minute aggregates sufficient for: Daily/weekly analysis
   - Hourly aggregates sufficient for: Monthly/yearly trends

4. **Database**: PostgreSQL 17.6 (no TimescaleDB extension currently installed)

---

## Retention Strategy: Multi-Tier Time Series

### Tier 1: Raw Data (High Resolution)
- **Retention**: 24 hours
- **Granularity**: ~10 seconds (as collected)
- **Purpose**: Real-time monitoring, immediate troubleshooting
- **Action**: Delete after 24 hours

### Tier 2: 5-Minute Aggregates
- **Retention**: 30 days
- **Granularity**: 5 minutes
- **Purpose**: Daily/weekly analysis, trend detection
- **Aggregation**: After 24 hours, aggregate raw data into 5-minute buckets

### Tier 3: Hourly Aggregates
- **Retention**: 365 days (1 year)
- **Granularity**: 1 hour
- **Purpose**: Long-term trends, capacity planning
- **Aggregation**: After 30 days, aggregate 5-minute data into hourly buckets

### Tier 4: Daily Aggregates (Optional)
- **Retention**: Unlimited (or 5 years)
- **Granularity**: 1 day
- **Purpose**: Historical analysis, compliance reporting
- **Aggregation**: After 1 year, aggregate hourly data into daily buckets

---

## Implementation Strategy: PostgreSQL Native Approach

Since we don't currently have TimescaleDB, we'll use **PostgreSQL native features** for zero-downtime compaction:

### Option 1: Materialized Views with pg_cron (Recommended)

**Advantages:**
- Zero downtime - queries can still access data during aggregation
- Atomic operations - REFRESH MATERIALIZED VIEW CONCURRENTLY
- Simple to implement and maintain
- No application code changes needed

**Implementation:**

1. Install pg_cron extension for scheduled tasks
2. Create materialized views for aggregated data
3. Schedule automatic refresh jobs
4. Partition raw tables by time range

### Option 2: Separate Archive Tables with Triggers

**Advantages:**
- Fine-grained control over aggregation logic
- Can customize per metric type
- No extension dependencies

**Implementation:**

1. Create archive tables for each tier
2. Create aggregation functions
3. Use PostgreSQL's built-in CRON or external scheduler
4. Move data with INSERT ... SELECT ... DELETE pattern

---

## Technical Implementation

### Step 1: Install pg_cron Extension

```sql
-- Install pg_cron (requires superuser)
CREATE EXTENSION pg_cron;

-- Grant permissions
GRANT USAGE ON SCHEMA cron TO privycs;
```

### Step 2: Create Archive Tables

```sql
-- 5-minute aggregates (Tier 2)
CREATE TABLE security_metrics_common_5min (
    time_bucket         TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id            TEXT NOT NULL,
    source              TEXT NOT NULL,
    -- Aggregated metrics (AVG, MIN, MAX, SUM as appropriate)
    alerts_generated_sum            BIGINT DEFAULT 0,
    events_processed_total_sum      BIGINT DEFAULT 0,
    events_processed_ok_sum         BIGINT DEFAULT 0,
    events_processed_failed_sum     BIGINT DEFAULT 0,
    processing_success_rate_avg     NUMERIC(5,2),
    memory_usage_mb_avg             NUMERIC(8,2),
    memory_usage_mb_max             INTEGER,
    cpu_usage_percent_avg           NUMERIC(5,2),
    cpu_usage_percent_max           NUMERIC(5,2),
    active_threats_max              INTEGER DEFAULT 0,
    block_decisions_total_sum       BIGINT DEFAULT 0,
    collection_duration_ms_avg      INTEGER,
    sample_count                    INTEGER NOT NULL, -- Number of raw samples in this bucket
    created_at                      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY (time_bucket, agent_id, source)
);

CREATE INDEX idx_5min_agent_source ON security_metrics_common_5min(agent_id, source, time_bucket DESC);
CREATE INDEX idx_5min_time ON security_metrics_common_5min(time_bucket DESC);

-- Hourly aggregates (Tier 3)
CREATE TABLE security_metrics_common_hourly (
    time_bucket         TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id            TEXT NOT NULL,
    source              TEXT NOT NULL,
    -- Same structure as 5min but for hourly buckets
    alerts_generated_sum            BIGINT DEFAULT 0,
    events_processed_total_sum      BIGINT DEFAULT 0,
    events_processed_ok_sum         BIGINT DEFAULT 0,
    events_processed_failed_sum     BIGINT DEFAULT 0,
    processing_success_rate_avg     NUMERIC(5,2),
    memory_usage_mb_avg             NUMERIC(8,2),
    memory_usage_mb_max             INTEGER,
    cpu_usage_percent_avg           NUMERIC(5,2),
    cpu_usage_percent_max           NUMERIC(5,2),
    active_threats_max              INTEGER DEFAULT 0,
    block_decisions_total_sum       BIGINT DEFAULT 0,
    collection_duration_ms_avg      INTEGER,
    sample_count                    INTEGER NOT NULL,
    created_at                      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY (time_bucket, agent_id, source)
);

CREATE INDEX idx_hourly_agent_source ON security_metrics_common_hourly(agent_id, source, time_bucket DESC);
CREATE INDEX idx_hourly_time ON security_metrics_common_hourly(time_bucket DESC);
```

### Step 3: Create Aggregation Functions

```sql
-- Function to aggregate raw data into 5-minute buckets
CREATE OR REPLACE FUNCTION aggregate_metrics_to_5min()
RETURNS INTEGER AS $$
DECLARE
    rows_aggregated INTEGER := 0;
BEGIN
    -- Aggregate data older than 24 hours into 5-minute buckets
    INSERT INTO security_metrics_common_5min (
        time_bucket, agent_id, source,
        alerts_generated_sum,
        events_processed_total_sum,
        events_processed_ok_sum,
        events_processed_failed_sum,
        processing_success_rate_avg,
        memory_usage_mb_avg,
        memory_usage_mb_max,
        cpu_usage_percent_avg,
        cpu_usage_percent_max,
        active_threats_max,
        block_decisions_total_sum,
        collection_duration_ms_avg,
        sample_count
    )
    SELECT
        date_trunc('hour', timestamp) +
            (floor(extract(minute from timestamp) / 5) * interval '5 minute') AS time_bucket,
        agent_id,
        source,
        SUM(alerts_generated),
        SUM(events_processed_total),
        SUM(events_processed_ok),
        SUM(events_processed_failed),
        AVG(processing_success_rate),
        AVG(memory_usage_mb),
        MAX(memory_usage_mb),
        AVG(cpu_usage_percent),
        MAX(cpu_usage_percent),
        MAX(active_threats),
        SUM(block_decisions_total),
        AVG(collection_duration_ms),
        COUNT(*)
    FROM security_metrics_common
    WHERE timestamp < NOW() - INTERVAL '24 hours'
      AND timestamp >= NOW() - INTERVAL '48 hours' -- Process last 24h window
    GROUP BY time_bucket, agent_id, source
    ON CONFLICT (time_bucket, agent_id, source) DO NOTHING;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;

    RETURN rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Function to delete old raw data after aggregation
CREATE OR REPLACE FUNCTION cleanup_raw_metrics()
RETURNS INTEGER AS $$
DECLARE
    rows_deleted INTEGER := 0;
BEGIN
    -- Delete raw data older than 24 hours (after it's been aggregated)
    DELETE FROM security_metrics_common
    WHERE timestamp < NOW() - INTERVAL '24 hours';

    GET DIAGNOSTICS rows_deleted = ROW_COUNT;

    RETURN rows_deleted;
END;
$$ LANGUAGE plpgsql;

-- Function to aggregate 5min data to hourly
CREATE OR REPLACE FUNCTION aggregate_5min_to_hourly()
RETURNS INTEGER AS $$
DECLARE
    rows_aggregated INTEGER := 0;
BEGIN
    INSERT INTO security_metrics_common_hourly (
        time_bucket, agent_id, source,
        alerts_generated_sum,
        events_processed_total_sum,
        events_processed_ok_sum,
        events_processed_failed_sum,
        processing_success_rate_avg,
        memory_usage_mb_avg,
        memory_usage_mb_max,
        cpu_usage_percent_avg,
        cpu_usage_percent_max,
        active_threats_max,
        block_decisions_total_sum,
        collection_duration_ms_avg,
        sample_count
    )
    SELECT
        date_trunc('hour', time_bucket) AS time_bucket,
        agent_id,
        source,
        SUM(alerts_generated_sum),
        SUM(events_processed_total_sum),
        SUM(events_processed_ok_sum),
        SUM(events_processed_failed_sum),
        AVG(processing_success_rate_avg),
        AVG(memory_usage_mb_avg),
        MAX(memory_usage_mb_max),
        AVG(cpu_usage_percent_avg),
        MAX(cpu_usage_percent_max),
        MAX(active_threats_max),
        SUM(block_decisions_total_sum),
        AVG(collection_duration_ms_avg),
        SUM(sample_count)
    FROM security_metrics_common_5min
    WHERE time_bucket < NOW() - INTERVAL '30 days'
      AND time_bucket >= NOW() - INTERVAL '60 days'
    GROUP BY time_bucket, agent_id, source
    ON CONFLICT (time_bucket, agent_id, source) DO NOTHING;

    GET DIAGNOSTICS rows_aggregated = ROW_COUNT;

    RETURN rows_aggregated;
END;
$$ LANGUAGE plpgsql;

-- Function to cleanup old 5min data
CREATE OR REPLACE FUNCTION cleanup_5min_metrics()
RETURNS INTEGER AS $$
DECLARE
    rows_deleted INTEGER := 0;
BEGIN
    DELETE FROM security_metrics_common_5min
    WHERE time_bucket < NOW() - INTERVAL '30 days';

    GET DIAGNOSTICS rows_deleted = ROW_COUNT;

    RETURN rows_deleted;
END;
$$ LANGUAGE plpgsql;
```

### Step 4: Schedule Automated Jobs with pg_cron

```sql
-- Run every hour: Aggregate 24h+ old data to 5min buckets
SELECT cron.schedule(
    'aggregate-metrics-5min',
    '0 * * * *',  -- Every hour at minute 0
    $$SELECT aggregate_metrics_to_5min();$$
);

-- Run every hour: Cleanup raw data older than 24h
SELECT cron.schedule(
    'cleanup-raw-metrics',
    '10 * * * *',  -- Every hour at minute 10 (after aggregation)
    $$SELECT cleanup_raw_metrics();$$
);

-- Run daily: Aggregate 30d+ old 5min data to hourly
SELECT cron.schedule(
    'aggregate-5min-hourly',
    '0 2 * * *',  -- Daily at 2 AM
    $$SELECT aggregate_5min_to_hourly();$$
);

-- Run daily: Cleanup 5min data older than 30 days
SELECT cron.schedule(
    'cleanup-5min-metrics',
    '30 2 * * *',  -- Daily at 2:30 AM
    $$SELECT cleanup_5min_metrics();$$
);

-- View scheduled jobs
SELECT * FROM cron.job;
```

### Step 5: Create Unified Query View

```sql
-- Unified view that queries the appropriate tier based on time range
CREATE OR REPLACE VIEW security_metrics_unified AS
-- Raw data (last 24 hours)
SELECT
    timestamp AS time,
    agent_id,
    source,
    alerts_generated,
    events_processed_total,
    events_processed_ok,
    events_processed_failed,
    processing_success_rate,
    memory_usage_mb,
    cpu_usage_percent,
    active_threats,
    block_decisions_total,
    collection_duration_ms,
    'raw' AS data_tier
FROM security_metrics_common
WHERE timestamp >= NOW() - INTERVAL '24 hours'

UNION ALL

-- 5-minute aggregates (1-30 days old)
SELECT
    time_bucket AS time,
    agent_id,
    source,
    alerts_generated_sum AS alerts_generated,
    events_processed_total_sum AS events_processed_total,
    events_processed_ok_sum AS events_processed_ok,
    events_processed_failed_sum AS events_processed_failed,
    processing_success_rate_avg AS processing_success_rate,
    memory_usage_mb_avg AS memory_usage_mb,
    cpu_usage_percent_avg AS cpu_usage_percent,
    active_threats_max AS active_threats,
    block_decisions_total_sum AS block_decisions_total,
    collection_duration_ms_avg AS collection_duration_ms,
    '5min' AS data_tier
FROM security_metrics_common_5min
WHERE time_bucket >= NOW() - INTERVAL '30 days'
  AND time_bucket < NOW() - INTERVAL '24 hours'

UNION ALL

-- Hourly aggregates (30-365 days old)
SELECT
    time_bucket AS time,
    agent_id,
    source,
    alerts_generated_sum AS alerts_generated,
    events_processed_total_sum AS events_processed_total,
    events_processed_ok_sum AS events_processed_ok,
    events_processed_failed_sum AS events_processed_failed,
    processing_success_rate_avg AS processing_success_rate,
    memory_usage_mb_avg AS memory_usage_mb,
    cpu_usage_percent_avg AS cpu_usage_percent,
    active_threats_max AS active_threats,
    block_decisions_total_sum AS block_decisions_total,
    collection_duration_ms_avg AS collection_duration_ms,
    'hourly' AS data_tier
FROM security_metrics_common_hourly
WHERE time_bucket < NOW() - INTERVAL '30 days';
```

---

## Alternative: Without pg_cron Extension

If pg_cron cannot be installed, use systemd timers or cron:

```bash
# /etc/systemd/system/privycs-metrics-compact.service
[Unit]
Description=Privycs Metrics Compaction Service
After=postgresql.service

[Service]
Type=oneshot
User=postgres
ExecStart=/usr/bin/psql -d privycs -c "SELECT aggregate_metrics_to_5min(); SELECT cleanup_raw_metrics();"
```

```bash
# /etc/systemd/system/privycs-metrics-compact.timer
[Unit]
Description=Run Privycs metrics compaction hourly

[Timer]
OnCalendar=hourly
Persistent=true

[Install]
WantedBy=timers.target
```

Enable with:
```bash
sudo systemctl enable privycs-metrics-compact.timer
sudo systemctl start privycs-metrics-compact.timer
```

---

## Expected Storage Savings

### Current State (No Compaction)
- **Raw data growth**: ~1.9 MB per 3 days = **~19 MB/month**
- **Projected 1 year**: ~228 MB (raw only)
- **Projected 1 year (all tables)**: ~800 MB

### With Compaction Strategy
- **Tier 1 (Raw, 24h)**: ~0.6 MB (constant)
- **Tier 2 (5min, 30d)**: ~3.8 MB (30x compression vs raw)
- **Tier 3 (Hourly, 1y)**: ~4.5 MB (12x compression vs 5min)
- **Total 1 year**: ~8.9 MB (**97% storage reduction**)

### Compression Ratios
- Raw → 5min: **30:1** (10s → 300s intervals)
- 5min → Hourly: **12:1** (300s → 3600s intervals)
- Raw → Hourly: **360:1** (10s → 3600s intervals)

---

## Application Changes Required

### Backend API Updates

The existing API endpoints need to query the unified view:

```go
// GetCommonMetricsHistory - Update to use unified view
func (r *SecurityMetricsRepository) GetCommonMetricsHistory(
    ctx context.Context,
    agentID string,
    source string,
    from time.Time,
    to time.Time,
) ([]SecurityMetricsCommon, error) {
    // Query will automatically select appropriate tier
    query := `
        SELECT
            time, agent_id, source,
            alerts_generated, events_processed_total, events_processed_ok,
            events_processed_failed, processing_success_rate,
            memory_usage_mb, cpu_usage_percent,
            active_threats, block_decisions_total,
            collection_duration_ms
        FROM security_metrics_unified
        WHERE agent_id = $1
          AND time >= $2
          AND time <= $3
    `
    // Add source filter if specified
    // ... rest of implementation
}
```

**No frontend changes needed** - API contract remains the same!

---

## Migration Plan

### Phase 1: Install and Test (Week 1)
1. Install pg_cron extension on dev/staging
2. Create archive tables
3. Create aggregation functions
4. Test aggregation with sample data
5. Verify query performance

### Phase 2: Deploy to Production (Week 2)
1. Create archive tables in production
2. Schedule jobs with conservative timing (off-peak hours)
3. Monitor first aggregation run
4. Validate data integrity

### Phase 3: Enable Cleanup (Week 3)
1. Verify aggregated data is correct
2. Enable automatic cleanup of raw data
3. Monitor disk usage trends

### Phase 4: Optimize (Week 4)
1. Add additional indexes if needed
2. Tune aggregation schedules
3. Implement monitoring/alerting for job failures

---

## Monitoring and Alerting

### Key Metrics to Monitor

1. **Table Sizes**: Track growth of all metric tables
2. **Aggregation Job Status**: Monitor pg_cron job success/failure
3. **Data Completeness**: Verify no gaps in aggregated data
4. **Query Performance**: Track API response times

### PostgreSQL Queries for Monitoring

```sql
-- Check job execution history
SELECT * FROM cron.job_run_details
ORDER BY start_time DESC
LIMIT 10;

-- Check table sizes
SELECT
    tablename,
    pg_size_pretty(pg_total_relation_size('public.' || tablename)) AS size,
    pg_total_relation_size('public.' || tablename) AS bytes
FROM pg_tables
WHERE tablename LIKE 'security_metrics%'
ORDER BY bytes DESC;

-- Check data coverage
SELECT
    'raw' AS tier,
    MIN(timestamp) AS oldest,
    MAX(timestamp) AS newest,
    COUNT(*) AS records
FROM security_metrics_common
UNION ALL
SELECT
    '5min' AS tier,
    MIN(time_bucket),
    MAX(time_bucket),
    COUNT(*)
FROM security_metrics_common_5min
UNION ALL
SELECT
    'hourly' AS tier,
    MIN(time_bucket),
    MAX(time_bucket),
    COUNT(*)
FROM security_metrics_common_hourly;
```

---

## Rollback Plan

If issues occur:

1. **Disable scheduled jobs**:
   ```sql
   SELECT cron.unschedule('aggregate-metrics-5min');
   SELECT cron.unschedule('cleanup-raw-metrics');
   ```

2. **Keep raw data**: Don't run cleanup functions

3. **Revert API changes**: Query original table only

4. **Archive cleanup**: Drop archive tables if needed
   ```sql
   DROP TABLE security_metrics_common_5min;
   DROP TABLE security_metrics_common_hourly;
   ```

---

## Future Enhancements

1. **TimescaleDB Migration**: Consider TimescaleDB for native time-series features
   - Automatic partitioning
   - Compression (90%+ storage reduction)
   - Continuous aggregates
   - Better query optimization

2. **Additional Archive Tiers**: Daily aggregates for multi-year retention

3. **Alerting Integration**: Prometheus metrics for job status

4. **Adaptive Retention**: Adjust retention based on disk usage

---

## Compliance Considerations

For systems requiring longer retention (GDPR, SOC2, etc.):

- **Audit Logs**: Keep decisions/bans indefinitely (separate tables)
- **Aggregated Metrics**: Keep hourly aggregates for 5+ years
- **Raw Data**: Can be safely deleted after aggregation (not audit data)

Current implementation already separates:
- **Metrics** (can be aggregated/deleted): `security_metrics_*`
- **Audit Records** (must be retained): `crowdsec_decisions`, `suricata_auto_bans`
