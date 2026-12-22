package main

import (
	"database/sql"

	"github.com/gorilla/mux"
)

// =============================================================================
// LOG ROTATION API ROUTES REGISTRATION
// =============================================================================
//
// Registers Log Rotation configuration API endpoints with the router.
// All endpoints require admin authentication.
//
// ENDPOINTS:
// GET    /api/v1/sites/{agent_id}/log-rotation        - Get config
// PUT    /api/v1/sites/{agent_id}/log-rotation        - Update config
// DELETE /api/v1/sites/{agent_id}/log-rotation        - Delete config
// POST   /api/v1/sites/{agent_id}/log-rotation/sync   - Trigger sync
// GET    /api/v1/sites/{agent_id}/log-rotation/status - Get status

// RegisterLogRotationAPIRoutes registers all log rotation API routes
func RegisterLogRotationAPIRoutes(router *mux.Router, getDB func() *sql.DB, authMiddleware *AuthMiddleware, gateway *Gateway) {
	handler := NewLogRotationAPIHandler(getDB, gateway)

	// GET /api/v1/sites/{agent_id}/log-rotation
	router.HandleFunc("/api/v1/sites/{agent_id}/log-rotation",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleGetLogRotationConfig))))).Methods("GET", "OPTIONS")

	// PUT /api/v1/sites/{agent_id}/log-rotation
	router.HandleFunc("/api/v1/sites/{agent_id}/log-rotation",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(gateway.auditSiteChange(siteAuditOptions{action: "site_log_rotation_updated", before: handler.HandleGetLogRotationConfig}, handler.HandleUpdateLogRotationConfig)))))).Methods("PUT", "OPTIONS")

	// DELETE /api/v1/sites/{agent_id}/log-rotation
	router.HandleFunc("/api/v1/sites/{agent_id}/log-rotation",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(gateway.auditSiteChange(siteAuditOptions{action: "site_log_rotation_deleted", before: handler.HandleGetLogRotationConfig}, handler.HandleDeleteLogRotationConfig)))))).Methods("DELETE", "OPTIONS")

	// POST /api/v1/sites/{agent_id}/log-rotation/sync
	router.HandleFunc("/api/v1/sites/{agent_id}/log-rotation/sync",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(gateway.auditSiteChange(siteAuditOptions{action: "site_log_rotation_synced"}, handler.HandleSyncLogRotationConfig)))))).Methods("POST", "OPTIONS")

	// GET /api/v1/sites/{agent_id}/log-rotation/status
	router.HandleFunc("/api/v1/sites/{agent_id}/log-rotation/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleGetLogRotationStatus))))).Methods("GET", "OPTIONS")
}
