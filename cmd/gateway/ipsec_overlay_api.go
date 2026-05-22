package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/lib/pq"
)

// ============================================================================
// IPSec Overlay Provider API Handlers
// ============================================================================

// HandleGetIPSecOverlayProviders returns all IPSec overlay providers.
// GET /api/v1/ipsec/overlay/providers
func (g *Gateway) HandleGetIPSecOverlayProviders(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	providerType := r.URL.Query().Get("type")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100
	offset := 0
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	providers, total, err := g.getIPSecOverlayProviders(r.Context(), agentID, providerType, limit, offset)
	if err != nil {
		logger.Error("Failed to get IPSec overlay providers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve providers", nil)
		return
	}

	response := make([]IPSecOverlayProviderResponse, 0, len(providers))
	for _, provider := range providers {
		response = append(response, convertIPSecOverlayProviderToResponse(provider))
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"providers": response,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetIPSecOverlayProvider returns a single IPSec overlay provider.
// GET /api/v1/ipsec/overlay/providers/{id}
func (g *Gateway) HandleGetIPSecOverlayProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	provider, err := g.getIPSecOverlayProviderByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec overlay provider %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve provider", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertIPSecOverlayProviderToResponse(*provider))
}

// HandleCreateIPSecOverlayProvider creates a new IPSec overlay provider.
// POST /api/v1/ipsec/overlay/providers
func (g *Gateway) HandleCreateIPSecOverlayProvider(w http.ResponseWriter, r *http.Request) {
	var req CreateIPSecOverlayProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate required fields
	if req.AgentID == "" || req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and name are required", nil)
		return
	}
	if req.ProviderType == "" {
		respondWithError(w, http.StatusBadRequest, "provider_type is required (mullvad, nordvpn, custom)", nil)
		return
	}
	if req.AuthMethod == "" {
		respondWithError(w, http.StatusBadRequest, "auth_method is required (psk, certificate, eap)", nil)
		return
	}

	// Verify agent exists
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// Create provider in database
	created, err := g.createIPSecOverlayProvider(r.Context(), &req)
	if err != nil {
		logger.Error("Failed to create IPSec overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create provider", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertIPSecOverlayProviderToResponse(*created))
}

// HandleUpdateIPSecOverlayProvider updates an IPSec overlay provider.
// PUT /api/v1/ipsec/overlay/providers/{id}
func (g *Gateway) HandleUpdateIPSecOverlayProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	var req CreateIPSecOverlayProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get existing provider
	existing, err := g.getIPSecOverlayProviderByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec overlay provider %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve provider", nil)
		return
	}

	// Update provider
	updated, err := g.updateIPSecOverlayProvider(r.Context(), id, &req)
	if err != nil {
		logger.Error("Failed to update IPSec overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update provider", nil)
		return
	}

	_ = existing // Silence unused variable
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertIPSecOverlayProviderToResponse(*updated))
}

