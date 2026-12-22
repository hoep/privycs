package main

import (
	"github.com/gorilla/mux"
)

// registerToolsRoutes registers tools-related API endpoints
func (g *Gateway) registerToolsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// M365 Endpoints fetcher - proxy to avoid CORS issues
	router.HandleFunc("/api/v1/tools/m365-endpoints",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleM365Endpoints))))).Methods("GET", "OPTIONS")

	// M365 Endpoints by service
	router.HandleFunc("/api/v1/tools/m365-endpoints/{service}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleM365EndpointsByService))))).Methods("GET", "OPTIONS")

	// AWS IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/aws",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAWSIPRanges))))).Methods("GET", "OPTIONS")

	// AWS IP Ranges by service
	router.HandleFunc("/api/v1/tools/cloud-ips/aws/{service}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAWSIPRangesByService))))).Methods("GET", "OPTIONS")

	// Google Cloud IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/google",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGoogleIPRanges))))).Methods("GET", "OPTIONS")

	// Cloudflare IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/cloudflare",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleCloudflareIPRanges))))).Methods("GET", "OPTIONS")

	// Zoom IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/zoom",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleZoomIPRanges))))).Methods("GET", "OPTIONS")

	// GitHub IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/github",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGitHubIPRanges))))).Methods("GET", "OPTIONS")

	// Netflix IP Ranges (from official geofeed)
	router.HandleFunc("/api/v1/tools/cloud-ips/netflix",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleNetflixIPRanges))))).Methods("GET", "OPTIONS")

	// Akamai CDN IP Ranges (used by Disney+, HBO, etc.)
	router.HandleFunc("/api/v1/tools/cloud-ips/akamai",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAkamaiIPRanges))))).Methods("GET", "OPTIONS")

	// Fastly CDN IP Ranges (used by various streaming)
	router.HandleFunc("/api/v1/tools/cloud-ips/fastly",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleFastlyIPRanges))))).Methods("GET", "OPTIONS")

	// Apple IP Ranges (Apple TV+, iCloud, etc.)
	router.HandleFunc("/api/v1/tools/cloud-ips/apple",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAppleIPRanges))))).Methods("GET", "OPTIONS")

	// Encryption Management
	router.HandleFunc("/api/v1/settings/encryption",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetEncryptionStatus))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/settings/encryption/generate-key",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGenerateKey))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/settings/encryption/master-key",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleChangeMasterKey))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/settings/encryption/re-read-keys",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleReReadKeysFromAgents))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/settings/encryption/backfill",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleEncryptionBackfill))))).Methods("POST", "OPTIONS")

	// MTU Discovery
	router.HandleFunc("/api/v1/tools/mtu-discovery/{agent_id}/start",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleMTUDiscoveryStart))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/tools/mtu-discovery/{agent_id}/recommendations",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleMTURecommendations))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/tools/mtu-discovery/{agent_id}/fix-mtu",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_mtu_fixed"}, g.HandleFixMTU)))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/tools/mtu-discovery/{agent_id}/interfaces",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleMTUDiscoveryInterfaces))))).Methods("GET", "OPTIONS")
}
