BEGIN;

DROP INDEX IF EXISTS idx_domain_routing_groups_source_group_id;

ALTER TABLE domain_routing_groups
    DROP COLUMN IF EXISTS learned_ips_synced_at;

ALTER TABLE domain_routing_groups
    DROP COLUMN IF EXISTS source_group_id;

ALTER TABLE agent_configurations
    DROP COLUMN IF EXISTS coredns_installed;

ALTER TABLE agent_configurations
    DROP COLUMN IF EXISTS dns_routing_capable;

COMMIT;
