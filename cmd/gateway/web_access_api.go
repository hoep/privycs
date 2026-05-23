package main

import (
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// WebAccessAPIHandler handles REST API endpoints for web access resources
type WebAccessAPIHandler struct {
	repo    *WebAccessRepository
	gateway *Gateway
}

// NewWebAccessAPIHandler creates a new handler
func NewWebAccessAPIHandler(gateway *Gateway, repo *WebAccessRepository) *WebAccessAPIHandler {
	return &WebAccessAPIHandler{
		repo:    repo,
		gateway: gateway,
	}
}

// --- Resource Endpoints ---

// HandleListResources returns all resources with optional filtering
func (h *WebAccessAPIHandler) HandleListResources(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	status := r.URL.Query().Get("status")

	resources, err := h.repo.ListResources(r.Context(), search, status)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list resources: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"resources": resources,
	})
}

// HandleCreateResource creates a new web access resource
func (h *WebAccessAPIHandler) HandleCreateResource(w http.ResponseWriter, r *http.Request) {
	var res WebAccessResource
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if res.Name == "" || res.Subdomain == "" || res.TargetHost == "" || res.DomainID == 0 {
		h.sendError(w, http.StatusBadRequest, "name, subdomain, target_host, and domain_id are required")
		return
	}

	if res.TargetPort == 0 {
		res.TargetPort = 80
	}
	if res.TargetProtocol == "" {
		res.TargetProtocol = "http"
	}
	if res.HealthCheckPath == "" {
		res.HealthCheckPath = "/"
	}

	id, err := h.repo.CreateResource(r.Context(), &res)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to create resource: "+err.Error())
		return
	}

	created, _ := h.repo.GetResource(r.Context(), id)
	h.sendJSON(w, http.StatusCreated, map[string]interface{}{
		"success":  true,
		"resource": created,
	})
}

// HandleGetResource returns a single resource
func (h *WebAccessAPIHandler) HandleGetResource(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid resource ID")
		return
	}

	res, err := h.repo.GetResource(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Resource not found")
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"resource": res,
	})
}

// HandleUpdateResource updates an existing resource
func (h *WebAccessAPIHandler) HandleUpdateResource(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid resource ID")
		return
	}

	var res WebAccessResource
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if err := h.repo.UpdateResource(r.Context(), id, &res); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to update resource: "+err.Error())
		return
	}

	updated, _ := h.repo.GetResource(r.Context(), id)
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"resource": updated,
	})
}

// HandleDeleteResource deletes a resource
func (h *WebAccessAPIHandler) HandleDeleteResource(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid resource ID")
		return
	}

	if err := h.repo.DeleteResource(r.Context(), id); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to delete resource: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Resource deleted",
	})
}

// HandleGetStats returns dashboard statistics
func (h *WebAccessAPIHandler) HandleGetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.GetStats(r.Context())
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get stats: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"stats":   stats,
	})
}

// HandleTriggerHealthCheck triggers a health check for a single resource
func (h *WebAccessAPIHandler) HandleTriggerHealthCheck(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid resource ID")
		return
	}

	res, err := h.repo.GetResource(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Resource not found")
		return
	}

	status, responseMs, errMsg := checkResourceHealthDetailed(res)
	if err := h.repo.UpdateHealthStatus(r.Context(), id, status); err != nil {
		logger.Info("[WebAccess] Failed to update health status for resource %d: %v", id, err)
	}
	// Record in health history
	db := h.gateway.connectionPool.GetDB()
	_, _ = db.ExecContext(r.Context(), `INSERT INTO web_access_health_history (resource_id, status, response_ms, error_message) VALUES ($1, $2, $3, $4)`,
		id, status, responseMs, errMsg)

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"health_status": status,
		"response_ms":   responseMs,
	})
}

// --- Domain Endpoints ---

// HandleListDomains returns all web access domains
func (h *WebAccessAPIHandler) HandleListDomains(w http.ResponseWriter, r *http.Request) {
	domains, err := h.repo.ListDomains(r.Context())
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list domains: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"domains": domains,
	})
}