// HandleDeleteIPSecOverlayProvider deletes an IPSec overlay provider.
// DELETE /api/v1/ipsec/overlay/providers/{id}
func (g *Gateway) HandleDeleteIPSecOverlayProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	// Get existing provider
	_, err = g.getIPSecOverlayProviderByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec overlay provider %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve provider", nil)
		return
	}

	// Delete provider
	if err := g.deleteIPSecOverlayProvider(r.Context(), id); err != nil {
		logger.Error("Failed to delete IPSec overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete provider", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ============================================================================
// IPSec Overlay Exit API Handlers
// ============================================================================

// HandleGetIPSecOverlayExits returns all IPSec overlay exits.
// GET /api/v1/ipsec/overlay/exits
func (g *Gateway) HandleGetIPSecOverlayExits(w http.ResponseWriter, r *http.Request) {
	providerIDStr := r.URL.Query().Get("provider_id")
	countryCode := r.URL.Query().Get("country_code")
	isActiveStr := r.URL.Query().Get("is_active")
	healthStatus := r.URL.Query().Get("health_status")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100
	offset := 0
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	filter := &IPSecOverlayExitFilter{
		Limit:  limit,
		Offset: offset,
	}
	if providerIDStr != "" {
		if id, err := strconv.Atoi(providerIDStr); err == nil {
			filter.ProviderID = &id
		}
	}
	if countryCode != "" {
		filter.CountryCode = &countryCode
	}
	if isActiveStr != "" {
		active := isActiveStr == "true"
		filter.IsActive = &active
	}
	if healthStatus != "" {
		filter.HealthStatus = &healthStatus
	}

	exits, total, err := g.getIPSecOverlayExits(r.Context(), filter)
	if err != nil {
		logger.Error("Failed to get IPSec overlay exits: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve exits", nil)
		return
	}

	response := make([]IPSecOverlayExitResponse, 0, len(exits))
	for _, exit := range exits {
		response = append(response, convertIPSecOverlayExitToResponse(exit))
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"exits":  response,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetIPSecOverlayExit returns a single IPSec overlay exit.
// GET /api/v1/ipsec/overlay/exits/{id}
func (g *Gateway) HandleGetIPSecOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	exit, err := g.getIPSecOverlayExitByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec overlay exit %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve exit", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertIPSecOverlayExitToResponse(*exit))
}

// HandleCreateIPSecOverlayExit creates a new IPSec overlay exit.
// POST /api/v1/ipsec/overlay/exits
func (g *Gateway) HandleCreateIPSecOverlayExit(w http.ResponseWriter, r *http.Request) {
	var req CreateIPSecOverlayExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate required fields
	if req.ProviderID <= 0 {
		respondWithError(w, http.StatusBadRequest, "provider_id is required", nil)
		return
	}
	if req.ExitName == "" || req.ServerHostname == "" {
		respondWithError(w, http.StatusBadRequest, "exit_name and server_hostname are required", nil)
		return
	}

	// Verify provider exists
	provider, err := g.getIPSecOverlayProviderByID(r.Context(), req.ProviderID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get provider for exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to verify provider", nil)
		return
	}

	// Set default port
	if req.ServerPort == 0 {
		req.ServerPort = 500
	}

	// Verify agent is connected
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Send command to agent to create namespace
	msg := GatewayMessage{
		Type:      "ipsec_overlay_create",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"exit_name":       req.ExitName,
			"exit_id":         0, // Will be set after DB insert
			"provider_name":   provider.Name,
			"provider_id":     req.ProviderID,
			"server_hostname": req.ServerHostname,
			"server_port":     req.ServerPort,
		},
	}

	logger.Info("Sending ipsec_overlay_create command for exit %s", req.ExitName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to create IPSec overlay exit on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create exit on agent", err)
		return
	}

	var nsName, vethHostIP, vethNsIP string
	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Exit creation failed: "+errMsg, nil)
			return
		}
		// Extract namespace info from response
		if result, ok := resp.Data["result"].(map[string]interface{}); ok {
			if ns, ok := result["namespace"].(string); ok {
				nsName = ns
			}
			if ip, ok := result["veth_host_ip"].(string); ok {
				vethHostIP = ip
			}
			if ip, ok := result["veth_ns_ip"].(string); ok {
				vethNsIP = ip
			}
		}
	}

	// Create exit in database with namespace info
	created, err := g.createIPSecOverlayExit(r.Context(), &req, nsName, vethHostIP, vethNsIP)
	if err != nil {
		logger.Error("Failed to create IPSec overlay exit in DB: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create exit", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertIPSecOverlayExitToResponse(*created))
}

// HandleDeleteIPSecOverlayExit deletes an IPSec overlay exit.
// DELETE /api/v1/ipsec/overlay/exits/{id}
func (g *Gateway) HandleDeleteIPSecOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	// Get existing exit
	exit, err := g.getIPSecOverlayExitByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec overlay exit %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve exit", nil)
		return
	}

	// Get provider for agent ID
	provider, err := g.getIPSecOverlayProviderByID(r.Context(), exit.ProviderID)
	if err == nil && provider != nil {
		// Send delete command to agent
		agent := g.GetAgentByID(provider.AgentID)
		if agent != nil {
			msg := GatewayMessage{
				Type:      "ipsec_overlay_delete",
				AgentID:   provider.AgentID,
				Timestamp: time.Now(),
				RequestID: uuid.New().String(),
				Data: map[string]interface{}{
					"exit_name": exit.ExitName,
					"exit_id":   id,
				},
			}

			logger.Info("Sending ipsec_overlay_delete command for exit %s", exit.ExitName)
			resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
			if err != nil {
				logger.Warning("Failed to delete IPSec overlay exit on agent: %v", err)
			} else if resp != nil && resp.Data != nil {
				if success, _ := resp.Data["success"].(bool); !success {
					errMsg, _ := resp.Data["error"].(string)
					logger.Warning("Agent reported failure: %s", errMsg)
				}
			}
		}
	}

	// Delete from database
	if err := g.deleteIPSecOverlayExit(r.Context(), id); err != nil {
		logger.Error("Failed to delete IPSec overlay exit from DB: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete exit", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleConnectIPSecOverlayExit connects an IPSec overlay exit.
// POST /api/v1/ipsec/overlay/exits/{id}/connect
func (g *Gateway) HandleConnectIPSecOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	// Get exit
	exit, err := g.getIPSecOverlayExitByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec overlay exit %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve exit", nil)
		return
	}

	// Get provider for credentials and agent
	provider, err := g.getIPSecOverlayProviderByID(r.Context(), exit.ProviderID)
	if err != nil {
		logger.Error("Failed to get provider for exit %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve provider", nil)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Send activate command to agent (creates namespace, connects tunnel)
	msg := GatewayMessage{
		Type:      "ipsec_overlay_activate",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"exit_name":       exit.ExitName,
			"exit_id":         id,
			"provider_name":   provider.Name,
			"provider_type":   provider.ProviderType,
			"server_hostname": exit.ServerHostname,
			"server_port":     exit.ServerPort,
			"auth_method":     provider.AuthMethod,
			"remote_id":       exit.RemoteID,
			"ike_proposals":   provider.IKEProposals,
			"esp_proposals":   provider.ESPProposals,
			// Credentials will be decrypted on agent side
		},
	}

	logger.Info("Sending ipsec_overlay_activate command for exit %s", exit.ExitName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 120*time.Second)
	if err != nil {
		logger.Error("Failed to connect IPSec overlay exit on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to connect exit on agent", err)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Exit connection failed: "+errMsg, nil)
			return
		}
	}

	// Update exit status in database
	if err := g.updateIPSecOverlayExitStatus(r.Context(), id, true, "healthy"); err != nil {
		logger.Warning("Failed to update exit status: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Exit connected successfully",
	})
}

