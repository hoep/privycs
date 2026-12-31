package main

import (
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// TOTPIntegration handles TOTP API integration with the Gateway
type TOTPIntegration struct {
	totpApi *TOTPApi
}

// NewTOTPIntegration creates a new TOTP integration instance
func NewTOTPIntegration(gateway *Gateway) *TOTPIntegration {
	totpApi := NewTOTPApi(func() *sql.DB {
		if gateway.connectionPool != nil {
			return gateway.connectionPool.GetDB()
		}
		if gateway.dbManager != nil {
			return gateway.dbManager.GetDB()
		}
		return nil
	}, gateway)

	return &TOTPIntegration{
		totpApi: totpApi,
	}
}

// RegisterTOTPRoutes registers TOTP API routes with the main gateway router
func (ti *TOTPIntegration) RegisterTOTPRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	logger.Info("Registering TOTP MFA API endpoints...")

	// TOTP Setup Routes (require authentication)
	router.HandleFunc("/api/v1/user/mfa/totp/setup",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(authMiddleware.SessionOnly(ti.totpApi.SetupTOTP)))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/verify",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(authMiddleware.SessionOnly(ti.totpApi.VerifyTOTP)))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/disable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(authMiddleware.SessionOnly(ti.totpApi.DisableTOTP)))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(ti.totpApi.GetTOTPStatus))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/backup-codes",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(authMiddleware.SessionOnly(ti.totpApi.GetBackupCodes)))))).Methods("GET", "POST", "OPTIONS")

	// TOTP Challenge Routes (public during login flow)
	router.HandleFunc("/api/v1/auth/mfa/totp",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.AuthRateLimitMiddleware(ti.totpApi.TOTPChallenge))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/mfa/backup-code",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.AuthRateLimitMiddleware(ti.totpApi.BackupCodeChallenge))))).Methods("POST", "OPTIONS")

	logger.Info("TOTP MFA API endpoints registered successfully")
}
