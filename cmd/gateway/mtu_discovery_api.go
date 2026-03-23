package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// HandleMTUDiscoveryStart initiates MTU discovery on an agent
func (g *Gateway) HandleMTUDiscoveryStart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req struct {
		Targets []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			TargetIP  string `json:"target_ip"`
			Namespace string `json:"namespace"`
			SourceIF  string `json:"source_if"`
			IPv6      bool   `json:"ipv6"`
			ConfigMTU int    `json:"config_mtu"`
		} `json:"targets"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Targets) == 0 {
		http.Error(w, "No targets specified", http.StatusBadRequest)
		return
	}

	requestID := fmt.Sprintf("mtu-%d", time.Now().UnixNano())

	// Send typed message to agent via WebSocket
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	msg := GatewayMessage{
		Type:      "mtu_discovery_start",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"request_id": requestID,
			"targets":    req.Targets,
		},
	}

	if err := agent.SendCommand(msg); err != nil {
		log.Printf("[MTU Discovery] Failed to send command to agent %s: %v", agentID, err)
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	log.Printf("[MTU Discovery] Started for agent %s with %d targets (request=%s)", agentID, len(req.Targets), requestID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"request_id": requestID,
		"targets":    len(req.Targets),
	})
}

// HandleMTUDiscoveryInterfaces returns interfaces and peers available for MTU testing
func (g *Gateway) HandleMTUDiscoveryInterfaces(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	db := g.connectionPool.GetDB()
	interfaces := make([]map[string]interface{}, 0)

	// WireGuard interfaces + peers
	rows, err := db.Query(`
		SELECT wi.id, wi.interface_name, wi.address, wi.mtu, wi.interface_role,
			wp.id as peer_id, wp.peer_name, wp.allowed_ips, wp.is_connected,
			wp.endpoint, wp.last_handshake
		FROM wireguard_interfaces wi
		LEFT JOIN wireguard_peers wp ON wp.interface_id = wi.id
		WHERE wi.agent_id = $1
		ORDER BY wi.interface_name, wp.peer_name`, agentID)
	if err != nil {
		log.Printf("[MTU Discovery] Failed to query interfaces: %v", err)
		http.Error(w, "Failed to load interfaces", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	currentIF := ""
	var currentGroup map[string]interface{}
	for rows.Next() {
		var ifID int
		var ifName, address, ifRole string
		var mtu int
		var peerID *int
		var peerName, allowedIPs, endpoint *string
		var isConnected *bool
		var latestHandshake *time.Time

		if err := rows.Scan(&ifID, &ifName, &address, &mtu, &ifRole,
			&peerID, &peerName, &allowedIPs, &isConnected, &endpoint, &latestHandshake); err != nil {
			continue
		}

		if ifName != currentIF {
			if currentGroup != nil {
				interfaces = append(interfaces, currentGroup)
			}
			currentGroup = map[string]interface{}{
				"id":       ifID,
				"name":     ifName,
				"address":  address,
				"mtu":      mtu,
				"role":     ifRole,
				"protocol": "wireguard",
				"peers":    make([]map[string]interface{}, 0),
			}
			currentIF = ifName
		}

		if peerID != nil && peerName != nil {
			peer := map[string]interface{}{
				"id":           *peerID,
				"name":         *peerName,
				"is_connected": isConnected != nil && *isConnected,
			}
			if allowedIPs != nil {
				peer["allowed_ips"] = *allowedIPs
			}
			if endpoint != nil {
				peer["endpoint"] = *endpoint
			}
			peers := currentGroup["peers"].([]map[string]interface{})
			currentGroup["peers"] = append(peers, peer)
		}
	}
	if currentGroup != nil {
		interfaces = append(interfaces, currentGroup)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"interfaces": interfaces,
	})
}
