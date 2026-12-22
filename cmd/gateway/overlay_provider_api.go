package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/application/use_cases"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayProviderAPIHandler handles overlay provider HTTP API endpoints
type OverlayProviderAPIHandler struct {
	getDB                 func() *sql.DB
	gateway               *Gateway
	setPolicyUseCase      *use_cases.SetRoutingPolicyUseCase
	getPolicyUseCase      *use_cases.GetRoutingPolicyUseCase
	selectEndpointUseCase *use_cases.SelectBestEndpointUseCase
}

// NewOverlayProviderAPIHandler creates a new overlay provider API handler
func NewOverlayProviderAPIHandler(getDB func() *sql.DB, gateway *Gateway) *OverlayProviderAPIHandler {
	db := getDB()

	// Initialize repositories
	providerRepo := persistence.NewPostgresOverlayProviderRepository(db)
	historyRepo := persistence.NewPostgresEndpointHistoryRepository(db)
	policyRepo := persistence.NewPostgresRoutingPolicyRepository(db)

	// Initialize services
	overlaySelector := services.NewOverlaySelector(providerRepo, policyRepo)

	// Initialize routing policy use cases
	setPolicyUseCase := use_cases.NewSetRoutingPolicyUseCase(policyRepo)
	getPolicyUseCase := use_cases.NewGetRoutingPolicyUseCase(policyRepo)
	selectEndpointUseCase := use_cases.NewSelectBestEndpointUseCase(
		overlaySelector,
		policyRepo,
		providerRepo,
		historyRepo,
	)

	return &OverlayProviderAPIHandler{
		getDB:                 getDB,
		gateway:               gateway,
		setPolicyUseCase:      setPolicyUseCase,
		getPolicyUseCase:      getPolicyUseCase,
		selectEndpointUseCase: selectEndpointUseCase,
	}
}

// sendOverlaySwitchCommand sends WebSocket command to agent
func (h *OverlayProviderAPIHandler) sendOverlaySwitchCommand(
	ctx context.Context,
	config *use_cases.ActivateResponse,
) error {
	// Get agent for interface
	agent := h.getAgentForInterface(ctx, config.InterfaceID)
	if agent == nil {
		logger.Error("agent not found for interface %d", config.InterfaceID)
		return fmt.Errorf("agent not found for interface %d", config.InterfaceID)
	}

	// Build WebSocket command
	command := GatewayMessage{
		Type:      "overlay_switch_endpoint",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interface_id":         config.InterfaceID,
			"provider_name":        config.ProviderName,
			"endpoint":             config.Endpoint,
			"public_key":           config.PublicKey,
			"allowed_ips":          config.AllowedIPs,
			"persistent_keepalive": config.PersistentKeepalive,
		},
	}

	if config.PresharedKey != nil {
		command.Data["preshared_key"] = *config.PresharedKey
	}

	// Send command to agent
	return agent.SendCommand(command)
}

// getAgentForInterface retrieves agent connection for interface
func (h *OverlayProviderAPIHandler) getAgentForInterface(ctx context.Context, interfaceID int) *AgentConnection {
	// Query interface to get agent_id
	agentID, err := repository.NewWireGuardSQL(h.getDB()).GetInterfaceAgentID(ctx, interfaceID)
	if err != nil {
		logger.Error("Failed to get agent_id for interface %d: %v", interfaceID, err)
		return nil
	}

	// Get agent connection from gateway
	h.gateway.agentsMutex.RLock()
	agent := h.gateway.agents[agentID]
	h.gateway.agentsMutex.RUnlock()

	return agent
}

