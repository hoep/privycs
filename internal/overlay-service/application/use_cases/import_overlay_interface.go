package use_cases

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/config"
)

// ImportOverlayInterfaceUseCase handles importing overlay interfaces with multi-peer support
type ImportOverlayInterfaceUseCase struct {
	db interface{} // Database connection
}

// NewImportOverlayInterfaceUseCase creates a new import use case
func NewImportOverlayInterfaceUseCase(db interface{}) *ImportOverlayInterfaceUseCase {
	return &ImportOverlayInterfaceUseCase{
		db: db,
	}
}

// ImportInterfaceRequest contains the import request parameters
type ImportInterfaceRequest struct {
	ConfigFile    string  `json:"config_file"`    // base64 encoded .conf file
	InterfaceName *string `json:"interface_name"` // Optional override
	ImportedBy    *string `json:"imported_by"`    // User ID
	AgentID       string  `json:"agent_id"`       // target hosting agent (caller resolves the system agent; no dev default)
}

// ImportInterfaceResponse contains the import result
type ImportInterfaceResponse struct {
	InterfaceID   int      `json:"interface_id"`
	InterfaceName string   `json:"interface_name"`
	IsNew         bool     `json:"is_new"` // True if interface was created
	PeerID        int      `json:"peer_id"`
	PeerPublicKey string   `json:"peer_public_key"`
	PeerEndpoint  string   `json:"peer_endpoint"`
	IsPeerNew     bool     `json:"is_peer_new"`  // True if peer was added
	IsDuplicate   bool     `json:"is_duplicate"` // True if peer already existed
	Warnings      []string `json:"warnings,omitempty"`
}

// Execute performs the overlay interface import with deduplication
func (uc *ImportOverlayInterfaceUseCase) Execute(
	ctx context.Context,
	req *ImportInterfaceRequest,
) (*ImportInterfaceResponse, error) {
	// Step 1: Parse base64-encoded configuration
	decoded, err := base64.StdEncoding.DecodeString(req.ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("base64 decode failed: %w", err)
	}

	// Step 2: Parse WireGuard configuration
	parser := config.NewWireGuardConfigParser()
	parsedConfig, err := parser.Parse(string(decoded))
	if err != nil {
		return nil, fmt.Errorf("parse config failed: %w", err)
	}

	// Validate
	if parsedConfig.InterfaceSection == nil {
		return nil, fmt.Errorf("no [Interface] section found")
	}
	if len(parsedConfig.Peers) == 0 {
		return nil, fmt.Errorf("no [Peer] section found")
	}

	iface := parsedConfig.InterfaceSection
	peer := parsedConfig.Peers[0] // Use first peer

	// Step 3: Find or create interface by PrivateKey
	interfaceID, isNewInterface, err := uc.findOrCreateInterface(ctx, iface, req)
	if err != nil {
		return nil, fmt.Errorf("interface operation failed: %w", err)
	}

	// Step 4: Find or create peer
	peerID, isPeerNew, isDuplicate, err := uc.findOrCreatePeer(ctx, interfaceID, &peer, isNewInterface)
	if err != nil {
		return nil, fmt.Errorf("peer operation failed: %w", err)
	}

	// Collect warnings
	var warnings []string
	if isDuplicate {
		warnings = append(warnings, "Peer already exists for this interface")
	}
	if iface.MTU == 0 {
		warnings = append(warnings, "MTU not specified, using default 1420")
	}

	return &ImportInterfaceResponse{
		InterfaceID:   interfaceID,
		InterfaceName: uc.getInterfaceName(iface, req),
		IsNew:         isNewInterface,
		PeerID:        peerID,
		PeerPublicKey: peer.PublicKey,
		PeerEndpoint:  peer.Endpoint,
		IsPeerNew:     isPeerNew,
		IsDuplicate:   isDuplicate,
		Warnings:      warnings,
	}, nil
}