// HandleCreateDomain creates a new domain
func (h *WebAccessAPIHandler) HandleCreateDomain(w http.ResponseWriter, r *http.Request) {
	var d WebAccessDomain
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if d.BaseDomain == "" {
		h.sendError(w, http.StatusBadRequest, "base_domain is required")
		return
	}

	id, err := h.repo.CreateDomain(r.Context(), &d)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to create domain: "+err.Error())
		return
	}

	created, _ := h.repo.GetDomain(r.Context(), id)
	h.sendJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"domain":  created,
	})
}

// HandleUpdateDomain updates a domain
func (h *WebAccessAPIHandler) HandleUpdateDomain(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid domain ID")
		return
	}

	var d WebAccessDomain
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if err := h.repo.UpdateDomain(r.Context(), id, &d); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to update domain: "+err.Error())
		return
	}

	updated, _ := h.repo.GetDomain(r.Context(), id)
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"domain":  updated,
	})
}

// HandleDeleteDomain deletes a domain and removes its DNS records from Cloudflare
func (h *WebAccessAPIHandler) HandleDeleteDomain(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid domain ID")
		return
	}

	// Get domain before deletion (need base_domain for DNS cleanup)
	domain, err := h.repo.GetDomain(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Domain not found")
		return
	}

	// Auto-remove DNS records from Cloudflare (best-effort, don't block delete on failure)
	dnsRemoved := 0
	db := h.gateway.connectionPool.GetDB()
	if mgr, mgrErr := NewCloudflareDNSManager(db, domain.BaseDomain); mgrErr == nil {
		removed, removeErr := mgr.RemoveWildcardDNS(r.Context(), domain.BaseDomain)
		if removeErr != nil {
			logger.Info("[WebAccess] Warning: failed to remove DNS for %s: %v", domain.BaseDomain, removeErr)
		} else {
			dnsRemoved = removed
		}
	}

	// Remove nginx config before deleting domain
	_ = removeNginxWebAccessConfig(domain.BaseDomain)

	if err := h.repo.DeleteDomain(r.Context(), id); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to delete domain: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"message":     "Domain deleted",
		"dns_removed": dnsRemoved,
	})
}

// HandleGenerateCert triggers wildcard certificate generation via certbot
func (h *WebAccessAPIHandler) HandleGenerateCert(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid domain ID")
		return
	}

	domain, err := h.repo.GetDomain(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Domain not found")
		return
	}

	certPath, keyPath, expiry, err := generateWildcardCertWithGateway(h.gateway, domain.BaseDomain)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Certificate generation failed: "+err.Error())
		return
	}

	if err := h.repo.UpdateDomainCert(r.Context(), id, certPath, keyPath, expiry); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to store cert paths: "+err.Error())
		return
	}

	// Generate nginx config after successful cert generation
	if err := generateNginxWebAccessConfig(domain.BaseDomain, certPath, keyPath); err != nil {
		logger.Info("[WebAccess] Failed to generate nginx config for %s: %v", domain.BaseDomain, err)
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"message":   "Certificate generated successfully",
		"cert_path": certPath,
		"key_path":  keyPath,
		"expiry":    expiry,
	})
}

// HandleGetCertStatus returns certificate status for a domain
func (h *WebAccessAPIHandler) HandleGetCertStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid domain ID")
		return
	}

	domain, err := h.repo.GetDomain(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Domain not found")
		return
	}

	status := "no_certificate"
	daysRemaining := 0
	if domain.CertExpiry != nil {
		remaining := domain.CertExpiry.Sub(timeNow())
		daysRemaining = int(remaining.Hours() / 24)
		if daysRemaining > 30 {
			status = "valid"
		} else if daysRemaining > 0 {
			status = "expiring_soon"
		} else {
			status = "expired"
		}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":        true,
		"status":         status,
		"cert_path":      domain.WildcardCertPath,
		"key_path":       domain.WildcardKeyPath,
		"expiry":         domain.CertExpiry,
		"days_remaining": daysRemaining,
	})
}

