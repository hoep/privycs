-- 0.9.6.60
--
-- IPSec as an EXIT tunnel was dropped (owner decision; API and agent code
-- removed in v0.9.6.43). This removes its storage: the tables
-- ipsec_overlay_exits and ipsec_overlay_providers and the column
-- peer_routing_rules.ipsec_overlay_exit_id. All three were empty on prod
-- (0 / 0 rows, 0 rules with ipsec_overlay_exit_id set).
--
-- IPSec as a CLIENT protocol is untouched: IPSec clients keep being routed
-- through WireGuard and OpenVPN exits (peer_routing_rules.ipsec_connection_id,
-- client_protocol = 'ipsec').
--
-- Deploy the matching gateway BEFORE applying this: an older gateway drops and
-- rebuilds unified_provider_exits with an IPSec leg at every start and would
-- fail to recreate it once the tables are gone.

-- 1. Views and functions that read the tables or the column, rewritten
--    without the IPSec-exit branches (columns and signatures unchanged).
CREATE OR REPLACE VIEW unified_provider_exits AS
SELECT 'wireguard'::character varying(20) AS exit_vpn_type,
    p.id::character varying(36) AS exit_id,
    p.peer_name AS exit_name,
    COALESCE(p.provider_country_code, p.country_code) AS country_code,
    p.provider_city AS city,
    p.endpoint,
    p.health_status,
    p.latency_ms::integer AS latency_ms,
    p.interface_id AS direct_interface_id,
    'wireguard'::character varying(20) AS direct_interface_type,
    wi.interface_name AS direct_interface_name,
    wi.agent_id AS direct_agent_id,
    p.network_namespace,
    COALESCE(p.dns_only, false) AS dns_only,
    p.created_at,
    p.updated_at,
    NULLIF(TRIM(BOTH FROM p.geo_country_code), ''::text) AS geo_country_code
   FROM wireguard_peers p
     JOIN wireguard_interfaces wi ON p.interface_id = wi.id
  WHERE wi.interface_role::text = 'overlay_providers'::text
UNION ALL
 SELECT 'openvpn'::character varying(20) AS exit_vpn_type,
    oe.id::character varying(36) AS exit_id,
    oe.exit_name,
    oe.country_code,
    oe.city,
    concat(oe.server_hostname, ':', oe.port) AS endpoint,
    oe.health_status,
    oe.latency_ms,
    COALESCE(oe.interface_id, oi_fallback.id) AS direct_interface_id,
    'openvpn'::character varying(20) AS direct_interface_type,
    COALESCE(oi.interface_name, oi_fallback.interface_name) AS direct_interface_name,
    COALESCE(oi.agent_id, oi_fallback.agent_id) AS direct_agent_id,
    oe.network_namespace,
    COALESCE(oe.dns_only, false) AS dns_only,
    oe.created_at,
    oe.updated_at,
    NULLIF(TRIM(BOTH FROM oe.geo_country_code), ''::text) AS geo_country_code
   FROM openvpn_overlay_exits oe
     LEFT JOIN openvpn_interfaces oi ON oe.interface_id = oi.id
     LEFT JOIN openvpn_overlay_providers op ON oe.provider_id = op.id
     LEFT JOIN openvpn_interfaces oi_fallback ON op.agent_id::text = oi_fallback.agent_id::text AND oi_fallback.interface_role::text = 'overlay_providers'::text AND oe.interface_id IS NULL;

CREATE OR REPLACE VIEW unified_client_routing_rules AS
SELECT 'wireguard'::character varying(20) AS client_protocol,
    r.peer_id AS client_id,
    p.peer_name AS client_name,
    p.allowed_ips AS client_network,
    i.agent_id,
    i.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
        CASE
            WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'::text
            WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'::text
            ELSE NULL::text
        END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
   FROM peer_routing_rules r
     JOIN wireguard_peers p ON r.peer_id = p.id
     JOIN wireguard_interfaces i ON p.interface_id = i.id
  WHERE r.peer_id IS NOT NULL AND (r.client_protocol::text = 'wireguard'::text OR r.client_protocol IS NULL)
UNION ALL
 SELECT 'openvpn'::character varying(20) AS client_protocol,
    r.openvpn_client_id AS client_id,
    c.client_name,
    c.assigned_ip::text AS client_network,
    oi.agent_id,
    oi.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
        CASE
            WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'::text
            WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'::text
            ELSE NULL::text
        END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
   FROM peer_routing_rules r
     JOIN openvpn_clients c ON r.openvpn_client_id = c.id
     JOIN openvpn_interfaces oi ON c.interface_id = oi.id
  WHERE r.openvpn_client_id IS NOT NULL AND r.client_protocol::text = 'openvpn'::text
UNION ALL
 SELECT 'ipsec'::character varying(20) AS client_protocol,
    r.ipsec_connection_id AS client_id,
    ic.connection_name AS client_name,
    ic.virtual_ip AS client_network,
    ii.agent_id,
    ii.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
        CASE
            WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'::text
            WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'::text
            ELSE NULL::text
        END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
   FROM peer_routing_rules r
     JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
     JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
  WHERE r.ipsec_connection_id IS NOT NULL AND r.client_protocol::text = 'ipsec'::text;

