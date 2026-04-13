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
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/application/use_cases"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// joinStringArray joins string array with comma separator
func joinStringArray(arr []string) string {
	result := ""
	for i, s := range arr {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}

// OverlayProviderAPIHandler handles overlay provider HTTP API endpoints
type OverlayProviderAPIHandler struct {
	getDB                 func() *sql.DB
	gateway               *Gateway
	importUseCase         *use_cases.ImportOverlayProviderUseCase
	listUseCase           *use_cases.ListOverlayProvidersUseCase
	activateUseCase       *use_cases.ActivateOverlayProviderUseCase
	healthCheckUseCase    *use_cases.HealthCheckProviderUseCase
	deleteUseCase         *use_cases.DeleteOverlayProviderUseCase
	setPolicyUseCase      *use_cases.SetRoutingPolicyUseCase
	getPolicyUseCase      *use_cases.GetRoutingPolicyUseCase
	selectEndpointUseCase *use_cases.SelectBestEndpointUseCase
}

// NewOverlayProviderAPIHandler creates a new overlay provider API handler
func NewOverlayProviderAPIHandler(getDB func() *sql.DB, gateway *Gateway) *OverlayProviderAPIHandler {
	db := getDB()

	// Initialize repositories
	providerRepo := persistence.NewPostgresOverlayProviderRepository(db)
	importRepo := persistence.NewPostgresConfigImportRepository(db)
	historyRepo := persistence.NewPostgresEndpointHistoryRepository(db)
	policyRepo := persistence.NewPostgresRoutingPolicyRepository(db)

	// Initialize services
	configImportService := services.NewConfigImportService(importRepo)
	overlaySelector := services.NewOverlaySelector(providerRepo, policyRepo)

	// Initialize provider use cases
	importUseCase := use_cases.NewImportOverlayProviderUseCase(
		configImportService,
		providerRepo,
		importRepo,
	)
	listUseCase := use_cases.NewListOverlayProvidersUseCase(providerRepo)
	activateUseCase := use_cases.NewActivateOverlayProviderUseCase(
		providerRepo,
		historyRepo,
	)
	healthCheckUseCase := use_cases.NewHealthCheckProviderUseCase(
		providerRepo,
		historyRepo,
	)
	deleteUseCase := use_cases.NewDeleteOverlayProviderUseCase(
		providerRepo,
		historyRepo,
	)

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
		importUseCase:         importUseCase,
		listUseCase:           listUseCase,
		activateUseCase:       activateUseCase,
		healthCheckUseCase:    healthCheckUseCase,
		deleteUseCase:         deleteUseCase,
		setPolicyUseCase:      setPolicyUseCase,
		getPolicyUseCase:      getPolicyUseCase,
		selectEndpointUseCase: selectEndpointUseCase,
	}
}

// ImportProviderRequest represents import request body (global provider pool)
type ImportProviderRequest struct {
	ProviderName string  `json:"provider_name"`
	CountryCode  *string `json:"country_code,omitempty"`
	City         *string `json:"city,omitempty"`
	ConfigFile   string  `json:"config_file"` // base64 encoded
}

// ImportProviderResponse represents import response
type ImportProviderResponse struct {
	ProviderID   string   `json:"provider_id"`
	ImportID     string   `json:"import_id"`
	ImportStatus string   `json:"import_status"`
	Warnings     []string `json:"warnings,omitempty"`
}

