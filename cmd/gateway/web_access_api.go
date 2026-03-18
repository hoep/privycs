package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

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

	status := checkResourceHealth(res)
	if err := h.repo.UpdateHealthStatus(r.Context(), id, status); err != nil {
		log.Printf("[WebAccess] Failed to update health status for resource %d: %v", id, err)
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"health_status": status,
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

// HandleDeleteDomain deletes a domain
func (h *WebAccessAPIHandler) HandleDeleteDomain(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid domain ID")
		return
	}

	if err := h.repo.DeleteDomain(r.Context(), id); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to delete domain: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Domain deleted",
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

	certPath, keyPath, expiry, err := generateWildcardCert(domain.BaseDomain)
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
		log.Printf("[WebAccess] Failed to generate nginx config for %s: %v", domain.BaseDomain, err)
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

// --- Helpers ---

func (h *WebAccessAPIHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("[WebAccess] Failed to encode JSON: %v", err)
	}
}

func (h *WebAccessAPIHandler) sendError(w http.ResponseWriter, status int, message string) {
	h.sendJSON(w, status, map[string]interface{}{
		"success": false,
		"error":   message,
	})
}
