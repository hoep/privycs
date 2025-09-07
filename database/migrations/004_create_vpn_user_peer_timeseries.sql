-- VPN, User & Peer Time-Series Tables for Complete Monitoring
-- ULTRATHINK: Enterprise monitoring needs comprehensive time-series data

-- VPN Interface Metrics Time-Series
CREATE TABLE vpn_interface_metrics_timeseries (
    time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,
    interface_type VARCHAR(20) NOT NULL, -- 'wireguard', 'openvpn', 'ipsec'
    
    -- Traffic metrics (cumulative counters)
    rx_bytes BIGINT NOT NULL DEFAULT 0,
    tx_bytes BIGINT NOT NULL DEFAULT 0,
    rx_packets BIGINT NOT NULL DEFAULT 0,
    tx_packets BIGINT NOT NULL DEFAULT 0,
    
    -- VPN-specific metrics
    connected_peers INTEGER NOT NULL DEFAULT 0,
    total_configured_peers INTEGER NOT NULL DEFAULT 0,
    interface_status VARCHAR(20) DEFAULT 'unknown', -- 'up', 'down', 'connecting'
    
    -- Performance metrics
    average_latency_ms DECIMAL(8,3) DEFAULT 0,
    packet_loss_percent DECIMAL(5,2) DEFAULT 0,
    jitter_ms DECIMAL(8,3) DEFAULT 0,
    
    -- Configuration
    listen_port INTEGER DEFAULT 0,
    network_cidr VARCHAR(50) DEFAULT '',
    dns_servers TEXT DEFAULT '',
    
    PRIMARY KEY (time, agent_id, interface_name)
);

-- Convert to TimescaleDB hypertable
SELECT create_hypertable('vpn_interface_metrics_timeseries', 'time', 
    chunk_time_interval => INTERVAL '1 hour',
    if_not_exists => TRUE
);

-- Peer Connection Time-Series (individual peer tracking)
CREATE TABLE vpn_peer_metrics_timeseries (
    time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,
    peer_id VARCHAR(255) NOT NULL, -- public key hash or unique identifier
    
    -- Peer identification
    peer_public_key TEXT NOT NULL,
    peer_name VARCHAR(255) DEFAULT '',
    peer_description TEXT DEFAULT '',
    
    -- Connection status
    connection_status VARCHAR(20) DEFAULT 'disconnected', -- 'connected', 'disconnected', 'handshaking'
    last_handshake TIMESTAMPTZ,
    connection_duration_seconds INTEGER DEFAULT 0,
    
    -- Traffic metrics (cumulative for this peer)
    rx_bytes BIGINT NOT NULL DEFAULT 0,
    tx_bytes BIGINT NOT NULL DEFAULT 0,
    rx_packets BIGINT NOT NULL DEFAULT 0,
    tx_packets BIGINT NOT NULL DEFAULT 0,
    
    -- Network configuration
    allowed_ips TEXT DEFAULT '', -- comma-separated CIDR blocks
    endpoint_ip INET,
    endpoint_port INTEGER DEFAULT 0,
    persistent_keepalive INTEGER DEFAULT 0,
    
    -- Performance metrics
    latency_ms DECIMAL(8,3) DEFAULT 0,
    packet_loss_percent DECIMAL(5,2) DEFAULT 0,
    
    -- User association (if available)
    user_id VARCHAR(255) DEFAULT '',
    user_email VARCHAR(255) DEFAULT '',
    
    PRIMARY KEY (time, agent_id, interface_name, peer_id)
);

-- Convert to TimescaleDB hypertable
SELECT create_hypertable('vpn_peer_metrics_timeseries', 'time',
    chunk_time_interval => INTERVAL '1 hour',
    if_not_exists => TRUE
);

