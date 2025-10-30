# Data Retention Frontend Configuration Requirements

## Overview

The data retention system must be fully configurable from the frontend, allowing administrators to customize retention policies per table, adjust aggregation intervals, and monitor storage efficiency in real-time.

## 1. CONFIGURABLE PARAMETERS

### 1.1 Per-Table Retention Policies

**TIER 1: Raw Data Retention**
```yaml
raw_data_retention:
  peer_traffic_metrics:
    enabled: true
    retention_hours: 6-48       # Default: 6 hours
    collection_interval: "4s"   # Read-only (from actual collection)
    estimated_size: "92 MB"     # Calculated dynamically

  wireguard_metrics_timeseries:
    enabled: true
    retention_hours: 6-48       # Default: 6 hours
    estimated_size: "79 MB"

  network_metrics_timeseries:
    enabled: true
    retention_hours: 12-72      # Default: 24 hours (lower frequency)
    estimated_size: "20 MB"

  system_metrics_timeseries:
    enabled: true
    retention_hours: 12-72      # Default: 24 hours
    estimated_size: "10 MB"
```

**TIER 2: 1-Minute Aggregates** (High-frequency tables only)
```yaml
one_minute_aggregates:
  peer_traffic_metrics:
    enabled: true
    retention_days: 3-14        # Default: 7 days
    aggregation_method: "AVG"   # AVG, SUM, MAX, MIN
    estimated_size: "10 MB"

  wireguard_metrics_timeseries:
    enabled: true
    retention_days: 3-14
    estimated_size: "10 MB"
```

**TIER 3: 5-Minute Aggregates**
```yaml
five_minute_aggregates:
  enabled: true                 # Global toggle
  retention_days: 14-90         # Default: 30 days
  tables:
    - peer_traffic_metrics
    - wireguard_metrics_timeseries
    - network_metrics_timeseries
    - system_metrics_timeseries
  estimated_size: "36 MB total"
```

**TIER 4: Hourly Aggregates**
```yaml
hourly_aggregates:
  enabled: true                 # Global toggle
  retention_days: 180-730       # Default: 365 days (1 year)
  tables:
    - peer_traffic_metrics
    - wireguard_metrics_timeseries
    - network_metrics_timeseries
    - system_metrics_timeseries
  estimated_size: "32 MB total"
```

### 1.2 Aggregation Schedule Configuration

```yaml
aggregation_schedule:
  # When to run aggregation jobs (pg_cron format)
  raw_to_1min:
    schedule: "5 * * * *"       # Every hour at :05
    enabled: true
    last_run: "2025-08-30 14:05:00"
    duration_ms: 2500
    rows_processed: 154800

  one_min_to_5min:
    schedule: "10 3 * * *"      # Daily at 03:10
    enabled: true
    last_run: "2025-08-30 03:10:00"
    duration_ms: 4200
    rows_processed: 10080

  five_min_to_hourly:
    schedule: "15 3 * * *"      # Daily at 03:15
    enabled: true
    last_run: "2025-08-30 03:15:00"
    duration_ms: 1800
    rows_processed: 2016
```

### 1.3 Cleanup Schedule Configuration

```yaml
cleanup_schedule:
  raw_data_cleanup:
    schedule: "15 * * * *"      # Every hour at :15
    enabled: true
    safety_check: true          # Only delete if aggregates exist

  one_min_cleanup:
    schedule: "20 3 * * *"      # Daily at 03:20
    enabled: true

  five_min_cleanup:
    schedule: "25 3 * * *"      # Daily at 03:25
    enabled: true

  hourly_cleanup:
    schedule: "0 4 1 * *"       # Monthly on 1st at 04:00
    enabled: true
```

### 1.4 Storage Presets

Pre-configured retention strategies for common use cases:

