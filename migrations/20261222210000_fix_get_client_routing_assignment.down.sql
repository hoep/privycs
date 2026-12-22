-- Restores the definition from 20261222200000 (which fails for WireGuard
-- exits: wireguard_peers has no veth_host / veth_namespace columns).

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
