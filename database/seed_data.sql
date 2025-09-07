-- Privycs 2.0 Demo Data
-- ULTRATHINK: Enterprise seed data for development

-- Demo users with realistic data
INSERT INTO users (
    id, email, first_name, last_name, password_hash, 
    role, is_email_verified, mfa_enabled, mfa_secret, 
    failed_login_attempts, account_locked_until, 
    created_at, updated_at
) VALUES 
(
    gen_random_uuid(),
    'demo@privycs.com',
    'Demo',
    'User',
    crypt('demo123!', gen_salt('bf')),
    'admin',
    true,
    false,
    null,
    0,
    null,
    now(),
    now()
),
(
    gen_random_uuid(),
    'admin@privycs.com', 
    'Admin',
    'Privycs',
    crypt('admin123!', gen_salt('bf')),
    'super_admin',
    true,
    true,
    'JBSWY3DPEHPK3PXP', -- Demo TOTP secret
    0,
    null,
    now(),
    now()
),
(
    gen_random_uuid(),
    'user@privycs.com',
    'John',
    'Doe',  
    crypt('user123!', gen_salt('bf')),
    'user',
    true,
    false,
    null,
    0,
    null,
    now(),
    now()
),
(
    gen_random_uuid(),
    'vpnmaster@privycs.com',
    'VPN',
    'Master',
    crypt('vpn123!', gen_salt('bf')),
    'vpn_admin',
    true,
    false,
    null,
    0,
    null,
    now(),
    now()
),
(
    gen_random_uuid(),
    'security@privycs.com',
    'Security',
    'Expert',
    crypt('sec123!', gen_salt('bf')),
    'security_admin',
    true,
    true,
    'MFRGG2ZTMFSSIZDY', -- Demo TOTP secret
    0,
    null,
    now(),
    now()
)
ON CONFLICT (email) DO NOTHING;

-- Create demo VPN servers table (if not exists)
CREATE TABLE IF NOT EXISTS vpn_servers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    hostname VARCHAR(255) NOT NULL,
    location_city VARCHAR(100) NOT NULL,
    location_country VARCHAR(100) NOT NULL,
    location_country_code VARCHAR(2) NOT NULL,
    ip_address INET NOT NULL,
    port INTEGER NOT NULL DEFAULT 51820,
    protocol VARCHAR(20) NOT NULL DEFAULT 'wireguard',
    status VARCHAR(20) NOT NULL DEFAULT 'online',
    max_connections INTEGER NOT NULL DEFAULT 1000,
    current_connections INTEGER NOT NULL DEFAULT 0,
    cpu_usage DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    memory_usage DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    bandwidth_in_mbps DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    bandwidth_out_mbps DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    total_data_gb DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    last_ping TIMESTAMP WITH TIME ZONE
);

-- Insert demo VPN servers
INSERT INTO vpn_servers (
    name, hostname, location_city, location_country, location_country_code,
    ip_address, port, protocol, status, max_connections, current_connections,
    cpu_usage, memory_usage, bandwidth_in_mbps, bandwidth_out_mbps, total_data_gb,
    last_ping
) VALUES
('Frankfurt-01', 'fra1.privycs.com', 'Frankfurt', 'Germany', 'DE', 
 '185.199.108.42', 51820, 'wireguard', 'online', 2000, 456,
 23.5, 67.2, 1247.8, 892.3, 15847.92, now()),
 
('London-01', 'lon1.privycs.com', 'London', 'United Kingdom', 'GB',
 '142.250.191.99', 51820, 'wireguard', 'online', 1500, 892, 
 67.8, 45.1, 2156.4, 1789.6, 28934.17, now()),
 
('NYC-01', 'nyc1.privycs.com', 'New York', 'United States', 'US',
 '172.217.14.174', 51820, 'wireguard', 'maintenance', 3000, 0,
 0.0, 15.2, 0.0, 0.0, 45123.84, now() - INTERVAL '2 hours'),
 
('Singapore-01', 'sgp1.privycs.com', 'Singapore', 'Singapore', 'SG',
 '216.58.199.164', 51820, 'wireguard', 'online', 1200, 234,
 12.3, 34.7, 567.2, 432.8, 9876.43, now()),
 
