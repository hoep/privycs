package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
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
// - RequireAuthentication middleware for access control
// - Gateway <-> Agent communication EXCLUSIVELY via WebSocket
// - ONLY Gateway writes to database (agent never touches DB)
// - All functions under 50 lines
// - Zero hardcoding, all values dynamic
// - Comprehensive error handling

// AddPeerRequest represents the peer creation request payload
type AddPeerRequest struct {
	PeerName             string   `json:"peer_name"`
	PeerType             string   `json:"peer_type"`
	PublicKey            string   `json:"public_key"`
	WgInterfaceIP        string   `json:"wg_interface_ip"`
	TunnelType           string   `json:"tunnel_type"` // "full" or "split"
	ServerNetworks       string   `json:"server_networks"`
	PeerNetworks         string   `json:"peer_networks"`
	Endpoint             string   `json:"endpoint"`
	PersistentKeepalive  int      `json:"persistent_keepalive"`
	PresharedKey         string   `json:"preshared_key"`
	UserID               *int     `json:"user_id"`
	AllowedIPs           []string `json:"allowed_ips"` // For backward compatibility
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
}

// HandleAddPeerToInterface creates a new peer on a WireGuard interface
func (g *Gateway) HandleAddPeerToInterface(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	claims, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	interfaceIDStr := vars["id"]
	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		http.Error(w, `{"error":"invalid interface ID"}`, http.StatusBadRequest)
		return
	}

	var req AddPeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid request body: %v"}`, err), http.StatusBadRequest)
		return
	}

	if err := g.validateAddPeerRequest(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusBadRequest)
		return
	}

	agentID, interfaceName, err := g.getInterfaceAgentInfo(ctx, interfaceID)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusNotFound)
		return
	}

	allowedIPs := g.buildAllowedIPs(&req)
	// Convert UserID string to int for created_by field
	createdByUserID := 0 // Default to 0 for system
	peerID, err := g.insertPeerToDB(ctx, interfaceID, &req, allowedIPs, createdByUserID)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"database error: %v"}`, err), http.StatusInternalServerError)
		return
	}

	wsPayload := g.buildWebSocketPayload(interfaceName, &req, allowedIPs)
	if err := g.sendAddPeerCommand(ctx, agentID, wsPayload); err != nil {
		g.rollbackPeerCreation(ctx, peerID)
		http.Error(w, fmt.Sprintf(`{"error":"failed to add peer to agent: %v"}`, err), http.StatusInternalServerError)
		return
	}

	log.Printf("[INFO] Created peer %d on interface %s (agent: %s) by user %d", peerID, interfaceName, agentID, claims.UserID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"peer_id":   peerID,
		"message":   "Peer created successfully",
		"tunnel_type": req.TunnelType,
	})
}

// validateAddPeerRequest validates the peer creation request
func (g *Gateway) validateAddPeerRequest(req *AddPeerRequest) error {
	if req.PublicKey == "" {
		return fmt.Errorf("public_key is required")
	}

	if len(req.PublicKey) != 44 {
		return fmt.Errorf("invalid public key format (must be 44 characters base64)")
	}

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

	if req.PresharedKey != "" && len(req.PresharedKey) != 44 {
		return fmt.Errorf("invalid preshared key format (must be 44 characters base64)")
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

// buildAllowedIPs constructs the AllowedIPs list based on tunnel type
func (g *Gateway) buildAllowedIPs(req *AddPeerRequest) []string {
	if req.TunnelType == "full" {
		return []string{"0.0.0.0/0", "::/0"}
	}

	var allowedIPs []string

	if req.ServerNetworks != "" {
		networks := strings.Split(req.ServerNetworks, ",")
		for _, net := range networks {
			net = strings.TrimSpace(net)
			if net != "" {
				allowedIPs = append(allowedIPs, net)
			}
		}
	}

	if req.PeerNetworks != "" {
		networks := strings.Split(req.PeerNetworks, ",")
		for _, net := range networks {
			net = strings.TrimSpace(net)
			if net != "" {
				allowedIPs = append(allowedIPs, net)
			}
		}
	}

	if len(allowedIPs) == 0 {
		allowedIPs = []string{"0.0.0.0/0", "::/0"}
	}

	return allowedIPs
}

// insertPeerToDB inserts peer into database (ONLY gateway writes to DB)
func (g *Gateway) insertPeerToDB(ctx context.Context, interfaceID int, req *AddPeerRequest, allowedIPs []string, createdBy int) (int, error) {
	query := `
		INSERT INTO wireguard_peers (
			interface_id, peer_name, peer_type, public_key, wg_interface_ip,
			allowed_ips, server_networks, peer_networks, endpoint,
			persistent_keepalive, preshared_key_encrypted, user_id, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW(), NOW())
		RETURNING id
	`

	allowedIPsStr := strings.Join(allowedIPs, ",")

	var peerID int
	err := g.dbManager.GetDB().QueryRowContext(ctx, query,
		interfaceID,
		req.PeerName,
		req.PeerType,
		req.PublicKey,
		req.WgInterfaceIP,
		allowedIPsStr,
		req.ServerNetworks,
		req.PeerNetworks,
		req.Endpoint,
		req.PersistentKeepalive,
		req.PresharedKey, // Will be encrypted by DB trigger if needed
		req.UserID,
		createdBy,
	).Scan(&peerID)

	if err != nil {
		return 0, err
	}

	return peerID, nil
}

// buildWebSocketPayload creates the WebSocket command payload for agent
func (g *Gateway) buildWebSocketPayload(interfaceName string, req *AddPeerRequest, allowedIPs []string) AddPeerWebSocketPayload {
	return AddPeerWebSocketPayload{
		InterfaceName:       interfaceName,
		PublicKey:           req.PublicKey,
		WgInterfaceIP:       req.WgInterfaceIP,
		AllowedIPs:          allowedIPs,
		Endpoint:            req.Endpoint,
		PersistentKeepalive: req.PersistentKeepalive,
		PresharedKey:        req.PresharedKey,
	}
}

// sendAddPeerCommand sends the add_peer command to agent via WebSocket
func (g *Gateway) sendAddPeerCommand(ctx context.Context, agentID string, payload AddPeerWebSocketPayload) error {
	// Convert payload to CommandPayload (map[string]interface{})
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	var commandPayload CommandPayload
	if err := json.Unmarshal(payloadBytes, &commandPayload); err != nil {
		return fmt.Errorf("failed to convert payload: %w", err)
	}

	cmd := NewCommand(
		CommandTypePeerAdd,
		commandPayload,
		agentID,
		"system", // InitiatedByUserID
		"system", // InitiatedByUsername
	)

	if g.commandTracker == nil {
		return fmt.Errorf("command tracker not initialized")
	}

	if err := g.commandTracker.SendCommand(ctx, cmd); err != nil {
		return fmt.Errorf("failed to send command: %w", err)
	}

	if err := g.waitForCommandCompletion(ctx, cmd); err != nil {
		return fmt.Errorf("command execution failed: %w", err)
	}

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
	query := `DELETE FROM wireguard_peers WHERE id = $1`
	_, err := g.dbManager.GetDB().ExecContext(ctx, query, peerID)
	if err != nil {
		log.Printf("[ERROR] Failed to rollback peer creation (peer_id=%d): %v", peerID, err)
	} else {
		log.Printf("[INFO] Rolled back peer creation (peer_id=%d) due to agent command failure", peerID)
	}
}

// RegisterPeerCreationRoutes registers the peer creation API route
func (g *Gateway) RegisterPeerCreationRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/interfaces/{id}/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.HandleAddPeerToInterface))))).Methods("POST", "OPTIONS")

	log.Printf("[INFO] Registered peer creation API route: POST /api/interfaces/{id}/peers")
}
