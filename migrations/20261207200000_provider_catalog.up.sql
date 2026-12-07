-- Provider server catalog for overlay provider interfaces.
--
-- A commercial VPN provider moves servers to new addresses, deactivates or
-- removes them. With a catalog selected on an overlay provider interface, the
-- gateway periodically compares the provider's public server list with the
-- interface's exits (matched by server public key) and records the result per
-- exit; with catalog_auto_update_endpoint it also re-points exits whose server
-- moved to a new address.
--
-- wireguard_interfaces.provider_catalog: '' = off, 'mullvad' = Mullvad list.
-- wireguard_interfaces.max_connections_per_key: warn when more exits than this
--   share one local key (Mullvad rejects keys used on more than 16 servers at
--   once); 0 = no warning.
-- wireguard_peers.catalog_status: ok | endpoint_changed | endpoint_updated |
--   server_inactive | server_gone ('' = never checked).
-- wireguard_peers.catalog_note: human-readable detail (old/new address,
--   suggested replacement server).

ALTER TABLE wireguard_interfaces
    ADD COLUMN IF NOT EXISTS provider_catalog VARCHAR(32) NOT NULL DEFAULT '';
ALTER TABLE wireguard_interfaces
    ADD COLUMN IF NOT EXISTS catalog_auto_update_endpoint BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE wireguard_interfaces
    ADD COLUMN IF NOT EXISTS max_connections_per_key INTEGER NOT NULL DEFAULT 0;

ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS catalog_status VARCHAR(32) NOT NULL DEFAULT '';
ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS catalog_note TEXT NOT NULL DEFAULT '';
ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS catalog_checked_at TIMESTAMPTZ;
