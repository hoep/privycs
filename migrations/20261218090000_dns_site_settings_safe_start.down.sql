-- Restores the previous column defaults. The reset values (DNSSEC off,
-- emptied default upstream lists) are not restored: they had no effect before
-- v0.9.6.1, and an older agent rejects an empty upstream list, so the emptied
-- lists get the old default back.
ALTER TABLE dns_configurations ALTER COLUMN upstream_servers SET DEFAULT '["1.1.1.1", "8.8.8.8"]'::jsonb;
ALTER TABLE dns_configurations ALTER COLUMN dnssec_enabled SET DEFAULT true;

UPDATE dns_configurations
   SET upstream_servers = '["1.1.1.1", "8.8.8.8"]'::jsonb
 WHERE upstream_servers = '[]'::jsonb;
