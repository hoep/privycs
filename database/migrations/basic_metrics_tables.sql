-- Basic Time-Series Tables for Metrics (without TimescaleDB)
-- ULTRATHINK: Simplified version for development

-- Network Metrics Time-Series Table
CREATE TABLE IF NOT EXISTS network_metrics_timeseries (
    time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,
    
    -- Raw byte counters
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

-- System-wide metrics table
CREATE TABLE IF NOT EXISTS system_metrics_timeseries (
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

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_network_metrics_agent_interface 
    ON network_metrics_timeseries (agent_id, interface_name, time DESC);

CREATE INDEX IF NOT EXISTS idx_network_metrics_time_agent 
    ON network_metrics_timeseries (time DESC, agent_id);

CREATE INDEX IF NOT EXISTS idx_system_metrics_agent_time 
    ON system_metrics_timeseries (agent_id, time DESC);

-- Comments for documentation
COMMENT ON TABLE network_metrics_timeseries IS 'Time-series data for network interface metrics, enables real throughput calculations via deltas';
COMMENT ON TABLE system_metrics_timeseries IS 'Time-series data for overall system performance metrics';