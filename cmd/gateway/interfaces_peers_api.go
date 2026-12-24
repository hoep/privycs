package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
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
	ExcludedNetworks   string     `json:"excluded_networks,omitempty"`    // Comma-separated CIDRs excluded from the overlay (client-side exclude)
	RoutingPolicy      string     `json:"routing_policy,omitempty"`       // manual, geo, lowest_latency, round_robin
	RoundRobinRegion   string     `json:"round_robin_region,omitempty"`   // europe, americas, asia, oceania, africa, all
	RoundRobinInterval int        `json:"round_robin_interval,omitempty"` // Interval in seconds for round_robin rotation
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`           // null = permanent, ISO8601 = TTL
	// ObfuscationOverrides are the peer's own AmneziaWG Jc/Jmin/Jmax values
	// (only on an obfuscated interface); without them the interface's apply.
	ObfuscationOverrides json.RawMessage `json:"obfuscation_overrides,omitempty"`
	DNSOnly              *bool           `json:"dns_only,omitempty"` // true = exit used only for DNS routing rules, excluded from overlay routing (geo/latency/round-robin/failover)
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
	// A managed twin clone is written only by the twin engine. A peer added
	// to it directly could then be neither edited nor deleted (both refuse
	// on a clone) and existed nowhere on the source.
	if !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", interfaceID) {
		return
	}

	var req AddPeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode peer request: %v", err)
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err), nil)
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
	interfaceRoleForValidation, _ = repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceRoleRaw(ctx, interfaceID)
	isVPNProvider := interfaceRoleForValidation.Valid && interfaceRoleForValidation.String == "overlay_providers"

	if err := g.validateAddPeerRequest(&req, isVPNProvider); err != nil {
		logger.Error("Validation failed: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Sustainable guard against silent key generation: an overlay-provider exit MUST carry
	// its own PrivateKey (the [Interface] PrivateKey from the imported .conf). If it arrives
	// empty the agent would silently mint a throwaway keypair the upstream (e.g. a FRITZ!Box)
	// does not know -> handshake never completes and the exit looks "up" but is dead. Fail
	// loud here instead of creating a broken exit. See project_add_exit_point_drops_imported_keys.
	if isVPNProvider && req.PrivateKey == "" {
		logger.Error("Rejected exit-point create on interface %d: empty private_key (broken .conf upload?)", interfaceID)
		respondWithError(w, http.StatusBadRequest,
			`{"error":"exit point requires the [Interface] PrivateKey from the imported WireGuard config; none was provided - re-upload a valid .conf"}`, nil)
		return
	}

	agentID, interfaceName, err := g.getInterfaceAgentInfo(ctx, interfaceID)
	if err != nil {
		logger.Error("Interface not found: %v", err)
		respondWithError(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	// An exit's name becomes its WireGuard interface and its config file
	// /etc/wireguard/<name>.conf on the agent (written with sudo). Over 15
	// characters wg-quick refuses it (create still reported success), and the
	// name of an existing interface overwrote that interface's config.
	if isVPNProvider {
		if len(req.PeerName) > 15 {
			respondWithError(w, http.StatusBadRequest, `{"error":"exit names may have at most 15 characters (they become the WireGuard interface name)"}`, nil)
			return
		}
		var taken bool
		if err := g.dbManager.GetDB().QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM wireguard_interfaces WHERE agent_id = $1 AND interface_name = $2)
			    OR EXISTS (SELECT 1 FROM wireguard_peers wp JOIN wireguard_interfaces wi ON wi.id = wp.interface_id
			               WHERE wi.agent_id = $1 AND wi.interface_role = 'overlay_providers' AND wp.peer_name = $2)`,
			agentID, req.PeerName).Scan(&taken); err != nil || taken {
			respondWithError(w, http.StatusConflict, `{"error":"an interface or exit with this name already exists on this site"}`, nil)
			return
		}
	}

	if !isVPNProvider {
		if err := g.checkNewPeerAddresses(ctx, interfaceID, interfaceRoleForValidation.String, &req); err != nil {
			var input wgPeerInputError
			if errors.As(err, &input) {
				respondWithError(w, http.StatusBadRequest, err.Error(), nil)
				return
			}
			logger.Error("Failed to check the addresses of the new peer: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to check the peer's addresses", nil)
			return
		}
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

	// DNS-only exits are flagged so the overlay routing selector (geo, latency,
	// round-robin, failover) skips them; they stay usable by DNS routing
	// policies. Set after insert -- mirrors the edit path's separate update.
	if req.DNSOnly != nil && *req.DNSOnly {
		if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetPeerDNSOnly(ctx, peerID, true); err != nil {
			logger.Error("Failed to set dns_only=true for new peer %d: %v", peerID, err)
		}
	}

	// Lookup parent interface's obfuscation flag so the agent picks the
	// right conf-file directory + userspace tool. AWG interfaces use
	// /etc/amnezia/amneziawg/ + awg-quick / awg syncconf; missing this
	// flag caused peer.add to write to /etc/wireguard/ and the running
	// awg interface never saw the new peer.
	parentObfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, interfaceID)

	if parentObfEnabled && len(req.ObfuscationOverrides) > 0 && !services.IsObfuscationOverrideClear(string(req.ObfuscationOverrides)) {
		if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetPeerObfuscationOverrides(ctx, peerID, req.ObfuscationOverrides); err != nil {
			logger.Error("Failed to store the obfuscation values of new peer %d: %v", peerID, err)
		}
	}

	wsPayload := g.buildWebSocketPayload(interfaceName, &req, allowedIPs)
	wsPayload.ObfuscationEnabled = parentObfEnabled
	if !peerEndpointApplies(interfaceRoleForValidation.String) {
		wsPayload.Endpoint = ""
	}

	// Optimistically mark the peer as in_config_file BEFORE dispatching; the agent's
	// outcome corrects it. The ordering is load-bearing now that the dispatch is
	// tracked and synchronous: a fast agent-side failure runs finalizeTrackedPeerAdd
	// (which clears the flag) inline, so writing the flag AFTER the dispatch would
	// overwrite that revert and leave a peer the agent rejected marked as applied --
	// the exact lie this migration exists to close. On a dispatch error below,
	// rollbackPeerCreation removes the row entirely.
	if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetPeerInConfigFile(ctx, peerID, true); err != nil {
		logger.Error("Failed to set in_config_file=true for peer %d: %v - will be corrected by WireGuard sync", peerID, err)
	}

	outcome, ok := g.deployNewPeer(ctx, w, isVPNProvider, peerID, interfaceID, agentID, interfaceName, wsPayload)
	if !ok {
		return
	}

	logger.Info("Created peer %d on interface %s (agent: %s) by user %s", peerID, interfaceName, agentID, claims.UserID)

	// Rebuild NGINX access control (new peer may affect allowed IPs)
	go g.refreshWebPKINginx()

	resp := map[string]interface{}{
		"success":     true,
		"peer_id":     peerID,
		"message":     "Peer created successfully",
		"tunnel_type": req.TunnelType,
		"applied":     outcome.applied,
	}
	if !outcome.applied {
		resp["message"] = "Peer saved"
		resp["warning"] = outcome.warning
		resp["pending"] = outcome.pending
	}
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, resp)
}

