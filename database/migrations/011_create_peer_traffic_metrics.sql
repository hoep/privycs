-- Migration 011: Create peer traffic metrics table for timestamp-based storage
-- Created: $(date '+%Y-%m-%d %H:%M:%S')
-- Purpose: Store individual peer RX/TX traffic metrics with timestamps

CREATE TABLE IF NOT EXISTS peer_traffic_metrics (
    id BIGSERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    peer_public_key VARCHAR(255) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    rx_bytes BIGINT NOT NULL DEFAULT 0,
    tx_bytes BIGINT NOT NULL DEFAULT 0,
    connected_ip INET,
    last_handshake TIMESTAMP WITH TIME ZONE,
    is_connected BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_peer_traffic_metrics_agent_id ON peer_traffic_metrics(agent_id);
CREATE INDEX IF NOT EXISTS idx_peer_traffic_metrics_interface ON peer_traffic_metrics(interface_name);
CREATE INDEX IF NOT EXISTS idx_peer_traffic_metrics_peer_key ON peer_traffic_metrics(peer_public_key);
CREATE INDEX IF NOT EXISTS idx_peer_traffic_metrics_timestamp ON peer_traffic_metrics(timestamp);
CREATE INDEX IF NOT EXISTS idx_peer_traffic_metrics_agent_timestamp ON peer_traffic_metrics(agent_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_peer_traffic_metrics_peer_timestamp ON peer_traffic_metrics(peer_public_key, timestamp);

-- Create composite index for efficient time-series queries
CREATE INDEX IF NOT EXISTS idx_peer_traffic_metrics_time_series ON peer_traffic_metrics(agent_id, interface_name, peer_public_key, timestamp);

-- Add table comment
COMMENT ON TABLE peer_traffic_metrics IS 'Timestamp-based peer traffic metrics collected from WireGuard interfaces via sudo wg show';
COMMENT ON COLUMN peer_traffic_metrics.agent_id IS 'Agent ID that collected the metrics';
COMMENT ON COLUMN peer_traffic_metrics.interface_name IS 'WireGuard interface name (e.g., wg0)';
COMMENT ON COLUMN peer_traffic_metrics.peer_public_key IS 'Peer public key identifier';
COMMENT ON COLUMN peer_traffic_metrics.timestamp IS 'Measurement timestamp from agent';
COMMENT ON COLUMN peer_traffic_metrics.rx_bytes IS 'Received bytes counter from wg show';
COMMENT ON COLUMN peer_traffic_metrics.tx_bytes IS 'Transmitted bytes counter from wg show';
COMMENT ON COLUMN peer_traffic_metrics.connected_ip IS 'Current peer connection IP address';
COMMENT ON COLUMN peer_traffic_metrics.last_handshake IS 'Last WireGuard handshake timestamp';
COMMENT ON COLUMN peer_traffic_metrics.is_connected IS 'Peer connection status';