```yaml
presets:
  minimal_storage:
    description: "Minimize storage - 7 days history"
    target_size: "150 MB"
    raw_retention: 6h
    one_min_retention: 3d
    five_min_retention: 7d
    hourly_retention: 0d (disabled)

  balanced:
    description: "Balance storage and history - 30 days"
    target_size: "280 MB"
    raw_retention: 6h
    one_min_retention: 7d
    five_min_retention: 30d
    hourly_retention: 0d (disabled)

  compliance_365:
    description: "1-year retention for compliance"
    target_size: "350 MB"
    raw_retention: 24h
    one_min_retention: 7d
    five_min_retention: 30d
    hourly_retention: 365d

  extended_730:
    description: "2-year retention for long-term analysis"
    target_size: "450 MB"
    raw_retention: 24h
    one_min_retention: 14d
    five_min_retention: 90d
    hourly_retention: 730d

  custom:
    description: "User-defined retention policy"
    allows_custom_values: true
```

## 2. FRONTEND UI COMPONENTS

### 2.1 Dashboard Overview Widget

**Location**: Main Dashboard or Settings → Data Retention

**Features**:
- Current database size (16 GB) with visual gauge
- Projected size with retention (280 MB)
- Savings percentage (98.3% reduction)
- Storage trend chart (30-day history)
- Active retention policy preset
- Quick toggle: Enable/Disable retention system

**Visual Elements**:
```
┌─────────────────────────────────────────────────────────────┐
│ Data Retention Status                                       │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Current Size: 16.0 GB  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ │
│  Target Size:  280 MB   ━━                                  │
│                                                             │
│  Storage Savings: 98.3% (15.7 GB freed)                    │
│                                                             │
│  Active Policy: Balanced (30 days history)                 │
│  Last Aggregation: 2 hours ago                             │
│  Next Cleanup: in 45 minutes                               │
│                                                             │
│  [View Details]  [Change Policy]  [⚙️ Configure]           │
└─────────────────────────────────────────────────────────────┘
```

### 2.2 Retention Policy Configuration Page

**Route**: `/settings/data-retention`

**Sections**:

#### A. Policy Preset Selection
```
┌─────────────────────────────────────────────────────────────┐
│ Choose Retention Policy                                     │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│ ( ) Minimal Storage    150 MB  │  7 days history           │
│ (•) Balanced          280 MB  │  30 days history          │
│ ( ) Compliance 365    350 MB  │  1 year history           │
│ ( ) Extended 730      450 MB  │  2 years history          │
│ ( ) Custom            ???     │  Configure manually        │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### B. Per-Tier Configuration (when "Custom" selected)
```
┌─────────────────────────────────────────────────────────────┐
│ Tier 1: Raw Data (Real-time)                   [✓] Enabled │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Retention Period: [6] hours  (min: 6, max: 48)            │
│  Estimated Size: 92 MB                                     │
│                                                             │
│  Per Table:                                                │
│  ✓ peer_traffic_metrics      92 MB   258/min              │
│  ✓ wireguard_metrics         79 MB   219/min              │
│  ✓ network_metrics           20 MB    55/min              │
│  ✓ system_metrics            10 MB    15/min              │
│                                                             │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│ Tier 2: 1-Minute Aggregates                    [✓] Enabled │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Retention Period: [7] days  (min: 3, max: 14)             │
│  Aggregation Method: [Average ▼]                           │
│  Estimated Size: 20 MB                                     │
│                                                             │
│  Applies to: peer_traffic, wireguard_metrics               │
│  (High-frequency tables only)                              │
│                                                             │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│ Tier 3: 5-Minute Aggregates                    [✓] Enabled │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Retention Period: [30] days  (min: 14, max: 90)           │
│  Estimated Size: 36 MB                                     │
│                                                             │
│  Applies to: All metric tables                             │
│                                                             │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│ Tier 4: Hourly Aggregates                      [✓] Enabled │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Retention Period: [365] days  (min: 180, max: 730)        │
│  Estimated Size: 32 MB                                     │
│                                                             │
│  Applies to: All metric tables                             │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### C. Schedule Configuration
```
┌─────────────────────────────────────────────────────────────┐
│ Aggregation & Cleanup Schedule                             │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Aggregation Jobs:                                         │
│  • Raw → 1min:        Every hour at :05     [✓] Enabled   │
│  • 1min → 5min:       Daily at 03:10        [✓] Enabled   │
│  • 5min → Hourly:     Daily at 03:15        [✓] Enabled   │
│                                                             │
│  Cleanup Jobs:                                             │
│  • Raw data:          Every hour at :15     [✓] Enabled   │
│  • 1min data:         Daily at 03:20        [✓] Enabled   │
│  • 5min data:         Daily at 03:25        [✓] Enabled   │
│  • Hourly data:       Monthly on 1st        [✓] Enabled   │
│                                                             │
│  ⚠️  Custom schedules require cron syntax knowledge        │
│  [Advanced Schedule Editor]                                │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### D. Safety & Validation
```
┌─────────────────────────────────────────────────────────────┐
│ Safety Settings                                             │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  [✓] Safety checks before cleanup                          │
│      Only delete raw data after verifying aggregates exist │
│                                                             │
│  [✓] Dry-run mode for first execution                      │
│      Show what would be deleted without actually deleting  │
│                                                             │
│  [✓] Email notifications for cleanup jobs                  │
│      Send report after each cleanup (admin@privycs.com)    │
│                                                             │
│  Emergency Rollback:                                       │
│  [⚠️ Disable All Retention Jobs]                           │
│  (Stops automated cleanup, preserves all data)             │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 2.3 Monitoring & Analytics Page

