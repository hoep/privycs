-- Server Metrics Time-Series Table for Dashboard Real-Time Charts
-- Enhanced table specifically designed for dashboard metric visualization
-- Optimized for frequent writes and fast dashboard queries

-- Server metrics table with optimized structure for dashboard charts
CREATE TABLE IF NOT EXISTS server_metrics_timeseries (
    -- Primary timestamp - timestamptz for timezone awareness
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Server identification
    server_id VARCHAR(255) NOT NULL DEFAULT 'localhost',
    hostname VARCHAR(255) NOT NULL DEFAULT 'unknown',
    agent_id VARCHAR(255) NOT NULL,
    
    -- CPU Metrics (optimized for dashboard display)
    cpu_usage_percent DECIMAL(5,2) NOT NULL DEFAULT 0.0 CHECK (cpu_usage_percent >= 0 AND cpu_usage_percent <= 100),
    cpu_cores INTEGER NOT NULL DEFAULT 1,
    cpu_load_avg_1m DECIMAL(6,2) DEFAULT 0.0,
    cpu_load_avg_5m DECIMAL(6,2) DEFAULT 0.0,
    cpu_load_avg_15m DECIMAL(6,2) DEFAULT 0.0,
    
    -- Memory Metrics (optimized for dashboard display)
    memory_usage_percent DECIMAL(5,2) NOT NULL DEFAULT 0.0 CHECK (memory_usage_percent >= 0 AND memory_usage_percent <= 100),
    memory_total_mb BIGINT NOT NULL DEFAULT 0,
    memory_used_mb BIGINT NOT NULL DEFAULT 0,
    memory_available_mb BIGINT NOT NULL DEFAULT 0,
    memory_free_mb BIGINT DEFAULT 0,
    memory_cached_mb BIGINT DEFAULT 0,
    memory_buffers_mb BIGINT DEFAULT 0,
    
    -- Disk Metrics
    disk_usage_percent DECIMAL(5,2) DEFAULT 0.0 CHECK (disk_usage_percent >= 0 AND disk_usage_percent <= 100),
    disk_total_gb BIGINT DEFAULT 0,
    disk_used_gb BIGINT DEFAULT 0,
    disk_available_gb BIGINT DEFAULT 0,
    disk_io_read_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
    disk_io_write_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
    
    -- Network Metrics (aggregated across all interfaces)
    network_rx_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
    network_tx_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
    network_total_connections INTEGER DEFAULT 0,
    network_established_connections INTEGER DEFAULT 0,
    
    -- System Metrics  
    processes_total INTEGER DEFAULT 0,
    processes_running INTEGER DEFAULT 0,
    processes_sleeping INTEGER DEFAULT 0,
    system_uptime_seconds BIGINT DEFAULT 0,
    
    -- VPN Metrics (if applicable)
    vpn_active_connections INTEGER DEFAULT 0,
    vpn_total_peers INTEGER DEFAULT 0,
    vpn_throughput_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
    vpn_latency_ms DECIMAL(8,2) DEFAULT 0.0,
    
    -- Metadata
    collection_source VARCHAR(50) DEFAULT 'agent',
    data_quality_score DECIMAL(3,2) DEFAULT 1.0 CHECK (data_quality_score >= 0 AND data_quality_score <= 1.0),
    
    -- Primary key ensures uniqueness per server per timestamp
    PRIMARY KEY (timestamp, server_id, agent_id)
);

-- Performance indexes for dashboard queries
-- Index for latest metrics per server (most common query)
CREATE INDEX IF NOT EXISTS idx_server_metrics_latest 
    ON server_metrics_timeseries (server_id, timestamp DESC);

-- Index for agent-specific queries
CREATE INDEX IF NOT EXISTS idx_server_metrics_agent_time 
    ON server_metrics_timeseries (agent_id, timestamp DESC);

-- Index for hostname lookups
CREATE INDEX IF NOT EXISTS idx_server_metrics_hostname_time 
    ON server_metrics_timeseries (hostname, timestamp DESC);

-- Index for time-range queries (dashboard historical views)
CREATE INDEX IF NOT EXISTS idx_server_metrics_time_range 
    ON server_metrics_timeseries (timestamp DESC, server_id);

-- Partial index for recent data (last 24 hours) - most dashboard queries
CREATE INDEX IF NOT EXISTS idx_server_metrics_recent 
    ON server_metrics_timeseries (server_id, timestamp DESC)
    WHERE timestamp >= NOW() - INTERVAL '24 hours';

