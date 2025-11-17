package main

import (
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
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayProviderAPIHandler handles overlay provider HTTP API endpoints
type OverlayProviderAPIHandler struct {
	getDB                func() *sql.DB
	gateway              *Gateway
	importUseCase        *use_cases.ImportOverlayProviderUseCase
	listUseCase          *use_cases.ListOverlayProvidersUseCase
	activateUseCase      *use_cases.ActivateOverlayProviderUseCase
	healthCheckUseCase   *use_cases.HealthCheckProviderUseCase
	deleteUseCase        *use_cases.DeleteOverlayProviderUseCase
}

// NewOverlayProviderAPIHandler creates a new overlay provider API handler
func NewOverlayProviderAPIHandler(getDB func() *sql.DB, gateway *Gateway) *OverlayProviderAPIHandler {
	db := getDB()

	// Initialize repositories
	providerRepo := persistence.NewPostgresOverlayProviderRepository(db)
	importRepo := persistence.NewPostgresConfigImportRepository(db)
	historyRepo := persistence.NewPostgresEndpointHistoryRepository(db)

	// Initialize services
	configImportService := services.NewConfigImportService(importRepo)

	// Initialize use cases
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

	return &OverlayProviderAPIHandler{
		getDB:              getDB,
		gateway:            gateway,
		importUseCase:      importUseCase,
		listUseCase:        listUseCase,
		activateUseCase:    activateUseCase,
		healthCheckUseCase: healthCheckUseCase,
		deleteUseCase:      deleteUseCase,
	}
}

// ImportProviderRequest represents import request body
type ImportProviderRequest struct {
	InterfaceID  int     `json:"interface_id"`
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

// HandleImportProvider imports overlay provider from .conf file
func (h *OverlayProviderAPIHandler) HandleImportProvider(w http.ResponseWriter, r *http.Request) {
	var req ImportProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Invalid request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get user ID from context for audit trail
	userID := h.getUserIDFromContext(r)

	// Execute import use case
	importReq := &use_cases.ImportRequest{
		InterfaceID:  req.InterfaceID,
		ProviderName: req.ProviderName,
		CountryCode:  req.CountryCode,
		City:         req.City,
		ConfigFile:   req.ConfigFile,
		ImportedBy:   userID,
	}

	result, err := h.importUseCase.Execute(r.Context(), importReq)
	if err != nil {
		logger.Error("Import provider failed: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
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

// HandleListProviders lists overlay providers with filters
func (h *OverlayProviderAPIHandler) HandleListProviders(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	interfaceIDStr := r.URL.Query().Get("interface_id")
	if interfaceIDStr == "" {
		http.Error(w, "interface_id is required", http.StatusBadRequest)
		return
	}

	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		http.Error(w, "invalid interface_id", http.StatusBadRequest)
		return
	}

	countryCode := r.URL.Query().Get("country_code")
	healthyOnly := r.URL.Query().Get("healthy_only") == "true"

	// Execute list use case
	listReq := &use_cases.ListRequest{
		InterfaceID: interfaceID,
		CountryCode: nil,
		HealthyOnly: healthyOnly,
	}

	if countryCode != "" {
		listReq.CountryCode = &countryCode
	}

	result, err := h.listUseCase.Execute(r.Context(), listReq)
	if err != nil {
		logger.Error("List providers failed: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.respondJSON(w, result, http.StatusOK)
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
		http.Error(w, "Invalid request body", http.StatusBadRequest)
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Send WebSocket command to agent to switch overlay endpoint
	if err := h.sendOverlaySwitchCommand(result); err != nil {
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
		http.Error(w, "invalid provider_id", http.StatusBadRequest)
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
		http.Error(w, err.Error(), http.StatusInternalServerError)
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
		http.Error(w, "invalid provider_id", http.StatusBadRequest)
		return
	}

	// Execute delete use case
	deleteReq := &use_cases.DeleteRequest{
		ProviderID: providerID,
	}

	result, err := h.deleteUseCase.Execute(r.Context(), deleteReq)
	if err != nil {
		logger.Error("Delete provider failed: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondJSON(w, result, http.StatusOK)
}

// sendOverlaySwitchCommand sends WebSocket command to agent
func (h *OverlayProviderAPIHandler) sendOverlaySwitchCommand(
	config *use_cases.ActivateResponse,
) error {
	// Get agent for interface
	agent := h.getAgentForInterface(config.InterfaceID)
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
			"interface_id":          config.InterfaceID,
			"provider_name":         config.ProviderName,
			"endpoint":              config.Endpoint,
			"public_key":            config.PublicKey,
			"allowed_ips":           config.AllowedIPs,
			"persistent_keepalive":  config.PersistentKeepalive,
		},
	}

	if config.PresharedKey != nil {
		command.Data["preshared_key"] = *config.PresharedKey
	}

	// Send command to agent
	return agent.SendCommand(command)
}

// getAgentForInterface retrieves agent connection for interface
func (h *OverlayProviderAPIHandler) getAgentForInterface(interfaceID int) *AgentConnection {
	// Query interface to get agent_id
	var agentID string
	err := h.getDB().QueryRow(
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