-- User Session Time-Series (user behavior tracking)
CREATE TABLE vpn_user_session_timeseries (
    time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id VARCHAR(255) NOT NULL,
    session_id VARCHAR(255) NOT NULL,
    
    -- User identification
    user_id VARCHAR(255) NOT NULL,
    user_email VARCHAR(255) DEFAULT '',
    user_name VARCHAR(255) DEFAULT '',
    user_role VARCHAR(50) DEFAULT 'user',
    
    -- Session details
    session_status VARCHAR(20) DEFAULT 'active', -- 'active', 'inactive', 'terminated'
    session_start_time TIMESTAMPTZ NOT NULL,
    session_duration_seconds INTEGER DEFAULT 0,
    
    -- Connection details
    interface_name VARCHAR(50) NOT NULL,
    peer_id VARCHAR(255) NOT NULL,
    client_ip INET,
    client_device_type VARCHAR(50) DEFAULT '', -- 'windows', 'macos', 'linux', 'ios', 'android'
    client_app_version VARCHAR(50) DEFAULT '',
    
    -- Location data (if available)
    client_country VARCHAR(100) DEFAULT '',
    client_city VARCHAR(100) DEFAULT '',
    client_timezone VARCHAR(50) DEFAULT '',
    
    -- Usage metrics
    total_rx_bytes BIGINT DEFAULT 0,
    total_tx_bytes BIGINT DEFAULT 0,
    peak_connection_speed_mbps DECIMAL(10,3) DEFAULT 0,
    average_connection_speed_mbps DECIMAL(10,3) DEFAULT 0,
    
    -- Quality metrics
    connection_stability_percent DECIMAL(5,2) DEFAULT 100,
    reconnection_count INTEGER DEFAULT 0,
    
    PRIMARY KEY (time, agent_id, session_id)
);

-- Convert to TimescaleDB hypertable
SELECT create_hypertable('vpn_user_session_timeseries', 'time',
    chunk_time_interval => INTERVAL '2 hours',
    if_not_exists => TRUE
);

-- User Activity Aggregation (daily summaries)
CREATE TABLE vpn_user_activity_daily (
    date DATE NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    
    -- Daily totals
    total_sessions INTEGER DEFAULT 0,
    total_connection_time_seconds INTEGER DEFAULT 0,
    total_data_transfer_bytes BIGINT DEFAULT 0,
    unique_devices_count INTEGER DEFAULT 0,
    unique_locations_count INTEGER DEFAULT 0,
    
    -- Quality metrics
    average_session_duration_minutes DECIMAL(10,2) DEFAULT 0,
    successful_connections INTEGER DEFAULT 0,
    failed_connections INTEGER DEFAULT 0,
    connection_success_rate_percent DECIMAL(5,2) DEFAULT 100,
    
    -- Peak usage
    peak_concurrent_sessions INTEGER DEFAULT 0,
    peak_bandwidth_mbps DECIMAL(10,3) DEFAULT 0,
    peak_usage_hour INTEGER DEFAULT 0, -- 0-23
    
    PRIMARY KEY (date, agent_id, user_id)
);

-- Bandwidth Usage Time-Series (granular traffic analysis)
CREATE TABLE bandwidth_usage_timeseries (
    time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id VARCHAR(255) NOT NULL,
    
    -- Categorized traffic
    category VARCHAR(50) NOT NULL, -- 'vpn', 'management', 'system', 'external'
    interface_name VARCHAR(50) NOT NULL,
    
    -- Protocol breakdown
    protocol VARCHAR(20) DEFAULT 'unknown', -- 'tcp', 'udp', 'icmp', 'other'
    
    -- Traffic metrics (delta since last measurement)
    rx_bytes_delta BIGINT DEFAULT 0,
    tx_bytes_delta BIGINT DEFAULT 0,
    rx_packets_delta BIGINT DEFAULT 0,
    tx_packets_delta BIGINT DEFAULT 0,
    
    -- Calculated rates
    rx_bytes_per_sec DECIMAL(15,3) DEFAULT 0,
    tx_bytes_per_sec DECIMAL(15,3) DEFAULT 0,
    total_bytes_per_sec DECIMAL(15,3) DEFAULT 0,
    
    -- Quality of Service data
    avg_packet_size_bytes INTEGER DEFAULT 0,
    connection_count INTEGER DEFAULT 0,
    retransmissions INTEGER DEFAULT 0,
    
    PRIMARY KEY (time, agent_id, category, interface_name, protocol)
);

-- Convert to TimescaleDB hypertable
SELECT create_hypertable('bandwidth_usage_timeseries', 'time',
    chunk_time_interval => INTERVAL '30 minutes',
    if_not_exists => TRUE
);

-- Continuous Aggregates for Performance

