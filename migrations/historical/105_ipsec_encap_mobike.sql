-- ============================================================================
-- ADD ENCAP AND MOBIKE COLUMNS TO IPSEC_INTERFACES
-- ============================================================================
-- Version: 1.0.0
-- Date: 2026-02-18
-- Description: Adds encap (forced UDP encapsulation / NAT-T keepalive) and
--              mobike (IKEv2 Mobility and Multihoming, RFC 4555) columns.
--              Both are critical for mobile client stability:
--              - encap=true forces port 4500 UDP encapsulation with ~20s
--                keepalive packets, preventing carrier-grade NAT timeouts
--              - mobike=true allows SA to survive IP address changes
--                (WiFi/cellular handoffs) without renegotiation
-- ============================================================================

-- Add encap column (default false for backward compatibility, but should be
-- set to true for roadwarrior/overlay_clients interfaces)
ALTER TABLE ipsec_interfaces
    ADD COLUMN IF NOT EXISTS encap BOOLEAN DEFAULT false;

-- Add mobike column (default true - strongSwan default, recommended for IKEv2)
ALTER TABLE ipsec_interfaces
    ADD COLUMN IF NOT EXISTS mobike BOOLEAN DEFAULT true;

COMMENT ON COLUMN ipsec_interfaces.encap IS 'Force UDP encapsulation (NAT-T on port 4500) even without NAT detection. Sends keepalive packets every ~20s.';
COMMENT ON COLUMN ipsec_interfaces.mobike IS 'Enable MOBIKE (RFC 4555) for IKEv2 connections. Allows SA to survive IP address changes.';
