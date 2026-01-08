-- ============================================================================
-- MONITORING INTERVALS EXTENSION MIGRATION
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-01-08
-- Description: Extends agent monitoring intervals configuration
--              - Renames wireguard_monitor_interval to vpn_monitor_interval
--              - Adds vpn_traffic_metrics_interval for Shield/OpenVPN traffic collection
--              - Adds overlay_health_check_interval for WireGuard/OpenVPN overlay health
-- ============================================================================

BEGIN;

-- ============================================================================
-- PART 1: RENAME wireguard_monitor_interval TO vpn_monitor_interval
-- ============================================================================
-- This interval now covers BOTH WireGuard AND OpenVPN config change detection

ALTER TABLE agent_configurations
    RENAME COLUMN wireguard_monitor_interval TO vpn_monitor_interval;

COMMENT ON COLUMN agent_configurations.vpn_monitor_interval IS
    'VPN config change detection interval (WireGuard + OpenVPN). Detects manual changes to config files and syncs with database.';

-- ============================================================================
-- PART 2: ADD NEW INTERVAL COLUMNS
-- ============================================================================

-- VPN Traffic Metrics Interval (Shield Metrics + OpenVPN Traffic collection)
ALTER TABLE agent_configurations
    ADD COLUMN IF NOT EXISTS vpn_traffic_metrics_interval VARCHAR(20) DEFAULT '30s';

COMMENT ON COLUMN agent_configurations.vpn_traffic_metrics_interval IS
    'VPN traffic metrics collection interval. Collects TransferRX/TX for WireGuard Shield and bytes_sent/received for OpenVPN clients.';

-- Overlay Health Check Interval (WireGuard + OpenVPN Overlay exits health and recovery)
ALTER TABLE agent_configurations
    ADD COLUMN IF NOT EXISTS overlay_health_check_interval VARCHAR(20) DEFAULT '5m';

COMMENT ON COLUMN agent_configurations.overlay_health_check_interval IS
    'Overlay exit health check and recovery interval. Monitors WireGuard and OpenVPN overlay exits, collects latency and traffic metrics, triggers auto-recovery.';

-- ============================================================================
-- PART 3: UPDATE EXISTING ROWS WITH DEFAULTS
-- ============================================================================

UPDATE agent_configurations
SET
    vpn_traffic_metrics_interval = COALESCE(vpn_traffic_metrics_interval, '30s'),
    overlay_health_check_interval = COALESCE(overlay_health_check_interval, '5m')
WHERE vpn_traffic_metrics_interval IS NULL
   OR overlay_health_check_interval IS NULL;

-- ============================================================================
-- PART 4: UPDATE INDEX FOR NEW COLUMNS
-- ============================================================================

DROP INDEX IF EXISTS idx_agent_configs_intervals;

CREATE INDEX idx_agent_configs_intervals ON agent_configurations (
    agent_id,
    metrics_collection_interval,
    vpn_monitor_interval,
    vpn_traffic_metrics_interval,
    overlay_health_check_interval,
    crowdsec_report_interval
);

-- ============================================================================
-- PART 5: VERIFICATION
-- ============================================================================

DO $$
DECLARE
    v_col_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_col_count
    FROM information_schema.columns
    WHERE table_name = 'agent_configurations'
    AND column_name IN ('vpn_monitor_interval', 'vpn_traffic_metrics_interval', 'overlay_health_check_interval');

    IF v_col_count < 3 THEN
        RAISE EXCEPTION 'Expected 3 VPN interval columns, got %', v_col_count;
    END IF;

    RAISE NOTICE 'Monitoring intervals extension migration completed successfully';
    RAISE NOTICE 'New columns: vpn_monitor_interval (renamed), vpn_traffic_metrics_interval, overlay_health_check_interval';
END $$;

COMMIT;

SELECT 'Monitoring intervals extension migration completed' AS status;
