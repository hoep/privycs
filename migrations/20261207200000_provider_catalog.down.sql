ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS catalog_checked_at;
ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS catalog_note;
ALTER TABLE wireguard_peers DROP COLUMN IF EXISTS catalog_status;

ALTER TABLE wireguard_interfaces DROP COLUMN IF EXISTS max_connections_per_key;
ALTER TABLE wireguard_interfaces DROP COLUMN IF EXISTS catalog_auto_update_endpoint;
ALTER TABLE wireguard_interfaces DROP COLUMN IF EXISTS provider_catalog;
