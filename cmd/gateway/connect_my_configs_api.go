package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// USER CONFIG SELF-SERVICE API
// ============================================================================
//
// Allows authenticated users (via JWT or API Key) to list and download
// their own VPN configurations. Users see only peers assigned to them
// (via wireguard_peers.user_id, openvpn_clients.user_id, ipsec_connections.user_id).
//
// Endpoints:
//   GET /api/v1/connect/my-configs          - List all user's VPN configs (overview)
//   GET /api/v1/connect/my-configs/{id}     - Download specific config with full secrets
//
// Authentication: Bearer JWT or API Key (pvcs_...)

// MyConfigEntry represents a single VPN config in the listing response
type MyConfigEntry struct {
	ID            int    `json:"id"`
	PeerName      string `json:"peer_name"`
	Protocol      string `json:"protocol"` // "wireguard", "openvpn", "ipsec"
	InterfaceName string `json:"interface_name"`
	AgentID       string `json:"agent_id"`
	VPNIP         string `json:"vpn_ip"`
	Status        string `json:"status"` // "active", "revoked", "disconnected"
	LastHandshake string `json:"last_handshake,omitempty"`
	// AmneziaWG flag — true when this is a WG peer whose parent interface
	// runs awg-quick. Lets the user-facing config-list UI swap the
	// WireGuard badge for an AmneziaWG one without needing to fetch the
	// full peer-config blob for each row.
	ObfuscationEnabled bool `json:"obfuscation_enabled"`
}

// registerMyConfigsRoutes registers the user self-service config endpoints
func (g *Gateway) registerMyConfigsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/connect/my-configs",
		authMiddleware.RequireAuthentication(g.handleListMyConfigs)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/connect/my-configs/{id}",
		authMiddleware.RequireAuthentication(g.handleDownloadMyConfig)).Methods("GET", "OPTIONS")

	logger.Info("Registered user self-service config API routes (2 endpoints)")
}

