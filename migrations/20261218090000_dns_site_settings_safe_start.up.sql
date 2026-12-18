-- Site DNS settings take effect (v0.9.6.1): upstream servers, cache and DNSSEC
-- of the site DNS page were stored but never applied by the agent. Before they
-- start to act, the values nobody could have tested are reset:
--
-- * DNSSEC validation is switched off everywhere. It was on by default and had
--   no effect, so "on" was never a tested decision; validation can break
--   internal names under signed public domains. Admins switch it on per site.
-- * An empty upstream list now means "automatic" (the resolvers the site
--   discovers, as before). Lists that still equal the old column default are
--   emptied; deliberately entered lists stay and take effect.
-- * Every row is marked pending so the sync worker pushes it to its site.

ALTER TABLE dns_configurations ALTER COLUMN upstream_servers SET DEFAULT '[]'::jsonb;
ALTER TABLE dns_configurations ALTER COLUMN dnssec_enabled SET DEFAULT false;

UPDATE dns_configurations
   SET upstream_servers = '[]'::jsonb
 WHERE upstream_servers @> '["1.1.1.1", "8.8.8.8"]'::jsonb
   AND upstream_servers <@ '["1.1.1.1", "8.8.8.8"]'::jsonb;

UPDATE dns_configurations SET dnssec_enabled = false;

UPDATE dns_configurations SET sync_status = 'pending';
