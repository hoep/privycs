-- Migration 115: Service Discovery with Health Checks and Split-DNS
-- Adds service catalog per network with health monitoring and DNS name auto-generation

CREATE TABLE IF NOT EXISTS services (
    id SERIAL PRIMARY KEY,
    network_id UUID NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
    service_name VARCHAR(100) NOT NULL,
    description TEXT DEFAULT '',
    protocol VARCHAR(10) NOT NULL
        CHECK (protocol IN ('tcp', 'udp', 'http', 'https', 'grpc')),
    port INTEGER NOT NULL CHECK (port > 0 AND port < 65536),
    internal_ip INET NOT NULL,
    health_check_type VARCHAR(20) DEFAULT 'none'
        CHECK (health_check_type IN ('none','tcp_port','http_get','http_head','icmp_ping')),
    health_check_path VARCHAR(255),
    health_check_interval_seconds INTEGER DEFAULT 30,
    health_check_timeout_seconds INTEGER DEFAULT 5,
    health_status VARCHAR(20) DEFAULT 'unknown'
        CHECK (health_status IN ('healthy','unhealthy','degraded','unknown')),
    health_last_checked_at TIMESTAMPTZ,
    health_last_error TEXT,
    health_consecutive_failures INTEGER DEFAULT 0,
    dns_name VARCHAR(255),
    is_active BOOLEAN DEFAULT true,
    tags TEXT[] DEFAULT '{}',
    metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by INTEGER REFERENCES users(id),
    UNIQUE(network_id, service_name)
);

CREATE INDEX idx_services_network ON services(network_id) WHERE is_active = true;
CREATE INDEX idx_services_health ON services(health_status) WHERE is_active = true;
CREATE INDEX idx_services_dns ON services(dns_name) WHERE is_active = true;
CREATE INDEX idx_services_tags ON services USING GIN(tags);

CREATE TABLE IF NOT EXISTS service_health_history (
    id BIGSERIAL PRIMARY KEY,
    service_id INTEGER NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    agent_id VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL,
    response_time_ms INTEGER,
    error_message TEXT,
    checked_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_health_history_service ON service_health_history(service_id, checked_at DESC);
CREATE INDEX idx_health_history_time ON service_health_history(checked_at DESC);