// deployNewPeer brings a new peer to its site. ok is false when it was rolled
// back and the request has been answered.
func (g *Gateway) deployNewPeer(ctx context.Context, w http.ResponseWriter, isExit bool, peerID, interfaceID int, agentID, interfaceName string, wsPayload AddPeerWebSocketPayload) (outcome peerAddOutcome, ok bool) {
	if isExit {
		if g.GetAgentByID(agentID) == nil {
			g.rollbackPeerCreation(ctx, peerID, interfaceID, agentID, interfaceName, wsPayload.PublicKey, false)
			respondSiteOffline(w)
			return peerAddOutcome{}, false
		}
		return g.startNewExit(peerID, interfaceID), true
	}

	addCmd, err := g.dispatchAddPeerCommand(ctx, agentID, peerID, wsPayload)
	if err != nil {
		// Only errPeerNeverDispatched proves the peer never reached the agent. Any
		// other failure (a dead WebSocket write, a timeout) leaves it UNKNOWN
		// whether the peer was applied to the live interface, so the rollback has
		// to reach out to the agent instead of just dropping the row.
		mayBeOnAgent := !errors.Is(err, errPeerNeverDispatched)

		// Check if error is due to context timeout
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Error("Command timeout for peer %d - agent may be hung or unreachable", peerID)
			g.rollbackPeerCreation(ctx, peerID, interfaceID, agentID, interfaceName, wsPayload.PublicKey, mayBeOnAgent)
			respondWithError(w, http.StatusGatewayTimeout, "agent command timeout - peer creation failed", nil)
			return peerAddOutcome{}, false
		}

		g.rollbackPeerCreation(ctx, peerID, interfaceID, agentID, interfaceName, wsPayload.PublicKey, mayBeOnAgent)
		if isAgentOffline(err) {
			respondSiteOffline(w)
			return peerAddOutcome{}, false
		}
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("failed to add peer to agent: %v", err), nil)
		return peerAddOutcome{}, false
	}
	return waitPeerAddOutcome(addCmd, peerAddConfirmWait), true
}