// respondJSON sends JSON response
func (h *OverlayProviderAPIHandler) respondJSON(
	w http.ResponseWriter,
	data interface{},
	statusCode int,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

// HandleSetRoutingPolicy sets or updates routing policy
func (h *OverlayProviderAPIHandler) HandleSetRoutingPolicy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		InterfaceID                 int      `json:"interface_id"`
		SelectionStrategy           string   `json:"selection_strategy"`
		PreferredCountries          []string `json:"preferred_countries"`
		ExcludeCountries            []string `json:"exclude_countries"`
		EnableRotation              bool     `json:"enable_rotation"`
		RotationIntervalMinutes     int      `json:"rotation_interval_minutes"`
		FallbackProviderID          *string  `json:"fallback_provider_id"`
		FallbackEnabled             bool     `json:"fallback_enabled"`
		MaxAcceptableLatencyMs      int      `json:"max_acceptable_latency_ms"`
		LatencyCheckIntervalMinutes int      `json:"latency_check_interval_minutes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Invalid request body: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Parse fallback provider ID if provided
	var fallbackID *uuid.UUID
	if req.FallbackProviderID != nil {
		id, err := uuid.Parse(*req.FallbackProviderID)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid fallback_provider_id", nil)
			return
		}
		fallbackID = &id
	}

	// Build use case request
	setPolicyReq := &use_cases.SetPolicyRequest{
		InterfaceID:                 req.InterfaceID,
		SelectionStrategy:           value_objects.SelectionStrategy(req.SelectionStrategy),
		PreferredCountries:          req.PreferredCountries,
		ExcludeCountries:            req.ExcludeCountries,
		EnableRotation:              req.EnableRotation,
		RotationIntervalMinutes:     req.RotationIntervalMinutes,
		FallbackProviderID:          fallbackID,
		FallbackEnabled:             req.FallbackEnabled,
		MaxAcceptableLatencyMs:      req.MaxAcceptableLatencyMs,
		LatencyCheckIntervalMinutes: req.LatencyCheckIntervalMinutes,
	}

	// Execute use case
	result, err := h.setPolicyUseCase.Execute(r.Context(), setPolicyReq)
	if err != nil {
		logger.Error("Set routing policy failed: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	h.respondJSON(w, result, http.StatusOK)
}

// HandleGetRoutingPolicy retrieves routing policy
func (h *OverlayProviderAPIHandler) HandleGetRoutingPolicy(w http.ResponseWriter, r *http.Request) {
	interfaceIDStr := r.URL.Query().Get("interface_id")
	if interfaceIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "interface_id is required", nil)
		return
	}

	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface_id", nil)
		return
	}

	// Execute use case
	getPolicyReq := &use_cases.GetPolicyRequest{
		InterfaceID: interfaceID,
	}

	result, err := h.getPolicyUseCase.Execute(r.Context(), getPolicyReq)
	if err != nil {
		logger.Error("Get routing policy failed: %v", err)
		respondWithError(w, http.StatusNotFound, err.Error(), err)
		return
	}

	h.respondJSON(w, result, http.StatusOK)
}

// HandleSelectBestEndpoint selects and activates best provider
func (h *OverlayProviderAPIHandler) HandleSelectBestEndpoint(w http.ResponseWriter, r *http.Request) {
	var req struct {
		InterfaceID    int  `json:"interface_id"`
		ForceSelection bool `json:"force_selection"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Invalid request body: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Execute use case
	selectReq := &use_cases.SelectEndpointRequest{
		InterfaceID:    req.InterfaceID,
		ForceSelection: req.ForceSelection,
		TriggerType:    entities.TriggerAPI,
	}

	result, err := h.selectEndpointUseCase.Execute(r.Context(), selectReq)
	if err != nil {
		logger.Error("Select best endpoint failed: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Send WebSocket command to agent (convert SelectEndpointResponse to ActivateResponse format)
	activateResp := &use_cases.ActivateResponse{
		InterfaceID:         req.InterfaceID,
		ProviderName:        result.ProviderName,
		Endpoint:            result.Endpoint,
		PublicKey:           result.PublicKey,
		PresharedKey:        result.PresharedKey,
		AllowedIPs:          result.AllowedIPs,
		PersistentKeepalive: 25,
	}

	if err := h.sendOverlaySwitchCommand(r.Context(), activateResp); err != nil {
		logger.Warning("Failed to send overlay switch command to agent: %v", err)
	}

	h.respondJSON(w, result, http.StatusOK)
}
