package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hoep/privycs/internal/overlay-service/infrastructure/config"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayInterfaceImportHandler handles overlay interface import with multi-peer support
type OverlayInterfaceImportHandler struct {
	getDB   func() *sql.DB
	gateway *Gateway
}

// NewOverlayInterfaceImportHandler creates a new handler
func NewOverlayInterfaceImportHandler(getDB func() *sql.DB, gateway *Gateway) *OverlayInterfaceImportHandler {
	return &OverlayInterfaceImportHandler{
		getDB:   getDB,
		gateway: gateway,
	}
}

// ImportInterfaceRequest represents the import request body
type ImportInterfaceRequest struct {
	ConfigFile   string  `json:"config_file"`   // base64 encoded
	CountryCode  string  `json:"country_code"`  // REQUIRED: ISO 3166-1 alpha-2 (DE, US, FR) - assigned to peer
	ImportedBy   *string `json:"imported_by"`   // optional
	AutoActivate bool    `json:"auto_activate"` // optional: automatically activate peer after import (default: false)
}

// ImportInterfaceResponse represents the import response
type ImportInterfaceResponse struct {
	InterfaceID     int      `json:"interface_id"`
	InterfaceName   string   `json:"interface_name"`
	IsNewInterface  bool     `json:"is_new_interface"`
	PeerID          int      `json:"peer_id"`
	PeerPublicKey   string   `json:"peer_public_key"`
	PeerEndpoint    string   `json:"peer_endpoint"`
	PeerCountryCode string   `json:"peer_country_code"`
	PeerNamespace   string   `json:"peer_namespace"`
	IsPeerNew       bool     `json:"is_peer_new"`
	IsDuplicate     bool     `json:"is_duplicate"`
	Activated       bool     `json:"activated"`                  // true if peer was auto-activated
	ActivationError string   `json:"activation_error,omitempty"` // error during activation (non-fatal)
	Warnings        []string `json:"warnings,omitempty"`
}

