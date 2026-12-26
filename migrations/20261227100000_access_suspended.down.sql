ALTER TABLE openvpn_clients DROP COLUMN IF EXISTS access_suspended;
ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS access_suspended;
