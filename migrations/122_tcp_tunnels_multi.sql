-- ============================================================================
-- Migration 122: Multi-interface TCP tunnel support
-- ============================================================================
-- Replaces the single nat_traversal_agent_config row per agent with a
-- per-interface tcp_tunnels table. Each WireGuard interface can have its
-- own TCP tunnel server with a unique TCP port.
-- ============================================================================

CREATE TABLE IF NOT EXISTS tcp_tunnels (
    id              SERIAL PRIMARY KEY,
    agent_id        VARCHAR(255) NOT NULL,
    interface_id    INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    interface_name  VARCHAR(100) NOT NULL DEFAULT '',
    tcp_port        INTEGER NOT NULL DEFAULT 8443,
    wg_port         INTEGER NOT NULL DEFAULT 51820,
    enabled         BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(agent_id, interface_id),
    UNIQUE(agent_id, tcp_port)
);

CREATE INDEX IF NOT EXISTS idx_tcp_tunnels_agent ON tcp_tunnels(agent_id);

-- Migrate existing single-tunnel config to new table (if any enabled)
INSERT INTO tcp_tunnels (agent_id, interface_id, interface_name, tcp_port, wg_port, enabled)
SELECT
    nac.agent_id,
    wi.id,
    wi.interface_name,
    nac.tcp_tunnel_port,
    COALESCE(wi.listen_port, 51820),
    nac.tcp_tunnel_enabled
FROM nat_traversal_agent_config nac
JOIN wireguard_interfaces wi ON wi.agent_id = nac.agent_id
WHERE nac.tcp_tunnel_enabled = true
AND wi.id = (
    SELECT id FROM wireguard_interfaces
    WHERE agent_id = nac.agent_id
    ORDER BY id ASC
    LIMIT 1
)
ON CONFLICT DO NOTHING;
