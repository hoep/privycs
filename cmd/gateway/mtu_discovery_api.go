package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// HandleMTUDiscoveryStart initiates MTU discovery on an agent
func (g *Gateway) HandleMTUDiscoveryStart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req struct {
		Targets []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			TargetIP    string `json:"target_ip"`
			TargetIPAlt string `json:"target_ip_alt"`
			Namespace   string `json:"namespace"`
			SourceIF    string `json:"source_if"`
			IPv6        bool   `json:"ipv6"`
			ConfigMTU   int    `json:"config_mtu"`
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
			// Client MTU depends on interface role:
			// overlay_clients (shielded): 1340 (double encapsulation)
			// normal: 1420 (single encapsulation)
			clientMTU := 1420
			if ifRole == "overlay_clients" {
				clientMTU = 1340
			}
			currentGroup = map[string]interface{}{
				"id":         ifID,
				"name":       ifName,
				"address":    address,
				"mtu":        mtu,
				"client_mtu": clientMTU,
				"role":       ifRole,
				"protocol":   "wireguard",
				"peers":      make([]map[string]interface{}, 0),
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

			// Determine best ping target based on peer type
			pingTarget := ""
			if allowedIPs != nil {
				firstCIDR := strings.SplitN(*allowedIPs, ",", 2)[0]
				firstCIDR = strings.TrimSpace(firstCIDR)
				ip := strings.SplitN(firstCIDR, "/", 2)[0]
				prefix := ""
				if len(strings.SplitN(firstCIDR, "/", 2)) > 1 {
					prefix = strings.SplitN(firstCIDR, "/", 2)[1]
				}

				if prefix == "32" || prefix == "128" || prefix == "" {
					// Host IP -- ping directly (overlay_clients, normal peers)
					pingTarget = ip
				} else if prefix != "0" && !strings.Contains(ip, ":") {
					// Subnet -- try .1 and .254 as gateway candidates
					// e.g. 10.60.10.0/24 -> try 10.60.10.1, 10.60.10.254
					parts := strings.Split(ip, ".")
					if len(parts) == 4 {
						parts[3] = "1"
						pingTarget = strings.Join(parts, ".")
						peer["ping_target_alt"] = strings.Join([]string{parts[0], parts[1], parts[2], "254"}, ".")
					}
				}
			}

			// Overlay providers: use endpoint IP (they have 0.0.0.0/0 as allowed_ips)
			if (ifRole == "overlay_providers" || pingTarget == "" || pingTarget == "0.0.0.0") && endpoint != nil && *endpoint != "" {
				// Extract IP from endpoint (format: IP:port or [IPv6]:port)
				ep := *endpoint
				if strings.HasPrefix(ep, "[") {
					ep = strings.TrimPrefix(ep, "[")
					ep = strings.SplitN(ep, "]", 2)[0]
				} else {
					ep = strings.SplitN(ep, ":", 2)[0]
				}
				pingTarget = ep
			}

			peer["ping_target"] = pingTarget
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