CREATE OR REPLACE FUNCTION public.get_client_routing_assignment(p_client_id integer, p_client_protocol character varying)
 RETURNS TABLE(exit_protocol character varying, exit_id integer, exit_name character varying, routing_policy character varying, namespace character varying, veth_host character varying, veth_ns character varying)
 LANGUAGE plpgsql
AS $function$
BEGIN
    RETURN QUERY
    SELECT
        r.exit_protocol,
        r.exit_id,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.peer_name
            WHEN r.exit_protocol = 'openvpn' THEN oe.exit_name
            ELSE NULL::VARCHAR(255)
        END AS exit_name,
        r.routing_policy,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.network_namespace
            WHEN r.exit_protocol = 'openvpn' THEN oe.network_namespace
            ELSE NULL::VARCHAR(255)
        END AS namespace,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.veth_host
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_host
            ELSE NULL::VARCHAR(20)
        END AS veth_host,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.veth_namespace
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_namespace
            ELSE NULL::VARCHAR(20)
        END AS veth_ns
    FROM unified_client_routing_rules r
    LEFT JOIN wireguard_peers wp ON r.exit_protocol = 'wireguard' AND r.exit_id = wp.id
    LEFT JOIN openvpn_overlay_exits oe ON r.exit_protocol = 'openvpn' AND r.exit_id = oe.id
    WHERE r.client_id = p_client_id
      AND r.client_protocol = p_client_protocol
      AND r.enabled = true
    LIMIT 1;
END;
$function$;

CREATE OR REPLACE FUNCTION public.find_clients_on_unhealthy_exits()
 RETURNS TABLE(client_protocol character varying, client_id integer, client_name character varying, agent_id character varying, current_exit_protocol character varying, current_exit_id integer, current_exit_name character varying, routing_policy character varying, protocol_preference character varying)
 LANGUAGE plpgsql
AS $function$
BEGIN
    RETURN QUERY
    -- WireGuard clients on unhealthy WireGuard exits
    SELECT
        'wireguard'::VARCHAR(20) AS client_protocol,
        r.peer_id AS client_id,
        p.peer_name AS client_name,
        i.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN wireguard_peers p ON r.peer_id = p.id
    JOIN wireguard_interfaces i ON p.interface_id = i.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- WireGuard clients on unhealthy OpenVPN exits
    SELECT
        'wireguard'::VARCHAR(20) AS client_protocol,
        r.peer_id AS client_id,
        p.peer_name AS client_name,
        i.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN wireguard_peers p ON r.peer_id = p.id
    JOIN wireguard_interfaces i ON p.interface_id = i.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

    UNION ALL

    -- OpenVPN clients on unhealthy WireGuard exits
    SELECT
        'openvpn'::VARCHAR(20) AS client_protocol,
        r.openvpn_client_id AS client_id,
        c.client_name,
        oi.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN openvpn_clients c ON r.openvpn_client_id = c.id
    JOIN openvpn_interfaces oi ON c.interface_id = oi.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.client_protocol = 'openvpn'
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- OpenVPN clients on unhealthy OpenVPN exits
    SELECT
        'openvpn'::VARCHAR(20) AS client_protocol,
        r.openvpn_client_id AS client_id,
        c.client_name,
        oi.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN openvpn_clients c ON r.openvpn_client_id = c.id
    JOIN openvpn_interfaces oi ON c.interface_id = oi.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.client_protocol = 'openvpn'
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

    UNION ALL

    -- IPSec clients on unhealthy WireGuard exits
    SELECT
        'ipsec'::VARCHAR(20) AS client_protocol,
        r.ipsec_connection_id AS client_id,
        ic.connection_name AS client_name,
        ii.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
    JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.client_protocol = 'ipsec'
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- IPSec clients on unhealthy OpenVPN exits
    SELECT
        'ipsec'::VARCHAR(20) AS client_protocol,
        r.ipsec_connection_id AS client_id,
        ic.connection_name AS client_name,
        ii.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
    JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.client_protocol = 'ipsec'
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false);
END;
$function$;

-- 2. The column and its index/foreign key.
DROP INDEX IF EXISTS idx_peer_routing_rules_ipsec_exit;
ALTER TABLE peer_routing_rules DROP CONSTRAINT IF EXISTS peer_routing_rules_ipsec_exit_fkey;
ALTER TABLE peer_routing_rules DROP COLUMN IF EXISTS ipsec_overlay_exit_id;

-- 3. The tables. ipsec_control_events.exit_id stays as a plain column (both
--    rows on prod have it NULL); only its foreign key goes.
ALTER TABLE ipsec_control_events DROP CONSTRAINT IF EXISTS ipsec_control_events_exit_id_fkey;
DROP TABLE IF EXISTS ipsec_overlay_exits;
DROP TABLE IF EXISTS ipsec_overlay_providers;
