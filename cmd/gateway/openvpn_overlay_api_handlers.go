package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
)

// ============================================================================
// OpenVPN Overlay Provider API Handlers
// ============================================================================

// OpenVPNOverlayProviderRequest represents a provider creation/update request
type OpenVPNOverlayProviderRequest struct {
	AgentID       string `json:"agent_id"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	ProviderType  string `json:"provider_type"` // mullvad, nordvpn, protonvpn, expressvpn, surfshark, custom
	AuthType      string `json:"auth_type"`     // certificate, userpass, certificate_userpass
	CACertificate string `json:"ca_certificate"`
	ClientCert    string `json:"client_certificate,omitempty"`
	ClientKey     string `json:"client_key,omitempty"`
	TLSAuthKey    string `json:"tls_auth_key,omitempty"`
	TLSAuthDir    string `json:"tls_auth_direction,omitempty"`
	TLSCryptKey   string `json:"tls_crypt_key,omitempty"`
	Username      string `json:"username,omitempty"`
	Password      string `json:"password,omitempty"`
	DefaultCipher string `json:"default_cipher,omitempty"`
	DefaultAuth   string `json:"default_auth,omitempty"`
	UseDCO        bool   `json:"use_dco"`
	ExtraOptions  string `json:"extra_options,omitempty"`
	Enabled       bool   `json:"enabled"`
}

// HandleListOpenVPNOverlayProviders lists all providers (optionally filtered by agent_id query param)
func (g *Gateway) HandleListOpenVPNOverlayProviders(w http.ResponseWriter, r *http.Request) {
	// Optional agent_id filter via query parameter (consistent with existing OpenVPN APIs)
	agentID := r.URL.Query().Get("agent_id")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())

	var providers []*entities.OpenVPNOverlayProvider
	var err error

	if agentID != "" {
		// Filter by agent if provided
		providers, err = repo.GetByAgentID(ctx, agentID)
	} else {
		// Return all providers (admin view)
		providers, err = repo.ListAll(ctx)
	}
	if err != nil {
		log.Printf("ERROR: Failed to list OpenVPN overlay providers: %v", err)
		http.Error(w, "Failed to list providers", http.StatusInternalServerError)
		return
	}

	// Enrich with exit counts
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	response := make([]map[string]interface{}, 0, len(providers))
	for _, p := range providers {
		totalExits, _ := exitRepo.CountByProvider(ctx, p.ID)
		activeExits, _ := exitRepo.CountActiveByProvider(ctx, p.ID)

		response = append(response, map[string]interface{}{
			"id":            p.ID,
			"agent_id":      p.AgentID,
			"name":          p.Name,
			"description":   p.Description,
			"provider_type": p.ProviderType.String(),
			"auth_type":     p.AuthType.String(),
			"default_cipher": p.DefaultCipher,
			"default_auth":  p.DefaultAuth,
			"use_dco":       p.UseDCO,
			"enabled":       p.Enabled,
			"total_exits":   totalExits,
			"active_exits":  activeExits,
			"created_at":    p.CreatedAt,
			"updated_at":    p.UpdatedAt,
		})
	}

	g.respondJSON(w, map[string]interface{}{
		"providers": response,
		"total":     len(providers),
	})
}

// HandleGetOpenVPNOverlayProvider retrieves a single provider
func (g *Gateway) HandleGetOpenVPNOverlayProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid provider ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := repo.GetByID(ctx, providerID)
	if err != nil {
		if err.Error() == "provider not found" {
			http.Error(w, "Provider not found", http.StatusNotFound)
			return
		}
		log.Printf("ERROR: Failed to get OpenVPN overlay provider: %v", err)
		http.Error(w, "Failed to get provider", http.StatusInternalServerError)
		return
	}

	// Get exit summary
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	totalExits, _ := exitRepo.CountByProvider(ctx, providerID)
	activeExits, _ := exitRepo.CountActiveByProvider(ctx, providerID)

	g.respondJSON(w, map[string]interface{}{
		"provider": map[string]interface{}{
			"id":            provider.ID,
			"agent_id":      provider.AgentID,
			"name":          provider.Name,
			"description":   provider.Description,
			"provider_type": provider.ProviderType.String(),
			"auth_type":     provider.AuthType.String(),
			"has_ca":        provider.CACertificate != "",
			"has_client_cert": provider.ClientCertificate != nil && *provider.ClientCertificate != "",
			"has_tls_auth":  provider.TLSAuthKey != nil && *provider.TLSAuthKey != "",
			"has_tls_crypt": provider.TLSCryptKey != nil && *provider.TLSCryptKey != "",
			"has_userpass":  provider.AuthUsername != nil && *provider.AuthUsername != "",
			"default_cipher": provider.DefaultCipher,
			"default_auth":  provider.DefaultAuth,
			"use_dco":       provider.UseDCO,
			"extra_options": provider.ExtraOptions,
			"enabled":       provider.Enabled,
			"total_exits":   totalExits,
			"active_exits":  activeExits,
			"created_at":    provider.CreatedAt,
			"updated_at":    provider.UpdatedAt,
			"created_by":    provider.CreatedBy,
		},
	})
}

// HandleCreateOpenVPNOverlayProvider creates a new provider
func (g *Gateway) HandleCreateOpenVPNOverlayProvider(w http.ResponseWriter, r *http.Request) {
	var req OpenVPNOverlayProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.AgentID == "" || req.Name == "" {
		http.Error(w, "agent_id and name are required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get user info from context
	userEmail := "system"
	if email := r.Context().Value("user_email"); email != nil {
		userEmail = email.(string)
	}

	// Create provider entity
	provider, err := entities.NewOpenVPNOverlayProvider(
		req.AgentID,
		req.Name,
		value_objects.OpenVPNProviderTypeFromString(req.ProviderType),
		value_objects.OpenVPNAuthTypeFromString(req.AuthType),
		userEmail,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Validation failed: %v", err), http.StatusBadRequest)
		return
	}

	// Set optional fields
	if req.Description != "" {
		provider.SetDescription(req.Description)
	}
	if req.CACertificate != "" {
		provider.CACertificate = req.CACertificate
	}
	if req.ClientCert != "" {
		provider.ClientCertificate = &req.ClientCert
	}
	if req.ClientKey != "" {
		// In production, encrypt this before storing
		provider.ClientKeyEncrypted = &req.ClientKey
	}
	if req.TLSAuthKey != "" {
		provider.TLSAuthKey = &req.TLSAuthKey
	}
	if req.TLSAuthDir != "" {
		// Parse TLS auth direction as int (0 or 1)
		if dir, err := strconv.Atoi(req.TLSAuthDir); err == nil {
			provider.TLSAuthDirection = &dir
		}
	}
	if req.TLSCryptKey != "" {
		provider.TLSCryptKey = &req.TLSCryptKey
	}
	if req.Username != "" {
		provider.AuthUsername = &req.Username
	}
	if req.Password != "" {
		// In production, encrypt this before storing
		provider.AuthPasswordEncrypted = &req.Password
	}
	if req.DefaultCipher != "" {
		provider.DefaultCipher = req.DefaultCipher
	}
	if req.DefaultAuth != "" {
		provider.DefaultAuth = req.DefaultAuth
	}
	provider.UseDCO = req.UseDCO
	if req.ExtraOptions != "" {
		provider.ExtraOptions = &req.ExtraOptions
	}
	provider.Enabled = req.Enabled

	// Create provider
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)

	if err := manager.CreateProvider(ctx, provider); err != nil {
		log.Printf("ERROR: Failed to create OpenVPN overlay provider: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create provider: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Created OpenVPN overlay provider '%s' for agent %s", req.Name, req.AgentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Provider '%s' created successfully", req.Name),
		"id":      provider.ID,
	})
}

// HandleUpdateOpenVPNOverlayProvider updates an existing provider
func (g *Gateway) HandleUpdateOpenVPNOverlayProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid provider ID", http.StatusBadRequest)
		return
	}

	var req OpenVPNOverlayProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := repo.GetByID(ctx, providerID)
	if err != nil {
		if err.Error() == "provider not found" {
			http.Error(w, "Provider not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to get provider", http.StatusInternalServerError)
		return
	}

	// Update fields
	if req.Name != "" {
		provider.Name = req.Name
	}
	if req.Description != "" {
		provider.SetDescription(req.Description)
	}
	if req.ProviderType != "" {
		provider.ProviderType = value_objects.OpenVPNProviderTypeFromString(req.ProviderType)
	}
	if req.AuthType != "" {
		provider.AuthType = value_objects.OpenVPNAuthTypeFromString(req.AuthType)
	}
	if req.CACertificate != "" {
		provider.CACertificate = req.CACertificate
	}
	if req.ClientCert != "" {
		provider.ClientCertificate = &req.ClientCert
	}
	if req.ClientKey != "" {
		provider.ClientKeyEncrypted = &req.ClientKey
	}
	if req.TLSAuthKey != "" {
		provider.TLSAuthKey = &req.TLSAuthKey
	}
	if req.TLSAuthDir != "" {
		// Parse TLS auth direction as int (0 or 1)
		if dir, err := strconv.Atoi(req.TLSAuthDir); err == nil {
			provider.TLSAuthDirection = &dir
		}
	}
	if req.TLSCryptKey != "" {
		provider.TLSCryptKey = &req.TLSCryptKey
	}
	if req.Username != "" {
		provider.AuthUsername = &req.Username
	}
	if req.Password != "" {
		provider.AuthPasswordEncrypted = &req.Password
	}
	if req.DefaultCipher != "" {
		provider.DefaultCipher = req.DefaultCipher
	}
	if req.DefaultAuth != "" {
		provider.DefaultAuth = req.DefaultAuth
	}
	provider.UseDCO = req.UseDCO
	if req.ExtraOptions != "" {
		provider.ExtraOptions = &req.ExtraOptions
	}
	provider.Enabled = req.Enabled

	if err := repo.Update(ctx, provider); err != nil {
		log.Printf("ERROR: Failed to update OpenVPN overlay provider: %v", err)
		http.Error(w, "Failed to update provider", http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Updated OpenVPN overlay provider %d", providerID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Provider updated successfully",
	})
}

// HandleDeleteOpenVPNOverlayProvider deletes a provider
func (g *Gateway) HandleDeleteOpenVPNOverlayProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid provider ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)

	if err := manager.DeleteProvider(ctx, providerID); err != nil {
		log.Printf("ERROR: Failed to delete OpenVPN overlay provider: %v", err)
		http.Error(w, fmt.Sprintf("Failed to delete provider: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Deleted OpenVPN overlay provider %d", providerID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Provider deleted successfully",
	})
}

// HandleToggleOpenVPNOverlayProvider toggles provider enabled status
func (g *Gateway) HandleToggleOpenVPNOverlayProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid provider ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	if err := repo.SetEnabled(ctx, providerID, req.Enabled); err != nil {
		log.Printf("ERROR: Failed to toggle OpenVPN overlay provider: %v", err)
		http.Error(w, "Failed to toggle provider", http.StatusInternalServerError)
		return
	}

	status := "disabled"
	if req.Enabled {
		status = "enabled"
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Provider %s", status),
	})
}

// ============================================================================
// OpenVPN Overlay Exit API Handlers
// ============================================================================

// OpenVPNOverlayExitRequest represents an exit creation/update request
type OpenVPNOverlayExitRequest struct {
	ProviderID     int     `json:"provider_id"`
	ExitName       string  `json:"exit_name"`
	Description    string  `json:"description,omitempty"`
	ServerHostname string  `json:"server_hostname"`
	RemoteHost     string  `json:"remote_host,omitempty"` // Alternative field name from frontend
	ServerIP       string  `json:"server_ip,omitempty"`
	Port           int     `json:"port"`
	RemotePort     int     `json:"remote_port,omitempty"` // Alternative field name from frontend
	Protocol       string  `json:"protocol"`              // udp, tcp
	Cipher         string  `json:"cipher,omitempty"`
	Auth           string  `json:"auth,omitempty"`
	CountryCode    string  `json:"country_code,omitempty"`
	CountryName    string  `json:"country_name,omitempty"`
	City           string  `json:"city,omitempty"`
	Region         string  `json:"region,omitempty"`
	Latitude       float64 `json:"latitude,omitempty"`
	Longitude      float64 `json:"longitude,omitempty"`
	Weight         int     `json:"weight"`
	Autostart      bool    `json:"autostart"`
	ExtraConfig    string  `json:"extra_config,omitempty"`
	// Per-exit authentication (overrides provider auth if set)
	AuthUsername string `json:"auth_username,omitempty"`
	AuthPassword string `json:"auth_password,omitempty"`
}

// HandleListOpenVPNOverlayExits lists all exits for a provider
func (g *Gateway) HandleListOpenVPNOverlayExits(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID, err := strconv.Atoi(vars["provider_id"])
	if err != nil {
		http.Error(w, "Invalid provider ID", http.StatusBadRequest)
		return
	}

	// Optional filters
	countryCode := r.URL.Query().Get("country")
	activeOnly := r.URL.Query().Get("active") == "true"
	healthyOnly := r.URL.Query().Get("healthy") == "true"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	var exits []*entities.OpenVPNOverlayExit

	if healthyOnly {
		exits, err = repo.GetHealthy(ctx, providerID)
	} else if activeOnly {
		exits, err = repo.GetActive(ctx, providerID)
	} else if countryCode != "" {
		exits, err = repo.GetByCountry(ctx, providerID, countryCode)
	} else {
		exits, err = repo.GetByProviderID(ctx, providerID)
	}

	if err != nil {
		log.Printf("ERROR: Failed to list OpenVPN overlay exits: %v", err)
		http.Error(w, "Failed to list exits", http.StatusInternalServerError)
		return
	}

	response := make([]map[string]interface{}, 0, len(exits))
	for _, e := range exits {
		response = append(response, g.formatExitResponse(e))
	}

	g.respondJSON(w, map[string]interface{}{
		"exits": response,
		"total": len(exits),
	})
}

// HandleGetOpenVPNOverlayExit retrieves a single exit
func (g *Gateway) HandleGetOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid exit ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := repo.GetByID(ctx, exitID)
	if err != nil {
		if err.Error() == "exit not found" {
			http.Error(w, "Exit not found", http.StatusNotFound)
			return
		}
		log.Printf("ERROR: Failed to get OpenVPN overlay exit: %v", err)
		http.Error(w, "Failed to get exit", http.StatusInternalServerError)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"exit": g.formatExitResponse(exit),
	})
}

// HandleCreateOpenVPNOverlayExit creates a new exit
func (g *Gateway) HandleCreateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	var req OpenVPNOverlayExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Support both field name conventions (server_hostname OR remote_host)
	serverHostname := req.ServerHostname
	if serverHostname == "" {
		serverHostname = req.RemoteHost
	}

	if req.ProviderID <= 0 || req.ExitName == "" || serverHostname == "" {
		http.Error(w, "provider_id, exit_name, and server_hostname (or remote_host) are required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Set default port and protocol (support both port and remote_port)
	port := req.Port
	if port == 0 {
		port = req.RemotePort
	}
	if port == 0 {
		port = 1194
	}
	protocol := req.Protocol
	if protocol == "" {
		protocol = "udp"
	}

	// Create exit entity
	exit, err := entities.NewOpenVPNOverlayExit(req.ProviderID, req.ExitName, serverHostname, port, protocol)
	if err != nil {
		http.Error(w, fmt.Sprintf("Validation failed: %v", err), http.StatusBadRequest)
		return
	}

	// Set optional fields
	if req.Description != "" {
		exit.SetDescription(req.Description)
	}
	if req.ServerIP != "" {
		if err := exit.SetServerIP(req.ServerIP); err != nil {
			http.Error(w, fmt.Sprintf("Invalid server_ip: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.Cipher != "" || req.Auth != "" {
		cipher := &req.Cipher
		auth := &req.Auth
		if req.Cipher == "" {
			cipher = nil
		}
		if req.Auth == "" {
			auth = nil
		}
		exit.SetOverrides(cipher, auth)
	}
	if req.CountryCode != "" {
		if err := exit.SetGeoLocation(req.CountryCode, req.CountryName, req.City, req.Region, req.Latitude, req.Longitude); err != nil {
			http.Error(w, fmt.Sprintf("Invalid geo location: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.Weight > 0 {
		if err := exit.SetWeight(req.Weight); err != nil {
			http.Error(w, fmt.Sprintf("Invalid weight: %v", err), http.StatusBadRequest)
			return
		}
	}
	exit.Autostart = req.Autostart

	// Handle per-exit authentication credentials
	if req.AuthUsername != "" {
		exit.AuthUsername = &req.AuthUsername
	}
	if req.AuthPassword != "" {
		// Encrypt the password before storing using AgentKeyManager
		encryptedPassword, err := g.agentKeyManager.EncryptKey(req.AuthPassword)
		if err != nil {
			log.Printf("ERROR: Failed to encrypt exit auth password: %v", err)
			http.Error(w, "Failed to encrypt credentials", http.StatusInternalServerError)
			return
		}
		exit.AuthPasswordEncrypted = &encryptedPassword
	}

	// Handle extra config
	if req.ExtraConfig != "" {
		exit.ExtraConfig = &req.ExtraConfig
	}

	// Create exit
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)

	if err := manager.CreateExit(ctx, exit); err != nil {
		log.Printf("ERROR: Failed to create OpenVPN overlay exit: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create exit: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Created OpenVPN overlay exit '%s' for provider %d", req.ExitName, req.ProviderID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Exit '%s' created successfully", req.ExitName),
		"id":      exit.ID,
	})
}

// HandleUpdateOpenVPNOverlayExit updates an existing exit
func (g *Gateway) HandleUpdateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid exit ID", http.StatusBadRequest)
		return
	}

	var req OpenVPNOverlayExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := repo.GetByID(ctx, exitID)
	if err != nil {
		if err.Error() == "exit not found" {
			http.Error(w, "Exit not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to get exit", http.StatusInternalServerError)
		return
	}

	// Update fields
	if req.ExitName != "" {
		exit.ExitName = req.ExitName
	}
	if req.Description != "" {
		exit.SetDescription(req.Description)
	}
	if req.ServerHostname != "" {
		exit.ServerHostname = req.ServerHostname
	}
	if req.ServerIP != "" {
		if err := exit.SetServerIP(req.ServerIP); err != nil {
			http.Error(w, fmt.Sprintf("Invalid server_ip: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.Port > 0 {
		exit.Port = req.Port
	}
	if req.Protocol != "" {
		exit.Protocol = req.Protocol
	}
	if req.CountryCode != "" {
		if err := exit.SetGeoLocation(req.CountryCode, req.CountryName, req.City, req.Region, req.Latitude, req.Longitude); err != nil {
			http.Error(w, fmt.Sprintf("Invalid geo location: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.Weight > 0 {
		if err := exit.SetWeight(req.Weight); err != nil {
			http.Error(w, fmt.Sprintf("Invalid weight: %v", err), http.StatusBadRequest)
			return
		}
	}
	exit.Autostart = req.Autostart

	if err := repo.Update(ctx, exit); err != nil {
		log.Printf("ERROR: Failed to update OpenVPN overlay exit: %v", err)
		http.Error(w, "Failed to update exit", http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Updated OpenVPN overlay exit %d", exitID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Exit updated successfully",
	})
}

// HandleDeleteOpenVPNOverlayExit deletes an exit
func (g *Gateway) HandleDeleteOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid exit ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)

	if err := manager.DeleteExit(ctx, exitID); err != nil {
		log.Printf("ERROR: Failed to delete OpenVPN overlay exit: %v", err)
		http.Error(w, fmt.Sprintf("Failed to delete exit: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("INFO: Deleted OpenVPN overlay exit %d", exitID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Exit deleted successfully",
	})
}

// HandleActivateOpenVPNOverlayExit activates an exit via agent
func (g *Gateway) HandleActivateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid exit ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		http.Error(w, "Exit not found", http.StatusNotFound)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		http.Error(w, "Provider not found", http.StatusNotFound)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	// Prepare auth content: prioritize per-exit credentials, fall back to provider credentials
	var authContent string
	authUsername := ""
	authPassword := ""

	// Check for per-exit auth credentials first
	if exit.AuthUsername != nil && *exit.AuthUsername != "" &&
		exit.AuthPasswordEncrypted != nil && *exit.AuthPasswordEncrypted != "" {
		authUsername = *exit.AuthUsername
		decryptedPwd, err := g.agentKeyManager.decryptKey(*exit.AuthPasswordEncrypted)
		if err != nil {
			log.Printf("WARN: Failed to decrypt exit auth password: %v", err)
		} else {
			authPassword = decryptedPwd
		}
	} else if provider.AuthUsername != nil && *provider.AuthUsername != "" &&
		provider.AuthPasswordEncrypted != nil && *provider.AuthPasswordEncrypted != "" {
		// Fall back to provider-level credentials
		authUsername = *provider.AuthUsername
		decryptedPwd, err := g.agentKeyManager.decryptKey(*provider.AuthPasswordEncrypted)
		if err != nil {
			log.Printf("WARN: Failed to decrypt provider auth password: %v", err)
		} else {
			authPassword = decryptedPwd
		}
	}

	// Format auth content as "username\npassword\n" for OpenVPN auth-user-pass file
	if authUsername != "" && authPassword != "" {
		authContent = authUsername + "\n" + authPassword + "\n"
	}

	// Build command arguments
	cmdArgs := map[string]interface{}{
		"exit_id":   exit.ID,
		"exit_name": exit.ExitName,
		"autostart": exit.Autostart,
	}

	// Add auth_content if credentials are available
	if authContent != "" {
		cmdArgs["auth_content"] = authContent
	}

	// Send activation command to agent
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command":   "ovpn_overlay_activate",
			"arguments": cmdArgs,
		},
		RequestID: fmt.Sprintf("activate-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to communicate with agent: %v", err), http.StatusInternalServerError)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		http.Error(w, fmt.Sprintf("Activation failed: %s", errorMsg), http.StatusInternalServerError)
		return
	}

	// Update exit status in database
	if err := exitRepo.SetActive(ctx, exitID, true); err != nil {
		log.Printf("WARN: Failed to update exit active status: %v", err)
	}

	log.Printf("INFO: Activated OpenVPN overlay exit %d (%s)", exitID, exit.ExitName)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Exit '%s' activated successfully", exit.ExitName),
	})
}

// HandleDeactivateOpenVPNOverlayExit deactivates an exit via agent
func (g *Gateway) HandleDeactivateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid exit ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		http.Error(w, "Exit not found", http.StatusNotFound)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		http.Error(w, "Provider not found", http.StatusNotFound)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	// Send deactivation command to agent
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "ovpn_overlay_deactivate",
			"arguments": map[string]interface{}{
				"exit_id":   exit.ID,
				"exit_name": exit.ExitName,
			},
		},
		RequestID: fmt.Sprintf("deactivate-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to communicate with agent: %v", err), http.StatusInternalServerError)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		http.Error(w, fmt.Sprintf("Deactivation failed: %s", errorMsg), http.StatusInternalServerError)
		return
	}

	// Update exit status in database
	if err := exitRepo.SetActive(ctx, exitID, false); err != nil {
		log.Printf("WARN: Failed to update exit active status: %v", err)
	}

	log.Printf("INFO: Deactivated OpenVPN overlay exit %d (%s)", exitID, exit.ExitName)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Exit '%s' deactivated successfully", exit.ExitName),
	})
}

// HandleGetOpenVPNOverlayExitStatus gets real-time status of an exit
func (g *Gateway) HandleGetOpenVPNOverlayExitStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid exit ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		http.Error(w, "Exit not found", http.StatusNotFound)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		http.Error(w, "Provider not found", http.StatusNotFound)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		// Return database status if agent not connected
		g.respondJSON(w, map[string]interface{}{
			"exit_id":       exit.ID,
			"exit_name":     exit.ExitName,
			"is_active":     exit.IsActive,
			"health_status": exit.HealthStatus.String(),
			"latency_ms":    exit.LatencyMs,
			"agent_connected": false,
		})
		return
	}

	// Query agent for real-time status
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "ovpn_overlay_status",
			"arguments": map[string]interface{}{
				"exit_name": exit.ExitName,
			},
		},
		RequestID: fmt.Sprintf("status-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 10*time.Second)
	if err != nil {
		// Return database status on agent error
		g.respondJSON(w, map[string]interface{}{
			"exit_id":       exit.ID,
			"exit_name":     exit.ExitName,
			"is_active":     exit.IsActive,
			"health_status": exit.HealthStatus.String(),
			"latency_ms":    exit.LatencyMs,
			"agent_connected": true,
			"agent_error":   err.Error(),
		})
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"exit_id":         exit.ID,
		"exit_name":       exit.ExitName,
		"agent_connected": true,
		"status":          response.Data,
	})
}

// ============================================================================
// Helper Functions
// ============================================================================

// formatExitResponse formats an exit entity for JSON response
func (g *Gateway) formatExitResponse(exit *entities.OpenVPNOverlayExit) map[string]interface{} {
	return map[string]interface{}{
		"id":                   exit.ID,
		"provider_id":          exit.ProviderID,
		"exit_name":            exit.ExitName,
		"description":          exit.Description,
		"server_hostname":      exit.ServerHostname,
		"server_ip":            exit.ServerIP,
		"port":                 exit.Port,
		"protocol":             exit.Protocol,
		"cipher":               exit.Cipher,
		"auth":                 exit.Auth,
		"auth_username":        exit.AuthUsername,
		"has_auth_password":    exit.AuthPasswordEncrypted != nil && *exit.AuthPasswordEncrypted != "",
		"extra_config":         exit.ExtraConfig,
		"country_code":         exit.CountryCode,
		"country_name":         exit.CountryName,
		"city":                 exit.City,
		"region":               exit.Region,
		"latitude":             exit.Latitude,
		"longitude":            exit.Longitude,
		"network_namespace":    exit.NetworkNamespace,
		"veth_host":            exit.VethHost,
		"veth_namespace":       exit.VethNamespace,
		"veth_subnet":          exit.VethSubnet,
		"tunnel_ip":            exit.TunnelIP,
		"is_active":            exit.IsActive,
		"health_status":        exit.HealthStatus.String(),
		"latency_ms":           exit.LatencyMs,
		"last_health_check":    exit.LastHealthCheck,
		"consecutive_failures": exit.ConsecutiveFailures,
		"bytes_received":       exit.BytesReceived,
		"bytes_sent":           exit.BytesSent,
		"max_connections":      exit.MaxConnections,
		"current_connections":  exit.CurrentConnections,
		"weight":               exit.Weight,
		"autostart":            exit.Autostart,
		"config_hash":          exit.ConfigHash,
		"created_at":           exit.CreatedAt,
		"updated_at":           exit.UpdatedAt,
	}
}

// Suppress unused import warning for sql
var _ = sql.ErrNoRows
