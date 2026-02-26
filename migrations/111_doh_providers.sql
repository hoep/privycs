-- Migration 111: DoH (DNS-over-HTTPS) Provider Management
-- Moves hardcoded DoH provider IPs to a DB-backed, API-managed configuration.
-- Fixes Apple breakage: 17.253.0.0/16 was blocking all Apple CDN traffic on port 443.
-- Apple DoH uses IPv6 (2620:171:80c::1), so no IPv4 block is needed.

CREATE TABLE IF NOT EXISTS doh_providers (
    id SERIAL PRIMARY KEY,
    provider_name VARCHAR(100) NOT NULL,
    ip_or_cidr VARCHAR(50) NOT NULL,
    protocol VARCHAR(10) DEFAULT 'both',
    port INTEGER DEFAULT 443,
    description TEXT,
    category VARCHAR(50),
    enabled BOOLEAN DEFAULT true,
    is_builtin BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_doh_providers_enabled ON doh_providers(enabled);
CREATE INDEX IF NOT EXISTS idx_doh_providers_category ON doh_providers(category);

-- Seed with known DoH providers (Apple /16 deliberately excluded)
INSERT INTO doh_providers (provider_name, ip_or_cidr, category, description, enabled) VALUES
('Cloudflare', '1.1.1.1', 'cloudflare', 'Cloudflare primary DNS', true),
('Cloudflare', '1.0.0.1', 'cloudflare', 'Cloudflare secondary DNS', true),
('Cloudflare Families', '1.1.1.2', 'cloudflare', 'Malware blocking - Microsoft Defender target', true),
('Cloudflare Families', '1.0.0.2', 'cloudflare', 'Malware blocking secondary', true),
('Cloudflare Families+', '1.1.1.3', 'cloudflare', 'Malware + adult blocking', true),
('Cloudflare Families+', '1.0.0.3', 'cloudflare', 'Malware + adult blocking secondary', true),
('Google', '8.8.8.8', 'google', 'Google Public DNS primary', true),
('Google', '8.8.4.4', 'google', 'Google Public DNS secondary', true),
('Quad9', '9.9.9.9', 'quad9', 'Quad9 primary', true),
('Quad9', '149.112.112.112', 'quad9', 'Quad9 secondary', true),
('Quad9 Unsecured', '9.9.9.10', 'quad9', 'Quad9 unsecured', true),
('Quad9 Unsecured', '149.112.112.10', 'quad9', 'Quad9 unsecured secondary', true),
('Quad9 ECS', '9.9.9.11', 'quad9', 'Quad9 with ECS', true),
('Quad9 ECS', '149.112.112.11', 'quad9', 'Quad9 with ECS secondary', true),
('OpenDNS', '208.67.222.222', 'opendns', 'OpenDNS primary', true),
('OpenDNS', '208.67.220.220', 'opendns', 'OpenDNS secondary', true),
('NextDNS', '45.90.28.0', 'nextdns', 'NextDNS primary', true),
('NextDNS', '45.90.30.0', 'nextdns', 'NextDNS secondary', true),
('Cloudflare DoH Range', '104.16.248.0/24', 'cloudflare', 'security.cloudflare-dns.com range', true),
('Cloudflare DoH Range', '104.16.249.0/24', 'cloudflare', 'Cloudflare DoH range', true),
('Cloudflare DoH Range', '104.18.24.0/24', 'cloudflare', 'Cloudflare DoH range', true),
('Cloudflare DoH Range', '104.18.25.0/24', 'cloudflare', 'Cloudflare DoH range', true),
('AdGuard', '94.140.14.14', 'adguard', 'AdGuard primary', true),
('AdGuard', '94.140.15.15', 'adguard', 'AdGuard secondary', true),
('AdGuard Family', '94.140.14.140', 'adguard', 'AdGuard Family primary', true),
('AdGuard Family', '94.140.14.141', 'adguard', 'AdGuard Family secondary', true),
('CleanBrowsing', '185.228.168.168', 'cleanbrowsing', 'CleanBrowsing primary', true),
('CleanBrowsing', '185.228.169.168', 'cleanbrowsing', 'CleanBrowsing secondary', true),
-- Apple: disabled by default -- 17.253.0.0/16 blocks iCloud Private Relay DoH
-- but also breaks Find My, App Store, and other Apple services
('Apple iCloud Private Relay', '17.253.0.0/16', 'apple', 'Apple CDN range - blocks iCloud Private Relay DoH but also affects Find My, App Store, and other Apple services. Disable if Apple services break.', false)
ON CONFLICT DO NOTHING;
