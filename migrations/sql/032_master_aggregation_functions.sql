-- Migration: Master aggregation functions for complete automation
-- Version: 0.7.1.164
-- Description: Creates master functions that aggregate ALL metric types in single calls

-- ============================================================================
-- TIER 1 MASTER: Raw Timeseries → 1min
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_all_to_1min()
RETURNS TABLE(metric_type TEXT, rows_aggregated BIGINT, execution_time_ms NUMERIC) AS $$
BEGIN
    RETURN QUERY SELECT 'network'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_network_to_1min() r;
    RETURN QUERY SELECT 'security_common'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_security_common_to_1min() r;
    RETURN QUERY SELECT 'security_source'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_security_source_to_1min() r;
    RETURN QUERY SELECT 'peer_traffic'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_peer_traffic_to_1min() r;
    RETURN QUERY SELECT 'server'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_server_to_1min() r;
    RETURN QUERY SELECT 'system'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_system_to_1min() r;
    RETURN QUERY SELECT 'wireguard'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_wireguard_to_1min() r;
    RETURN QUERY SELECT 'crowdsec'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_crowdsec_to_1min() r;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_all_to_1min() IS 'Master function: Aggregates ALL metrics (8 types) from timeseries to 1min. Run every 2 minutes via cron.';

-- ============================================================================
-- TIER 2 MASTER: 1min → 5min
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_all_1min_to_5min()
RETURNS TABLE(metric_type TEXT, rows_aggregated BIGINT, execution_time_ms NUMERIC) AS $$
BEGIN
    RETURN QUERY SELECT 'network'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_network_1min_to_5min() r;
    RETURN QUERY SELECT 'security_common'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_security_metrics_common_1min_to_5min() r;
    RETURN QUERY SELECT 'security_source'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_security_metrics_source_specific_1min_to_5min() r;
    RETURN QUERY SELECT 'peer_traffic'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_peer_traffic_metrics_1min_to_5min() r;
    RETURN QUERY SELECT 'server'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_server_metrics_1min_to_5min() r;
    RETURN QUERY SELECT 'system'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_system_1min_to_5min() r;
    RETURN QUERY SELECT 'wireguard'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_wireguard_1min_to_5min() r;
    RETURN QUERY SELECT 'crowdsec'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_crowdsec_metrics_1min_to_5min() r;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_all_1min_to_5min() IS 'Master function: Aggregates ALL metrics (8 types) from 1min to 5min. Run every 6 minutes via cron.';

-- ============================================================================
-- TIER 3 MASTER: 5min → hourly
-- ============================================================================
CREATE OR REPLACE FUNCTION aggregate_all_5min_to_hourly()
RETURNS TABLE(metric_type TEXT, rows_aggregated BIGINT, execution_time_ms NUMERIC) AS $$
BEGIN
    RETURN QUERY SELECT 'network'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_network_5min_to_hourly() r;
    RETURN QUERY SELECT 'security_common'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_security_metrics_common_5min_to_hourly() r;
    RETURN QUERY SELECT 'security_source'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_security_metrics_source_specific_5min_to_hourly() r;
    RETURN QUERY SELECT 'peer_traffic'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_peer_traffic_metrics_5min_to_hourly() r;
    RETURN QUERY SELECT 'server'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_server_metrics_5min_to_hourly() r;
    RETURN QUERY SELECT 'system'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_system_5min_to_hourly() r;
    RETURN QUERY SELECT 'wireguard'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_wireguard_5min_to_hourly() r;
    RETURN QUERY SELECT 'crowdsec'::TEXT, r.rows_aggregated, r.execution_time_ms FROM aggregate_crowdsec_metrics_5min_to_hourly() r;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION aggregate_all_5min_to_hourly() IS 'Master function: Aggregates ALL metrics (8 types) from 5min to hourly. Run every hour at xx:10 via cron.';

-- ============================================================================
-- CRON SCHEDULE (installed via crontab)
-- ============================================================================
-- */2 * * * * psql -U privycs -d privycs -c 'SELECT metric_type, rows_aggregated FROM aggregate_all_to_1min();' >> /home/privycs/projects/privycs/logs/1min-aggregation.log 2>&1
-- */6 * * * * psql -U privycs -d privycs -c 'SELECT metric_type, rows_aggregated FROM aggregate_all_1min_to_5min();' >> /home/privycs/projects/privycs/logs/5min-aggregation.log 2>&1
-- 10 * * * * psql -U privycs -d privycs -c 'SELECT metric_type, rows_aggregated FROM aggregate_all_5min_to_hourly();' >> /home/privycs/projects/privycs/logs/hourly-aggregation.log 2>&1
-- 5 0 * * * psql -U privycs -d privycs -c 'SELECT aggregate_all_metrics_to_daily_backfill();' >> /home/privycs/projects/privycs/logs/daily-aggregation.log 2>&1
