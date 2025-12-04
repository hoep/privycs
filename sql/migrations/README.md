# SQL Migrations and Database Fixes

This directory contains SQL migration scripts for database schema changes, fixes, and improvements.

## Recent Migrations

### fix_connected_clients_daily_aggregation.sql (2025-12-04)

**Problem:** Connected Clients 1M chart showed only 2 bars (27.11 and 28.11) instead of 30 days.

**Root Cause:**
- `aggregate_connected_clients_hourly_to_daily()` function had hardcoded 2-day window
- When AggregationWorker failed to run for multiple days, data gaps were permanent
- Function only aggregated `NOW() - INTERVAL '2 days'` to `NOW()`

**Solution:**
- Improved function to automatically detect last aggregated day
- Calculates ALL missing days since last successful run
- Safe to run multiple times (uses `ON CONFLICT DO UPDATE`)
- No data loss even if worker fails for weeks

**Impact:**
- 1M chart now shows complete 30-day history
- Automatic gap filling on every run
- Manual backfill capability for historical data

**Deployment:**
```sql
-- Apply migration
\i sql/migrations/fix_connected_clients_daily_aggregation.sql

-- Or run directly
psql -U privycs -d privycs -f sql/migrations/fix_connected_clients_daily_aggregation.sql
```

**Verification:**
```sql
-- Check recent data completeness
SELECT COUNT(*), MIN(day), MAX(day)
FROM connected_clients_daily
WHERE day >= NOW() - INTERVAL '30 days';

-- Test function (should return 0 rows if no gaps)
SELECT * FROM aggregate_connected_clients_hourly_to_daily();
```

## Migration Naming Convention

- `fix_*.sql` - Bug fixes and corrections to existing functions/tables
- `add_*.sql` - New features, tables, or functions
- `update_*.sql` - Schema changes to existing tables
- `optimize_*.sql` - Performance improvements and index additions

## Testing Migrations

Before applying to production:

1. **Backup database:**
   ```bash
   pg_dump -U privycs privycs > backup_$(date +%Y%m%d).sql
   ```

2. **Test on development database:**
   ```bash
   psql -U privycs -d privycs_dev -f migration_file.sql
   ```

3. **Verify results:**
   - Check function behavior
   - Verify data integrity
   - Test affected API endpoints

4. **Apply to production:**
   ```bash
   psql -U privycs -d privycs -f migration_file.sql
   ```

## Rollback Procedures

Most migrations include verification steps but no automatic rollback. To rollback:

1. Restore from backup (safest)
2. Manually revert function to previous version (if available)
3. Contact database admin for assistance

## Related Files

- `/cmd/gateway/aggregation_worker.go` - Calls daily aggregation functions
- `/cmd/gateway/agent_metrics_history.go` - Uses aggregated data for API endpoints
- `/frontend/src/components/charts/ConnectedClientsChart.vue` - Displays aggregated data