// HandleDisconnectIPSecOverlayExit disconnects an IPSec overlay exit.
// POST /api/v1/ipsec/overlay/exits/{id}/disconnect
func (g *Gateway) HandleDisconnectIPSecOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	// Get exit
	exit, err := g.getIPSecOverlayExitByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec overlay exit %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve exit", nil)
		return
	}

	// Get provider for agent
	provider, err := g.getIPSecOverlayProviderByID(r.Context(), exit.ProviderID)
	if err != nil {
		logger.Error("Failed to get provider for exit %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve provider", nil)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Send deactivate command to agent
	msg := GatewayMessage{
		Type:      "ipsec_overlay_deactivate",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"exit_name": exit.ExitName,
			"exit_id":   id,
		},
	}

	logger.Info("Sending ipsec_overlay_deactivate command for exit %s", exit.ExitName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to disconnect IPSec overlay exit on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to disconnect exit on agent", err)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Exit disconnection failed: "+errMsg, nil)
			return
		}
	}

	// Update exit status in database
	if err := g.updateIPSecOverlayExitStatus(r.Context(), id, false, "disconnected"); err != nil {
		logger.Warning("Failed to update exit status: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Exit disconnected successfully",
	})
}

// ============================================================================
// Database Operations - Providers
// ============================================================================