// HandleImportInterface handles POST /api/v1/overlay/interfaces/import
func (h *OverlayInterfaceImportHandler) HandleImportInterface(w http.ResponseWriter, r *http.Request) {
	var req ImportInterfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Invalid request body: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate country code (required)
	req.CountryCode = strings.ToUpper(strings.TrimSpace(req.CountryCode))
	if len(req.CountryCode) != 2 {
		respondWithError(w, http.StatusBadRequest, "country_code is required (ISO 3166-1 alpha-2, e.g., DE, US, FR)", nil)
		return
	}

	// Decode base64
	decoded, err := base64.StdEncoding.DecodeString(req.ConfigFile)
	if err != nil {
		logger.Error("Base64 decode failed: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid base64 encoding", nil)
		return
	}

	// Parse configuration
	parser := config.NewWireGuardConfigParser()
	parsedConfig, err := parser.Parse(string(decoded))
	if err != nil {
		logger.Error("Parse config failed: %v", err)
		respondWithError(w, http.StatusBadRequest, "Parse config failed", err)
		return
	}

	// Validate
	if parsedConfig.InterfaceSection == nil {
		respondWithError(w, http.StatusBadRequest, "No [Interface] section found in config", nil)
		return
	}
	if len(parsedConfig.Peers) == 0 {
		respondWithError(w, http.StatusBadRequest, "No [Peer] section found in config", nil)
		return
	}

	iface := parsedConfig.InterfaceSection
	peer := parsedConfig.Peers[0]

	// Find or create interface
	interfaceID, isNewInterface, err := h.findOrCreateInterface(r.Context(), iface, &req)
	if err != nil {
		logger.Error("Interface operation failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Interface operation failed", err)
		return
	}

	// Find or create peer with country code and interface address (tunnel IP)
	interfaceAddress := strings.Join(iface.Address, ",")
	peerID, isPeerNew, isDuplicate, err := h.findOrCreatePeer(r.Context(), interfaceID, &peer, req.CountryCode, interfaceAddress)
	if err != nil {
		logger.Error("Peer operation failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Peer operation failed", err)
		return
	}

	// Collect warnings
	var warnings []string
	if isDuplicate {
		warnings = append(warnings, "Peer already exists for this interface")
	}
	if iface.MTU == 0 {
		warnings = append(warnings, "MTU not specified, using default 1420")
	}
	if len(iface.DNS) == 0 {
		warnings = append(warnings, "DNS not specified")
	}

	// Generate namespace name for this peer
	peerNamespace := fmt.Sprintf("ns-overlay-peer%d", peerID)

	// Auto-activate peer if requested (only for new peers)
	activated := false
	activationError := ""
	if req.AutoActivate && isPeerNew && !isDuplicate {
		logger.Info("Auto-activating peer %d after import", peerID)
		nsManager := NewOverlayNamespaceManager(h.getDB, h.gateway)
		if err := nsManager.ActivatePeerNamespace(r.Context(), peerID, interfaceID); err != nil {
			activationError = fmt.Sprintf("Auto-activation failed: %v", err)
			logger.Error("Auto-activation failed for peer %d: %v", peerID, err)
			warnings = append(warnings, activationError)
		} else {
			activated = true
			logger.Info("Successfully auto-activated peer %d", peerID)
		}
	} else if req.AutoActivate && (isDuplicate || !isPeerNew) {
		warnings = append(warnings, "Auto-activation skipped: peer already exists")
	}

	response := ImportInterfaceResponse{
		InterfaceID:     interfaceID,
		InterfaceName:   h.getInterfaceName(iface),
		IsNewInterface:  isNewInterface,
		PeerID:          peerID,
		PeerPublicKey:   peer.PublicKey,
		PeerEndpoint:    peer.Endpoint,
		PeerCountryCode: req.CountryCode,
		PeerNamespace:   peerNamespace,
		IsPeerNew:       isPeerNew,
		IsDuplicate:     isDuplicate,
		Activated:       activated,
		ActivationError: activationError,
		Warnings:        warnings,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(response)
}

// findOrCreateInterface finds interface by PrivateKey only (one interface, many peers with namespaces)
func (h *OverlayInterfaceImportHandler) findOrCreateInterface(
	ctx context.Context,
	iface *config.InterfaceConfig,
	req *ImportInterfaceRequest,
) (int, bool, error) {
	db := h.getDB()

	// Try to find by PrivateKey only (single interface for all peers)
	var interfaceID int
	err := db.QueryRowContext(ctx, `
		SELECT id FROM wireguard_interfaces
		WHERE private_key_encrypted = $1
		  AND interface_type = 'overlay'
		LIMIT 1
	`, iface.PrivateKey).Scan(&interfaceID)

	if err == nil {
		// Interface found - reuse for additional peer
		logger.Info("Found existing overlay interface: id=%d", interfaceID)
		return interfaceID, false, nil
	}

	if err != sql.ErrNoRows {
		return 0, false, fmt.Errorf("query failed: %w", err)
	}

	// Interface not found, create new
	interfaceName := h.getInterfaceName(iface)
	address := strings.Join(iface.Address, ",")
	dns := strings.Join(iface.DNS, ",")
	mtu := iface.MTU
	if mtu == 0 {
		mtu = 1420
	}

	// Note: obfuscation_enabled defaults to FALSE and obfuscation_config to NULL
	// for imported overlay interfaces. The import path predates AWG and only
	// understands vanilla WireGuard. If AWG-fields appear in an imported .conf
	// they are silently ignored here; the user can enable AWG explicitly via the
	// admin UI after import.
	err = db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, interface_role,
			listen_port, public_key, address, dns, mtu,
			private_key_encrypted, status,
			obfuscation_enabled, obfuscation_config
		) VALUES (
			'agent-privycs-dev', $1, 'overlay', 'client',
			$2, '', $3, $4, $5, $6, 'inactive',
			FALSE, NULL
		) RETURNING id
	`, interfaceName, iface.ListenPort, address, dns, mtu, iface.PrivateKey).Scan(&interfaceID)

	if err != nil {
		return 0, false, fmt.Errorf("create interface failed: %w", err)
	}

	logger.Info("Created new overlay interface: id=%d, name=%s", interfaceID, interfaceName)
	return interfaceID, true, nil
}

// findOrCreatePeer finds peer by PublicKey or creates new with namespace assignment
func (h *OverlayInterfaceImportHandler) findOrCreatePeer(
	ctx context.Context,
	interfaceID int,
	peer *config.PeerConfig,
	countryCode string,
	interfaceAddress string, // Tunnel IP from [Interface] Address (e.g., 10.72.202.193/32)
) (int, bool, bool, error) {
	db := h.getDB()

	// Try to find peer by endpoint (more reliable than PublicKey for re-imports)
	var peerID int
	var existingNamespace sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT id, network_namespace FROM wireguard_peers
		WHERE interface_id = $1 AND endpoint = $2
		LIMIT 1
	`, interfaceID, peer.Endpoint).Scan(&peerID, &existingNamespace)

	if err == nil {
		// Peer exists (duplicate) - update namespace if it's NULL
		namespace := existingNamespace.String
		if !existingNamespace.Valid || existingNamespace.String == "" {
			namespace = fmt.Sprintf("ns-overlay-peer%d", peerID)
			_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET network_namespace = $1, is_active = true WHERE id = $2`, namespace, peerID)
			logger.Info("Updated existing peer with namespace: peer_id=%d, namespace=%s", peerID, namespace)
		}
		logger.Info("Peer already exists: peer_id=%d, interface_id=%d, namespace=%s", peerID, interfaceID, namespace)
		return peerID, false, true, nil
	}

	if err != sql.ErrNoRows {
		return 0, false, false, fmt.Errorf("query failed: %w", err)
	}

	// Peer not found, create new
	// For VPN provider peers:
	// - wg_interface_ip = tunnel address from [Interface] Address (e.g., 10.72.202.193/32) -> becomes config Address
	// - allowed_ips = routing rules from [Peer] AllowedIPs (e.g., 0.0.0.0/0,::/0) -> becomes config AllowedIPs
	allowedIPs := strings.Join(peer.AllowedIPs, ",")
	if allowedIPs == "" {
		allowedIPs = "0.0.0.0/0,::/0"
	}

	// All peers are "active" in their own namespaces
	peerName := fmt.Sprintf("%s @ %s", strings.ToUpper(countryCode), peer.Endpoint)

	// Create peer first to get ID for namespace name
	// Include preshared_key_encrypted if present in the config
	err = db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, endpoint,
			wg_interface_ip, allowed_ips, persistent_keepalive, is_active,
			peer_type, in_config_file, country_code, preshared_key_encrypted
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, true, 'overlay', true, $8, $9
		) RETURNING id
	`, interfaceID, peer.PublicKey, peerName, peer.Endpoint,
		interfaceAddress, allowedIPs, peer.PersistentKeepalive, countryCode,
		nullIfEmpty(peer.PresharedKey)).Scan(&peerID)

	if err != nil {
		return 0, false, false, fmt.Errorf("create peer failed: %w", err)
	}

	// Update with namespace name (based on peer ID)
	// Also ensure is_active = true since namespace means tunnel infrastructure exists
	namespaceName := fmt.Sprintf("ns-overlay-peer%d", peerID)
	_, err = db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET network_namespace = $1, is_active = true
		WHERE id = $2
	`, namespaceName, peerID)

	if err != nil {
		logger.Error("Failed to set namespace for peer %d: %v", peerID, err)
		// Non-fatal - peer is created, just without namespace yet
	}

	logger.Info("Created new peer: peer_id=%d, interface_id=%d, country=%s, namespace=%s",
		peerID, interfaceID, countryCode, namespaceName)
	return peerID, true, false, nil
}

// nullIfEmpty returns nil if the string is empty, otherwise returns the string pointer
// Used for nullable database columns like preshared_key_encrypted
func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// getInterfaceName generates simple interface name (single interface for all peers)
func (h *OverlayInterfaceImportHandler) getInterfaceName(
	iface *config.InterfaceConfig,
) string {
	// Simple naming: overlay0 (single interface, peers differentiated by namespace)
	return "overlay0"
}
