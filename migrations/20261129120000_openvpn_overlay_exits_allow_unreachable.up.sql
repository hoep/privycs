-- Allow 'unreachable' as the health status of an OpenVPN overlay exit.
--
-- The gateway maps an agent report for an OpenVPN exit whose namespace or
-- OpenVPN process is down (or whose status is "error") to 'unreachable'
-- (mapOvpnStatusToHealth, value_objects.Unreachable). This table's CHECK did
-- not allow that value, so every such UPDATE failed and the exit kept its last
-- health status -- often 'healthy' -- while it was down. wireguard_peers has
-- allowed 'unreachable' since the historical migration 101.
--
-- The new list is the old one plus 'unreachable'. Nothing else changes and no
-- rows are rewritten.

ALTER TABLE openvpn_overlay_exits
    DROP CONSTRAINT IF EXISTS openvpn_overlay_exits_health_status_check;

ALTER TABLE openvpn_overlay_exits
    ADD CONSTRAINT openvpn_overlay_exits_health_status_check
    CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'unreachable', 'offline', 'unknown', 'inactive'));
