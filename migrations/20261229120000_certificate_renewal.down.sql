DROP INDEX IF EXISTS idx_ipsec_cert_renewed_to;
ALTER TABLE ipsec_certificates DROP COLUMN IF EXISTS renewed_to_id;
ALTER TABLE openvpn_clients DROP COLUMN IF EXISTS previous_certificate_pem;
