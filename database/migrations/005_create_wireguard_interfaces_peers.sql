-- WireGuard Interfaces Table
CREATE TABLE IF NOT EXISTS wireguard_interfaces (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(100) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,
    interface_type VARCHAR(20) NOT NULL, -- 'server', 'client', 'routing'
    listen_port INTEGER,
    private_key VARCHAR(100), -- encrypted
    public_key VARCHAR(100) NOT NULL,
    address TEXT, -- comma-separated list of IP addresses
    dns TEXT, -- comma-separated list of DNS servers
    mtu INTEGER DEFAULT 1420,
    pre_up TEXT,
    post_up TEXT,
    pre_down TEXT,
    post_down TEXT,
    config_file_path VARCHAR(255),
    config_file_mtime BIGINT, -- modification time timestamp
    status VARCHAR(20) DEFAULT 'inactive', -- 'active', 'inactive', 'error'
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(agent_id, interface_name)
);

-- WireGuard Peers Table
CREATE TABLE IF NOT EXISTS wireguard_peers (
    id SERIAL PRIMARY KEY,
    interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    public_key VARCHAR(100) NOT NULL,
    peer_name VARCHAR(100),
    preshared_key VARCHAR(100), -- encrypted
    endpoint VARCHAR(100),
    allowed_ips TEXT NOT NULL,
    persistent_keepalive INTEGER,
    peer_type VARCHAR(20), -- 'routing', 'client', 'server'
    last_handshake TIMESTAMP WITH TIME ZONE,
    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,
    is_connected BOOLEAN DEFAULT FALSE,
    latency_ms FLOAT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(interface_id, public_key)
);

-- WireGuard Metrics Time Series (for historical data)
CREATE TABLE IF NOT EXISTS wireguard_metrics_timeseries (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(100) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,
    peer_public_key VARCHAR(100),
    rx_bytes BIGINT,
    tx_bytes BIGINT,
    rx_rate_bytes_per_sec BIGINT,
    tx_rate_bytes_per_sec BIGINT,
    latency_ms FLOAT,
    last_handshake_seconds_ago INTEGER,
    connected_peers INTEGER,
    total_peers INTEGER,
    PRIMARY KEY (time, agent_id, interface_name, peer_public_key)
);

-- Convert to TimescaleDB hypertable if extension is available
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        PERFORM create_hypertable('wireguard_metrics_timeseries', 'time', if_not_exists => TRUE);
    END IF;
END
$$;

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_wireguard_interfaces_agent_id ON wireguard_interfaces(agent_id);
CREATE INDEX IF NOT EXISTS idx_wireguard_interfaces_status ON wireguard_interfaces(status);
CREATE INDEX IF NOT EXISTS idx_wireguard_peers_interface_id ON wireguard_peers(interface_id);
CREATE INDEX IF NOT EXISTS idx_wireguard_peers_is_connected ON wireguard_peers(is_connected);
CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_time_agent ON wireguard_metrics_timeseries(time DESC, agent_id);

-- Update trigger for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_wireguard_interfaces_updated_at BEFORE UPDATE
    ON wireguard_interfaces FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_wireguard_peers_updated_at BEFORE UPDATE
    ON wireguard_peers FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
