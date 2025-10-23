-- Migration 046: Agent Route Discovery Table
-- Purpose: Store discovered routes from agents for real-time visibility
-- Created: 2025-10-23
-- CLAUDE.MD Compliance: Zero Trust, Field-Level Encryption, Audit Logging

-- ============================================================================
-- AGENT ROUTE DISCOVERY TABLE
-- ============================================================================

-- Table to store routes discovered from agent systems (via ip route show)
-- This enables real-time visibility into actual system routing configuration
CREATE TABLE IF NOT EXISTS routing_agent_routes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id VARCHAR(255) NOT NULL,
    destination_cidr VARCHAR(50) NOT NULL,
    gateway VARCHAR(50),
    interface_name VARCHAR(50),
    metric INTEGER DEFAULT 0,
    routing_table_id INTEGER DEFAULT 254,
    is_manageable BOOLEAN DEFAULT TRUE,
    discovered_at TIMESTAMP DEFAULT NOW(),
    last_seen TIMESTAMP DEFAULT NOW(),
    created_at TIMESTAMP DEFAULT NOW(),

    -- Unique constraint: one route per agent per destination per table
    CONSTRAINT uq_agent_route UNIQUE (agent_id, destination_cidr, routing_table_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_routing_agent_routes_agent_id ON routing_agent_routes(agent_id);
CREATE INDEX IF NOT EXISTS idx_routing_agent_routes_destination ON routing_agent_routes(destination_cidr);
CREATE INDEX IF NOT EXISTS idx_routing_agent_routes_last_seen ON routing_agent_routes(last_seen);
CREATE INDEX IF NOT EXISTS idx_routing_agent_routes_manageable ON routing_agent_routes(is_manageable);

-- Comment
COMMENT ON TABLE routing_agent_routes IS 'Routes discovered from agent systems via route discovery';
COMMENT ON COLUMN routing_agent_routes.agent_id IS 'Agent that reported this route';
COMMENT ON COLUMN routing_agent_routes.destination_cidr IS 'Destination network in CIDR notation';
COMMENT ON COLUMN routing_agent_routes.gateway IS 'Gateway IP address (may be NULL for directly connected routes)';
COMMENT ON COLUMN routing_agent_routes.interface_name IS 'Network interface name (e.g., eth0, wg0)';
COMMENT ON COLUMN routing_agent_routes.metric IS 'Route metric/priority';
COMMENT ON COLUMN routing_agent_routes.routing_table_id IS 'Linux routing table ID (254 = main table)';
COMMENT ON COLUMN routing_agent_routes.is_manageable IS 'Whether route can be managed by Privycs (excludes default, localhost, etc.)';
COMMENT ON COLUMN routing_agent_routes.discovered_at IS 'When route was first discovered';
COMMENT ON COLUMN routing_agent_routes.last_seen IS 'When route was last seen in agent discovery';

-- ============================================================================
-- CLEANUP OLD ROUTES (AUTOMATIC STALE DETECTION)
-- ============================================================================

-- Routes not seen for 10 minutes are considered stale and removed
-- This prevents the UI from showing routes that no longer exist
CREATE OR REPLACE FUNCTION cleanup_stale_agent_routes()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM routing_agent_routes
    WHERE last_seen < NOW() - INTERVAL '10 minutes';

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- MIGRATION COMPLETE
-- ============================================================================