// startNewExit starts a new exit in its namespace. The interface an exit is
// listed under has no config on the site (each exit has its own), so there is
// no peer to add to it. It keeps running after the response: the request's
// context ends with it.
func (g *Gateway) startNewExit(peerID, interfaceID int) peerAddOutcome {
	done := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		err := NewOverlayNamespaceManager(g.dbManager.GetDB, g).ActivatePeerNamespace(ctx, peerID, interfaceID)
		if err != nil {
			logger.Error("Failed to start new exit (peer %d): %v", peerID, err)
		} else {
			logger.Info("New exit (peer %d) started", peerID)
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			return peerAddOutcome{warning: "The exit is saved, but the site could not start it: " + err.Error()}
		}
		return peerAddOutcome{applied: true}
	case <-time.After(peerAddConfirmWait):
		return peerAddOutcome{pending: true, warning: "The exit is saved; the site is still starting it."}
	}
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

	// Check for placeholder patterns. A key that decodes to 32 bytes is no
	// placeholder: "xxx" or "todo" turn up by chance in about one of 800 keys.
	if raw, err := base64.StdEncoding.DecodeString(key); (err != nil || len(raw) != 32) && placeholderPatterns.MatchString(key) {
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

	// Validate peer name doesn't contain problematic characters (extracted to
	// services; same plain error messages).
	if req.PeerName != "" {
		if ve := services.ValidatePeerNameChars(req.PeerName); ve != nil {
			return fmt.Errorf("%s", ve.Msg)
		}
	}

	return nil
}

// getInterfaceAgentInfo retrieves agent ID and interface name for an interface
func (g *Gateway) getInterfaceAgentInfo(ctx context.Context, interfaceID int) (string, string, error) {
	agentID, interfaceName, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceAgentAndName(ctx, interfaceID)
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

	// The networks behind the peer: without them the site neither accepts
	// packets from there nor sends any there.
	return append(allowedIPs, withoutWGEntries(splitCommaList(req.PeerNetworks), allowedIPs)...)
}

// checkNewPeerAddresses checks and normalizes the addresses of a new client or
// router peer and the networks behind it.
func (g *Gateway) checkNewPeerAddresses(ctx context.Context, interfaceID int, role string, req *AddPeerRequest) error {
	db := g.dbManager.GetDB()
	address, err := repository.NewWireGuardSQL(db).GetInterfaceAddress(ctx, interfaceID)
	if err != nil {
		return err
	}
	for _, field := range []*string{&req.WgInterfaceIP, &req.WgInterfaceIPv6} {
		hosts, err := normalizeWGPeerHosts(splitCommaList(*field), address.String, role)
		if err != nil {
			return wgPeerInputError{err}
		}
		*field = strings.Join(hosts, ",")
	}
	networks, err := normalizeWGPeerNetworks(req.PeerNetworks, address.String)
	if err != nil {
		return wgPeerInputError{err}
	}
	req.PeerNetworks = strings.Join(networks, ", ")
	return checkWGPeerEntriesFree(ctx, db, interfaceID, 0, append(splitCommaList(req.WgInterfaceIP+","+req.WgInterfaceIPv6), networks...))
}

