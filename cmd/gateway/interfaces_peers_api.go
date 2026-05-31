package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// PEER CREATION API (Gateway -> Agent via WebSocket)
// ============================================================================
//
// This file implements the peer creation endpoint that sends add_peer commands
// to agents via WebSocket. Database writes occur ONLY in the gateway.
//
// ENDPOINT:
// POST /api/interfaces/{id}/peers - Create new peer on interface
//
// COMPLIANCE: CLAUDE.md
// - RequireAdmin middleware for access control
// - Gateway <-> Agent communication EXCLUSIVELY via WebSocket
// - ONLY Gateway writes to database (agent never touches DB)
// - All functions under 50 lines
// - Zero hardcoding, all values dynamic
// - Comprehensive error handling

// AddPeerRequest represents the peer creation request payload
type AddPeerRequest struct {
	PeerName            string   `json:"peer_name"`
	PeerType            string   `json:"peer_type"`
	PublicKey           string   `json:"public_key"`
	PrivateKey          string   `json:"private_key"` // Stored encrypted for QR/config download
	WgInterfaceIP       string   `json:"wg_interface_ip"`
	WgInterfaceIPv6     string   `json:"wg_interface_ipv6"`
	TunnelType          string   `json:"tunnel_type"` // "full" or "split"
	ServerNetworks      string   `json:"server_networks"`
	PeerNetworks        string   `json:"peer_networks"`
	Endpoint            string   `json:"endpoint"`
	PersistentKeepalive int      `json:"persistent_keepalive"`
	PresharedKey        string   `json:"preshared_key"`
	UserID              *string  `json:"user_id"`
	AllowedIPs          []string `json:"allowed_ips"` // For backward compatibility
	// VPN Provider specific fields (for overlay_providers interfaces)
	ProviderCountryCode string `json:"provider_country_code,omitempty"`
	ProviderCity        string `json:"provider_city,omitempty"`
	OverlayAutostart    *bool  `json:"overlay_autostart,omitempty"` // Auto-start namespace on boot
	// VPN Exit Networks fields (for overlay_clients interfaces)
	BypassNetworks     string     `json:"bypass_networks,omitempty"`      // Comma-separated CIDRs to bypass VPN
	RoutingPolicy      string     `json:"routing_policy,omitempty"`       // manual, geo, lowest_latency, round_robin
	RoundRobinRegion   string     `json:"round_robin_region,omitempty"`   // europe, americas, asia, oceania, africa, all
	RoundRobinInterval int        `json:"round_robin_interval,omitempty"` // Interval in seconds for round_robin rotation
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`           // null = permanent, ISO8601 = TTL
}

// AddPeerWebSocketPayload represents the WebSocket command payload for agent
type AddPeerWebSocketPayload struct {
	InterfaceName       string   `json:"interface_name"`
	PublicKey           string   `json:"public_key"`
	WgInterfaceIP       string   `json:"wg_interface_ip"`
	AllowedIPs          []string `json:"allowed_ips"`
	Endpoint            string   `json:"endpoint,omitempty"`
	PersistentKeepalive int      `json:"persistent_keepalive,omitempty"`
	PresharedKey        string   `json:"preshared_key,omitempty"`
	// ObfuscationEnabled signals the agent which conf-file directory
	// and which userspace tool to use when splicing the [Peer] block:
	//   false → /etc/wireguard/<iface>.conf + wg-quick strip / wg syncconf
	//   true  → /etc/amnezia/amneziawg/<iface>.conf + awg-quick strip / awg syncconf
	// Without this flag the agent always wrote to /etc/wireguard/ and ran
	// wg syncconf — AWG peers landed in the wrong conf and the running
	// awg interface never picked up the new peer.
	ObfuscationEnabled bool `json:"obfuscation_enabled"`
}

// HandleAddPeerToInterface creates a new peer on a WireGuard interface
func (g *Gateway) HandleAddPeerToInterface(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	vars := mux.Vars(r)
	interfaceIDStr := vars["id"]
	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	var req AddPeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode peer request: %v", err)
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf(`{"error":"invalid request body: %v"}`, err), nil)
		return
	}

	// Safe substring for logging - avoid panic on short/empty public key
	pubKeyPreview := req.PublicKey
	if len(pubKeyPreview) > 12 {
		pubKeyPreview = pubKeyPreview[:12]
	}
	logger.Debug("Add peer request: interface_id=%d, peer_name=%s, public_key=%s, ipv4=%s, ipv6=%s, user_id=%v",
		interfaceID, req.PeerName, pubKeyPreview, req.WgInterfaceIP, req.WgInterfaceIPv6, req.UserID)

	// Check interface role for provider-specific validation
	var interfaceRoleForValidation sql.NullString
	_ = g.dbManager.GetDB().QueryRowContext(ctx, `SELECT interface_role FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(&interfaceRoleForValidation)
	isVPNProvider := interfaceRoleForValidation.Valid && interfaceRoleForValidation.String == "overlay_providers"

	if err := g.validateAddPeerRequest(&req, isVPNProvider); err != nil {
		logger.Error("Validation failed: %v", err)
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf(`{"error":"%v"}`, err), nil)
		return
	}

	agentID, interfaceName, err := g.getInterfaceAgentInfo(ctx, interfaceID)
	if err != nil {
		logger.Error("Interface not found: %v", err)
		respondWithError(w, http.StatusNotFound, fmt.Sprintf(`{"error":"%v"}`, err), nil)
		return
	}

	allowedIPs := g.buildAllowedIPs(&req)
	logger.Debug("Built AllowedIPs: %v", allowedIPs)

	// Encrypt keys before storing in database
	var privateKeyEncrypted, presharedKeyEncrypted string
	if req.PrivateKey != "" {
		privateKeyEncrypted, err = encryptWithAgentKey(g.agentKeyManager, agentID, req.PrivateKey)
		if err != nil {
			logger.Error("Failed to encrypt private key: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to encrypt private key", nil)
			return
		}
	}
	if req.PresharedKey != "" {
		presharedKeyEncrypted, err = encryptWithAgentKey(g.agentKeyManager, agentID, req.PresharedKey)
		if err != nil {
			logger.Error("Failed to encrypt preshared key: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to encrypt preshared key", nil)
			return
		}
	}

	peerID, err := g.insertPeerToDB(ctx, interfaceID, &req, allowedIPs, privateKeyEncrypted, presharedKeyEncrypted)
	if err != nil {
		logger.Error("Database insert failed: %v", err)
		// Check for duplicate key constraint violation
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			respondWithError(w, http.StatusConflict, "a peer with this public key already exists on this interface", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf(`{"error":"database error: %v"}`, err), nil)
		return
	}

	// Lookup parent interface's obfuscation flag so the agent picks the
	// right conf-file directory + userspace tool. AWG interfaces use
	// /etc/amnezia/amneziawg/ + awg-quick / awg syncconf; missing this
	// flag caused peer.add to write to /etc/wireguard/ and the running
	// awg interface never saw the new peer.
	var parentObfEnabled bool
	_ = g.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT COALESCE(obfuscation_enabled, false) FROM wireguard_interfaces WHERE id = $1`,
		interfaceID).Scan(&parentObfEnabled)

	wsPayload := g.buildWebSocketPayload(interfaceName, &req, allowedIPs)
	wsPayload.ObfuscationEnabled = parentObfEnabled
	if err := g.sendAddPeerCommand(ctx, agentID, wsPayload); err != nil {
		// Check if error is due to context timeout
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Error("Command timeout for peer %d - agent may be hung or unreachable", peerID)
			g.rollbackPeerCreation(ctx, peerID)
			respondWithError(w, http.StatusGatewayTimeout, "agent command timeout - peer creation failed", nil)
			return
		}

		g.rollbackPeerCreation(ctx, peerID)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf(`{"error":"failed to add peer to agent: %v"}`, err), nil)
		return
	}

	// Optimistically mark peer as in_config_file=true (will be confirmed by agent response)
	// If agent command fails, response handler in websocket_special_handlers.go will revert this flag
	_, err = g.dbManager.GetDB().ExecContext(ctx, `UPDATE wireguard_peers SET in_config_file = true WHERE id = $1`, peerID)
	if err != nil {
		logger.Error("Failed to set in_config_file=true for peer %d: %v - will be corrected by WireGuard sync", peerID, err)
	}

	logger.Info("Created peer %d on interface %s (agent: %s) by user %s", peerID, interfaceName, agentID, claims.UserID)

	// Check if interface is overlay_providers - if so, automatically activate namespace
	var interfaceRole sql.NullString
	err = g.dbManager.GetDB().QueryRowContext(ctx, `SELECT interface_role FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(&interfaceRole)
	if err == nil && interfaceRole.Valid && interfaceRole.String == "overlay_providers" {
		logger.Info("Interface %s has overlay_providers role - activating namespace for peer %d automatically", interfaceName, peerID)

		// Capture variables for goroutine
		capturedPeerID := peerID
		capturedInterfaceID := interfaceID
		capturedGateway := g

		// Activate namespace in background to not block the response
		go func() {
			activateCtx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
			defer cancel()

			nsManager := NewOverlayNamespaceManager(capturedGateway.dbManager.GetDB, capturedGateway)
			if err := nsManager.ActivatePeerNamespace(activateCtx, capturedPeerID, capturedInterfaceID); err != nil {
				logger.Error("Failed to automatically activate namespace for peer %d: %v", capturedPeerID, err)
			} else {
				logger.Info("Namespace activated automatically for overlay provider peer %d", capturedPeerID)
			}
		}()
	}

	// Rebuild NGINX access control (new peer may affect allowed IPs)
	go g.rebuildWebPKINginx()

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":     true,
		"peer_id":     peerID,
		"message":     "Peer created successfully",
		"tunnel_type": req.TunnelType,
	})
}

