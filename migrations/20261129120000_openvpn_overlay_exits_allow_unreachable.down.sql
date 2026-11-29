-- Restores the previous health status list (without 'unreachable').
-- Rows that hold 'unreachable' are set to 'offline' first, the closest value
-- the old list allows, so the constraint can be added back.

UPDATE openvpn_overlay_exits
SET health_status = 'offline', updated_at = NOW()
WHERE health_status = 'unreachable';

ALTER TABLE openvpn_overlay_exits
    DROP CONSTRAINT IF EXISTS openvpn_overlay_exits_health_status_check;

ALTER TABLE openvpn_overlay_exits
    ADD CONSTRAINT openvpn_overlay_exits_health_status_check
    CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'offline', 'unknown', 'inactive'));
