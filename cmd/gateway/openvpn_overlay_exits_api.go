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
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN overlay EXIT API handlers -- split out of
// openvpn_overlay_api_handlers.go for cohesion. Pure same-package
// relocation, no logic change.

// ============================================================================
// OpenVPN Overlay Exit API Handlers
// ============================================================================

// OpenVPNOverlayExitRequest represents an exit creation/update request
type OpenVPNOverlayExitRequest struct {
	ProviderID     int     `json:"provider_id"`
	ExitName       string  `json:"exit_name"`
	Description    string  `json:"description,omitempty"`
	ServerHostname string  `json:"server_hostname"`
	RemoteHost     string  `json:"remote_host,omitempty"` // Alternative field name from frontend
	ServerIP       string  `json:"server_ip,omitempty"`
	Port           int     `json:"port"`
	RemotePort     int     `json:"remote_port,omitempty"` // Alternative field name from frontend
	Protocol       string  `json:"protocol"`              // udp, tcp
	Cipher         string  `json:"cipher,omitempty"`
	Auth           string  `json:"auth,omitempty"`
	CountryCode    string  `json:"country_code,omitempty"`
	CountryName    string  `json:"country_name,omitempty"`
	City           string  `json:"city,omitempty"`
	Region         string  `json:"region,omitempty"`
	Latitude       float64 `json:"latitude,omitempty"`
	Longitude      float64 `json:"longitude,omitempty"`
	Weight         int     `json:"weight"`
	// Autostart: omitted = on for a new exit, unchanged on update. A plain
	// bool turned it off whenever the form did not send it, and the agent
	// starts only autostart exits at boot.
	Autostart   *bool  `json:"autostart"`
	ExtraConfig string `json:"extra_config,omitempty"`
	// Per-exit authentication (overrides provider auth if set)
	AuthUsername string `json:"auth_username,omitempty"`
	AuthPassword string `json:"auth_password,omitempty"`
	// CredentialsTemplateID names an OpenVPN client template whose default
	// credentials fill an empty auth_username/auth_password. The browser
	// never receives the template password.
	CredentialsTemplateID int `json:"credentials_template_id,omitempty"`
}

