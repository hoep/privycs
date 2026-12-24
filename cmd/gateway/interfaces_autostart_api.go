package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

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
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	var req AutostartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	autostartRepo := repository.NewInterfaceAutostartSQL(g.dbManager.GetDB())

	// Get interface details. obfuscation_enabled is required so the agent
	// picks the right systemd unit template (wg-quick@ vs awg-quick@) —
	// otherwise an AWG interface gets enabled as the wrong unit.
	var agentID, interfaceName, interfaceRole string
	var obfuscationEnabled bool
	err = autostartRepo.GetInterfaceAutostartDetailsRow(r.Context(), interfaceID).
		Scan(&agentID, &interfaceName, &interfaceRole, &obfuscationEnabled)

	if err != nil {
		logger.Error("Failed to get interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	// Get connected agent
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		respondSiteOffline(w)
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
		err = autostartRepo.SetPeersOverlayAutostart(r.Context(), req.Autostart, interfaceID)
		if err != nil {
			logger.Warning("Failed to update peer autostart flags: %v", err)
		}
	} else {
		// For regular interfaces, use systemctl enable/disable. The agent
		// needs obfuscation_enabled to choose between wg-quick@ and
		// awg-quick@ units.
		commandType = "set_interface_autostart"
		commandData = map[string]interface{}{
			"command":             commandType,
			"interface_name":      interfaceName,
			"autostart":           req.Autostart,
			"obfuscation_enabled": obfuscationEnabled,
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
		logger.Error("Failed to send autostart command: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		logger.Error("Agent failed to set autostart: %s", errorMsg)
		respondWithError(w, http.StatusInternalServerError, "Agent failed: "+errorMsg, nil)
		return
	}

	// Update database
	systemdEnabled := false
	if interfaceRole != "overlay_providers" {
		systemdEnabled = req.Autostart
	}

	err = autostartRepo.SetInterfaceAutostart(r.Context(), req.Autostart, systemdEnabled, interfaceID)

	if err != nil {
		logger.Warning("Failed to update autostart in database: %v", err)
	}

	logger.Info("Set autostart=%v for interface %s (role=%s)", req.Autostart, interfaceName, interfaceRole)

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
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	autostartRepo := repository.NewInterfaceAutostartSQL(g.dbManager.GetDB())

	// Get regular interfaces with autostart
	rows, err := autostartRepo.ListAutostartInterfacesRows(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to query autostart interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query interfaces", nil)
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
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query autostart interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query interfaces", nil)
		return
	}

	// Get overlay peers with autostart
	peerRows, err := autostartRepo.ListAutostartOverlayPeersRows(r.Context(), agentID)
	if err != nil {
		logger.Warning("Failed to query autostart peers: %v", err)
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
	logIncompleteRead("the autostart peers", peerRows, nil)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interfaces":    interfaces,
		"overlay_peers": peers,
	})
}

// GetAutostartOverlayPeersForAgent returns overlay peers with autostart for an agent (for WebSocket command)
func (g *Gateway) GetAutostartOverlayPeersForAgent(agentID string) ([]map[string]interface{}, error) {
	// Get all overlay peers with autostart=true including full config data
	// Must include overlay_veth_subnet, private_key, preshared_key, wg_interface_ip
	// for the agent to create namespaces with veth pairs and WireGuard tunnels
	rows, err := repository.NewInterfaceAutostartSQL(g.dbManager.GetDB()).
		ListAutostartOverlayPeerConfigsRows(context.Background(), agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query autostart peers: %w", err)
	}
	defer rows.Close()

	peers := []map[string]interface{}{}
	for rows.Next() {
		var (
			peerID, interfaceID                               int
			peerName, interfaceName, publicKey, wgInterfaceIP string
			endpoint, allowedIPs, namespace, vethSubnet       *string
			presharedKeyEnc, privateKeyEnc                    *string
			persistentKeepalive                               *int
		)

		if err := rows.Scan(&peerID, &peerName, &interfaceID, &interfaceName,
			&publicKey, &endpoint, &allowedIPs, &persistentKeepalive, &namespace,
			&vethSubnet, &privateKeyEnc, &presharedKeyEnc, &wgInterfaceIP); err != nil {
			logger.Warning("Failed to scan autostart peer: %v", err)
			continue
		}

		peer := map[string]interface{}{
			"peer_id":        peerID,
			"peer_name":      peerName,
			"interface_id":   interfaceID,
			"interface_name": interfaceName,
			"public_key":     publicKey,
			"autostart":      true,
		}

		if endpoint != nil {
			peer["endpoint"] = *endpoint
		}
		if allowedIPs != nil {
			peer["allowed_ips"] = *allowedIPs
		}
		if persistentKeepalive != nil {
			peer["persistent_keepalive"] = *persistentKeepalive
		}
		if namespace != nil {
			peer["network_namespace"] = *namespace
		}
		if vethSubnet != nil && *vethSubnet != "" {
			peer["veth_subnet"] = *vethSubnet
		}
		if wgInterfaceIP != "" {
			peer["wg_interface_ip"] = wgInterfaceIP
		}
		// Decrypt keys before sending to agent
		if privateKeyEnc != nil && *privateKeyEnc != "" {
			if g.agentKeyManager != nil {
				if decKey, err := g.agentKeyManager.DecryptWithAgentKey(agentID, *privateKeyEnc); err == nil {
					peer["private_key"] = decKey
				} else if decKey, err := g.agentKeyManager.decryptKey(*privateKeyEnc); err == nil {
					peer["private_key"] = decKey
				}
			}
		}
		if presharedKeyEnc != nil && *presharedKeyEnc != "" {
			if g.agentKeyManager != nil {
				if decPSK, err := g.agentKeyManager.DecryptWithAgentKey(agentID, *presharedKeyEnc); err == nil {
					peer["preshared_key"] = decPSK
				} else if decPSK, err := g.agentKeyManager.decryptKey(*presharedKeyEnc); err == nil {
					peer["preshared_key"] = decPSK
				}
			}
		}

		peers = append(peers, peer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query autostart peers: %w", err)
	}

	logger.Info("Found %d autostart overlay peers for agent %s", len(peers), agentID)
	return peers, nil
}

// handleGetAutostartOverlayPeers handles WebSocket request from agent for autostart peers
func (g *Gateway) handleGetAutostartOverlayPeers(agent *AgentConnection, msg GatewayMessage) {
	peers, err := g.GetAutostartOverlayPeersForAgent(agent.ID)
	if err != nil {
		logger.Error("Failed to get autostart peers for %s: %v", agent.ID, err)
		_ = agent.SendMessage(GatewayMessage{
			Type:      "autostart_overlay_peers_response",
			AgentID:   agent.ID,
			Timestamp: time.Now(),
			RequestID: msg.RequestID,
			Data: map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			},
		})
		return
	}

	logger.Info("Sending %d autostart overlay peers to agent %s", len(peers), agent.ID)
	_ = agent.SendMessage(GatewayMessage{
		Type:      "autostart_overlay_peers_response",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		RequestID: msg.RequestID,
		Data: map[string]interface{}{
			"success": true,
			"peers":   peers,
			"count":   len(peers),
		},
	})
}

// enableAutostartAfterCreate enables boot autostart for a freshly created
// interface with the same agent command the autostart toggle sends
// (set_interface_autostart -> systemctl enable wg-quick@/awg-quick@). The
// interface already exists at this point, so a failure is logged and does not
// undo the creation; the agent's next snapshot reports the real systemd state
// to the database either way.
func (g *Gateway) enableAutostartAfterCreate(agent *AgentConnection, req InterfaceCreateRequest) {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command":             "set_interface_autostart",
			"interface_name":      req.InterfaceName,
			"autostart":           true,
			"obfuscation_enabled": req.ObfuscationEnabled,
		},
		RequestID: fmt.Sprintf("autostart-create-%s-%d", req.InterfaceName, time.Now().UnixNano()),
	}
	response, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		logger.Warning("Interface %s created, but enabling autostart failed: %v", req.InterfaceName, err)
		return
	}
	if ok, _ := response.Data["success"].(bool); !ok {
		errMsg, _ := response.Data["error"].(string)
		logger.Warning("Interface %s created, but the agent did not enable autostart: %s", req.InterfaceName, errMsg)
		return
	}
	logger.Info("Autostart enabled for new interface %s on %s", req.InterfaceName, req.AgentID)
}

// setWireGuardAutostartOnSite enables or disables the interface's systemd unit
// on its site (wg-quick@ or awg-quick@, chosen by the agent from the variant)
// and waits for the agent to confirm.
func (g *Gateway) setWireGuardAutostartOnSite(agentID, interfaceName string, enabled, obfuscation bool) error {
	_, err := g.SendCommandAndWait(agentID, "set_interface_autostart", map[string]interface{}{
		"interface_name":      interfaceName,
		"autostart":           enabled,
		"obfuscation_enabled": obfuscation,
	}, 30*time.Second)
	return err
}
