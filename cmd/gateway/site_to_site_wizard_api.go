package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// SiteToSiteWizardHandler handles quick site-to-site link creation
type SiteToSiteWizardHandler struct {
	gateway *Gateway
}

// NewSiteToSiteWizardHandler creates a new wizard handler
func NewSiteToSiteWizardHandler(gateway *Gateway) *SiteToSiteWizardHandler {
	return &SiteToSiteWizardHandler{gateway: gateway}
}

// RegisterSiteToSiteRoutes registers all site-to-site wizard routes
func (h *SiteToSiteWizardHandler) RegisterSiteToSiteRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.Handle("/api/v1/site-to-site/quick-link", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleCreateQuickLink))).Methods("POST")
	router.Handle("/api/v1/site-to-site/links", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleListLinks))).Methods("GET")
	router.Handle("/api/v1/site-to-site/links/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleGetLink))).Methods("GET")
	router.Handle("/api/v1/site-to-site/links/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleDeleteLink))).Methods("DELETE")
	router.Handle("/api/v1/site-to-site/available-agents", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleAvailableAgents))).Methods("GET")
	router.Handle("/api/v1/site-to-site/suggest-subnet", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleSuggestSubnet))).Methods("GET")

	logger.Info("Site-to-Site wizard API endpoints registered")
}

func (h *SiteToSiteWizardHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *SiteToSiteWizardHandler) sendError(w http.ResponseWriter, status int, message string) {
	h.sendJSON(w, status, map[string]interface{}{"success": false, "error": message})
}

// --- Quick Link Creation (the main wizard endpoint) ---

type quickLinkRequest struct {
	SiteA struct {
		AgentID     string   `json:"agent_id"`
		Subnet      string   `json:"subnet"`
		LANNetworks []string `json:"lan_networks"`
	} `json:"site_a"`
	SiteB struct {
		AgentID     string   `json:"agent_id"`
		Subnet      string   `json:"subnet"`
		LANNetworks []string `json:"lan_networks"`
	} `json:"site_b"`
	LinkName            string `json:"link_name"`
	PersistentKeepalive int    `json:"persistent_keepalive"`
	MTU                 int    `json:"mtu"`
}

func (h *SiteToSiteWizardHandler) handleCreateQuickLink(w http.ResponseWriter, r *http.Request) {
	var req quickLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Validate
	if req.SiteA.AgentID == "" || req.SiteB.AgentID == "" {
		h.sendError(w, http.StatusBadRequest, "Both site_a.agent_id and site_b.agent_id are required")
		return
	}
	if req.SiteA.AgentID == req.SiteB.AgentID {
		h.sendError(w, http.StatusBadRequest, "Cannot link an agent to itself")
		return
	}
	if req.SiteA.Subnet == "" || req.SiteB.Subnet == "" {
		h.sendError(w, http.StatusBadRequest, "Both subnets are required")
		return
	}
	if req.SiteA.Subnet == req.SiteB.Subnet {
		h.sendError(w, http.StatusBadRequest, "Subnets must not overlap")
		return
	}
	if req.LinkName == "" {
		req.LinkName = "s2s-link"
	}
	if req.PersistentKeepalive <= 0 {
		req.PersistentKeepalive = 25
	}
	if req.MTU <= 0 {
		req.MTU = 1420
	}

	// Check agents connected
	h.gateway.agentsMutex.RLock()
	agentA, existsA := h.gateway.agents[req.SiteA.AgentID]
	agentB, existsB := h.gateway.agents[req.SiteB.AgentID]
	h.gateway.agentsMutex.RUnlock()

	if !existsA || agentA == nil {
		h.sendError(w, http.StatusBadRequest, "Site A agent not connected: "+req.SiteA.AgentID)
		return
	}
	if !existsB || agentB == nil {
		h.sendError(w, http.StatusBadRequest, "Site B agent not connected: "+req.SiteB.AgentID)
		return
	}

	// Create tracking record
	ctx := r.Context()
	db := h.gateway.connectionPool.GetDB()

	var linkID string
	err := db.QueryRowContext(ctx,
		`INSERT INTO site_to_site_links (link_name, site_a_agent_id, site_a_subnet, site_a_lan_networks, site_b_agent_id, site_b_subnet, site_b_lan_networks, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'deploying') RETURNING id`,
		req.LinkName, req.SiteA.AgentID, req.SiteA.Subnet, strings.Join(req.SiteA.LANNetworks, ","),
		req.SiteB.AgentID, req.SiteB.Subnet, strings.Join(req.SiteB.LANNetworks, ",")).Scan(&linkID)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to create link record: "+err.Error())
		return
	}

	// Deploy asynchronously and return immediately
	go h.deployQuickLink(linkID, req, agentA, agentB)

	h.sendJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"link_id": linkID,
		"message": "Site-to-site link deployment started",
	})
}

