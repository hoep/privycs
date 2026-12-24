package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// ============================================================================
// NAT TRAVERSAL DATABASE OPERATIONS
// ============================================================================

// GetNATTraversalConfig retrieves the global NAT traversal configuration (singleton row id=1)
func (g *Gateway) GetNATTraversalConfig(ctx context.Context) (*NATTraversalConfig, error) {
	db := g.dbManager.GetDB()
	var cfg NATTraversalConfig

	err := db.QueryRowContext(ctx, `
		SELECT id, stun_enabled, stun_port,
			turn_enabled, turn_relay_port_min, turn_relay_port_max,
			turn_tls_enabled, turn_tls_port,
			COALESCE(turn_external_ip, '') AS turn_external_ip,
			COALESCE(turn_realm, '') AS turn_realm,
			turn_max_allocations,
			turn_credential_ttl_seconds,
			COALESCE(turn_shared_secret, '') AS turn_shared_secret,
			created_at, updated_at
		FROM nat_traversal_config
		WHERE id = 1
	`).Scan(
		&cfg.ID, &cfg.STUNEnabled, &cfg.STUNPort,
		&cfg.TURNEnabled, &cfg.TURNRelayPortMin, &cfg.TURNRelayPortMax,
		&cfg.TURNTLSEnabled, &cfg.TURNTLSPort,
		&cfg.TURNExternalIP, &cfg.TURNRealm,
		&cfg.TURNMaxAllocations,
		&cfg.TURNCredentialTTLSeconds,
		&cfg.TURNSharedSecret,
		&cfg.CreatedAt, &cfg.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		// Return defaults if no row exists
		return &NATTraversalConfig{
			ID: 1,
			NATTraversalSTUNConfig: NATTraversalSTUNConfig{
				STUNEnabled: true,
				STUNPort:    3478,
			},
			NATTraversalTURNConfig: NATTraversalTURNConfig{
				TURNEnabled:              false,
				TURNRelayPortMin:         49152,
				TURNRelayPortMax:         65535,
				TURNTLSPort:              5349,
				TURNMaxAllocations:       500,
				TURNCredentialTTLSeconds: 86400,
				TURNTLSHostname:          turnTLSHostname(ctx, db),
			},
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get NAT traversal config: %w", err)
	}
	cfg.TURNTLSHostname = turnTLSHostname(ctx, db)
	return &cfg, nil
}

// turnTLSHostnameKey holds, in system_config, the hostname TURN-over-TLS
// clients connect to.
const turnTLSHostnameKey = "nat_traversal.turn_tls_hostname"

func turnTLSHostname(ctx context.Context, db *sql.DB) string {
	var v string
	if err := repository.NewSystemConfigKVSQL(db).GetValueRow(ctx, turnTLSHostnameKey).Scan(&v); err != nil {
		return ""
	}
	return v
}

// ensureNATTraversalConfigRow creates the single configuration row (id 1)
// with the column defaults -- the same values GetNATTraversalConfig reports
// when it is missing. No migration seeds it, so on a fresh installation every
// UPDATE ... WHERE id = 1 matched nothing: saving the global NAT traversal
// settings (and the TURN secret) silently did nothing until v0.9.6.1.
func ensureNATTraversalConfigRow(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `INSERT INTO nat_traversal_config (id) VALUES (1) ON CONFLICT (id) DO NOTHING`); err != nil {
		return fmt.Errorf("failed to create NAT traversal config: %w", err)
	}
	return nil
}

// UpdateNATTraversalConfig updates the global NAT traversal configuration
func (g *Gateway) UpdateNATTraversalConfig(ctx context.Context, req *NATTraversalConfigUpdateRequest) (*NATTraversalConfig, error) {
	db := g.dbManager.GetDB()
	if err := ensureNATTraversalConfigRow(ctx, db); err != nil {
		return nil, err
	}

	_, err := db.ExecContext(ctx, `
		UPDATE nat_traversal_config SET
			stun_enabled = COALESCE($1, stun_enabled),
			stun_port = COALESCE($2, stun_port),
			turn_enabled = COALESCE($3, turn_enabled),
			turn_relay_port_min = COALESCE($4, turn_relay_port_min),
			turn_relay_port_max = COALESCE($5, turn_relay_port_max),
			turn_tls_enabled = COALESCE($6, turn_tls_enabled),
			turn_tls_port = COALESCE($7, turn_tls_port),
			turn_external_ip = COALESCE($8, turn_external_ip),
			turn_realm = COALESCE($9, turn_realm),
			turn_max_allocations = COALESCE($10, turn_max_allocations),
			turn_credential_ttl_seconds = COALESCE($11, turn_credential_ttl_seconds),
			updated_at = NOW()
		WHERE id = 1
	`,
		req.STUNEnabled, req.STUNPort,
		req.TURNEnabled, req.TURNRelayPortMin, req.TURNRelayPortMax,
		req.TURNTLSEnabled, req.TURNTLSPort,
		req.TURNExternalIP, req.TURNRealm,
		req.TURNMaxAllocations,
		req.TURNCredentialTTLSeconds,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update NAT traversal config: %w", err)
	}
	if req.TURNTLSHostname != nil {
		if err := repository.NewSystemConfigKVSQL(db).UpsertValue(ctx, turnTLSHostnameKey, *req.TURNTLSHostname); err != nil {
			return nil, fmt.Errorf("failed to store the TURN TLS hostname: %w", err)
		}
	}

	return g.GetNATTraversalConfig(ctx)
}