('Tokyo-01', 'nrt1.privycs.com', 'Tokyo', 'Japan', 'JP',
 '142.250.196.110', 51820, 'wireguard', 'online', 1800, 678,
 34.2, 56.8, 1834.5, 1456.3, 31245.67, now()),
 
('Sydney-01', 'syd1.privycs.com', 'Sydney', 'Australia', 'AU',
 '172.217.25.174', 51820, 'wireguard', 'online', 1000, 123,
 8.9, 23.4, 345.7, 289.1, 7834.21, now()),
 
('Amsterdam-01', 'ams1.privycs.com', 'Amsterdam', 'Netherlands', 'NL',
 '216.58.211.174', 51820, 'wireguard', 'online', 2200, 567,
 45.6, 78.3, 1998.4, 1654.7, 42387.89, now()),
 
('Toronto-01', 'yyz1.privycs.com', 'Toronto', 'Canada', 'CA',
 '142.250.191.142', 51820, 'wireguard', 'online', 1600, 345,
 19.7, 41.2, 876.5, 723.8, 18934.56, now()),
 
('Mumbai-01', 'bom1.privycs.com', 'Mumbai', 'India', 'IN',
 '172.217.31.164', 51820, 'wireguard', 'online', 2500, 789,
 56.8, 67.4, 2345.6, 1987.3, 38765.12, now()),
 
('Stockholm-01', 'arn1.privycs.com', 'Stockholm', 'Sweden', 'SE',
 '216.58.207.174', 51820, 'wireguard', 'online', 1100, 234,
 15.4, 29.8, 654.3, 521.7, 12876.34, now()),
 
('Seoul-01', 'icn1.privycs.com', 'Seoul', 'South Korea', 'KR',
 '142.250.207.78', 51820, 'wireguard', 'online', 1400, 456,
 28.9, 52.1, 1123.8, 945.2, 23456.78, now()),
 
('São Paulo-01', 'gru1.privycs.com', 'São Paulo', 'Brazil', 'BR',
 '172.217.30.164', 51820, 'wireguard', 'online', 1300, 345,
 33.7, 48.9, 987.6, 812.4, 19876.54, now())
ON CONFLICT DO NOTHING;

-- Create demo network activity table
CREATE TABLE IF NOT EXISTS network_activities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    server_id UUID REFERENCES vpn_servers(id),
    activity_type VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    ip_address INET,
    bytes_transferred BIGINT DEFAULT 0,
    duration_seconds INTEGER DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'completed',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

-- Insert recent network activities
INSERT INTO network_activities (
    user_id, server_id, activity_type, description, ip_address, 
    bytes_transferred, duration_seconds, status, created_at
)
SELECT 
    u.id as user_id,
    s.id as server_id,
    activities.activity_type,
    activities.description,
    activities.ip_address::inet,
    activities.bytes_transferred,
    activities.duration_seconds,
    activities.status,
    activities.created_at
FROM 
    (SELECT id FROM users LIMIT 5) u
CROSS JOIN 
    (SELECT id FROM vpn_servers WHERE status = 'online' LIMIT 3) s
CROSS JOIN (
    VALUES 
    ('connection', 'User connected to VPN server', '192.168.1.100', 1048576, 3600, 'completed', now() - INTERVAL '2 hours'),
    ('disconnection', 'User disconnected from VPN server', '192.168.1.100', 2097152, 7200, 'completed', now() - INTERVAL '1 hour'),
    ('data_transfer', 'Large file download detected', '10.0.0.50', 104857600, 900, 'completed', now() - INTERVAL '30 minutes'),
    ('security_scan', 'Routine security scan performed', '172.16.0.10', 52428800, 300, 'completed', now() - INTERVAL '15 minutes'),
    ('bandwidth_limit', 'Bandwidth limit reached', '192.168.2.200', 1073741824, 1800, 'warning', now() - INTERVAL '5 minutes')
) AS activities(activity_type, description, ip_address, bytes_transferred, duration_seconds, status, created_at)
LIMIT 50;

-- Grant necessary permissions
GRANT ALL PRIVILEGES ON vpn_servers TO privycs;
GRANT ALL PRIVILEGES ON network_activities TO privycs;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO privycs;