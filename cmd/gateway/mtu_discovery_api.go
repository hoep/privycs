package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// isPingTarget accepts an address or the host name of a peer's endpoint.
func isPingTarget(target string) bool {
	return net.ParseIP(target) != nil || isValidFQDN(target)
}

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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if len(req.Targets) == 0 {
		respondWithError(w, http.StatusBadRequest, "No targets specified", nil)
		return
	}

	for _, t := range req.Targets {
		if !isPingTarget(t.TargetIP) || (t.TargetIPAlt != "" && !isPingTarget(t.TargetIPAlt)) {
			respondWithError(w, http.StatusBadRequest,
				fmt.Sprintf("%s has no address to measure", t.Name), nil)
			return
		}
	}

	requestID := fmt.Sprintf("mtu-%d", time.Now().UnixNano())

	// Send typed message to agent via WebSocket
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		respondSiteOffline(w)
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
		logger.Info("[MTU Discovery] Failed to send command to agent %s: %v", agentID, err)
		respondSiteOffline(w)
		return
	}

	logger.Info("[MTU Discovery] Started for agent %s with %d targets (request=%s)", agentID, len(req.Targets), requestID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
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
	rows, err := repository.NewMTUDiscoverySQL(db).ListWireGuardInterfacesWithPeersRows(r.Context(), agentID)
	if err != nil {
		logger.Info("[MTU Discovery] Failed to query interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load interfaces", nil)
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
			// overlay_clients (shielded): services.RecommendedMTU (double encapsulation)
			// normal: 1420 (single encapsulation)
			clientMTU := 1420
			if ifRole == "overlay_clients" {
				clientMTU = services.RecommendedMTU("overlay_clients")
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

			// Overlay providers: ping 1.1.1.1 from INSIDE the namespace
			// Namespace convention: ns-{peer_name}
			if ifRole == "overlay_providers" && peerName != nil {
				pingTarget = "1.1.1.1"
				peer["namespace"] = "ns-" + *peerName
			} else if (pingTarget == "" || pingTarget == "0.0.0.0") && endpoint != nil && *endpoint != "" {
				// Fallback: use endpoint IP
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
	if err := rows.Err(); err != nil {
		logger.Info("[MTU Discovery] Failed to query interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load interfaces", nil)
		return
	}
	if currentGroup != nil {
		interfaces = append(interfaces, currentGroup)
	}

	// OpenVPN interfaces + clients
	ovpnRows, err := repository.NewMTUDiscoverySQL(db).ListOpenVPNInterfacesWithClientsRows(r.Context(), agentID)
	if err == nil {
		currentIF = ""
		currentGroup = nil
		for ovpnRows.Next() {
			var ifID int
			var ifName, ifRole, deviceType string
			var clientID *int
			var clientName, assignedIP *string
			var isConn *bool

			if err := ovpnRows.Scan(&ifID, &ifName, &ifRole, &deviceType,
				&clientID, &clientName, &assignedIP, &isConn); err != nil {
				continue
			}

			if ifName != currentIF {
				if currentGroup != nil {
					interfaces = append(interfaces, currentGroup)
				}
				// OpenVPN MTU: 1420 normal, 1320 overlay
				ovpnMTU := 1420
				clientMTU := 1420
				if ifRole == "overlay_clients" {
					ovpnMTU = 1320
					clientMTU = 1320
				}
				currentGroup = map[string]interface{}{
					"id":         ifID,
					"name":       ifName,
					"address":    "",
					"mtu":        ovpnMTU,
					"client_mtu": clientMTU,
					"role":       ifRole,
					"protocol":   "openvpn",
					"peers":      make([]map[string]interface{}, 0),
				}
				currentIF = ifName
			}

			if clientID != nil && clientName != nil {
				ip := ""
				if assignedIP != nil {
					ip = *assignedIP
				}
				peer := map[string]interface{}{
					"id":           *clientID,
					"name":         *clientName,
					"is_connected": isConn != nil && *isConn,
					"allowed_ips":  ip,
					"ping_target":  ip,
				}
				peers := currentGroup["peers"].([]map[string]interface{})
				currentGroup["peers"] = append(peers, peer)
			}
		}
		_ = ovpnRows.Close()
		if currentGroup != nil {
			interfaces = append(interfaces, currentGroup)
		}
	}
	if err == nil {
		err = ovpnRows.Err()
	}
	if err != nil {
		logger.Error("Failed to load the OpenVPN interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the OpenVPN interfaces", nil)
		return
	}

	// IPSec interfaces + connections
	ipsecRows, err := repository.NewMTUDiscoverySQL(db).ListIPSecInterfacesWithConnectionsRows(r.Context(), agentID)
	if err == nil {
		currentIF = ""
		currentGroup = nil
		for ipsecRows.Next() {
			var ifID int
			var ifName, ifRole string
			var connID *int
			var connName, virtualIP, remoteAddr *string
			var isConn *bool

			if err := ipsecRows.Scan(&ifID, &ifName, &ifRole,
				&connID, &connName, &virtualIP, &isConn, &remoteAddr); err != nil {
				continue
			}

			if ifName != currentIF {
				if currentGroup != nil {
					interfaces = append(interfaces, currentGroup)
				}
				// IPSec MTU: 1400 normal, 1320 overlay
				ipsecMTU := 1400
				clientMTU := 1400
				if ifRole == "overlay_clients" {
					ipsecMTU = 1320
					clientMTU = 1320
				}
				currentGroup = map[string]interface{}{
					"id":         ifID,
					"name":       ifName,
					"address":    "",
					"mtu":        ipsecMTU,
					"client_mtu": clientMTU,
					"role":       ifRole,
					"protocol":   "ipsec",
					"peers":      make([]map[string]interface{}, 0),
				}
				currentIF = ifName
			}

			if connID != nil && connName != nil {
				// IPSec: ping the virtual IP if available, else remote address
				pingTarget := ""
				if virtualIP != nil && *virtualIP != "" {
					pingTarget = *virtualIP
				} else if remoteAddr != nil && *remoteAddr != "" {
					pingTarget = *remoteAddr
				}
				peer := map[string]interface{}{
					"id":           *connID,
					"name":         *connName,
					"is_connected": isConn != nil && *isConn,
					"ping_target":  pingTarget,
				}
				if virtualIP != nil {
					peer["allowed_ips"] = *virtualIP
				}
				// IPSec overlay: use ipsec namespace
				if ifRole == "overlay_clients" && connName != nil {
					peer["namespace"] = "ns-ipsec-" + *connName
					peer["ping_target"] = "1.1.1.1"
				}
				peers := currentGroup["peers"].([]map[string]interface{})
				currentGroup["peers"] = append(peers, peer)
			}
		}
		_ = ipsecRows.Close()
		if currentGroup != nil {
			interfaces = append(interfaces, currentGroup)
		}
	}
	if err == nil {
		err = ipsecRows.Err()
	}
	if err != nil {
		logger.Error("Failed to load the IPSec interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the IPSec interfaces", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"interfaces": interfaces,
	})
}
