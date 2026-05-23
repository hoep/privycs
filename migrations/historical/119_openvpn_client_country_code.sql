-- Add client_country_code to openvpn_clients for geo routing persistence
-- This avoids the CHECK constraint on peer_routing_rules and matches the
-- wireguard_peers pattern where country code is stored on the client table
ALTER TABLE openvpn_clients
ADD COLUMN IF NOT EXISTS client_country_code VARCHAR(2);
