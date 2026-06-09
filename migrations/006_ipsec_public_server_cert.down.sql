-- 006_ipsec_public_server_cert.down.sql
BEGIN;

ALTER TABLE ipsec_interfaces
    DROP COLUMN IF EXISTS public_cert_domain;

COMMIT;
