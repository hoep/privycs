package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

// GetCertificateStatus returns certificate status for a domain

func (h *SSLAPIHandler) GetCertificateStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	helper := &SSLCertificateHelper{}
	// Resolve via wildcard-aware lookup: a subdomain (app.example.com) is served by the
	// "*.example.com" cert whose certbot lineage is named "example.com", so an exact-name
	// miss must fall back to the covering parent lineage before reporting "not found".
	certInfo, certPath, err := helper.parseCertificateForDomain(domain)
	if err != nil {
		// No certificate found
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"exists":   false,
			"valid":    false,
			"isValid":  false, // the frontend reads isValid; keep it consistent with `valid`
			"expires":  nil,
			"daysLeft": 0,
			"issuer":   "",
			"wildcard": false,
			"error":    fmt.Sprintf("Certificate not found: %s", err.Error()),
		})
		return
	}

	// Calculate certificate information using helper
	response := helper.calculateCertificateInfo(certInfo, domain)
	response["certificatePath"] = certPath

	// Update database (placeholder)
	// h.updateCertificateStatus(domain, certInfo, response["daysUntilExpiry"].(int), response["isValid"].(bool))

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, response)
}
