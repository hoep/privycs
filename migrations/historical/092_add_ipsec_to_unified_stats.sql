-- Migration 092: Add IPSec count to unified VPN interface stats
-- This updates the get_unified_vpn_interface_stats function to include ipsec_count

-- Drop and recreate the function with IPSec support
CREATE OR REPLACE FUNCTION get_unified_vpn_interface_stats()
RETURNS TABLE (
    total_interfaces bigint,
    active_interfaces bigint,
    wireguard_count bigint,
    openvpn_count bigint,
    ipsec_count bigint,
    total_connections bigint,
    connected_connections bigint
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        COUNT(*)::bigint AS total_interfaces,
        COUNT(*) FILTER (WHERE status = 'active')::bigint AS active_interfaces,
        COUNT(*) FILTER (WHERE protocol = 'wireguard')::bigint AS wireguard_count,
        COUNT(*) FILTER (WHERE protocol = 'openvpn')::bigint AS openvpn_count,
        COUNT(*) FILTER (WHERE protocol = 'ipsec')::bigint AS ipsec_count,
        COALESCE(SUM(connection_count), 0)::bigint AS total_connections,
        COALESCE(SUM(connected_count), 0)::bigint AS connected_connections
    FROM unified_vpn_interfaces;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_unified_vpn_interface_stats() IS 'Returns aggregate statistics for all VPN interfaces including WireGuard, OpenVPN, and IPSec';
