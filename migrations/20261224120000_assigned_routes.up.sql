-- Route assignments: a template may take its destinations from the network
-- list (route_template_networks), so neither of its own destination columns has
-- to be set. The old rule demanded exactly one and rejected every such template.
ALTER TABLE public.route_templates
    DROP CONSTRAINT route_template_destination_check,
    ADD CONSTRAINT route_template_destination_check
        CHECK (destination_network_id IS NULL OR destination_cidr IS NULL);

-- A deleted agent group kept its routes, and a deleted network left a route
-- without a destination, which made the whole list unreadable.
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
     LEFT JOIN public.agent_group_members agm ON (((ra.target_type = 'agent_group'::public.assignment_target_type) AND (agm.agent_group_id = ra.agent_group_id) AND (EXISTS ( SELECT 1
           FROM public.agent_groups ag
          WHERE ((ag.id = agm.agent_group_id) AND ag.is_active))))))
  WHERE ((ra.enabled = true) AND ((ra.target_type = 'agent'::public.assignment_target_type) OR (agm.agent_id IS NOT NULL)))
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
     LEFT JOIN public.agent_group_members agm ON (((ra.target_type = 'agent_group'::public.assignment_target_type) AND (agm.agent_group_id = ra.agent_group_id) AND (EXISTS ( SELECT 1
           FROM public.agent_groups ag
          WHERE ((ag.id = agm.agent_group_id) AND ag.is_active))))))
  WHERE ((ra.enabled = true) AND ((ra.target_type = 'agent'::public.assignment_target_type) OR (agm.agent_id IS NOT NULL)) AND (COALESCE(n.network_cidr, rt.destination_cidr) IS NOT NULL) AND (NOT (EXISTS ( SELECT 1
           FROM public.route_template_networks rtn
          WHERE (rtn.template_id = rt.id)))));

-- Networks that a route assignment added to a WireGuard peer, so that exactly
-- these are taken away again.
CREATE TABLE public.assigned_peer_networks (
    peer_id integer NOT NULL REFERENCES public.wireguard_peers(id) ON DELETE CASCADE,
    network_cidr cidr NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    PRIMARY KEY (peer_id, network_cidr)
);

-- An inactive network could not be told apart from a deleted one, so neither
-- was shown. Inactive networks were invisible until now: they count as deleted.
ALTER TABLE public.networks ADD COLUMN deleted_at timestamp with time zone;
UPDATE public.networks SET deleted_at = updated_at WHERE NOT is_active;

-- The name of something deleted can be used again.
ALTER TABLE public.networks DROP CONSTRAINT networks_network_name_key;
CREATE UNIQUE INDEX uq_networks_name ON public.networks (network_name) WHERE deleted_at IS NULL;
ALTER TABLE public.agent_groups DROP CONSTRAINT agent_groups_group_name_key;
CREATE UNIQUE INDEX uq_agent_groups_name ON public.agent_groups (group_name) WHERE is_active;
ALTER TABLE public.network_groups DROP CONSTRAINT network_groups_group_name_key;
CREATE UNIQUE INDEX uq_network_groups_name ON public.network_groups (group_name) WHERE is_active;
ALTER TABLE public.route_templates DROP CONSTRAINT route_templates_template_name_key;
CREATE UNIQUE INDEX uq_route_templates_name ON public.route_templates (template_name) WHERE is_active;
ALTER TABLE public.services DROP CONSTRAINT services_network_id_service_name_key;
CREATE UNIQUE INDEX uq_services_name ON public.services (network_id, service_name) WHERE is_active;
