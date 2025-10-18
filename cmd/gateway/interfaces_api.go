package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// InterfaceResponse represents a WireGuard interface with peers
type InterfaceResponse struct {
	ID             int                  `json:"id"`
	AgentID        string               `json:"agent_id"`
	InterfaceName  string               `json:"interface_name"`
	InterfaceType  string               `json:"interface_type"`
	ListenPort     *int                 `json:"listen_port"`
	PublicKey      string               `json:"public_key"`
	Address        []string             `json:"address"`
	DNS            []string             `json:"dns"`
	MTU            int                  `json:"mtu"`
	PreUp          string               `json:"pre_up,omitempty"`
	PostUp         string               `json:"post_up,omitempty"`
	PreDown        string               `json:"pre_down,omitempty"`
	PostDown       string               `json:"post_down,omitempty"`
	ConfigFilePath string               `json:"config_file_path"`
	Status         string               `json:"status"`
	PeerCount      int                  `json:"peer_count"`
	ConnectedPeers int                  `json:"connected_peers"`
	Peers          []PeerResponse       `json:"peers,omitempty"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
	Statistics     *InterfaceStatistics `json:"statistics,omitempty"`
}

// PeerResponse represents a WireGuard peer
type PeerResponse struct {
	ID                  int        `json:"id"`
	PublicKey           string     `json:"public_key"`
	PeerName            string     `json:"peer_name,omitempty"`
	Endpoint            string     `json:"endpoint,omitempty"`
	ConnectedIP         string     `json:"connected_ip,omitempty"`
	AllowedIPs          []string   `json:"allowed_ips"`
	PersistentKeepalive *int       `json:"persistent_keepalive,omitempty"`
	PeerType            string     `json:"peer_type,omitempty"`
	LastHandshake       *time.Time `json:"last_handshake,omitempty"`
	RxBytes             int64      `json:"rx_bytes"`
	TxBytes             int64      `json:"tx_bytes"`
	IsConnected         bool       `json:"is_connected"`
	LatencyMs           *float64   `json:"latency_ms,omitempty"`
}

// InterfaceStatistics represents aggregated statistics for an interface
type InterfaceStatistics struct {
	TotalRxBytes int64   `json:"total_rx_bytes"`
	TotalTxBytes int64   `json:"total_tx_bytes"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
}

// InterfaceCreateRequest represents request to create new interface
type InterfaceCreateRequest struct {
	AgentID       string              `json:"agent_id"`
	InterfaceName string              `json:"interface_name"`
	InterfaceType string              `json:"interface_type"`
	ListenPort    int                 `json:"listen_port"`
	Address       []string            `json:"address"`
	DNS           []string            `json:"dns,omitempty"`
	MTU           int                 `json:"mtu,omitempty"`
	PreUp         string              `json:"pre_up,omitempty"`
	PostUp        string              `json:"post_up,omitempty"`
	PreDown       string              `json:"pre_down,omitempty"`
	PostDown      string              `json:"post_down,omitempty"`
	Peers         []PeerCreateRequest `json:"peers,omitempty"`
}

// PeerCreateRequest represents request to create/add peer
type PeerCreateRequest struct {
	PublicKey           string   `json:"public_key"`
	PeerName            string   `json:"peer_name,omitempty"`
	PresharedKey        string   `json:"preshared_key,omitempty"`
	Endpoint            string   `json:"endpoint,omitempty"`
	AllowedIPs          []string `json:"allowed_ips"`
	PersistentKeepalive *int     `json:"persistent_keepalive,omitempty"`
	PeerType            string   `json:"peer_type,omitempty"`
}

// HandleGetInterfaces returns list of all interfaces with optional filtering