// HandleListOpenVPNOverlayExits lists all exits for a provider
func (g *Gateway) HandleListOpenVPNOverlayExits(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID, err := strconv.Atoi(vars["provider_id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	// Optional filters
	countryCode := r.URL.Query().Get("country")
	activeOnly := r.URL.Query().Get("active") == "true"
	healthyOnly := r.URL.Query().Get("healthy") == "true"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	var exits []*entities.OpenVPNOverlayExit

	switch {
	case healthyOnly:
		exits, err = repo.GetHealthy(ctx, providerID)
	case activeOnly:
		exits, err = repo.GetActive(ctx, providerID)
	case countryCode != "":
		exits, err = repo.GetByCountry(ctx, providerID, countryCode)
	default:
		exits, err = repo.GetByProviderID(ctx, providerID)
	}

	if err != nil {
		logger.Error("Failed to list OpenVPN overlay exits: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list exits", nil)
		return
	}

	// Look up provider name and associated interface name
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, providerErr := providerRepo.GetByID(ctx, providerID)
	var providerName, interfaceName string
	if providerErr == nil && provider != nil {
		providerName = provider.Name
		// Try to find the associated interface (interface name is typically provider name without " Provider" suffix)
		interfaceName = g.lookupProviderInterfaceName(ctx, provider.Name)
	}

	response := make([]map[string]interface{}, 0, len(exits))
	for _, e := range exits {
		exitResp := g.formatExitResponse(e)
		// Add provider_name and interface_name to each exit
		exitResp["provider_name"] = providerName
		exitResp["interface_name"] = interfaceName
		response = append(response, exitResp)
	}

	g.respondJSON(w, map[string]interface{}{
		"exits": response,
		"total": len(exits),
	})
}

// HandleGetOpenVPNOverlayExit retrieves a single exit
func (g *Gateway) HandleGetOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := repo.GetByID(ctx, exitID)
	if err != nil {
		if err.Error() == "exit not found" {
			respondWithError(w, http.StatusNotFound, "Exit not found", nil)
			return
		}
		logger.Error("Failed to get OpenVPN overlay exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get exit", nil)
		return
	}

	// Look up provider name and associated interface name
	exitResp := g.formatExitResponse(exit)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, providerErr := providerRepo.GetByID(ctx, exit.ProviderID)
	if providerErr == nil && provider != nil {
		exitResp["provider_name"] = provider.Name
		exitResp["interface_name"] = g.lookupProviderInterfaceName(ctx, provider.Name)
	}

	g.respondJSON(w, map[string]interface{}{
		"exit": exitResp,
	})
}

// HandleCreateOpenVPNOverlayExit creates a new exit
func (g *Gateway) HandleCreateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	var req OpenVPNOverlayExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if err := g.fillFromTemplateCredentials(r.Context(), req.CredentialsTemplateID, &req.AuthUsername, &req.AuthPassword); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid credentials template", nil)
		return
	}

	// Support both field name conventions (server_hostname OR remote_host)
	serverHostname := req.ServerHostname
	if serverHostname == "" {
		serverHostname = req.RemoteHost
	}

	if req.ProviderID <= 0 || req.ExitName == "" || serverHostname == "" {
		respondWithError(w, http.StatusBadRequest, "provider_id, exit_name, and server_hostname (or remote_host) are required", nil)
		return
	}

	// Exit-name validation (namespace-safe charset + placeholder + alphanumeric;
	// exit names feed ns-ovpn-{exit_name}) extracted to services; messages
	// unchanged. Emptiness is covered by the combined required check above.
	if ve := gwservices.ValidateOpenVPNExitName(req.ExitName); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Set default port and protocol (support both port and remote_port)
	port := req.Port
	if port == 0 {
		port = req.RemotePort
	}
	if port == 0 {
		port = 1194
	}
	protocol := req.Protocol
	if protocol == "" {
		protocol = "udp"
	}

	// Create exit entity
	exit, err := entities.NewOpenVPNOverlayExit(req.ProviderID, req.ExitName, serverHostname, port, protocol)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation failed", err)
		return
	}

	// Set optional fields
	if req.Description != "" {
		exit.SetDescription(req.Description)
	}
	if req.ServerIP != "" {
		if err := exit.SetServerIP(req.ServerIP); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid server_ip", err)
			return
		}
	}
	if req.Cipher != "" || req.Auth != "" {
		cipher := &req.Cipher
		auth := &req.Auth
		if req.Cipher == "" {
			cipher = nil
		}
		if req.Auth == "" {
			auth = nil
		}
		exit.SetOverrides(cipher, auth)
	}
	if req.CountryCode != "" {
		if err := exit.SetGeoLocation(req.CountryCode, req.CountryName, req.City, req.Region, req.Latitude, req.Longitude); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid geo location", err)
			return
		}
	}
	if req.Weight > 0 {
		if err := exit.SetWeight(req.Weight); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid weight", err)
			return
		}
	}
	exit.Autostart = true
	if req.Autostart != nil {
		exit.Autostart = *req.Autostart
	}

	// Handle per-exit authentication credentials
	if req.AuthUsername != "" {
		exit.AuthUsername = &req.AuthUsername
	}
	if req.AuthPassword != "" {
		// Encrypt the password before storing using AgentKeyManager
		encryptedPassword, err := g.agentKeyManager.EncryptKey(req.AuthPassword)
		if err != nil {
			logger.Error("Failed to encrypt exit auth password: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		exit.AuthPasswordEncrypted = &encryptedPassword
	}

	// Handle extra config
	if req.ExtraConfig != "" {
		exit.ExtraConfig = &req.ExtraConfig
	}

	// Auto-resolve interface_id from provider's agent -> overlay_providers interface
	var interfaceID *int
	err = repository.NewOverlayRoutingSQL(g.dbManager.GetDB()).GetProviderOverlayInterfaceIDRow(ctx, req.ProviderID).Scan(&interfaceID)
	if err == nil && interfaceID != nil {
		exit.InterfaceID = interfaceID
	}

	// Create exit
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)

	if err := manager.CreateExit(ctx, exit); err != nil {
		logger.Error("Failed to create OpenVPN overlay exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create exit", err)
		return
	}

	logger.Info("Created OpenVPN overlay exit '%s' for provider %d", req.ExitName, req.ProviderID)

	// Auto-activate the exit's namespace in the background, mirroring the WireGuard
	// single-create path. Without this a newly-created OpenVPN exit stays half-
	// provisioned (no tunnel) until a separate /activate call. Use context.Background()
	// (NOT r.Context()) so activation survives the HTTP response returning.
	if exit.InterfaceID != nil {
		createdExitID := exit.ID
		go func() {
			actCtx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
			defer cancel()
			if err := g.activateOpenVPNOverlayExitByID(actCtx, createdExitID); err != nil {
				logger.Error("Auto-activate OpenVPN overlay exit %d failed: %v", createdExitID, err)
			} else {
				logger.Info("Auto-activated OpenVPN overlay exit %d", createdExitID)
			}
		}()
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Exit '%s' created successfully", req.ExitName),
		"id":      exit.ID,
	})
}