**Route**: `/settings/data-retention/monitoring`

**Features**:

#### A. Storage Trend Chart
- 30-day database size history
- Projected size without retention (dotted line)
- Actual size with retention
- Savings area highlighted

#### B. Per-Table Breakdown
```
┌─────────────────────────────────────────────────────────────┐
│ Table Storage Analysis                                      │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  peer_traffic_metrics:                                     │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ 8.2 GB → 119 MB │
│  Raw: 92 MB  1min: 10 MB  5min: 9 MB  Hourly: 8 MB        │
│  Reduction: 99.8%                                          │
│                                                             │
│  wireguard_metrics_timeseries:                             │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ 5.5 GB → 106 MB      │
│  Raw: 79 MB  1min: 10 MB  5min: 9 MB  Hourly: 8 MB        │
│  Reduction: 99.7%                                          │
│                                                             │
│  [View All Tables]                                         │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### C. Job Execution History
```
┌─────────────────────────────────────────────────────────────┐
│ Recent Aggregation Jobs                                     │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  2025-08-30 14:05  Raw→1min   ✓ Success  2.5s  154,800 rows│
│  2025-08-30 13:15  Cleanup    ✓ Success  1.2s   92,880 del │
│  2025-08-30 13:05  Raw→1min   ✓ Success  2.3s  154,500 rows│
│  2025-08-30 03:25  5min clean ✓ Success  0.8s    8,640 del │
│  2025-08-30 03:15  5min→Hour  ✓ Success  1.8s    2,016 rows│
│  2025-08-30 03:10  1min→5min  ✓ Success  4.2s   10,080 rows│
│                                                             │
│  [View Full History]  [Export Log]                         │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### D. Data Integrity Verification
```
┌─────────────────────────────────────────────────────────────┐
│ Data Integrity Status                                       │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ✓ No gaps in 1-minute aggregates                          │
│  ✓ No orphaned raw data (all aggregated)                   │
│  ✓ Clean tier separation (no overlaps)                     │
│  ✓ All indexes healthy                                     │
│                                                             │
│  Last Verification: 30 minutes ago                         │
│  Next Verification: in 30 minutes                          │
│                                                             │
│  [Run Manual Verification]                                 │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## 3. API ENDPOINTS

### 3.1 Configuration Management

```typescript
// Get current retention configuration
GET /api/v1/data-retention/config
Response: {
  preset: "balanced",
  raw_retention_hours: 6,
  one_min_retention_days: 7,
  five_min_retention_days: 30,
  hourly_retention_days: 365,
  enabled: true,
  tables: {
    peer_traffic_metrics: { enabled: true, raw_retention_hours: 6 },
    wireguard_metrics_timeseries: { enabled: true, raw_retention_hours: 6 },
    network_metrics_timeseries: { enabled: true, raw_retention_hours: 24 },
    system_metrics_timeseries: { enabled: true, raw_retention_hours: 24 }
  }
}

