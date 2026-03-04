-- Migration 117: Global DNS Settings
-- Singleton table for system-wide DNS configuration
-- Controls domain suffix, internal DNS records, CoreDNS port/bind mode

CREATE TABLE IF NOT EXISTS global_dns_settings (
    id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    domain_suffix VARCHAR(255) NOT NULL DEFAULT 'privycs.internal',
    internal_dns_records JSONB NOT NULL DEFAULT '[]',
    -- internal_dns_records format:
    -- [{"hostname": "gateway", "ip": "10.100.10.150", "type": "A"},
    --  {"hostname": "monitoring", "ip": "10.100.10.151", "type": "A"}]
    coredns_port INTEGER NOT NULL DEFAULT 53,
    bind_mode VARCHAR(20) NOT NULL DEFAULT 'internal',
    -- 'internal' = RFC1918 IPs only (safe - no public exposure)
    -- 'localhost' = 127.0.0.1 only
    -- 'veth' = namespace gateway IPs
    upstream_forward_enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Insert default row
INSERT INTO global_dns_settings (id) VALUES (1) ON CONFLICT DO NOTHING;

-- Auto-update trigger for updated_at
CREATE OR REPLACE FUNCTION update_global_dns_settings_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_global_dns_settings_updated_at ON global_dns_settings;
CREATE TRIGGER trigger_global_dns_settings_updated_at
    BEFORE UPDATE ON global_dns_settings
    FOR EACH ROW
    EXECUTE FUNCTION update_global_dns_settings_updated_at();