// insertPeerToDB inserts peer into database (ONLY gateway writes to DB)
func (g *Gateway) insertPeerToDB(ctx context.Context, interfaceID int, req *AddPeerRequest, allowedIPs []string, privateKeyEncrypted, presharedKeyEncrypted string) (int, error) {
	// Check if this is an overlay_providers interface (VPN exit point)
	var interfaceRole sql.NullString
	interfaceRole, _ = repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceRoleRaw(ctx, interfaceID)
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
			_ = repository.NewWireGuardSQL(g.dbManager.GetDB()).GetExistingTunnelIPRow(ctx, interfaceID).Scan(&existingTunnelIP)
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
	// connecting outward to an external VPN provider, and for a router on a
	// routing interface. For every other role (overlay_clients, server, etc.) the server should wait for the peer
	// to initiate — and the kernel auto-learns the peer's endpoint from
	// the first valid handshake. Persisting the server's own FQDN as the
	// peer endpoint (which the UI did) created a self-loop where the
	// kernel sent handshakes to its own IPv6 and dropped them.
	endpointValue := req.Endpoint
	if !peerEndpointApplies(interfaceRole.String) {
		endpointValue = ""
	}

	var peerID int
	err := repository.NewWireGuardSQL(g.dbManager.GetDB()).InsertPeerReturningIDRow(ctx,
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
			err := repository.NewWireGuardSQL(g.dbManager.GetDB()).InsertPeerBypassNetworkBasic(ctx, peerID, network)
			if err != nil {
				logger.Error("Failed to insert bypass network %s for peer %d: %v", network, peerID, err)
			}
		}
	}

	// Insert excluded networks ONLY for overlay_clients interfaces.
	// excluded_networks share the peer_bypass_networks table with bypass
	// networks, differentiated by network_type='excluded'. They represent
	// client-side excluded CIDRs (kept OUT of the overlay tunnel), the
	// counterpart to bypass networks (network_type='bypass').
	if isOverlayClient && req.ExcludedNetworks != "" {
		networks := strings.Split(req.ExcludedNetworks, ",")
		for _, network := range networks {
			network = strings.TrimSpace(network)
			if network == "" {
				continue
			}
			err := repository.NewWireGuardSQL(g.dbManager.GetDB()).InsertPeerBypassNetwork(ctx, peerID, network, "excluded")
			if err != nil {
				logger.Error("Failed to insert excluded network %s for peer %d: %v", network, peerID, err)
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

		err := repository.NewWireGuardSQL(g.dbManager.GetDB()).InsertPeerRoutingRuleOnCreate(ctx, interfaceID, peerID, req.RoutingPolicy, roundRobinRegion, roundRobinInterval)
		if err != nil {
			logger.Error("Failed to insert peer routing rule for peer %d: %v", peerID, err)
		}
	}

	return peerID, nil
}

// peerEndpointApplies reports whether the site is to open connections to the
// peers of an interface with this role itself.
func peerEndpointApplies(role string) bool {
	return role == "overlay_providers" || role == "routing"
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

// errPeerNeverDispatched marks the add_peer failures that happened BEFORE the
// command was put on the wire: the agent was not connected, or the payload
// could not be marshalled. In those cases -- and ONLY in those cases -- the
// peer provably cannot exist on the agent, so the rollback may simply delete
// the database row.
//
// A failure of the WebSocket write itself is deliberately NOT wrapped: once
// SendMessage has been entered, the frame may or may not have reached the
// agent, and a rollback must not guess. See rollbackPeerCreation.
var errPeerNeverDispatched = errors.New("add_peer command was never dispatched to the agent")

// sendAddPeerCommand dispatches the peer.add command to the agent on the TRACKED
// path, replacing the fire-and-forget agent.SendMessage this function used to do.
//
// WHY THIS ONE MATTERS MOST: peer.add was the ORIGINAL fire-and-forget hole. Its
// own comments worried about it in writing -- errPeerNeverDispatched exists
// solely to mark the failures that provably happened BEFORE the frame left the
// gateway, precisely because a plain SendMessage error could not distinguish
// "never sent" from "the socket died with the frame on the wire". A tracked
// command persists a `commands` row before dispatch, so the attempt is recorded
// either way and the outcome (acknowledged / success / failed / timed_out)
// becomes a real, visible verdict instead of a guess.
//
// THE ROLLBACK CONTRACT IS PRESERVED, AND SHARPENED. Every error
// DispatchTrackedCommand can return is a provably-never-dispatched error:
//
//   - ErrCommandTypeNotTracked: refused before anything is persisted or sent.
//   - a persistence failure: nothing is sent (the dispatch is not even attempted).
//   - ErrAgentNotFound: the agent is not connected; dispatchCommandToAgent
//     refuses before touching the wire.
//   - a message-marshal failure: refused before the wire.
//
// So every one of them is wrapped with errPeerNeverDispatched, and the caller's
// mayBeOnAgent computation stays correct -- in fact it is now correct for the
// right reason, rather than by the accident of SendMessage's error being
// ambiguous. The ambiguous case is gone: once the command is persisted and
// handed to the agent's command channel, its fate is reported by the tracker
// rather than guessed at by an error return.
//
// peer.add is deliberately NOT DLQ-retryable (dlqRollbackOwnedCommandTypes): the
// compensating rollback below already owns the failure, and a retry firing later
// would push a peer back onto the interface after its row was deleted. Rollback
// wins; tracking adds the record and the outcome, not a second recovery
// mechanism.
//
// The payload keys are unchanged: AddPeerWebSocketPayload's JSON is passed
// through verbatim, which is exactly what addPeerToInterface reads (the tracked
// bridge hands Payload straight to the legacy handler as its args).
// peerID is stamped into the command metadata so finalizeTrackedPeerAdd can
// correlate the agent's outcome back to the row whose in_config_file flag the
// caller optimistically set.
func (g *Gateway) sendAddPeerCommand(ctx context.Context, agentID string, peerID int, payload AddPeerWebSocketPayload) error {
	_, err := g.dispatchAddPeerCommand(ctx, agentID, peerID, payload)
	return err
}

// dispatchAddPeerCommand is sendAddPeerCommand returning the tracked command,
// so a caller can wait for the site's outcome.
func (g *Gateway) dispatchAddPeerCommand(ctx context.Context, agentID string, peerID int, payload AddPeerWebSocketPayload) (*Command, error) {
	// Convert payload to map: the tracked payload must carry the same keys the
	// legacy args map did, so the agent handler reads an identical shape.
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %v: %w", err, errPeerNeverDispatched)
	}

	var payloadMap map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
		return nil, fmt.Errorf("failed to convert payload: %v: %w", err, errPeerNeverDispatched)
	}

	cmd, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypePeerAdd,
		Payload:     CommandPayload(payloadMap),
		AgentID:     agentID,
		// users.id, not the e-mail: initiated_by_user_id has a foreign key.
		UserID:   commandInitiatorIDFromContext(ctx),
		Username: g.peerAddActor(ctx),
	})
	if err != nil {
		// Every DispatchTrackedCommand error path refuses BEFORE the wire, so the
		// peer provably never reached the agent. Marking that explicitly is what
		// lets rollbackPeerCreation simply delete the row instead of reaching out
		// to the agent to find out.
		// BOTH errors are wrapped: errPeerNeverDispatched drives the rollback's
		// mayBeOnAgent decision, and the underlying error must stay in the chain so
		// the caller's errors.Is(err, context.DeadlineExceeded) check -- which
		// distinguishes a 504 from a 500 -- keeps working.
		return nil, fmt.Errorf("failed to dispatch tracked peer.add to agent %s: %w: %w",
			agentID, err, errPeerNeverDispatched)
	}

	cmd.Metadata["peer_id"] = peerID

	logger.Info("Sent tracked peer.add command to agent %s (command_id: %s, interface: %s, public_key: %s)",
		agentID, cmd.ID, payload.InterfaceName, payload.PublicKey[:12])

	return cmd, nil
}

