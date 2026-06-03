package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// VPNPeersRepository handles VPN peer configuration with user assignment
type VPNPeersRepository struct {
	db *sql.DB
}

// NewVPNPeersRepository creates a new VPN peers repository
func NewVPNPeersRepository(db *sql.DB) *VPNPeersRepository {
	return &VPNPeersRepository{
		db: db,
	}
}

// VPNPeer represents a VPN peer configuration assigned to a user
type VPNPeer struct {
	ID                  string     `json:"id"`
	PeerName            string     `json:"peer_name"`
	UserID              *string    `json:"user_id,omitempty"`
	InterfaceID         int        `json:"interface_id"`
	PeerType            string     `json:"peer_type"`
	PublicKey           *string    `json:"public_key,omitempty"`
	PresharedKey        *string    `json:"preshared_key,omitempty"`
	VPNIP               string     `json:"vpn_ip"`
	AllowedIPs          []string   `json:"allowed_ips,omitempty"`
	Endpoint            *string    `json:"endpoint,omitempty"`
	PersistentKeepalive int        `json:"persistent_keepalive"`
	IsActive            bool       `json:"is_active"`
	LastHandshake       *time.Time `json:"last_handshake,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	CreatedBy           *string    `json:"created_by,omitempty"`
	Metadata            []byte     `json:"metadata,omitempty"`

	// Joined fields
	UserEmail     string `json:"user_email,omitempty"`
	InterfaceName string `json:"interface_name,omitempty"`
}

// CreateVPNPeerRequest represents a request to create a VPN peer
type CreateVPNPeerRequest struct {
	PeerName            string
	UserID              *string
	InterfaceID         int
	PeerType            string
	PublicKey           *string
	PresharedKey        *string
	VPNIP               string
	AllowedIPs          []string
	Endpoint            *string
	PersistentKeepalive int
	CreatedBy           *string
}

// CreateVPNPeer creates a new VPN peer configuration
func (r *VPNPeersRepository) CreateVPNPeer(ctx context.Context, req *CreateVPNPeerRequest) (*VPNPeer, error) {
	// Validate peer type
	validPeerTypes := []string{"wireguard", "openvpn"}
	if req.PeerType == "" {
		req.PeerType = "wireguard"
	}
	if !repository.Contains(validPeerTypes, req.PeerType) {
		return nil, fmt.Errorf("invalid peer_type: %s (must be wireguard or openvpn)", req.PeerType)
	}

	// Default keepalive if not provided
	if req.PersistentKeepalive == 0 {
		req.PersistentKeepalive = 25
	}

	query := `
		INSERT INTO vpn_peers (
			peer_name, user_id, interface_id, peer_type, public_key, preshared_key,
			vpn_ip, allowed_ips, endpoint, persistent_keepalive,
			is_active, created_at, updated_at, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, TRUE, NOW(), NOW(), $11
		)
		RETURNING id, peer_name, user_id, interface_id, peer_type, public_key, preshared_key,
			vpn_ip, allowed_ips, endpoint, persistent_keepalive, is_active, last_handshake,
			created_at, updated_at, created_by
	`

	var peer VPNPeer
	var allowedIPs pq.StringArray

	err := r.db.QueryRowContext(
		ctx, query,
		req.PeerName, req.UserID, req.InterfaceID, req.PeerType,
		req.PublicKey, req.PresharedKey, req.VPNIP, pq.Array(req.AllowedIPs),
		req.Endpoint, req.PersistentKeepalive, req.CreatedBy,
	).Scan(
		&peer.ID, &peer.PeerName, &peer.UserID, &peer.InterfaceID, &peer.PeerType,
		&peer.PublicKey, &peer.PresharedKey, &peer.VPNIP, &allowedIPs,
		&peer.Endpoint, &peer.PersistentKeepalive, &peer.IsActive, &peer.LastHandshake,
		&peer.CreatedAt, &peer.UpdatedAt, &peer.CreatedBy,
	)

	if err != nil {
		// Check for unique constraint violations
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				if pqErr.Constraint == "unique_interface_public_key" {
					return nil, fmt.Errorf("public key already exists for this interface")
				}
				if pqErr.Constraint == "unique_interface_vpn_ip" {
					return nil, fmt.Errorf("VPN IP %s already allocated on this interface", req.VPNIP)
				}
			}
		}
		return nil, fmt.Errorf("failed to create VPN peer: %w", err)
	}

	peer.AllowedIPs = []string(allowedIPs)

	return &peer, nil
}

// GetVPNPeer retrieves a VPN peer by ID
func (r *VPNPeersRepository) GetVPNPeer(ctx context.Context, peerID string) (*VPNPeer, error) {
	query := `
		SELECT
			vp.id, vp.peer_name, vp.user_id, vp.interface_id, vp.peer_type,
			vp.public_key, vp.preshared_key, vp.vpn_ip, vp.allowed_ips,
			vp.endpoint, vp.persistent_keepalive, vp.is_active, vp.last_handshake,
			vp.created_at, vp.updated_at, vp.created_by,
			u.email AS user_email,
			wi.interface_name
		FROM vpn_peers vp
		LEFT JOIN users u ON vp.user_id = u.id
		LEFT JOIN wireguard_interfaces wi ON vp.interface_id = wi.id
		WHERE vp.id = $1
	`

	var peer VPNPeer
	var allowedIPs pq.StringArray

	err := r.db.QueryRowContext(ctx, query, peerID).Scan(
		&peer.ID, &peer.PeerName, &peer.UserID, &peer.InterfaceID, &peer.PeerType,
		&peer.PublicKey, &peer.PresharedKey, &peer.VPNIP, &allowedIPs,
		&peer.Endpoint, &peer.PersistentKeepalive, &peer.IsActive, &peer.LastHandshake,
		&peer.CreatedAt, &peer.UpdatedAt, &peer.CreatedBy,
		&peer.UserEmail, &peer.InterfaceName,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("VPN peer not found: %s", peerID)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get VPN peer: %w", err)
	}

	peer.AllowedIPs = []string(allowedIPs)

	return &peer, nil
}

// ListUserPeers lists all VPN peers assigned to a specific user
func (r *VPNPeersRepository) ListUserPeers(ctx context.Context, userID string) ([]VPNPeer, error) {
	query := `
		SELECT
			vp.id, vp.peer_name, vp.user_id, vp.interface_id, vp.peer_type,
			vp.public_key, vp.preshared_key, vp.vpn_ip, vp.allowed_ips,
			vp.endpoint, vp.persistent_keepalive, vp.is_active, vp.last_handshake,
			vp.created_at, vp.updated_at,
			u.email AS user_email,
			wi.interface_name
		FROM vpn_peers vp
		LEFT JOIN users u ON vp.user_id = u.id
		LEFT JOIN wireguard_interfaces wi ON vp.interface_id = wi.id
		WHERE vp.user_id = $1
		ORDER BY vp.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list user peers: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var peers []VPNPeer
	for rows.Next() {
		var peer VPNPeer
		var allowedIPs pq.StringArray

		err := rows.Scan(
			&peer.ID, &peer.PeerName, &peer.UserID, &peer.InterfaceID, &peer.PeerType,
			&peer.PublicKey, &peer.PresharedKey, &peer.VPNIP, &allowedIPs,
			&peer.Endpoint, &peer.PersistentKeepalive, &peer.IsActive, &peer.LastHandshake,
			&peer.CreatedAt, &peer.UpdatedAt,
			&peer.UserEmail, &peer.InterfaceName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan VPN peer: %w", err)
		}

		peer.AllowedIPs = []string(allowedIPs)
		peers = append(peers, peer)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating peers: %w", err)
	}

	return peers, nil
}

