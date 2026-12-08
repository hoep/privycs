package repository

import (
	"context"
	"database/sql"
)

// PeerHealthSQL is the production *sql.DB-backed PeerHealthRepository.
type PeerHealthSQL struct {
	db *sql.DB
}

// NewPeerHealthSQL returns a PeerHealthSQL bound to the given *sql.DB.
func NewPeerHealthSQL(db *sql.DB) *PeerHealthSQL {
	return &PeerHealthSQL{db: db}
}

// GetWGPeerCatalogStatus returns wireguard_peers.catalog_status of an
// overlay-provider peer matched by name on one agent.
func (r *PeerHealthSQL) GetWGPeerCatalogStatus(ctx context.Context, agentID, peerName string) (string, error) {
	var status string
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(catalog_status, '')
		FROM wireguard_peers
		WHERE peer_name = $1
		  AND interface_id IN (
		      SELECT id FROM wireguard_interfaces
		      WHERE agent_id = $2 AND interface_role = 'overlay_providers'
		  )
	`, peerName, agentID).Scan(&status)
	return status, err
}

// GetWGPeerHealthByName migrated from
// cmd/gateway/websocket_peer_health_handler.go's
// queryCurrentHealthStatus WG primary. SQL preserved verbatim
// including the overlay_providers interface subquery.
func (r *PeerHealthSQL) GetWGPeerHealthByName(ctx context.Context, peerName, agentID string) (string, error) {
	var status string
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(health_status, 'unknown')
		FROM wireguard_peers
		WHERE peer_name = $1
		  AND interface_id IN (
		      SELECT id FROM wireguard_interfaces
		      WHERE agent_id = $2 AND interface_role = 'overlay_providers'
		  )
	`, peerName, agentID).Scan(&status)
	return status, err
}

// GetWGPeerHealthByID migrated from
// cmd/gateway/websocket_peer_health_handler.go's
// queryCurrentHealthStatus WG fallback. SQL preserved verbatim.
func (r *PeerHealthSQL) GetWGPeerHealthByID(ctx context.Context, peerID int) (string, error) {
	var status string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(health_status, 'unknown') FROM wireguard_peers WHERE id = $1`,
		peerID).Scan(&status)
	return status, err
}

// GetOpenVPNExitHealthByName migrated from
// cmd/gateway/websocket_peer_health_handler.go's
// queryCurrentHealthStatus openvpn branch. SQL preserved verbatim.
func (r *PeerHealthSQL) GetOpenVPNExitHealthByName(ctx context.Context, exitName string) (string, error) {
	var status string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(health_status, 'unknown') FROM openvpn_overlay_exits WHERE exit_name = $1`,
		exitName).Scan(&status)
	return status, err
}

// GetIPSecExitHealthByName migrated from
// cmd/gateway/websocket_peer_health_handler.go's
// queryCurrentHealthStatus ipsec branch. SQL preserved verbatim.
func (r *PeerHealthSQL) GetIPSecExitHealthByName(ctx context.Context, exitName string) (string, error) {
	var status string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(health_status, 'unknown') FROM ipsec_overlay_exits WHERE exit_name = $1`,
		exitName).Scan(&status)
	return status, err
}

// UpdateWGPeerHealthByName migrated from
// cmd/gateway/websocket_peer_health_handler.go's
// updateWireGuardPeerHealth primary. The health-check timestamp is recorded in
// last_health_check; it must NOT be written to last_handshake, which is the
// WireGuard cryptographic-handshake time owned by the metrics/config-sync paths.
// Faking it here masked genuinely stale tunnels as fresh (D7).
func (r *PeerHealthSQL) UpdateWGPeerHealthByName(ctx context.Context, agentID, peerName, healthStatus string, isConnected bool, latencyMs float64) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET health_status = $1,
		    is_connected = $2,
		    latency_ms = $3::double precision,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE peer_name = $4
		  AND interface_id IN (
		      SELECT id FROM wireguard_interfaces
		      WHERE agent_id = $5 AND interface_role = 'overlay_providers'
		  )
	`, healthStatus, isConnected, latencyMs, peerName, agentID)
}

// UpdateWGPeerHealthByID migrated from
// cmd/gateway/websocket_peer_health_handler.go's
// updateWireGuardPeerHealth by-id fallback. As in UpdateWGPeerHealthByName, the
// health-check time goes to last_health_check only -- never to last_handshake
// (the WG handshake time), which faking masked stale tunnels as fresh (D7).
// It is scoped to overlay_providers peers like its by-name sibling: this is the
// fallback used when the name lookup misses, and an agent carrying a stale peer
// ID could otherwise overwrite is_connected/health_status on an unrelated regular
// client peer -- a row owned by PeerStatusManager, not by the health path.
func (r *PeerHealthSQL) UpdateWGPeerHealthByID(ctx context.Context, peerID int, healthStatus string, isConnected bool, latencyMs float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET health_status = $1,
		    is_connected = $2,
		    latency_ms = $3::double precision,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE id = $4
		  AND interface_id IN (
		      SELECT id FROM wireguard_interfaces WHERE interface_role = 'overlay_providers'
		  )
	`, healthStatus, isConnected, latencyMs, peerID)
	return err
}

// UpdateOpenVPNExitHealth migrated from
// cmd/gateway/websocket_peer_health_handler.go's
// updateOpenVPNExitHealth. SQL preserved verbatim.
func (r *PeerHealthSQL) UpdateOpenVPNExitHealth(ctx context.Context, exitName, healthStatus string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_overlay_exits
		SET health_status = $1,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE exit_name = $2
	`, healthStatus, exitName)
	return err
}

// UpdateIPSecExitHealth migrated from
// cmd/gateway/websocket_peer_health_handler.go's updateIPSecExitHealth.
// SQL preserved verbatim.
func (r *PeerHealthSQL) UpdateIPSecExitHealth(ctx context.Context, exitName, healthStatus string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_overlay_exits
		SET health_status = $1,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE exit_name = $2
	`, healthStatus, exitName)
	return err
}

// GetWGProviderPeerKey returns id, interface_id and the encrypted local private
// key of a WireGuard overlay-provider peer, matched by peer_name on one agent's
// overlay_providers interfaces. Used by the exit key drift check to derive the
// public key the agent is expected to run. The key follows the same rule as
// GetPeerForNamespaceActivationRow (peer key, else the provider interface key),
// so the check expects exactly what activation deploys. No key at all is
// returned as "", never as an error.
func (r *PeerHealthSQL) GetWGProviderPeerKey(ctx context.Context, agentID, peerName string) (peerID, interfaceID int, encPrivateKey string, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT p.id, p.interface_id,
		       COALESCE(NULLIF(p.private_key_encrypted, ''), i.private_key_encrypted, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.peer_name = $1
		  AND i.agent_id = $2
		  AND i.interface_role = 'overlay_providers'
		ORDER BY p.id
		LIMIT 1
	`, peerName, agentID).Scan(&peerID, &interfaceID, &encPrivateKey)
	return peerID, interfaceID, encPrivateKey, err
}