// peerAddActor resolves the acting user for a tracked peer.add. Command.Validate
// requires a non-empty user id AND username, so this never returns "".
func (g *Gateway) peerAddActor(ctx context.Context) string {
	if email, ok := ctx.Value(ctxKeyUserEmail).(string); ok && email != "" {
		return email
	}
	if id, ok := ctx.Value(ctxKeyUserID).(string); ok && id != "" {
		return id
	}
	return "system"
}

// finalizeTrackedPeerAdd is the CommandTracker completion hook for tracked
// peer.add commands. It reverts the OPTIMISTIC in_config_file flag when the agent
// reports that the peer was not added.
//
// WHY THIS IS NEW WORK AND NOT A RE-HOMING: the dispatch site sets
// in_config_file = true immediately after dispatch and its comment promises
// "will be confirmed by agent response... If agent command fails, response
// handler in websocket_special_handlers.go will revert this flag". That revert
// NEVER HAPPENED. The old sendAddPeerCommand minted a requestID but registered it
// in none of the response maps (pendingCommands / peerCommands /
// interfaceCommands), so the agent's reply matched nothing and
// handleAgentCommandResponse logged "No pending command found" and dropped it.
// An agent-side peer.add failure therefore left in_config_file = true forever:
// the database claimed the peer was live in the interface config when it was not.
// That is the handler-lies-about-work defect class, and tracking is what finally
// makes the promised revert possible -- the outcome now arrives keyed by
// command_id, which the tracker owns.
//
//   - failure: clear in_config_file, so the row tells the truth (not in the conf)
//     and the WireGuard config sync can reconcile it.
//   - success: do nothing. The optimistic flag was already correct.
//
// It is a no-op for every other command type.
func (g *Gateway) finalizeTrackedPeerAdd(cmd *Command) {
	if cmd == nil || cmd.CommandType != CommandTypePeerAdd {
		return
	}
	// Only an agent-reported FAILURE needs correcting.
	if cmd.Success == nil || *cmd.Success {
		return
	}

	peerID, ok := metadataPeerID(cmd.Metadata)
	if !ok {
		logger.Error("finalizeTrackedPeerAdd: tracked peer.add %s has no peer_id in metadata; cannot revert in_config_file", cmd.ID)
		return
	}

	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		logger.Error("finalizeTrackedPeerAdd: database unavailable, cannot revert in_config_file for peer %d", peerID)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// RevertPeerInConfigFile is the exact call the legacy responder's "add"
	// failure branch made -- reused rather than re-expressed, so the two paths
	// cannot drift.
	if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).RevertPeerInConfigFile(ctx, peerID); err != nil {
		logger.Error("finalizeTrackedPeerAdd: failed to revert in_config_file for peer %d after agent-reported failure: %v", peerID, err)
		return
	}

	logger.Info("finalizeTrackedPeerAdd: peer %d in_config_file reverted to false after agent reported peer.add failure: %s",
		peerID, cmd.ErrorMessage)
}

