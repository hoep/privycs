package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	gwservices "github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN overlay exit lifecycle handlers (activate/deactivate/status/rename) --
// split out of openvpn_overlay_exits_api.go for cohesion. Pure same-package
// relocation, no logic change.

// HandleActivateOpenVPNOverlayExit activates an exit via agent
func (g *Gateway) HandleActivateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Prepare auth content: prioritize per-exit credentials, fall back to provider credentials
	var authContent string
	authUsername := ""
	authPassword := ""

	// Check for per-exit auth credentials first
	if exit.AuthUsername != nil && *exit.AuthUsername != "" &&
		exit.AuthPasswordEncrypted != nil && *exit.AuthPasswordEncrypted != "" {
		authUsername = *exit.AuthUsername
		decryptedPwd, err := g.agentKeyManager.decryptKey(*exit.AuthPasswordEncrypted)
		if err != nil {
			logger.Warning("Failed to decrypt exit auth password: %v", err)
		} else {
			authPassword = decryptedPwd
		}
	} else if provider.AuthUsername != nil && *provider.AuthUsername != "" &&
		provider.AuthPasswordEncrypted != nil && *provider.AuthPasswordEncrypted != "" {
		// Fall back to provider-level credentials
		authUsername = *provider.AuthUsername
		decryptedPwd, err := g.agentKeyManager.decryptKey(*provider.AuthPasswordEncrypted)
		if err != nil {
			logger.Warning("Failed to decrypt provider auth password: %v", err)
		} else {
			authPassword = decryptedPwd
		}
	}

	// Format auth content as "username\npassword\n" for OpenVPN auth-user-pass file
	if authUsername != "" && authPassword != "" {
		authContent = authUsername + "\n" + authPassword + "\n"
	}

	// Generate OpenVPN configuration content
	configContent := g.generateOpenVPNOverlayConfig(exit, provider)
	if configContent == "" {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate OpenVPN configuration", nil)
		return
	}

	// Build command arguments
	cmdArgs := map[string]interface{}{
		"exit_id":        exit.ID,
		"exit_name":      exit.ExitName,
		"provider_id":    exit.ProviderID,
		"config_content": configContent,
		"autostart":      exit.Autostart,
		"vpn_endpoint":   fmt.Sprintf("%s:%d", exit.ServerHostname, exit.Port),
		"use_dco":        provider.UseDCO,
	}

	// Add auth_content if credentials are available
	if authContent != "" {
		cmdArgs["auth_content"] = authContent
	}

	// Forward the Gateway-allocated veth subnet (authoritative) so the agent applies it
	// verbatim instead of recomputing locally. NULL on first activation (the agent reports
	// its computed value back, which is then stored and echoed here on subsequent activations);
	// omitted when empty so the agent falls back to its legacy local math (backward-compatible).
	if exit.VethSubnet != nil && *exit.VethSubnet != "" {
		cmdArgs["veth_subnet"] = *exit.VethSubnet
	}

	// Send activation command to agent
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command":   "ovpn_overlay_activate",
			"arguments": cmdArgs,
		},
		RequestID: fmt.Sprintf("activate-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		respondWithError(w, http.StatusInternalServerError, "Activation failed: "+errorMsg, nil)
		return
	}

	// Update exit status in database
	if err := exitRepo.SetActive(ctx, exitID, true); err != nil {
		logger.Warning("Failed to update exit active status: %v", err)
	}

	logger.Info("Activated OpenVPN overlay exit %d (%s)", exitID, exit.ExitName)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Exit '%s' activated successfully", exit.ExitName),
	})
}

// HandleDeactivateOpenVPNOverlayExit deactivates an exit via agent
func (g *Gateway) HandleDeactivateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Send deactivation command to agent
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "ovpn_overlay_deactivate",
			"arguments": map[string]interface{}{
				"exit_id":   exit.ID,
				"exit_name": exit.ExitName,
			},
		},
		RequestID: fmt.Sprintf("deactivate-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		respondWithError(w, http.StatusInternalServerError, "Deactivation failed: "+errorMsg, nil)
		return
	}

	// Update exit status in database
	if err := exitRepo.SetActive(ctx, exitID, false); err != nil {
		logger.Warning("Failed to update exit active status: %v", err)
	}

	logger.Info("Deactivated OpenVPN overlay exit %d (%s)", exitID, exit.ExitName)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Exit '%s' deactivated successfully", exit.ExitName),
	})
}

// HandleGetOpenVPNOverlayExitStatus gets real-time status of an exit
func (g *Gateway) HandleGetOpenVPNOverlayExitStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		// Return database status if agent not connected
		g.respondJSON(w, map[string]interface{}{
			"exit_id":         exit.ID,
			"exit_name":       exit.ExitName,
			"is_active":       exit.IsActive,
			"health_status":   exit.HealthStatus.String(),
			"latency_ms":      exit.LatencyMs,
			"agent_connected": false,
		})
		return
	}

	// Query agent for real-time status
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "ovpn_overlay_status",
			"arguments": map[string]interface{}{
				"exit_name": exit.ExitName,
			},
		},
		RequestID: fmt.Sprintf("status-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 10*time.Second)
	if err != nil {
		// Return database status on agent error
		g.respondJSON(w, map[string]interface{}{
			"exit_id":         exit.ID,
			"exit_name":       exit.ExitName,
			"is_active":       exit.IsActive,
			"health_status":   exit.HealthStatus.String(),
			"latency_ms":      exit.LatencyMs,
			"agent_connected": true,
			"agent_error":     err.Error(),
		})
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"exit_id":         exit.ID,
		"exit_name":       exit.ExitName,
		"agent_connected": true,
		"status":          response.Data,
	})
}

