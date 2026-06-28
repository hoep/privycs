package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
)

// HandleListPeerTemplates retrieves all peer templates
// GET /api/v1/vpn/peer-templates
func (g *Gateway) HandleListPeerTemplates(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	db := g.dbManager.GetDB()
	uc := usecases.NewPeerTemplateOperationsUseCase(db)
	templates, err := uc.ListTemplates(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list templates", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    templates,
		"count":   len(templates),
	})
}

// HandleGetPeerTemplate retrieves a specific peer template
// GET /api/v1/vpn/peer-templates/{id}
func (g *Gateway) HandleGetPeerTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewPeerTemplateOperationsUseCase(db)
	template, err := uc.GetTemplate(ctx, templateID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Template not found", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    template,
	})
}

// HandleCreatePeerTemplate creates a new peer template
// POST /api/v1/vpn/peer-templates
func (g *Gateway) HandleCreatePeerTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req usecases.CreateTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Get authenticated user
	userID := ctx.Value(ctxKeyUserID)
	if userID != nil {
		req.CreatedBy = userID.(string)
	}

	// Validate required fields
	if req.TemplateName == "" {
		respondWithError(w, http.StatusBadRequest, "template_name is required", nil)
		return
	}

	if req.InterfaceID == 0 {
		respondWithError(w, http.StatusBadRequest, "interface_id is required", nil)
		return
	}

	if req.TunnelType == "" {
		respondWithError(w, http.StatusBadRequest, "tunnel_type is required", nil)
		return
	}

	// Validate tunnel type
	if req.TunnelType != "full" && req.TunnelType != "split" {
		respondWithError(w, http.StatusBadRequest, "tunnel_type must be 'full' or 'split'", nil)
		return
	}

	// For split tunneling, require at least one network
	if req.TunnelType == "split" {
		if len(req.ServerNetworks) == 0 && len(req.PeerNetworks) == 0 {
			respondWithError(w, http.StatusBadRequest, "Split tunnel requires at least one server or peer network", nil)
			return
		}
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewPeerTemplateOperationsUseCase(db)
	template, err := uc.CreateTemplate(ctx, &req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to create template", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Template created successfully",
		"data":    template,
	})
}

// HandleUpdatePeerTemplate updates an existing peer template
// PUT /api/v1/vpn/peer-templates/{id}
func (g *Gateway) HandleUpdatePeerTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	var req usecases.UpdateTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate tunnel type if provided
	if req.TunnelType != nil {
		if *req.TunnelType != "full" && *req.TunnelType != "split" {
			respondWithError(w, http.StatusBadRequest, "tunnel_type must be 'full' or 'split'", nil)
			return
		}
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewPeerTemplateOperationsUseCase(db)
	template, err := uc.UpdateTemplate(ctx, templateID, &req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to update template", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Template updated successfully",
		"data":    template,
	})
}

// HandleDeletePeerTemplate deletes a peer template
// DELETE /api/v1/vpn/peer-templates/{id}
func (g *Gateway) HandleDeletePeerTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewPeerTemplateOperationsUseCase(db)
	err = uc.DeleteTemplate(ctx, templateID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Failed to delete template", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Template deleted successfully",
	})
}

// HandleListTemplatesByInterface retrieves templates for a specific interface
// GET /api/v1/vpn/interfaces/{id}/templates
func (g *Gateway) HandleListTemplatesByInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", err)
		return
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewPeerTemplateOperationsUseCase(db)
	templates, err := uc.ListTemplatesByInterface(ctx, interfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list templates", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    templates,
		"count":   len(templates),
	})
}