func (g *Gateway) HandleGetInterfaces(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters for filtering
	agentID := r.URL.Query().Get("agent_id")
	interfaceType := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")

	query := `
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, i.listen_port,
			i.public_key, i.address, i.dns, i.mtu, i.pre_up, i.post_up,
			i.pre_down, i.post_down, i.config_file_path, i.status,
			i.created_at, i.updated_at,
			COUNT(p.id) as peer_count,
			COUNT(CASE WHEN tm.is_connected = true THEN 1 END) as connected_peers
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
		LEFT JOIN LATERAL (
			SELECT is_connected
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = i.agent_id
			  AND ptm.interface_name = i.interface_name
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC
			LIMIT 1
		) tm ON true
	`

	conditions := []string{}
	args := []interface{}{}
	argPos := 1

	if agentID != "" {
		conditions = append(conditions, fmt.Sprintf("i.agent_id = $%d", argPos))
		args = append(args, agentID)
		argPos++
	}

	if interfaceType != "" {
		conditions = append(conditions, fmt.Sprintf("i.interface_type = $%d", argPos))
		args = append(args, interfaceType)
		argPos++
	}

	if status != "" {
		conditions = append(conditions, fmt.Sprintf("i.status = $%d", argPos))
		args = append(args, status)
		argPos++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " GROUP BY i.id, i.agent_id, i.interface_name, i.interface_type, i.listen_port, i.public_key, i.address, i.dns, i.mtu, i.pre_up, i.post_up, i.pre_down, i.post_down, i.config_file_path, i.status, i.created_at, i.updated_at"
	query += " ORDER BY i.agent_id, i.interface_name"

	rows, err := g.dbManager.GetDB().Query(query, args...)
	if err != nil {
		log.Printf("ERROR: Failed to query interfaces: %v", err)
		http.Error(w, "Failed to retrieve interfaces", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	interfaces := []InterfaceResponse{}
	for rows.Next() {
		var iface InterfaceResponse
		var addressStr, dnsStr sql.NullString

		err := rows.Scan(
			&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType,
			&iface.ListenPort, &iface.PublicKey, &addressStr, &dnsStr, &iface.MTU,
			&iface.PreUp, &iface.PostUp, &iface.PreDown, &iface.PostDown,
			&iface.ConfigFilePath, &iface.Status, &iface.CreatedAt, &iface.UpdatedAt,
			&iface.PeerCount, &iface.ConnectedPeers,
		)
		if err != nil {
			log.Printf("ERROR: Failed to scan interface: %v", err)
			continue
		}

		// Parse comma-separated addresses and DNS
		if addressStr.Valid && addressStr.String != "" {
			iface.Address = strings.Split(addressStr.String, ",")
		} else {
			iface.Address = []string{}
		}

		if dnsStr.Valid && dnsStr.String != "" {
			iface.DNS = strings.Split(dnsStr.String, ",")
		} else {
			iface.DNS = []string{}
		}

		interfaces = append(interfaces, iface)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, interfaces)
}

// HandleGetInterface returns single interface with peers
func (g *Gateway) HandleGetInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get interface details
	query := `
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, i.listen_port,
			i.public_key, i.address, i.dns, i.mtu, i.pre_up, i.post_up,
			i.pre_down, i.post_down, i.config_file_path, i.status,
			i.created_at, i.updated_at,
			COUNT(p.id) as peer_count,
			COUNT(CASE WHEN tm.is_connected = true THEN 1 END) as connected_peers
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
		LEFT JOIN LATERAL (
			SELECT is_connected
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = i.agent_id
			  AND ptm.interface_name = i.interface_name
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC
			LIMIT 1
		) tm ON true
		WHERE i.id = $1
		GROUP BY i.id
	`

	var iface InterfaceResponse
	var addressStr, dnsStr sql.NullString

	err := g.dbManager.GetDB().QueryRow(query, interfaceID).Scan(
		&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType,
		&iface.ListenPort, &iface.PublicKey, &addressStr, &dnsStr, &iface.MTU,
		&iface.PreUp, &iface.PostUp, &iface.PreDown, &iface.PostDown,
		&iface.ConfigFilePath, &iface.Status, &iface.CreatedAt, &iface.UpdatedAt,
		&iface.PeerCount, &iface.ConnectedPeers,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("ERROR: Failed to query interface: %v", err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Parse addresses and DNS
	if addressStr.Valid && addressStr.String != "" {
		iface.Address = strings.Split(addressStr.String, ",")
	} else {
		iface.Address = []string{}
	}

	if dnsStr.Valid && dnsStr.String != "" {
		iface.DNS = strings.Split(dnsStr.String, ",")
	} else {
		iface.DNS = []string{}
	}

	// Get peers for this interface with latest traffic metrics
	peersQuery := `
		SELECT
			p.id, p.public_key, p.peer_name, p.endpoint,
			COALESCE(tm.connected_ip, p.connected_ip) as connected_ip,
			p.allowed_ips,
			p.persistent_keepalive, p.peer_type,
			COALESCE(tm.last_handshake, p.last_handshake) as last_handshake,
			COALESCE(tm.rx_bytes, p.rx_bytes) as rx_bytes,
			COALESCE(tm.tx_bytes, p.tx_bytes) as tx_bytes,
			COALESCE(tm.is_connected, false) as is_connected,
			p.latency_ms
		FROM wireguard_peers p
		LEFT JOIN LATERAL (
			SELECT connected_ip, last_handshake, rx_bytes, tx_bytes, is_connected
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = $2
			  AND ptm.interface_name = $3
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC
			LIMIT 1
		) tm ON true
		WHERE p.interface_id = $1
		ORDER BY p.peer_name, p.public_key
	`

	peerRows, err := g.dbManager.GetDB().Query(peersQuery, interfaceID, iface.AgentID, iface.InterfaceName)
	if err != nil {
		log.Printf("ERROR: Failed to query peers: %v", err)
	} else {
		defer func() {
			if err := peerRows.Close(); err != nil {
				// Failed to close peerRows
			}
		}()

		peers := []PeerResponse{}
		for peerRows.Next() {
			var peer PeerResponse
			var allowedIPsStr sql.NullString

			err := peerRows.Scan(
				&peer.ID, &peer.PublicKey, &peer.PeerName, &peer.Endpoint,
				&peer.ConnectedIP, &allowedIPsStr, &peer.PersistentKeepalive,
				&peer.PeerType, &peer.LastHandshake, &peer.RxBytes, &peer.TxBytes,
				&peer.IsConnected, &peer.LatencyMs,
			)
			if err != nil {
				log.Printf("ERROR: Failed to scan peer: %v", err)
				continue
			}

			if allowedIPsStr.Valid && allowedIPsStr.String != "" {
				peer.AllowedIPs = strings.Split(allowedIPsStr.String, ",")
			} else {
				peer.AllowedIPs = []string{}
			}

			peers = append(peers, peer)
		}
		iface.Peers = peers
	}

	// Get statistics from metrics table
	statsQuery := `
		SELECT
			COALESCE(SUM(rx_bytes), 0) as total_rx,
			COALESCE(SUM(tx_bytes), 0) as total_tx,
			COALESCE(AVG(latency_ms), 0) as avg_latency
		FROM wireguard_metrics_timeseries
		WHERE agent_id = $1 AND interface_name = $2
		AND time > NOW() - INTERVAL '1 hour'
	`

	var stats InterfaceStatistics
	err = g.dbManager.GetDB().QueryRow(statsQuery, iface.AgentID, iface.InterfaceName).Scan(
		&stats.TotalRxBytes, &stats.TotalTxBytes, &stats.AvgLatencyMs,
	)
	if err == nil {
		iface.Statistics = &stats
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, iface)
}

// HandleCreateInterface creates new interface via agent command
func (g *Gateway) HandleCreateInterface(w http.ResponseWriter, r *http.Request) {
	var req InterfaceCreateRequest
 if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.AgentID == "" || req.InterfaceName == "" || req.InterfaceType == "" {
		http.Error(w, "agent_id, interface_name, and interface_type are required", http.StatusBadRequest)
		return
	}

	if len(req.Address) == 0 {
		http.Error(w, "at least one address is required", http.StatusBadRequest)
		return
	}

	// Set defaults
	if req.MTU == 0 {
		req.MTU = 1420
	}

	// Build WireGuard config content
	configContent := g.buildWireGuardConfig(req)

	// Send command to agent
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	// Execute command via WebSocket
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "update_wireguard_config",
			"arguments": map[string]interface{}{
				"interface": req.InterfaceName,
				"config":    configContent,
			},
		},
		RequestID: fmt.Sprintf("create-interface-%s-%d", req.InterfaceName, time.Now().Unix()),
	}

	// Send command and wait for response (with timeout)
	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to send command to agent: %v", err)
		http.Error(w, fmt.Sprintf("Failed to communicate with agent: %v", err), http.StatusInternalServerError)
		return
	}

	// Check if command succeeded
	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		log.Printf("ERROR: Agent command failed: %s", errorMsg)
		http.Error(w, fmt.Sprintf("Agent failed to create interface: %s", errorMsg), http.StatusInternalServerError)
		return
	}

	// SUCCESS - Now store in database (agent has confirmed it worked)
	log.Printf("SUCCESS: Agent %s created interface %s, storing in database", req.AgentID, req.InterfaceName)

	// Log system activity event for interface creation
	userEmail := r.Context().Value("user_email")
	userID := r.Context().Value("user_id")
	if userEmail == nil {
		userEmail = "system"
	}
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceCreated(userID.(string), userEmail.(string), "", req.InterfaceName, req.InterfaceType, req.AgentID, nil)

	// Note: The agent will send wireguard_interface_sync message which will populate the database
	// We return success to frontend immediately
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"success":        true,
		"message":        fmt.Sprintf("Interface %s created successfully", req.InterfaceName),
		"agent_response": response.Data["result"],
	})
}

