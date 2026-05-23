-- Migration 101: Fix health_status CHECK constraints
-- Problem: DirectHealthChecker sets health_status='offline' but some tables
-- don't allow 'offline' in their CHECK constraint, causing silent UPDATE failures.
-- This results in health_status staying 'unknown' and repeated transitions.

-- Fix wireguard_peers: add 'offline', 'unhealthy', 'inactive' to match other tables
ALTER TABLE wireguard_peers DROP CONSTRAINT IF EXISTS wireguard_peers_health_status_check;
ALTER TABLE wireguard_peers ADD CONSTRAINT wireguard_peers_health_status_check
    CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'unreachable', 'offline', 'unknown', 'inactive'));

-- Fix openvpn_overlay_exits: add 'offline' to allowed values
ALTER TABLE openvpn_overlay_exits DROP CONSTRAINT IF EXISTS openvpn_overlay_exits_health_status_check;
ALTER TABLE openvpn_overlay_exits ADD CONSTRAINT openvpn_overlay_exits_health_status_check
    CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'offline', 'unknown', 'inactive'));

-- Ensure ipsec_overlay_exits also has 'inactive' for consistency
ALTER TABLE ipsec_overlay_exits DROP CONSTRAINT IF EXISTS ipsec_overlay_exits_health_status_check;
ALTER TABLE ipsec_overlay_exits ADD CONSTRAINT ipsec_overlay_exits_health_status_check
    CHECK (health_status IN ('healthy', 'degraded', 'unhealthy', 'offline', 'unknown', 'inactive'));

-- Update any stuck 'unknown' exits that should be 'offline' (namespace exists but ping fails)
-- This clears the backlog of incorrectly-stuck statuses
UPDATE openvpn_overlay_exits
SET health_status = 'offline', updated_at = NOW()
WHERE health_status = 'unknown'
  AND network_namespace IS NOT NULL
  AND network_namespace != ''
  AND is_active = true;

UPDATE wireguard_peers
SET health_status = 'offline', updated_at = NOW()
WHERE health_status = 'unknown'
  AND network_namespace IS NOT NULL
  AND network_namespace != ''
  AND is_connected = false;
