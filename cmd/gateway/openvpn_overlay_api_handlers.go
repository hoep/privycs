package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
)

// Placeholder pattern for exit name validation (same as WireGuard peer validation)
var exitNamePlaceholderPattern = regexp.MustCompile(`(?i)(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|<.*>|\[.*\])`)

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
		respondWithError(w, http.StatusInternalServerError, "Failed to list providers", nil)
		return
	}

	// Enrich with exit counts
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	response := make([]map[string]interface{}, 0, len(providers))
	for _, p := range providers {
		totalExits, _ := exitRepo.CountByProvider(ctx, p.ID)
		activeExits, _ := exitRepo.CountActiveByProvider(ctx, p.ID)

		response = append(response, map[string]interface{}{
			"id":             p.ID,
			"agent_id":       p.AgentID,
			"name":           p.Name,
			"description":    p.Description,
			"provider_type":  p.ProviderType.String(),
			"auth_type":      p.AuthType.String(),
			"default_cipher": p.DefaultCipher,
			"default_auth":   p.DefaultAuth,
			"use_dco":        p.UseDCO,
			"enabled":        p.Enabled,
			"total_exits":    totalExits,
			"active_exits":   activeExits,
			"created_at":     p.CreatedAt,
			"updated_at":     p.UpdatedAt,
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
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := repo.GetByID(ctx, providerID)
	if err != nil {
		if err.Error() == "provider not found" {
			respondWithError(w, http.StatusNotFound, "Provider not found", nil)
			return
		}
		log.Printf("ERROR: Failed to get OpenVPN overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get provider", nil)
		return
	}

	// Get exit summary
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	totalExits, _ := exitRepo.CountByProvider(ctx, providerID)
	activeExits, _ := exitRepo.CountActiveByProvider(ctx, providerID)

	g.respondJSON(w, map[string]interface{}{
		"provider": map[string]interface{}{
			"id":              provider.ID,
			"agent_id":        provider.AgentID,
			"name":            provider.Name,
			"description":     provider.Description,
			"provider_type":   provider.ProviderType.String(),
			"auth_type":       provider.AuthType.String(),
			"has_ca":          provider.CACertificate != "",
			"has_client_cert": provider.ClientCertificate != nil && *provider.ClientCertificate != "",
			"has_tls_auth":    provider.TLSAuthKey != nil && *provider.TLSAuthKey != "",
			"has_tls_crypt":   provider.TLSCryptKey != nil && *provider.TLSCryptKey != "",
			"has_userpass":    provider.AuthUsername != nil && *provider.AuthUsername != "",
			"default_cipher":  provider.DefaultCipher,
			"default_auth":    provider.DefaultAuth,
			"use_dco":         provider.UseDCO,
			"extra_options":   provider.ExtraOptions,
			"enabled":         provider.Enabled,
			"total_exits":     totalExits,
			"active_exits":    activeExits,
			"created_at":      provider.CreatedAt,
			"updated_at":      provider.UpdatedAt,
			"created_by":      provider.CreatedBy,
		},
	})
}

// HandleCreateOpenVPNOverlayProvider creates a new provider
func (g *Gateway) HandleCreateOpenVPNOverlayProvider(w http.ResponseWriter, r *http.Request) {
	var req OpenVPNOverlayProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.AgentID == "" || req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and name are required", nil)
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
		respondWithError(w, http.StatusBadRequest, "Validation failed", err)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to create provider", err)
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
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	var req OpenVPNOverlayProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := repo.GetByID(ctx, providerID)
	if err != nil {
		if err.Error() == "provider not found" {
			respondWithError(w, http.StatusNotFound, "Provider not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get provider", nil)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to update provider", nil)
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
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)

	if err := manager.DeleteProvider(ctx, providerID); err != nil {
		log.Printf("ERROR: Failed to delete OpenVPN overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete provider", err)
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
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
		return
	}

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	if err := repo.SetEnabled(ctx, providerID, req.Enabled); err != nil {
		log.Printf("ERROR: Failed to toggle OpenVPN overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to toggle provider", nil)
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
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", nil)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to list exits", nil)
		return
	}

	// Look up provider name and associated interface name
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, providerErr := providerRepo.GetByID(ctx, providerID)
	var providerName, interfaceName string
	if providerErr == nil && provider != nil {
		providerName = provider.Name
		// Try to find the associated interface (interface name is typically provider name without " Provider" suffix)
		interfaceName = g.lookupProviderInterfaceName(ctx, provider.Name)
	}

	response := make([]map[string]interface{}, 0, len(exits))
	for _, e := range exits {
		exitResp := g.formatExitResponse(e)
		// Add provider_name and interface_name to each exit
		exitResp["provider_name"] = providerName
		exitResp["interface_name"] = interfaceName
		response = append(response, exitResp)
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
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := repo.GetByID(ctx, exitID)
	if err != nil {
		if err.Error() == "exit not found" {
			respondWithError(w, http.StatusNotFound, "Exit not found", nil)
			return
		}
		log.Printf("ERROR: Failed to get OpenVPN overlay exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get exit", nil)
		return
	}

	// Look up provider name and associated interface name
	exitResp := g.formatExitResponse(exit)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, providerErr := providerRepo.GetByID(ctx, exit.ProviderID)
	if providerErr == nil && provider != nil {
		exitResp["provider_name"] = provider.Name
		exitResp["interface_name"] = g.lookupProviderInterfaceName(ctx, provider.Name)
	}

	g.respondJSON(w, map[string]interface{}{
		"exit": exitResp,
	})
}

// HandleCreateOpenVPNOverlayExit creates a new exit
func (g *Gateway) HandleCreateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	var req OpenVPNOverlayExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Support both field name conventions (server_hostname OR remote_host)
	serverHostname := req.ServerHostname
	if serverHostname == "" {
		serverHostname = req.RemoteHost
	}

	if req.ProviderID <= 0 || req.ExitName == "" || serverHostname == "" {
		respondWithError(w, http.StatusBadRequest, "provider_id, exit_name, and server_hostname (or remote_host) are required", nil)
		return
	}

	// Validate exit name for namespace-safe characters (same as WireGuard peer validation)
	// Exit names are used in namespace naming: ns-ovpn-{exit_name}
	if strings.ContainsAny(req.ExitName, "<>\"'\\;&|`$(){}[] ") {
		respondWithError(w, http.StatusBadRequest, "exit_name contains invalid characters (spaces and special characters not allowed)", nil)
		return
	}

	// Validate against placeholder patterns
	if exitNamePlaceholderPattern.MatchString(req.ExitName) {
		respondWithError(w, http.StatusBadRequest, "exit_name appears to be a placeholder - please provide a meaningful name", nil)
		return
	}

	// Validate naming convention compliance (alphanumeric, dash, underscore only)
	if !regexp.MustCompile(`^[a-zA-Z0-9_-]+$`).MatchString(req.ExitName) {
		respondWithError(w, http.StatusBadRequest, "exit_name must contain only letters, numbers, dashes, and underscores", nil)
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
		respondWithError(w, http.StatusBadRequest, "Validation failed", err)
		return
	}

	// Set optional fields
	if req.Description != "" {
		exit.SetDescription(req.Description)
	}
	if req.ServerIP != "" {
		if err := exit.SetServerIP(req.ServerIP); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid server_ip", err)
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
			respondWithError(w, http.StatusBadRequest, "Invalid geo location", err)
			return
		}
	}
	if req.Weight > 0 {
		if err := exit.SetWeight(req.Weight); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid weight", err)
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
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		exit.AuthPasswordEncrypted = &encryptedPassword
	}

	// Handle extra config
	if req.ExtraConfig != "" {
		exit.ExtraConfig = &req.ExtraConfig
	}

	// Auto-resolve interface_id from provider's agent -> overlay_providers interface
	var interfaceID *int
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT oi.id FROM openvpn_interfaces oi
		JOIN openvpn_overlay_providers p ON p.agent_id = oi.agent_id
		WHERE p.id = $1 AND oi.interface_role = 'overlay_providers'
		LIMIT 1
	`, req.ProviderID).Scan(&interfaceID)
	if err == nil && interfaceID != nil {
		exit.InterfaceID = interfaceID
	}

	// Create exit
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)

	if err := manager.CreateExit(ctx, exit); err != nil {
		log.Printf("ERROR: Failed to create OpenVPN overlay exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create exit", err)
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
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	var req OpenVPNOverlayExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := repo.GetByID(ctx, exitID)
	if err != nil {
		if err.Error() == "exit not found" {
			respondWithError(w, http.StatusNotFound, "Exit not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get exit", nil)
		return
	}

	// CRITICAL: Detect if exit_name is being changed - requires full rename flow via agent
	// Simply changing exit_name in DB causes inconsistency with namespace/config on system
	if req.ExitName != "" && req.ExitName != exit.ExitName {
		log.Printf("INFO: Exit name change detected for exit %d: '%s' -> '%s', redirecting to rename flow", exitID, exit.ExitName, req.ExitName)

		// Create rename request and call rename handler logic
		renameReq := RenameOpenVPNExitRequest{NewExitName: req.ExitName}

		// Get provider for agent info
		providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
		provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
		if err != nil {
			respondWithError(w, http.StatusNotFound, "Provider not found", nil)
			return
		}

		// Get agent connection
		agent := g.GetAgentByID(provider.AgentID)
		if agent == nil {
			respondWithError(w, http.StatusServiceUnavailable, "Agent not connected - cannot rename exit (name change requires agent)", nil)
			return
		}

		// Check if new name already exists for this provider
		_, err = repo.GetByProviderAndName(ctx, exit.ProviderID, renameReq.NewExitName)
		if err == nil {
			respondWithError(w, http.StatusConflict, "An exit with this name already exists for this provider", nil)
			return
		}

		// Generate OpenVPN configuration for new exit name
		configContent := g.generateOpenVPNOverlayConfig(exit, provider)

		// Prepare auth content
		var authContent string
		authUsername := ""
		authPassword := ""

		if exit.AuthUsername != nil && *exit.AuthUsername != "" &&
			exit.AuthPasswordEncrypted != nil && *exit.AuthPasswordEncrypted != "" {
			authUsername = *exit.AuthUsername
			decryptedPwd, err := g.agentKeyManager.decryptKey(*exit.AuthPasswordEncrypted)
			if err == nil {
				authPassword = decryptedPwd
			}
		} else if provider.AuthUsername != nil && *provider.AuthUsername != "" &&
			provider.AuthPasswordEncrypted != nil && *provider.AuthPasswordEncrypted != "" {
			authUsername = *provider.AuthUsername
			decryptedPwd, err := g.agentKeyManager.decryptKey(*provider.AuthPasswordEncrypted)
			if err == nil {
				authPassword = decryptedPwd
			}
		}

		if authUsername != "" && authPassword != "" {
			authContent = authUsername + "\n" + authPassword + "\n"
		}

		oldExitName := exit.ExitName

		// Send rename command to agent
		commandMsg := GatewayMessage{
			Type:      "command",
			AgentID:   provider.AgentID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command": "ovpn_overlay_rename",
				"arguments": map[string]interface{}{
					"exit_id":        exit.ID,
					"old_exit_name":  oldExitName,
					"new_exit_name":  renameReq.NewExitName,
					"provider_id":    exit.ProviderID,
					"config_content": configContent,
					"auth_content":   authContent,
					"autostart":      exit.Autostart,
					"use_dco":        provider.UseDCO,
					"vpn_endpoint":   fmt.Sprintf("%s:%d", exit.ServerHostname, exit.Port),
				},
			},
			RequestID: fmt.Sprintf("rename-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
		}

		response, err := g.sendCommandWithTimeout(agent, commandMsg, 45*time.Second)
		if err != nil {
			log.Printf("ERROR: Failed to communicate with agent for rename: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
			return
		}

		success, _ := response.Data["success"].(bool)
		if !success {
			errorMsg, _ := response.Data["error"].(string)
			if strings.Contains(errorMsg, "namespace") && strings.Contains(errorMsg, "not") {
				log.Printf("INFO: Exit %d has no namespace to rename (inactive), proceeding with DB update only", exitID)
			} else {
				log.Printf("ERROR: Agent rename failed: %s", errorMsg)
				respondWithError(w, http.StatusInternalServerError, "Rename failed: "+errorMsg, nil)
				return
			}
		} else {
			log.Printf("INFO: Agent successfully renamed namespace for exit %d", exitID)
		}

		// Update database with new name and namespace
		newNamespace := fmt.Sprintf("ns-%s", renameReq.NewExitName)
		exit.ExitName = renameReq.NewExitName
		exit.NetworkNamespace = &newNamespace

		if err := repo.Update(ctx, exit); err != nil {
			log.Printf("ERROR: Failed to update exit in database after successful rename: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Agent rename succeeded but database update failed", nil)
			return
		}

		log.Printf("INFO: Successfully renamed OpenVPN exit %d from '%s' to '%s' via update endpoint", exitID, oldExitName, renameReq.NewExitName)

		g.respondJSON(w, map[string]interface{}{
			"success":       true,
			"message":       fmt.Sprintf("Exit renamed from '%s' to '%s'", oldExitName, renameReq.NewExitName),
			"exit_id":       exitID,
			"old_exit_name": oldExitName,
			"new_exit_name": renameReq.NewExitName,
			"namespace":     newNamespace,
		})
		return
	}

	// Update fields (exit_name unchanged or not provided)
	if req.Description != "" {
		exit.SetDescription(req.Description)
	}
	// Support both field name conventions (server_hostname OR remote_host)
	if req.ServerHostname != "" {
		exit.ServerHostname = req.ServerHostname
	} else if req.RemoteHost != "" {
		exit.ServerHostname = req.RemoteHost
	}
	if req.ServerIP != "" {
		if err := exit.SetServerIP(req.ServerIP); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid server_ip", err)
			return
		}
	}
	// Support both field name conventions (port OR remote_port)
	if req.Port > 0 {
		exit.Port = req.Port
	} else if req.RemotePort > 0 {
		exit.Port = req.RemotePort
	}
	if req.Protocol != "" {
		exit.Protocol = req.Protocol
	}
	if req.CountryCode != "" {
		if err := exit.SetGeoLocation(req.CountryCode, req.CountryName, req.City, req.Region, req.Latitude, req.Longitude); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid geo location", err)
			return
		}
	}
	if req.Weight > 0 {
		if err := exit.SetWeight(req.Weight); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid weight", err)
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
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		exit.AuthPasswordEncrypted = &encryptedPassword
	}

	// Handle extra config
	if req.ExtraConfig != "" {
		exit.ExtraConfig = &req.ExtraConfig
	}

	// Check if exit is currently active - if so, we need to sync to agent first
	wasActive := exit.IsActive

	if err := repo.Update(ctx, exit); err != nil {
		log.Printf("ERROR: Failed to update OpenVPN overlay exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update exit", nil)
		return
	}

	log.Printf("INFO: Updated OpenVPN overlay exit %d", exitID)

	// If the exit was active, notify the agent to reload configuration
	if wasActive {
		// Get the provider to find the agent
		providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
		provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
		if err == nil && provider != nil {
			// Send update command to agent via WebSocket
			g.sendOpenVPNOverlayExitUpdate(provider.AgentID, exit)
		}
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Exit updated successfully",
	})
}

// sendOpenVPNOverlayExitUpdate sends a config update command to the agent for an active exit
// This triggers the agent to reload the OpenVPN configuration with the new settings
func (g *Gateway) sendOpenVPNOverlayExitUpdate(agentID string, exit *entities.OpenVPNOverlayExit) {
	// Find the agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		log.Printf("WARN: Cannot send exit update - agent %s not connected", agentID)
		return
	}

	// Build the update command
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "ovpn_overlay_exit_update",
			"args": map[string]interface{}{
				"exit_id":     exit.ID,
				"exit_name":   exit.ExitName,
				"provider_id": exit.ProviderID,
			},
		},
		RequestID: generateRequestID(),
	}

	if err := agent.SendMessage(message); err != nil {
		log.Printf("ERROR: Failed to send exit update to agent %s: %v", agentID, err)
	} else {
		log.Printf("INFO: Sent exit update to agent %s for exit %d (%s)", agentID, exit.ID, exit.ExitName)
	}
}

// HandleDeleteOpenVPNOverlayExit deletes an exit (auto-deactivates if active)
func (g *Gateway) HandleDeleteOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(db)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(db)

	// First check if exit exists and get its status
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, "Exit not found", nil)
			return
		}
		log.Printf("ERROR: Failed to fetch exit %d: %v", exitID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch exit", nil)
		return
	}

	// If exit is active, deactivate it first via agent
	if exit.IsActive {
		provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
		if err != nil {
			log.Printf("ERROR: Failed to fetch provider for exit %d: %v", exitID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to fetch provider", nil)
			return
		}

		agent := g.GetAgentByID(provider.AgentID)
		if agent == nil {
			respondWithError(w, http.StatusServiceUnavailable, "Agent not connected - cannot deactivate active exit for deletion", nil)
			return
		}

		log.Printf("INFO: Exit %d (%s) is active - sending deactivate command before deletion", exitID, exit.ExitName)

		// Send deactivation command to agent
		commandMsg := GatewayMessage{
			Type:      "command",
			AgentID:   provider.AgentID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command": "ovpn_overlay_deactivate",
				"arguments": map[string]interface{}{
					"exit_id":          exit.ID,
					"exit_name":        exit.ExitName,
					"remove_autostart": true,
				},
			},
			RequestID: fmt.Sprintf("delete-deactivate-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
		}

		response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
		if err != nil {
			log.Printf("ERROR: Failed to deactivate exit %d before deletion: %v", exitID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to deactivate exit", err)
			return
		}

		success, _ := response.Data["success"].(bool)
		if !success {
			errorMsg, _ := response.Data["error"].(string)
			log.Printf("ERROR: Agent failed to deactivate exit %d: %s", exitID, errorMsg)
			respondWithError(w, http.StatusInternalServerError, "Failed to deactivate exit: "+errorMsg, nil)
			return
		}

		log.Printf("INFO: Successfully deactivated exit %d (%s) via agent", exitID, exit.ExitName)

		// Update exit status in database
		_ = exitRepo.SetActive(ctx, exitID, false)
	}

	// Clean up overlay_provider_interface_exits assignments before deletion
	_, err = db.ExecContext(ctx, `
		DELETE FROM overlay_provider_interface_exits
		WHERE exit_id = $1 AND exit_vpn_type = 'openvpn'
	`, strconv.Itoa(exitID))
	if err != nil {
		log.Printf("WARN: Failed to clean up interface exit assignments for exit %d: %v", exitID, err)
	}

	// Clean up peer_routing_rules referencing this exit
	_, err = db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET openvpn_exit_id = NULL, exit_protocol = NULL, updated_at = NOW()
		WHERE openvpn_exit_id = $1
	`, exitID)
	if err != nil {
		log.Printf("WARN: Failed to clean up routing rules for exit %d: %v", exitID, err)
	}

	// Now delete the exit from database
	if err := exitRepo.Delete(ctx, exitID); err != nil {
		log.Printf("ERROR: Failed to delete OpenVPN overlay exit %d: %v", exitID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete exit", err)
		return
	}

	log.Printf("INFO: Deleted OpenVPN overlay exit %d (%s)", exitID, exit.ExitName)

	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"message":   "Exit deleted successfully",
		"exit_id":   exitID,
		"exit_name": exit.ExitName,
	})
}

