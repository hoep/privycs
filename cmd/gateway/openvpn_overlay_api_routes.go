package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// RegisterOpenVPNOverlayRoutes registers all OpenVPN overlay API routes
func RegisterOpenVPNOverlayRoutes(
	router *mux.Router,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	registerOpenVPNOverlayProviderRoutes(router, gateway, authMiddleware)
	registerOpenVPNOverlayExitRoutes(router, gateway, authMiddleware)
	registerOpenVPNOverlayExitTemplateRoutes(router, gateway, authMiddleware)
}

// registerOpenVPNOverlayProviderRoutes registers provider management endpoints
func registerOpenVPNOverlayProviderRoutes(
	router *mux.Router,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	authChain := createAuthChain(authMiddleware)

	// List all providers (optionally filter by agent_id query param)
	router.HandleFunc("/api/v1/openvpn-overlay/providers",
		authChain(gateway.HandleListOpenVPNOverlayProviders)).Methods(http.MethodGet, http.MethodOptions)

	// Get single provider
	router.HandleFunc("/api/v1/openvpn-overlay/providers/{id}",
		authChain(gateway.HandleGetOpenVPNOverlayProvider)).Methods(http.MethodGet, http.MethodOptions)

	// Create provider
	router.HandleFunc("/api/v1/openvpn-overlay/providers",
		authChain(gateway.HandleCreateOpenVPNOverlayProvider)).Methods(http.MethodPost, http.MethodOptions)

	// Update provider
	router.HandleFunc("/api/v1/openvpn-overlay/providers/{id}",
		authChain(gateway.HandleUpdateOpenVPNOverlayProvider)).Methods(http.MethodPut, http.MethodOptions)

	// Delete provider
	router.HandleFunc("/api/v1/openvpn-overlay/providers/{id}",
		authChain(gateway.HandleDeleteOpenVPNOverlayProvider)).Methods(http.MethodDelete, http.MethodOptions)

	// Toggle provider enabled/disabled
	router.HandleFunc("/api/v1/openvpn-overlay/providers/{id}/toggle",
		authChain(gateway.HandleToggleOpenVPNOverlayProvider)).Methods(http.MethodPost, http.MethodOptions)
}

// registerOpenVPNOverlayExitRoutes registers exit management endpoints
func registerOpenVPNOverlayExitRoutes(
	router *mux.Router,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	authChain := createAuthChain(authMiddleware)

	// IMPORTANT: Register non-parameterized routes BEFORE parameterized routes
	// Get exit point history (current status of all exits)
	router.HandleFunc("/api/v1/openvpn-overlay/exits/history",
		authChain(gateway.HandleGetOpenVPNOverlayExitHistory)).Methods(http.MethodGet, http.MethodOptions)

	// Multi-delete exits (bulk operation)
	router.HandleFunc("/api/v1/openvpn-overlay/exits/multi-delete",
		authChain(gateway.HandleMultiDeleteOpenVPNOverlayExits)).Methods(http.MethodPost, http.MethodOptions)

	// List exits for a provider
	router.HandleFunc("/api/v1/openvpn-overlay/providers/{provider_id}/exits",
		authChain(gateway.HandleListOpenVPNOverlayExits)).Methods(http.MethodGet, http.MethodOptions)

	// Get single exit
	router.HandleFunc("/api/v1/openvpn-overlay/exits/{id:[0-9]+}",
		authChain(gateway.HandleGetOpenVPNOverlayExit)).Methods(http.MethodGet, http.MethodOptions)

	// Create exit
	router.HandleFunc("/api/v1/openvpn-overlay/exits",
		authChain(gateway.HandleCreateOpenVPNOverlayExit)).Methods(http.MethodPost, http.MethodOptions)

	// Update exit
	router.HandleFunc("/api/v1/openvpn-overlay/exits/{id:[0-9]+}",
		authChain(gateway.HandleUpdateOpenVPNOverlayExit)).Methods(http.MethodPut, http.MethodOptions)

	// Delete exit
	router.HandleFunc("/api/v1/openvpn-overlay/exits/{id:[0-9]+}",
		authChain(gateway.HandleDeleteOpenVPNOverlayExit)).Methods(http.MethodDelete, http.MethodOptions)

	// Activate exit (start OpenVPN connection via agent)
	router.HandleFunc("/api/v1/openvpn-overlay/exits/{id}/activate",
		authChain(gateway.HandleActivateOpenVPNOverlayExit)).Methods(http.MethodPost, http.MethodOptions)

	// Deactivate exit (stop OpenVPN connection via agent)
	router.HandleFunc("/api/v1/openvpn-overlay/exits/{id}/deactivate",
		authChain(gateway.HandleDeactivateOpenVPNOverlayExit)).Methods(http.MethodPost, http.MethodOptions)

	// Get real-time exit status from agent
	router.HandleFunc("/api/v1/openvpn-overlay/exits/{id}/status",
		authChain(gateway.HandleGetOpenVPNOverlayExitStatus)).Methods(http.MethodGet, http.MethodOptions)

	// Rename exit (includes namespace rename via agent)
	router.HandleFunc("/api/v1/openvpn-overlay/exits/{id}/rename",
		authChain(gateway.HandleRenameOpenVPNOverlayExit)).Methods(http.MethodPut, http.MethodOptions)
}

// registerOpenVPNOverlayExitTemplateRoutes registers exit template management endpoints
func registerOpenVPNOverlayExitTemplateRoutes(
	router *mux.Router,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	authChain := createAuthChain(authMiddleware)

	// List all templates (optionally filter by provider_id query param)
	router.HandleFunc("/api/v1/openvpn-overlay/exit-templates",
		authChain(gateway.HandleListOpenVPNOverlayExitTemplates)).Methods(http.MethodGet, http.MethodOptions)

	// List templates for a specific provider
	router.HandleFunc("/api/v1/openvpn-overlay/providers/{provider_id}/templates",
		authChain(gateway.HandleListOpenVPNOverlayExitTemplatesByProvider)).Methods(http.MethodGet, http.MethodOptions)

	// Get single template
	router.HandleFunc("/api/v1/openvpn-overlay/exit-templates/{id}",
		authChain(gateway.HandleGetOpenVPNOverlayExitTemplate)).Methods(http.MethodGet, http.MethodOptions)

	// Create template
	router.HandleFunc("/api/v1/openvpn-overlay/exit-templates",
		authChain(gateway.HandleCreateOpenVPNOverlayExitTemplate)).Methods(http.MethodPost, http.MethodOptions)

	// Update template
	router.HandleFunc("/api/v1/openvpn-overlay/exit-templates/{id}",
		authChain(gateway.HandleUpdateOpenVPNOverlayExitTemplate)).Methods(http.MethodPut, http.MethodOptions)

	// Delete template
	router.HandleFunc("/api/v1/openvpn-overlay/exit-templates/{id}",
		authChain(gateway.HandleDeleteOpenVPNOverlayExitTemplate)).Methods(http.MethodDelete, http.MethodOptions)
}