// Update retention configuration
PUT /api/v1/data-retention/config
Body: {
  preset: "custom",
  raw_retention_hours: 12,
  one_min_retention_days: 14,
  five_min_retention_days: 60,
  hourly_retention_days: 730
}
Response: {
  success: true,
  estimated_size: "420 MB",
  estimated_savings: "97.4%",
  changes_applied: true
}

// Apply preset
POST /api/v1/data-retention/preset/{preset_name}
Response: {
  success: true,
  preset: "compliance_365",
  config: { ... },
  estimated_size: "350 MB"
}
```

### 3.2 Monitoring & Status

```typescript
// Get current storage status
GET /api/v1/data-retention/status
Response: {
  current_size_bytes: 17179869184,  // 16 GB
  current_size_human: "16.0 GB",
  target_size_bytes: 293601280,     // 280 MB
  target_size_human: "280 MB",
  savings_percent: 98.3,
  savings_bytes: 16886267904,       // 15.7 GB
  per_table: [
    {
      table: "peer_traffic_metrics",
      current_size: "8.2 GB",
      target_size: "119 MB",
      raw_size: "92 MB",
      one_min_size: "10 MB",
      five_min_size: "9 MB",
      hourly_size: "8 MB",
      reduction_percent: 99.8
    },
    // ... other tables
  ]
}

// Get storage trend history
GET /api/v1/data-retention/trend?days=30
Response: {
  data_points: [
    { date: "2025-08-01", actual_size_mb: 15800, projected_size_mb: 15800 },
    { date: "2025-08-02", actual_size_mb: 16100, projected_size_mb: 16230 },
    // ... 30 days
    { date: "2025-08-30", actual_size_mb: 280, projected_size_mb: 28500 }
  ]
}

// Get job execution history
GET /api/v1/data-retention/jobs?limit=50
Response: {
  jobs: [
    {
      job_id: 1234,
      job_name: "aggregate-peer-traffic-1min",
      start_time: "2025-08-30T14:05:00Z",
      end_time: "2025-08-30T14:05:02Z",
      duration_ms: 2500,
      status: "succeeded",
      rows_processed: 154800,
      return_message: null
    },
    // ... more jobs
  ]
}

// Get data integrity status
GET /api/v1/data-retention/integrity
Response: {
  missing_buckets: 0,
  orphaned_records: 0,
  tier_overlaps: 0,
  index_health: "healthy",
  last_check: "2025-08-30T14:30:00Z",
  issues: []
}
```

### 3.3 Job Management

```typescript
// Manually trigger aggregation
POST /api/v1/data-retention/aggregate
Body: {
  tier: "1min",  // "1min", "5min", "hourly", or "all"
  dry_run: false
}
Response: {
  success: true,
  rows_aggregated: 154800,
  time_taken_ms: 2500,
  tables_processed: ["peer_traffic_metrics", "wireguard_metrics_timeseries"]
}

// Manually trigger cleanup
POST /api/v1/data-retention/cleanup
Body: {
  tier: "raw",  // "raw", "1min", "5min", "hourly"
  dry_run: false,
  safety_check: true
}
Response: {
  success: true,
  rows_deleted: 92880,
  time_taken_ms: 1200,
  space_freed_mb: 216,
  safety_check_passed: true
}

