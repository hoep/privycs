-- Revert v_overlay_providers to the prior (incorrect) veth-IP formula.
-- Restores the exact definition that existed before the up migration, so this
-- down is a faithful rollback -- it does NOT re-fix anything.

CREATE OR REPLACE VIEW v_overlay_providers AS
 SELECT 'wireguard'::character varying(20) AS provider_type,
    p.id AS provider_id,
    p.peer_name AS provider_name,
    p.network_namespace AS namespace,
    concat('v0-', p.id) AS veth_host,
    concat('v1-', p.id) AS veth_ns,
    concat('10.200.', p.id % 255, '.1/30') AS veth_host_ip,
    concat('10.200.', p.id % 255, '.2/30') AS veth_ns_ip,
    'wg0'::character varying(20) AS tunnel_device,
    i.agent_id,
    i.interface_name,
    COALESCE(p.provider_country_code, p.country_code) AS country_code,
    p.provider_city AS city,
    p.latency_ms,
    p.health_status,
        CASE
            WHEN p.is_connected THEN true
            ELSE false
        END AS is_active,
    p.last_handshake AS last_connected_at
   FROM wireguard_peers p
     JOIN wireguard_interfaces i ON p.interface_id = i.id
  WHERE i.interface_role::text = 'overlay_providers'::text AND p.network_namespace IS NOT NULL
UNION ALL
 SELECT 'openvpn'::character varying(20) AS provider_type,
    e.id AS provider_id,
    e.exit_name AS provider_name,
    COALESCE(e.network_namespace, concat('ns-ovpn-', e.exit_name)::character varying) AS namespace,
    COALESCE(e.veth_host, concat('v0-ovpn-', e.id)::character varying) AS veth_host,
    COALESCE(e.veth_namespace, concat('v1-ovpn-', e.id)::character varying) AS veth_ns,
    COALESCE(concat(split_part(e.veth_subnet::text, '/'::text, 1)), concat('10.201.', e.id % 255, '.1/30')) AS veth_host_ip,
    concat('10.201.', e.id % 255, '.2/30') AS veth_ns_ip,
    'tun0'::character varying(20) AS tunnel_device,
    pr.agent_id,
    concat('ovpn-', pr.name) AS interface_name,
    e.country_code,
    e.city,
    e.latency_ms,
    e.health_status,
    e.is_active,
    e.last_connected_at
   FROM openvpn_overlay_exits e
     JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
  WHERE e.is_active = true OR e.network_namespace IS NOT NULL;