// Common placeholder patterns that indicate incomplete configuration
var placeholderPatterns = regexp.MustCompile(`(?i)(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|<.*>|\[.*\])`)

// validateWireGuardKey validates a WireGuard key (public, private, or preshared)
// Returns an error if the key is a placeholder, invalid base64, or wrong length
func validateWireGuardKey(key, keyType string, required bool) error {
	// Check if key is provided when required
	if key == "" {
		if required {
			return fmt.Errorf("%s is required", keyType)
		}
		return nil // Optional key not provided, that's OK
	}

	// Check for placeholder patterns
	if placeholderPatterns.MatchString(key) {
		return fmt.Errorf("%s contains placeholder text - please provide a valid WireGuard key", keyType)
	}

	// Check length (WireGuard keys are 32 bytes = 44 base64 characters with padding)
	if len(key) != 44 {
		return fmt.Errorf("%s must be exactly 44 characters (base64 encoded 32 bytes), got %d", keyType, len(key))
	}

	// Validate base64 encoding and decoded length
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return fmt.Errorf("%s is not valid base64: %v", keyType, err)
	}

	// WireGuard keys must decode to exactly 32 bytes
	if len(decoded) != 32 {
		return fmt.Errorf("%s must decode to 32 bytes, got %d bytes", keyType, len(decoded))
	}

	// Check for all-zeros key (invalid)
	allZeros := true
	for _, b := range decoded {
		if b != 0 {
			allZeros = false
			break
		}
	}
	if allZeros {
		return fmt.Errorf("%s cannot be all zeros - please provide a valid key", keyType)
	}

	return nil
}