// peerRollbackTimeout bounds the compensating rollback of a failed peer
// creation: the agent-side removal plus the database work.
const peerRollbackTimeout = 15 * time.Second

// rollbackPeerCreation compensates a peer creation whose dispatch to the agent
// failed. It must undo BOTH sides, and it must never claim to have undone more
// than it did.
//
// What it used to do: DELETE the database row, and nothing else. No agent
// command was ever sent. That is safe only if the peer never reached the agent
// -- and sendAddPeerCommand is fire-and-forget, so a failed WebSocket write can
// equally mean "the frame was on the wire when the socket died". In that case
// the peer was applied to the live interface, its row was deleted, and the
// result is a fully authorized peer on the box that appears in no database, no
// UI and no audit trail. Nobody will ever find it.
//
// So the rollback now branches on what is actually KNOWN:
//
//   - mayBeOnAgent == false: the command provably never left the gateway
//     (errPeerNeverDispatched -- agent not connected, or marshal failure). The
//     peer cannot exist on the agent. Delete the row; that is the whole truth.
//
//   - mayBeOnAgent == true: the peer MIGHT be live on the interface. Ask the
//     agent to remove it and delete the row ONLY once the agent confirms.
//     remove_wireguard_peer is the right command here precisely because it is
//     IDEMPOTENT (websocket_agent_wireguard.go): it proceeds even when the peer
//     is absent from the conf, which is exactly the ambiguous case. delete_peer
//     (websocket_agent_peer_delete.go) ERRORS on an absent peer and must not be
//     used for a rollback.
//
// If the agent cannot confirm the removal, the row is KEPT and flagged
// pending_deletion=true -- the same soft-delete state the normal delete path
// uses (peers_api.go), which the operator can see and which the existing
// force-delete retry already knows how to finish. An orphan you have a record
// of is recoverable. One whose record you deleted is not.
func (g *Gateway) rollbackPeerCreation(ctx context.Context, peerID, interfaceID int, agentID, interfaceName, publicKey string, mayBeOnAgent bool) {
	// The compensating work must still run when the request context is already
	// dead -- the timeout branch calls this function with an EXPIRED ctx, and
	// every database call made with it would fail on the spot. Keep the request
	// values, drop its cancellation, apply our own bound.
	rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), peerRollbackTimeout)
	defer cancel()

	wgRepo := repository.NewWireGuardSQL(g.dbManager.GetDB())

	if !mayBeOnAgent {
		if _, err := wgRepo.DeletePeer(rbCtx, peerID); err != nil {
			logger.Error("Failed to roll back peer creation (peer_id=%d): %v - peer row remains, "+
				"but the peer was never dispatched to agent %s so nothing is live on the interface",
				peerID, err, agentID)
			return
		}
		logger.Info("Rolled back peer creation (peer_id=%d): command never reached agent %s, database row deleted",
			peerID, agentID)
		return
	}

	// The add_peer frame may have reached the agent. The peer must be removed
	// from the live interface before its record may be dropped.
	obfEnabled, err := wgRepo.IsInterfaceObfuscationEnabled(rbCtx, interfaceID)
	if err != nil {
		// Without this flag the agent would edit the wrong config file (AWG lives
		// under /etc/amnezia/amneziawg/), so a removal sent on a guess could
		// report success while leaving the peer on the interface. Do not guess.
		g.flagPeerAsStranded(rbCtx, peerID, agentID,
			fmt.Errorf("cannot determine obfuscation mode of interface %d: %w", interfaceID, err))
		return
	}

	if _, err := g.SendCommandAndWait(agentID, "remove_wireguard_peer", map[string]interface{}{
		"interface":           interfaceName,
		"public_key":          publicKey,
		"obfuscation_enabled": obfEnabled,
	}, peerRollbackTimeout); err != nil {
		g.flagPeerAsStranded(rbCtx, peerID, agentID, err)
		return
	}

	// The agent has confirmed the peer is not on the interface. Only now is
	// deleting the row the truth.
	if _, err := wgRepo.DeletePeer(rbCtx, peerID); err != nil {
		logger.Error("Failed to roll back peer creation (peer_id=%d): agent %s confirmed removal from interface %s, "+
			"but deleting the database row failed: %v - stale row remains", peerID, agentID, interfaceName, err)
		return
	}

	logger.Info("Rolled back peer creation (peer_id=%d): agent %s removed the peer from interface %s, database row deleted",
		peerID, agentID, interfaceName)
}