// OverlayProvider represents overlay provider for API response
type OverlayProvider struct {
	ID                  int       `json:"id"`
	ProviderName        string    `json:"provider_name"`
	CountryCode         string    `json:"country_code"`
	City                string    `json:"city,omitempty"`
	Endpoint            string    `json:"endpoint"`
	PublicKey           string    `json:"public_key"`
	PresharedKey        string    `json:"preshared_key,omitempty"`
	AllowedIPs          string    `json:"allowed_ips"`
	DNS                 string    `json:"dns,omitempty"`
	MTU                 int       `json:"mtu"`
	PersistentKeepalive int       `json:"persistent_keepalive"`
	Status              string    `json:"status"`
	HealthStatus        string    `json:"health_status"`
	LatencyMs           int       `json:"latency_ms,omitempty"`
	LastHealthCheck     time.Time `json:"last_health_check,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// HandleImportProvider imports overlay provider from .conf file
func (h *OverlayProviderAPIHandler) HandleImportProvider(w http.ResponseWriter, r *http.Request) {
	var req ImportProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Invalid request body: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get user ID from context for audit trail
	userID := h.getUserIDFromContext(r)

	// Execute import use case (global provider pool)
	importReq := &use_cases.ImportRequest{
		ProviderName: req.ProviderName,
		CountryCode:  req.CountryCode,
		City:         req.City,
		ConfigFile:   req.ConfigFile,
		ImportedBy:   userID,
	}

	result, err := h.importUseCase.Execute(r.Context(), importReq)
	if err != nil {
		logger.Error("Import provider failed: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	response := ImportProviderResponse{
		ProviderID:   result.ProviderID.String(),
		ImportID:     result.ImportID.String(),
		ImportStatus: string(result.ImportStatus),
		Warnings:     result.Warnings,
	}

	h.respondJSON(w, response, http.StatusCreated)
}

// HandleListProviders lists overlay providers from global pool
func (h *OverlayProviderAPIHandler) HandleListProviders(w http.ResponseWriter, r *http.Request) {
	// Query providers from global pool (no interface_id required)
	countryCode := r.URL.Query().Get("country_code")
	healthyOnly := r.URL.Query().Get("healthy_only") == "true"

	// List all providers from global pool (wireguard_peers on overlay_providers interfaces)
	providers, err := h.getDB().QueryContext(r.Context(), `
		SELECT
			p.id, COALESCE(p.peer_name, ''), COALESCE(p.provider_country_code, ''),
			p.provider_city, p.endpoint, p.public_key,
			p.preshared_key_encrypted, p.allowed_ips, i.dns, COALESCE(i.mtu, 1420),
			COALESCE(p.persistent_keepalive, 25),
			COALESCE(p.health_status, 'unknown'), p.latency_ms, p.last_health_check,
			p.created_at, p.updated_at
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_role = 'overlay_providers'
		  AND p.pending_deletion = false
		  AND ($1 = '' OR p.provider_country_code = $2)
		  AND ($3 = false OR p.health_status = 'healthy')
		ORDER BY p.created_at DESC
	`, countryCode, countryCode, healthyOnly)

	if err != nil {
		logger.Error("List providers failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list providers", nil)
		return
	}
	defer providers.Close()

	var providerList []OverlayProvider
	for providers.Next() {
		var p OverlayProvider
		var city sql.NullString
		var presharedKey sql.NullString
		var allowedIPsStr sql.NullString
		var dnsStr sql.NullString
		var latencyMs sql.NullFloat64
		var lastHealthCheck sql.NullTime

		err := providers.Scan(
			&p.ID, &p.ProviderName, &p.CountryCode, &city, &p.Endpoint,
			&p.PublicKey, &presharedKey, &allowedIPsStr, &dnsStr, &p.MTU,
			&p.PersistentKeepalive, &p.HealthStatus,
			&latencyMs, &lastHealthCheck, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			logger.Error("Scan provider failed: %v", err)
			continue
		}

		if city.Valid {
			p.City = city.String
		}
		if presharedKey.Valid {
			p.PresharedKey = presharedKey.String
		}
		if allowedIPsStr.Valid && allowedIPsStr.String != "" {
			p.AllowedIPs = allowedIPsStr.String
		}
		if dnsStr.Valid && dnsStr.String != "" {
			p.DNS = dnsStr.String
		}
		if latencyMs.Valid {
			p.LatencyMs = int(latencyMs.Float64)
		}
		if lastHealthCheck.Valid {
			p.LastHealthCheck = lastHealthCheck.Time
		}

		p.Status = string(p.HealthStatus) // Use health_status as status

		providerList = append(providerList, p)
	}

	response := map[string]interface{}{
		"providers": providerList,
		"total":     len(providerList),
	}

	h.respondJSON(w, response, http.StatusOK)
}

// ActivateProviderRequest represents activate request body
type ActivateProviderRequest struct {
	ProviderID uuid.UUID              `json:"provider_id"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// HandleActivateProvider activates an overlay provider
func (h *OverlayProviderAPIHandler) HandleActivateProvider(w http.ResponseWriter, r *http.Request) {
	var req ActivateProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Invalid request body: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Execute activate use case
	activateReq := &use_cases.ActivateRequest{
		ProviderID:  req.ProviderID,
		TriggerType: entities.TriggerAPI,
		Metadata:    req.Metadata,
	}

	result, err := h.activateUseCase.Execute(r.Context(), activateReq)
	if err != nil {
		logger.Error("Activate provider failed: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Send WebSocket command to agent to switch overlay endpoint
	if err := h.sendOverlaySwitchCommand(r.Context(), result); err != nil {
		logger.Warning("Failed to send overlay switch command to agent: %v", err)
		// Don't fail the request - provider is activated in DB
	}

	h.respondJSON(w, result, http.StatusOK)
}

// HandleHealthCheckProvider performs health check on provider
func (h *OverlayProviderAPIHandler) HandleHealthCheckProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerIDStr := vars["provider_id"]

	providerID, err := uuid.Parse(providerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid provider_id", nil)
		return
	}

	// Execute health check use case
	healthReq := &use_cases.HealthCheckRequest{
		ProviderID:     providerID,
		TimeoutSeconds: 5,
		RecordFailure:  true,
	}

	result, err := h.healthCheckUseCase.Execute(r.Context(), healthReq)
	if err != nil {
		logger.Error("Health check failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	h.respondJSON(w, result, http.StatusOK)
}

// HandleDeleteProvider deletes an overlay provider
func (h *OverlayProviderAPIHandler) HandleDeleteProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerIDStr := vars["provider_id"]

	providerID, err := uuid.Parse(providerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid provider_id", nil)
		return
	}

	// Execute delete use case
	deleteReq := &use_cases.DeleteRequest{
		ProviderID: providerID,
	}

	result, err := h.deleteUseCase.Execute(r.Context(), deleteReq)
	if err != nil {
		logger.Error("Delete provider failed: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	h.respondJSON(w, result, http.StatusOK)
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
	var agentID string
	err := h.getDB().QueryRowContext(ctx,
		"SELECT agent_id FROM wireguard_interfaces WHERE id = $1",
		interfaceID,
	).Scan(&agentID)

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

// getUserIDFromContext extracts user ID from request context
func (h *OverlayProviderAPIHandler) getUserIDFromContext(r *http.Request) *string {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		return nil
	}
	return &claims.UserID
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
