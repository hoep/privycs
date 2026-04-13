package main

import (
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// registerMigrationRoutes registers interface migration API endpoints
func (g *Gateway) registerMigrationRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/admin/migrate/preview",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleMigrationPreview))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/admin/migrate/execute",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleMigrationExecute))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/admin/migrate/jobs",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleMigrationJobs))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/admin/migrate/jobs/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleMigrationJobStatus))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/admin/migrate/jobs/{id}/rollback",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleMigrationRollback))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/admin/migrate/jobs/{id}/redeploy",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleMigrationRedeploy))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/admin/migrate/jobs/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleMigrationCancel))).Methods("DELETE", "OPTIONS")

	logger.Info("Interface migration API endpoints registered")
}
