-- 002_route_template_multi_network.up.sql
--
-- v0.9.0.9: multi-network per route template.
--
-- Before: a route_template referenced ONE network via destination_network_id
-- (or fell back to destination_cidr if NULL). The view agent_routes_expanded
-- LEFT-JOINed networks once.
--
-- After: a junction table route_template_networks(template_id, network_id)
-- holds zero, one, or many networks per template. The view's destination
-- side becomes a UNION ALL of two paths:
--   Path A: templates WITH junction rows -> fan out one expanded route per
--           network in the junction (multi-network expansion).
--   Path B: templates WITHOUT junction rows -> fall back to the legacy
--           destination_cidr / destination_network_id pair (unchanged shape).
--
-- Existing data is backfilled into the junction so every template that
-- previously had a destination_network_id keeps producing the same single
-- expanded route after the migration. The destination_network_id column is
-- kept in route_templates for backward compatibility but is only read by the
-- view in Path B (templates without junction rows). New code writes to the
-- junction; the column is effectively superseded.
--
-- Reversible via .down.sql (drops junction, restores prior view).

BEGIN;

-- ============================================================================
-- 1. Junction table
-- ============================================================================
CREATE TABLE IF NOT EXISTS route_template_networks (
    template_id uuid NOT NULL REFERENCES route_templates(id) ON DELETE CASCADE,
    network_id  uuid NOT NULL REFERENCES networks(id)         ON DELETE RESTRICT,
    created_at  timestamp with time zone NOT NULL DEFAULT now(),
    PRIMARY KEY (template_id, network_id)
);
CREATE INDEX IF NOT EXISTS idx_route_template_networks_template_id
    ON route_template_networks (template_id);
CREATE INDEX IF NOT EXISTS idx_route_template_networks_network_id
    ON route_template_networks (network_id);

COMMENT ON TABLE route_template_networks IS
    $cmt$Multi-network junction for route_templates. A template with N rows here fans out into N expanded routes per agent assignment via the agent_routes_expanded view (Path A). Templates with zero rows fall back to route_templates.destination_cidr / destination_network_id (Path B).$cmt$;

-- ============================================================================
-- 2. Backfill: every existing template with destination_network_id IS NOT NULL
-- gets a single junction row, so its expanded-route count stays identical.
-- ============================================================================
INSERT INTO route_template_networks (template_id, network_id)
SELECT rt.id, rt.destination_network_id
FROM route_templates rt
WHERE rt.destination_network_id IS NOT NULL
ON CONFLICT (template_id, network_id) DO NOTHING;

-- ============================================================================
-- 3. Rewrite the view: UNION ALL of Path A (junction-fan-out) and Path B
-- (legacy destination_cidr). Both branches produce the SAME 24-column shape
-- so the Go scanner (GetAssignedRoutesForAgent) needs no changes.
-- ============================================================================
DROP VIEW IF EXISTS agent_routes_expanded;

CREATE VIEW agent_routes_expanded AS
-- Path A: multi-network templates (junction rows present)
SELECT
    CASE
        WHEN ra.target_type = 'agent'::assignment_target_type       THEN ra.agent_id
        WHEN ra.target_type = 'agent_group'::assignment_target_type THEN agm.agent_id
        ELSE NULL::character varying
    END                                                     AS agent_id,
    rt.id                                                   AS route_template_id,
    rt.template_name,
    n.network_cidr                                          AS destination_cidr,
    n.network_name                                          AS destination_name,
    COALESCE(ra.override_gateway,           rt.gateway)            AS gateway,
    COALESCE(ra.override_metric,            rt.metric)             AS metric,
    COALESCE(ra.override_interface,         rt.interface_name)     AS interface_name,
    COALESCE(ra.override_routing_table_id,  rt.routing_table_id)   AS routing_table_id,
    rt.failover_enabled,
    rt.failover_gateway,
    rt.health_check_enabled,
    rt.health_check_interval,
    rt.health_check_timeout,
    ra.id                                                   AS assignment_id,
    ra.target_type,
    ra.enabled                                              AS assignment_enabled,
    ra.created_at                                           AS assignment_created_at,
    n.network_type,
    n.location,
    n.tags                                                  AS network_tags,
    rt.tags                                                 AS template_tags
FROM route_assignments  ra
JOIN route_templates    rt  ON rt.id = ra.route_template_id AND rt.is_active = true
JOIN route_template_networks rtn ON rtn.template_id = rt.id
JOIN networks           n   ON n.id  = rtn.network_id AND n.is_active = true
LEFT JOIN agent_group_members agm
    ON ra.target_type = 'agent_group'::assignment_target_type
   AND agm.agent_group_id = ra.agent_group_id
WHERE ra.enabled = true

UNION ALL

-- Path B: legacy single-network OR destination_cidr-only templates
-- (templates with NO rows in route_template_networks fall through here)
SELECT
    CASE
        WHEN ra.target_type = 'agent'::assignment_target_type       THEN ra.agent_id
        WHEN ra.target_type = 'agent_group'::assignment_target_type THEN agm.agent_id
        ELSE NULL::character varying
    END                                                     AS agent_id,
    rt.id                                                   AS route_template_id,
    rt.template_name,
    COALESCE(n.network_cidr,  rt.destination_cidr)          AS destination_cidr,
    COALESCE(n.network_name, 'Custom Route'::character varying) AS destination_name,
    COALESCE(ra.override_gateway,           rt.gateway)            AS gateway,
    COALESCE(ra.override_metric,            rt.metric)             AS metric,
    COALESCE(ra.override_interface,         rt.interface_name)     AS interface_name,
    COALESCE(ra.override_routing_table_id,  rt.routing_table_id)   AS routing_table_id,
    rt.failover_enabled,
    rt.failover_gateway,
    rt.health_check_enabled,
    rt.health_check_interval,
    rt.health_check_timeout,
    ra.id                                                   AS assignment_id,
    ra.target_type,
    ra.enabled                                              AS assignment_enabled,
    ra.created_at                                           AS assignment_created_at,
    n.network_type,
    n.location,
    n.tags                                                  AS network_tags,
    rt.tags                                                 AS template_tags
FROM route_assignments  ra
JOIN route_templates    rt  ON rt.id = ra.route_template_id AND rt.is_active = true
LEFT JOIN networks      n   ON n.id  = rt.destination_network_id AND n.is_active = true
LEFT JOIN agent_group_members agm
    ON ra.target_type = 'agent_group'::assignment_target_type
   AND agm.agent_group_id = ra.agent_group_id
WHERE ra.enabled = true
  AND NOT EXISTS (
        SELECT 1 FROM route_template_networks rtn WHERE rtn.template_id = rt.id
  );

COMMENT ON VIEW agent_routes_expanded IS
    $cmt$Per-agent expanded routes. UNION ALL of two paths: Path A fans out route_template_networks junction rows (multi-network templates); Path B handles legacy templates without junction rows via destination_cidr / destination_network_id.$cmt$;

COMMIT;
