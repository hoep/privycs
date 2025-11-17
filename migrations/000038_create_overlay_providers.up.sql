-- Create overlay_providers table for external VPN provider endpoint configurations
-- CLAUDE.md Compliance: Gateway-only database access, multi-hop VPN architecture

-- Main overlay_providers table
CREATE TABLE IF NOT EXISTS overlay_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    interface_id INTEGER NOT NULL,

    -- Provider Information
    provider_name VARCHAR(100) NOT NULL,
    country_code VARCHAR(2) CHECK (country_code ~ '^[A-Z]{2}$' OR country_code IS NULL),
    city VARCHAR(100),

    -- WireGuard Configuration
    endpoint VARCHAR(255) NOT NULL,
    public_key VARCHAR(44) NOT NULL CHECK (LENGTH(public_key) = 44),
    preshared_key VARCHAR(44) CHECK (preshared_key IS NULL OR LENGTH(preshared_key) = 44),
    allowed_ips TEXT DEFAULT '0.0.0.0/0, ::/0',
    persistent_keepalive INTEGER DEFAULT 25 CHECK (persistent_keepalive >= 0 AND persistent_keepalive <= 65535),

    -- Import Source
    config_source TEXT,

    -- Status
    is_active BOOLEAN DEFAULT FALSE,
    enabled BOOLEAN DEFAULT TRUE,

    -- Health Metrics
    latency_ms INTEGER CHECK (latency_ms IS NULL OR latency_ms >= 0),
    last_health_check TIMESTAMPTZ,
    health_status VARCHAR(50) DEFAULT 'unknown' CHECK (health_status IN ('healthy', 'degraded', 'unreachable', 'unknown')),

    -- Timestamps
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- Constraints
    CONSTRAINT unique_provider_endpoint UNIQUE(interface_id, endpoint),
    CONSTRAINT fk_overlay_providers_interface FOREIGN KEY (interface_id)
        REFERENCES wireguard_interfaces(id) ON DELETE CASCADE
);

-- Indexes for query performance
CREATE INDEX IF NOT EXISTS idx_overlay_providers_interface
    ON overlay_providers(interface_id);

CREATE INDEX IF NOT EXISTS idx_overlay_providers_active
    ON overlay_providers(interface_id, is_active) WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_overlay_providers_country
    ON overlay_providers(country_code) WHERE country_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_overlay_providers_health
    ON overlay_providers(health_status);

CREATE INDEX IF NOT EXISTS idx_overlay_providers_enabled
    ON overlay_providers(enabled) WHERE enabled = TRUE;

CREATE INDEX IF NOT EXISTS idx_overlay_providers_latency
    ON overlay_providers(latency_ms) WHERE latency_ms IS NOT NULL;

-- Function to ensure only one active provider per interface
CREATE OR REPLACE FUNCTION check_single_active_overlay_provider()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.is_active = TRUE THEN
        -- Deactivate all other providers for this interface
        UPDATE overlay_providers
        SET is_active = FALSE, updated_at = NOW()
        WHERE interface_id = NEW.interface_id
          AND id != NEW.id
          AND is_active = TRUE;
    END IF;

    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_single_active_overlay_provider
    BEFORE INSERT OR UPDATE ON overlay_providers
    FOR EACH ROW
    EXECUTE FUNCTION check_single_active_overlay_provider();

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_overlay_providers_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_overlay_providers_timestamp
    BEFORE UPDATE ON overlay_providers
    FOR EACH ROW
    EXECUTE FUNCTION update_overlay_providers_updated_at();

-- Grant permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON overlay_providers TO privycs;