func (h *SiteToSiteWizardHandler) deployQuickLink(linkID string, req quickLinkRequest, agentA, agentB *AgentConnection) {
	ctx := context.Background()
	db := h.gateway.connectionPool.GetDB()

	updateStatus := func(status, errMsg string) {
		_, _ = db.ExecContext(ctx,
			"UPDATE site_to_site_links SET status = $1, error_message = $2, updated_at = NOW() WHERE id = $3",
			status, errMsg, linkID)
	}

	// Sanitize link name for interface naming (max 15 chars for Linux interfaces)
	ifaceName := sanitizeInterfaceName(req.LinkName)

	// Step 1: Detect endpoints (public IPs)
	endpointA := h.detectEndpoint(req.SiteA.AgentID)
	endpointB := h.detectEndpoint(req.SiteB.AgentID)
	if endpointA == "" || endpointB == "" {
		updateStatus("error", "Failed to detect public IP for one or both agents")
		return
	}

	// Step 2: Find available ports
	portA := h.findAvailablePort(req.SiteA.AgentID)
	portB := h.findAvailablePort(req.SiteB.AgentID)

	// Step 3: Generate WireGuard keys on both agents
	privKeyA, pubKeyA, err := h.generateKeysOnAgent(agentA)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate keys on Site A: %v", err))
		return
	}
	privKeyB, pubKeyB, err := h.generateKeysOnAgent(agentB)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate keys on Site B: %v", err))
		return
	}

	// Step 4: Build AllowedIPs for each side
	allowedIPsForA := req.SiteB.Subnet // Site A routes Site B's subnet through the tunnel
	if len(req.SiteB.LANNetworks) > 0 {
		allowedIPsForA += "," + strings.Join(req.SiteB.LANNetworks, ",")
	}
	allowedIPsForB := req.SiteA.Subnet
	if len(req.SiteA.LANNetworks) > 0 {
		allowedIPsForB += "," + strings.Join(req.SiteA.LANNetworks, ",")
	}

	// Step 5: Create Interface A config and deploy
	configA := InterfaceCreateRequest{
		AgentID:       req.SiteA.AgentID,
		InterfaceName: ifaceName,
		InterfaceType: "wireguard",
		InterfaceRole: "routing",
		InterfaceMode: "server",
		ListenPort:    portA,
		PrivateKey:    privKeyA,
		PublicKey:     pubKeyA,
		Address:       []string{req.SiteA.Subnet},
		MTU:           req.MTU,
		Autostart:     true,
		Description:   fmt.Sprintf("Site-to-Site: %s", req.LinkName),
	}

	ifaceIDA, err := h.deployInterface(ctx, agentA, configA)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to deploy interface on Site A: %v", err))
		return
	}

	// Step 6: Create Interface B config and deploy
	configB := InterfaceCreateRequest{
		AgentID:       req.SiteB.AgentID,
		InterfaceName: ifaceName,
		InterfaceType: "wireguard",
		InterfaceRole: "routing",
		InterfaceMode: "server",
		ListenPort:    portB,
		PrivateKey:    privKeyB,
		PublicKey:     pubKeyB,
		Address:       []string{req.SiteB.Subnet},
		MTU:           req.MTU,
		Autostart:     true,
		Description:   fmt.Sprintf("Site-to-Site: %s", req.LinkName),
	}

	ifaceIDB, err := h.deployInterface(ctx, agentB, configB)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to deploy interface on Site B: %v", err))
		return
	}

	// Update link with interface IDs
	_, _ = db.ExecContext(ctx,
		"UPDATE site_to_site_links SET site_a_interface_id = $1, site_b_interface_id = $2 WHERE id = $3",
		ifaceIDA, ifaceIDB, linkID)

	// Step 7: Add peers (bidirectional)
	// Add Site B as peer on Site A's interface
	err = h.addPeerOnAgent(agentA, ifaceName, pubKeyB, fmt.Sprintf("%s:%d", endpointB, portB), allowedIPsForA, req.PersistentKeepalive, ifaceIDA)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to add peer on Site A: %v", err))
		return
	}

	// Add Site A as peer on Site B's interface
	err = h.addPeerOnAgent(agentB, ifaceName, pubKeyA, fmt.Sprintf("%s:%d", endpointA, portA), allowedIPsForB, req.PersistentKeepalive, ifaceIDB)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to add peer on Site B: %v", err))
		return
	}

	// Step 8: Wait for handshake
	time.Sleep(5 * time.Second)
	updateStatus("connected", "")

	logger.Info("[S2S Wizard] Link %s deployed successfully: %s <-> %s", req.LinkName, req.SiteA.AgentID, req.SiteB.AgentID)
}

