-- Migration: 061_threat_intel_settings.sql
-- Purpose: Create tables for external threat intelligence integration
-- Services: AbuseIPDB, GreyNoise, OTX AlienVault

-- Threat Intelligence API Settings
CREATE TABLE IF NOT EXISTS threat_intel_settings (
    id INTEGER PRIMARY KEY DEFAULT 1,

    -- AbuseIPDB Configuration
    abuseipdb_api_key TEXT,
    abuseipdb_enabled BOOLEAN DEFAULT false,

    -- GreyNoise Configuration
    greynoise_api_key TEXT,
    greynoise_enabled BOOLEAN DEFAULT false,

    -- OTX AlienVault Configuration
    otx_api_key TEXT,
    otx_enabled BOOLEAN DEFAULT false,

    -- Cache Configuration
    cache_ttl_hours INTEGER DEFAULT 24,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Ensure only one settings row exists
    CONSTRAINT threat_intel_settings_single_row CHECK (id = 1)
);

-- Insert default settings row
INSERT INTO threat_intel_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

-- Threat Intelligence Cache (optional - for restart resilience)
-- Primary cache is in-memory, this is for persistence across restarts
CREATE TABLE IF NOT EXISTS threat_intel_cache (
    ip_address VARCHAR(45) PRIMARY KEY,

    -- Service responses stored as JSONB
    abuseipdb_data JSONB,
    greynoise_data JSONB,
    otx_data JSONB,

    -- Calculated risk assessment
    risk_score INTEGER,
    risk_level VARCHAR(20),
    threat_summary TEXT,

    -- Cache metadata
    cached_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP WITH TIME ZONE,

    -- Track which services contributed
    abuseipdb_queried BOOLEAN DEFAULT false,
    greynoise_queried BOOLEAN DEFAULT false,
    otx_queried BOOLEAN DEFAULT false
);

-- Index for cache expiration cleanup
CREATE INDEX IF NOT EXISTS idx_threat_intel_cache_expires
    ON threat_intel_cache(expires_at);

-- Index for risk-based queries
CREATE INDEX IF NOT EXISTS idx_threat_intel_cache_risk
    ON threat_intel_cache(risk_level, risk_score DESC);

-- Rate limit tracking table
CREATE TABLE IF NOT EXISTS threat_intel_rate_limits (
    service_name VARCHAR(50) PRIMARY KEY,
    daily_limit INTEGER NOT NULL,
    requests_today INTEGER DEFAULT 0,
    last_request_at TIMESTAMP WITH TIME ZONE,
    reset_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Insert default rate limits
INSERT INTO threat_intel_rate_limits (service_name, daily_limit, reset_at) VALUES
    ('abuseipdb', 1000, CURRENT_DATE + INTERVAL '1 day'),
    ('greynoise', 50, CURRENT_DATE + INTERVAL '1 day'),
    ('otx', 10000, CURRENT_DATE + INTERVAL '1 day')
ON CONFLICT (service_name) DO NOTHING;

-- Function to update the updated_at timestamp
CREATE OR REPLACE FUNCTION update_threat_intel_settings_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for auto-updating timestamp
DROP TRIGGER IF EXISTS trigger_threat_intel_settings_timestamp ON threat_intel_settings;
CREATE TRIGGER trigger_threat_intel_settings_timestamp
    BEFORE UPDATE ON threat_intel_settings
    FOR EACH ROW
    EXECUTE FUNCTION update_threat_intel_settings_timestamp();

-- Comments for documentation
COMMENT ON TABLE threat_intel_settings IS 'Configuration for external threat intelligence APIs (AbuseIPDB, GreyNoise, OTX)';
COMMENT ON TABLE threat_intel_cache IS 'Persistent cache for threat intelligence lookups (24h TTL default)';
COMMENT ON TABLE threat_intel_rate_limits IS 'Track API rate limits for external threat intelligence services';
COMMENT ON COLUMN threat_intel_settings.cache_ttl_hours IS 'Time-to-live for cached threat intel data in hours';
COMMENT ON COLUMN threat_intel_cache.risk_score IS 'Calculated risk score 0-100 based on all service responses';
COMMENT ON COLUMN threat_intel_cache.risk_level IS 'Risk classification: low, medium, high, critical';
