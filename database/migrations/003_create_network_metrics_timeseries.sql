-- Network Metrics Time-Series Table for Real-Time Throughput Calculation
-- ULTRATHINK: Professional monitoring requires timestamped data for delta calculations

CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE;

-- Main time-series table for network interface metrics
CREATE TABLE network_metrics_timeseries (
    time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,
    
    -- Raw byte counters (cumulative since interface up)
    rx_bytes BIGINT NOT NULL,
    tx_bytes BIGINT NOT NULL,
    rx_packets BIGINT NOT NULL, 
    tx_packets BIGINT NOT NULL,
    
    -- Interface metadata
    interface_status VARCHAR(20) DEFAULT 'unknown',
    interface_speed_mbps INTEGER DEFAULT 0,
    
    -- System context
    system_uptime_seconds INTEGER DEFAULT 0,
    
    PRIMARY KEY (time, agent_id, interface_name)
);

-- Convert to TimescaleDB hypertable for time-series optimization
SELECT create_hypertable('network_metrics_timeseries', 'time', 
    chunk_time_interval => INTERVAL '1 hour',
    if_not_exists => TRUE
);

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_network_metrics_agent_interface 
    ON network_metrics_timeseries (agent_id, interface_name, time DESC);

CREATE INDEX IF NOT EXISTS idx_network_metrics_time_agent 
    ON network_metrics_timeseries (time DESC, agent_id);

-- Retention policy: keep detailed data for 7 days, aggregated for 30 days
SELECT add_retention_policy('network_metrics_timeseries', INTERVAL '7 days', if_not_exists => true);

-- Continuous aggregate for throughput calculations (5-minute windows)
CREATE MATERIALIZED VIEW network_throughput_5min
WITH (timescaledb.continuous) AS
SELECT 
    time_bucket('5 minutes', time) AS bucket,
    agent_id,
    interface_name,
    
    -- Delta calculations for throughput
    AVG(rx_bytes) as avg_rx_bytes,
    AVG(tx_bytes) as avg_tx_bytes,
    
    -- Calculate bytes per second over 5-minute windows
    (MAX(rx_bytes) - MIN(rx_bytes)) / EXTRACT(EPOCH FROM (MAX(time) - MIN(time))) as rx_bytes_per_sec,
    (MAX(tx_bytes) - MIN(tx_bytes)) / EXTRACT(EPOCH FROM (MAX(time) - MIN(time))) as tx_bytes_per_sec,
    
    -- Combined throughput
    ((MAX(rx_bytes) - MIN(rx_bytes)) + (MAX(tx_bytes) - MIN(tx_bytes))) / EXTRACT(EPOCH FROM (MAX(time) - MIN(time))) as total_bytes_per_sec,
    
    COUNT(*) as sample_count
FROM network_metrics_timeseries 
WHERE time >= NOW() - INTERVAL '7 days'
GROUP BY bucket, agent_id, interface_name;

-- Refresh policy for continuous aggregate (every 30 seconds)
SELECT add_continuous_aggregate_policy('network_throughput_5min',
    start_offset => INTERVAL '10 minutes',
    end_offset => INTERVAL '1 minute',
    schedule_interval => INTERVAL '30 seconds',
    if_not_exists => true
);

-- System-wide metrics aggregation table
CREATE TABLE system_metrics_timeseries (
    time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id VARCHAR(255) NOT NULL,
    
    -- CPU metrics  
    cpu_usage_percent DECIMAL(5,2) DEFAULT 0,
    cpu_cores INTEGER DEFAULT 0,
    
    -- Memory metrics
    memory_total_bytes BIGINT DEFAULT 0,
    memory_used_bytes BIGINT DEFAULT 0,
    memory_available_bytes BIGINT DEFAULT 0,
    memory_used_percent DECIMAL(5,2) DEFAULT 0,
    
    -- Network totals
    network_total_rx_bytes BIGINT DEFAULT 0,
    network_total_tx_bytes BIGINT DEFAULT 0,
    network_active_connections INTEGER DEFAULT 0,
    network_interfaces_count INTEGER DEFAULT 0,
    
    -- VPN metrics
    vpn_active_connections INTEGER DEFAULT 0,
    vpn_total_peers INTEGER DEFAULT 0,
    vpn_interfaces_count INTEGER DEFAULT 0,
    
    -- System info
    system_uptime_seconds INTEGER DEFAULT 0,
    system_load_avg_1m DECIMAL(4,2) DEFAULT 0,
    system_load_avg_5m DECIMAL(4,2) DEFAULT 0,
    system_load_avg_15m DECIMAL(4,2) DEFAULT 0,
    system_processes INTEGER DEFAULT 0,
    
    PRIMARY KEY (time, agent_id)
);

