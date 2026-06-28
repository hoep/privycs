package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
)

// HandleListOpenVPNClientTemplates retrieves all OpenVPN client templates
// GET /api/v1/openvpn/client-templates
func (g *Gateway) HandleListOpenVPNClientTemplates(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	db := g.dbManager.GetDB()
	uc := usecases.NewOpenVPNClientTemplateOperationsUseCase(db)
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

// HandleGetOpenVPNClientTemplate retrieves a specific OpenVPN client template
// GET /api/v1/openvpn/client-templates/{id}
func (g *Gateway) HandleGetOpenVPNClientTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewOpenVPNClientTemplateOperationsUseCase(db)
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

// HandleCreateOpenVPNClientTemplate creates a new OpenVPN client template
// POST /api/v1/openvpn/client-templates
func (g *Gateway) HandleCreateOpenVPNClientTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req usecases.CreateOpenVPNClientTemplateRequest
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

	// For split tunneling, require at least one route
	if req.TunnelType == "split" {
		if len(req.PushRoutes) == 0 && len(req.IRoute) == 0 {
			respondWithError(w, http.StatusBadRequest, "Split tunnel requires at least one push_route or iroute", nil)
			return
		}
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewOpenVPNClientTemplateOperationsUseCase(db)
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

// HandleUpdateOpenVPNClientTemplate updates an existing OpenVPN client template
// PUT /api/v1/openvpn/client-templates/{id}
func (g *Gateway) HandleUpdateOpenVPNClientTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	var req usecases.UpdateOpenVPNClientTemplateRequest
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
	uc := usecases.NewOpenVPNClientTemplateOperationsUseCase(db)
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

// HandleDeleteOpenVPNClientTemplate deletes an OpenVPN client template
// DELETE /api/v1/openvpn/client-templates/{id}
func (g *Gateway) HandleDeleteOpenVPNClientTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewOpenVPNClientTemplateOperationsUseCase(db)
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

// HandleListOpenVPNClientTemplatesByInterface retrieves templates for a specific OpenVPN interface
// GET /api/v1/openvpn/interfaces/{id}/templates
func (g *Gateway) HandleListOpenVPNClientTemplatesByInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", err)
		return
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewOpenVPNClientTemplateOperationsUseCase(db)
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

// HandleGenerateCCDFromTemplate generates CCD configuration from a template
// GET /api/v1/openvpn/client-templates/{id}/ccd
func (g *Gateway) HandleGenerateCCDFromTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	db := g.dbManager.GetDB()
	uc := usecases.NewOpenVPNClientTemplateOperationsUseCase(db)
	ccdConfig, err := uc.GenerateCCDConfigFromTemplate(ctx, templateID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Template not found", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"ccd_config": ccdConfig,
	})
}
