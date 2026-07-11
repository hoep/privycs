ALTER TABLE dns_blocklist_config
    DROP COLUMN IF EXISTS custom_sources,
    DROP COLUMN IF EXISTS allowlist_domains;
