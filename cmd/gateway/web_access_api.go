package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// WebAccessAPIHandler handles REST API endpoints for web access resources
type WebAccessAPIHandler struct {
	repo    *repository.WebAccessRepository
	service *services.WebAccessService
	gateway *Gateway
}

// NewWebAccessAPIHandler creates a new handler
func NewWebAccessAPIHandler(gateway *Gateway, repo *repository.WebAccessRepository) *WebAccessAPIHandler {
	return &WebAccessAPIHandler{
		repo:    repo,
		service: services.NewWebAccessService(repo),
		gateway: gateway,
	}
}

// --- Resource Endpoints ---

// HandleListResources returns all resources with optional filtering
func (h *WebAccessAPIHandler) HandleListResources(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	status := r.URL.Query().Get("status")

	resources, err := h.service.ListResources(r.Context(), search, status)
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
	var res repository.WebAccessResource
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Encrypt the plaintext basic-auth password (if supplied) into the at-rest
	// ciphertext field, then drop the plaintext so it never reaches the DB or a
	// response body.
	if err := h.encryptBasicAuthPassword(&res); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to secure credentials: "+err.Error())
		return
	}

	created, err := h.service.CreateResource(r.Context(), &res)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			h.sendError(w, http.StatusBadRequest, ve.Error())
			return
		}
		h.sendError(w, http.StatusInternalServerError, "Failed to create resource: "+err.Error())
		return
	}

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

	res, err := h.service.GetResource(r.Context(), id)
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

	var res repository.WebAccessResource
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Encrypt a freshly-supplied plaintext password; an empty plaintext leaves
	// BasicAuthPasswordEncrypted empty, which the repo treats as "keep stored".
	if err := h.encryptBasicAuthPassword(&res); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to secure credentials: "+err.Error())
		return
	}

	updated, err := h.service.UpdateResource(r.Context(), id, &res)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			h.sendError(w, http.StatusBadRequest, ve.Error())
			return
		}
		h.sendError(w, http.StatusInternalServerError, "Failed to update resource: "+err.Error())
		return
	}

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

	if err := h.service.DeleteResource(r.Context(), id); err != nil {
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
	stats, err := h.service.GetStats(r.Context())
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
	_ = repository.NewWebAccessHealthSQL(db).InsertHealthHistory(r.Context(), id, status, responseMs, errMsg)

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"health_status": status,
		"response_ms":   responseMs,
	})
}

// --- Domain Endpoints ---

// HandleListDomains returns all web access domains
func (h *WebAccessAPIHandler) HandleListDomains(w http.ResponseWriter, r *http.Request) {
	domains, err := h.service.ListDomains(r.Context())
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list domains: "+err.Error())
		return
	}
	for i := range domains {
		h.refreshDomainCertState(r.Context(), &domains[i])
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"domains": domains,
	})
}