// validateAddPeerRequest validates the peer creation request
// isVPNProvider indicates if this is for an overlay_providers interface (VPN exit point)
func (g *Gateway) validateAddPeerRequest(req *AddPeerRequest, isVPNProvider bool) error {
	// Validate public key (always required)
	if err := validateWireGuardKey(req.PublicKey, "public_key", true); err != nil {
		return err
	}

	// Validate private key if provided (used for config download/QR generation)
	if err := validateWireGuardKey(req.PrivateKey, "private_key", false); err != nil {
		return err
	}

	// VPN Provider peers (exit points) have different requirements:
	// - wg_interface_ip is optional (tunnel IP from provider's .conf)
	// - tunnel_type is not used (always full tunnel for exit routing)
	// - endpoint is REQUIRED (provider's server address)
	if isVPNProvider {
		if req.Endpoint == "" {
			return fmt.Errorf("endpoint is required for VPN provider peers")
		}
		// Don't require wg_interface_ip, tunnel_type, or networks for provider peers
	} else {
		// Regular client peers require wg_interface_ip and tunnel_type
		if req.WgInterfaceIP == "" {
			return fmt.Errorf("wg_interface_ip is required")
		}

		if req.TunnelType != "full" && req.TunnelType != "split" {
			return fmt.Errorf("tunnel_type must be 'full' or 'split'")
		}

		if req.TunnelType == "split" {
			if req.ServerNetworks == "" && req.PeerNetworks == "" {
				return fmt.Errorf("server_networks or peer_networks required for split tunnel")
			}
		}
	}

	// Validate preshared key if provided
	if err := validateWireGuardKey(req.PresharedKey, "preshared_key", false); err != nil {
		return err
	}

	// Validate endpoint format for VPN providers
	if isVPNProvider && req.Endpoint != "" {
		// Basic endpoint format validation: should be host:port or [ipv6]:port
		if !strings.Contains(req.Endpoint, ":") {
			return fmt.Errorf("endpoint must include port (e.g., 'vpn.example.com:51820' or '1.2.3.4:51820')")
		}
	}

	// Validate peer name doesn't contain problematic characters
	if req.PeerName != "" {
		if strings.ContainsAny(req.PeerName, "<>\"'\\;&|`$(){}[]") {
			return fmt.Errorf("peer_name contains invalid characters")
		}
		if placeholderPatterns.MatchString(req.PeerName) {
			return fmt.Errorf("peer_name appears to be a placeholder - please provide a meaningful name")
		}
	}

	return nil
}

