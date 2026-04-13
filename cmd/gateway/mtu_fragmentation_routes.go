package main

import (
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// RegisterMTUFragmentationRoutes registers MTU warning and fragmentation monitoring endpoints
func (h *MTUFragmentationHandler) RegisterMTUFragmentationRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// MTU warnings for all peers (admin only)
	router.HandleFunc("/api/v1/wireguard/mtu-warnings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleGetMTUWarnings)))).Methods("GET", "OPTIONS")

	// MTU status for a specific peer (admin only)
	router.HandleFunc("/api/v1/wireguard/mtu-status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleGetPeerMTUStatus)))).Methods("GET", "OPTIONS")

	logger.Info("MTU fragmentation warning endpoints registered")
}