// MultiDeleteOpenVPNExitsRequest represents the request for bulk delete
type MultiDeleteOpenVPNExitsRequest struct {
	ExitIDs []int `json:"exit_ids"`
}

// HandleMultiDeleteOpenVPNOverlayExits deletes multiple exits at once (auto-deactivates if active)
func (g *Gateway) HandleMultiDeleteOpenVPNOverlayExits(w http.ResponseWriter, r *http.Request) {
	var req MultiDeleteOpenVPNExitsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if len(req.ExitIDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "No exit IDs provided", nil)
		return
	}

	if len(req.ExitIDs) > 100 {
		respondWithError(w, http.StatusBadRequest, "Cannot delete more than 100 exits at once", nil)
		return
	}

	// Get user info from context for audit logging
	userID := "system"
	userEmail := "system"
	if id := r.Context().Value("user_id"); id != nil {
		userID = id.(string)
	}
	if email := r.Context().Value("user_email"); email != nil {
		userEmail = email.(string)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(db)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(db)

	// Build provider name lookup for logging
	providerNames := make(map[int]string)

	var deleted []int
	var skipped []map[string]interface{}
	var failed []map[string]interface{}

	for _, exitID := range req.ExitIDs {
		// Get exit info
		exit, err := exitRepo.GetByID(ctx, exitID)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				skipped = append(skipped, map[string]interface{}{
					"exit_id": exitID,
					"reason":  "not found",
				})
			} else {
				failed = append(failed, map[string]interface{}{
					"exit_id": exitID,
					"reason":  err.Error(),
				})
			}
			continue
		}

		// If exit is active, deactivate it first via agent
		if exit.IsActive {
			provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
			if err != nil {
				failed = append(failed, map[string]interface{}{
					"exit_id":   exitID,
					"exit_name": exit.ExitName,
					"reason":    "failed to fetch provider",
				})
				continue
			}

			agent := g.GetAgentByID(provider.AgentID)
			if agent == nil {
				failed = append(failed, map[string]interface{}{
					"exit_id":   exitID,
					"exit_name": exit.ExitName,
					"reason":    "agent not connected - cannot deactivate",
				})
				continue
			}

			log.Printf("INFO: Exit %d (%s) is active - deactivating before deletion", exitID, exit.ExitName)

			// Send deactivation command to agent
			commandMsg := GatewayMessage{
				Type:      "command",
				AgentID:   provider.AgentID,
				Timestamp: time.Now(),
				Data: map[string]interface{}{
					"command": "ovpn_overlay_deactivate",
					"arguments": map[string]interface{}{
						"exit_id":          exit.ID,
						"exit_name":        exit.ExitName,
						"remove_autostart": true,
					},
				},
				RequestID: fmt.Sprintf("multi-delete-deactivate-%d-%d", exitID, time.Now().Unix()),
			}

			response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
			if err != nil {
				failed = append(failed, map[string]interface{}{
					"exit_id":   exitID,
					"exit_name": exit.ExitName,
					"reason":    fmt.Sprintf("deactivate failed: %v", err),
				})
				continue
			}

			success, _ := response.Data["success"].(bool)
			if !success {
				errorMsg, _ := response.Data["error"].(string)
				failed = append(failed, map[string]interface{}{
					"exit_id":   exitID,
					"exit_name": exit.ExitName,
					"reason":    fmt.Sprintf("deactivate failed: %s", errorMsg),
				})
				continue
			}

			_ = exitRepo.SetActive(ctx, exitID, false)
			log.Printf("INFO: Deactivated exit %d (%s) before deletion", exitID, exit.ExitName)
		}

		// Clean up overlay_provider_interface_exits assignments
		_, _ = db.ExecContext(ctx, `
			DELETE FROM overlay_provider_interface_exits
			WHERE exit_id = $1 AND exit_vpn_type = 'openvpn'
		`, strconv.Itoa(exitID))

		// Clean up peer_routing_rules
		_, _ = db.ExecContext(ctx, `
			UPDATE peer_routing_rules
			SET openvpn_exit_id = NULL, exit_protocol = NULL, updated_at = NOW()
			WHERE openvpn_exit_id = $1
		`, exitID)

		// Delete exit
		if err := exitRepo.Delete(ctx, exitID); err != nil {
			failed = append(failed, map[string]interface{}{
				"exit_id":   exitID,
				"exit_name": exit.ExitName,
				"reason":    err.Error(),
			})
			continue
		}

		deleted = append(deleted, exitID)
		log.Printf("INFO: Deleted OpenVPN overlay exit %d (%s)", exitID, exit.ExitName)

		// Get provider name for logging (cache lookups)
		providerName := providerNames[exit.ProviderID]
		if providerName == "" {
			if provider, err := providerRepo.GetByID(ctx, exit.ProviderID); err == nil {
				providerName = provider.Name
				providerNames[exit.ProviderID] = providerName
			}
		}

		// Broadcast exit deleted event for real-time progress tracking
		g.LogOpenvpnExitDeleted(userID, userEmail, exitID, exit.ExitName, providerName)
	}

	log.Printf("INFO: Multi-delete completed: %d deleted, %d skipped, %d failed",
		len(deleted), len(skipped), len(failed))

	g.respondJSON(w, map[string]interface{}{
		"success": len(failed) == 0,
		"deleted": deleted,
		"skipped": skipped,
		"failed":  failed,
		"summary": map[string]int{
			"total_requested": len(req.ExitIDs),
			"deleted":         len(deleted),
			"skipped":         len(skipped),
			"failed":          len(failed),
		},
	})
}

