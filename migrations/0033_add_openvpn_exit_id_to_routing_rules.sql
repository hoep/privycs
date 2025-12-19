-- Migration: Add OpenVPN exit support to peer_routing_rules
-- Version: 0.7.4
-- Description: Enable unified cross-protocol routing by adding openvpn_exit_id column
--
-- This migration extends the peer_routing_rules table to support both
-- WireGuard (routing_provider_peer_id) and OpenVPN (openvpn_exit_id) exits.
-- Only one should be set at a time for manual routing policy.

-- Add openvpn_exit_id column for OpenVPN overlay exits
ALTER TABLE peer_routing_rules
    ADD COLUMN IF NOT EXISTS openvpn_exit_id INTEGER REFERENCES openvpn_overlay_exits(id) ON DELETE SET NULL;

-- Add protocol_preference column for unified routing
ALTER TABLE peer_routing_rules
    ADD COLUMN IF NOT EXISTS protocol_preference VARCHAR(20) DEFAULT 'any'
    CHECK (protocol_preference IN ('wireguard', 'openvpn', 'any'));

-- Add index for openvpn exit lookups
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_openvpn_exit
    ON peer_routing_rules(openvpn_exit_id)
    WHERE openvpn_exit_id IS NOT NULL;

-- Add check constraint to ensure only one exit type is set for manual policy
-- (PostgreSQL doesn't support CHECK constraints on existing tables easily, so we use a function)
CREATE OR REPLACE FUNCTION check_routing_exit_exclusivity()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.routing_policy = 'manual' AND NEW.routing_provider_peer_id IS NOT NULL AND NEW.openvpn_exit_id IS NOT NULL THEN
        RAISE EXCEPTION 'For manual routing policy, only one of routing_provider_peer_id or openvpn_exit_id should be set';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for exit exclusivity check (drop first if exists)
DROP TRIGGER IF EXISTS trg_check_routing_exit_exclusivity ON peer_routing_rules;
CREATE TRIGGER trg_check_routing_exit_exclusivity
    BEFORE INSERT OR UPDATE ON peer_routing_rules
    FOR EACH ROW
    EXECUTE FUNCTION check_routing_exit_exclusivity();

-- Add comment for documentation
COMMENT ON COLUMN peer_routing_rules.openvpn_exit_id IS 'Reference to OpenVPN overlay exit for manual routing (v0.7.4)';
COMMENT ON COLUMN peer_routing_rules.protocol_preference IS 'Preferred protocol for automatic exit selection: wireguard, openvpn, or any (v0.7.4)';
