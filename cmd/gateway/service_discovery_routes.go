package main

import (
	"net/http"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// registerServiceDiscoveryRoutes registers all service discovery API routes
func (g *Gateway) registerServiceDiscoveryRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	authChain := createAuthChain(authMiddleware)

	// ================================================================
	// Non-parameterized routes FIRST (avoid gorilla/mux shadowing)
	// ================================================================
	router.HandleFunc("/api/v1/services/dashboard",
		authChain(g.handleServiceDashboard)).Methods(http.MethodGet, http.MethodOptions)

	// ================================================================
	// Collection endpoints
	// ================================================================
	router.HandleFunc("/api/v1/services",
		authChain(g.handleListServices)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/services",
		authChain(g.handleCreateService)).Methods(http.MethodPost, http.MethodOptions)

	// ================================================================
	// Single-resource endpoints (parameterized - register AFTER collection)
	// ================================================================
	router.HandleFunc("/api/v1/services/{id:[0-9]+}",
		authChain(g.handleGetService)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/services/{id:[0-9]+}",
		authChain(g.handleUpdateService)).Methods(http.MethodPut, http.MethodOptions)

	router.HandleFunc("/api/v1/services/{id:[0-9]+}",
		authChain(g.handleDeleteService)).Methods(http.MethodDelete, http.MethodOptions)

	// ================================================================
	// Sub-resource endpoints
	// ================================================================
	router.HandleFunc("/api/v1/services/{id:[0-9]+}/check-now",
		authChain(g.handleTriggerHealthCheck)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/services/{id:[0-9]+}/health-history",
		authChain(g.handleServiceHealthHistory)).Methods(http.MethodGet, http.MethodOptions)

	// ================================================================
	// Network-scoped service endpoints
	// ================================================================
	router.HandleFunc("/api/v1/networks/{id}/services",
		authChain(g.handleNetworkServices)).Methods(http.MethodGet, http.MethodOptions)

	logger.Info("Service Discovery API routes registered")
}