// HandleUpdateOpenVPNOverlayExit updates an existing exit
func (g *Gateway) HandleUpdateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	var req OpenVPNOverlayExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := repo.GetByID(ctx, exitID)
	if err != nil {
		if err.Error() == "exit not found" {
			respondWithError(w, http.StatusNotFound, "Exit not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get exit", nil)
		return
	}

	// CRITICAL: Detect if exit_name is being changed - requires full rename flow via agent
	// Simply changing exit_name in DB causes inconsistency with namespace/config on system
	if req.ExitName != "" && req.ExitName != exit.ExitName {
		// The rename flow applies only the new name; other edited fields of
		// the same save were dropped while the save reported success.
		if openvpnExitRequestChangesMore(req, exit) {
			respondWithError(w, http.StatusBadRequest, "Rename the exit on its own, then save the other changes", nil)
			return
		}
		logger.Info("Exit name change detected for exit %d: '%s' -> '%s', redirecting to rename flow", exitID, exit.ExitName, req.ExitName)

		// Create rename request and call rename handler logic
		renameReq := RenameOpenVPNExitRequest{NewExitName: req.ExitName}

		// Get provider for agent info
		providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
		provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
		if err != nil {
			respondWithError(w, http.StatusNotFound, "Provider not found", nil)
			return
		}

		// Get agent connection
		agent := g.GetAgentByID(provider.AgentID)
		if agent == nil {
			respondSiteOffline(w)
			return
		}

		// Check if new name already exists for this provider
		_, err = repo.GetByProviderAndName(ctx, exit.ProviderID, renameReq.NewExitName)
		if err == nil {
			respondWithError(w, http.StatusConflict, "An exit with this name already exists for this provider", nil)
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

		oldExitName := exit.ExitName

		// Send rename command to agent
		commandMsg := GatewayMessage{
			Type:      "command",
			AgentID:   provider.AgentID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command": "ovpn_overlay_rename",
				"arguments": map[string]interface{}{
					"exit_id":        exit.ID,
					"old_exit_name":  oldExitName,
					"new_exit_name":  renameReq.NewExitName,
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
		newNamespace := fmt.Sprintf("ns-%s", renameReq.NewExitName)
		exit.ExitName = renameReq.NewExitName
		exit.NetworkNamespace = &newNamespace

		if err := repo.Update(ctx, exit); err != nil {
			logger.Error("Failed to update exit in database after successful rename: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Agent rename succeeded but database update failed", nil)
			return
		}

		logger.Info("Successfully renamed OpenVPN exit %d from '%s' to '%s' via update endpoint", exitID, oldExitName, renameReq.NewExitName)

		g.respondJSON(w, map[string]interface{}{
			"success":       true,
			"message":       fmt.Sprintf("Exit renamed from '%s' to '%s'", oldExitName, renameReq.NewExitName),
			"exit_id":       exitID,
			"old_exit_name": oldExitName,
			"new_exit_name": renameReq.NewExitName,
			"namespace":     newNamespace,
		})
		return
	}

	// Update fields (exit_name unchanged or not provided)
	if req.Description != "" {
		exit.SetDescription(req.Description)
	}
	// Support both field name conventions (server_hostname OR remote_host)
	if req.ServerHostname != "" {
		exit.ServerHostname = req.ServerHostname
	} else if req.RemoteHost != "" {
		exit.ServerHostname = req.RemoteHost
	}
	if req.ServerIP != "" {
		if err := exit.SetServerIP(req.ServerIP); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid server_ip", err)
			return
		}
	}
	// Support both field name conventions (port OR remote_port)
	if req.Port > 0 {
		exit.Port = req.Port
	} else if req.RemotePort > 0 {
		exit.Port = req.RemotePort
	}
	if req.Protocol != "" {
		exit.Protocol = req.Protocol
	}
	if req.CountryCode != "" {
		if err := exit.SetGeoLocation(req.CountryCode, req.CountryName, req.City, req.Region, req.Latitude, req.Longitude); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid geo location", err)
			return
		}
	}
	if req.Weight > 0 {
		if err := exit.SetWeight(req.Weight); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid weight", err)
			return
		}
	}
	if req.Autostart != nil {
		exit.Autostart = *req.Autostart
	}

	// Handle per-exit authentication credentials
	if req.AuthUsername != "" {
		exit.AuthUsername = &req.AuthUsername
	}
	if req.AuthPassword != "" {
		// Encrypt the password before storing using AgentKeyManager
		encryptedPassword, err := g.agentKeyManager.EncryptKey(req.AuthPassword)
		if err != nil {
			logger.Error("Failed to encrypt exit auth password: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		exit.AuthPasswordEncrypted = &encryptedPassword
	}

	// Handle extra config
	if req.ExtraConfig != "" {
		exit.ExtraConfig = &req.ExtraConfig
	}

	// An exit that is live on an agent owns state beyond its database row (namespace,
	// veth pair, running OpenVPN process). Remember that BEFORE the update so we know
	// whether the new settings also have to be re-applied to the running tunnel.
	wasActive := exit.IsActive

	if err := repo.Update(ctx, exit); err != nil {
		logger.Error("Failed to update OpenVPN overlay exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update exit", nil)
		return
	}

	logger.Info("Updated OpenVPN overlay exit %d", exitID)

	// An inactive exit has no live tunnel: the database row IS the entire state, so the
	// update is complete and there is nothing to re-apply on the agent.
	if !wasActive {
		g.respondJSON(w, map[string]interface{}{
			"success":     true,
			"message":     "Exit updated successfully",
			"exit_id":     exitID,
			"was_active":  false,
			"re_applied":  false,
			"live_config": "not applicable - exit is not active",
		})
		return
	}

	// The exit IS live: the running tunnel must be re-applied with the new configuration,
	// otherwise the operator is told about a change the exit never received.
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil || provider == nil {
		logger.Error("Exit %d saved, but its provider %d could not be loaded to re-apply the live exit: %v", exitID, exit.ProviderID, err)
		respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success":     false,
			"message":     "Exit saved to the database, but the RUNNING exit could not be re-applied (provider lookup failed) - it is still running the previous configuration",
			"exit_id":     exitID,
			"was_active":  true,
			"re_applied":  false,
			"live_config": "stale",
			"error":       fmt.Sprintf("failed to load provider %d", exit.ProviderID),
		})
		return
	}

	if err := g.sendOpenVPNOverlayExitUpdate(provider.AgentID, exit); err != nil {
		logger.Error("Exit %d saved, but the live exit could not be re-applied: %v", exitID, err)
		respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success":     false,
			"message":     "Exit saved to the database, but the RUNNING exit could NOT be re-applied with the new configuration - it is still running the previous configuration",
			"exit_id":     exitID,
			"was_active":  true,
			"re_applied":  false,
			"live_config": "stale",
			"error":       err.Error(),
		})
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":     true,
		"message":     "Exit updated successfully",
		"exit_id":     exitID,
		"was_active":  true,
		"re_applied":  true,
		"live_config": "current",
	})
}

