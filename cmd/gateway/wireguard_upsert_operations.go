package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// WireGuardInterface represents a WireGuard interface configuration
type WireGuardInterface struct {
	ID            int       `json:"id"`
	AgentID       string    `json:"agent_id"`
	InterfaceName string    `json:"interface_name"`
	InterfaceType string    `json:"interface_type"`
	InterfaceRole string    `json:"interface_role"`
	InterfaceMode string    `json:"interface_mode"`
	ListenPort    int       `json:"listen_port"`
	Address       string    `json:"address"`
	PrivateKey    string    `json:"private_key,omitempty"`
	PublicKey     string    `json:"public_key"`
	DNSServers    string    `json:"dns_servers"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// AmneziaWG fields. ObfuscationConfigJSON is the JSONB-encoded blob
	// from serializeObfuscationConfig(); when ObfuscationEnabled=false
	// it is nil and the DB column stores SQL NULL.
	ObfuscationEnabled    bool   `json:"obfuscation_enabled,omitempty"`
	ObfuscationConfigJSON []byte `json:"-"`
}

// WireGuardPeer represents a WireGuard peer configuration
type WireGuardPeer struct {
	ID                  int    `json:"id"`
	InterfaceID         int    `json:"interface_id"`
	PublicKey           string `json:"public_key"`
	PeerName            string `json:"peer_name"`
	PresharedKey        string `json:"preshared_key,omitempty"`
	Endpoint            string `json:"endpoint"`
	AllowedIPs          string `json:"allowed_ips"`
	PersistentKeepalive int    `json:"persistent_keepalive"`
	PeerType            string `json:"peer_type"`
	IsConnected         bool   `json:"is_connected"`

	// Per-peer AWG override (Jc/Jmin/Jmax only). Nil/empty when the
	// peer inherits its parent interface's obfuscation config unchanged
	// — DB stores SQL NULL in that case via serializeObfuscationOverrides.
	ObfuscationOverridesJSON []byte `json:"-"`
	// LastByteDeltaAt is updated by a DB trigger when rx_bytes or tx_bytes
	// grow. UI uses it to render activity-state (active/idle/stale/
	// disconnected). See migrations/131_idle_connection_tracking.sql for
	// the failure mode this addresses (phantom connections still showing
	// as "connected" after the actual data flow stops).
	LastByteDeltaAt *time.Time `json:"last_byte_delta_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// UpsertWireGuardInterface creates or updates a WireGuard interface
// Uses ON CONFLICT to prevent duplicates based on (agent_id, interface_name)
func (dm *DatabaseManager) UpsertWireGuardInterface(iface *WireGuardInterface) (*WireGuardInterface, error) {
	// AmneziaWG fields are passed through as-is. ObfuscationConfigJSON is
	// either a JSONB-encoded payload (from serializeObfuscationConfig) or
	// nil — both round-trip cleanly through pq's []byte handling. Old
	// callers that don't know about AWG simply leave both fields zero
	// and the upserted row gets NULL/false (== pre-AWG behaviour).
	var obfConfigArg interface{}
	if iface.ObfuscationConfigJSON != nil {
		obfConfigArg = iface.ObfuscationConfigJSON
	} else {
		obfConfigArg = nil
	}

	query := `
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, interface_role, interface_mode,
			listen_port, address, private_key_encrypted, public_key, dns, status,
			obfuscation_enabled, obfuscation_config,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			$12, $13::jsonb,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
		ON CONFLICT (agent_id, interface_name)
		DO UPDATE SET
			interface_type = COALESCE(EXCLUDED.interface_type, wireguard_interfaces.interface_type),
			-- Always preserve existing role - agent auto-detection is unreliable
			interface_role = COALESCE(NULLIF(wireguard_interfaces.interface_role, ''), NULLIF(EXCLUDED.interface_role, ''), wireguard_interfaces.interface_role),
			interface_mode = COALESCE(EXCLUDED.interface_mode, wireguard_interfaces.interface_mode),
			listen_port = EXCLUDED.listen_port,
			address = EXCLUDED.address,
			private_key_encrypted = EXCLUDED.private_key_encrypted,
			public_key = EXCLUDED.public_key,
			dns = EXCLUDED.dns,
			status = EXCLUDED.status,
			obfuscation_enabled = EXCLUDED.obfuscation_enabled,
			obfuscation_config = EXCLUDED.obfuscation_config,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, interface_name, COALESCE(interface_type, ''), COALESCE(interface_role, ''), COALESCE(interface_mode, ''), status, created_at, updated_at`

	var result WireGuardInterface
	err := dm.GetDB().QueryRowContext(context.Background(),
		query,
		iface.AgentID,
		iface.InterfaceName,
		iface.InterfaceType,
		iface.InterfaceRole,
		iface.InterfaceMode,
		iface.ListenPort,
		iface.Address,
		iface.PrivateKey,
		iface.PublicKey,
		iface.DNSServers,
		iface.Status,
		iface.ObfuscationEnabled,
		obfConfigArg,
	).Scan(&result.ID, &result.InterfaceName, &result.InterfaceType, &result.InterfaceRole, &result.InterfaceMode, &result.Status, &result.CreatedAt, &result.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to upsert WireGuard interface: %w", err)
	}

	result.AgentID = iface.AgentID
	result.ListenPort = iface.ListenPort
	result.Address = iface.Address
	result.PublicKey = iface.PublicKey
	result.DNSServers = iface.DNSServers

	logger.Info("Interface upserted: %s (ID: %d, Role: %s, Mode: %s, Status: %s)", result.InterfaceName, result.ID, result.InterfaceRole, result.InterfaceMode, result.Status)
	return &result, nil
}

// UpsertWireGuardPeer creates or updates a WireGuard peer
// Uses ON CONFLICT to prevent duplicates based on (interface_id, public_key)
func (dm *DatabaseManager) UpsertWireGuardPeer(peer *WireGuardPeer) (*WireGuardPeer, error) {
	// AWG per-peer override JSONB. Nil → DB stores SQL NULL (peer
	// inherits its parent interface's obfuscation config unchanged).
	var obfOverridesArg interface{}
	if peer.ObfuscationOverridesJSON != nil {
		obfOverridesArg = peer.ObfuscationOverridesJSON
	} else {
		obfOverridesArg = nil
	}

	// The PSK column is preshared_key_encrypted; wireguard_peers has no
	// preshared_key column (the previous name failed to parse on every call).
	//
	// CONTRACT: the value bound to $4 must ALREADY be encrypted -- callers encrypt
	// with agentKeyManager.EncryptKey / encryptWithAgentKey before calling, exactly
	// like the live agent-sync path in websocket_wireguard_sync.go. The
	// COALESCE(NULLIF(...)) on update applies the same secret-preservation rule as
	// that path: an empty incoming PSK must never wipe the stored one.
	query := `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, preshared_key_encrypted,
			endpoint, allowed_ips, persistent_keepalive, peer_type,
			is_connected, obfuscation_overrides, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
		ON CONFLICT (interface_id, public_key)
		DO UPDATE SET
			peer_name = EXCLUDED.peer_name,
			preshared_key_encrypted = COALESCE(NULLIF(EXCLUDED.preshared_key_encrypted, ''), wireguard_peers.preshared_key_encrypted),
			endpoint = EXCLUDED.endpoint,
			allowed_ips = EXCLUDED.allowed_ips,
			persistent_keepalive = EXCLUDED.persistent_keepalive,
			peer_type = EXCLUDED.peer_type,
			is_connected = EXCLUDED.is_connected,
			obfuscation_overrides = EXCLUDED.obfuscation_overrides,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, public_key, peer_name, is_connected, created_at, updated_at`

	var result WireGuardPeer
	err := dm.GetDB().QueryRowContext(context.Background(),
		query,
		peer.InterfaceID,
		peer.PublicKey,
		peer.PeerName,
		peer.PresharedKey,
		peer.Endpoint,
		peer.AllowedIPs,
		peer.PersistentKeepalive,
		peer.PeerType,
		peer.IsConnected,
		obfOverridesArg,
	).Scan(&result.ID, &result.PublicKey, &result.PeerName, &result.IsConnected, &result.CreatedAt, &result.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to upsert WireGuard peer: %w", err)
	}

	result.InterfaceID = peer.InterfaceID
	result.Endpoint = peer.Endpoint
	result.AllowedIPs = peer.AllowedIPs
	result.PersistentKeepalive = peer.PersistentKeepalive
	result.PeerType = peer.PeerType

	logger.Info("Peer upserted: %s (ID: %d, Connected: %t)", result.PeerName, result.ID, result.IsConnected)
	return &result, nil
}

// SyncWireGuardConfiguration performs a complete configuration sync
// This ensures the database reflects the current state without duplicates
func (dm *DatabaseManager) SyncWireGuardConfiguration(agentID string, interfaces []WireGuardInterfaceWithPeers) error {
	// Begin transaction for atomic operation
	tx, err := dm.GetDB().Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				logger.Warning("Failed to rollback transaction: %v", rbErr)
			}
		} else {
			if cmErr := tx.Commit(); cmErr != nil {
				logger.Warning("Failed to commit transaction: %v", cmErr)
			}
		}
	}()

	logger.Info("Starting WireGuard configuration sync for agent: %s", agentID)

	for _, iface := range interfaces {
		// Skip namespace-tagged interfaces (e.g., "AT-VIE-001@ns-AT-VIE-001")
		// These are overlay peer interfaces that should not be synced as separate interfaces
		if strings.Contains(iface.InterfaceName, "@ns-") {
			continue
		}

		// Upsert interface
		result, err := dm.UpsertWireGuardInterface(&iface.WireGuardInterface)
		if err != nil {
			return fmt.Errorf("failed to sync interface %s: %w", iface.InterfaceName, err)
		}

		// Sync peers for this interface
		if len(iface.Peers) > 0 {
			err = dm.syncInterfacePeers(result.ID, iface.Peers)
			if err != nil {
				return fmt.Errorf("failed to sync peers for interface %s: %w", iface.InterfaceName, err)
			}
		}

		logger.Info("Synced interface: %s with %d peers", result.InterfaceName, len(iface.Peers))
	}

	logger.Info("WireGuard configuration sync completed for agent: %s", agentID)
	return nil
}

