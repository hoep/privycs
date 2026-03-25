package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/application/use_cases"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayRoutingAPIHandler handles overlay routing HTTP API endpoints
type OverlayRoutingAPIHandler struct {
	getDB                    func() *sql.DB
	gateway                  *Gateway
	linkUseCase              *use_cases.LinkRoutingInterfacesUseCase
	configureGeoRulesUseCase *use_cases.ConfigureGeoRulesUseCase
}

// NewOverlayRoutingAPIHandler creates a new overlay routing API handler
func NewOverlayRoutingAPIHandler(
	getDB func() *sql.DB,
	gateway *Gateway,
) *OverlayRoutingAPIHandler {
	db := getDB()

	// Initialize repositories
	providerRepo := persistence.NewPostgresOverlayProviderRepository(db)
	peerRoutingRuleRepo := persistence.NewPostgresPeerRoutingRuleRepository(db)
	interfaceRepo := persistence.NewPostgresInterfaceRepository(db)

	// Initialize use cases
	linkUseCase := use_cases.NewLinkRoutingInterfacesUseCase(
		providerRepo,
		interfaceRepo,
	)
	configureGeoRulesUseCase := use_cases.NewConfigureGeoRulesUseCase(
		peerRoutingRuleRepo,
		providerRepo,
		interfaceRepo,
	)

	return &OverlayRoutingAPIHandler{
		getDB:                    getDB,
		gateway:                  gateway,
		linkUseCase:              linkUseCase,
		configureGeoRulesUseCase: configureGeoRulesUseCase,
	}
}

// HandleListRoutingInterfaces handles GET /api/v1/overlay/routing-interfaces
func (h *OverlayRoutingAPIHandler) HandleListRoutingInterfaces(
	w http.ResponseWriter,
	r *http.Request,
) {
	db := h.getDB()
	providerRepo := persistence.NewPostgresOverlayProviderRepository(db)

	providers, err := providerRepo.ListAll(r.Context())
	if err != nil {
		logger.Error("List routing interfaces failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list routing interfaces", nil)
		return
	}

	response := buildRoutingInterfacesResponse(providers)
	writeJSONResponse(w, http.StatusOK, response)
}

// LinkRoutingInterfacesRequest represents link request body
type LinkRoutingInterfacesRequest struct {
	RoutingInterfaceIDs []string `json:"routing_interface_ids"`
	RoutingStrategy     string   `json:"routing_strategy"`
	CurrentProviderID   *string  `json:"current_provider_id,omitempty"`
	LinkedBy            *string  `json:"linked_by,omitempty"`
}

// HandleLinkRoutingInterfaces handles POST /api/v1/interfaces/{id}/overlay/links
func (h *OverlayRoutingAPIHandler) HandleLinkRoutingInterfaces(
	w http.ResponseWriter,
	r *http.Request,
) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	var req LinkRoutingInterfacesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	providerIDs, err := parseProviderIDs(req.RoutingInterfaceIDs)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	var currentProviderID *uuid.UUID
	if req.CurrentProviderID != nil {
		id, err := uuid.Parse(*req.CurrentProviderID)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid current provider ID", nil)
			return
		}
		currentProviderID = &id
	}

	useCaseReq := &use_cases.LinkRequest{
		ServerInterfaceID:   interfaceID,
		RoutingInterfaceIDs: providerIDs,
		RoutingStrategy:     req.RoutingStrategy,
		CurrentProviderID:   currentProviderID,
		LinkedBy:            req.LinkedBy,
	}

	response, err := h.linkUseCase.Execute(r.Context(), useCaseReq)
	if err != nil {
		logger.Error("Link routing interfaces failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to link routing interfaces", err)
		return
	}

	writeJSONResponse(w, http.StatusOK, response)
}

// HandleUnlinkRoutingInterface handles DELETE /api/v1/interfaces/{id}/overlay/links/{provider_id}
func (h *OverlayRoutingAPIHandler) HandleUnlinkRoutingInterface(
	w http.ResponseWriter,
	r *http.Request,
) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	providerID, err := uuid.Parse(vars["provider_id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	db := h.getDB()
	providerRepo := persistence.NewPostgresOverlayProviderRepository(db)

	if err := providerRepo.UnlinkFromInterface(r.Context(), interfaceID, providerID); err != nil {
		logger.Error("Unlink routing interface failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to unlink routing interface", nil)
		return
	}

	writeJSONResponse(w, http.StatusOK, map[string]string{"message": "Routing interface unlinked"})
}

// ConfigureGeoRulesRequest represents geo-rules configuration request
type ConfigureGeoRulesRequest struct {
	Rules           []GeoRuleInput `json:"rules"`
	CreatedBy       *string        `json:"created_by,omitempty"`
	ReplaceExisting bool           `json:"replace_existing"`
}

// GeoRuleInput represents a single geo-rule input
type GeoRuleInput struct {
	CountryCode        string `json:"country_code"`
	RoutingInterfaceID string `json:"routing_interface_id"`
	Priority           int    `json:"priority"`
}

// HandleConfigureGeoRules handles POST /api/v1/interfaces/{id}/overlay/geo-rules
func (h *OverlayRoutingAPIHandler) HandleConfigureGeoRules(
	w http.ResponseWriter,
	r *http.Request,
) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	var req ConfigureGeoRulesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	rules, err := parseGeoRules(req.Rules)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	useCaseReq := &use_cases.ConfigureGeoRulesRequest{
		ServerInterfaceID: interfaceID,
		Rules:             rules,
		CreatedBy:         req.CreatedBy,
		ReplaceExisting:   req.ReplaceExisting,
	}

	response, err := h.configureGeoRulesUseCase.Execute(r.Context(), useCaseReq)
	if err != nil {
		logger.Error("Configure geo-rules failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to configure geo-rules", err)
		return
	}

	writeJSONResponse(w, http.StatusOK, response)
}

// HandleListGeoRules handles GET /api/v1/interfaces/{id}/overlay/geo-rules
func (h *OverlayRoutingAPIHandler) HandleListGeoRules(
	w http.ResponseWriter,
	r *http.Request,
) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	db := h.getDB()
	ruleRepo := persistence.NewPostgresPeerRoutingRuleRepository(db)

	rules, err := ruleRepo.ListGeoRules(r.Context(), interfaceID)
	if err != nil {
		logger.Error("List geo-rules failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list geo-rules", nil)
		return
	}

	response := buildGeoRulesResponse(rules)
	writeJSONResponse(w, http.StatusOK, response)
}