// ListInterfacePeers lists all VPN peers on a specific interface
func (r *VPNPeersRepository) ListInterfacePeers(ctx context.Context, interfaceID int) ([]VPNPeer, error) {
	query := `
		SELECT
			vp.id, vp.peer_name, vp.user_id, vp.interface_id, vp.peer_type,
			vp.public_key, vp.preshared_key, vp.vpn_ip, vp.allowed_ips,
			vp.endpoint, vp.persistent_keepalive, vp.is_active, vp.last_handshake,
			vp.created_at, vp.updated_at,
			u.email AS user_email,
			wi.interface_name
		FROM vpn_peers vp
		LEFT JOIN users u ON vp.user_id = u.id
		LEFT JOIN wireguard_interfaces wi ON vp.interface_id = wi.id
		WHERE vp.interface_id = $1 AND vp.is_active = TRUE
		ORDER BY vp.vpn_ip
	`

	rows, err := r.db.QueryContext(ctx, query, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list interface peers: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var peers []VPNPeer
	for rows.Next() {
		var peer VPNPeer
		var allowedIPs pq.StringArray

		err := rows.Scan(
			&peer.ID, &peer.PeerName, &peer.UserID, &peer.InterfaceID, &peer.PeerType,
			&peer.PublicKey, &peer.PresharedKey, &peer.VPNIP, &allowedIPs,
			&peer.Endpoint, &peer.PersistentKeepalive, &peer.IsActive, &peer.LastHandshake,
			&peer.CreatedAt, &peer.UpdatedAt,
			&peer.UserEmail, &peer.InterfaceName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan VPN peer: %w", err)
		}

		peer.AllowedIPs = []string(allowedIPs)
		peers = append(peers, peer)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating peers: %w", err)
	}

	return peers, nil
}

// UpdateVPNPeer updates a VPN peer configuration
func (r *VPNPeersRepository) UpdateVPNPeer(ctx context.Context, peerID string, req *CreateVPNPeerRequest) (*VPNPeer, error) {
	query := `
		UPDATE vpn_peers SET
			peer_name = $1,
			user_id = $2,
			public_key = $3,
			preshared_key = $4,
			vpn_ip = $5,
			allowed_ips = $6,
			endpoint = $7,
			persistent_keepalive = $8,
			updated_at = NOW()
		WHERE id = $9
		RETURNING id, peer_name, user_id, interface_id, peer_type, public_key, preshared_key,
			vpn_ip, allowed_ips, endpoint, persistent_keepalive, is_active, last_handshake,
			created_at, updated_at, created_by
	`

	var peer VPNPeer
	var allowedIPs pq.StringArray

	err := r.db.QueryRowContext(
		ctx, query,
		req.PeerName, req.UserID, req.PublicKey, req.PresharedKey,
		req.VPNIP, pq.Array(req.AllowedIPs), req.Endpoint,
		req.PersistentKeepalive, peerID,
	).Scan(
		&peer.ID, &peer.PeerName, &peer.UserID, &peer.InterfaceID, &peer.PeerType,
		&peer.PublicKey, &peer.PresharedKey, &peer.VPNIP, &allowedIPs,
		&peer.Endpoint, &peer.PersistentKeepalive, &peer.IsActive, &peer.LastHandshake,
		&peer.CreatedAt, &peer.UpdatedAt, &peer.CreatedBy,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("VPN peer not found: %s", peerID)
	}

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				if pqErr.Constraint == "unique_interface_public_key" {
					return nil, fmt.Errorf("public key already exists for this interface")
				}
				if pqErr.Constraint == "unique_interface_vpn_ip" {
					return nil, fmt.Errorf("VPN IP %s already allocated on this interface", req.VPNIP)
				}
			}
		}
		return nil, fmt.Errorf("failed to update VPN peer: %w", err)
	}

	peer.AllowedIPs = []string(allowedIPs)

	return &peer, nil
}

