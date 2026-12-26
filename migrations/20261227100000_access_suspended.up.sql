-- Devices the gateway took off their site because their access had ended
-- (expired, or their user was deactivated). It brings back exactly these when
-- the access is valid again.
ALTER TABLE wireguard_peers ADD COLUMN IF NOT EXISTS access_suspended boolean NOT NULL DEFAULT false;
ALTER TABLE openvpn_clients ADD COLUMN IF NOT EXISTS access_suspended boolean NOT NULL DEFAULT false;
