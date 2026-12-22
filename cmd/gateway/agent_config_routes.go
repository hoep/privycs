package main

import (
	"github.com/gorilla/mux"
)

// registerAgentConfigRoutes registers agent configuration API endpoints
func (g *Gateway) registerAgentConfigRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// ========================================================================
	// AGENT-FACING ENDPOINTS (Agent → Gateway)
	// ========================================================================

	// Agent fetches desired configuration for a module
	router.HandleFunc("/api/v1/agent/{agent_id}/desired-state/{module}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetDesiredState))))).Methods("GET", "OPTIONS")

	// Agent reports actual state after applying configuration
	router.HandleFunc("/api/v1/agent/{agent_id}/actual-state/{module}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleReportActualState))))).Methods("POST", "OPTIONS")

	// Agent reports detected configuration drift
	router.HandleFunc("/api/v1/agent/{agent_id}/drift",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleReportDrift))))).Methods("POST", "OPTIONS")

	// Agent reports public endpoints (IPv4, IPv6, FQDN) - self-detection
	// Admin only: agents report over their authenticated WebSocket
	// (public_endpoints_report). Without auth anyone could set the endpoint
	// that client configurations point to.
	router.HandleFunc("/api/v1/agent/{agent_id}/endpoints",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleAgentReportPublicEndpoints))))).Methods("POST", "OPTIONS")

	// ========================================================================
	// ADMIN ENDPOINTS (UI → Gateway)
	// ========================================================================

	// List all agents with configuration status
	router.HandleFunc("/api/v1/admin/agents",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleListAgents))))).Methods("GET", "OPTIONS")

	// List connected browser (dashboard) WebSocket clients receiving live updates
	router.HandleFunc("/api/v1/admin/dashboard-clients",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleListDashboardClients))))).Methods("GET", "OPTIONS")

	// Decommission an agent (graceful retire: stop managing, mark decommissioned)
	router.HandleFunc("/api/v1/admin/agents/{agent_id}/decommission",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_decommissioned"}, g.handleDecommissionAgent)))))).Methods("POST", "OPTIONS")

	// Delete an agent permanently (409 while it still owns VPN interfaces)
	router.HandleFunc("/api/v1/admin/agents/{agent_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_deleted"}, g.handleDeleteAgent)))))).Methods("DELETE", "OPTIONS")

	// Get full configuration for specific agent
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetAgentConfig))))).Methods("GET", "OPTIONS")

	// Update agent configuration for specific module
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/config/{module}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_config_module_updated"}, g.handleUpdateAgentConfig)))))).Methods("POST", "OPTIONS")

	// Get unresolved drift items for agent
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/drift",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetAgentDrift))))).Methods("GET", "OPTIONS")

	// Resolve a drift item
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/drift/{drift_id}/resolve",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_drift_resolved"}, g.handleResolveDrift)))))).Methods("POST", "OPTIONS")

	// Rollback module configuration to previous version
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/rollback",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_config_rolled_back"}, g.handleRollbackConfig)))))).Methods("POST", "OPTIONS")

	// Update agent public endpoints (IPv4, IPv6, FQDN) - Admin UI
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/endpoints",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_endpoints_updated", before: g.handleGetEndpointConfig}, g.handleUpdatePublicEndpoints)))))).Methods("POST", "OPTIONS")

	// Trigger agent to re-detect public IP - Admin UI
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/endpoints/detect",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_endpoint_detection_started"}, g.handleTriggerIPDetection)))))).Methods("POST", "OPTIONS")

	// Agent self-reporting public endpoints (Agent-facing, no auth required for agents)
	router.HandleFunc("/api/v1/agent/{agent_id}/endpoints",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleAgentReportPublicEndpoints))))).Methods("POST", "OPTIONS")

	// Agent checking endpoint configuration before auto-detection
	router.HandleFunc("/api/v1/agent/{agent_id}/config/endpoint",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetEndpointConfig))))).Methods("GET", "OPTIONS")

	// Get active firewall rules from agent (real-time system state)
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/config/firewall_config/active",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetActiveFirewallRules))))).Methods("GET", "OPTIONS")

	// Remove active firewall rule from agent
	router.HandleFunc("/api/v1/admin/agent/{agent_id}/config/firewall_config/remove_rule",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_firewall_rule_removed"}, g.handleRemoveActiveFirewallRule)))))).Methods("POST", "OPTIONS")

	// Get agent monitoring intervals
	router.HandleFunc("/api/v1/agent/{agent_id}/intervals",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetAgentIntervals))))).Methods("GET", "OPTIONS")

	// Update agent monitoring intervals
	router.HandleFunc("/api/v1/agent/{agent_id}/intervals",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_intervals_updated", before: g.handleGetAgentIntervals}, g.handleUpdateAgentIntervals)))))).Methods("PUT", "OPTIONS")

	// v0.8.3.0: per-agent DNS bypass enforcement (DoT/DoH block via iptables).
	// GET returns mode + primary DNS; PUT updates them and pushes the new
	// system_config to the agent immediately if connected.
	router.HandleFunc("/api/v1/agent/{agent_id}/dns-enforcement",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetAgentDNSEnforcement))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/agent/{agent_id}/dns-enforcement",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_dns_enforcement_updated", before: g.handleGetAgentDNSEnforcement}, g.handleUpdateAgentDNSEnforcement)))))).Methods("PUT", "OPTIONS")

	// Get agent overlay network configuration
	router.HandleFunc("/api/v1/agent/{agent_id}/overlay-config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetAgentOverlayConfig))))).Methods("GET", "OPTIONS")

	// Update agent overlay network configuration
	router.HandleFunc("/api/v1/agent/{agent_id}/overlay-config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.auditSiteChange(siteAuditOptions{action: "site_overlay_config_updated", before: g.handleGetAgentOverlayConfig}, g.handleUpdateAgentOverlayConfig)))))).Methods("PUT", "OPTIONS")
}