func (g *Gateway) getIPSecOverlayProviders(ctx context.Context, agentID, providerType string, limit, offset int) ([]IPSecOverlayProvider, int, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT p.id, p.agent_id, p.name, p.provider_type, p.description, p.auth_method,
		       p.username_encrypted, p.password_encrypted, p.psk_encrypted,
		       p.certificate_encrypted, p.private_key_encrypted, p.ca_certificate,
		       p.ike_proposals, p.esp_proposals, p.enabled, p.created_at, p.updated_at,
		       COALESCE((SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE e.provider_id = p.id), 0) as exit_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE e.provider_id = p.id AND e.is_active = true), 0) as active_exit_count
		FROM ipsec_overlay_providers p
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if agentID != "" {
		query += fmt.Sprintf(" AND p.agent_id = $%d", argIdx)
		args = append(args, agentID)
		argIdx++
	}
	if providerType != "" {
		query += fmt.Sprintf(" AND p.provider_type = $%d", argIdx)
		args = append(args, providerType)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM ipsec_overlay_providers p WHERE 1=1"
	countArgs := []interface{}{}
	countIdx := 1
	if agentID != "" {
		countQuery += fmt.Sprintf(" AND p.agent_id = $%d", countIdx)
		countArgs = append(countArgs, agentID)
		countIdx++
	}
	if providerType != "" {
		countQuery += fmt.Sprintf(" AND p.provider_type = $%d", countIdx)
		countArgs = append(countArgs, providerType)
		countIdx++
	}

	var total int
	if err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	providers := []IPSecOverlayProvider{}
	for rows.Next() {
		var p IPSecOverlayProvider
		err := rows.Scan(
			&p.ID, &p.AgentID, &p.Name, &p.ProviderType, &p.Description, &p.AuthMethod,
			&p.UsernameEncrypted, &p.PasswordEncrypted, &p.PSKEncrypted,
			&p.CertificateEncrypted, &p.PrivateKeyEncrypted, &p.CACertificate,
			pq.Array(&p.IKEProposals), pq.Array(&p.ESPProposals), &p.Enabled, &p.CreatedAt, &p.UpdatedAt,
			&p.ExitCount, &p.ActiveExitCount,
		)
		if err != nil {
			logger.Error("Failed to scan IPSec overlay provider: %v", err)
			continue
		}
		providers = append(providers, p)
	}

	return providers, total, nil
}

