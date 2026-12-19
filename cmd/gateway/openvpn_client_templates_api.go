package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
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
		"data":    markTemplatePasswords(templates...),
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
		"data":    markTemplatePasswords(template)[0],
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

	if req.DefaultPassword != "" {
		enc, err := g.sealTemplatePassword(req.DefaultPassword)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		req.DefaultPassword = enc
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
		"data":    markTemplatePasswords(template)[0],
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

	if req.DefaultPassword != nil && *req.DefaultPassword != "" {
		enc, err := g.sealTemplatePassword(*req.DefaultPassword)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		req.DefaultPassword = &enc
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
		"data":    markTemplatePasswords(template)[0],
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
		"data":    markTemplatePasswords(templates...),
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

// markTemplatePasswords sets HasDefaultPassword; the password itself is
// never serialized (json:"-").
func markTemplatePasswords(ts ...*entities.OpenVPNClientTemplate) []*entities.OpenVPNClientTemplate {
	for _, t := range ts {
		if t != nil {
			t.HasDefaultPassword = t.DefaultPassword != ""
		}
	}
	return ts
}

// sealTemplatePassword encrypts a template's default password with the
// master key before it is stored.
func (g *Gateway) sealTemplatePassword(pw string) (string, error) {
	if g.agentKeyManager == nil {
		return "", fmt.Errorf("no key manager")
	}
	return g.agentKeyManager.EncryptKey(pw)
}

// templateCredentials returns a template's default username and decrypted
// password. Rows written before 0.9.6.28 hold the password in plaintext; the
// encryption backfill seals them, until then they are used as stored.
func (g *Gateway) templateCredentials(ctx context.Context, templateID int) (string, string, error) {
	uc := usecases.NewOpenVPNClientTemplateOperationsUseCase(g.dbManager.GetDB())
	t, err := uc.GetTemplate(ctx, templateID)
	if err != nil {
		return "", "", err
	}
	pw := t.DefaultPassword
	if pw != "" && g.agentKeyManager != nil {
		if dec, derr := g.agentKeyManager.decryptKey(pw); derr == nil {
			pw = dec
		}
	}
	return t.DefaultUsername, pw, nil
}

// fillFromTemplateCredentials fills an empty password (and an empty
// username) from a client template's defaults. A password the form sent
// always wins, a different username keeps the password empty; templateID 0
// does nothing.
func (g *Gateway) fillFromTemplateCredentials(ctx context.Context, templateID int, username, password *string) error {
	if templateID <= 0 || *password != "" {
		return nil
	}
	user, pw, err := g.templateCredentials(ctx, templateID)
	if err != nil {
		return err
	}
	// The template password belongs to the template username only.
	if pw == "" || (*username != "" && *username != user) {
		return nil
	}
	*username = user
	*password = pw
	return nil
}
