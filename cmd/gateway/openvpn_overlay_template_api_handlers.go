package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
)

// ============================================================================
// OpenVPN Overlay Exit Template API Handlers
// ============================================================================

// OpenVPNOverlayExitTemplateRequest represents a template creation/update request
type OpenVPNOverlayExitTemplateRequest struct {
	ProviderID          int      `json:"provider_id"`
	TemplateName        string   `json:"template_name"`
	Description         string   `json:"description,omitempty"`
	DefaultPort         int      `json:"default_port,omitempty"`
	DefaultProtocol     string   `json:"default_protocol,omitempty"`
	Cipher              string   `json:"cipher,omitempty"`
	Auth                string   `json:"auth,omitempty"`
	PreferredCountries  []string `json:"preferred_countries,omitempty"`
	ExcludedCountries   []string `json:"excluded_countries,omitempty"`
	PreferredRegion     string   `json:"preferred_region,omitempty"`
	DefaultWeight       int      `json:"default_weight,omitempty"`
	RoutingMode         string   `json:"routing_mode,omitempty"`
	FailoverEnabled     bool     `json:"failover_enabled"`
	FailoverThreshold   int      `json:"failover_threshold,omitempty"`
	HealthCheckInterval int      `json:"health_check_interval,omitempty"`
	NamespacePrefix     string   `json:"namespace_prefix,omitempty"`
	VethSubnetBase      string   `json:"veth_subnet_base,omitempty"`
	Autostart           bool     `json:"autostart"`
	MaxAutostarted      int      `json:"max_autostarted,omitempty"`
	AutostartRegions    []string `json:"autostart_regions,omitempty"`
	MaxConnections      int      `json:"max_connections,omitempty"`
}

// HandleListOpenVPNOverlayExitTemplates lists all templates (optionally filtered by provider)
func (g *Gateway) HandleListOpenVPNOverlayExitTemplates(w http.ResponseWriter, r *http.Request) {
	// Optional provider_id filter via query parameter
	providerIDStr := r.URL.Query().Get("provider_id")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitTemplateRepository(g.dbManager.GetDB())

	var templates []*entities.OpenVPNOverlayExitTemplate
	var err error

	if providerIDStr != "" {
		providerID, parseErr := strconv.Atoi(providerIDStr)
		if parseErr != nil {
			http.Error(w, "Invalid provider_id", http.StatusBadRequest)
			return
		}
		templates, err = repo.GetByProviderID(ctx, providerID)
	} else {
		templates, err = repo.ListAll(ctx)
	}

	if err != nil {
		log.Printf("ERROR: Failed to list OpenVPN overlay exit templates: %v", err)
		http.Error(w, "Failed to list templates", http.StatusInternalServerError)
		return
	}

	response := make([]map[string]interface{}, 0, len(templates))
	for _, t := range templates {
		response = append(response, g.formatTemplateResponse(t))
	}

	g.respondJSON(w, map[string]interface{}{
		"templates": response,
		"total":     len(templates),
	})
}

// HandleGetOpenVPNOverlayExitTemplate retrieves a single template
func (g *Gateway) HandleGetOpenVPNOverlayExitTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitTemplateRepository(g.dbManager.GetDB())
	template, err := repo.GetByID(ctx, templateID)
	if err != nil {
		if err.Error() == "template not found" {
			http.Error(w, "Template not found", http.StatusNotFound)
			return
		}
		log.Printf("ERROR: Failed to get OpenVPN overlay exit template: %v", err)
		http.Error(w, "Failed to get template", http.StatusInternalServerError)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"template": g.formatTemplateResponse(template),
	})
}