// RenameOpenVPNExitRequest represents the request for renaming an exit
type RenameOpenVPNExitRequest struct {
	NewExitName string `json:"new_exit_name"`
}

// HandleRenameOpenVPNOverlayExit renames an exit including namespace rename via agent
func (g *Gateway) HandleRenameOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	var req RenameOpenVPNExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate new_exit_name: required + namespace-safe charset (no placeholder
	// or alnum check -- the rename path is deliberately more lenient).
	if ve := gwservices.ValidateOpenVPNExitRename(req.NewExitName); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(db)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(db)

	// Get exit info
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, "Exit not found", nil)
			return
		}
		logger.Error("Failed to fetch exit %d: %v", exitID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch exit", nil)
		return
	}

	oldExitName := exit.ExitName

	// Check if new name is same as old
	if oldExitName == req.NewExitName {
		respondWithError(w, http.StatusBadRequest, "New exit name is same as current name", nil)
		return
	}

	// Check if new name already exists for this provider
	_, err = exitRepo.GetByProviderAndName(ctx, exit.ProviderID, req.NewExitName)
	if err == nil {
		respondWithError(w, http.StatusConflict, "An exit with this name already exists for this provider", nil)
		return
	}

	// Get provider for agent info
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected - cannot rename exit", nil)
		return
	}

	// Generate OpenVPN configuration for new exit name
	configContent := g.generateOpenVPNOverlayConfig(exit, provider)

	// Prepare auth content
	var authContent string
	authUsername := ""
	authPassword := ""

	if exit.AuthUsername != nil && *exit.AuthUsername != "" &&
		exit.AuthPasswordEncrypted != nil && *exit.AuthPasswordEncrypted != "" {
		authUsername = *exit.AuthUsername
		decryptedPwd, err := g.agentKeyManager.decryptKey(*exit.AuthPasswordEncrypted)
		if err == nil {
			authPassword = decryptedPwd
		}
	} else if provider.AuthUsername != nil && *provider.AuthUsername != "" &&
		provider.AuthPasswordEncrypted != nil && *provider.AuthPasswordEncrypted != "" {
		authUsername = *provider.AuthUsername
		decryptedPwd, err := g.agentKeyManager.decryptKey(*provider.AuthPasswordEncrypted)
		if err == nil {
			authPassword = decryptedPwd
		}
	}

	if authUsername != "" && authPassword != "" {
		authContent = authUsername + "\n" + authPassword + "\n"
	}

	logger.Info("Initiating rename for exit %d from '%s' to '%s' (active: %v)", exitID, oldExitName, req.NewExitName, exit.IsActive)

	// ALWAYS send rename command to agent - the agent will check if namespace exists
	// and handle the full rename (namespace, veth, routing, OpenVPN restart)
	// This ensures proper cleanup even if DB is_active is out of sync with actual state
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "ovpn_overlay_rename",
			"arguments": map[string]interface{}{
				"exit_id":        exit.ID,
				"old_exit_name":  oldExitName,
				"new_exit_name":  req.NewExitName,
				"provider_id":    exit.ProviderID,
				"config_content": configContent,
				"auth_content":   authContent,
				"autostart":      exit.Autostart,
				"use_dco":        provider.UseDCO,
				"vpn_endpoint":   fmt.Sprintf("%s:%d", exit.ServerHostname, exit.Port),
			},
		},
		RequestID: fmt.Sprintf("rename-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 45*time.Second)
	if err != nil {
		logger.Error("Failed to communicate with agent for rename: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		// Check if this is just "namespace doesn't exist" - that's OK for truly inactive exits
		if strings.Contains(errorMsg, "namespace") && strings.Contains(errorMsg, "not") {
			logger.Info("Exit %d has no namespace to rename (inactive), proceeding with DB update only", exitID)
		} else {
			logger.Error("Agent rename failed: %s", errorMsg)
			respondWithError(w, http.StatusInternalServerError, "Rename failed: "+errorMsg, nil)
			return
		}
	} else {
		logger.Info("Agent successfully renamed namespace for exit %d", exitID)
	}

	// Update database with new name and namespace
	newNamespace := fmt.Sprintf("ns-%s", req.NewExitName)
	exit.ExitName = req.NewExitName
	exit.NetworkNamespace = &newNamespace

	if err := exitRepo.Update(ctx, exit); err != nil {
		logger.Error("Failed to update exit in database after successful rename: %v", err)
		// Note: The agent has already renamed - this is a partial failure
		respondWithError(w, http.StatusInternalServerError, "Agent rename succeeded but database update failed", nil)
		return
	}

	// Update overlay_provider_interface_exits if exit_id is stored as string
	err = repository.NewOverlayRoutingSQL(db).TouchOpenVPNExitInterfaceAssignments(ctx, strconv.Itoa(exitID))
	if err != nil {
		logger.Warning("Failed to update interface exit assignments: %v", err)
	}

	logger.Info("Successfully renamed OpenVPN exit %d from '%s' to '%s'", exitID, oldExitName, req.NewExitName)

	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"message":       fmt.Sprintf("Exit renamed from '%s' to '%s'", oldExitName, req.NewExitName),
		"exit_id":       exitID,
		"old_exit_name": oldExitName,
		"new_exit_name": req.NewExitName,
		"namespace":     newNamespace,
	})
}