// flagPeerAsStranded is the honest outcome when the agent could not confirm that
// a rolled-back peer is off the interface: the row is KEPT and marked
// pending_deletion so the peer stays accounted for and visible.
func (g *Gateway) flagPeerAsStranded(ctx context.Context, peerID int, agentID string, cause error) {
	if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).MarkPeerPendingDeletionNotInConfig(ctx, peerID); err != nil {
		logger.Error("[CRITICAL] Rollback of peer %d could not be confirmed by agent %s (%v), AND flagging the row "+
			"pending_deletion failed: %v - the peer may be live on the interface with a row that looks healthy. "+
			"MANUAL INTERVENTION REQUIRED.", peerID, agentID, cause, err)
		return
	}

	logger.Error("Rollback of peer %d could not be confirmed by agent %s: %v. The peer may still be LIVE on the "+
		"interface, so its database row was KEPT and marked pending_deletion instead of being deleted. "+
		"Retry the delete once the agent is reachable.", peerID, agentID, cause)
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
	wgRepo := repository.NewWireGuardSQL(g.dbManager.GetDB())
	addressNull, err := wgRepo.GetInterfaceAddress(r.Context(), interfaceID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	address := addressNull.String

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

	usedIPs, usedIPv6s, err := g.collectUsedIPs(r.Context(), g.dbManager.GetDB(), interfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	targets, err := portForwardTargets(r.Context(), g.dbManager.GetDB())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}
	for ip := range targets {
		usedIPs[ip], usedIPv6s[ip] = true, true
	}

	nextIPv4 := findNextFreeIPv4(interfaceIP, usedIPs)
	nextIPv6 := findNextFreeIPv6(interfaceIPv6, usedIPv6s)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"ipv4": nextIPv4,
		"ipv6": nextIPv6,
	})
}

