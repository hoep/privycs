-- Fails while two rows share a name, one of them deleted: rename one first.
DROP INDEX IF EXISTS public.uq_networks_name;
ALTER TABLE public.networks ADD CONSTRAINT networks_network_name_key UNIQUE (network_name);
DROP INDEX IF EXISTS public.uq_agent_groups_name;
ALTER TABLE public.agent_groups ADD CONSTRAINT agent_groups_group_name_key UNIQUE (group_name);
DROP INDEX IF EXISTS public.uq_network_groups_name;
ALTER TABLE public.network_groups ADD CONSTRAINT network_groups_group_name_key UNIQUE (group_name);
DROP INDEX IF EXISTS public.uq_route_templates_name;
ALTER TABLE public.route_templates ADD CONSTRAINT route_templates_template_name_key UNIQUE (template_name);
DROP INDEX IF EXISTS public.uq_services_name;
ALTER TABLE public.services ADD CONSTRAINT services_network_id_service_name_key UNIQUE (network_id, service_name);

ALTER TABLE public.networks DROP COLUMN IF EXISTS deleted_at;
DROP TABLE IF EXISTS public.assigned_peer_networks;

CREATE OR REPLACE VIEW public.agent_routes_expanded AS
 SELECT
        CASE
            WHEN (ra.target_type = 'agent'::public.assignment_target_type) THEN ra.agent_id
            WHEN (ra.target_type = 'agent_group'::public.assignment_target_type) THEN agm.agent_id
            ELSE NULL::character varying
        END AS agent_id,
    rt.id AS route_template_id,
    rt.template_name,
    n.network_cidr AS destination_cidr,
    n.network_name AS destination_name,
    COALESCE(ra.override_gateway, rt.gateway) AS gateway,
    COALESCE(ra.override_metric, rt.metric) AS metric,
    COALESCE(ra.override_interface, rt.interface_name) AS interface_name,
    COALESCE(ra.override_routing_table_id, rt.routing_table_id) AS routing_table_id,
    rt.failover_enabled,
    rt.failover_gateway,
    rt.health_check_enabled,
    rt.health_check_interval,
    rt.health_check_timeout,
    ra.id AS assignment_id,
    ra.target_type,
    ra.enabled AS assignment_enabled,
    ra.created_at AS assignment_created_at,
    n.network_type,
    n.location,
    n.tags AS network_tags,
    rt.tags AS template_tags
   FROM ((((public.route_assignments ra
     JOIN public.route_templates rt ON (((rt.id = ra.route_template_id) AND (rt.is_active = true))))
     JOIN public.route_template_networks rtn ON ((rtn.template_id = rt.id)))
     JOIN public.networks n ON (((n.id = rtn.network_id) AND (n.is_active = true))))
     LEFT JOIN public.agent_group_members agm ON (((ra.target_type = 'agent_group'::public.assignment_target_type) AND (agm.agent_group_id = ra.agent_group_id))))
  WHERE (ra.enabled = true)
UNION ALL
 SELECT
        CASE
            WHEN (ra.target_type = 'agent'::public.assignment_target_type) THEN ra.agent_id
            WHEN (ra.target_type = 'agent_group'::public.assignment_target_type) THEN agm.agent_id
            ELSE NULL::character varying
        END AS agent_id,
    rt.id AS route_template_id,
    rt.template_name,
    COALESCE(n.network_cidr, rt.destination_cidr) AS destination_cidr,
    COALESCE(n.network_name, 'Custom Route'::character varying) AS destination_name,
    COALESCE(ra.override_gateway, rt.gateway) AS gateway,
    COALESCE(ra.override_metric, rt.metric) AS metric,
    COALESCE(ra.override_interface, rt.interface_name) AS interface_name,
    COALESCE(ra.override_routing_table_id, rt.routing_table_id) AS routing_table_id,
    rt.failover_enabled,
    rt.failover_gateway,
    rt.health_check_enabled,
    rt.health_check_interval,
    rt.health_check_timeout,
    ra.id AS assignment_id,
    ra.target_type,
    ra.enabled AS assignment_enabled,
    ra.created_at AS assignment_created_at,
    n.network_type,
    n.location,
    n.tags AS network_tags,
    rt.tags AS template_tags
   FROM (((public.route_assignments ra
     JOIN public.route_templates rt ON (((rt.id = ra.route_template_id) AND (rt.is_active = true))))
     LEFT JOIN public.networks n ON (((n.id = rt.destination_network_id) AND (n.is_active = true))))
     LEFT JOIN public.agent_group_members agm ON (((ra.target_type = 'agent_group'::public.assignment_target_type) AND (agm.agent_group_id = ra.agent_group_id))))
  WHERE ((ra.enabled = true) AND (NOT (EXISTS ( SELECT 1
           FROM public.route_template_networks rtn
          WHERE (rtn.template_id = rt.id)))));

-- Templates that only use the network list do not fit the old rule.
ALTER TABLE public.route_templates
    DROP CONSTRAINT route_template_destination_check,
    ADD CONSTRAINT route_template_destination_check CHECK (
        (destination_network_id IS NOT NULL AND destination_cidr IS NULL)
        OR (destination_network_id IS NULL AND destination_cidr IS NOT NULL)) NOT VALID;
