-- MaxMind GeoLite2 credentials for the official download. GeoLite2 was
-- fetched from an unofficial GitHub mirror without any integrity check;
-- with an account ID and license key the gateway downloads from MaxMind and
-- verifies the published SHA256. The license key is stored encrypted
-- (EncryptedString) and never returned by the API.
ALTER TABLE server_settings
    ADD COLUMN IF NOT EXISTS geo_maxmind_account_id varchar(32),
    ADD COLUMN IF NOT EXISTS geo_maxmind_license_key_encrypted text;
