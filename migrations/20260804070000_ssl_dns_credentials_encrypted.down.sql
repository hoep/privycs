-- Roll back the encrypted DNS credentials column.
--
-- READ THIS BEFORE ROLLING BACK: the gateway clears the plaintext
-- dns_credentials value once it has written and read back the encrypted copy.
-- Leaving the plaintext in place would defeat the entire point of the change,
-- so after a successful backfill the credential exists ONLY in encrypted form.
--
-- Dropping this column therefore DOES lose the credential. After rolling back,
-- re-enter the DNS provider token under Settings -> SSL; nothing else breaks in
-- the meantime, because certbot keeps using the credentials file the gateway
-- already wrote to /etc/privycs/cloudflare.ini and existing certificates renew
-- from it.
--
-- The column itself is only ADDed by the up migration, so dropping it returns
-- the schema exactly to its previous shape.
ALTER TABLE ssl_configurations
    DROP COLUMN IF EXISTS dns_credentials_encrypted;

COMMENT ON COLUMN ssl_configurations.dns_credentials IS NULL;
