package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

// GetCertificateStatus returns certificate status for a domain
func (h *SSLAPIHandler) GetCertificateStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	helper := &SSLCertificateHelper{}
	certPath := helper.getCertificatePath(domain)

	certInfo, err := helper.parseCertificateFile(certPath)
	if err != nil {
		// No certificate found
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"exists":   false,
			"valid":    false,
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
	json.NewEncoder(w).Encode(response)
}
