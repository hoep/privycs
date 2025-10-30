-- Migration: 019_complete_metrics_aggregation_tables.sql
-- Purpose: Create missing aggregation tables (1min, 5min, hourly) for all metrics tables
-- Created: 2025-10-30
-- Strategy: Comprehensive aggregation infrastructure for all time-series metrics

-- ============================================================================
-- CROWDSEC METRICS AGGREGATIONS
-- ============================================================================

-- 1-Minute Aggregation for crowdsec_metrics
CREATE TABLE IF NOT EXISTS crowdsec_metrics_1min (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- Event Metrics (averages)
    events_processed_avg DOUBLE PRECISION DEFAULT 0,
    events_dropped_avg DOUBLE PRECISION DEFAULT 0,

    -- Decision Metrics (averages)
    decisions_total_avg DOUBLE PRECISION DEFAULT 0,
    decisions_ban_avg DOUBLE PRECISION DEFAULT 0,
    decisions_captcha_avg DOUBLE PRECISION DEFAULT 0,

    -- Scenario Metrics (averages)
    scenarios_triggered_avg DOUBLE PRECISION DEFAULT 0,

    -- API Metrics (averages)
    api_requests_avg DOUBLE PRECISION DEFAULT 0,
    api_errors_avg DOUBLE PRECISION DEFAULT 0,

    -- Sample count for statistical accuracy
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_1min_time
    ON crowdsec_metrics_1min (time DESC);
CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_1min_server
    ON crowdsec_metrics_1min (server_id, time DESC);

-- 5-Minute Aggregation for crowdsec_metrics
CREATE TABLE IF NOT EXISTS crowdsec_metrics_5min (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- Event Metrics (averages)
    events_processed_avg DOUBLE PRECISION DEFAULT 0,
    events_dropped_avg DOUBLE PRECISION DEFAULT 0,

    -- Decision Metrics (averages)
    decisions_total_avg DOUBLE PRECISION DEFAULT 0,
    decisions_ban_avg DOUBLE PRECISION DEFAULT 0,
    decisions_captcha_avg DOUBLE PRECISION DEFAULT 0,

    -- Scenario Metrics (averages)
    scenarios_triggered_avg DOUBLE PRECISION DEFAULT 0,

    -- API Metrics (averages)
    api_requests_avg DOUBLE PRECISION DEFAULT 0,
    api_errors_avg DOUBLE PRECISION DEFAULT 0,

    -- Sample count for statistical accuracy
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_5min_time
    ON crowdsec_metrics_5min (time DESC);
CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_5min_server
    ON crowdsec_metrics_5min (server_id, time DESC);

-- Hourly Aggregation for crowdsec_metrics
CREATE TABLE IF NOT EXISTS crowdsec_metrics_hourly (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- Event Metrics (averages)
    events_processed_avg DOUBLE PRECISION DEFAULT 0,
    events_dropped_avg DOUBLE PRECISION DEFAULT 0,

    -- Decision Metrics (averages)
    decisions_total_avg DOUBLE PRECISION DEFAULT 0,
    decisions_ban_avg DOUBLE PRECISION DEFAULT 0,
    decisions_captcha_avg DOUBLE PRECISION DEFAULT 0,

    -- Scenario Metrics (averages)
    scenarios_triggered_avg DOUBLE PRECISION DEFAULT 0,

    -- API Metrics (averages)
    api_requests_avg DOUBLE PRECISION DEFAULT 0,
    api_errors_avg DOUBLE PRECISION DEFAULT 0,

    -- Sample count for statistical accuracy
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_hourly_time
    ON crowdsec_metrics_hourly (time DESC);
CREATE INDEX IF NOT EXISTS idx_crowdsec_metrics_hourly_server
    ON crowdsec_metrics_hourly (server_id, time DESC);

-- ============================================================================
-- SERVER METRICS AGGREGATIONS
-- ============================================================================

-- 1-Minute Aggregation for server_metrics_timeseries
CREATE TABLE IF NOT EXISTS server_metrics_1min (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- CPU Metrics
    cpu_percent_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load1_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load5_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load15_avg DOUBLE PRECISION DEFAULT 0,

    -- Memory Metrics
    memory_percent_avg DOUBLE PRECISION DEFAULT 0,
    memory_used_avg BIGINT DEFAULT 0,
    memory_available_avg BIGINT DEFAULT 0,

    -- Disk Metrics
    disk_percent_avg DOUBLE PRECISION DEFAULT 0,
    disk_used_avg BIGINT DEFAULT 0,
    disk_free_avg BIGINT DEFAULT 0,

    -- Network Metrics (summed)
    network_rx_bytes_sum BIGINT DEFAULT 0,
    network_tx_bytes_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_server_metrics_1min_time
    ON server_metrics_1min (time DESC);
CREATE INDEX IF NOT EXISTS idx_server_metrics_1min_server
    ON server_metrics_1min (server_id, time DESC);

-- 5-Minute Aggregation for server_metrics_timeseries
CREATE TABLE IF NOT EXISTS server_metrics_5min (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- CPU Metrics
    cpu_percent_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load1_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load5_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load15_avg DOUBLE PRECISION DEFAULT 0,

    -- Memory Metrics
    memory_percent_avg DOUBLE PRECISION DEFAULT 0,
    memory_used_avg BIGINT DEFAULT 0,
    memory_available_avg BIGINT DEFAULT 0,

    -- Disk Metrics
    disk_percent_avg DOUBLE PRECISION DEFAULT 0,
    disk_used_avg BIGINT DEFAULT 0,
    disk_free_avg BIGINT DEFAULT 0,

    -- Network Metrics (summed)
    network_rx_bytes_sum BIGINT DEFAULT 0,
    network_tx_bytes_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_server_metrics_5min_time
    ON server_metrics_5min (time DESC);
CREATE INDEX IF NOT EXISTS idx_server_metrics_5min_server
    ON server_metrics_5min (server_id, time DESC);

-- Hourly Aggregation for server_metrics_timeseries
CREATE TABLE IF NOT EXISTS server_metrics_hourly (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- CPU Metrics
    cpu_percent_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load1_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load5_avg DOUBLE PRECISION DEFAULT 0,
    cpu_load15_avg DOUBLE PRECISION DEFAULT 0,

    -- Memory Metrics
    memory_percent_avg DOUBLE PRECISION DEFAULT 0,
    memory_used_avg BIGINT DEFAULT 0,
    memory_available_avg BIGINT DEFAULT 0,

    -- Disk Metrics
    disk_percent_avg DOUBLE PRECISION DEFAULT 0,
    disk_used_avg BIGINT DEFAULT 0,
    disk_free_avg BIGINT DEFAULT 0,

    -- Network Metrics (summed)
    network_rx_bytes_sum BIGINT DEFAULT 0,
    network_tx_bytes_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_server_metrics_hourly_time
    ON server_metrics_hourly (time DESC);
CREATE INDEX IF NOT EXISTS idx_server_metrics_hourly_server
    ON server_metrics_hourly (server_id, time DESC);

-- ============================================================================
-- SECURITY METRICS AGGREGATIONS (Common)
-- ============================================================================

-- 1-Minute Aggregation for security_metrics_common
CREATE TABLE IF NOT EXISTS security_metrics_common_1min (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- Ban Metrics
    total_bans_avg DOUBLE PRECISION DEFAULT 0,
    active_bans_avg DOUBLE PRECISION DEFAULT 0,
    expired_bans_avg DOUBLE PRECISION DEFAULT 0,

    -- Firewall Metrics
    firewall_rules_avg DOUBLE PRECISION DEFAULT 0,
    blocked_packets_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_security_metrics_common_1min_time
    ON security_metrics_common_1min (time DESC);
CREATE INDEX IF NOT EXISTS idx_security_metrics_common_1min_server
    ON security_metrics_common_1min (server_id, time DESC);

-- 5-Minute Aggregation for security_metrics_common
CREATE TABLE IF NOT EXISTS security_metrics_common_5min (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- Ban Metrics
    total_bans_avg DOUBLE PRECISION DEFAULT 0,
    active_bans_avg DOUBLE PRECISION DEFAULT 0,
    expired_bans_avg DOUBLE PRECISION DEFAULT 0,

    -- Firewall Metrics
    firewall_rules_avg DOUBLE PRECISION DEFAULT 0,
    blocked_packets_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_security_metrics_common_5min_time
    ON security_metrics_common_5min (time DESC);
CREATE INDEX IF NOT EXISTS idx_security_metrics_common_5min_server
    ON security_metrics_common_5min (server_id, time DESC);

-- Hourly Aggregation for security_metrics_common
CREATE TABLE IF NOT EXISTS security_metrics_common_hourly (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,

    -- Ban Metrics
    total_bans_avg DOUBLE PRECISION DEFAULT 0,
    active_bans_avg DOUBLE PRECISION DEFAULT 0,
    expired_bans_avg DOUBLE PRECISION DEFAULT 0,

    -- Firewall Metrics
    firewall_rules_avg DOUBLE PRECISION DEFAULT 0,
    blocked_packets_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id)
);

CREATE INDEX IF NOT EXISTS idx_security_metrics_common_hourly_time
    ON security_metrics_common_hourly (time DESC);
CREATE INDEX IF NOT EXISTS idx_security_metrics_common_hourly_server
    ON security_metrics_common_hourly (server_id, time DESC);

-- ============================================================================
-- SECURITY METRICS AGGREGATIONS (Source Specific)
-- ============================================================================

-- 1-Minute Aggregation for security_metrics_source_specific
CREATE TABLE IF NOT EXISTS security_metrics_source_specific_1min (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,
    source_ip TEXT NOT NULL,

    -- Attack Metrics
    attack_count_sum BIGINT DEFAULT 0,
    blocked_attempts_sum BIGINT DEFAULT 0,

    -- Bandwidth
    bytes_transferred_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id, source_ip)
);

CREATE INDEX IF NOT EXISTS idx_security_metrics_source_specific_1min_time
    ON security_metrics_source_specific_1min (time DESC);
CREATE INDEX IF NOT EXISTS idx_security_metrics_source_specific_1min_server
    ON security_metrics_source_specific_1min (server_id, time DESC);

-- 5-Minute Aggregation for security_metrics_source_specific
CREATE TABLE IF NOT EXISTS security_metrics_source_specific_5min (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,
    source_ip TEXT NOT NULL,

    -- Attack Metrics
    attack_count_sum BIGINT DEFAULT 0,
    blocked_attempts_sum BIGINT DEFAULT 0,

    -- Bandwidth
    bytes_transferred_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id, source_ip)
);

CREATE INDEX IF NOT EXISTS idx_security_metrics_source_specific_5min_time
    ON security_metrics_source_specific_5min (time DESC);
CREATE INDEX IF NOT EXISTS idx_security_metrics_source_specific_5min_server
    ON security_metrics_source_specific_5min (server_id, time DESC);

-- Hourly Aggregation for security_metrics_source_specific
CREATE TABLE IF NOT EXISTS security_metrics_source_specific_hourly (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,
    source_ip TEXT NOT NULL,

    -- Attack Metrics
    attack_count_sum BIGINT DEFAULT 0,
    blocked_attempts_sum BIGINT DEFAULT 0,

    -- Bandwidth
    bytes_transferred_sum BIGINT DEFAULT 0,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id, source_ip)
);

CREATE INDEX IF NOT EXISTS idx_security_metrics_source_specific_hourly_time
    ON security_metrics_source_specific_hourly (time DESC);
CREATE INDEX IF NOT EXISTS idx_security_metrics_source_specific_hourly_server
    ON security_metrics_source_specific_hourly (server_id, time DESC);

-- ============================================================================
-- WIREGUARD METRICS HOURLY AGGREGATION (missing)
-- ============================================================================

-- Hourly Aggregation for wireguard_metrics_timeseries
CREATE TABLE IF NOT EXISTS wireguard_metrics_hourly (
    time TIMESTAMPTZ NOT NULL,
    server_id TEXT NOT NULL,
    interface_name TEXT NOT NULL,
    peer_public_key TEXT NOT NULL,

    -- Traffic Metrics (summed)
    rx_bytes_sum BIGINT DEFAULT 0,
    tx_bytes_sum BIGINT DEFAULT 0,

    -- Connection Metrics (averaged)
    latest_handshake_avg TIMESTAMPTZ,
    persistent_keepalive_avg INTEGER DEFAULT 0,

    -- Endpoint Info (last known)
    endpoint_ip TEXT,
    endpoint_port INTEGER,

    -- Sample count
    sample_count INTEGER DEFAULT 0,

    PRIMARY KEY (time, server_id, interface_name, peer_public_key)
);

CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_hourly_time
    ON wireguard_metrics_hourly (time DESC);
CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_hourly_server
    ON wireguard_metrics_hourly (server_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_hourly_interface
    ON wireguard_metrics_hourly (interface_name, time DESC);

-- ============================================================================
-- AGGREGATION SUMMARY
-- ============================================================================

-- Tables Created:
-- 1. crowdsec_metrics: 1min, 5min, hourly (NEW)
-- 2. server_metrics_timeseries: 1min, 5min, hourly (NEW)
-- 3. security_metrics_common: 1min, 5min, hourly (NEW)
-- 4. security_metrics_source_specific: 1min, 5min, hourly (NEW)
-- 5. wireguard_metrics_timeseries: hourly (NEW - 1min and 5min already exist)

-- Total New Tables: 14
-- Existing Tables Preserved: network_metrics, peer_traffic_metrics, system_metrics (already have all aggregations)

COMMENT ON TABLE crowdsec_metrics_1min IS 'CrowdSec metrics aggregated to 1-minute intervals';
COMMENT ON TABLE crowdsec_metrics_5min IS 'CrowdSec metrics aggregated to 5-minute intervals';
COMMENT ON TABLE crowdsec_metrics_hourly IS 'CrowdSec metrics aggregated to hourly intervals';

COMMENT ON TABLE server_metrics_1min IS 'Server system metrics aggregated to 1-minute intervals';
COMMENT ON TABLE server_metrics_5min IS 'Server system metrics aggregated to 5-minute intervals';
COMMENT ON TABLE server_metrics_hourly IS 'Server system metrics aggregated to hourly intervals';

COMMENT ON TABLE security_metrics_common_1min IS 'Common security metrics aggregated to 1-minute intervals';
COMMENT ON TABLE security_metrics_common_5min IS 'Common security metrics aggregated to 5-minute intervals';
COMMENT ON TABLE security_metrics_common_hourly IS 'Common security metrics aggregated to hourly intervals';

COMMENT ON TABLE security_metrics_source_specific_1min IS 'Source-specific security metrics aggregated to 1-minute intervals';
COMMENT ON TABLE security_metrics_source_specific_5min IS 'Source-specific security metrics aggregated to 5-minute intervals';
COMMENT ON TABLE security_metrics_source_specific_hourly IS 'Source-specific security metrics aggregated to hourly intervals';

COMMENT ON TABLE wireguard_metrics_hourly IS 'WireGuard metrics aggregated to hourly intervals';