// syncInterfacePeers syncs all peers for a specific interface
func (dm *DatabaseManager) syncInterfacePeers(interfaceID int, peers []WireGuardPeer) error {
	// Track which peers should exist
	currentPeerKeys := make([]string, 0, len(peers))

	// Upsert each peer
	for _, peer := range peers {
		peer.InterfaceID = interfaceID
		_, err := dm.UpsertWireGuardPeer(&peer)
		if err != nil {
			return fmt.Errorf("failed to upsert peer %s: %w", peer.PublicKey, err)
		}
		currentPeerKeys = append(currentPeerKeys, peer.PublicKey)
	}

	// Remove peers that are no longer in the configuration
	if len(currentPeerKeys) > 0 {
		err := dm.cleanupOrphanedPeers(interfaceID, currentPeerKeys)
		if err != nil {
			return fmt.Errorf("failed to cleanup orphaned peers: %w", err)
		}
	}

	return nil
}

// cleanupOrphanedPeers removes peers that are no longer in the current configuration
func (dm *DatabaseManager) cleanupOrphanedPeers(interfaceID int, currentPeerKeys []string) error {
	if len(currentPeerKeys) == 0 {
		return nil
	}

	// Build placeholders for IN clause
	placeholders := make([]string, len(currentPeerKeys))
	args := []interface{}{interfaceID}

	for i, key := range currentPeerKeys {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, key)
	}

	query := fmt.Sprintf(`
		DELETE FROM wireguard_peers
		WHERE interface_id = $1
		  AND public_key NOT IN (%s)
		RETURNING public_key`,
		string(placeholders[0]))

	for i := 1; i < len(placeholders); i++ {
		query = fmt.Sprintf("%s, %s", query[:len(query)-1], placeholders[i]) + ")"
	}

	rows, err := dm.GetDB().QueryContext(context.Background(), query, args...)
	if err != nil {
		return fmt.Errorf("failed to cleanup orphaned peers: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			logger.Error("Failed to close rows: %v", closeErr)
		}
	}()

	deletedCount := 0
	for rows.Next() {
		var deletedKey string
		if err := rows.Scan(&deletedKey); err != nil {
			return fmt.Errorf("failed to scan deleted peer key: %w", err)
		}
		deletedCount++
		logger.Info("Removed orphaned peer: %s", deletedKey)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to cleanup orphaned peers: %w", err)
	}

	if deletedCount > 0 {
		logger.Info("Cleaned up %d orphaned peers for interface %d", deletedCount, interfaceID)
	}

	return nil
}

