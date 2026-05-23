-- 132_inbound_byte_delta_only.sql
--
-- Fix activity-state staleness detection to track INBOUND bytes only.
--
-- Problem (v0.8.1.195 design flaw): the byte-delta triggers added in 131
-- combine rx + tx, so server-emitted keepalives / DPD probes that raise
-- the OUTBOUND counter falsely refresh last_byte_delta_at — keeping
-- phantom connections "active" forever from the UI's perspective.
--
-- Concrete observation (2026-05-09): a stale IPSec SA showed 922 bytes_in
-- and 81381 bytes_out over 78 minutes (last actual inbound traffic 78
-- min ago), yet last_byte_delta_at was only 4 seconds old because the
-- gateway kept sending DPD probes that bumped bytes_out. Result: UI
-- showed Alice-Android-Shielded as "active" via both IPSec AND OpenVPN
-- simultaneously, even though only the OpenVPN tunnel was carrying real
-- user traffic.
--
-- Fix: triggers compare INBOUND counter only. Server-emitted traffic
-- doesn't count. Client must actually send something for the timestamp
-- to refresh — which is exactly what "is the peer still alive" should
-- measure.
--
-- Counter-reset semantics (NEW < OLD on agent restart) remain handled:
-- strict greater-than means a reset doesn't update the timestamp; the
-- next real inbound byte will.

-- ---------------------------------------------------------------------------
-- WireGuard peers
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION wireguard_peers_byte_delta_trigger() RETURNS TRIGGER AS $$
BEGIN
    -- INBOUND bytes only (rx). tx is server→client and doesn't prove the
    -- peer is alive on a quiet link where the server is keepalive-emitting.
    IF COALESCE(NEW.rx_bytes, 0) > COALESCE(OLD.rx_bytes, 0) THEN
        NEW.last_byte_delta_at = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ---------------------------------------------------------------------------
-- OpenVPN clients
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION openvpn_clients_byte_delta_trigger() RETURNS TRIGGER AS $$
BEGIN
    -- bytes_received is the inbound counter (server-side perspective:
    -- bytes received FROM the client). Mirror of WireGuard rx_bytes.
    IF COALESCE(NEW.bytes_received, 0) > COALESCE(OLD.bytes_received, 0) THEN
        NEW.last_byte_delta_at = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ---------------------------------------------------------------------------
-- IPSec connections
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION ipsec_connections_byte_delta_trigger() RETURNS TRIGGER AS $$
BEGIN
    -- bytes_in is the inbound counter (gateway-side perspective).
    -- Excludes server-emitted IKE/DPD/keepalive packets which only
    -- increment bytes_out.
    IF COALESCE(NEW.bytes_in, 0) > COALESCE(OLD.bytes_in, 0) THEN
        NEW.last_byte_delta_at = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