// SetTURNSharedSecret stores the encrypted shared secret for TURN credential generation
func (g *Gateway) SetTURNSharedSecret(ctx context.Context, encryptedSecret string) error {
	db := g.dbManager.GetDB()
	if err := ensureNATTraversalConfigRow(ctx, db); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `
		UPDATE nat_traversal_config SET turn_shared_secret = $1, updated_at = NOW() WHERE id = 1
	`, encryptedSecret)
	return err
}

// ============================================================================
// PER-AGENT TCP TUNNEL CONFIG
// ============================================================================

// GetNATTraversalAgentConfig retrieves TCP tunnel config for a specific agent
func (g *Gateway) GetNATTraversalAgentConfig(ctx context.Context, agentID string) (*NATTraversalAgentConfig, error) {
	db := g.dbManager.GetDB()
	var cfg NATTraversalAgentConfig

	err := db.QueryRowContext(ctx, `
		SELECT id, agent_id, tcp_tunnel_enabled, tcp_tunnel_port, created_at, updated_at
		FROM nat_traversal_agent_config
		WHERE agent_id = $1
	`, agentID).Scan(
		&cfg.ID, &cfg.AgentID, &cfg.TCPTunnelEnabled, &cfg.TCPTunnelPort,
		&cfg.CreatedAt, &cfg.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return &NATTraversalAgentConfig{
			AgentID:          agentID,
			TCPTunnelEnabled: false,
			TCPTunnelPort:    8443,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get agent TCP tunnel config: %w", err)
	}
	return &cfg, nil
}

// UpsertNATTraversalAgentConfig creates or updates TCP tunnel config for an agent
func (g *Gateway) UpsertNATTraversalAgentConfig(ctx context.Context, agentID string, enabled bool, port int) (*NATTraversalAgentConfig, error) {
	db := g.dbManager.GetDB()

	_, err := db.ExecContext(ctx, `
		INSERT INTO nat_traversal_agent_config (agent_id, tcp_tunnel_enabled, tcp_tunnel_port)
		VALUES ($1, $2, $3)
		ON CONFLICT (agent_id) DO UPDATE SET
			tcp_tunnel_enabled = EXCLUDED.tcp_tunnel_enabled,
			tcp_tunnel_port = EXCLUDED.tcp_tunnel_port,
			updated_at = NOW()
	`, agentID, enabled, port)
	if err != nil {
		return nil, fmt.Errorf("failed to upsert agent TCP tunnel config: %w", err)
	}

	return g.GetNATTraversalAgentConfig(ctx, agentID)
}

// ============================================================================
// MULTI-INTERFACE TCP TUNNELS
// ============================================================================

// GetTCPTunnels returns all TCP tunnel configs for an agent
func (g *Gateway) GetTCPTunnels(ctx context.Context, agentID string) ([]TCPTunnel, error) {
	db := g.dbManager.GetDB()
	// The WireGuard port is the interface's current one: wg_port was stored
	// at create time and went stale when the listen port changed.
	rows, err := db.QueryContext(ctx, `
		SELECT t.id, t.agent_id, t.interface_id, t.interface_name, t.tcp_port,
		       COALESCE(NULLIF(wi.listen_port, 0), t.wg_port), t.enabled, t.created_at, t.updated_at
		FROM tcp_tunnels t
		LEFT JOIN wireguard_interfaces wi ON wi.id = t.interface_id
		WHERE t.agent_id = $1
		ORDER BY t.tcp_port ASC
	`, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query TCP tunnels: %w", err)
	}
	defer rows.Close()

	var tunnels []TCPTunnel
	for rows.Next() {
		var t TCPTunnel
		if err := rows.Scan(&t.ID, &t.AgentID, &t.InterfaceID, &t.InterfaceName, &t.TCPPort, &t.WGPort, &t.Enabled, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan TCP tunnel: %w", err)
		}
		tunnels = append(tunnels, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read TCP tunnels: %w", err)
	}
	return tunnels, nil
}

// peerTCPTunnelPort returns the TCP tunnel port a peer's clients can fall
// back to: the enabled tunnel of the peer's own WireGuard interface (NAT
// Traversal page), else the older per-site tunnel setting. 0 = none.
//
// Before v0.9.6.1 only the per-site setting was read, so a tunnel set up on
// the NAT Traversal page ran on the site but was never announced to clients.
func (g *Gateway) peerTCPTunnelPort(ctx context.Context, agentID, peerID string) int {
	if g.dbManager == nil {
		return 0
	}
	if peerID != "" {
		if db := g.dbManager.GetDB(); db != nil {
			var port int
			err := db.QueryRowContext(ctx, `
				SELECT t.tcp_port
				  FROM tcp_tunnels t
				  JOIN wireguard_peers p ON p.interface_id = t.interface_id
				 WHERE p.id::text = $1 AND t.agent_id = $2 AND t.enabled`, peerID, agentID).Scan(&port)
			if err == nil && port > 0 {
				return port
			}
		}
	}
	if agentCfg, err := g.GetNATTraversalAgentConfig(ctx, agentID); err == nil && agentCfg != nil && agentCfg.TCPTunnelEnabled {
		return agentCfg.TCPTunnelPort
	}
	return 0
}

// CreateTCPTunnel creates a new TCP tunnel for a WireGuard interface
func (g *Gateway) CreateTCPTunnel(ctx context.Context, tunnel *TCPTunnel) error {
	db := g.dbManager.GetDB()
	return db.QueryRowContext(ctx, `
		INSERT INTO tcp_tunnels (agent_id, interface_id, interface_name, tcp_port, wg_port, enabled)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (agent_id, interface_id) DO UPDATE SET
			tcp_port = EXCLUDED.tcp_port,
			wg_port = EXCLUDED.wg_port,
			enabled = EXCLUDED.enabled,
			interface_name = EXCLUDED.interface_name,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`, tunnel.AgentID, tunnel.InterfaceID, tunnel.InterfaceName, tunnel.TCPPort, tunnel.WGPort, tunnel.Enabled,
	).Scan(&tunnel.ID, &tunnel.CreatedAt, &tunnel.UpdatedAt)
}

// UpdateTCPTunnel updates an existing TCP tunnel's enabled state and/or TCP port
func (g *Gateway) UpdateTCPTunnel(ctx context.Context, id int, enabled *bool, tcpPort *int) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, `
		UPDATE tcp_tunnels SET
			enabled = COALESCE($1, enabled),
			tcp_port = COALESCE($2, tcp_port),
			updated_at = NOW()
		WHERE id = $3
	`, enabled, tcpPort, id)
	return err
}