func (g *Gateway) getIPSecOverlayProviderByID(ctx context.Context, id int) (*IPSecOverlayProvider, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT p.id, p.agent_id, p.name, p.provider_type, p.description, p.auth_method,
		       p.username_encrypted, p.password_encrypted, p.psk_encrypted,
		       p.certificate_encrypted, p.private_key_encrypted, p.ca_certificate,
		       p.ike_proposals, p.esp_proposals, p.enabled, p.created_at, p.updated_at,
		       COALESCE((SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE e.provider_id = p.id), 0) as exit_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE e.provider_id = p.id AND e.is_active = true), 0) as active_exit_count
		FROM ipsec_overlay_providers p
		WHERE p.id = $1
	`

	var p IPSecOverlayProvider
	err := db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.AgentID, &p.Name, &p.ProviderType, &p.Description, &p.AuthMethod,
		&p.UsernameEncrypted, &p.PasswordEncrypted, &p.PSKEncrypted,
		&p.CertificateEncrypted, &p.PrivateKeyEncrypted, &p.CACertificate,
		pq.Array(&p.IKEProposals), pq.Array(&p.ESPProposals), &p.Enabled, &p.CreatedAt, &p.UpdatedAt,
		&p.ExitCount, &p.ActiveExitCount,
	)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (g *Gateway) createIPSecOverlayProvider(ctx context.Context, req *CreateIPSecOverlayProviderRequest) (*IPSecOverlayProvider, error) {
	db := g.dbManager.GetDB()

	// Encrypt credentials at rest with the master key. encField returns nil
	// for an empty input so the column stays NULL.
	encField := func(v *string) *string {
		if v == nil || *v == "" {
			return nil
		}
		enc := *v
		if e, err := g.agentKeyManager.EncryptKey(*v); err == nil {
			enc = e
		} else {
			logger.Error("Failed to encrypt IPSec overlay provider credential: %v", err)
		}
		return &enc
	}
	usernameEnc := encField(req.Username)
	passwordEnc := encField(req.Password)
	pskEnc := encField(req.PSK)
	certEnc := encField(req.Certificate)
	keyEnc := encField(req.PrivateKey)

	query := `
		INSERT INTO ipsec_overlay_providers (
			agent_id, name, provider_type, description, auth_method,
			username_encrypted, password_encrypted, psk_encrypted,
			certificate_encrypted, private_key_encrypted, ca_certificate,
			ike_proposals, esp_proposals, enabled
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at
	`

	var id int
	var createdAt, updatedAt time.Time
	err := db.QueryRowContext(ctx, query,
		req.AgentID, req.Name, req.ProviderType, req.Description, req.AuthMethod,
		usernameEnc, passwordEnc, pskEnc, certEnc, keyEnc, req.CACertificate,
		pq.Array(req.IKEProposals), pq.Array(req.ESPProposals), req.Enabled,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	return g.getIPSecOverlayProviderByID(ctx, id)
}

func (g *Gateway) updateIPSecOverlayProvider(ctx context.Context, id int, req *CreateIPSecOverlayProviderRequest) (*IPSecOverlayProvider, error) {
	db := g.dbManager.GetDB()

	query := `
		UPDATE ipsec_overlay_providers SET
			name = COALESCE($2, name),
			provider_type = COALESCE($3, provider_type),
			description = COALESCE($4, description),
			auth_method = COALESCE($5, auth_method),
			ike_proposals = COALESCE($6, ike_proposals),
			esp_proposals = COALESCE($7, esp_proposals),
			enabled = COALESCE($8, enabled),
			updated_at = NOW()
		WHERE id = $1
	`

	_, err := db.ExecContext(ctx, query, id,
		req.Name, req.ProviderType, req.Description, req.AuthMethod,
		pq.Array(req.IKEProposals), pq.Array(req.ESPProposals), req.Enabled,
	)
	if err != nil {
		return nil, err
	}

	return g.getIPSecOverlayProviderByID(ctx, id)
}

func (g *Gateway) deleteIPSecOverlayProvider(ctx context.Context, id int) error {
	db := g.dbManager.GetDB()

	// Delete exits first
	_, err := db.ExecContext(ctx, "DELETE FROM ipsec_overlay_exits WHERE provider_id = $1", id)
	if err != nil {
		logger.Warning("Failed to delete exits for provider %d: %v", id, err)
	}

	// Delete provider
	_, err = db.ExecContext(ctx, "DELETE FROM ipsec_overlay_providers WHERE id = $1", id)
	return err
}

// ============================================================================
// Database Operations - Exits
// ============================================================================

func (g *Gateway) getIPSecOverlayExits(ctx context.Context, filter *IPSecOverlayExitFilter) ([]IPSecOverlayExit, int, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT e.id, e.provider_id, e.exit_name, e.server_hostname, e.server_port,
		       e.country_code, e.city, e.remote_id, e.local_ts, e.remote_ts,
		       e.weight, e.is_active, e.health_status, e.latency_ms,
		       e.last_health_check, e.last_connected_at,
		       e.network_namespace, e.veth_host_ip, e.veth_ns_ip,
		       e.created_at, e.updated_at,
		       p.name as provider_name, p.agent_id
		FROM ipsec_overlay_exits e
		JOIN ipsec_overlay_providers p ON e.provider_id = p.id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if filter.ProviderID != nil {
		query += fmt.Sprintf(" AND e.provider_id = $%d", argIdx)
		args = append(args, *filter.ProviderID)
		argIdx++
	}
	if filter.CountryCode != nil {
		query += fmt.Sprintf(" AND e.country_code = $%d", argIdx)
		args = append(args, *filter.CountryCode)
		argIdx++
	}
	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND e.is_active = $%d", argIdx)
		args = append(args, *filter.IsActive)
		argIdx++
	}
	if filter.HealthStatus != nil {
		query += fmt.Sprintf(" AND e.health_status = $%d", argIdx)
		args = append(args, *filter.HealthStatus)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE 1=1"
	countArgs := []interface{}{}
	countIdx := 1
	if filter.ProviderID != nil {
		countQuery += fmt.Sprintf(" AND e.provider_id = $%d", countIdx)
		countArgs = append(countArgs, *filter.ProviderID)
		countIdx++
	}
	if filter.CountryCode != nil {
		countQuery += fmt.Sprintf(" AND e.country_code = $%d", countIdx)
		countArgs = append(countArgs, *filter.CountryCode)
		countIdx++
	}
	if filter.IsActive != nil {
		countQuery += fmt.Sprintf(" AND e.is_active = $%d", countIdx)
		countArgs = append(countArgs, *filter.IsActive)
		countIdx++
	}
	if filter.HealthStatus != nil {
		countQuery += fmt.Sprintf(" AND e.health_status = $%d", countIdx)
		countArgs = append(countArgs, *filter.HealthStatus)
		countIdx++
	}

	var total int
	if err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY e.weight DESC, e.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	exits := []IPSecOverlayExit{}
	for rows.Next() {
		var e IPSecOverlayExit
		err := rows.Scan(
			&e.ID, &e.ProviderID, &e.ExitName, &e.ServerHostname, &e.ServerPort,
			&e.CountryCode, &e.City, &e.RemoteID, pq.Array(&e.LocalTS), pq.Array(&e.RemoteTS),
			&e.Weight, &e.IsActive, &e.HealthStatus, &e.LatencyMs,
			&e.LastHealthCheck, &e.LastConnectedAt,
			&e.NetworkNamespace, &e.VethHostIP, &e.VethNsIP,
			&e.CreatedAt, &e.UpdatedAt,
			&e.ProviderName, &e.AgentID,
		)
		if err != nil {
			logger.Error("Failed to scan IPSec overlay exit: %v", err)
			continue
		}
		exits = append(exits, e)
	}

	return exits, total, nil
}

func (g *Gateway) getIPSecOverlayExitByID(ctx context.Context, id int) (*IPSecOverlayExit, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT e.id, e.provider_id, e.exit_name, e.server_hostname, e.server_port,
		       e.country_code, e.city, e.remote_id, e.local_ts, e.remote_ts,
		       e.weight, e.is_active, e.health_status, e.latency_ms,
		       e.last_health_check, e.last_connected_at,
		       e.network_namespace, e.veth_host_ip, e.veth_ns_ip,
		       e.created_at, e.updated_at,
		       p.name as provider_name, p.agent_id
		FROM ipsec_overlay_exits e
		JOIN ipsec_overlay_providers p ON e.provider_id = p.id
		WHERE e.id = $1
	`

	var e IPSecOverlayExit
	err := db.QueryRowContext(ctx, query, id).Scan(
		&e.ID, &e.ProviderID, &e.ExitName, &e.ServerHostname, &e.ServerPort,
		&e.CountryCode, &e.City, &e.RemoteID, pq.Array(&e.LocalTS), pq.Array(&e.RemoteTS),
		&e.Weight, &e.IsActive, &e.HealthStatus, &e.LatencyMs,
		&e.LastHealthCheck, &e.LastConnectedAt,
		&e.NetworkNamespace, &e.VethHostIP, &e.VethNsIP,
		&e.CreatedAt, &e.UpdatedAt,
		&e.ProviderName, &e.AgentID,
	)
	if err != nil {
		return nil, err
	}

	return &e, nil
}