// handleListMyConfigs returns all VPN configs belonging to the authenticated user
func (g *Gateway) handleListMyConfigs(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims.UserID == "" {
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	userID := claims.UserID

	var configs []MyConfigEntry

	// WireGuard peers
	wgRows, err := db.QueryContext(ctx, `
		SELECT wp.id, COALESCE(wp.peer_name, ''), wi.interface_name, wi.agent_id,
		       COALESCE(split_part(split_part(wp.allowed_ips, ',', 1), '/', 1), ''),
		       COALESCE(wp.last_handshake::text, ''),
		       COALESCE(wi.obfuscation_enabled, false)
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.user_id = $1
		  AND wp.private_key_encrypted IS NOT NULL
		  AND wp.private_key_encrypted != ''
		ORDER BY wi.agent_id, wi.interface_name, wp.peer_name
	`, userID)
	if err != nil && err != sql.ErrNoRows {
		logger.Error("Failed to query WireGuard configs for user %s: %v", userID, err)
	}
	if wgRows != nil {
		defer wgRows.Close()
		for wgRows.Next() {
			var c MyConfigEntry
			c.Protocol = "wireguard"
			c.Status = "active"
			if err := wgRows.Scan(&c.ID, &c.PeerName, &c.InterfaceName, &c.AgentID, &c.VPNIP, &c.LastHandshake, &c.ObfuscationEnabled); err != nil {
				continue
			}
			configs = append(configs, c)
		}
	}

	// OpenVPN clients
	ovpnRows, err := db.QueryContext(ctx, `
		SELECT oc.id, COALESCE(oc.client_name, ''), oi.interface_name, oi.agent_id,
		       COALESCE(oc.static_ip::text, oc.assigned_ip::text, '')
		FROM openvpn_clients oc
		JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
		WHERE oc.user_id = $1
		  AND oc.certificate_revoked = false
		ORDER BY oi.agent_id, oi.interface_name, oc.client_name
	`, userID)
	if err != nil && err != sql.ErrNoRows {
		logger.Error("Failed to query OpenVPN configs for user %s: %v", userID, err)
	}
	if ovpnRows != nil {
		defer ovpnRows.Close()
		for ovpnRows.Next() {
			var c MyConfigEntry
			c.Protocol = "openvpn"
			c.Status = "active"
			if err := ovpnRows.Scan(&c.ID, &c.PeerName, &c.InterfaceName, &c.AgentID, &c.VPNIP); err != nil {
				continue
			}
			configs = append(configs, c)
		}
	}

	// IPSec connections
	ipsecRows, err := db.QueryContext(ctx, `
		SELECT ic.id, COALESCE(ic.connection_name, ''), ii.interface_name, ii.agent_id,
		       COALESCE(ic.virtual_ip, '')
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.user_id = $1
		ORDER BY ii.agent_id, ii.interface_name, ic.connection_name
	`, userID)
	if err != nil && err != sql.ErrNoRows {
		logger.Error("Failed to query IPSec configs for user %s: %v", userID, err)
	}
	if ipsecRows != nil {
		defer ipsecRows.Close()
		for ipsecRows.Next() {
			var c MyConfigEntry
			c.Protocol = "ipsec"
			c.Status = "active"
			if err := ipsecRows.Scan(&c.ID, &c.PeerName, &c.InterfaceName, &c.AgentID, &c.VPNIP); err != nil {
				continue
			}
			configs = append(configs, c)
		}
	}

	response := map[string]interface{}{
		"success": true,
		"user":    claims.Email,
		"configs": configs,
		"count":   len(configs),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

	logger.Info("[MyConfigs] Listed %d configs for user %s (%s)", len(configs), claims.Email, userID)
}

// handleDownloadMyConfig downloads a specific config with full secrets
// The {id} parameter is in format: "wireguard-123", "openvpn-456", "ipsec-789"
func (g *Gateway) handleDownloadMyConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims.UserID == "" {
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	vars := mux.Vars(r)
	idParam := vars["id"]

	// Parse protocol-id format: "wireguard-123" or just "123" (defaults to wireguard)
	protocol := "wireguard"
	peerIDStr := idParam

	if strings.Contains(idParam, "-") {
		parts := strings.SplitN(idParam, "-", 2)
		protocol = parts[0]
		peerIDStr = parts[1]
	}

	// Also accept ?protocol=wireguard query param
	if qProto := r.URL.Query().Get("protocol"); qProto != "" {
		protocol = qProto
	}

	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid config ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	userID := claims.UserID

	switch protocol {
	case "wireguard":
		g.downloadMyWireGuardConfig(ctx, w, r, db, userID, peerID)
	case "openvpn":
		g.downloadMyOpenVPNConfig(ctx, w, r, db, userID, peerID)
	case "ipsec":
		g.downloadMyIPSecConfig(ctx, w, r, db, userID, peerID)
	default:
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf("Unsupported protocol: %s", protocol), nil)
	}
}

// downloadMyWireGuardConfig generates a WireGuard config for the user's peer
func (g *Gateway) downloadMyWireGuardConfig(ctx context.Context, w http.ResponseWriter, r *http.Request, db *sql.DB, userID string, peerID int) {
	// Verify ownership: peer must belong to this user
	var ownerID string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(user_id, '') FROM wireguard_peers WHERE id = $1`, peerID).Scan(&ownerID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Config not found", nil)
		return
	}
	if ownerID != userID {
		respondWithError(w, http.StatusForbidden, "Access denied", nil)
		return
	}

	// Build a new request with peer_id in the URL path for mux.Vars extraction
	peerIDStr := strconv.Itoa(peerID)
	newURL := fmt.Sprintf("/api/v1/wireguard/peers/%s/client-config", peerIDStr)
	r2, err := http.NewRequestWithContext(ctx, "GET", newURL, nil)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal error", nil)
		return
	}
	r2 = mux.SetURLVars(r2, map[string]string{"peer_id": peerIDStr})
	r2.Header = r.Header
	g.handleGetPeerClientConfig(w, r2)
}

// downloadMyOpenVPNConfig generates an OpenVPN config for the user's client
func (g *Gateway) downloadMyOpenVPNConfig(ctx context.Context, w http.ResponseWriter, r *http.Request, db *sql.DB, userID string, peerID int) {
	// Verify ownership
	var ownerID string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(user_id, '') FROM openvpn_clients WHERE id = $1`, peerID).Scan(&ownerID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Config not found", nil)
		return
	}
	if ownerID != userID {
		respondWithError(w, http.StatusForbidden, "Access denied", nil)
		return
	}

	// Reuse existing OpenVPN config generator
	configGen := NewOpenVPNConfigGenerator(db, g.agentKeyManager)
	repo := NewOpenVPNClientsRepository(db)

	client, err := repo.GetByID(ctx, peerID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if client.CertificateRevoked {
		respondWithError(w, http.StatusForbidden, "Client certificate is revoked", nil)
		return
	}

	config, err := configGen.GenerateClientConfig(ctx, peerID)
	if err != nil {
		logger.Error("Failed to generate OpenVPN config for client %d: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate configuration", nil)
		return
	}

	// Return as JSON with the config content (desktop app will save it)
	response := map[string]interface{}{
		"success":  true,
		"protocol": "openvpn",
		"name":     client.ClientName,
		"filename": client.ClientName + ".ovpn",
		"config":   config,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

	logger.Info("[MyConfigs] Downloaded OpenVPN config for client %s (user %s)", client.ClientName, userID)
}

// downloadMyIPSecConfig generates an IPSec config for the user's connection
func (g *Gateway) downloadMyIPSecConfig(ctx context.Context, w http.ResponseWriter, r *http.Request, db *sql.DB, userID string, peerID int) {
	// Verify ownership
	var ownerID string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(user_id, '') FROM ipsec_connections WHERE id = $1`, peerID).Scan(&ownerID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Config not found", nil)
		return
	}
	if ownerID != userID {
		respondWithError(w, http.StatusForbidden, "Access denied", nil)
		return
	}

	// Build a new request with id in mux vars for the profile handler
	idStr := strconv.Itoa(peerID)
	r2, err2 := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("/api/v1/ipsec/connections/%s/profile", idStr), nil)
	if err2 != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal error", nil)
		return
	}
	r2 = mux.SetURLVars(r2, map[string]string{"id": idStr})
	r2.Header = r.Header

	// Determine requested format from query param (default: ios)
	format := r.URL.Query().Get("format")
	if format == "android" || format == "sswan" {
		g.HandleDownloadIPSecAndroidProfile(w, r2)
	} else {
		g.HandleDownloadIPSecIOSProfile(w, r2)
	}
}