-- VPN Interface hourly throughput
CREATE MATERIALIZED VIEW vpn_throughput_hourly
WITH (timescaledb.continuous) AS
SELECT 
    time_bucket('1 hour', time) AS bucket,
    agent_id,
    interface_name,
    interface_type,
    
    -- Average metrics
    AVG(connected_peers) as avg_connected_peers,
    AVG(average_latency_ms) as avg_latency_ms,
    AVG(packet_loss_percent) as avg_packet_loss,
    
    -- Traffic deltas (hourly throughput)
    (MAX(rx_bytes) - MIN(rx_bytes)) / 3600 as rx_bytes_per_sec_avg,
    (MAX(tx_bytes) - MIN(tx_bytes)) / 3600 as tx_bytes_per_sec_avg,
    ((MAX(rx_bytes) - MIN(rx_bytes)) + (MAX(tx_bytes) - MIN(tx_bytes))) / 3600 as total_bytes_per_sec_avg,
    
    -- Convert to Mbps
    ((MAX(rx_bytes) - MIN(rx_bytes)) * 8.0 / 1024 / 1024) / 3600 as rx_mbps_avg,
    ((MAX(tx_bytes) - MIN(tx_bytes)) * 8.0 / 1024 / 1024) / 3600 as tx_mbps_avg,
    (((MAX(rx_bytes) - MIN(rx_bytes)) + (MAX(tx_bytes) - MIN(tx_bytes))) * 8.0 / 1024 / 1024) / 3600 as total_mbps_avg,
    
    COUNT(*) as sample_count
FROM vpn_interface_metrics_timeseries
WHERE time >= NOW() - INTERVAL '7 days'
GROUP BY bucket, agent_id, interface_name, interface_type;

-- User activity hourly summary
CREATE MATERIALIZED VIEW user_activity_hourly
WITH (timescaledb.continuous) AS
SELECT 
    time_bucket('1 hour', time) AS bucket,
    agent_id,
    user_id,
    
    -- Session metrics
    COUNT(DISTINCT session_id) as unique_sessions,
    AVG(session_duration_seconds) as avg_session_duration,
    MAX(session_duration_seconds) as max_session_duration,
    
    -- Data usage
    SUM(total_rx_bytes) as total_rx_bytes,
    SUM(total_tx_bytes) as total_tx_bytes,
    SUM(total_rx_bytes + total_tx_bytes) as total_data_bytes,
    
    -- Peak metrics
    MAX(peak_connection_speed_mbps) as peak_speed_mbps,
    AVG(average_connection_speed_mbps) as avg_speed_mbps,
    
    -- Quality
    AVG(connection_stability_percent) as avg_stability,
    SUM(reconnection_count) as total_reconnections,
    
    COUNT(DISTINCT client_device_type) as unique_device_types,
    COUNT(*) as total_records
FROM vpn_user_session_timeseries
WHERE time >= NOW() - INTERVAL '30 days'
GROUP BY bucket, agent_id, user_id;

-- Peer performance summary
CREATE MATERIALIZED VIEW peer_performance_daily
WITH (timescaledb.continuous) AS
SELECT 
    time_bucket('1 day', time) AS bucket,
    agent_id,
    interface_name,
    peer_id,
    
    -- Connection metrics
    COUNT(*) as total_measurements,
    COUNT(CASE WHEN connection_status = 'connected' THEN 1 END) as connected_measurements,
    COUNT(CASE WHEN connection_status = 'connected' THEN 1 END) * 100.0 / COUNT(*) as uptime_percent,
    
    -- Traffic totals (daily deltas)
    (MAX(rx_bytes) - MIN(rx_bytes)) as daily_rx_bytes,
    (MAX(tx_bytes) - MIN(tx_bytes)) as daily_tx_bytes,
    (MAX(rx_bytes) - MIN(rx_bytes)) + (MAX(tx_bytes) - MIN(tx_bytes)) as daily_total_bytes,
    
    -- Performance averages
    AVG(latency_ms) as avg_latency_ms,
    MAX(latency_ms) as max_latency_ms,
    AVG(packet_loss_percent) as avg_packet_loss,
    MAX(packet_loss_percent) as max_packet_loss,
    
    -- User info (latest)
    LAST(user_email, time) as latest_user_email,
    LAST(user_id, time) as latest_user_id
FROM vpn_peer_metrics_timeseries
WHERE time >= NOW() - INTERVAL '30 days'
GROUP BY bucket, agent_id, interface_name, peer_id;

