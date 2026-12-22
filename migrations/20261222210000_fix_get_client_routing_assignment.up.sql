-- get_client_routing_assignment() failed on every call with
-- "column wp.veth_host does not exist": wireguard_peers has no veth columns.
-- The agent names a WireGuard exit's veth pair after the peer id
-- (v0-<id> on the host, v1-<id> in the namespace), so the function now
-- returns those names. OpenVPN exits keep their stored names.
-- exit_protocol is a CASE expression (text) in unified_client_routing_rules
-- and is cast to the declared varchar ("structure of query does not match
-- function result type" was the next error behind the missing columns).

CREATE OR REPLACE FUNCTION public.get_client_routing_assignment(p_client_id integer, p_client_protocol character varying)
 RETURNS TABLE(exit_protocol character varying, exit_id integer, exit_name character varying, routing_policy character varying, namespace character varying, veth_host character varying, veth_ns character varying)
 LANGUAGE plpgsql
AS $function$
BEGIN
    RETURN QUERY
    SELECT
        r.exit_protocol::VARCHAR,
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
            WHEN r.exit_protocol = 'wireguard' THEN ('v0-' || wp.id)::VARCHAR(20)
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_host
            ELSE NULL::VARCHAR(20)
        END AS veth_host,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN ('v1-' || wp.id)::VARCHAR(20)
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
