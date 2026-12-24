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
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// TEMPLATE API HANDLERS
// ============================================================================

// HandleListDomainServiceTemplates lists all service templates
func (g *Gateway) HandleListDomainServiceTemplates(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	templates, err := repo.ListTemplates(ctx)
	if err != nil {
		logger.Error("Failed to list templates: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list templates", nil)
		return
	}

	if templates == nil {
		templates = []repository.DomainServiceTemplate{}
	}

	g.respondJSON(w, map[string]interface{}{
		"templates": templates,
		"total":     len(templates),
	})
}

// HandleGetDomainServiceTemplate returns a single template with domains
func (g *Gateway) HandleGetDomainServiceTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	tmpl, err := repo.GetTemplate(ctx, templateID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		logger.Error("Failed to get template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get template", nil)
		return
	}

	g.respondJSON(w, tmpl)
}

// HandleCreateDomainServiceTemplate creates a custom template
func (g *Gateway) HandleCreateDomainServiceTemplate(w http.ResponseWriter, r *http.Request) {
	var req DomainServiceTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "name is required", nil)
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = req.Name
	}
	if req.Icon == "" {
		req.Icon = "globe"
	}
	if req.Category == "" {
		req.Category = "custom"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	tmpl := &repository.DomainServiceTemplate{
		Name:        strings.ToLower(strings.ReplaceAll(req.Name, " ", "_")),
		DisplayName: req.DisplayName,
		Description: req.Description,
		Icon:        req.Icon,
		Category:    req.Category,
	}

	if err := repo.CreateTemplate(ctx, tmpl); err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			respondWithError(w, http.StatusConflict, fmt.Sprintf("Template '%s' already exists", req.Name), nil)
			return
		}
		logger.Error("Failed to create template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create template", nil)
		return
	}

	logger.Info("Created domain service template '%s'", tmpl.DisplayName)

	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"template": tmpl,
	})
}

// HandleUpdateDomainServiceTemplate updates a template
func (g *Gateway) HandleUpdateDomainServiceTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	var req DomainServiceTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	existing, err := repo.GetTemplate(ctx, templateID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get template", nil)
		return
	}

	displayName := req.DisplayName
	if displayName == "" {
		displayName = existing.DisplayName
	}
	description := req.Description
	icon := req.Icon
	if icon == "" {
		icon = existing.Icon
	}
	category := req.Category
	if category == "" {
		category = existing.Category
	}

	if err := repo.UpdateTemplate(ctx, templateID, displayName, description, icon, category); err != nil {
		logger.Error("Failed to update template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update template", nil)
		return
	}

	logger.Info("Updated domain service template %d", templateID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Template updated successfully",
	})
}

// HandleDeleteDomainServiceTemplate deletes a non-builtin template
func (g *Gateway) HandleDeleteDomainServiceTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	if err := repo.DeleteTemplate(ctx, templateID); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		if strings.Contains(err.Error(), "cannot delete built-in") {
			respondWithError(w, http.StatusForbidden, err.Error(), err)
			return
		}
		logger.Error("Failed to delete template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete template", nil)
		return
	}

	logger.Info("Deleted domain service template %d", templateID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Template deleted successfully",
	})
}

// HandleAddDomainServiceTemplateDomain adds a domain to a template
func (g *Gateway) HandleAddDomainServiceTemplateDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	var req DomainServiceTemplateDomainRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	pattern, entryType, err := services.NormalizeRulePattern(req.DomainPattern)
	if err != nil {
		respondDomainRoutingError(w, err, "Failed to validate domain")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	// Verify template exists
	if _, err := repo.GetTemplate(ctx, templateID); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to verify template", nil)
		return
	}

	domain, err := repo.AddTemplateDomain(ctx, templateID, pattern, entryType)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			respondWithError(w, http.StatusConflict, "Domain already exists in template", nil)
			return
		}
		logger.Error("Failed to add template domain: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to add domain", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"domain":  domain,
	})
}

// HandleRemoveDomainServiceTemplateDomain removes a domain from a template
func (g *Gateway) HandleRemoveDomainServiceTemplateDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domainID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid domain ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	if err := repo.RemoveTemplateDomain(ctx, domainID); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Domain not found", nil)
			return
		}
		logger.Error("Failed to remove template domain: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to remove domain", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Domain removed successfully",
	})
}
