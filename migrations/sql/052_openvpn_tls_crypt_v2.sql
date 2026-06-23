-- 052_openvpn_tls_crypt_v2.sql
-- tls-crypt-v2 support for OpenVPN: a per-interface server key plus per-client
-- control-channel keys. A leaked client key no longer exposes the others.
--
--   tls_mode                 - none | tls-auth | tls-crypt | tls-crypt-v2
--   tls_crypt_v2_server_key  - the interface's v2 server key (wraps client keys)
--   tls_crypt_v2_client_key  - the per-client v2 key (embedded in its .ovpn)

ALTER TABLE openvpn_interfaces
  ADD COLUMN IF NOT EXISTS tls_mode                VARCHAR(20) NOT NULL DEFAULT 'tls-crypt',
  ADD COLUMN IF NOT EXISTS tls_crypt_v2_server_key TEXT;

-- Backfill the explicit mode from the keys existing interfaces already carry.
UPDATE openvpn_interfaces SET tls_mode =
  CASE
    WHEN COALESCE(tls_crypt_key, '') <> '' THEN 'tls-crypt'
    WHEN COALESCE(tls_auth_key, '')  <> '' THEN 'tls-auth'
    ELSE 'none'
  END;

ALTER TABLE openvpn_clients
  ADD COLUMN IF NOT EXISTS tls_crypt_v2_client_key TEXT;