// findNextFreeIPv4 finds the next available IPv4 address in the interface's
// subnet.
//
// The prefix length is honoured. The previous implementation split the address
// into octets and always scanned .2 through .253 of the third octet, which
// ignored the mask entirely: on a /25 it handed out addresses beyond the
// subnet's broadcast, and on anything wider than a /24 it could only ever reach
// 252 of the available addresses.
//
// Behaviour on a /24 is deliberately unchanged: the scan still starts two
// addresses above the network and stops two below the broadcast, so a /24 keeps
// yielding .2 through .253 in the same order. That leaves the customary .1 and
// .254 endpoints untouched, which some deployments use for the interface and a
// gateway. An address list without a prefix is treated as a /24, as before.
func findNextFreeIPv4(interfaceIP string, usedIPs map[string]bool) string {
	if interfaceIP == "" {
		return ""
	}

	addrPart := strings.TrimSpace(strings.Split(interfaceIP, "/")[0])
	cidr := interfaceIP
	if !strings.Contains(interfaceIP, "/") {
		cidr = addrPart + "/24"
	}

	ownIP := net.ParseIP(addrPart).To4()
	_, ipnet, err := net.ParseCIDR(cidr)
	if err != nil || ipnet.IP.To4() == nil || ownIP == nil {
		return ""
	}

	ones, bits := ipnet.Mask.Size()
	if bits != 32 || ones > 29 {
		// /30 and narrower leave no room once the endpoints are reserved.
		return ""
	}

	toU32 := func(ip net.IP) uint32 {
		v := ip.To4()
		return uint32(v[0])<<24 | uint32(v[1])<<16 | uint32(v[2])<<8 | uint32(v[3])
	}
	network := toU32(ipnet.IP)
	broadcast := network | ^uint32(0)>>uint(ones)

	own := toU32(ownIP)
	for candidate := network + 2; candidate <= broadcast-2; candidate++ {
		if candidate == own {
			continue
		}
		testIP := fmt.Sprintf("%d.%d.%d.%d",
			byte(candidate>>24), byte(candidate>>16), byte(candidate>>8), byte(candidate))
		if !usedIPs[testIP] {
			return testIP + "/32"
		}
	}

	return ""
}

// findNextFreeIPv6 finds the next available IPv6 address in the interface's
// network, starting at the network's ::2.
func findNextFreeIPv6(interfaceIPv6 string, usedIPv6s map[string]bool) string {
	iface, err := parseWGPrefix(strings.TrimSpace(interfaceIPv6))
	if err != nil || !iface.Addr().Is6() {
		return ""
	}
	if iface.IsSingleIP() { // no network given: the customary /64
		iface = netip.PrefixFrom(iface.Addr(), 64)
	}
	used := map[netip.Addr]bool{iface.Addr(): true}
	for ip := range usedIPv6s {
		if a, err := netip.ParseAddr(ip); err == nil {
			used[a] = true
		}
	}
	candidate := iface.Masked().Addr().Next().Next()
	for i := 0; i < 65535 && iface.Contains(candidate); i++ {
		if !used[candidate] {
			return candidate.String() + "/128"
		}
		candidate = candidate.Next()
	}
	return ""
}