// --- Helper Functions ---

func (h *SiteToSiteWizardHandler) detectEndpoint(agentID string) string {
	db := h.gateway.connectionPool.GetDB()
	var ip string
	_ = db.QueryRowContext(context.Background(), "SELECT COALESCE(public_ipv4, agent_public_ip, '') FROM agent_configurations WHERE agent_id = $1", agentID).Scan(&ip)
	if ip != "" {
		return ip
	}
	// Fallback: use WebSocket remote address
	h.gateway.agentsMutex.RLock()
	agent, exists := h.gateway.agents[agentID]
	h.gateway.agentsMutex.RUnlock()
	if exists && agent != nil && agent.Conn != nil {
		addr := agent.Conn.RemoteAddr().String()
		// Strip port
		if idx := strings.LastIndex(addr, ":"); idx >= 0 {
			return addr[:idx]
		}
		return addr
	}
	return ""
}

func (h *SiteToSiteWizardHandler) findAvailablePort(agentID string) int {
	db := h.gateway.connectionPool.GetDB()
	// Find ports already used by this agent
	rows, err := db.QueryContext(context.Background(), "SELECT listen_port FROM wireguard_interfaces WHERE agent_id = $1 AND listen_port > 0", agentID)
	if err != nil {
		return 51830
	}
	defer rows.Close()

	usedPorts := make(map[int]bool)
	for rows.Next() {
		var port int
		if err := rows.Scan(&port); err == nil {
			usedPorts[port] = true
		}
	}

	// Find first available port starting from 51830
	for port := 51830; port < 52000; port++ {
		if !usedPorts[port] {
			return port
		}
	}
	return 51830
}

func (h *SiteToSiteWizardHandler) generateKeysOnAgent(agent *AgentConnection) (string, string, error) {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command":   "generate_wireguard_keypair",
			"arguments": map[string]interface{}{},
		},
		RequestID: fmt.Sprintf("genkey-%s-%d", agent.ID, time.Now().UnixNano()),
	}

	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 10*time.Second)
	if err != nil {
		return "", "", fmt.Errorf("key generation command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return "", "", fmt.Errorf("key generation failed: %s", errMsg)
	}

	result, _ := response.Data["result"].(map[string]interface{})
	if result == nil {
		return "", "", fmt.Errorf("no key data in response")
	}

	privKey, _ := result["private_key"].(string)
	pubKey, _ := result["public_key"].(string)
	if privKey == "" || pubKey == "" {
		return "", "", fmt.Errorf("empty keys in response")
	}

	return privKey, pubKey, nil
}

