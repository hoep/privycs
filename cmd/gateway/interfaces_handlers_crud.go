package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/gorilla/mux"
)

// HandleUpdateInterface updates interface configuration via agent command
func (g *Gateway) HandleUpdateInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	var req InterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get existing interface to retrieve agent_id
	var agentID, interfaceName string
	err := g.dbManager.GetDB().QueryRow(
		"SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1",
		interfaceID,
	).Scan(&agentID, &interfaceName)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	if err != nil {
		log.Printf("ERROR: Failed to query interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Use existing agent_id and interface_name if not provided
	if req.AgentID == "" {
		req.AgentID = agentID
	}
	if req.InterfaceName == "" {
		req.InterfaceName = interfaceName
	}

	// Validate Role+Mode combination (NEW: v0.7.1.2 compliance)
	if statusCode, errMsg := validateRoleModeCombination(req); statusCode != 0 {
		log.Printf("ERROR: Role+Mode validation failed: %s", errMsg)
		respondWithError(w, statusCode, errMsg, nil)
		return
	}

	// Build updated config with Role+Mode awareness
	configContent, err := g.buildWireGuardConfigWithRoleMode(req)
	if err != nil {
		log.Printf("ERROR: Failed to build WireGuard config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate interface configuration", err)
		return
	}

	// Send command to agent
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		respondWithError(w, http.StatusInternalServerError, "Agent failed to update interface: "+errorMsg, nil)
		return
	}

	log.Printf("SUCCESS: Agent %s updated interface %s", req.AgentID, req.InterfaceName)

	// Update database with new configuration values
	updateQuery := `
		UPDATE wireguard_interfaces SET
			interface_type = COALESCE(NULLIF($1, ''), interface_type),
			interface_role = COALESCE(NULLIF($2, ''), interface_role),
			interface_mode = COALESCE(NULLIF($3, ''), interface_mode),
			listen_port = CASE WHEN $4 > 0 THEN $4 ELSE listen_port END,
			mtu = CASE WHEN $5 > 0 THEN $5 ELSE mtu END,
			fw_mark = $6,
			routing_table = COALESCE(NULLIF($7, ''), routing_table),
			pre_up = $8,
			post_up = $9,
			pre_down = $10,
			post_down = $11,
			description = $12,
			autostart = $13,
			updated_at = NOW()
		WHERE id = $14
	`
	_, dbErr := g.dbManager.GetDB().ExecContext(r.Context(), updateQuery,
		req.InterfaceType,
		req.InterfaceRole,
		req.InterfaceMode,
		req.ListenPort,
		req.MTU,
		req.FwMark,
		req.Table,
		req.PreUp,
		req.PostUp,
		req.PreDown,
		req.PostDown,
		req.Description,
		req.Autostart,
		interfaceID,
	)
	if dbErr != nil {
		log.Printf("WARN: Failed to update interface in database: %v (agent update succeeded)", dbErr)
	}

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
// Supports ?force=true to delete orphaned DB entries without agent communication
func (g *Gateway) HandleDeleteInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]
	forceDelete := r.URL.Query().Get("force") == "true"

	// Get interface details
	var agentID, interfaceName, interfaceRole string
	err := g.dbManager.GetDB().QueryRow(
		"SELECT agent_id, interface_name, COALESCE(interface_role, interface_type) FROM wireguard_interfaces WHERE id = $1",
		interfaceID,
	).Scan(&agentID, &interfaceName, &interfaceRole)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// For overlay interfaces, handle cleanup locally (managed by gateway, not agent)
	if interfaceRole == "overlay" {
		log.Printf("INFO: Deleting overlay interface %s - stopping and cleaning up", interfaceName)

		// Get all peers for this interface to clean up their namespaces
		rows, err := g.dbManager.GetDB().Query(
			"SELECT id, network_namespace FROM wireguard_peers WHERE interface_id = $1 AND peer_type = 'overlay'",
			interfaceID,
		)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var peerID int
				var namespace sql.NullString
				if err := rows.Scan(&peerID, &namespace); err == nil && namespace.Valid && namespace.String != "" {
					// Stop WireGuard in namespace and clean up
					peerInterfaceName := fmt.Sprintf("ovpeer%d", peerID)
					log.Printf("INFO: Cleaning up overlay peer %d in namespace %s", peerID, namespace.String)

					// Stop WireGuard interface in namespace
					// #nosec G204 -- namespace and peerInterfaceName are controlled values from database
					stopCmd := exec.Command("sudo", "ip", "netns", "exec", namespace.String, "wg-quick", "down", peerInterfaceName)
					if err := stopCmd.Run(); err != nil {
						log.Printf("WARN: Failed to stop WireGuard in namespace %s: %v", namespace.String, err)
					}

					// Delete namespace
					// #nosec G204 -- namespace is validated string from database
					nsDelCmd := exec.Command("sudo", "ip", "netns", "del", namespace.String)
					if err := nsDelCmd.Run(); err != nil {
						log.Printf("WARN: Failed to delete namespace %s: %v", namespace.String, err)
					}

					// Delete veth pair
					vethName := fmt.Sprintf("veth0-p%d", peerID)
					// #nosec G204 -- vethName is constructed from validated peerID integer
					vethDelCmd := exec.Command("sudo", "ip", "link", "del", vethName)
					_ = vethDelCmd.Run() // Ignore error - might already be gone

					// Delete config file (use sudo rm for permission)
					configPath := fmt.Sprintf("/etc/wireguard/%s.conf", peerInterfaceName)
					// #nosec G204 -- configPath is constructed from validated peerID integer
					rmCmd := exec.Command("sudo", "rm", "-f", configPath)
					if err := rmCmd.Run(); err != nil {
						log.Printf("WARN: Failed to remove config file %s: %v", configPath, err)
					}
				}
			}
		}

		// Also try to stop and remove main overlay interface config if it exists
		// Check both main directory and overlay subdirectory
		configPaths := []string{
			fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName),
			fmt.Sprintf("/etc/wireguard/overlay/%s.conf", interfaceName),
		}

		for _, configPath := range configPaths {
			if _, err := os.Stat(configPath); err == nil {
				log.Printf("INFO: Found config file at %s, stopping and removing", configPath)
				// Config exists, try to stop interface first
				// #nosec G204 -- interfaceName is validated string from database
				stopCmd := exec.Command("sudo", "wg-quick", "down", interfaceName)
				if err := stopCmd.Run(); err != nil {
					log.Printf("WARN: Failed to stop overlay interface %s: %v", interfaceName, err)
				}
				// Remove config file (use sudo rm for permission)
				// #nosec G204 -- configPath is constructed from predefined paths and validated interfaceName
				rmCmd := exec.Command("sudo", "rm", "-f", configPath)
				if err := rmCmd.Run(); err != nil {
					log.Printf("WARN: Failed to remove config file %s: %v", configPath, err)
				} else {
					log.Printf("INFO: Removed config file %s", configPath)
				}
			}
		}

		goto deleteFromDB
	}

	// Try to send delete command to agent
	{
		agent := g.GetAgentByID(agentID)
		if agent == nil {
			if forceDelete {
				log.Printf("WARN: Agent %s not connected, force deleting interface %s from DB only", agentID, interfaceName)
				goto deleteFromDB
			}
			respondWithError(w, http.StatusNotFound, "Agent not found or not connected. Use ?force=true to delete orphaned DB entry.", nil)
			return
		}

		commandMsg := GatewayMessage{
			Type:      "command",
			AgentID:   agentID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command": "delete_wireguard_interface",
				"arguments": map[string]interface{}{
					"interface": interfaceName,
				},
			},
			RequestID: fmt.Sprintf("delete-interface-%s-%d", interfaceName, time.Now().Unix()),
		}

		response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
		if err != nil {
			if forceDelete {
				log.Printf("WARN: Failed to communicate with agent, force deleting interface %s from DB: %v", interfaceName, err)
				goto deleteFromDB
			}
			respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to communicate with agent: %v. Use ?force=true to delete orphaned DB entry.", err), nil)
			return
		}

		success, _ := response.Data["success"].(bool)
		if !success {
			errorMsg, _ := response.Data["error"].(string)
			if forceDelete {
				log.Printf("WARN: Agent failed to delete interface, force deleting from DB: %s", errorMsg)
				goto deleteFromDB
			}
			respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Agent failed to delete interface: %s. Use ?force=true to delete orphaned DB entry.", errorMsg), nil)
			return
		}
	}

deleteFromDB:
	// Delete associated peers first
	_, err = g.dbManager.GetDB().Exec("DELETE FROM wireguard_peers WHERE interface_id = $1", interfaceID)
	if err != nil {
		log.Printf("WARN: Failed to delete peers for interface %s: %v", interfaceID, err)
	}

	// Delete from database
	_, err = g.dbManager.GetDB().Exec("DELETE FROM wireguard_interfaces WHERE id = $1", interfaceID)
	if err != nil {
		log.Printf("ERROR: Failed to delete interface from database: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete interface from database", nil)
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
