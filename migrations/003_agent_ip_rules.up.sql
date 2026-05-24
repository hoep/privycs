-- 003_agent_ip_rules.up.sql
--
-- v0.9.0.12: per-agent ip-rule (Policy Routing) configuration.
--
-- This is the agent-scoped counterpart to route_templates. ip rules are
-- inherently per-host (fwmark IDs, priority slots, and routing tables are
-- machine-local) so there is intentionally no template/assignment indirection;
-- each row IS the rule for one agent. The UI lives in /servers/{id}/config/routing
-- (RoutingConfig.vue stub gets filled).
--
-- Field model maps 1:1 onto `ip rule add`:
--   selector  := from <from_cidr>  [to <to_cidr>]  [fwmark <fwmark>[/<fwmask>]]
--   priority  := pref <priority>
--   action    := lookup <table_id>  |  blackhole  |  unreachable  |  prohibit
--
-- Selector CHECK: at least one of (from_cidr, to_cidr, fwmark) must be set,
-- otherwise the rule would match every packet on the host -- almost certainly
-- an operator error and disastrous.
--
-- Action CHECK: action='lookup' iff table_id IS NOT NULL. The other three
-- actions are terminal (drop the packet) so a routing table makes no sense.
--
-- Priority range 1..32765 leaves the kernel-managed slots alone:
--   0     -> local lookup (kernel)
--   32766 -> main lookup (kernel)
--   32767 -> default lookup (kernel)
--
-- Reversible via .down.sql (drops table, indexes, comments).

BEGIN;

-- ============================================================================
-- 1. Table
-- ============================================================================
CREATE TABLE IF NOT EXISTS agent_ip_rules (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id    varchar(255) NOT NULL,
    rule_name   varchar(100) NOT NULL,
    description text,

    -- Selectors (at least one required, enforced by CHECK below)
    from_cidr   cidr     NULL,
    to_cidr     cidr     NULL,
    fwmark      bigint   NULL CHECK (fwmark IS NULL OR (fwmark >= 0 AND fwmark <= 4294967295)),
    fwmask      bigint   NULL CHECK (fwmask IS NULL OR (fwmask >= 0 AND fwmask <= 4294967295)),

    -- Priority: lower number = higher precedence in the rule list.
    -- Range carved out of kernel-managed slots (see header comment).
    priority    integer  NOT NULL DEFAULT 1000
                CHECK (priority >= 1 AND priority <= 32765),

    -- Action
    action      varchar(20) NOT NULL
                CHECK (action IN ('lookup', 'blackhole', 'unreachable', 'prohibit')),
    table_id    integer NULL
                CHECK (table_id IS NULL OR (table_id >= 0 AND table_id <= 252)),

    -- Lifecycle
    enabled     boolean NOT NULL DEFAULT true,

    -- Audit
    created_at  timestamp with time zone NOT NULL DEFAULT now(),
    updated_at  timestamp with time zone NOT NULL DEFAULT now(),
    created_by  uuid NULL,
    updated_by  uuid NULL,

    -- action=lookup MUST have table_id; other actions MUST NOT.
    CONSTRAINT agent_ip_rules_action_table_check CHECK (
        (action = 'lookup'  AND table_id IS NOT NULL) OR
        (action <> 'lookup' AND table_id IS NULL)
    ),

    -- At least one selector must be present, otherwise the rule matches
    -- every packet and would brick the host's networking.
    CONSTRAINT agent_ip_rules_selector_required CHECK (
        from_cidr IS NOT NULL OR to_cidr IS NOT NULL OR fwmark IS NOT NULL
    ),

    -- fwmask without fwmark is meaningless.
    CONSTRAINT agent_ip_rules_fwmask_requires_fwmark CHECK (
        fwmask IS NULL OR fwmark IS NOT NULL
    )
);

-- ============================================================================
-- 2. Indexes
-- ============================================================================
-- Partial index for the hot read path: sync handler queries enabled rules per agent.
CREATE INDEX IF NOT EXISTS idx_agent_ip_rules_agent_enabled
    ON agent_ip_rules (agent_id)
 WHERE enabled = true;

-- Ordered scan when delivering rules to agent (priority drives precedence).
CREATE INDEX IF NOT EXISTS idx_agent_ip_rules_agent_priority
    ON agent_ip_rules (agent_id, priority);

-- ============================================================================
-- 3. Comments (PostgreSQL system catalog docs)
-- ============================================================================
COMMENT ON TABLE agent_ip_rules IS
    $cmt$Per-agent Linux `ip rule` policy routing entries. Each row maps to one `ip rule add` invocation on the target agent. Agent-scoped (no template/assignment indirection) because fwmark IDs, priority slots, and routing tables are machine-local. Selector and action validation enforced by table CHECKs.$cmt$;

COMMENT ON COLUMN agent_ip_rules.priority IS
    $cmt$Linux ip-rule preference. Lower = matched first. Range 1..32765 leaves kernel-managed slots (0=local, 32766=main, 32767=default) intact.$cmt$;

COMMENT ON COLUMN agent_ip_rules.fwmark IS
    $cmt$Optional iptables firewall mark selector. 32-bit unsigned. Combine with fwmask for masked matches (mark = matched_mark & fwmask).$cmt$;

COMMENT ON COLUMN agent_ip_rules.action IS
    $cmt$One of: lookup (consult table_id), blackhole (silently drop), unreachable (drop with ICMP unreachable), prohibit (drop with ICMP admin-prohibited).$cmt$;

COMMENT ON COLUMN agent_ip_rules.table_id IS
    $cmt$Routing table ID for action=lookup. Must be NULL for other actions. Range 0..252; 254=main is allowed but usually unintended.$cmt$;

COMMIT;