// HandleActivateOpenVPNOverlayExit activates an exit via agent
func (g *Gateway) HandleActivateOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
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

	// Generate OpenVPN configuration content
	configContent := g.generateOpenVPNOverlayConfig(exit, provider)
	if configContent == "" {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate OpenVPN configuration", nil)
		return
	}

	// Build command arguments
	cmdArgs := map[string]interface{}{
		"exit_id":        exit.ID,
		"exit_name":      exit.ExitName,
		"provider_id":    exit.ProviderID,
		"config_content": configContent,
		"autostart":      exit.Autostart,
		"vpn_endpoint":   fmt.Sprintf("%s:%d", exit.ServerHostname, exit.Port),
		"use_dco":        provider.UseDCO,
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
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		respondWithError(w, http.StatusInternalServerError, "Activation failed: "+errorMsg, nil)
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
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		respondWithError(w, http.StatusInternalServerError, "Deactivation failed: "+errorMsg, nil)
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
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Get exit and provider info
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		// Return database status if agent not connected
		g.respondJSON(w, map[string]interface{}{
			"exit_id":         exit.ID,
			"exit_name":       exit.ExitName,
			"is_active":       exit.IsActive,
			"health_status":   exit.HealthStatus.String(),
			"latency_ms":      exit.LatencyMs,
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
			"exit_id":         exit.ID,
			"exit_name":       exit.ExitName,
			"is_active":       exit.IsActive,
			"health_status":   exit.HealthStatus.String(),
			"latency_ms":      exit.LatencyMs,
			"agent_connected": true,
			"agent_error":     err.Error(),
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

// RenameOpenVPNExitRequest represents the request for renaming an exit
type RenameOpenVPNExitRequest struct {
	NewExitName string `json:"new_exit_name"`
}

// HandleRenameOpenVPNOverlayExit renames an exit including namespace rename via agent
func (g *Gateway) HandleRenameOpenVPNOverlayExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	exitID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exit ID", nil)
		return
	}

	var req RenameOpenVPNExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.NewExitName == "" {
		respondWithError(w, http.StatusBadRequest, "new_exit_name is required", nil)
		return
	}

	// Validate exit name for namespace-safe characters
	if strings.ContainsAny(req.NewExitName, "<>\"'\\;&|`$(){}[] ") {
		respondWithError(w, http.StatusBadRequest, "new_exit_name contains invalid characters (spaces and special characters not allowed)", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(db)
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(db)

	// Get exit info
	exit, err := exitRepo.GetByID(ctx, exitID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, "Exit not found", nil)
			return
		}
		log.Printf("ERROR: Failed to fetch exit %d: %v", exitID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch exit", nil)
		return
	}

	oldExitName := exit.ExitName

	// Check if new name is same as old
	if oldExitName == req.NewExitName {
		respondWithError(w, http.StatusBadRequest, "New exit name is same as current name", nil)
		return
	}

	// Check if new name already exists for this provider
	_, err = exitRepo.GetByProviderAndName(ctx, exit.ProviderID, req.NewExitName)
	if err == nil {
		respondWithError(w, http.StatusConflict, "An exit with this name already exists for this provider", nil)
		return
	}

	// Get provider for agent info
	provider, err := providerRepo.GetByID(ctx, exit.ProviderID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(provider.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected - cannot rename exit", nil)
		return
	}

	// Generate OpenVPN configuration for new exit name
	configContent := g.generateOpenVPNOverlayConfig(exit, provider)

	// Prepare auth content
	var authContent string
	authUsername := ""
	authPassword := ""

	if exit.AuthUsername != nil && *exit.AuthUsername != "" &&
		exit.AuthPasswordEncrypted != nil && *exit.AuthPasswordEncrypted != "" {
		authUsername = *exit.AuthUsername
		decryptedPwd, err := g.agentKeyManager.decryptKey(*exit.AuthPasswordEncrypted)
		if err == nil {
			authPassword = decryptedPwd
		}
	} else if provider.AuthUsername != nil && *provider.AuthUsername != "" &&
		provider.AuthPasswordEncrypted != nil && *provider.AuthPasswordEncrypted != "" {
		authUsername = *provider.AuthUsername
		decryptedPwd, err := g.agentKeyManager.decryptKey(*provider.AuthPasswordEncrypted)
		if err == nil {
			authPassword = decryptedPwd
		}
	}

	if authUsername != "" && authPassword != "" {
		authContent = authUsername + "\n" + authPassword + "\n"
	}

	log.Printf("INFO: Initiating rename for exit %d from '%s' to '%s' (active: %v)", exitID, oldExitName, req.NewExitName, exit.IsActive)

	// ALWAYS send rename command to agent - the agent will check if namespace exists
	// and handle the full rename (namespace, veth, routing, OpenVPN restart)
	// This ensures proper cleanup even if DB is_active is out of sync with actual state
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   provider.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "ovpn_overlay_rename",
			"arguments": map[string]interface{}{
				"exit_id":        exit.ID,
				"old_exit_name":  oldExitName,
				"new_exit_name":  req.NewExitName,
				"provider_id":    exit.ProviderID,
				"config_content": configContent,
				"auth_content":   authContent,
				"autostart":      exit.Autostart,
				"use_dco":        provider.UseDCO,
				"vpn_endpoint":   fmt.Sprintf("%s:%d", exit.ServerHostname, exit.Port),
			},
		},
		RequestID: fmt.Sprintf("rename-ovpn-exit-%d-%d", exitID, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 45*time.Second)
	if err != nil {
		log.Printf("ERROR: Failed to communicate with agent for rename: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		// Check if this is just "namespace doesn't exist" - that's OK for truly inactive exits
		if strings.Contains(errorMsg, "namespace") && strings.Contains(errorMsg, "not") {
			log.Printf("INFO: Exit %d has no namespace to rename (inactive), proceeding with DB update only", exitID)
		} else {
			log.Printf("ERROR: Agent rename failed: %s", errorMsg)
			respondWithError(w, http.StatusInternalServerError, "Rename failed: "+errorMsg, nil)
			return
		}
	} else {
		log.Printf("INFO: Agent successfully renamed namespace for exit %d", exitID)
	}

	// Update database with new name and namespace
	newNamespace := fmt.Sprintf("ns-%s", req.NewExitName)
	exit.ExitName = req.NewExitName
	exit.NetworkNamespace = &newNamespace

	if err := exitRepo.Update(ctx, exit); err != nil {
		log.Printf("ERROR: Failed to update exit in database after successful rename: %v", err)
		// Note: The agent has already renamed - this is a partial failure
		respondWithError(w, http.StatusInternalServerError, "Agent rename succeeded but database update failed", nil)
		return
	}

	// Update overlay_provider_interface_exits if exit_id is stored as string
	_, err = db.ExecContext(ctx, `
		UPDATE overlay_provider_interface_exits
		SET updated_at = NOW()
		WHERE exit_id = $1 AND exit_vpn_type = 'openvpn'
	`, strconv.Itoa(exitID))
	if err != nil {
		log.Printf("WARN: Failed to update interface exit assignments: %v", err)
	}

	log.Printf("INFO: Successfully renamed OpenVPN exit %d from '%s' to '%s'", exitID, oldExitName, req.NewExitName)

	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"message":       fmt.Sprintf("Exit renamed from '%s' to '%s'", oldExitName, req.NewExitName),
		"exit_id":       exitID,
		"old_exit_name": oldExitName,
		"new_exit_name": req.NewExitName,
		"namespace":     newNamespace,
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

// lookupProviderInterfaceName finds the OpenVPN interface associated with a provider
// The interface name is typically derived from the provider name (e.g., "ovnVPNProviders1 Provider" -> "ovnVPNProviders1")
func (g *Gateway) lookupProviderInterfaceName(ctx context.Context, providerName string) string {
	// Remove common suffixes to get the base name
	baseName := strings.TrimSuffix(providerName, " Provider")
	baseName = strings.TrimSuffix(baseName, " provider")
	baseName = strings.TrimSpace(baseName)

	if baseName == "" {
		return ""
	}

	// Query for an interface with a matching name
	var interfaceName sql.NullString
	err := g.dbManager.GetDB().QueryRowContext(
		ctx,
		"SELECT interface_name FROM openvpn_interfaces WHERE interface_name = $1 LIMIT 1",
		baseName,
	).Scan(&interfaceName)

	if err == nil && interfaceName.Valid {
		return interfaceName.String
	}

	// If exact match not found, return the base name as fallback
	return baseName
}

// generateOpenVPNOverlayConfig creates a complete OpenVPN client configuration
// from provider and exit data. This is sent to the agent for connection setup.
func (g *Gateway) generateOpenVPNOverlayConfig(exit *entities.OpenVPNOverlayExit, provider *entities.OpenVPNOverlayProvider) string {
	var config strings.Builder

	// Basic client configuration
	config.WriteString("client\n")
	config.WriteString("dev tun\n")
	config.WriteString(fmt.Sprintf("proto %s\n", exit.Protocol))
	config.WriteString(fmt.Sprintf("remote %s %d\n", exit.ServerHostname, exit.Port))
	config.WriteString("resolv-retry infinite\n")
	config.WriteString("nobind\n")
	// Note: persist-key and persist-tun are deprecated in OpenVPN 2.6+ (keys are always persisted)

	// Security settings
	// remote-cert-tls server ensures the peer certificate has server EKU
	// This is sufficient security for commercial VPN providers
	config.WriteString("remote-cert-tls server\n")

	// Cipher and Auth - exit overrides provider defaults
	cipher := provider.DefaultCipher
	if exit.Cipher != nil && *exit.Cipher != "" {
		cipher = *exit.Cipher
	}
	if cipher != "" {
		config.WriteString(fmt.Sprintf("cipher %s\n", cipher))
	}

	auth := provider.DefaultAuth
	if exit.Auth != nil && *exit.Auth != "" {
		auth = *exit.Auth
	}
	if auth != "" {
		config.WriteString(fmt.Sprintf("auth %s\n", auth))
	}

	// Data Channel Offload (DCO)
	if provider.UseDCO {
		config.WriteString("# Data Channel Offload enabled\n")
	}

	// User/Pass auth reference (actual credentials in separate file)
	if provider.AuthType.RequiresUserPass() {
		config.WriteString("auth-user-pass /tmp/ovpn-auth.txt\n")
	}

	// Verbosity
	config.WriteString("verb 3\n")
	config.WriteString("mute 20\n")

	// CA Certificate
	if provider.CACertificate != "" {
		config.WriteString("\n<ca>\n")
		config.WriteString(strings.TrimSpace(provider.CACertificate))
		config.WriteString("\n</ca>\n")
	}

	// Client Certificate (if certificate auth)
	if provider.ClientCertificate != nil && *provider.ClientCertificate != "" {
		config.WriteString("\n<cert>\n")
		config.WriteString(strings.TrimSpace(*provider.ClientCertificate))
		config.WriteString("\n</cert>\n")
	}

	// Client Key (needs decryption)
	if provider.ClientKeyEncrypted != nil && *provider.ClientKeyEncrypted != "" {
		decryptedKey, err := g.agentKeyManager.decryptKey(*provider.ClientKeyEncrypted)
		if err != nil {
			log.Printf("WARN: Failed to decrypt client key for config generation: %v", err)
		} else {
			config.WriteString("\n<key>\n")
			config.WriteString(strings.TrimSpace(decryptedKey))
			config.WriteString("\n</key>\n")
		}
	}

	// TLS-Crypt (preferred over TLS-Auth)
	if provider.TLSCryptKey != nil && *provider.TLSCryptKey != "" {
		config.WriteString("\n<tls-crypt>\n")
		config.WriteString(strings.TrimSpace(*provider.TLSCryptKey))
		config.WriteString("\n</tls-crypt>\n")
	} else if provider.TLSAuthKey != nil && *provider.TLSAuthKey != "" {
		// TLS-Auth with direction
		config.WriteString("\n<tls-auth>\n")
		config.WriteString(strings.TrimSpace(*provider.TLSAuthKey))
		config.WriteString("\n</tls-auth>\n")
		if provider.TLSAuthDirection != nil {
			config.WriteString(fmt.Sprintf("key-direction %d\n", *provider.TLSAuthDirection))
		}
	}

	// Provider extra options
	if provider.ExtraOptions != nil && *provider.ExtraOptions != "" {
		config.WriteString("\n# Provider extra options\n")
		config.WriteString(*provider.ExtraOptions)
		config.WriteString("\n")
	}

	// Exit-specific extra config
	if exit.ExtraConfig != nil && *exit.ExtraConfig != "" {
		config.WriteString("\n# Exit-specific config\n")
		config.WriteString(*exit.ExtraConfig)
		config.WriteString("\n")
	}

	return config.String()
}

// ============================================================================
// OpenVPN Overlay Exit History API
// ============================================================================

// OpenVPNOverlayExitHistoryEntry represents a history-like entry for exit status
type OpenVPNOverlayExitHistoryEntry struct {
	ID            int       `json:"id"`
	EventType     string    `json:"event_type"`
	CreatedAt     time.Time `json:"created_at"`
	ExitID        int       `json:"exit_id"`
	ExitName      string    `json:"exit_name"`
	ExitCountry   string    `json:"exit_country"`
	ProviderName  string    `json:"provider_name"`
	OldStatus     string    `json:"old_status,omitempty"`
	NewStatus     string    `json:"new_status"`
	LatencyMs     int       `json:"latency_ms"`
	TriggerReason string    `json:"trigger_reason,omitempty"`
	AgentID       string    `json:"agent_id,omitempty"`
	EventSummary  string    `json:"event_summary"`
}

// HandleGetOpenVPNOverlayExitHistory retrieves exit status history
// Since there's no dedicated history table yet, this returns current status of all exits
// formatted as history-like entries showing their current state
func (g *Gateway) HandleGetOpenVPNOverlayExitHistory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Parse query parameters
	hoursStr := r.URL.Query().Get("hours")
	hours := 24
	if hoursStr != "" {
		if parsed, err := strconv.Atoi(hoursStr); err == nil && parsed > 0 {
			hours = parsed
		}
	}
	_ = hours // Will use when we have proper history tracking

	eventType := r.URL.Query().Get("event_type")

	// Get all providers
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	providers, err := providerRepo.ListAll(ctx)
	if err != nil {
		log.Printf("ERROR: Failed to get OpenVPN overlay providers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get providers", nil)
		return
	}

	// Build provider name lookup
	providerNames := make(map[int]string)
	for _, p := range providers {
		providerNames[p.ID] = p.Name
	}

	// Get all exits
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	var allExits []*entities.OpenVPNOverlayExit

	for _, provider := range providers {
		exits, err := exitRepo.GetByProviderID(ctx, provider.ID)
		if err != nil {
			log.Printf("ERROR: Failed to get exits for provider %d: %v", provider.ID, err)
			continue
		}
		allExits = append(allExits, exits...)
	}

	// Build history entries from current exit states
	entries := []OpenVPNOverlayExitHistoryEntry{}

	for _, exit := range allExits {
		// Determine event type based on current status
		currentEventType := "health_change"
		status := exit.HealthStatus.String()
		if !exit.IsActive {
			status = "inactive"
		}

		// Filter by event type if specified
		if eventType != "" && eventType != currentEventType {
			continue
		}

		// Get pointer values safely
		countryCode := ""
		if exit.CountryCode != nil {
			countryCode = *exit.CountryCode
		}
		latencyMs := 0
		if exit.LatencyMs != nil {
			latencyMs = *exit.LatencyMs
		}

		// Build summary
		var summary string
		if exit.IsActive {
			summary = fmt.Sprintf("%s: %s (latency: %dms)", exit.ExitName, status, latencyMs)
		} else {
			summary = fmt.Sprintf("%s: inactive", exit.ExitName)
		}

		entry := OpenVPNOverlayExitHistoryEntry{
			ID:           exit.ID,
			EventType:    currentEventType,
			CreatedAt:    exit.UpdatedAt,
			ExitID:       exit.ID,
			ExitName:     exit.ExitName,
			ExitCountry:  countryCode,
			ProviderName: providerNames[exit.ProviderID],
			NewStatus:    status,
			LatencyMs:    latencyMs,
			EventSummary: summary,
		}

		entries = append(entries, entry)
	}

	// Calculate stats
	healthChanges := len(entries)
	var reroutes, assignments int // Will be populated when we have proper history

	response := map[string]interface{}{
		"history":     entries,
		"total_count": len(entries),
		"limit":       50,
		"offset":      0,
		"stats": map[string]int{
			"health_changes":     healthChanges,
			"client_reroutes":    reroutes,
			"client_assignments": assignments,
		},
	}

	g.respondJSON(w, response)
}

// Suppress unused import warning for sql
var _ = sql.ErrNoRows
