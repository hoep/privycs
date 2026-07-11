-- Extend per-agent DNS filtering with two user-driven lists:
--   custom_sources    -- extra blocklist source URLs (one per line), fetched and
--                        merged into the dnsmasq blocklist drop-in alongside the
--                        curated sources.
--   allowlist_domains -- domains that must NEVER be blocked (one per line); written
--                        as `server=/domain/#` rules in a separate dnsmasq drop-in
--                        that overrides the blocklist for those names.
-- Both default to '' (empty = feature unused), so existing rows are unaffected.
ALTER TABLE dns_blocklist_config
    ADD COLUMN IF NOT EXISTS custom_sources    TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS allowlist_domains TEXT NOT NULL DEFAULT '';