// getInterfaceAgentInfo retrieves agent ID and interface name for an interface
func (g *Gateway) getInterfaceAgentInfo(ctx context.Context, interfaceID int) (string, string, error) {
	var agentID, interfaceName string
	query := `SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1`

	err := g.dbManager.GetDB().QueryRowContext(ctx, query, interfaceID).Scan(&agentID, &interfaceName)
	if err != nil {
		return "", "", fmt.Errorf("interface not found")
	}

	return agentID, interfaceName, nil
}

// buildAllowedIPs constructs the AllowedIPs list for SERVER config (peer's VPN IPs)
func (g *Gateway) buildAllowedIPs(req *AddPeerRequest) []string {
	// Server-side AllowedIPs = Peer's VPN IP addresses (what traffic to route to this peer)
	var allowedIPs []string

	if req.WgInterfaceIP != "" {
		allowedIPs = append(allowedIPs, req.WgInterfaceIP)
	}

	if req.WgInterfaceIPv6 != "" {
		allowedIPs = append(allowedIPs, req.WgInterfaceIPv6)
	}

	return allowedIPs
}

// insertPeerToDB inserts peer into database (ONLY gateway writes to DB)
func (g *Gateway) insertPeerToDB(ctx context.Context, interfaceID int, req *AddPeerRequest, allowedIPs []string, privateKeyEncrypted, presharedKeyEncrypted string) (int, error) {
	query := `
		INSERT INTO wireguard_peers (
			interface_id, peer_name, peer_type, public_key, private_key_encrypted, wg_interface_ip,
			allowed_ips, server_networks, peer_networks, endpoint,
			persistent_keepalive, preshared_key_encrypted, user_id,
			provider_country_code, provider_city, overlay_autostart, routing_policy, expires_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, NOW(), NOW())
		RETURNING id
	`

	// Check if this is an overlay_providers interface (VPN exit point)
	var interfaceRole sql.NullString
	_ = g.dbManager.GetDB().QueryRowContext(ctx, `SELECT interface_role FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(&interfaceRole)
	isVPNProvider := interfaceRole.Valid && interfaceRole.String == "overlay_providers"

	var allowedIPsStr string
	var wgInterfaceIP interface{}

	if isVPNProvider {
		// VPN Provider peers:
		// - wg_interface_ip = tunnel address from Mullvad (e.g., 10.72.202.193/32) -> becomes [Interface] Address
		// - allowed_ips = 0.0.0.0/0,::/0 -> becomes [Peer] AllowedIPs (route all traffic)
		allowedIPsStr = "0.0.0.0/0,::/0"

		// Build the tunnel address from WgInterfaceIP and WgInterfaceIPv6
		tunnelAddrs := []string{}
		if req.WgInterfaceIP != "" {
			tunnelAddrs = append(tunnelAddrs, req.WgInterfaceIP)
		}
		if req.WgInterfaceIPv6 != "" {
			tunnelAddrs = append(tunnelAddrs, req.WgInterfaceIPv6)
		}
		if len(tunnelAddrs) > 0 {
			wgInterfaceIP = strings.Join(tunnelAddrs, ",")
		} else {
			// Fallback: copy tunnel IP from existing peer in same interface (all VPN provider peers share same tunnel IP)
			var existingTunnelIP sql.NullString
			_ = g.dbManager.GetDB().QueryRowContext(ctx,
				`SELECT wg_interface_ip FROM wireguard_peers WHERE interface_id = $1 AND wg_interface_ip IS NOT NULL AND wg_interface_ip != '' LIMIT 1`,
				interfaceID).Scan(&existingTunnelIP)
			if existingTunnelIP.Valid && existingTunnelIP.String != "" {
				wgInterfaceIP = existingTunnelIP.String
			} else {
				wgInterfaceIP = nil
			}
		}
	} else {
		// Regular peers: allowed_ips = peer's VPN IP addresses
		// For overlay_client peers: wg_interface_ip = client's VPN IP (needed for routing)
		// For other peers: wg_interface_ip = NULL

		// Check if this is an overlay_client interface
		isOverlayClient := interfaceRole.Valid && interfaceRole.String == "overlay_clients"

		if isOverlayClient && req.WgInterfaceIP != "" {
			// Overlay client peers need wg_interface_ip for routing setup
			wgInterfaceIP = req.WgInterfaceIP
		} else {
			wgInterfaceIP = nil
		}

		finalAllowedIPs := []string{}
		if req.WgInterfaceIP != "" {
			finalAllowedIPs = append(finalAllowedIPs, req.WgInterfaceIP)
		}
		if req.WgInterfaceIPv6 != "" {
			finalAllowedIPs = append(finalAllowedIPs, req.WgInterfaceIPv6)
		}

		// Add other allowed IPs (networks, etc.) but skip duplicates
		for _, ip := range allowedIPs {
			isDuplicate := false
			if req.WgInterfaceIP != "" && ip == req.WgInterfaceIP {
				isDuplicate = true
			}
			if req.WgInterfaceIPv6 != "" && ip == req.WgInterfaceIPv6 {
				isDuplicate = true
			}
			if !isDuplicate {
				finalAllowedIPs = append(finalAllowedIPs, ip)
			}
		}
		allowedIPsStr = strings.Join(finalAllowedIPs, ",")
	}

	// Handle user_id - use NULL if not provided or empty string
	var userIDValue interface{}
	if req.UserID != nil && *req.UserID != "" {
		userIDValue = *req.UserID
	} else {
		userIDValue = nil
	}

	// Handle provider fields - use NULL if empty
	var providerCountryCode, providerCity interface{}
	if req.ProviderCountryCode != "" {
		providerCountryCode = req.ProviderCountryCode
	}
	if req.ProviderCity != "" {
		providerCity = req.ProviderCity
	}

	// Handle overlay_autostart - default to true if not provided
	overlayAutostart := true
	if req.OverlayAutostart != nil {
		overlayAutostart = *req.OverlayAutostart
	}

	// Handle routing_policy - use NULL if empty
	var routingPolicy interface{}
	if req.RoutingPolicy != "" {
		routingPolicy = req.RoutingPolicy
	}

	// Handle server_networks for split-tunnel configuration
	// For overlay_clients: server_networks = client-side AllowedIPs (which networks go through VPN exit)
	// For other interfaces: server_networks = networks behind server (peer's AllowedIPs)
	// Note: bypass_networks (separate field) = server-side IP rules for direct routing
	var serverNetworksValue interface{}
	if req.ServerNetworks != "" {
		serverNetworksValue = req.ServerNetworks
	}

	// Endpoint is only meaningful on the SERVER-side [Peer] block for
	// overlay_providers interfaces, where the gateway acts as a CLIENT
	// connecting outward to an external VPN provider. For every other role
	// (overlay_clients, server, etc.) the server should wait for the peer
	// to initiate — and the kernel auto-learns the peer's endpoint from
	// the first valid handshake. Persisting the server's own FQDN as the
	// peer endpoint (which the UI did) created a self-loop where the
	// kernel sent handshakes to its own IPv6 and dropped them.
	endpointValue := req.Endpoint
	if !isVPNProvider {
		endpointValue = ""
	}

	var peerID int
	err := g.dbManager.GetDB().QueryRowContext(ctx, query,
		interfaceID,
		req.PeerName,
		req.PeerType,
		req.PublicKey,
		privateKeyEncrypted, // Encrypted before calling this function
		wgInterfaceIP,       // Combined IPv4,IPv6
		allowedIPsStr,
		serverNetworksValue, // server_networks for split-tunnel (client AllowedIPs)
		req.PeerNetworks,
		endpointValue,
		req.PersistentKeepalive,
		presharedKeyEncrypted, // Encrypted before calling this function
		userIDValue,
		providerCountryCode,
		providerCity,
		overlayAutostart,
		routingPolicy,
		req.ExpiresAt, // NULL = permanent, set = TTL
	).Scan(&peerID)

	if err != nil {
		return 0, err
	}

	// Insert bypass networks ONLY for overlay_clients interfaces
	// bypass_networks = server-side IP rules for direct routing (traffic NOT going through VPN exit)
	// server_networks is now stored in wireguard_peers.server_networks field (already done above)
	isOverlayClient := interfaceRole.Valid && interfaceRole.String == "overlay_clients"
	if isOverlayClient && req.BypassNetworks != "" {
		networks := strings.Split(req.BypassNetworks, ",")
		for _, network := range networks {
			network = strings.TrimSpace(network)
			if network == "" {
				continue
			}
			_, err := g.dbManager.GetDB().ExecContext(ctx,
				`INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority) VALUES ($1, $2, true, 100)
				 ON CONFLICT (peer_id, network) DO NOTHING`,
				peerID, network)
			if err != nil {
				logger.Error("Failed to insert bypass network %s for peer %d: %v", network, peerID, err)
			}
		}
	}

	// Insert peer routing rule if routing policy provided (for overlay_clients interfaces)
	if req.RoutingPolicy != "" {
		var roundRobinRegion, roundRobinInterval interface{}
		if req.RoundRobinRegion != "" {
			roundRobinRegion = req.RoundRobinRegion
		}
		if req.RoundRobinInterval > 0 {
			roundRobinInterval = req.RoundRobinInterval
		}

		_, err := g.dbManager.GetDB().ExecContext(ctx,
			`INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, round_robin_region, round_robin_interval_seconds, enabled)
			 VALUES ($1, $2, $3, $4, $5, true)
			 ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
			 DO UPDATE SET routing_policy = EXCLUDED.routing_policy, round_robin_region = EXCLUDED.round_robin_region, round_robin_interval_seconds = EXCLUDED.round_robin_interval_seconds`,
			interfaceID, peerID, req.RoutingPolicy, roundRobinRegion, roundRobinInterval)
		if err != nil {
			logger.Error("Failed to insert peer routing rule for peer %d: %v", peerID, err)
		}
	}

	return peerID, nil
}

// buildWebSocketPayload creates the WebSocket command payload for agent
func (g *Gateway) buildWebSocketPayload(interfaceName string, req *AddPeerRequest, allowedIPs []string) AddPeerWebSocketPayload {
	// Combine IPv4 and IPv6 for agent (agent expects single wg_interface_ip field)
	wgInterfaceIP := req.WgInterfaceIP
	if req.WgInterfaceIPv6 != "" {
		if wgInterfaceIP != "" {
			wgInterfaceIP = wgInterfaceIP + "," + req.WgInterfaceIPv6
		} else {
			wgInterfaceIP = req.WgInterfaceIPv6
		}
	}

	return AddPeerWebSocketPayload{
		InterfaceName:       interfaceName,
		PublicKey:           req.PublicKey,
		WgInterfaceIP:       wgInterfaceIP,
		AllowedIPs:          allowedIPs,
		Endpoint:            req.Endpoint,
		PersistentKeepalive: req.PersistentKeepalive,
		PresharedKey:        req.PresharedKey,
	}
}

// sendAddPeerCommand sends the add_peer command to agent via WebSocket
func (g *Gateway) sendAddPeerCommand(ctx context.Context, agentID string, payload AddPeerWebSocketPayload) error {
	// Get agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		return fmt.Errorf("agent %s not connected", agentID)
	}

	// Convert payload to map for WebSocket message
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	var payloadMap map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
		return fmt.Errorf("failed to convert payload: %w", err)
	}

	// Generate request ID for tracking
	requestID := generateRequestID()

	// Send command directly via WebSocket (old format that agent understands)
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "peer.add",
			"args":    payloadMap,
		},
		RequestID: requestID,
	}

	if err := agent.SendMessage(message); err != nil {
		return fmt.Errorf("failed to send WebSocket message: %w", err)
	}

	logger.Info("Sent peer.add command to agent %s (request_id: %s, interface: %s, public_key: %s)",
		agentID, requestID[:8], payload.InterfaceName, payload.PublicKey[:12])

	return nil
}

// waitForCommandCompletion waits for command to complete with success
func (g *Gateway) waitForCommandCompletion(ctx context.Context, cmd *Command) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	timeout := time.After(30 * time.Second)

	for {
		select {
		case <-timeout:
			return fmt.Errorf("command timeout")
		case <-ticker.C:
			currentCmd, err := g.commandTracker.GetCommand(cmd.ID)
			if err != nil {
				return fmt.Errorf("failed to get command status: %w", err)
			}
			if currentCmd.State == CommandStateSuccess {
				return nil
			}
			if currentCmd.State == CommandStateFailed || currentCmd.State == CommandStateTimedOut {
				return fmt.Errorf("command failed with status: %s", currentCmd.State)
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// rollbackPeerCreation deletes peer from DB if agent command failed
func (g *Gateway) rollbackPeerCreation(ctx context.Context, peerID int) {
	_, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).DeletePeer(ctx, peerID)
	if err != nil {
		logger.Error("Failed to rollback peer creation (peer_id=%d): %v", peerID, err)
	} else {
		logger.Info("Rolled back peer creation (peer_id=%d) due to agent command failure", peerID)
	}
}

// RegisterPeerCreationRoutes registers the peer creation API route
func (g *Gateway) RegisterPeerCreationRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/interfaces/{id}/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAddPeerToInterface))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id}/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAddPeerToInterface))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/interfaces/{id}/next-free-ip",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetNextFreeIP))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id}/next-free-ip",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetNextFreeIP))))).Methods("GET", "OPTIONS")

	logger.Info("Registered peer creation API routes")
}

// HandleGetNextFreeIP returns the next available IPv4 and IPv6 addresses for an interface
func (g *Gateway) HandleGetNextFreeIP(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	// Get interface address (contains both IPv4 and IPv6)
	var address string
	err = g.dbManager.GetDB().QueryRowContext(r.Context(), `
		SELECT address FROM wireguard_interfaces WHERE id = $1
	`, interfaceID).Scan(&address)

	if err != nil {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	// Parse address - format: "10.100.110.254/24,fd42:42:42::1/64"
	addresses := strings.Split(address, ",")
	var interfaceIP, interfaceIPv6 string
	for _, addr := range addresses {
		addr = strings.TrimSpace(addr)
		if strings.Contains(addr, ":") {
			interfaceIPv6 = addr
		} else {
			interfaceIP = addr
		}
	}

	// Get all used IPs for this interface from allowed_ips column (populated by agent sync)
	rows, err := g.dbManager.GetDB().QueryContext(r.Context(), `
		SELECT allowed_ips FROM wireguard_peers WHERE interface_id = $1 AND allowed_ips IS NOT NULL AND allowed_ips != ''
	`, interfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}
	defer rows.Close()

	usedIPs := make(map[string]bool)
	usedIPv6s := make(map[string]bool)

	for rows.Next() {
		var allowedIPs string
		_ = rows.Scan(&allowedIPs)
		// allowed_ips contains comma-separated IPs: "10.100.110.2/32, fd42:42:42::2/128"
		ips := strings.Split(allowedIPs, ",")
		for _, singleIP := range ips {
			singleIP = strings.TrimSpace(singleIP)
			if singleIP == "" {
				continue
			}
			ipWithoutCIDR := strings.Split(singleIP, "/")[0]
			if strings.Contains(ipWithoutCIDR, ":") {
				usedIPv6s[ipWithoutCIDR] = true
			} else {
				usedIPs[ipWithoutCIDR] = true
			}
		}
	}

	nextIPv4 := findNextFreeIPv4(interfaceIP, usedIPs)
	nextIPv6 := findNextFreeIPv6(interfaceIPv6, usedIPv6s)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"ipv4": nextIPv4,
		"ipv6": nextIPv6,
	})
}

// findNextFreeIPv4 finds the next available IPv4 address in the subnet
func findNextFreeIPv4(interfaceIP string, usedIPs map[string]bool) string {
	if interfaceIP == "" {
		return ""
	}

	parts := strings.Split(strings.Split(interfaceIP, "/")[0], ".")
	if len(parts) != 4 {
		return ""
	}

	baseIP := fmt.Sprintf("%s.%s.%s", parts[0], parts[1], parts[2])

	for i := 2; i < 254; i++ {
		testIP := fmt.Sprintf("%s.%d", baseIP, i)
		if !usedIPs[testIP] {
			return testIP + "/32"
		}
	}

	return ""
}

// findNextFreeIPv6 finds the next available IPv6 address in the subnet
func findNextFreeIPv6(interfaceIPv6 string, usedIPv6s map[string]bool) string {
	if interfaceIPv6 == "" {
		return ""
	}

	prefix := strings.Split(strings.Split(interfaceIPv6, "/")[0], "::")[0]

	for i := 2; i < 1000; i++ {
		testIP := fmt.Sprintf("%s::%x", prefix, i)
		if !usedIPv6s[testIP] {
			return testIP + "/128"
		}
	}

	return ""
}