// GetWireGuardInterface retrieves a WireGuard interface by agent and name
func (dm *DatabaseManager) GetWireGuardInterface(agentID, interfaceName string) (*WireGuardInterface, error) {
	// wireguard_interfaces stores the DNS servers in the `dns` column; dns_servers
	// is the column name on the OTHER protocols' interface tables. Scanned into
	// iface.DNSServers.
	query := `
		SELECT id, agent_id, interface_name, listen_port, address,
			   public_key, dns, status, created_at, updated_at
		FROM wireguard_interfaces
		WHERE agent_id = $1 AND interface_name = $2`

	var iface WireGuardInterface
	err := dm.GetDB().QueryRowContext(context.Background(), query, agentID, interfaceName).Scan(
		&iface.ID,
		&iface.AgentID,
		&iface.InterfaceName,
		&iface.ListenPort,
		&iface.Address,
		&iface.PublicKey,
		&iface.DNSServers,
		&iface.Status,
		&iface.CreatedAt,
		&iface.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Interface not found
		}
		return nil, fmt.Errorf("failed to get WireGuard interface: %w", err)
	}

	return &iface, nil
}

// GetWireGuardPeers retrieves all peers for a WireGuard interface
func (dm *DatabaseManager) GetWireGuardPeers(interfaceID int) ([]WireGuardPeer, error) {
	query := `
		SELECT id, interface_id, public_key, peer_name, endpoint,
			   allowed_ips, persistent_keepalive, peer_type, is_connected,
			   created_at, updated_at
		FROM wireguard_peers
		WHERE interface_id = $1
		ORDER BY created_at ASC`

	rows, err := dm.GetDB().QueryContext(context.Background(), query, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to query WireGuard peers: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			logger.Error("Failed to close rows: %v", closeErr)
		}
	}()

	var peers []WireGuardPeer
	for rows.Next() {
		var peer WireGuardPeer
		err := rows.Scan(
			&peer.ID,
			&peer.InterfaceID,
			&peer.PublicKey,
			&peer.PeerName,
			&peer.Endpoint,
			&peer.AllowedIPs,
			&peer.PersistentKeepalive,
			&peer.PeerType,
			&peer.IsConnected,
			&peer.CreatedAt,
			&peer.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan WireGuard peer: %w", err)
		}
		peers = append(peers, peer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query WireGuard peers: %w", err)
	}

	return peers, nil
}