// Emergency: Disable all retention jobs
POST /api/v1/data-retention/emergency-disable
Response: {
  success: true,
  jobs_disabled: 7,
  message: "All retention jobs disabled. Raw data collection continues."
}

// Re-enable retention jobs
POST /api/v1/data-retention/enable
Response: {
  success: true,
  jobs_enabled: 7,
  next_run_times: {
    "aggregate-peer-traffic-1min": "2025-08-30T15:05:00Z",
    // ...
  }
}

// Verify data integrity
POST /api/v1/data-retention/verify
Response: {
  success: true,
  missing_buckets: 0,
  orphaned_records: 0,
  tier_overlaps: 0,
  index_health: "healthy",
  verification_time_ms: 450
}
```

## 4. DATABASE SCHEMA FOR CONFIGURATION

```sql
-- Retention policy configuration
CREATE TABLE data_retention_config (
    id                      SERIAL PRIMARY KEY,
    preset                  VARCHAR(50) NOT NULL,  -- 'minimal_storage', 'balanced', etc.
    raw_retention_hours     INTEGER NOT NULL DEFAULT 6,
    one_min_retention_days  INTEGER NOT NULL DEFAULT 7,
    five_min_retention_days INTEGER NOT NULL DEFAULT 30,
    hourly_retention_days   INTEGER NOT NULL DEFAULT 365,
    enabled                 BOOLEAN NOT NULL DEFAULT true,
    created_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_by              VARCHAR(255)  -- User who made the change
);

