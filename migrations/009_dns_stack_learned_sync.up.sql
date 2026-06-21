-- Deployable DNS stack + learned-rules sync.
--
-- Two related capabilities are added here:
--
-- 1) Learned-IP sync between domain routing groups. When a group is copied to
--    another agent with "keep_synced" enabled, the copy's source_group_id points
--    back at the original. A background worker periodically merges the source
--    group's learned_ips (resolved IPs the agent's ipset bridge discovered) into
--    each synced copy so geo-unblock targets stay current across the fleet
--    without re-running DNS resolution on every agent. learned_ips (jsonb) is
--    pre-existing on domain_routing_groups; only the sync bookkeeping is new.
--
-- 2) Agent DNS-stack capability reporting. agent_configurations gains two
--    booleans the agent reports on registration/heartbeat, mirroring the
--    awg_capable / is_container pattern: dns_routing_capable (host can run the
--    dnsmasq/ipset/ip-rule domain-routing stack) and coredns_installed (the
--    optional CoreDNS resolver is installed). The frontend uses these to filter
--    valid copy-to-agent targets. Defaults false = conservative / not-capable,
--    byte-identical to pre-migration behaviour for existing rows.

BEGIN;

-- 1) Learned-IP sync bookkeeping on domain_routing_groups
ALTER TABLE domain_routing_groups
    ADD COLUMN IF NOT EXISTS source_group_id INTEGER NULL
        REFERENCES domain_routing_groups(id) ON DELETE SET NULL;

ALTER TABLE domain_routing_groups
    ADD COLUMN IF NOT EXISTS learned_ips_synced_at TIMESTAMP NULL;

CREATE INDEX IF NOT EXISTS idx_domain_routing_groups_source_group_id
    ON domain_routing_groups(source_group_id);

COMMENT ON COLUMN domain_routing_groups.source_group_id IS
    'When non-NULL, this group is a synced copy of another group (the source). A background worker periodically merges the source group''s learned_ips into this group and re-syncs to the target agent. ON DELETE SET NULL so deleting the source detaches the copy rather than removing it.';

COMMENT ON COLUMN domain_routing_groups.learned_ips_synced_at IS
    'Timestamp of the last successful learned_ips merge from source_group_id into this group. NULL = never synced.';

-- 2) Agent DNS-stack capability flags on agent_configurations
ALTER TABLE agent_configurations
    ADD COLUMN IF NOT EXISTS dns_routing_capable BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE agent_configurations
    ADD COLUMN IF NOT EXISTS coredns_installed BOOLEAN NOT NULL DEFAULT false;

COMMENT ON COLUMN agent_configurations.dns_routing_capable IS
    'Reported by the agent on registration/heartbeat. True when the host can run the domain-routing DNS stack (dnsmasq + ipset + ip-rule). Used by the frontend to filter valid copy-to-agent / deploy-stack targets. Default false = not capable.';

COMMENT ON COLUMN agent_configurations.coredns_installed IS
    'Reported by the agent on registration/heartbeat. True when the optional CoreDNS resolver is installed on the host. Default false = not installed.';

COMMIT;