// openvpnOverlayExitReapplyTimeout bounds the agent round-trip when a live exit is
// re-applied after an update: the agent tears the namespace back up and restarts
// OpenVPN in it, so it needs more headroom than a plain status query.
const openvpnOverlayExitReapplyTimeout = 60 * time.Second

// sendOpenVPNOverlayExitUpdate re-applies an ACTIVE exit on its agent after its settings
// changed, and reports whether that actually happened.
//
// It routes through the existing activation path (activateOpenVPNOverlayExitByID ->
// "ovpn_overlay_activate"), which regenerates config_content via generateOpenVPNOverlayConfig
// and ships it together with autostart / vpn_endpoint / use_dco / auth_content. That is the
// only payload the agent can actually act on; the former "ovpn_overlay_exit_update" command
// carried no configuration at all, had no agent handler, and was sent fire-and-forget, so the
// agent's "unknown command" reply was never read and the failure stayed invisible.
//
// The returned error is what the caller must surface: a nil error means the running exit now
// runs the new configuration, a non-nil error means it does NOT.
func (g *Gateway) sendOpenVPNOverlayExitUpdate(agentID string, exit *entities.OpenVPNOverlayExit) error {
	if exit == nil {
		return fmt.Errorf("no exit to re-apply")
	}

	// Fail fast (and truthfully) when the agent is not connected: nothing can be re-applied.
	if agent := g.GetAgentByID(agentID); agent == nil {
		logger.Warning("Cannot re-apply exit %d (%s) - agent %s not connected", exit.ID, exit.ExitName, agentID)
		return fmt.Errorf("agent %s not connected", agentID)
	}

	ctx, cancel := context.WithTimeout(context.Background(), openvpnOverlayExitReapplyTimeout)
	defer cancel()

	// activateOpenVPNOverlayExitByID uses SendCommandAndWait and READS the agent's reply:
	// a failed command (including an unknown one) comes back as an error here.
	if err := g.activateOpenVPNOverlayExitByID(ctx, exit.ID); err != nil {
		logger.Error("Failed to re-apply OpenVPN overlay exit %d (%s) on agent %s: %v", exit.ID, exit.ExitName, agentID, err)
		return err
	}

	logger.Info("Re-applied OpenVPN overlay exit %d (%s) on agent %s with the updated configuration", exit.ID, exit.ExitName, agentID)
	return nil
}

