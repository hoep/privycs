package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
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
	// CredentialsTemplateID: see OpenVPNOverlayExitRequest.
	CredentialsTemplateID int    `json:"credentials_template_id,omitempty"`
	DefaultCipher         string `json:"default_cipher,omitempty"`
	DefaultAuth           string `json:"default_auth,omitempty"`
	UseDCO                bool   `json:"use_dco"`
	ExtraOptions          string `json:"extra_options,omitempty"`
	Enabled               bool   `json:"enabled"`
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
		logger.Error("Failed to list OpenVPN overlay providers: %v", err)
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
		logger.Error("Failed to get OpenVPN overlay provider: %v", err)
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
	if err := g.fillFromTemplateCredentials(r.Context(), req.CredentialsTemplateID, &req.Username, &req.Password); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid credentials template", nil)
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
	if email := r.Context().Value(ctxKeyUserEmail); email != nil {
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
		enc, err := g.sealProviderSecret(req.ClientKey)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		provider.ClientKeyEncrypted = &enc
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
		enc, err := g.sealProviderSecret(req.Password)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		provider.AuthPasswordEncrypted = &enc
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
		logger.Error("Failed to create OpenVPN overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create provider", err)
		return
	}

	logger.Info("Created OpenVPN overlay provider '%s' for agent %s", req.Name, req.AgentID)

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
		enc, err := g.sealProviderSecret(req.ClientKey)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		provider.ClientKeyEncrypted = &enc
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
		enc, err := g.sealProviderSecret(req.Password)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt credentials", nil)
			return
		}
		provider.AuthPasswordEncrypted = &enc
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
		logger.Error("Failed to update OpenVPN overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update provider", nil)
		return
	}

	logger.Info("Updated OpenVPN overlay provider %d", providerID)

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

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)
	if g.deleteBlockedByDomainRouting(w, r, repository.OpenVPNProvider, providerID, "An exit of this provider") {
		return
	}

	// The exits are deleted with the provider: their files on the site go too.
	// With an active exit the provider is not deleted at all.
	if active, err := exitRepo.CountActiveByProvider(ctx, providerID); err == nil && active == 0 {
		exits, err := exitRepo.GetByProviderID(ctx, providerID)
		for _, exit := range exits {
			if err == nil {
				err = g.removeOpenVPNExitFromSite(ctx, providerRepo, exit)
			}
		}
		if err != nil {
			logger.Error("Failed to remove the exits of provider %d from the site: %v", providerID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to delete provider", err)
			return
		}
	}

	if err := manager.DeleteProvider(ctx, providerID); err != nil {
		logger.Error("Failed to delete OpenVPN overlay provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete provider", err)
		return
	}

	logger.Info("Deleted OpenVPN overlay provider %d", providerID)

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
		logger.Error("Failed to toggle OpenVPN overlay provider: %v", err)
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

// sealProviderSecret encrypts a provider's auth password or client key with
// the master key. Until 0.9.6.28 both were stored in plaintext, and the
// provider password was then unusable: every reader decrypts it.
func (g *Gateway) sealProviderSecret(v string) (string, error) {
	if g.agentKeyManager == nil {
		return "", fmt.Errorf("no key manager")
	}
	return g.agentKeyManager.EncryptKey(v)
}