// HandleListOpenVPNOverlayExitTemplatesByProvider lists templates for a specific provider
func (g *Gateway) HandleListOpenVPNOverlayExitTemplatesByProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID, err := strconv.Atoi(vars["provider_id"])
	if err != nil {
		http.Error(w, "Invalid provider ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitTemplateRepository(g.dbManager.GetDB())
	templates, err := repo.GetByProviderID(ctx, providerID)
	if err != nil {
		log.Printf("ERROR: Failed to list OpenVPN overlay exit templates: %v", err)
		http.Error(w, "Failed to list templates", http.StatusInternalServerError)
		return
	}

	response := make([]map[string]interface{}, 0, len(templates))
	for _, t := range templates {
		response = append(response, g.formatTemplateResponse(t))
	}

	g.respondJSON(w, map[string]interface{}{
		"templates": response,
		"total":     len(templates),
	})
}

// HandleCreateOpenVPNOverlayExitTemplate creates a new template
func (g *Gateway) HandleCreateOpenVPNOverlayExitTemplate(w http.ResponseWriter, r *http.Request) {
	var req OpenVPNOverlayExitTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ProviderID <= 0 || req.TemplateName == "" {
		http.Error(w, "provider_id and template_name are required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get user info from context
	userEmail := "system"
	if email := r.Context().Value("user_email"); email != nil {
		userEmail = email.(string)
	}

	// Create template entity
	template, err := entities.NewOpenVPNOverlayExitTemplate(req.ProviderID, req.TemplateName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Validation failed: %v", err), http.StatusBadRequest)
		return
	}

	// Set optional fields
	if req.Description != "" {
		template.SetDescription(req.Description)
	}
	if req.DefaultPort > 0 || req.DefaultProtocol != "" {
		port := req.DefaultPort
		if port == 0 {
			port = 1194
		}
		protocol := req.DefaultProtocol
		if protocol == "" {
			protocol = "udp"
		}
		if err := template.SetConnectionDefaults(port, protocol); err != nil {
			http.Error(w, fmt.Sprintf("Invalid connection defaults: %v", err), http.StatusBadRequest)
			return
		}
	}

	// Set cipher/auth
	if req.Cipher != "" || req.Auth != "" {
		var cipher, auth *string
		if req.Cipher != "" {
			cipher = &req.Cipher
		}
		if req.Auth != "" {
			auth = &req.Auth
		}
		template.SetCipherAuth(cipher, auth)
	}

	// Set geo preferences
	if len(req.PreferredCountries) > 0 {
		if err := template.SetPreferredCountries(req.PreferredCountries); err != nil {
			http.Error(w, fmt.Sprintf("Invalid preferred countries: %v", err), http.StatusBadRequest)
			return
		}
	}
	if len(req.ExcludedCountries) > 0 {
		if err := template.SetExcludedCountries(req.ExcludedCountries); err != nil {
			http.Error(w, fmt.Sprintf("Invalid excluded countries: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.PreferredRegion != "" {
		if err := template.SetPreferredRegion(req.PreferredRegion); err != nil {
			http.Error(w, fmt.Sprintf("Invalid preferred region: %v", err), http.StatusBadRequest)
			return
		}
	}

	// Set routing configuration
	if req.DefaultWeight > 0 {
		if err := template.SetWeight(req.DefaultWeight); err != nil {
			http.Error(w, fmt.Sprintf("Invalid weight: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.RoutingMode != "" {
		if err := template.SetRoutingMode(req.RoutingMode); err != nil {
			http.Error(w, fmt.Sprintf("Invalid routing mode: %v", err), http.StatusBadRequest)
			return
		}
	}

	// Set failover configuration
	failoverThreshold := req.FailoverThreshold
	if failoverThreshold == 0 {
		failoverThreshold = 3
	}
	if err := template.SetFailoverConfig(req.FailoverEnabled, failoverThreshold); err != nil {
		http.Error(w, fmt.Sprintf("Invalid failover config: %v", err), http.StatusBadRequest)
		return
	}

	if req.HealthCheckInterval > 0 {
		if err := template.SetHealthCheckInterval(req.HealthCheckInterval); err != nil {
			http.Error(w, fmt.Sprintf("Invalid health check interval: %v", err), http.StatusBadRequest)
			return
		}
	}

	// Set namespace configuration
	template.SetNamespaceConfig(req.NamespacePrefix, req.VethSubnetBase)

	// Set autostart configuration
	template.SetAutostart(req.Autostart)
	if req.MaxAutostarted > 0 {
		if err := template.SetMaxAutostarted(req.MaxAutostarted); err != nil {
			http.Error(w, fmt.Sprintf("Invalid max autostarted: %v", err), http.StatusBadRequest)
			return
		}
	}
	if len(req.AutostartRegions) > 0 {
		if err := template.SetAutostartRegions(req.AutostartRegions); err != nil {
			http.Error(w, fmt.Sprintf("Invalid autostart regions: %v", err), http.StatusBadRequest)
			return
		}
	}

	// Set max connections
	if req.MaxConnections > 0 {
		if err := template.SetMaxConnections(req.MaxConnections); err != nil {
			http.Error(w, fmt.Sprintf("Invalid max connections: %v", err), http.StatusBadRequest)
			return
		}
	}

	template.CreatedBy = &userEmail

	// Create template
	repo := persistence.NewPostgresOpenVPNOverlayExitTemplateRepository(g.dbManager.GetDB())
	if err := repo.Create(ctx, template); err != nil {
		log.Printf("ERROR: Failed to create OpenVPN overlay exit template: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create template: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Created OpenVPN overlay exit template '%s' for provider %d", req.TemplateName, req.ProviderID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Template '%s' created successfully", req.TemplateName),
		"id":      template.ID,
	})
}

// HandleUpdateOpenVPNOverlayExitTemplate updates an existing template
func (g *Gateway) HandleUpdateOpenVPNOverlayExitTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	var req OpenVPNOverlayExitTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitTemplateRepository(g.dbManager.GetDB())
	template, err := repo.GetByID(ctx, templateID)
	if err != nil {
		if err.Error() == "template not found" {
			http.Error(w, "Template not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to get template", http.StatusInternalServerError)
		return
	}

	// Update fields
	if req.TemplateName != "" {
		template.TemplateName = req.TemplateName
	}
	if req.Description != "" {
		template.SetDescription(req.Description)
	}
	if req.DefaultPort > 0 || req.DefaultProtocol != "" {
		port := req.DefaultPort
		if port == 0 {
			port = template.DefaultPort
		}
		protocol := req.DefaultProtocol
		if protocol == "" {
			protocol = template.DefaultProtocol
		}
		if err := template.SetConnectionDefaults(port, protocol); err != nil {
			http.Error(w, fmt.Sprintf("Invalid connection defaults: %v", err), http.StatusBadRequest)
			return
		}
	}

	if req.Cipher != "" || req.Auth != "" {
		var cipher, auth *string
		if req.Cipher != "" {
			cipher = &req.Cipher
		}
		if req.Auth != "" {
			auth = &req.Auth
		}
		template.SetCipherAuth(cipher, auth)
	}

	if req.PreferredCountries != nil {
		if err := template.SetPreferredCountries(req.PreferredCountries); err != nil {
			http.Error(w, fmt.Sprintf("Invalid preferred countries: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.ExcludedCountries != nil {
		if err := template.SetExcludedCountries(req.ExcludedCountries); err != nil {
			http.Error(w, fmt.Sprintf("Invalid excluded countries: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.PreferredRegion != "" {
		if err := template.SetPreferredRegion(req.PreferredRegion); err != nil {
			http.Error(w, fmt.Sprintf("Invalid preferred region: %v", err), http.StatusBadRequest)
			return
		}
	}

	if req.DefaultWeight > 0 {
		if err := template.SetWeight(req.DefaultWeight); err != nil {
			http.Error(w, fmt.Sprintf("Invalid weight: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.RoutingMode != "" {
		if err := template.SetRoutingMode(req.RoutingMode); err != nil {
			http.Error(w, fmt.Sprintf("Invalid routing mode: %v", err), http.StatusBadRequest)
			return
		}
	}

	if req.FailoverThreshold > 0 {
		if err := template.SetFailoverConfig(req.FailoverEnabled, req.FailoverThreshold); err != nil {
			http.Error(w, fmt.Sprintf("Invalid failover config: %v", err), http.StatusBadRequest)
			return
		}
	} else {
		template.FailoverEnabled = req.FailoverEnabled
	}

	if req.HealthCheckInterval > 0 {
		if err := template.SetHealthCheckInterval(req.HealthCheckInterval); err != nil {
			http.Error(w, fmt.Sprintf("Invalid health check interval: %v", err), http.StatusBadRequest)
			return
		}
	}

	template.SetNamespaceConfig(req.NamespacePrefix, req.VethSubnetBase)
	template.SetAutostart(req.Autostart)

	if req.MaxAutostarted >= 0 {
		if err := template.SetMaxAutostarted(req.MaxAutostarted); err != nil {
			http.Error(w, fmt.Sprintf("Invalid max autostarted: %v", err), http.StatusBadRequest)
			return
		}
	}

	if req.AutostartRegions != nil {
		if err := template.SetAutostartRegions(req.AutostartRegions); err != nil {
			http.Error(w, fmt.Sprintf("Invalid autostart regions: %v", err), http.StatusBadRequest)
			return
		}
	}

	if req.MaxConnections > 0 {
		if err := template.SetMaxConnections(req.MaxConnections); err != nil {
			http.Error(w, fmt.Sprintf("Invalid max connections: %v", err), http.StatusBadRequest)
			return
		}
	}

	if err := repo.Update(ctx, template); err != nil {
		log.Printf("ERROR: Failed to update OpenVPN overlay exit template: %v", err)
		http.Error(w, "Failed to update template", http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Updated OpenVPN overlay exit template %d", templateID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Template updated successfully",
	})
}

// HandleDeleteOpenVPNOverlayExitTemplate deletes a template
func (g *Gateway) HandleDeleteOpenVPNOverlayExitTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitTemplateRepository(g.dbManager.GetDB())
	if err := repo.Delete(ctx, templateID); err != nil {
		log.Printf("ERROR: Failed to delete OpenVPN overlay exit template: %v", err)
		http.Error(w, fmt.Sprintf("Failed to delete template: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Deleted OpenVPN overlay exit template %d", templateID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Template deleted successfully",
	})
}

// formatTemplateResponse formats a template entity for JSON response
func (g *Gateway) formatTemplateResponse(template *entities.OpenVPNOverlayExitTemplate) map[string]interface{} {
	return map[string]interface{}{
		"id":                    template.ID,
		"provider_id":           template.ProviderID,
		"template_name":         template.TemplateName,
		"description":           template.Description,
		"default_port":          template.DefaultPort,
		"default_protocol":      template.DefaultProtocol,
		"cipher":                template.Cipher,
		"auth":                  template.Auth,
		"preferred_countries":   template.PreferredCountries,
		"excluded_countries":    template.ExcludedCountries,
		"preferred_region":      template.PreferredRegion,
		"default_weight":        template.DefaultWeight,
		"routing_mode":          template.RoutingMode,
		"routing_mode_display":  template.GetRoutingModeDescription(),
		"failover_enabled":      template.FailoverEnabled,
		"failover_threshold":    template.FailoverThreshold,
		"health_check_interval": template.HealthCheckInterval,
		"namespace_prefix":      template.NamespacePrefix,
		"veth_subnet_base":      template.VethSubnetBase,
		"autostart":             template.Autostart,
		"max_autostarted":       template.MaxAutostarted,
		"autostart_regions":     template.AutostartRegions,
		"max_connections":       template.MaxConnections,
		"created_at":            template.CreatedAt,
		"updated_at":            template.UpdatedAt,
		"created_by":            template.CreatedBy,
	}
}
