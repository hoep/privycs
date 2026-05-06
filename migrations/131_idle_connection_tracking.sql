-- 131_idle_connection_tracking.sql
--
-- Per-connection "last byte delta" tracking for nuanced activity state.
--
-- Problem: is_connected is boolean — once true, the UI shows the connection
-- as "active" regardless of actual data flow. Phantom connections (background
-- VPN apps still sending keepalives but routing no user-traffic, agent-side
-- status-sync glitches that mark a long-gone client as still-connected) all
-- look identical to a healthy client doing real work. Operator can't tell
-- the difference without diving into byte counters or tcpdump.
--
-- Fix: add last_byte_delta_at timestamp updated by a BEFORE UPDATE trigger
-- whenever the byte counters actually grow. Frontend renders four states
-- (active / idle / stale / disconnected) computed from the timestamp age.
-- Triggers fire only when bytes increase, so flat counters → timestamp
-- doesn't move → state ages out, even if the per-protocol status-sync
-- handler keeps writing identical values.

-- ---------------------------------------------------------------------------
-- WireGuard peers
-- ---------------------------------------------------------------------------
ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS last_byte_delta_at timestamptz;

-- Initialize: assume currently-connected peers have just been active so they
-- don't immediately fall into 'stale' on first frontend load after migration.
UPDATE wireguard_peers SET last_byte_delta_at = NOW() WHERE is_connected = true;

CREATE OR REPLACE FUNCTION wireguard_peers_byte_delta_trigger() RETURNS TRIGGER AS $$
BEGIN
    -- Update timestamp only when total bytes have actually grown.
    -- Strict greater-than: equal counters mean no new traffic, even if
    -- the status sync ran. Handles agent reconnects / restarts where
    -- counters reset to zero (NEW < OLD) — we don't update the
    -- timestamp in that case either, the next real growth will.
    IF (COALESCE(NEW.rx_bytes, 0) + COALESCE(NEW.tx_bytes, 0)) >
       (COALESCE(OLD.rx_bytes, 0) + COALESCE(OLD.tx_bytes, 0)) THEN
        NEW.last_byte_delta_at = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS wireguard_peers_byte_delta ON wireguard_peers;
CREATE TRIGGER wireguard_peers_byte_delta
    BEFORE UPDATE ON wireguard_peers
    FOR EACH ROW EXECUTE FUNCTION wireguard_peers_byte_delta_trigger();

-- ---------------------------------------------------------------------------
-- OpenVPN clients
-- ---------------------------------------------------------------------------
ALTER TABLE openvpn_clients
    ADD COLUMN IF NOT EXISTS last_byte_delta_at timestamptz;

UPDATE openvpn_clients SET last_byte_delta_at = NOW() WHERE is_connected = true;

CREATE OR REPLACE FUNCTION openvpn_clients_byte_delta_trigger() RETURNS TRIGGER AS $$
BEGIN
    IF (COALESCE(NEW.bytes_received, 0) + COALESCE(NEW.bytes_sent, 0)) >
       (COALESCE(OLD.bytes_received, 0) + COALESCE(OLD.bytes_sent, 0)) THEN
        NEW.last_byte_delta_at = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS openvpn_clients_byte_delta ON openvpn_clients;
CREATE TRIGGER openvpn_clients_byte_delta
    BEFORE UPDATE ON openvpn_clients
    FOR EACH ROW EXECUTE FUNCTION openvpn_clients_byte_delta_trigger();

-- ---------------------------------------------------------------------------
-- IPSec connections
-- ---------------------------------------------------------------------------
ALTER TABLE ipsec_connections
    ADD COLUMN IF NOT EXISTS last_byte_delta_at timestamptz;

UPDATE ipsec_connections SET last_byte_delta_at = NOW() WHERE is_connected = true;

CREATE OR REPLACE FUNCTION ipsec_connections_byte_delta_trigger() RETURNS TRIGGER AS $$
BEGIN
    IF (COALESCE(NEW.bytes_in, 0) + COALESCE(NEW.bytes_out, 0)) >
       (COALESCE(OLD.bytes_in, 0) + COALESCE(OLD.bytes_out, 0)) THEN
        NEW.last_byte_delta_at = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS ipsec_connections_byte_delta ON ipsec_connections;
CREATE TRIGGER ipsec_connections_byte_delta
    BEFORE UPDATE ON ipsec_connections
    FOR EACH ROW EXECUTE FUNCTION ipsec_connections_byte_delta_trigger();