// HandleGetHealthHistory returns health check history for a resource
func (h *WebAccessAPIHandler) HandleGetHealthHistory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid resource ID")
		return
	}

	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, e := strconv.Atoi(l); e == nil && parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}

	db := h.gateway.connectionPool.GetDB()
	rows, err := db.QueryContext(r.Context(), `
		SELECT status, response_ms, COALESCE(error_message, ''), checked_at
		FROM web_access_health_history
		WHERE resource_id = $1
		ORDER BY checked_at DESC
		LIMIT $2
	`, id, limit)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query health history")
		return
	}
	defer rows.Close()

	type HealthEntry struct {
		Status     string `json:"status"`
		ResponseMs int    `json:"response_ms"`
		Error      string `json:"error,omitempty"`
		CheckedAt  string `json:"checked_at"`
	}

	var entries []HealthEntry
	for rows.Next() {
		var e HealthEntry
		var checkedAt time.Time
		_ = rows.Scan(&e.Status, &e.ResponseMs, &e.Error, &checkedAt)
		e.CheckedAt = checkedAt.Format(time.RFC3339)
		entries = append(entries, e)
	}
	if entries == nil {
		entries = []HealthEntry{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"history": entries,
	})
}

// HandleCheckDNS checks if wildcard DNS records exist in Cloudflare
func (h *WebAccessAPIHandler) HandleCheckDNS(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid domain ID")
		return
	}

	domain, err := h.repo.GetDomain(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Domain not found")
		return
	}

	db := h.gateway.connectionPool.GetDB()
	mgr, err := NewCloudflareDNSManager(db, domain.BaseDomain)
	if err != nil {
		h.sendJSON(w, http.StatusOK, map[string]interface{}{
			"success":    true,
			"dns_status": "unknown",
			"message":    "Cloudflare credentials not configured",
		})
		return
	}

	zoneID, err := mgr.getZoneID(r.Context(), domain.BaseDomain)
	if err != nil {
		h.sendJSON(w, http.StatusOK, map[string]interface{}{
			"success":    true,
			"dns_status": "no_zone",
			"message":    "Cloudflare zone not found",
		})
		return
	}

	recordName := "*." + domain.BaseDomain
	var records []map[string]string

	for _, rtype := range []string{"A", "AAAA"} {
		ids, findErr := mgr.findDNSRecords(r.Context(), zoneID, rtype, recordName)
		if findErr == nil && len(ids) > 0 {
			records = append(records, map[string]string{"type": rtype, "name": recordName})
		}
	}

	status := "not_configured"
	if len(records) > 0 {
		status = "active"
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"dns_status": status,
		"records":    records,
	})
}

// HandleSetupDNS creates wildcard A + AAAA DNS records in Cloudflare for a domain
func (h *WebAccessAPIHandler) HandleSetupDNS(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid domain ID")
		return
	}

	domain, err := h.repo.GetDomain(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Domain not found")
		return
	}

	db := h.gateway.connectionPool.GetDB()
	mgr, err := NewCloudflareDNSManager(db, domain.BaseDomain)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Cloudflare credentials not available: "+err.Error())
		return
	}

	records, err := mgr.SetupWildcardDNS(r.Context(), domain.BaseDomain)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "DNS setup failed: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "DNS records created",
		"records": records,
	})
}

// HandleRemoveDNS removes wildcard DNS records from Cloudflare for a domain
func (h *WebAccessAPIHandler) HandleRemoveDNS(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid domain ID")
		return
	}

	domain, err := h.repo.GetDomain(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Domain not found")
		return
	}

	db := h.gateway.connectionPool.GetDB()
	mgr, err := NewCloudflareDNSManager(db, domain.BaseDomain)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Cloudflare credentials not available: "+err.Error())
		return
	}

	removed, err := mgr.RemoveWildcardDNS(r.Context(), domain.BaseDomain)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "DNS removal failed: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "DNS records removed",
		"removed": removed,
	})
}

// --- Helpers ---

func (h *WebAccessAPIHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Info("[WebAccess] Failed to encode JSON: %v", err)
	}
}

func (h *WebAccessAPIHandler) sendError(w http.ResponseWriter, status int, message string) {
	h.sendJSON(w, status, map[string]interface{}{
		"success": false,
		"error":   message,
	})
}
