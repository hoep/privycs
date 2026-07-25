-- Inbound port-forwarding / ingress (Phase 1 + 2).
-- Per-agent (Relay) declarative desired-state for exposing a private host's
-- service to the internet via a Privycs agent with a public IP. Cloned from the
-- agent_ip_rules pattern: agent-scoped, declarative, add-only reconcile.
--
-- Relay-side kernel footprint (reserved, collision-free namespaces):
--   iptables nat chain  PRIVYCS-PORTFWD    filter chain PRIVYCS-PORTFWD-FWD
--   mangle chain        PRIVYCS-PORTFWD-MARK   rule comment tag privycs-portfwd:<id>
--   ip rule priority 33000   routing table 60000+id (pf-<id>)   connmark 0x40000000/0x40000000
--
-- Repository: cmd/gateway/agent_port_forwards_repository.go
-- API:        cmd/gateway/agent_port_forwards_api.go
-- Sync:       cmd/gateway/websocket_port_forward_sync.go
CREATE TABLE IF NOT EXISTS agent_port_forwards (
    id              serial PRIMARY KEY,
    agent_id        text        NOT NULL REFERENCES agent_configurations(agent_id) ON DELETE CASCADE,
    protocol        text        NOT NULL,
    listen_port     integer     NOT NULL,
    listen_family   text        NOT NULL DEFAULT 'both',
    source_cidr     text,
    target_kind     text        NOT NULL DEFAULT 'ip',
    target_ref      text,
    dest_ip         inet        NOT NULL,
    dest_ipv6       inet        NULL,
    dest_port       integer     NOT NULL,
    wg_interface    text        NOT NULL,
    preserve_source boolean     NOT NULL DEFAULT false,
    hop_agent_ids   text[],
    enabled         boolean     NOT NULL DEFAULT true,
    description     text,
    created_by      text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT agent_port_forwards_protocol_check      CHECK (protocol IN ('tcp', 'udp')),
    CONSTRAINT agent_port_forwards_listen_port_check   CHECK (listen_port >= 1 AND listen_port <= 65535),
    CONSTRAINT agent_port_forwards_dest_port_check      CHECK (dest_port >= 1 AND dest_port <= 65535),
    CONSTRAINT agent_port_forwards_listen_family_check CHECK (listen_family IN ('v4', 'v6', 'both')),
    -- One forward per (relay, protocol, listen_port): matches the H9 uniqueness
    -- guarantee the API validation enforces up front.
    CONSTRAINT agent_port_forwards_unique_listen UNIQUE (agent_id, protocol, listen_port)
);

-- Sync path filters on (agent_id, enabled) -- mirror the ip_rules partial index.
CREATE INDEX IF NOT EXISTS idx_agent_port_forwards_agent_enabled
    ON agent_port_forwards (agent_id) WHERE (enabled = true);

CREATE INDEX IF NOT EXISTS idx_agent_port_forwards_agent
    ON agent_port_forwards (agent_id);
