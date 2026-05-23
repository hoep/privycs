-- Add learned_ips column to domain_routing_groups
-- Stores previously resolved CDN IPs as JSON array for instant ip rule creation
-- on agent connect (eliminates DNS resolution delay for domain routing)
ALTER TABLE domain_routing_groups ADD COLUMN IF NOT EXISTS learned_ips JSONB DEFAULT '[]';
