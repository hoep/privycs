package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEB PKI API - Trust Package Downloads & CA Status
// ============================================================================
//
// Endpoints for downloading platform-specific CA trust installers and
// checking the Web CA status.
//
// ENDPOINTS:
// GET /api/v1/settings/dns/trust-package/ios      -> .mobileconfig (signed)
// GET /api/v1/settings/dns/trust-package/windows   -> .cmd (PowerShell polyglot)
// GET /api/v1/settings/dns/trust-package/linux     -> .sh (bash script)
// GET /api/v1/settings/dns/trust-package/android   -> .crt (DER-encoded)
// GET /api/v1/settings/dns/trust-package/ca.pem    -> CA cert in PEM format
// GET /api/v1/settings/dns/web-ca/status           -> CA info (admin only)

// WebPKIAPIHandler handles Web PKI API requests
type WebPKIAPIHandler struct {
	getDB func() *sql.DB
}

// NewWebPKIAPIHandler creates a new handler
func NewWebPKIAPIHandler(getDB func() *sql.DB) *WebPKIAPIHandler {
	return &WebPKIAPIHandler{getDB: getDB}
}

// RegisterWebPKIRoutes registers the Web PKI API routes
func RegisterWebPKIRoutes(router *mux.Router, getDB func() *sql.DB, authMiddleware *AuthMiddleware) {
	handler := NewWebPKIAPIHandler(getDB)

	// Trust package downloads - require authentication
	platforms := []string{"ios", "windows", "linux", "android", "ca.pem"}
	for _, p := range platforms {
		platform := p
		router.HandleFunc("/api/v1/settings/dns/trust-package/"+platform,
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(func(w http.ResponseWriter, r *http.Request) {
							handler.HandleTrustPackageDownload(w, r, platform)
						}))))).Methods("GET", "OPTIONS")
	}

	// Web CA status - admin only
	router.HandleFunc("/api/v1/settings/dns/web-ca/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleWebCAStatus))))).Methods("GET", "OPTIONS")
}

// HandleTrustPackageDownload generates and returns a platform-specific trust package
func (h *WebPKIAPIHandler) HandleTrustPackageDownload(w http.ResponseWriter, r *http.Request, platform string) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	db := h.getDB()

	// Get or create Web CA
	ca, err := GetOrCreateWebCA(ctx, db)
	if err != nil {
		logger.Error("Web PKI: failed to get/create CA for trust package: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate trust package", nil)
		return
	}

	// Get domain suffixes
	settings, err := GetGlobalDNSSettings(ctx, db)
	if err != nil {
		logger.Error("Web PKI: failed to get DNS settings for trust package: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate trust package", nil)
		return
	}

	suffixes := settings.DomainSuffixes
	if len(suffixes) == 0 {
		suffixes = []string{settings.DomainSuffix}
	}

	var data []byte
	var contentType, filename string

	switch platform {
	case "ios":
		data, err = GenerateIOSTrustPackage(ca, suffixes)
		contentType = "application/x-apple-aspen-config"
		filename = "privycs-dns-trust.mobileconfig"

	case "windows":
		data, err = GenerateWindowsTrustPackage(ca, suffixes)
		contentType = "application/octet-stream"
		filename = "privycs-dns-trust.cmd"

	case "linux":
		data, err = GenerateLinuxTrustPackage(ca, suffixes)
		contentType = "application/x-sh"
		filename = "privycs-dns-trust.sh"

	case "android":
		data, err = GenerateAndroidTrustPackage(ca)
		contentType = "application/x-x509-ca-cert"
		filename = "privycs-web-ca.crt"

	case "ca.pem":
		data = []byte(ca.CACertPEM)
		contentType = "application/x-pem-file"
		filename = "privycs-web-ca.pem"

	default:
		respondWithError(w, http.StatusBadRequest, "Unknown platform", nil)
		return
	}

	if err != nil {
		logger.Error("Web PKI: failed to generate %s trust package: %v", platform, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate trust package", nil)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	_, _ = w.Write(data)

	logger.Info("Web PKI: served %s trust package (%d bytes)", platform, len(data))
}

// HandleWebCAStatus returns the current Web CA status
func (h *WebPKIAPIHandler) HandleWebCAStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	ca, err := GetWebCA(ctx, h.getDB())
	if err != nil {
		logger.Error("Web PKI: failed to get CA status: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "Failed to retrieve Web CA status",
		})
		return
	}

	if ca == nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   true,
			"ca_exists": false,
			"message":   "No Web CA exists yet. It will be created when you save DNS settings.",
		})
		return
	}

	// Get certificate count
	certs, err := GetAllWebCertificates(ctx, h.getDB())
	if err != nil {
		certs = nil
	}

	certInfos := make([]map[string]interface{}, 0, len(certs))
	for _, c := range certs {
		certInfos = append(certInfos, map[string]interface{}{
			"domain_suffix": c.DomainSuffix,
			"is_wildcard":   c.IsWildcard,
			"created_at":    c.CreatedAt,
			"expires_at":    c.ExpiresAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"ca_exists": true,
		"ca": map[string]interface{}{
			"common_name":        ca.CommonName,
			"key_type":           ca.KeyType,
			"created_at":         ca.CreatedAt,
			"expires_at":         ca.ExpiresAt,
			"fingerprint_sha256": ca.FingerprintSHA256,
			"serial_counter":     ca.SerialCounter,
		},
		"certificates": certInfos,
	})
}