func (g *Gateway) createIPSecOverlayExit(ctx context.Context, req *CreateIPSecOverlayExitRequest, nsName, vethHostIP, vethNsIP string) (*IPSecOverlayExit, error) {
	db := g.dbManager.GetDB()

	// Auto-resolve interface_id from provider's agent -> overlay_providers interface
	var interfaceID *int
	_ = db.QueryRowContext(ctx, `
		SELECT ii.id FROM ipsec_interfaces ii
		JOIN ipsec_overlay_providers p ON p.agent_id = ii.agent_id
		WHERE p.id = $1 AND ii.interface_role = 'overlay_providers'
		LIMIT 1
	`, req.ProviderID).Scan(&interfaceID)

	query := `
		INSERT INTO ipsec_overlay_exits (
			provider_id, interface_id, exit_name, server_hostname, server_port,
			country_code, city, remote_id, local_ts, remote_ts, weight,
			network_namespace, veth_host_ip, veth_ns_ip
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at
	`

	var nsNamePtr, vethHostPtr, vethNsPtr *string
	if nsName != "" {
		nsNamePtr = &nsName
	}
	if vethHostIP != "" {
		vethHostPtr = &vethHostIP
	}
	if vethNsIP != "" {
		vethNsPtr = &vethNsIP
	}

	var id int
	var createdAt, updatedAt time.Time
	err := db.QueryRowContext(ctx, query,
		req.ProviderID, interfaceID, req.ExitName, req.ServerHostname, req.ServerPort,
		req.CountryCode, req.City, req.RemoteID, pq.Array(req.LocalTS), pq.Array(req.RemoteTS), req.Weight,
		nsNamePtr, vethHostPtr, vethNsPtr,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	return g.getIPSecOverlayExitByID(ctx, id)
}

func (g *Gateway) deleteIPSecOverlayExit(ctx context.Context, id int) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, "DELETE FROM ipsec_overlay_exits WHERE id = $1", id)
	return err
}

