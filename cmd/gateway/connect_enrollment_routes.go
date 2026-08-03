package main

import (
	"net/http"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// registerConnectEnrollmentRoutes registers connect client enrollment API routes
func (g *Gateway) registerConnectEnrollmentRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	authChain := createAuthChain(authMiddleware)

	// Token management (admin, requires auth)
	router.HandleFunc("/api/v1/connect/enrollment-tokens",
		authChain(g.HandleCreateConnectEnrollmentToken)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/connect/enrollment-tokens",
		authChain(g.HandleGetConnectEnrollmentTokens)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/connect/enrollment-tokens/{id}",
		authChain(g.HandleRevokeConnectEnrollmentToken)).Methods(http.MethodDelete, http.MethodOptions)

	// Client enrollment (NO AUTH - token-based authentication)
	router.HandleFunc("/api/v1/connect/enroll",
		g.HandleConnectEnroll).Methods(http.MethodPost, http.MethodOptions)

	// Client refresh (connect JWT auth - not standard user auth)
	router.HandleFunc("/api/v1/connect/refresh",
		g.HandleConnectRefresh).Methods(http.MethodGet, http.MethodOptions)

	// V2 Multi-protocol enrollment (NO AUTH - token-based)
	router.HandleFunc("/api/v1/connect/enroll/v2",
		g.HandleConnectEnrollV2).Methods(http.MethodPost, http.MethodOptions)

	// Protocol-specific config retrieval (connect JWT auth)
	router.HandleFunc("/api/v1/connect/config/{protocol}",
		g.HandleConnectGetConfig).Methods(http.MethodGet, http.MethodOptions)

	// QR code enrollment token generation (admin auth required)
	router.HandleFunc("/api/v1/connect/enroll/qr",
		authChain(g.HandleConnectEnrollQR)).Methods(http.MethodPost, http.MethodOptions)

	// Multi-gateway listing (connect JWT or admin auth)
	router.HandleFunc("/api/v1/connect/gateways",
		g.HandleConnectGetGateways).Methods(http.MethodGet, http.MethodOptions)

	// Install/update scripts and binary download (NO AUTH - public endpoints).
	// Named *-connect.sh so they never collide with the server's own
	// install.sh/update.sh ops scripts.
	router.HandleFunc("/install-connect.sh",
		g.HandleConnectInstallScript).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/update-connect.sh",
		g.HandleConnectUpdateScript).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/connect/download/{os}/{arch}",
		g.HandleConnectBinaryDownload).Methods(http.MethodGet, http.MethodOptions)

	// License texts (NO AUTH - public). ELv2 requires that every recipient of a
	// copy also receives the terms; the connect installer pulls its binary from
	// this gateway, so it must be able to pull the terms from here too.
	for _, name := range legalFileNames {
		router.HandleFunc("/"+name,
			g.HandleLegalFile(name)).Methods(http.MethodGet, http.MethodOptions)
	}

	// Connect version check (public - returns version + SHA-256 checksum)
	router.HandleFunc("/api/v1/connect/version-check",
		g.HandleConnectVersionCheck).Methods(http.MethodGet, http.MethodOptions)

	logger.Info("Connect enrollment API routes registered")
}