// HandleUpdateInterface updates existing interface via agent command
func (g *Gateway) HandleUpdateInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	var req InterfaceCreateRequest
 if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get existing interface to retrieve agent_id
	var agentID, interfaceName string
	err := g.dbManager.GetDB().QueryRow(
		"SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1",
		interfaceID,
	).Scan(&agentID, &interfaceName)

	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("ERROR: Failed to query interface: %v", err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Use existing agent_id and interface_name if not provided
	if req.AgentID == "" {
		req.AgentID = agentID
	}
	if req.InterfaceName == "" {
		req.InterfaceName = interfaceName
	}

	// Build updated config
	configContent := g.buildWireGuardConfig(req)

	// Send command to agent
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "update_wireguard_config",
			"arguments": map[string]interface{}{
				"interface": req.InterfaceName,
				"config":    configContent,
			},
		},
		RequestID: fmt.Sprintf("update-interface-%s-%d", req.InterfaceName, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to communicate with agent: %v", err), http.StatusInternalServerError)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		http.Error(w, fmt.Sprintf("Agent failed to update interface: %s", errorMsg), http.StatusInternalServerError)
		return
	}

	log.Printf("SUCCESS: Agent %s updated interface %s", req.AgentID, req.InterfaceName)

	// Log system activity event for interface update
	userEmail := r.Context().Value("user_email")
	userID := r.Context().Value("user_id")
	if userEmail == nil {
		userEmail = "system"
	}
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceUpdated(userID.(string), userEmail.(string), interfaceID, req.InterfaceName, nil)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Interface %s updated successfully", req.InterfaceName),
	})
}

