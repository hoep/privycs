-- Restore unified_provider_exits without geo_country_code (no dependent views),
-- then drop the columns it referenced.
DROP VIEW IF EXISTS unified_provider_exits;
CREATE VIEW unified_provider_exits AS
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
    p.updated_at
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
    oe.updated_at
   FROM openvpn_overlay_exits oe
     LEFT JOIN openvpn_interfaces oi ON oe.interface_id = oi.id
     LEFT JOIN openvpn_overlay_providers op ON oe.provider_id = op.id
     LEFT JOIN openvpn_interfaces oi_fallback ON op.agent_id::text = oi_fallback.agent_id::text AND oi_fallback.interface_role::text = 'overlay_providers'::text
UNION ALL
 SELECT 'ipsec'::character varying(20) AS exit_vpn_type,
    ie.id::character varying(36) AS exit_id,
    ie.exit_name,
    ie.country_code,
    ie.city,
    concat(ie.server_hostname, ':', ie.server_port) AS endpoint,
    ie.health_status,
    ie.latency_ms,
    COALESCE(ie.interface_id, ii_fallback.id) AS direct_interface_id,
    'ipsec'::character varying(20) AS direct_interface_type,
    COALESCE(ii.interface_name, ii_fallback.interface_name) AS direct_interface_name,
    COALESCE(ii.agent_id, ii_fallback.agent_id) AS direct_agent_id,
    ie.network_namespace,
    false AS dns_only,
    ie.created_at,
    ie.updated_at
   FROM ipsec_overlay_exits ie
     LEFT JOIN ipsec_interfaces ii ON ie.interface_id = ii.id
     LEFT JOIN ipsec_overlay_providers ip ON ie.provider_id = ip.id
     LEFT JOIN ipsec_interfaces ii_fallback ON ip.agent_id::text = ii_fallback.agent_id::text AND ii_fallback.interface_role::text = 'overlay_providers'::text;

ALTER TABLE ipsec_overlay_exits
    DROP COLUMN IF EXISTS geo_updated_at,
    DROP COLUMN IF EXISTS geo_country_code;

ALTER TABLE openvpn_overlay_exits
    DROP COLUMN IF EXISTS geo_updated_at,
    DROP COLUMN IF EXISTS geo_country_code;