-- Refresh policies for continuous aggregates
SELECT add_continuous_aggregate_policy('vpn_throughput_hourly',
    start_offset => INTERVAL '6 hours',
    end_offset => INTERVAL '1 hour',
    schedule_interval => INTERVAL '30 minutes',
    if_not_exists => true
);

SELECT add_continuous_aggregate_policy('user_activity_hourly',
    start_offset => INTERVAL '12 hours', 
    end_offset => INTERVAL '1 hour',
    schedule_interval => INTERVAL '1 hour',
    if_not_exists => true
);

SELECT add_continuous_aggregate_policy('peer_performance_daily',
    start_offset => INTERVAL '2 days',
    end_offset => INTERVAL '6 hours', 
    schedule_interval => INTERVAL '6 hours',
    if_not_exists => true
);

-- Retention policies
SELECT add_retention_policy('vpn_interface_metrics_timeseries', INTERVAL '30 days', if_not_exists => true);
SELECT add_retention_policy('vpn_peer_metrics_timeseries', INTERVAL '90 days', if_not_exists => true);  -- Longer for audit
SELECT add_retention_policy('vpn_user_session_timeseries', INTERVAL '180 days', if_not_exists => true); -- Even longer for compliance
SELECT add_retention_policy('bandwidth_usage_timeseries', INTERVAL '7 days', if_not_exists => true);   -- High frequency data

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_vpn_interface_agent_time ON vpn_interface_metrics_timeseries (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_vpn_interface_name_time ON vpn_interface_metrics_timeseries (interface_name, time DESC);

CREATE INDEX IF NOT EXISTS idx_vpn_peer_agent_interface_time ON vpn_peer_metrics_timeseries (agent_id, interface_name, time DESC);
CREATE INDEX IF NOT EXISTS idx_vpn_peer_user_time ON vpn_peer_metrics_timeseries (user_id, time DESC) WHERE user_id != '';
CREATE INDEX IF NOT EXISTS idx_vpn_peer_status_time ON vpn_peer_metrics_timeseries (connection_status, time DESC);

CREATE INDEX IF NOT EXISTS idx_user_session_user_time ON vpn_user_session_timeseries (user_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_user_session_agent_time ON vpn_user_session_timeseries (agent_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_user_session_status_time ON vpn_user_session_timeseries (session_status, time DESC);

CREATE INDEX IF NOT EXISTS idx_bandwidth_category_time ON bandwidth_usage_timeseries (category, time DESC);
CREATE INDEX IF NOT EXISTS idx_bandwidth_interface_time ON bandwidth_usage_timeseries (interface_name, time DESC);

-- Utility Functions for Dashboard Queries

-- Get current VPN throughput summary
CREATE OR REPLACE FUNCTION get_vpn_throughput_summary(p_agent_id VARCHAR(255))
RETURNS TABLE (
    total_interfaces INTEGER,
    total_connected_peers INTEGER,
    total_rx_mbps DECIMAL(10,3),
    total_tx_mbps DECIMAL(10,3),
    combined_mbps DECIMAL(10,3),
    avg_latency_ms DECIMAL(8,3),
    avg_packet_loss DECIMAL(5,2),
    peak_interface VARCHAR(50),
    peak_mbps DECIMAL(10,3),
    last_update TIMESTAMPTZ
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*)::INTEGER as total_interfaces,
        SUM(vt.avg_connected_peers)::INTEGER as total_connected_peers,
        ROUND(SUM(vt.rx_mbps_avg)::NUMERIC, 3) as total_rx_mbps,
        ROUND(SUM(vt.tx_mbps_avg)::NUMERIC, 3) as total_tx_mbps,
        ROUND(SUM(vt.total_mbps_avg)::NUMERIC, 3) as combined_mbps,
        ROUND(AVG(vt.avg_latency_ms)::NUMERIC, 3) as avg_latency_ms,
        ROUND(AVG(vt.avg_packet_loss)::NUMERIC, 2) as avg_packet_loss,
        (SELECT interface_name FROM vpn_throughput_hourly WHERE agent_id = p_agent_id ORDER BY total_mbps_avg DESC LIMIT 1) as peak_interface,
        ROUND((SELECT MAX(total_mbps_avg) FROM vpn_throughput_hourly WHERE agent_id = p_agent_id)::NUMERIC, 3) as peak_mbps,
        MAX(vt.bucket) as last_update
    FROM vpn_throughput_hourly vt
    WHERE vt.agent_id = p_agent_id
        AND vt.bucket >= NOW() - INTERVAL '2 hours'
        AND vt.sample_count > 0;
END;
$$ LANGUAGE plpgsql;

-- Get top users by data usage (last 24 hours)
CREATE OR REPLACE FUNCTION get_top_users_by_usage(p_agent_id VARCHAR(255), p_limit INTEGER DEFAULT 10)
RETURNS TABLE (
    user_id VARCHAR(255),
    user_email VARCHAR(255),
    total_sessions INTEGER,
    total_data_gb DECIMAL(10,3),
    avg_session_duration_minutes DECIMAL(10,2),
    avg_speed_mbps DECIMAL(10,3),
    last_active TIMESTAMPTZ
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        ua.user_id,
        LAST(ua.user_email, ua.bucket) as user_email,
        SUM(ua.unique_sessions)::INTEGER as total_sessions,
        ROUND((SUM(ua.total_data_bytes) / 1024.0 / 1024 / 1024)::NUMERIC, 3) as total_data_gb,
        ROUND(AVG(ua.avg_session_duration) / 60.0::NUMERIC, 2) as avg_session_duration_minutes,
        ROUND(AVG(ua.avg_speed_mbps)::NUMERIC, 3) as avg_speed_mbps,
        MAX(ua.bucket) as last_active
    FROM user_activity_hourly ua
    WHERE ua.agent_id = p_agent_id
        AND ua.bucket >= NOW() - INTERVAL '24 hours'
    GROUP BY ua.user_id
    ORDER BY total_data_gb DESC
    LIMIT p_limit;
END;
$$ LANGUAGE plpgsql;

-- Get peer connection history (last 24 hours)
CREATE OR REPLACE FUNCTION get_peer_connection_history(p_agent_id VARCHAR(255), p_interface_name VARCHAR(50))
RETURNS TABLE (
    peer_id VARCHAR(255),
    peer_name VARCHAR(255),
    user_email VARCHAR(255),
    uptime_percent DECIMAL(5,2),
    total_data_mb DECIMAL(10,3),
    avg_latency_ms DECIMAL(8,3),
    last_connected TIMESTAMPTZ,
    connection_quality VARCHAR(20)
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        pd.peer_id,
        LAST(pd.peer_name, pd.bucket) as peer_name,
        LAST(pd.latest_user_email, pd.bucket) as user_email,
        ROUND(AVG(pd.uptime_percent)::NUMERIC, 2) as uptime_percent,
        ROUND((AVG(pd.daily_total_bytes) / 1024.0 / 1024)::NUMERIC, 3) as total_data_mb,
        ROUND(AVG(pd.avg_latency_ms)::NUMERIC, 3) as avg_latency_ms,
        MAX(pd.bucket) as last_connected,
        CASE 
            WHEN AVG(pd.uptime_percent) >= 95 AND AVG(pd.avg_latency_ms) < 50 THEN 'excellent'
            WHEN AVG(pd.uptime_percent) >= 90 AND AVG(pd.avg_latency_ms) < 100 THEN 'good' 
            WHEN AVG(pd.uptime_percent) >= 75 THEN 'fair'
            ELSE 'poor'
        END as connection_quality
    FROM peer_performance_daily pd
    WHERE pd.agent_id = p_agent_id
        AND pd.interface_name = p_interface_name
        AND pd.bucket >= NOW() - INTERVAL '24 hours'
    GROUP BY pd.peer_id
    ORDER BY uptime_percent DESC, total_data_mb DESC;
END;
$$ LANGUAGE plpgsql;

-- Comments
COMMENT ON TABLE vpn_interface_metrics_timeseries IS 'Time-series VPN interface performance and traffic metrics';
COMMENT ON TABLE vpn_peer_metrics_timeseries IS 'Time-series per-peer connection and traffic metrics';  
COMMENT ON TABLE vpn_user_session_timeseries IS 'Time-series user session tracking and behavior analytics';
COMMENT ON TABLE bandwidth_usage_timeseries IS 'High-frequency bandwidth usage categorized by traffic type';
COMMENT ON TABLE vpn_user_activity_daily IS 'Daily aggregated user activity summaries for reporting';