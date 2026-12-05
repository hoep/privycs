ALTER TABLE ipsec_connections
    DROP COLUMN IF EXISTS ppk_secret_encrypted;
ALTER TABLE ipsec_connections
    DROP COLUMN IF EXISTS ppk_id;
ALTER TABLE ipsec_interfaces
    DROP COLUMN IF EXISTS ppk_required;
