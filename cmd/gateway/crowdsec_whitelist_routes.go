package main

import (
	"github.com/gorilla/mux"
)

// ============================================================================
// WHITELIST ROUTES REGISTRATION
// ============================================================================

// registerWhitelistRoutes registers all whitelist management HTTP routes
func (g *Gateway) registerWhitelistRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// ========================================================================
	// ADMIN ENDPOINTS (UI → Gateway)
	// ========================================================================

	// Get whitelist entries for agent
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/whitelist",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetWhitelistEntries))))).Methods("GET", "OPTIONS")

	// Add new whitelist entry
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/whitelist",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_whitelist_added"}, g.handleAddWhitelistEntry)))))).Methods("POST", "OPTIONS")

	// Update whitelist entry
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/whitelist/{entry_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_whitelist_updated"}, g.handleUpdateWhitelistEntry)))))).Methods("PUT", "OPTIONS")

	// Delete whitelist entry
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/whitelist/{entry_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_whitelist_deleted"}, g.handleDeleteWhitelistEntry)))))).Methods("DELETE", "OPTIONS")

	// Trigger whitelist sync (simplified - fire-and-forget)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/whitelist/sync",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_whitelist_synced"}, g.handleTriggerWhitelistSync)))))).Methods("POST", "OPTIONS")
}