func (h *SiteToSiteWizardHandler) deployInterface(ctx context.Context, agent *AgentConnection, req InterfaceCreateRequest) (int, error) {
	// Build WireGuard config with role/mode awareness
	configContent, err := h.gateway.buildWireGuardConfigWithRoleMode(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("config generation failed: %w", err)
	}

	// Send to agent
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "update_wireguard_config",
			"arguments": map[string]interface{}{
				"interface":           req.InterfaceName,
				"config":              configContent,
				"obfuscation_enabled": req.ObfuscationEnabled,
			},
		},
		RequestID: fmt.Sprintf("deploy-iface-%s-%d", req.InterfaceName, time.Now().UnixNano()),
	}

	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		return 0, fmt.Errorf("deploy command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return 0, fmt.Errorf("agent deploy failed: %s", errMsg)
	}

	// Encrypt private key for DB storage
	encryptedKey := req.PrivateKey
	if h.gateway.agentKeyManager != nil {
		if encrypted, err := h.gateway.agentKeyManager.EncryptKey(req.PrivateKey); err == nil {
			encryptedKey = encrypted
		}
	}

	// Upsert to database
	iface := &WireGuardInterface{
		AgentID:       req.AgentID,
		InterfaceName: req.InterfaceName,
		InterfaceType: "wireguard",
		InterfaceRole: "routing",
		InterfaceMode: "server",
		ListenPort:    req.ListenPort,
		Address:       strings.Join(req.Address, ","),
		PrivateKey:    encryptedKey,
		PublicKey:     req.PublicKey,
		Status:        "active",
	}

	result, err := h.gateway.dbManager.UpsertWireGuardInterface(iface)
	if err != nil {
		return 0, fmt.Errorf("DB upsert failed: %w", err)
	}

	return result.ID, nil
}

func (h *SiteToSiteWizardHandler) addPeerOnAgent(agent *AgentConnection, ifaceName, pubKey, endpoint, allowedIPs string, keepalive int, interfaceID int) error {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "add_wireguard_peer",
			"arguments": map[string]interface{}{
				"interface":            ifaceName,
				"public_key":           pubKey,
				"endpoint":             endpoint,
				"allowed_ips":          allowedIPs,
				"persistent_keepalive": fmt.Sprintf("%d", keepalive),
			},
		},
		RequestID: fmt.Sprintf("add-peer-%s-%d", ifaceName, time.Now().UnixNano()),
	}

	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 15*time.Second)
	if err != nil {
		return fmt.Errorf("add peer command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return fmt.Errorf("agent add peer failed: %s", errMsg)
	}

	// Insert peer into database
	db := h.gateway.connectionPool.GetDB()
	_, err = db.ExecContext(context.Background(),
		`INSERT INTO wireguard_peers (interface_id, public_key, peer_name, peer_type, endpoint, allowed_ips, persistent_keepalive, in_config_file, created_at, updated_at)
		 VALUES ($1, $2, $3, 'routing', $4, $5, $6, true, NOW(), NOW())
		 ON CONFLICT (interface_id, public_key) DO UPDATE SET
		   endpoint = EXCLUDED.endpoint, allowed_ips = EXCLUDED.allowed_ips, in_config_file = true, updated_at = NOW()`,
		interfaceID, pubKey, "S2S Peer", endpoint, allowedIPs, keepalive)
	if err != nil {
		logger.Info("[S2S Wizard] Warning: DB peer insert failed (non-critical, sync will fix): %v", err)
	}

	return nil
}

func sanitizeInterfaceName(name string) string {
	// Linux interface names max 15 chars, only alphanumeric + underscore
	sanitized := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, name)
	if len(sanitized) > 12 {
		sanitized = sanitized[:12]
	}
	return "wg_" + sanitized
}

// --- List Links ---