// HandleDeleteInterface deletes interface via agent command
func (g *Gateway) HandleDeleteInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get interface details
	var agentID, interfaceName string
	err := g.dbManager.GetDB().QueryRow(
		"SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1",
		interfaceID,
	).Scan(&agentID, &interfaceName)

	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Send stop command to agent
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "stop_wireguard_interface",
			"arguments": map[string]interface{}{
				"interface": interfaceName,
			},
		},
		RequestID: fmt.Sprintf("delete-interface-%s-%d", interfaceName, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to communicate with agent: %v", err), http.StatusInternalServerError)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		http.Error(w, fmt.Sprintf("Agent failed to stop interface: %s", errorMsg), http.StatusInternalServerError)
		return
	}

	// Delete from database
	_, err = g.dbManager.GetDB().Exec("DELETE FROM wireguard_interfaces WHERE id = $1", interfaceID)
	if err != nil {
		log.Printf("ERROR: Failed to delete interface from database: %v", err)
		http.Error(w, "Failed to delete interface from database", http.StatusInternalServerError)
		return
	}

	log.Printf("SUCCESS: Deleted interface %s from agent %s", interfaceName, agentID)

	// Log system activity event for interface deletion
	userEmail := r.Context().Value("user_email")
	userID := r.Context().Value("user_id")
	if userEmail == nil {
		userEmail = "system"
	}
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceDeleted(userID.(string), userEmail.(string), interfaceID, interfaceName, agentID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Interface %s deleted successfully", interfaceName),
	})
}