-- View for latest server metrics (useful for dashboard current values)
CREATE OR REPLACE VIEW server_metrics_latest AS
SELECT DISTINCT ON (server_id) 
    server_id,
    hostname,
    agent_id,
    timestamp,
    cpu_usage_percent,
    cpu_cores,
    cpu_load_avg_1m,
    memory_usage_percent,
    memory_total_mb,
    memory_used_mb,
    memory_available_mb,
    disk_usage_percent,
    network_rx_mb_per_sec,
    network_tx_mb_per_sec,
    vpn_active_connections,
    vpn_throughput_mb_per_sec,
    vpn_latency_ms,
    system_uptime_seconds,
    processes_total
FROM server_metrics_timeseries
ORDER BY server_id, timestamp DESC;

-- View for dashboard chart data (last 1 hour with 5-second intervals)
CREATE OR REPLACE VIEW server_metrics_dashboard_1h AS
SELECT 
    server_id,
    hostname,
    timestamp,
    cpu_usage_percent,
    memory_usage_percent,
    disk_usage_percent,
    network_rx_mb_per_sec + network_tx_mb_per_sec as network_total_mb_per_sec,
    vpn_active_connections,
    vpn_throughput_mb_per_sec,
    vpn_latency_ms
FROM server_metrics_timeseries
WHERE timestamp >= NOW() - INTERVAL '1 hour'
ORDER BY server_id, timestamp DESC;

-- Function to clean old data (retention policy)
CREATE OR REPLACE FUNCTION cleanup_old_server_metrics(retention_days INTEGER DEFAULT 30)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM server_metrics_timeseries 
    WHERE timestamp < NOW() - (retention_days || ' days')::INTERVAL;
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RAISE NOTICE 'Deleted % old server metrics records older than % days', deleted_count, retention_days;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Trigger function to update data quality score based on null values
CREATE OR REPLACE FUNCTION calculate_data_quality_score() 
RETURNS TRIGGER AS $$
DECLARE
    null_count INTEGER := 0;
    total_fields INTEGER := 20; -- Adjust based on important fields
    score DECIMAL(3,2);
BEGIN
    -- Count null values in important fields
    IF NEW.cpu_usage_percent IS NULL THEN null_count := null_count + 1; END IF;
    IF NEW.memory_usage_percent IS NULL THEN null_count := null_count + 1; END IF;
    IF NEW.disk_usage_percent IS NULL THEN null_count := null_count + 1; END IF;
    IF NEW.network_rx_mb_per_sec IS NULL THEN null_count := null_count + 1; END IF;
    IF NEW.network_tx_mb_per_sec IS NULL THEN null_count := null_count + 1; END IF;
    
    -- Calculate quality score (1.0 = perfect, 0.0 = no data)
    score := (total_fields - null_count)::DECIMAL / total_fields;
    NEW.data_quality_score := GREATEST(score, 0.0);
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to automatically calculate data quality
CREATE TRIGGER trigger_calculate_data_quality
    BEFORE INSERT OR UPDATE ON server_metrics_timeseries
    FOR EACH ROW
    EXECUTE FUNCTION calculate_data_quality_score();

-- Table comments for documentation
COMMENT ON TABLE server_metrics_timeseries IS 'Optimized time-series table for real-time server metrics visualization in dashboard';
COMMENT ON COLUMN server_metrics_timeseries.timestamp IS 'Measurement timestamp with timezone support';
COMMENT ON COLUMN server_metrics_timeseries.server_id IS 'Unique server identifier for multi-server setups';
COMMENT ON COLUMN server_metrics_timeseries.cpu_usage_percent IS 'CPU utilization percentage (0-100) for dashboard charts';
COMMENT ON COLUMN server_metrics_timeseries.memory_usage_percent IS 'Memory utilization percentage (0-100) for dashboard charts';
COMMENT ON COLUMN server_metrics_timeseries.data_quality_score IS 'Automated data quality score (1.0=perfect, 0.0=no data)';

COMMENT ON VIEW server_metrics_latest IS 'Latest server metrics for each server (for dashboard current values)';
COMMENT ON VIEW server_metrics_dashboard_1h IS 'Last 1 hour of metrics optimized for dashboard chart rendering';

COMMENT ON FUNCTION cleanup_old_server_metrics(INTEGER) IS 'Maintenance function to clean old metrics data (default: 30 days retention)';