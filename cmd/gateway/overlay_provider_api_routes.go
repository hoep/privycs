package main

import (
	"database/sql"
	"net/http"

	"github.com/gorilla/mux"
)

// RegisterOverlayProviderRoutes registers overlay provider API routes
func RegisterOverlayProviderRoutes(
	router *mux.Router,
	getDB func() *sql.DB,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	handler := NewOverlayProviderAPIHandler(getDB, gateway)
	historyHandler := NewOverlayHistoryAPIHandler(getDB())
	interfaceImportHandler := NewOverlayInterfaceImportHandler(getDB, gateway)

	registerProviderManagementRoutes(router, handler, authMiddleware)
	registerRoutingPolicyRoutes(router, handler, authMiddleware)
	registerHistoryRoutes(router, historyHandler, authMiddleware)
	registerInterfaceImportRoutes(router, interfaceImportHandler, authMiddleware)
	registerExitAssignmentRoutes(router, gateway, authMiddleware)
}

// registerProviderManagementRoutes registers provider management endpoints
func registerProviderManagementRoutes(
	router *mux.Router,
	handler *OverlayProviderAPIHandler,
	authMiddleware *AuthMiddleware,
) {
	authChain := createAuthChain(authMiddleware)

	router.HandleFunc("/api/v1/overlay/providers/import",
		authChain(handler.HandleImportProvider)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/providers",
		authChain(handler.HandleListProviders)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/providers/activate",
		authChain(handler.HandleActivateProvider)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/providers/{provider_id}/health-check",
		authChain(handler.HandleHealthCheckProvider)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/providers/{provider_id}",
		authChain(handler.HandleDeleteProvider)).Methods("DELETE", "OPTIONS")
}

// registerRoutingPolicyRoutes registers routing policy endpoints
func registerRoutingPolicyRoutes(
	router *mux.Router,
	handler *OverlayProviderAPIHandler,
	authMiddleware *AuthMiddleware,
) {
	authChain := createAuthChain(authMiddleware)

	router.HandleFunc("/api/v1/overlay/routing-policy",
		authChain(handler.HandleSetRoutingPolicy)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/routing-policy",
		authChain(handler.HandleGetRoutingPolicy)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/select-endpoint",
		authChain(handler.HandleSelectBestEndpoint)).Methods("POST", "OPTIONS")
}

// registerHistoryRoutes registers history endpoints
func registerHistoryRoutes(
	router *mux.Router,
	handler *OverlayHistoryAPIHandler,
	authMiddleware *AuthMiddleware,
) {
	authChain := createAuthChain(authMiddleware)

	// Legacy endpoint (old table structure)
	router.HandleFunc("/api/v1/overlay/endpoint-history",
		authChain(handler.HandleGetEndpointHistory)).Methods("GET", "OPTIONS")

	// New unified endpoint history (health changes + client assignments)
	router.HandleFunc("/api/v1/overlay/endpoint-history/unified",
		authChain(handler.HandleGetOverlayEndpointHistory)).Methods("GET", "OPTIONS")
}

// registerInterfaceImportRoutes registers overlay interface import endpoints
func registerInterfaceImportRoutes(
	router *mux.Router,
	handler *OverlayInterfaceImportHandler,
	authMiddleware *AuthMiddleware,
) {
	authChain := createAuthChain(authMiddleware)

	router.HandleFunc("/api/v1/overlay/interfaces/import",
		authChain(handler.HandleImportInterface)).Methods("POST", "OPTIONS")
}

// createAuthChain creates authentication middleware chain
func createAuthChain(authMiddleware *AuthMiddleware) func(http.HandlerFunc) http.HandlerFunc {
	return func(handler http.HandlerFunc) http.HandlerFunc {
		return authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(handler))))
	}
}

// registerExitAssignmentRoutes registers m:n exit-to-interface assignment endpoints
func registerExitAssignmentRoutes(
	router *mux.Router,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	authChain := createAuthChain(authMiddleware)

	// Exit assignments for a provider interface
	router.HandleFunc("/api/v1/overlay/interface-exits",
		authChain(gateway.HandleGetExitAssignments)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/interface-exits",
		authChain(gateway.HandleCreateExitAssignment)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/interface-exits/{id}",
		authChain(gateway.HandleUpdateExitAssignment)).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/interface-exits/{id}",
		authChain(gateway.HandleDeleteExitAssignment)).Methods("DELETE", "OPTIONS")

	// Interfaces using an exit (reverse lookup)
	router.HandleFunc("/api/v1/overlay/exit-interfaces",
		authChain(gateway.HandleGetInterfacesForExit)).Methods("GET", "OPTIONS")

	// Available exits for assignment
	router.HandleFunc("/api/v1/overlay/available-exits",
		authChain(gateway.HandleGetAvailableExits)).Methods("GET", "OPTIONS")
}