-- Per-table retention overrides
CREATE TABLE data_retention_table_config (
    id                      SERIAL PRIMARY KEY,
    table_name              VARCHAR(255) NOT NULL UNIQUE,
    enabled                 BOOLEAN NOT NULL DEFAULT true,
    raw_retention_hours     INTEGER,  -- NULL = use global default
    one_min_retention_days  INTEGER,
    five_min_retention_days INTEGER,
    hourly_retention_days   INTEGER,
    created_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Job execution audit log
CREATE TABLE data_retention_job_log (
    id                  SERIAL PRIMARY KEY,
    job_name            VARCHAR(255) NOT NULL,
    job_type            VARCHAR(50) NOT NULL,  -- 'aggregation', 'cleanup'
    tier                VARCHAR(50),           -- 'raw', '1min', '5min', 'hourly'
    start_time          TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time            TIMESTAMP WITH TIME ZONE,
    duration_ms         INTEGER,
    status              VARCHAR(50) NOT NULL,  -- 'running', 'succeeded', 'failed'
    rows_processed      BIGINT,
    rows_deleted        BIGINT,
    space_freed_mb      INTEGER,
    error_message       TEXT,
    triggered_by        VARCHAR(50) NOT NULL   -- 'cron', 'manual', 'api'
);

CREATE INDEX idx_job_log_time ON data_retention_job_log(start_time DESC);
CREATE INDEX idx_job_log_status ON data_retention_job_log(status, start_time DESC);

-- Storage trend history (snapshot daily)
CREATE TABLE data_retention_storage_history (
    id                  SERIAL PRIMARY KEY,
    snapshot_date       DATE NOT NULL UNIQUE,
    total_size_bytes    BIGINT NOT NULL,
    raw_size_bytes      BIGINT NOT NULL,
    one_min_size_bytes  BIGINT,
    five_min_size_bytes BIGINT,
    hourly_size_bytes   BIGINT,
    per_table_sizes     JSONB,  -- Detailed breakdown
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_storage_history_date ON data_retention_storage_history(snapshot_date DESC);
```

## 5. IMPLEMENTATION PHASES

### Phase 1: Backend Infrastructure (Week 1)
1. Apply migration 015 (peer_traffic_metrics aggregation tables + functions)
2. Create retention configuration tables
3. Implement configuration API endpoints
4. Implement status/monitoring API endpoints
5. Create automated daily storage snapshot job

### Phase 2: Frontend Configuration UI (Week 1-2)
1. Create `/settings/data-retention` page
2. Implement preset selector
3. Implement custom tier configuration
4. Add storage dashboard widget
5. Create monitoring/analytics page

### Phase 3: Job Management (Week 2)
1. Implement manual job trigger endpoints
2. Create job execution history view
3. Add emergency disable/enable controls
4. Implement dry-run mode
5. Add email notifications

### Phase 4: Expansion to All Tables (Week 3)
1. Apply migrations for remaining 3 tables:
   - wireguard_metrics_timeseries
   - network_metrics_timeseries
   - system_metrics_timeseries
2. Test per-table configuration overrides
3. Verify data integrity across all tiers
4. Performance optimization

### Phase 5: Production Hardening (Week 4)
1. Comprehensive testing (unit + integration)
2. Performance benchmarks
3. Disaster recovery procedures
4. Documentation and training
5. Gradual rollout with monitoring

## 6. EXPECTED RESULTS

### Before Retention (Current):
```
Total Database: 16.0 GB
├── peer_traffic_metrics:        8.2 GB (51%)
├── wireguard_metrics:           5.5 GB (34%)
├── network_metrics:             1.3 GB (8%)
├── system_metrics:              506 MB (3%)
└── Other tables:                500 MB (3%)

Growth: 430 MB/day = 13 GB/month
Projected 1 year: 146 GB
```

### After Retention (Balanced Preset - 30 days):
```
Total Database: 280 MB (98.3% reduction)
├── peer_traffic_metrics:        119 MB
│   ├── Raw (6h):               92 MB
│   ├── 1min (7d):              10 MB
│   ├── 5min (30d):             9 MB
│   └── Hourly (365d):          8 MB
├── wireguard_metrics:           106 MB
├── network_metrics:             37 MB
├── system_metrics:              18 MB
└── Other tables:                500 MB (unchanged)

Growth: 0 MB/day (stable)
Projected 1 year: 280 MB (stable)
```

### Storage Savings:
- Immediate: 15.7 GB freed
- Monthly: 13 GB growth prevented
- Yearly: 130 GB growth prevented
- Total 1-year savings: 145.7 GB (99.8% reduction vs no retention)

## 7. COMPLIANCE & SAFETY

### GDPR Compliance:
- Configurable retention periods meet data minimization requirements
- Audit trail of all configuration changes
- User-controlled data lifecycle

### SOC 2 Compliance:
- Automated data retention policies
- Comprehensive audit logging
- Data integrity verification

### Safety Mechanisms:
- Dry-run mode before production execution
- Safety checks (verify aggregates before cleanup)
- Emergency disable (stop all jobs instantly)
- Rollback capability (re-aggregate from backups)
- Per-table granular control

## 8. MONITORING & ALERTING

### Key Metrics to Monitor:
- Database size trend
- Job execution success rate
- Aggregation lag (time between collection and aggregation)
- Data integrity violations
- Disk space utilization

### Alert Conditions:
- Job failure rate > 5%
- Database size growth > 10% over target
- Missing aggregate buckets detected
- Aggregation lag > 2 hours
- Disk space < 20% free

## 9. NEXT STEPS

1. **Review this strategy** - Confirm approach and requirements
2. **Design approval** - Validate frontend UI mockups
3. **Implementation start** - Begin Phase 1 backend work
4. **Incremental deployment** - Start with peer_traffic_metrics only
5. **Production validation** - Monitor for 1 week before expanding

---

**TOTAL IMPLEMENTATION ESTIMATE**: 3-4 weeks
**EXPECTED STORAGE REDUCTION**: 98.3% (16 GB → 280 MB)
**EXPECTED COST SAVINGS**: Significant reduction in database storage costs
**RISK LEVEL**: Low (incremental deployment, comprehensive safety checks)