// DeleteVPNPeer deletes a VPN peer configuration
func (r *VPNPeersRepository) DeleteVPNPeer(ctx context.Context, peerID string) error {
	query := `DELETE FROM vpn_peers WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, peerID)
	if err != nil {
		return fmt.Errorf("failed to delete VPN peer: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("VPN peer not found: %s", peerID)
	}

	return nil
}

// UpdateLastHandshake updates the last handshake timestamp for a peer
func (r *VPNPeersRepository) UpdateLastHandshake(ctx context.Context, peerID string, handshakeTime time.Time) error {
	query := `
		UPDATE vpn_peers
		SET last_handshake = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, handshakeTime, peerID)
	if err != nil {
		return fmt.Errorf("failed to update last handshake: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("VPN peer not found: %s", peerID)
	}

	return nil
}

// UpdateLastHandshakeByPublicKey updates last handshake using public key (for WireGuard hooks)
func (r *VPNPeersRepository) UpdateLastHandshakeByPublicKey(ctx context.Context, interfaceID int, publicKey string, handshakeTime time.Time) error {
	query := `
		UPDATE vpn_peers
		SET last_handshake = $1, updated_at = NOW()
		WHERE interface_id = $2 AND public_key = $3
	`

	result, err := r.db.ExecContext(ctx, query, handshakeTime, interfaceID, publicKey)
	if err != nil {
		return fmt.Errorf("failed to update last handshake by public key: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("VPN peer not found with public key on interface %d", interfaceID)
	}

	return nil
}

// GetUserVPNIP gets the VPN IP for a user on a specific interface
func (r *VPNPeersRepository) GetUserVPNIP(ctx context.Context, userID string, interfaceID int) (string, error) {
	query := `
		SELECT vpn_ip
		FROM vpn_peers
		WHERE user_id = $1 AND interface_id = $2 AND is_active = TRUE
		LIMIT 1
	`

	var vpnIP string
	err := r.db.QueryRowContext(ctx, query, userID, interfaceID).Scan(&vpnIP)

	if err == sql.ErrNoRows {
		return "", fmt.Errorf("no VPN IP found for user %s on interface %d", userID, interfaceID)
	}

	if err != nil {
		return "", fmt.Errorf("failed to get user VPN IP: %w", err)
	}

	return vpnIP, nil
}

// GetPeerByPublicKey retrieves a VPN peer by public key and interface
func (r *VPNPeersRepository) GetPeerByPublicKey(ctx context.Context, interfaceID int, publicKey string) (*VPNPeer, error) {
	query := `
		SELECT
			vp.id, vp.peer_name, vp.user_id, vp.interface_id, vp.peer_type,
			vp.public_key, vp.preshared_key, vp.vpn_ip, vp.allowed_ips,
			vp.endpoint, vp.persistent_keepalive, vp.is_active, vp.last_handshake,
			vp.created_at, vp.updated_at, vp.created_by,
			u.email AS user_email,
			wi.interface_name
		FROM vpn_peers vp
		LEFT JOIN users u ON vp.user_id = u.id
		LEFT JOIN wireguard_interfaces wi ON vp.interface_id = wi.id
		WHERE vp.interface_id = $1 AND vp.public_key = $2
	`

	var peer VPNPeer
	var allowedIPs pq.StringArray

	err := r.db.QueryRowContext(ctx, query, interfaceID, publicKey).Scan(
		&peer.ID, &peer.PeerName, &peer.UserID, &peer.InterfaceID, &peer.PeerType,
		&peer.PublicKey, &peer.PresharedKey, &peer.VPNIP, &allowedIPs,
		&peer.Endpoint, &peer.PersistentKeepalive, &peer.IsActive, &peer.LastHandshake,
		&peer.CreatedAt, &peer.UpdatedAt, &peer.CreatedBy,
		&peer.UserEmail, &peer.InterfaceName,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("VPN peer not found with public key on interface %d", interfaceID)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get VPN peer by public key: %w", err)
	}

	peer.AllowedIPs = []string(allowedIPs)

	return &peer, nil
}

// SetPeerActive sets the active status of a VPN peer
func (r *VPNPeersRepository) SetPeerActive(ctx context.Context, peerID string, isActive bool) error {
	query := `
		UPDATE vpn_peers
		SET is_active = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, isActive, peerID)
	if err != nil {
		return fmt.Errorf("failed to set peer active status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("VPN peer not found: %s", peerID)
	}

	return nil
}