// HandleCreateDomain creates a new domain
func (h *WebAccessAPIHandler) HandleCreateDomain(w http.ResponseWriter, r *http.Request) {
	var d repository.WebAccessDomain
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	d.BaseDomain = strings.ToLower(strings.TrimSpace(d.BaseDomain))
	if err := validateWebAccessBaseDomain(d.BaseDomain); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.service.CreateDomain(r.Context(), &d)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			h.sendError(w, http.StatusBadRequest, ve.Error())
			return
		}
		h.sendError(w, http.StatusInternalServerError, "Failed to create domain: "+err.Error())
		return
	}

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

	var d repository.WebAccessDomain
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	existing, err := h.service.GetDomain(r.Context(), id)
	if err != nil || existing == nil {
		h.sendError(w, http.StatusNotFound, "Domain not found")
		return
	}
	// The certificate, the nginx server block and the DNS records belong to
	// the name; renaming only the row would leave all of them behind.
	if d.BaseDomain != "" && d.BaseDomain != existing.BaseDomain {
		h.sendError(w, http.StatusBadRequest, "A domain cannot be renamed; add the new domain and delete the old one")
		return
	}
	d.BaseDomain = existing.BaseDomain

	// Auto renew is certbot's renewal of the lineage. Change it first; the
	// row only records what certbot will do.
	if d.AutoRenew != existing.AutoRenew && existing.WildcardCertPath != "" {
		lineage, lerr := lineageOf(existing.WildcardCertPath)
		if lerr == nil {
			lerr = setLineageAutoRenew(lineage, d.AutoRenew)
		}
		if lerr != nil {
			h.sendError(w, http.StatusInternalServerError, "Failed to change certificate renewal: "+lerr.Error())
			return
		}
	}

	updated, err := h.service.UpdateDomain(r.Context(), id, &d)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to update domain: "+err.Error())
		return
	}
	h.refreshCache()
	if updated != nil {
		h.refreshDomainCertState(r.Context(), updated)
	}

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
	nginxErr := removeNginxWebAccessConfig(domain.BaseDomain)
	if nginxErr != nil {
		logger.Warning("[WebAccess] Failed to remove nginx config for %s: %v", domain.BaseDomain, nginxErr)
	}

	if err := h.repo.DeleteDomain(r.Context(), id); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to delete domain: "+err.Error())
		return
	}
	// Its resources went with it (ON DELETE CASCADE); stop serving them now,
	// not at the next health-check refresh.
	h.refreshCache()

	resp := map[string]interface{}{
		"success":     true,
		"message":     "Domain deleted",
		"dns_removed": dnsRemoved,
	}
	if nginxErr != nil {
		resp["warning"] = "Domain deleted, but its nginx configuration could not be removed: " + nginxErr.Error()
	}
	h.sendJSON(w, http.StatusOK, resp)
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

	if err := validateWebAccessBaseDomain(domain.BaseDomain); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	certPath, keyPath, expiry, err := generateWildcardCertWithGateway(h.gateway, domain.BaseDomain)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Certificate generation failed: "+err.Error())
		return
	}
	// certbot renews a new lineage by default; honour "auto renew off".
	renewWarning := ""
	if !domain.AutoRenew {
		lineage, lerr := lineageOf(certPath)
		if lerr == nil {
			lerr = setLineageAutoRenew(lineage, false)
		}
		if lerr != nil {
			renewWarning = "Certificate issued, but switching off its renewal failed: " + lerr.Error()
		}
	}

	if err := h.repo.UpdateDomainCert(r.Context(), id, certPath, keyPath, expiry); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to store cert paths: "+err.Error())
		return
	}

	// Generate nginx config after successful cert generation. Without it no
	// resource on this domain is reachable, so a failure must not be reported
	// as success. certbot keeps a certificate that is not yet due, so a retry
	// does not issue a new one.
	if err := generateNginxWebAccessConfig(domain.BaseDomain, certPath, keyPath); err != nil {
		logger.Error("[WebAccess] Failed to generate nginx config for %s: %v", domain.BaseDomain, err)
		h.sendError(w, http.StatusInternalServerError, "Certificate issued, but activating it in nginx failed: "+err.Error())
		return
	}

	resp := map[string]interface{}{
		"success":   true,
		"message":   "Certificate generated successfully",
		"cert_path": certPath,
		"key_path":  keyPath,
		"expiry":    expiry,
	}
	if renewWarning != "" {
		resp["warning"] = renewWarning
	}
	h.sendJSON(w, http.StatusOK, resp)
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
	h.refreshDomainCertState(r.Context(), domain)

	status := "no_certificate"
	daysRemaining := 0
	if domain.CertExpiry != nil {
		remaining := domain.CertExpiry.Sub(timeNow())
		daysRemaining = int(remaining.Hours() / 24)
		switch {
		case daysRemaining > 30:
			status = "valid"
		case daysRemaining > 0:
			status = "expiring_soon"
		default:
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

// refreshCache makes the proxy serve the stored resources and domains now.
func (h *WebAccessAPIHandler) refreshCache() {
	if h.repo != nil {
		h.repo.RefreshCache()
	}
}

// refreshDomainCertState replaces the stored expiry and auto-renew flag with
// what the certificate file and certbot's renewal configuration say, and
// stores a changed expiry. certbot renews on its own, so the stored values
// go stale; a lineage that cannot be read keeps the stored values.
func (h *WebAccessAPIHandler) refreshDomainCertState(ctx context.Context, d *repository.WebAccessDomain) {
	if d.WildcardCertPath == "" {
		return
	}
	if expiry, err := readCertExpiry(d.WildcardCertPath); err == nil {
		if h.repo != nil && (d.CertExpiry == nil || !d.CertExpiry.Equal(expiry)) {
			if uerr := h.repo.UpdateDomainCert(ctx, d.ID, d.WildcardCertPath, d.WildcardKeyPath, expiry); uerr != nil {
				logger.Warning("[WebAccess] Could not store the certificate expiry of %s: %v", d.BaseDomain, uerr)
			}
		}
		d.CertExpiry = &expiry
	} else {
		logger.Warning("[WebAccess] Could not read the certificate of %s: %v", d.BaseDomain, err)
	}
	if lineage, err := lineageOf(d.WildcardCertPath); err == nil {
		if on, rerr := lineageAutoRenew(lineage); rerr == nil {
			d.AutoRenew = on
		}
	}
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
	rows, err := repository.NewWebAccessHealthSQL(db).ListHealthHistoryRows(r.Context(), id, limit)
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
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query health history")
		return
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

// encryptBasicAuthPassword encrypts a plaintext basic-auth password (arriving on
// res.BasicAuthPassword from the form) into res.BasicAuthPasswordEncrypted using
// the project's existing master-key field encryption
// (AgentKeyManager.EncryptKey -- AES-256-GCM, the same helper used for
// ldap_sync bind passwords and IPSec PPK secrets). The plaintext is always
// cleared afterwards so it is never persisted or echoed back. An empty plaintext
// leaves the ciphertext field empty (repo then preserves the stored value).
func (h *WebAccessAPIHandler) encryptBasicAuthPassword(res *repository.WebAccessResource) error {
	plaintext := res.BasicAuthPassword
	res.BasicAuthPassword = "" // never persist or serialise the plaintext
	if plaintext == "" {
		return nil
	}
	if h.gateway == nil || h.gateway.agentKeyManager == nil {
		return errors.New("field encryption unavailable")
	}
	enc, err := h.gateway.agentKeyManager.EncryptKey(plaintext)
	if err != nil {
		return err
	}
	res.BasicAuthPasswordEncrypted = enc
	return nil
}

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
