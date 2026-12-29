-- Certificates are renewed before they expire, and the one a device still
-- holds stays valid until its own expiry. These columns remember it, so that
-- revoking or deleting the device blocks it as well.
ALTER TABLE openvpn_clients ADD COLUMN IF NOT EXISTS previous_certificate_pem text;
ALTER TABLE ipsec_certificates ADD COLUMN IF NOT EXISTS renewed_to_id integer
    REFERENCES ipsec_certificates(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_ipsec_cert_renewed_to ON ipsec_certificates (renewed_to_id)
    WHERE renewed_to_id IS NOT NULL;