// buildWireGuardConfig builds WireGuard .conf file content
func (g *Gateway) buildWireGuardConfig(req InterfaceCreateRequest) string {
	var config strings.Builder

	config.WriteString("[Interface]\n")
	config.WriteString(fmt.Sprintf("Address = %s\n", strings.Join(req.Address, ", ")))
	config.WriteString(fmt.Sprintf("ListenPort = %d\n", req.ListenPort))

	if len(req.DNS) > 0 {
		config.WriteString(fmt.Sprintf("DNS = %s\n", strings.Join(req.DNS, ", ")))
	}

	if req.MTU > 0 {
		config.WriteString(fmt.Sprintf("MTU = %d\n", req.MTU))
	}

	if req.PreUp != "" {
		config.WriteString(fmt.Sprintf("PreUp = %s\n", req.PreUp))
	}
	if req.PostUp != "" {
		config.WriteString(fmt.Sprintf("PostUp = %s\n", req.PostUp))
	}
	if req.PreDown != "" {
		config.WriteString(fmt.Sprintf("PreDown = %s\n", req.PreDown))
	}
	if req.PostDown != "" {
		config.WriteString(fmt.Sprintf("PostDown = %s\n", req.PostDown))
	}

	// Add peers
	for _, peer := range req.Peers {
		config.WriteString("\n[Peer]\n")
		config.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))

		if peer.PresharedKey != "" {
			config.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
		}

		if len(peer.AllowedIPs) > 0 {
			config.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(peer.AllowedIPs, ", ")))
		}

		if peer.Endpoint != "" {
			config.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
		}

		if peer.PersistentKeepalive != nil && *peer.PersistentKeepalive > 0 {
			config.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", *peer.PersistentKeepalive))
		}
	}

	return config.String()
}

// sendCommandWithTimeout sends command to agent and waits for response
func (g *Gateway) sendCommandWithTimeout(agent *AgentConnection, msg GatewayMessage, timeout time.Duration) (*GatewayMessage, error) {
	// Create response channel
	responseChan := make(chan *GatewayMessage, 1)

	// Register response handler
	g.pendingCommandsMutex.Lock()
	if g.pendingCommands == nil {
		g.pendingCommands = make(map[string]chan *GatewayMessage)
	}
	g.pendingCommands[msg.RequestID] = responseChan
	g.pendingCommandsMutex.Unlock()

	// Cleanup on exit
	defer func() {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, msg.RequestID)
		g.pendingCommandsMutex.Unlock()
		close(responseChan)
	}()

	// Send command
 if err := agent.Conn.WriteJSON(msg); err != nil {
		return nil, fmt.Errorf("failed to send command: %w", err)
	}

	// Wait for response with timeout
	select {
	case response := <-responseChan:
		return response, nil
	case <-time.After(timeout):
		return nil, fmt.Errorf("command timeout after %v", timeout)
	}
}

// GetAgentByID returns agent connection by agent ID
func (g *Gateway) GetAgentByID(agentID string) *AgentConnection {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	for _, agent := range g.agents {
		if agent.ID == agentID {
			return agent
		}
	}
	return nil
}
