-- Fix v_overlay_providers.veth_host_ip / veth_ns_ip.
--
-- The view fabricated these from `10.200.{id % 255}.{1,2}/30` (WG) and
-- `10.201.{id % 255}.{1,2}/30` (OpenVPN). That formula is wrong on two counts:
--   * `% 255` collapses distinct providers into 255 buckets, so two active exits
--     on one agent reconstruct to the SAME veth IP (a "collision" that cannot
--     exist on the live host -- the kernel would reject duplicate veth IPs).
--   * The 4th octet is hardcoded `.1`/`.2`, discarding the real per-exit offset,
--     and the /30 is hardcoded even for agents whose overlay uses /28.
-- The result matched neither the live veths nor each other, and covered ~7% of
-- real veth traffic.
--
-- The authoritative value is the Gateway-allocated subnet already stored per
-- exit -- wireguard_peers.overlay_veth_subnet / openvpn_overlay_exits.veth_subnet
-- -- allocated respecting each agent's overlay_veth_base_subnet + prefix, and it
-- already drives live routing (100% of veth traffic falls inside it). host IP is
-- network+1, namespace IP is network+2, at the subnet's own prefix -- identical
-- to the agent's parseSubnetToVethIPs. Where no subnet is allocated the column is
-- '' (no veth) rather than a fabricated address, so shield-link creation refuses
-- instead of configuring a wrong gateway.

CREATE OR REPLACE VIEW v_overlay_providers AS
 SELECT 'wireguard'::character varying(20) AS provider_type,
    p.id AS provider_id,
    p.peer_name AS provider_name,
    p.network_namespace AS namespace,
    concat('v0-', p.id) AS veth_host,
    concat('v1-', p.id) AS veth_ns,
    COALESCE(host(network(p.overlay_veth_subnet) + 1) || '/' || masklen(p.overlay_veth_subnet), '') AS veth_host_ip,
    COALESCE(host(network(p.overlay_veth_subnet) + 2) || '/' || masklen(p.overlay_veth_subnet), '') AS veth_ns_ip,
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
    COALESCE(host(network(e.veth_subnet) + 1) || '/' || masklen(e.veth_subnet), '') AS veth_host_ip,
    COALESCE(host(network(e.veth_subnet) + 2) || '/' || masklen(e.veth_subnet), '') AS veth_ns_ip,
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
