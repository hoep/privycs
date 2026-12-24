package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// registerCrowdSecRoutes registers CrowdSec API endpoints
func (g *Gateway) registerCrowdSecRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// ========================================================================
	// AGENT-FACING ENDPOINTS (Agent → Gateway)
	// ========================================================================

	// Agent reports CrowdSec metrics (every 5 minutes)
	router.HandleFunc("/api/v1/agent/{agent_id}/crowdsec/metrics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleReportCrowdSecMetrics))))).Methods("POST", "OPTIONS")

	// Agent reports CrowdSec alert
	router.HandleFunc("/api/v1/agent/{agent_id}/crowdsec/alert",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleReportCrowdSecAlert))))).Methods("POST", "OPTIONS")

	// Agent reports new CrowdSec decision (auto-detected)
	router.HandleFunc("/api/v1/agent/{agent_id}/crowdsec/decision",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleReportCrowdSecDecision))))).Methods("POST", "OPTIONS")

	// ========================================================================
	// ADMIN ENDPOINTS (UI → Gateway)
	// ========================================================================

	// Get CrowdSec status (installed, mode, service running)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCrowdSecStatus))))).Methods("GET", "OPTIONS")

	// Get active CrowdSec decisions (blocked IPs) - with gzip compression for large responses
	router.Handle("/api/v1/admin/agent/{agent_id}/crowdsec/decisions",
		GzipMiddleware(
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(g.handleGetCrowdSecDecisions)))))).Methods("GET", "OPTIONS")

	// Get CrowdSec alerts (security events)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/alerts",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCrowdSecAlerts))))).Methods("GET", "OPTIONS")

	// Get CrowdSec metrics history (time-series data) - PER AGENT
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/metrics/history",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCrowdSecMetricsHistory))))).Methods("GET", "OPTIONS")

	// Get CrowdSec decisions history (time-series COUNT from crowdsec_decisions table) - ALL AGENTS
	// Query params: range (1h, 1d, 1W, etc.), origin (crowdsec, suricata, or empty for all)
	router.HandleFunc("/api/v1/admin/crowdsec/decisions/history",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetDecisionsHistory))))).Methods("GET", "OPTIONS")

	// Bans in force of all sites: one page, the counts, how many of the
	// attackers seen by Suricata were banned, and where they come from.
	for path, handler := range map[string]http.HandlerFunc{
		"/api/v1/admin/crowdsec/bans":          g.handleListBans,
		"/api/v1/admin/crowdsec/bans/summary":  g.handleBanSummary,
		"/api/v1/admin/crowdsec/bans/coverage": g.handleAttackerCoverage,
		"/api/v1/admin/security/recent-alerts": g.handleRecentAlertCount,
		"/api/v1/admin/security/attack-map":    g.handleAttackMap,
		"/api/v1/admin/security/alert-feed":    g.handleAlertFeed,
	} {
		router.HandleFunc(path,
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(handler))))).Methods("GET", "OPTIONS")
	}

	// Unified persistent security events (ALL agents, ALL sources: Suricata +
	// CrowdSec alerts/decisions + system security audit events) for the
	// dashboard Security Events card. Query params: range (1h/24h/7d/30d/90d),
	// limit. Gzip-compressed for large feeds.
	router.Handle("/api/v1/admin/security-events",
		GzipMiddleware(
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(g.handleGetUnifiedSecurityEvents)))))).Methods("GET", "OPTIONS")

	// Get CrowdSec statistics (aggregated data)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/statistics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCrowdSecStatistics))))).Methods("GET", "OPTIONS")

	// Get lightweight alert count statistics (COUNT-only query, optimized for metrics)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/alert-statistics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCrowdSecAlertStatistics))))).Methods("GET", "OPTIONS")

	// Get lightweight decision count statistics (COUNT-only query, optimized for metrics)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/decision-statistics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCrowdSecDecisionStatistics))))).Methods("GET", "OPTIONS")

	// Manually block an IP address
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/block",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleBlockIP))))).Methods("POST", "OPTIONS")

	// Manually unblock an IP address
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/unblock",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleUnblockIP))))).Methods("POST", "OPTIONS")

	// ========================================================================
	// SERVICE MANAGEMENT ENDPOINTS
	// ========================================================================

	// Start CrowdSec service
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/service/start",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_service_started"}, g.handleCrowdSecServiceStart)))))).Methods("POST", "OPTIONS")

	// Stop CrowdSec service
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/service/stop",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_service_stopped"}, g.handleCrowdSecServiceStop)))))).Methods("POST", "OPTIONS")

	// Restart CrowdSec service
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/service/restart",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_service_restarted"}, g.handleCrowdSecServiceRestart)))))).Methods("POST", "OPTIONS")

	// Enable CrowdSec service (start on boot)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/service/enable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_service_enabled"}, g.handleCrowdSecServiceEnable)))))).Methods("POST", "OPTIONS")

	// Disable CrowdSec service (do not start on boot)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/service/disable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_service_disabled"}, g.handleCrowdSecServiceDisable)))))).Methods("POST", "OPTIONS")

	// Deploy CrowdSec (install and configure)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/deploy",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_deployed"}, g.handleCrowdSecDeploy)))))).Methods("POST", "OPTIONS")

	// ========================================================================
	// CROWDSEC SETTINGS ENDPOINTS
	// ========================================================================

	// Get CrowdSec settings (ban duration, progressive ban, etc.)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCrowdSecSettings))))).Methods("GET", "OPTIONS")

	// Update CrowdSec settings
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_settings_updated", before: g.handleGetCrowdSecSettings}, g.handleUpdateCrowdSecSettings)))))).Methods("PUT", "OPTIONS")

	// ========================================================================
	// CROWDSEC UPDATE MANAGEMENT ENDPOINTS
	// ========================================================================

	// Check for CrowdSec updates
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/check-update",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleCrowdSecCheckUpdate))))).Methods("POST", "OPTIONS")

	// Perform CrowdSec update
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/crowdsec/update",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_crowdsec_updated"}, g.handleCrowdSecPerformUpdate)))))).Methods("POST", "OPTIONS")

	// Get top threat categories (supports ?source=consolidated|crowdsec|suricata)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/taxonomy/top-categories",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetTopCategories))))).Methods("GET", "OPTIONS")
}
