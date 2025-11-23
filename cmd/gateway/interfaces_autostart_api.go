package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// AutostartRequest represents the request body for setting autostart
type AutostartRequest struct {
	Autostart bool `json:"autostart"`
}

// HandleSetInterfaceAutostart enables or disables autostart for an interface
// For regular interfaces: uses systemctl enable/disable wg-quick@interface
// For overlay_providers: activates/deactivates all namespace peers with autostart
func (g *Gateway) HandleSetInterfaceAutostart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceIDStr := vars["id"]

	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	var req AutostartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	db := g.dbManager.GetDB()

	// Get interface details
	var agentID, interfaceName, interfaceRole string
	err = db.QueryRow(`
		SELECT agent_id, interface_name, COALESCE(interface_role, 'server')
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&agentID, &interfaceName, &interfaceRole)

	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", interfaceID, err)
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}

	// Get connected agent
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	var commandType string
	var commandData map[string]interface{}

	if interfaceRole == "overlay_providers" {
		// For overlay_providers, we need to set autostart for all namespace peers
		commandType = "set_overlay_autostart"
		commandData = map[string]interface{}{
			"command":      commandType,
			"interface_id": interfaceID,
			"autostart":    req.Autostart,
		}

		// Also update all peers on this interface with overlay_autostart
		_, err = db.Exec(`
			UPDATE wireguard_peers
			SET overlay_autostart = $1
			WHERE interface_id = $2 AND network_namespace IS NOT NULL
		`, req.Autostart, interfaceID)
		if err != nil {
			log.Printf("WARN: Failed to update peer autostart flags: %v", err)
		}
	} else {
		// For regular interfaces, use systemctl enable/disable
		commandType = "set_interface_autostart"
		commandData = map[string]interface{}{
			"command":        commandType,
			"interface_name": interfaceName,
			"autostart":      req.Autostart,
		}
	}

	// Send command to agent
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data:      commandData,
		RequestID: fmt.Sprintf("autostart-%d-%d", interfaceID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to send autostart command: %v", err)
		http.Error(w, fmt.Sprintf("Failed to communicate with agent: %v", err), http.StatusInternalServerError)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		log.Printf("ERROR: Agent failed to set autostart: %s", errorMsg)
		http.Error(w, fmt.Sprintf("Agent failed: %s", errorMsg), http.StatusInternalServerError)
		return
	}

	// Update database
	systemdEnabled := false
	if interfaceRole != "overlay_providers" {
		systemdEnabled = req.Autostart
	}

	_, err = db.Exec(`
		UPDATE wireguard_interfaces
		SET autostart = $1, systemd_enabled = $2, updated_at = NOW()
		WHERE id = $3
	`, req.Autostart, systemdEnabled, interfaceID)

	if err != nil {
		log.Printf("WARN: Failed to update autostart in database: %v", err)
	}

	log.Printf("SUCCESS: Set autostart=%v for interface %s (role=%s)", req.Autostart, interfaceName, interfaceRole)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":         true,
		"autostart":       req.Autostart,
		"systemd_enabled": systemdEnabled,
		"interface_role":  interfaceRole,
		"message":         fmt.Sprintf("Autostart %s for %s", map[bool]string{true: "enabled", false: "disabled"}[req.Autostart], interfaceName),
	})
}

// HandleGetAutostartInterfaces returns all interfaces with autostart enabled for an agent
func (g *Gateway) HandleGetAutostartInterfaces(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	db := g.dbManager.GetDB()

	// Get regular interfaces with autostart
	rows, err := db.Query(`
		SELECT id, interface_name, interface_role, autostart, systemd_enabled
		FROM wireguard_interfaces
		WHERE agent_id = $1 AND autostart = true
		ORDER BY interface_name
	`, agentID)
	if err != nil {
		log.Printf("ERROR: Failed to query autostart interfaces: %v", err)
		http.Error(w, "Failed to query interfaces", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type AutostartInterface struct {
		ID             int    `json:"id"`
		InterfaceName  string `json:"interface_name"`
		InterfaceRole  string `json:"interface_role"`
		Autostart      bool   `json:"autostart"`
		SystemdEnabled bool   `json:"systemd_enabled"`
	}

	interfaces := []AutostartInterface{}
	for rows.Next() {
		var iface AutostartInterface
		if err := rows.Scan(&iface.ID, &iface.InterfaceName, &iface.InterfaceRole, &iface.Autostart, &iface.SystemdEnabled); err != nil {
			continue
		}
		interfaces = append(interfaces, iface)
	}

	// Get overlay peers with autostart
	peerRows, err := db.Query(`
		SELECT p.id, p.peer_name, i.interface_name, p.overlay_autostart
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1 AND p.overlay_autostart = true AND p.network_namespace IS NOT NULL
		ORDER BY p.peer_name
	`, agentID)
	if err != nil {
		log.Printf("WARN: Failed to query autostart peers: %v", err)
	} else {
		defer peerRows.Close()
	}

	type AutostartPeer struct {
		ID            int    `json:"id"`
		PeerName      string `json:"peer_name"`
		InterfaceName string `json:"interface_name"`
		Autostart     bool   `json:"autostart"`
	}

	peers := []AutostartPeer{}
	if peerRows != nil {
		for peerRows.Next() {
			var peer AutostartPeer
			if err := peerRows.Scan(&peer.ID, &peer.PeerName, &peer.InterfaceName, &peer.Autostart); err != nil {
				continue
			}
			peers = append(peers, peer)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interfaces":    interfaces,
		"overlay_peers": peers,
	})
}