// HandleDeleteOpenVPNOverlayExit deletes an exit (auto-deactivates if active)
func (g *Gateway) HandleDeleteOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(db)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(db)

	// First check if exit exists and get its status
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

	if g.deleteBlockedByDomainRouting(w, r, repository.OpenVPNExit, exitID, "This exit") {
		return
	}

	// If exit is active, deactivate it first via agent
	if exit.IsActive {
		provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
		if err != nil {
			logger.Error("Failed to fetch provider for exit %d: %v", exitID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to fetch provider", nil)
			return
		}

		agent := g.GetAgentByID(provider.AgentID)
		if agent == nil {
			respondSiteOffline(w)
			return
		}

		logger.Info("Exit %d (%s) is active - sending deactivate command before deletion", exitID, exit.ExitName)

		// Send deactivation command to agent
		commandMsg := GatewayMessage{
			Type:      "command",
			AgentID:   provider.AgentID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command": "ovpn_overlay_deactivate",
				"arguments": map[string]interface{}{
					"exit_id":          exit.ID,
					"exit_name":        exit.ExitName,
					"remove_autostart": true,
				},
			},
			RequestID: fmt.Sprintf("delete-deactivate-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
		}

		response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
		if err != nil {
			logger.Error("Failed to deactivate exit %d before deletion: %v", exitID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to deactivate exit", err)
			return
		}

		success, _ := response.Data["success"].(bool)
		if !success {
			errorMsg, _ := response.Data["error"].(string)
			logger.Error("Agent failed to deactivate exit %d: %s", exitID, errorMsg)
			respondWithError(w, http.StatusInternalServerError, "Failed to deactivate exit: "+errorMsg, nil)
			return
		}

		logger.Info("Successfully deactivated exit %d (%s) via agent", exitID, exit.ExitName)

		// Update exit status in database
		_ = exitRepo.SetActive(ctx, exitID, false)
	}

	// Clean up overlay_provider_interface_exits assignments before deletion
	err = repository.NewOverlayRoutingSQL(db).DeleteOpenVPNExitInterfaceAssignments(ctx, strconv.Itoa(exitID))
	if err != nil {
		logger.Warning("Failed to clean up interface exit assignments for exit %d: %v", exitID, err)
	}

	// Clean up peer_routing_rules referencing this exit
	err = repository.NewOverlayRoutingSQL(db).ClearPeerRoutingRulesForOpenVPNExit(ctx, exitID)
	if err != nil {
		logger.Warning("Failed to clean up routing rules for exit %d: %v", exitID, err)
	}

	// Now delete the exit from database
	if err := exitRepo.Delete(ctx, exitID); err != nil {
		logger.Error("Failed to delete OpenVPN overlay exit %d: %v", exitID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete exit", err)
		return
	}

	logger.Info("Deleted OpenVPN overlay exit %d (%s)", exitID, exit.ExitName)

	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"message":   "Exit deleted successfully",
		"exit_id":   exitID,
		"exit_name": exit.ExitName,
	})
}