-- Convert system metrics to hypertable
SELECT create_hypertable('system_metrics_timeseries', 'time',
    chunk_time_interval => INTERVAL '1 hour', 
    if_not_exists => TRUE
);

-- Indexes for system metrics
CREATE INDEX IF NOT EXISTS idx_system_metrics_agent_time 
    ON system_metrics_timeseries (agent_id, time DESC);

-- Retention policy for system metrics
SELECT add_retention_policy('system_metrics_timeseries', INTERVAL '30 days', if_not_exists => true);

-- Functions for throughput calculations

-- Get current network throughput (last 5 minutes average)
CREATE OR REPLACE FUNCTION get_current_network_throughput(p_agent_id VARCHAR(255))
RETURNS TABLE (
    interface_name VARCHAR(50),
    rx_mbps DECIMAL(10,3),
    tx_mbps DECIMAL(10,3), 
    total_mbps DECIMAL(10,3),
    last_update TIMESTAMPTZ
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        nt.interface_name,
        ROUND((nt.rx_bytes_per_sec * 8.0 / 1024 / 1024)::NUMERIC, 3) as rx_mbps,
        ROUND((nt.tx_bytes_per_sec * 8.0 / 1024 / 1024)::NUMERIC, 3) as tx_mbps,
        ROUND(((nt.rx_bytes_per_sec + nt.tx_bytes_per_sec) * 8.0 / 1024 / 1024)::NUMERIC, 3) as total_mbps,
        nt.bucket as last_update
    FROM network_throughput_5min nt
    WHERE nt.agent_id = p_agent_id
        AND nt.bucket >= NOW() - INTERVAL '10 minutes'
        AND nt.sample_count > 1  -- Ensure we have enough samples for accurate calculation
    ORDER BY nt.bucket DESC, nt.interface_name;
END;
$$ LANGUAGE plpgsql;

-- Get system-wide throughput summary
CREATE OR REPLACE FUNCTION get_system_throughput_summary(p_agent_id VARCHAR(255))
RETURNS TABLE (
    total_interfaces INTEGER,
    total_rx_mbps DECIMAL(10,3),
    total_tx_mbps DECIMAL(10,3),
    combined_mbps DECIMAL(10,3),
    peak_interface VARCHAR(50),
    peak_mbps DECIMAL(10,3),
    last_update TIMESTAMPTZ
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*)::INTEGER as total_interfaces,
        ROUND(SUM(nt.rx_bytes_per_sec * 8.0 / 1024 / 1024)::NUMERIC, 3) as total_rx_mbps,
        ROUND(SUM(nt.tx_bytes_per_sec * 8.0 / 1024 / 1024)::NUMERIC, 3) as total_tx_mbps,
        ROUND(SUM((nt.rx_bytes_per_sec + nt.tx_bytes_per_sec) * 8.0 / 1024 / 1024)::NUMERIC, 3) as combined_mbps,
        (SELECT interface_name FROM network_throughput_5min WHERE agent_id = p_agent_id ORDER BY total_bytes_per_sec DESC LIMIT 1) as peak_interface,
        ROUND((SELECT MAX(total_bytes_per_sec) * 8.0 / 1024 / 1024 FROM network_throughput_5min WHERE agent_id = p_agent_id)::NUMERIC, 3) as peak_mbps,
        MAX(nt.bucket) as last_update
    FROM network_throughput_5min nt
    WHERE nt.agent_id = p_agent_id
        AND nt.bucket >= NOW() - INTERVAL '10 minutes'
        AND nt.sample_count > 1;
END;
$$ LANGUAGE plpgsql;

-- Comments for documentation
COMMENT ON TABLE network_metrics_timeseries IS 'Time-series data for network interface metrics, enables real throughput calculations via deltas';
COMMENT ON TABLE system_metrics_timeseries IS 'Time-series data for overall system performance metrics';
COMMENT ON MATERIALIZED VIEW network_throughput_5min IS 'Pre-calculated 5-minute throughput averages for efficient real-time queries';
COMMENT ON FUNCTION get_current_network_throughput IS 'Returns current network throughput per interface in Mbps';
COMMENT ON FUNCTION get_system_throughput_summary IS 'Returns system-wide network throughput summary';