func (h *SiteToSiteWizardHandler) handleListLinks(w http.ResponseWriter, r *http.Request) {
	db := h.gateway.connectionPool.GetDB()
	rows, err := db.QueryContext(r.Context(),
		`SELECT l.id, l.link_name, l.site_a_agent_id, l.site_a_subnet, l.site_a_lan_networks,
		        l.site_b_agent_id, l.site_b_subnet, l.site_b_lan_networks,
		        l.status, l.error_message, l.created_at,
		        COALESCE(a1.agent_hostname, l.site_a_agent_id) as site_a_hostname,
		        COALESCE(a2.agent_hostname, l.site_b_agent_id) as site_b_hostname
		 FROM site_to_site_links l
		 LEFT JOIN agent_configurations a1 ON a1.agent_id = l.site_a_agent_id
		 LEFT JOIN agent_configurations a2 ON a2.agent_id = l.site_b_agent_id
		 WHERE l.status != 'deleted'
		 ORDER BY l.created_at DESC`)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query links: "+err.Error())
		return
	}
	defer rows.Close()

	var links []map[string]interface{}
	for rows.Next() {
		var id, linkName, aAgent, aSubnet, aLAN, bAgent, bSubnet, bLAN, status, errMsg, createdAt, aHost, bHost string
		if err := rows.Scan(&id, &linkName, &aAgent, &aSubnet, &aLAN, &bAgent, &bSubnet, &bLAN, &status, &errMsg, &createdAt, &aHost, &bHost); err != nil {
			continue
		}
		links = append(links, map[string]interface{}{
			"id":              id,
			"link_name":       linkName,
			"site_a_agent_id": aAgent,
			"site_a_hostname": aHost,
			"site_a_subnet":   aSubnet,
			"site_b_agent_id": bAgent,
			"site_b_hostname": bHost,
			"site_b_subnet":   bSubnet,
			"status":          status,
			"error_message":   errMsg,
			"created_at":      createdAt,
		})
	}
	if links == nil {
		links = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"links":   links,
	})
}

// --- Get Link ---

func (h *SiteToSiteWizardHandler) handleGetLink(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]
	db := h.gateway.connectionPool.GetDB()

	var linkName, aAgent, aSubnet, bAgent, bSubnet, status, errMsg, createdAt string
	var aIfaceID, bIfaceID sql.NullInt64
	err := db.QueryRowContext(r.Context(),
		`SELECT link_name, site_a_agent_id, site_a_subnet, site_a_interface_id,
		        site_b_agent_id, site_b_subnet, site_b_interface_id, status, error_message, created_at
		 FROM site_to_site_links WHERE id = $1`, linkID).Scan(
		&linkName, &aAgent, &aSubnet, &aIfaceID, &bAgent, &bSubnet, &bIfaceID, &status, &errMsg, &createdAt)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Link not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get link: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"link": map[string]interface{}{
			"id":                  linkID,
			"link_name":           linkName,
			"site_a_agent_id":     aAgent,
			"site_a_subnet":       aSubnet,
			"site_a_interface_id": aIfaceID.Int64,
			"site_b_agent_id":     bAgent,
			"site_b_subnet":       bSubnet,
			"site_b_interface_id": bIfaceID.Int64,
			"status":              status,
			"error_message":       errMsg,
			"created_at":          createdAt,
		},
	})
}

// --- Delete Link ---

func (h *SiteToSiteWizardHandler) handleDeleteLink(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]
	db := h.gateway.connectionPool.GetDB()

	// Get link details for cleanup
	var aAgent, bAgent, ifaceName string
	var aIfaceID, bIfaceID sql.NullInt64
	err := db.QueryRowContext(r.Context(),
		`SELECT site_a_agent_id, site_b_agent_id, site_a_interface_id, site_b_interface_id, link_name
		 FROM site_to_site_links WHERE id = $1 AND status != 'deleted'`, linkID).Scan(
		&aAgent, &bAgent, &aIfaceID, &bIfaceID, &ifaceName)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Link not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get link: "+err.Error())
		return
	}

	sanitizedName := sanitizeInterfaceName(ifaceName)

	// Delete interfaces on both agents
	h.gateway.agentsMutex.RLock()
	agentA := h.gateway.agents[aAgent]
	agentB := h.gateway.agents[bAgent]
	h.gateway.agentsMutex.RUnlock()

	if agentA != nil {
		h.deleteInterfaceOnAgent(agentA, sanitizedName)
	}
	if agentB != nil {
		h.deleteInterfaceOnAgent(agentB, sanitizedName)
	}

	// Clean up database
	if aIfaceID.Valid {
		_, _ = db.ExecContext(r.Context(), "DELETE FROM wireguard_peers WHERE interface_id = $1", aIfaceID.Int64)
		_, _ = db.ExecContext(r.Context(), "DELETE FROM wireguard_interfaces WHERE id = $1", aIfaceID.Int64)
	}
	if bIfaceID.Valid {
		_, _ = db.ExecContext(r.Context(), "DELETE FROM wireguard_peers WHERE interface_id = $1", bIfaceID.Int64)
		_, _ = db.ExecContext(r.Context(), "DELETE FROM wireguard_interfaces WHERE id = $1", bIfaceID.Int64)
	}

	// Mark link as deleted
	_, _ = db.ExecContext(r.Context(), "UPDATE site_to_site_links SET status = 'deleted', updated_at = NOW() WHERE id = $1", linkID)

	logger.Info("[S2S Wizard] Link %s deleted", linkID)
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Site-to-site link deleted",
	})
}

