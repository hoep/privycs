package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// RegisterDohProviderRoutes registers DoH provider management API routes
func (g *Gateway) RegisterDohProviderRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	authChain := createAuthChain(authMiddleware)

	router.HandleFunc("/api/v1/domain-routing/doh-providers",
		authChain(g.HandleListDohProviders)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/doh-providers",
		authChain(g.HandleCreateDohProvider)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/doh-providers/reset",
		authChain(g.HandleResetDohProviders)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/doh-providers/{id:[0-9]+}",
		authChain(g.HandleUpdateDohProvider)).Methods(http.MethodPut, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/doh-providers/{id:[0-9]+}",
		authChain(g.HandleDeleteDohProvider)).Methods(http.MethodDelete, http.MethodOptions)
}

// HandleListDohProviders returns all DoH providers
func (g *Gateway) HandleListDohProviders(w http.ResponseWriter, r *http.Request) {
	repo := repository.NewDohProvidersRepository(g.dbManager.GetDB())
	providers, err := repo.ListDohProviders(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list DoH providers", err)
		return
	}

	if providers == nil {
		providers = []repository.DohProvider{}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"providers": providers,
		"count":     len(providers),
	})
}

// HandleCreateDohProvider creates a custom DoH provider
func (g *Gateway) HandleCreateDohProvider(w http.ResponseWriter, r *http.Request) {
	var req repository.DohProvider
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.ProviderName == "" || req.IPOrCIDR == "" {
		respondWithError(w, http.StatusBadRequest, "provider_name and ip_or_cidr are required", nil)
		return
	}

	repo := repository.NewDohProvidersRepository(g.dbManager.GetDB())
	provider, err := repo.CreateDohProvider(r.Context(), &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create DoH provider", err)
		return
	}

	// Trigger sync to all agents
	go g.syncDohProvidersToAllAgents()

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"success":  true,
		"message":  "DoH provider created successfully",
		"provider": provider,
	})
}

// HandleUpdateDohProvider updates a DoH provider (enable/disable, edit)
func (g *Gateway) HandleUpdateDohProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", err)
		return
	}

	var req repository.DohProvider
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	repo := repository.NewDohProvidersRepository(g.dbManager.GetDB())
	provider, err := repo.UpdateDohProvider(r.Context(), id, &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update DoH provider", err)
		return
	}

	// Trigger sync to all agents
	go g.syncDohProvidersToAllAgents()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"message":  "DoH provider updated successfully",
		"provider": provider,
	})
}

// HandleDeleteDohProvider deletes a custom DoH provider
func (g *Gateway) HandleDeleteDohProvider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid provider ID", err)
		return
	}

	repo := repository.NewDohProvidersRepository(g.dbManager.GetDB())
	if err := repo.DeleteDohProvider(r.Context(), id); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete DoH provider", err)
		return
	}

	// Trigger sync to all agents
	go g.syncDohProvidersToAllAgents()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "DoH provider deleted successfully",
	})
}

// HandleResetDohProviders resets to defaults (delete custom, re-enable all builtins)
func (g *Gateway) HandleResetDohProviders(w http.ResponseWriter, r *http.Request) {
	repo := repository.NewDohProvidersRepository(g.dbManager.GetDB())
	if err := repo.ResetDohProviders(r.Context()); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to reset DoH providers", err)
		return
	}

	// Trigger sync to all agents
	go g.syncDohProvidersToAllAgents()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "DoH providers reset to defaults",
	})
}

// syncDohProvidersToAllAgents triggers a domain routing re-sync to all connected agents
// so they pick up the updated DoH block list.
func (g *Gateway) syncDohProvidersToAllAgents() {
	g.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(g.agents))
	for id := range g.agents {
		agentIDs = append(agentIDs, id)
	}
	g.agentsMutex.RUnlock()

	for _, agentID := range agentIDs {
		_ = g.syncDomainRoutingToAgent(agentID) // logs its errors
	}

	logger.Info("DoH providers sync triggered for %d agents", len(agentIDs))
}