// Add Peers field to WireGuardInterface struct for convenience
// This is used in SyncWireGuardConfiguration
func init() {
	// This ensures the WireGuardInterface struct can hold peers during sync operations
	// The Peers field would be added to the struct definition above if needed
}

// Extension to WireGuardInterface to include peers during sync operations
type WireGuardInterfaceWithPeers struct {
	WireGuardInterface
	Peers []WireGuardPeer `json:"peers"`
}

// UpdatedSyncWireGuardConfiguration with proper interface+peers structure
func (dm *DatabaseManager) SyncWireGuardConfigurationWithPeers(agentID string, interfaces []WireGuardInterfaceWithPeers) error {
	tx, err := dm.GetDB().Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				logger.Warning("Failed to rollback transaction: %v", rbErr)
			}
		} else {
			if cmErr := tx.Commit(); cmErr != nil {
				logger.Warning("Failed to commit transaction: %v", cmErr)
			}
		}
	}()

	logger.Info("Starting WireGuard configuration sync for agent: %s", agentID)

	for _, iface := range interfaces {
		// Skip namespace-tagged interfaces (e.g., "AT-VIE-001@ns-AT-VIE-001")
		// These are overlay peer interfaces that should not be synced as separate interfaces
		if strings.Contains(iface.InterfaceName, "@ns-") {
			continue
		}

		// Upsert interface
		result, err := dm.UpsertWireGuardInterface(&iface.WireGuardInterface)
		if err != nil {
			return fmt.Errorf("failed to sync interface %s: %w", iface.InterfaceName, err)
		}

		// Sync peers for this interface
		if len(iface.Peers) > 0 {
			err = dm.syncInterfacePeers(result.ID, iface.Peers)
			if err != nil {
				return fmt.Errorf("failed to sync peers for interface %s: %w", iface.InterfaceName, err)
			}
		}

		logger.Info("Synced interface: %s with %d peers", result.InterfaceName, len(iface.Peers))
	}

	logger.Info("WireGuard configuration sync completed for agent: %s", agentID)
	return nil
}