func (h *SiteToSiteWizardHandler) deleteInterfaceOnAgent(agent *AgentConnection, ifaceName string) {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "delete_wireguard_interface",
			"arguments": map[string]interface{}{
				"interface": ifaceName,
			},
		},
		RequestID: fmt.Sprintf("del-iface-%s-%d", ifaceName, time.Now().UnixNano()),
	}
	if _, err := h.gateway.sendCommandWithTimeout(agent, msg, 15*time.Second); err != nil {
		logger.Info("[S2S Wizard] Warning: Failed to delete interface %s on agent %s: %v", ifaceName, agent.ID, err)
	}
}

// --- Available Agents ---

func (h *SiteToSiteWizardHandler) handleAvailableAgents(w http.ResponseWriter, r *http.Request) {
	h.gateway.agentsMutex.RLock()
	defer h.gateway.agentsMutex.RUnlock()

	db := h.gateway.connectionPool.GetDB()
	var agents []map[string]interface{}

	for id, agent := range h.gateway.agents {
		if agent == nil {
			continue
		}
		var hostname, publicIP string
		_ = db.QueryRowContext(r.Context(), "SELECT COALESCE(agent_hostname, ''), COALESCE(public_ipv4, agent_public_ip, '') FROM agent_configurations WHERE agent_id = $1", id).Scan(&hostname, &publicIP)

		agents = append(agents, map[string]interface{}{
			"agent_id":  id,
			"hostname":  hostname,
			"public_ip": publicIP,
			"connected": true,
		})
	}
	if agents == nil {
		agents = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"agents":  agents,
	})
}

// --- Suggest Subnet ---

func (h *SiteToSiteWizardHandler) handleSuggestSubnet(w http.ResponseWriter, r *http.Request) {
	db := h.gateway.connectionPool.GetDB()

	// Find used subnets
	rows, err := db.QueryContext(r.Context(), "SELECT address FROM wireguard_interfaces WHERE address IS NOT NULL AND address != ''")
	if err != nil {
		h.sendJSON(w, http.StatusOK, map[string]interface{}{"success": true, "subnet": "10.100.50.0/24"})
		return
	}
	defer rows.Close()

	usedThirdOctets := make(map[int]bool)
	for rows.Next() {
		var addr string
		if err := rows.Scan(&addr); err == nil {
			// Parse "10.100.X.0/24" to extract X
			parts := strings.Split(strings.Split(addr, "/")[0], ".")
			if len(parts) >= 3 && parts[0] == "10" && parts[1] == "100" {
				var octet int
				if _, err := fmt.Sscanf(parts[2], "%d", &octet); err == nil {
					usedThirdOctets[octet] = true
				}
			}
		}
	}

	// Find next available in 10.100.x.0/24 range
	for i := 50; i < 250; i++ {
		if !usedThirdOctets[i] {
			h.sendJSON(w, http.StatusOK, map[string]interface{}{
				"success": true,
				"subnet":  fmt.Sprintf("10.100.%d.0/24", i),
			})
			return
		}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"subnet":  "10.100.50.0/24",
	})
}