// DeleteTCPTunnel removes a TCP tunnel config
func (g *Gateway) DeleteTCPTunnel(ctx context.Context, id int) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, `DELETE FROM tcp_tunnels WHERE id = $1`, id)
	return err
}

// GetNextAvailableTCPPort finds the next free TCP port for tunnels on an agent
func (g *Gateway) GetNextAvailableTCPPort(ctx context.Context, agentID string) (int, error) {
	db := g.dbManager.GetDB()
	var maxPort *int
	err := db.QueryRowContext(ctx, `
		SELECT MAX(tcp_port) FROM tcp_tunnels WHERE agent_id = $1
	`, agentID).Scan(&maxPort)
	if err != nil || maxPort == nil {
		return 8443, nil
	}
	return *maxPort + 1, nil
}

// ============================================================================
// CREDENTIALS
// ============================================================================

// CreateNATTraversalCredential stores a new TURN credential
func (g *Gateway) CreateNATTraversalCredential(ctx context.Context, cred *NATTraversalCredential) error {
	db := g.dbManager.GetDB()

	return db.QueryRowContext(ctx, `
		INSERT INTO nat_traversal_credentials (username, credential, user_id, agent_id, peer_id, protocol, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`,
		cred.Username, cred.Credential, cred.UserID, cred.AgentID,
		cred.PeerID, cred.Protocol, cred.ExpiresAt,
	).Scan(&cred.ID, &cred.CreatedAt)
}

