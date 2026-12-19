ALTER TABLE server_settings
    DROP COLUMN IF EXISTS geo_maxmind_license_key_encrypted,
    DROP COLUMN IF EXISTS geo_maxmind_account_id;