// MultiDeleteOpenVPNExitsRequest represents the request for bulk delete
type MultiDeleteOpenVPNExitsRequest struct {
	ExitIDs []int `json:"exit_ids"`
}

// HandleMultiDeleteOpenVPNOverlayExits deletes multiple exits at once (auto-deactivates if active)
func (g *Gateway) HandleMultiDeleteOpenVPNOverlayExits(w http.ResponseWriter, r *http.Request) {
	var req MultiDeleteOpenVPNExitsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if len(req.ExitIDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "No exit IDs provided", nil)
		return
	}

	if len(req.ExitIDs) > 100 {
		respondWithError(w, http.StatusBadRequest, "Cannot delete more than 100 exits at once", nil)
		return
	}

	// Get user info from context for audit logging
	userID := "system"
	userEmail := "system"
	if id := r.Context().Value(ctxKeyUserID); id != nil {
		userID = id.(string)
	}
	if email := r.Context().Value(ctxKeyUserEmail); email != nil {
		userEmail = email.(string)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(db)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(db)

	// Build provider name lookup for logging
	providerNames := make(map[int]string)

	var deleted []int
	var skipped []map[string]interface{}
	var failed []map[string]interface{}

	for _, exitID := range req.ExitIDs {
		// Get exit info
		exit, err := exitRepo.GetByID(ctx, exitID)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				skipped = append(skipped, map[string]interface{}{
					"exit_id": exitID,
					"reason":  "not found",
				})
			} else {
				failed = append(failed, map[string]interface{}{
					"exit_id": exitID,
					"reason":  err.Error(),
				})
			}
			continue
		}
		if err := exitsInUse(ctx, db, repository.OpenVPNExit, exitID); err != nil {
			failed = append(failed, map[string]interface{}{
				"exit_id":   exitID,
				"exit_name": exit.ExitName,
				"reason":    err.Error(),
			})
			continue
		}

		// If exit is active, deactivate it first via agent
		if exit.IsActive {
			provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
			if err != nil {
				failed = append(failed, map[string]interface{}{
					"exit_id":   exitID,
					"exit_name": exit.ExitName,
					"reason":    "failed to fetch provider",
				})
				continue
			}

			agent := g.GetAgentByID(provider.AgentID)
			if agent == nil {
				failed = append(failed, map[string]interface{}{
					"exit_id":   exitID,
					"exit_name": exit.ExitName,
					"reason":    "agent not connected - cannot deactivate",
				})
				continue
			}

			logger.Info("Exit %d (%s) is active - deactivating before deletion", exitID, exit.ExitName)

			// Send deactivation command to agent
			commandMsg := GatewayMessage{
				Type:      "command",
				AgentID:   provider.AgentID,
				Timestamp: time.Now(),
				Data: map[string]interface{}{
					"command": "ovpn_overlay_deactivate",
					"arguments": map[string]interface{}{
						"exit_id":          exit.ID,
						"exit_name":        exit.ExitName,
						"remove_autostart": true,
					},
				},
				RequestID: fmt.Sprintf("multi-delete-deactivate-%d-%d", exitID, time.Now().Unix()),
			}

			response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
			if err != nil {
				failed = append(failed, map[string]interface{}{
					"exit_id":   exitID,
					"exit_name": exit.ExitName,
					"reason":    fmt.Sprintf("deactivate failed: %v", err),
				})
				continue
			}

			success, _ := response.Data["success"].(bool)
			if !success {
				errorMsg, _ := response.Data["error"].(string)
				failed = append(failed, map[string]interface{}{
					"exit_id":   exitID,
					"exit_name": exit.ExitName,
					"reason":    fmt.Sprintf("deactivate failed: %s", errorMsg),
				})
				continue
			}

			_ = exitRepo.SetActive(ctx, exitID, false)
			logger.Info("Deactivated exit %d (%s) before deletion", exitID, exit.ExitName)
		}

		// Clean up overlay_provider_interface_exits assignments
		_ = repository.NewOverlayRoutingSQL(db).DeleteOpenVPNExitInterfaceAssignments(ctx, strconv.Itoa(exitID))

		// Clean up peer_routing_rules
		_ = repository.NewOverlayRoutingSQL(db).ClearPeerRoutingRulesForOpenVPNExit(ctx, exitID)

		// Delete exit
		if err := exitRepo.Delete(ctx, exitID); err != nil {
			failed = append(failed, map[string]interface{}{
				"exit_id":   exitID,
				"exit_name": exit.ExitName,
				"reason":    err.Error(),
			})
			continue
		}

		deleted = append(deleted, exitID)
		logger.Info("Deleted OpenVPN overlay exit %d (%s)", exitID, exit.ExitName)

		// Get provider name for logging (cache lookups)
		providerName := providerNames[exit.ProviderID]
		if providerName == "" {
			if provider, err := providerRepo.GetByID(ctx, exit.ProviderID); err == nil {
				providerName = provider.Name
				providerNames[exit.ProviderID] = providerName
			}
		}

		// Broadcast exit deleted event for real-time progress tracking
		g.LogOpenvpnExitDeleted(userID, userEmail, exitID, exit.ExitName, providerName)
	}

	logger.Info("Multi-delete completed: %d deleted, %d skipped, %d failed",
		len(deleted), len(skipped), len(failed))

	g.respondJSON(w, map[string]interface{}{
		"success": len(failed) == 0,
		"deleted": deleted,
		"skipped": skipped,
		"failed":  failed,
		"summary": map[string]int{
			"total_requested": len(req.ExitIDs),
			"deleted":         len(deleted),
			"skipped":         len(skipped),
			"failed":          len(failed),
		},
	})
}

// openvpnExitRequestChangesMore reports whether an update request changes a
// field besides the name (only fields the request sets count).
func openvpnExitRequestChangesMore(req OpenVPNOverlayExitRequest, exit *entities.OpenVPNOverlayExit) bool {
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	host := req.ServerHostname
	if host == "" {
		host = req.RemoteHost
	}
	port := req.Port
	if port == 0 {
		port = req.RemotePort
	}
	switch {
	case host != "" && host != exit.ServerHostname,
		port != 0 && port != exit.Port,
		req.Protocol != "" && req.Protocol != exit.Protocol,
		req.CountryCode != "" && req.CountryCode != str(exit.CountryCode),
		req.City != "" && req.City != str(exit.City),
		req.Region != "" && req.Region != str(exit.Region),
		req.ExtraConfig != "" && req.ExtraConfig != str(exit.ExtraConfig),
		req.Description != "" && req.Description != str(exit.Description),
		req.AuthPassword != "",
		req.Autostart != nil && *req.Autostart != exit.Autostart:
		return true
	}
	return false
}