// CleanExpiredCredentials removes expired TURN credentials
func (g *Gateway) CleanExpiredCredentials(ctx context.Context) (int64, error) {
	db := g.dbManager.GetDB()
	result, err := db.ExecContext(ctx, `
		DELETE FROM nat_traversal_credentials WHERE expires_at < NOW()
	`)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ============================================================================
// SESSIONS
// ============================================================================

// CreateNATTraversalSession records a new relay session
func (g *Gateway) CreateNATTraversalSession(ctx context.Context, session *NATTraversalSession) error {
	db := g.dbManager.GetDB()

	return db.QueryRowContext(ctx, `
		INSERT INTO nat_traversal_sessions
			(credential_id, agent_id, client_ip, client_port, relay_ip, relay_port,
			 peer_ip, peer_port, protocol, nat_type, connection_method)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, started_at
	`,
		session.CredentialID, session.AgentID, session.ClientIP, session.ClientPort,
		session.RelayIP, session.RelayPort, session.PeerIP, session.PeerPort,
		session.Protocol, session.NATType, session.ConnectionMethod,
	).Scan(&session.ID, &session.StartedAt)
}

// EndNATTraversalSession marks a session as ended and updates byte counters
func (g *Gateway) EndNATTraversalSession(ctx context.Context, sessionID int, bytesRx, bytesTx int64) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, `
		UPDATE nat_traversal_sessions
		SET ended_at = NOW(), bytes_relayed_rx = $2, bytes_relayed_tx = $3
		WHERE id = $1
	`, sessionID, bytesRx, bytesTx)
	return err
}

// GetActiveNATTraversalSessions retrieves all active (non-ended) relay sessions
func (g *Gateway) GetActiveNATTraversalSessions(ctx context.Context, agentID string) ([]NATTraversalSession, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT id, credential_id, agent_id, client_ip, client_port,
			COALESCE(relay_ip, '') AS relay_ip, COALESCE(relay_port, 0) AS relay_port,
			COALESCE(peer_ip, '') AS peer_ip, COALESCE(peer_port, 0) AS peer_port,
			COALESCE(protocol, '') AS protocol, COALESCE(nat_type, '') AS nat_type,
			connection_method, bytes_relayed_rx, bytes_relayed_tx,
			started_at, ended_at
		FROM nat_traversal_sessions
		WHERE ended_at IS NULL
	`
	args := []interface{}{}

	if agentID != "" {
		query += " AND agent_id = $1"
		args = append(args, agentID)
	}
	query += " ORDER BY started_at DESC"

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query active sessions: %w", err)
	}
	defer rows.Close()

	var sessions []NATTraversalSession
	for rows.Next() {
		var s NATTraversalSession
		if err := rows.Scan(
			&s.ID, &s.CredentialID, &s.AgentID, &s.ClientIP, &s.ClientPort,
			&s.RelayIP, &s.RelayPort, &s.PeerIP, &s.PeerPort,
			&s.Protocol, &s.NATType, &s.ConnectionMethod,
			&s.BytesRelayedRx, &s.BytesRelayedTx,
			&s.StartedAt, &s.EndedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan session: %w", err)
		}
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query active sessions: %w", err)
	}
	return sessions, nil
}

// ForceEndNATTraversalSession force-closes a relay session
func (g *Gateway) ForceEndNATTraversalSession(ctx context.Context, sessionID int) error {
	db := g.dbManager.GetDB()
	result, err := db.ExecContext(ctx, `
		UPDATE nat_traversal_sessions SET ended_at = NOW() WHERE id = $1 AND ended_at IS NULL
	`, sessionID)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("session %d not found or already ended", sessionID)
	}
	return nil
}

// GetNATTraversalSessionStats returns aggregate stats for active sessions
func (g *Gateway) GetNATTraversalSessionStats(ctx context.Context) (activeCount int, totalBytesRelayed int64, err error) {
	db := g.dbManager.GetDB()
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(bytes_relayed_rx + bytes_relayed_tx), 0)
		FROM nat_traversal_sessions
		WHERE ended_at IS NULL
	`).Scan(&activeCount, &totalBytesRelayed)
	return
}

// ============================================================================
// CLEANUP
// ============================================================================

// CleanOldNATTraversalSessions removes ended sessions older than the given duration
func (g *Gateway) CleanOldNATTraversalSessions(ctx context.Context, olderThan time.Duration) (int64, error) {
	db := g.dbManager.GetDB()
	cutoff := time.Now().Add(-olderThan)
	result, err := db.ExecContext(ctx, `
		DELETE FROM nat_traversal_sessions WHERE ended_at IS NOT NULL AND ended_at < $1
	`, cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