func (g *Gateway) updateIPSecOverlayExitStatus(ctx context.Context, id int, isActive bool, healthStatus string) error {
	db := g.dbManager.GetDB()

	query := `
		UPDATE ipsec_overlay_exits SET
			is_active = $2,
			health_status = $3,
			last_health_check = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`

	if isActive {
		query = `
			UPDATE ipsec_overlay_exits SET
				is_active = $2,
				health_status = $3,
				last_connected_at = NOW(),
				last_health_check = NOW(),
				updated_at = NOW()
			WHERE id = $1
		`
	}

	_, err := db.ExecContext(ctx, query, id, isActive, healthStatus)
	return err
}

// ============================================================================
// Helper Functions
// ============================================================================

func convertIPSecOverlayProviderToResponse(p IPSecOverlayProvider) IPSecOverlayProviderResponse {
	hasCredentials := (p.UsernameEncrypted != nil && *p.UsernameEncrypted != "") ||
		(p.PSKEncrypted != nil && *p.PSKEncrypted != "")
	hasCertificate := p.CertificateEncrypted != nil && *p.CertificateEncrypted != ""

	return IPSecOverlayProviderResponse{
		ID:              p.ID,
		AgentID:         p.AgentID,
		Name:            p.Name,
		ProviderType:    p.ProviderType,
		Description:     p.Description,
		AuthMethod:      p.AuthMethod,
		HasCredentials:  hasCredentials,
		HasCertificate:  hasCertificate,
		IKEProposals:    p.IKEProposals,
		ESPProposals:    p.ESPProposals,
		Enabled:         p.Enabled,
		ExitCount:       p.ExitCount,
		ActiveExitCount: p.ActiveExitCount,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}

func convertIPSecOverlayExitToResponse(e IPSecOverlayExit) IPSecOverlayExitResponse {
	return IPSecOverlayExitResponse{
		ID:               e.ID,
		ProviderID:       e.ProviderID,
		ProviderName:     e.ProviderName,
		ExitName:         e.ExitName,
		ServerHostname:   e.ServerHostname,
		ServerPort:       e.ServerPort,
		CountryCode:      e.CountryCode,
		City:             e.City,
		Weight:           e.Weight,
		IsActive:         e.IsActive,
		HealthStatus:     e.HealthStatus,
		LatencyMs:        e.LatencyMs,
		LastHealthCheck:  e.LastHealthCheck,
		LastConnectedAt:  e.LastConnectedAt,
		NetworkNamespace: e.NetworkNamespace,
		CreatedAt:        e.CreatedAt,
		UpdatedAt:        e.UpdatedAt,
	}
}
