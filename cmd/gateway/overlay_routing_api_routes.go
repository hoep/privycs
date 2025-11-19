package main

import (
	"database/sql"
	"net/http"

	"github.com/gorilla/mux"
)

// RegisterOverlayRoutingRoutes registers overlay routing API routes
func RegisterOverlayRoutingRoutes(
	router *mux.Router,
	getDB func() *sql.DB,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	handler := NewOverlayRoutingAPIHandler(getDB, gateway)
	authChain := createRoutingAuthChain(authMiddleware)

	registerRoutingInterfaceRoutes(router, handler, authChain)
	registerGeoRulesRoutes(router, handler, authChain)
}

// registerRoutingInterfaceRoutes registers routing interface endpoints
func registerRoutingInterfaceRoutes(
	router *mux.Router,
	handler *OverlayRoutingAPIHandler,
	authChain func(http.HandlerFunc) http.HandlerFunc,
) {
	router.HandleFunc("/api/v1/overlay/routing-interfaces",
		authChain(handler.HandleListRoutingInterfaces)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id}/overlay/links",
		authChain(handler.HandleLinkRoutingInterfaces)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id}/overlay/links/{provider_id}",
		authChain(handler.HandleUnlinkRoutingInterface)).Methods("DELETE", "OPTIONS")
}

// registerGeoRulesRoutes registers geo-rules endpoints
func registerGeoRulesRoutes(
	router *mux.Router,
	handler *OverlayRoutingAPIHandler,
	authChain func(http.HandlerFunc) http.HandlerFunc,
) {
	router.HandleFunc("/api/v1/interfaces/{id}/overlay/geo-rules",
		authChain(handler.HandleConfigureGeoRules)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id}/overlay/geo-rules",
		authChain(handler.HandleListGeoRules)).Methods("GET", "OPTIONS")
}

// createRoutingAuthChain creates authentication middleware chain
func createRoutingAuthChain(
	authMiddleware *AuthMiddleware,
) func(http.HandlerFunc) http.HandlerFunc {
	return func(handler http.HandlerFunc) http.HandlerFunc {
		return authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(handler))))
	}
}
