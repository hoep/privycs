package main

import (
	"github.com/gorilla/mux"
)

// RegisterWebAccessRoutes registers all web access API endpoints
func (h *WebAccessAPIHandler) RegisterWebAccessRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Resource endpoints (admin only)
	router.HandleFunc("/api/v1/web-access/resources",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleListResources)))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/resources",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleCreateResource)))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/resources/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleGetResource)))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/resources/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleUpdateResource)))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/resources/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleDeleteResource)))).Methods("DELETE", "OPTIONS")

	// Stats endpoint
	router.HandleFunc("/api/v1/web-access/stats",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleGetStats)))).Methods("GET", "OPTIONS")

	// Health check trigger
	router.HandleFunc("/api/v1/web-access/resources/{id:[0-9]+}/health-check",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleTriggerHealthCheck)))).Methods("POST", "OPTIONS")

	// Domain endpoints (admin only)
	router.HandleFunc("/api/v1/web-access/domains",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleListDomains)))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/domains",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleCreateDomain)))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/domains/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleUpdateDomain)))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/domains/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleDeleteDomain)))).Methods("DELETE", "OPTIONS")

	// Certificate management
	router.HandleFunc("/api/v1/web-access/domains/{id:[0-9]+}/generate-cert",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleGenerateCert)))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/domains/{id:[0-9]+}/cert-status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleGetCertStatus)))).Methods("GET", "OPTIONS")

	// Health history
	router.HandleFunc("/api/v1/web-access/resources/{id:[0-9]+}/health-history",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleGetHealthHistory)))).Methods("GET", "OPTIONS")

	// DNS management (Cloudflare wildcard A + AAAA records)
	router.HandleFunc("/api/v1/web-access/domains/{id:[0-9]+}/dns-status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleCheckDNS)))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/domains/{id:[0-9]+}/setup-dns",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleSetupDNS)))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/web-access/domains/{id:[0-9]+}/remove-dns",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RequireAdmin(h.HandleRemoveDNS)))).Methods("DELETE", "OPTIONS")
}
