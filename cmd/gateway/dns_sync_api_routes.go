package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// RegisterDNSSyncRoutes registers the custom-DNS-record-sync admin API.
// All routes use createAuthChain, which already enforces admin authentication.
func (g *Gateway) RegisterDNSSyncRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	authChain := createAuthChain(authMiddleware)

	// Sync sources (per agent).
	router.HandleFunc("/api/v1/agents/{agentId}/dns/sync-sources",
		authChain(g.HandleListDNSSyncSources)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/agents/{agentId}/dns/sync-sources",
		authChain(g.HandleCreateDNSSyncSource)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/agents/{agentId}/dns/sync-sources/{id}",
		authChain(g.HandleUpdateDNSSyncSource)).Methods(http.MethodPut, http.MethodOptions)

	router.HandleFunc("/api/v1/agents/{agentId}/dns/sync-sources/{id}",
		authChain(g.HandleDeleteDNSSyncSource)).Methods(http.MethodDelete, http.MethodOptions)

	router.HandleFunc("/api/v1/agents/{agentId}/dns/sync-sources/{id}/sync-now",
		authChain(g.HandleSyncDNSSourceNow)).Methods(http.MethodPost, http.MethodOptions)

	// Read-only merged record set.
	router.HandleFunc("/api/v1/agents/{agentId}/dns/synced-records",
		authChain(g.HandleListSyncedDNSRecords)).Methods(http.MethodGet, http.MethodOptions)
}