// findOrCreateInterface finds interface by PrivateKey or creates new one
func (uc *ImportOverlayInterfaceUseCase) findOrCreateInterface(
	ctx context.Context,
	iface *config.InterfaceConfig,
	req *ImportInterfaceRequest,
) (int, bool, error) {
	// Try to find by PrivateKey
	var interfaceID int
	err := uc.queryRow(ctx, `
		SELECT id FROM wireguard_interfaces
		WHERE private_key_encrypted = $1
		LIMIT 1
	`, iface.PrivateKey).Scan(&interfaceID)

	if err == nil {
		// Interface found
		return interfaceID, false, nil
	}

	// Interface not found, create new
	interfaceName := uc.getInterfaceName(iface, req)
	address := strings.Join(iface.Address, ",")
	dns := strings.Join(iface.DNS, ",")
	mtu := iface.MTU
	if mtu == 0 {
		mtu = 1420
	}

	// obfuscation_enabled defaults to FALSE for imported overlay interfaces.
	// The import path predates AWG and only understands vanilla WireGuard.
	err = uc.queryRow(ctx, `
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, interface_role,
			listen_port, public_key, address, dns, mtu,
			private_key_encrypted, status,
			obfuscation_enabled, obfuscation_config
		) VALUES (
			$1, $2, 'overlay', 'client',
			$3, '', $4, $5, $6,
			$7, 'inactive',
			FALSE, NULL
		) RETURNING id
	`, req.AgentID, interfaceName, iface.ListenPort, address, dns, mtu, iface.PrivateKey).Scan(&interfaceID)

	if err != nil {
		return 0, false, fmt.Errorf("create interface failed: %w", err)
	}

	return interfaceID, true, nil
}

// findOrCreatePeer finds peer by PublicKey or creates new one
func (uc *ImportOverlayInterfaceUseCase) findOrCreatePeer(
	ctx context.Context,
	interfaceID int,
	peer *config.PeerConfig,
	isFirstPeer bool,
) (int, bool, bool, error) {
	// Try to find peer by PublicKey
	var peerID int
	err := uc.queryRow(ctx, `
		SELECT id FROM wireguard_peers
		WHERE interface_id = $1 AND public_key = $2
		LIMIT 1
	`, interfaceID, peer.PublicKey).Scan(&peerID)

	if err == nil {
		// Peer already exists (duplicate)
		return peerID, false, true, nil
	}

	// Peer not found, create new
	allowedIPs := strings.Join(peer.AllowedIPs, ",")
	if allowedIPs == "" {
		allowedIPs = "0.0.0.0/0,::/0"
	}

	// First peer is active, others are standby
	isActive := isFirstPeer

	// Active peers get full routing, standby peers get dummy IP
	finalAllowedIPs := allowedIPs
	if !isActive {
		finalAllowedIPs = "192.0.2.1/32" // Dummy IP for standby peers
	}

	peerName := fmt.Sprintf("Peer @ %s", peer.Endpoint)

	err = uc.queryRow(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, endpoint,
			allowed_ips, persistent_keepalive, is_active,
			peer_type, in_config_file
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, 'overlay', true
		) RETURNING id
	`, interfaceID, peer.PublicKey, peerName, peer.Endpoint,
		finalAllowedIPs, peer.PersistentKeepalive, isActive).Scan(&peerID)

	if err != nil {
		return 0, false, false, fmt.Errorf("create peer failed: %w", err)
	}

	return peerID, true, false, nil
}

// getInterfaceName generates interface name from config or request
func (uc *ImportOverlayInterfaceUseCase) getInterfaceName(
	iface *config.InterfaceConfig,
	req *ImportInterfaceRequest,
) string {
	if req.InterfaceName != nil && *req.InterfaceName != "" {
		return *req.InterfaceName
	}

	// Generate from first address
	if len(iface.Address) > 0 {
		addr := iface.Address[0]
		// Extract IP part
		parts := strings.Split(addr, "/")
		if len(parts) > 0 {
			ip := strings.ReplaceAll(parts[0], ".", "-")
			ip = strings.ReplaceAll(ip, ":", "-")
			name := fmt.Sprintf("overlay-%s", ip)
			if len(name) > 15 {
				name = name[:15]
			}
			return name
		}
	}

	// Fallback
	return fmt.Sprintf("overlay-%s", uuid.New().String()[:8])
}

// queryRow executes a query and returns a single row scanner
func (uc *ImportOverlayInterfaceUseCase) queryRow(ctx context.Context, query string, args ...interface{}) rowScanner {
	// TODO: Implement actual database query
	// This is a placeholder - needs actual DB implementation
	return nil
}

// rowScanner interface for database row scanning
type rowScanner interface {
	Scan(dest ...interface{}) error
}
