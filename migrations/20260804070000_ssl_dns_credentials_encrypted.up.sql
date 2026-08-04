-- Encrypt the DNS provider credentials in ssl_configurations.
--
-- dns_credentials is a JSONB blob holding, for Cloudflare, an API token with
-- Zone:Read + DNS:Edit on every zone -- effectively DNS control of the whole
-- account. It was the only credential of that weight stored in clear text while
-- 45 other columns in this schema use the *_encrypted convention.
--
-- It was not an oversight anyone made deliberately. The *_encrypted convention
-- is per-scalar-column, dns_credentials is a JSON object, and two queries read
-- INTO that JSON from SQL:
--
--     COALESCE(dns_credentials->>'apiToken', '')                    -- projection
--     length(dns_credentials::jsonb->>'apiToken') >= 30             -- filter
--
-- Both only work on plaintext, so the clear text was load-bearing. Those queries
-- are gone as of this release; selection now happens in Go after decryption.
--
-- The new column is added empty. Backfill happens in the gateway at startup
-- (backfillDNSCredentials), because the value can only be encrypted with the
-- master key, which SQL has no access to. Until a row is backfilled the reader
-- falls back to the plaintext column, so this migration is safe to apply to a
-- running system and safe to roll back.
ALTER TABLE ssl_configurations
    ADD COLUMN IF NOT EXISTS dns_credentials_encrypted TEXT;

COMMENT ON COLUMN ssl_configurations.dns_credentials_encrypted IS
    'AES-256-GCM ciphertext of the dns_credentials JSON, via AgentKeyManager. Written by the gateway; SQL must never read into it.';

COMMENT ON COLUMN ssl_configurations.dns_credentials IS
    'DEPRECATED, cleared once dns_credentials_encrypted is populated. Legacy plaintext JSON; kept only so a rollback to a pre-0.9.5.85 binary still finds its credentials.';
