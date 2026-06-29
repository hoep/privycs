package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
)

// ConfigureAutoRenewal configures automatic SSL certificate renewal

func (h *SSLAPIHandler) ConfigureAutoRenewal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domain   string `json:"domain"`
		Enabled  bool   `json:"enabled"`
		Schedule string `json:"schedule,omitempty"` // cron schedule, default: "0 2 * * *" (2 AM daily)
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Domain == "" {
		respondWithError(w, http.StatusBadRequest, "Domain is required", nil)
		return
	}

	// Default schedule: 2 AM daily
	if req.Schedule == "" {
		req.Schedule = "0 2 * * *"
	}

	response := map[string]interface{}{
		"success": false,
		"message": "",
	}

	if req.Enabled {
		// Enable auto-renewal by adding cron job
		if err := h.addAutoRenewalCronJob(req.Domain, req.Schedule); err != nil {
			response["message"] = fmt.Sprintf("Failed to enable auto-renewal: %s", err.Error())
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			h.respondJSON(w, response)
			return
		}
		response["message"] = "Auto-renewal enabled successfully"
		h.logEvent(req.Domain, "auto_renewal_enabled", "info", "Auto-renewal configured", map[string]interface{}{
			"schedule": req.Schedule,
		})
	} else {
		// Disable auto-renewal by removing cron job
		if err := h.removeAutoRenewalCronJob(req.Domain); err != nil {
			response["message"] = fmt.Sprintf("Failed to disable auto-renewal: %s", err.Error())
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			h.respondJSON(w, response)
			return
		}
		response["message"] = "Auto-renewal disabled successfully"
		h.logEvent(req.Domain, "auto_renewal_disabled", "info", "Auto-renewal disabled", nil)
	}

	response["success"] = true
	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, response)
}

// GetAutoRenewalStatus returns the current auto-renewal configuration
func (h *SSLAPIHandler) GetAutoRenewalStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	if domain == "" {
		respondWithError(w, http.StatusBadRequest, "Domain is required", nil)
		return
	}

	enabled, schedule, err := h.checkAutoRenewalStatus(domain)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to check auto-renewal status", err)
		return
	}

	response := map[string]interface{}{
		"success":  true,
		"enabled":  enabled,
		"schedule": schedule,
		"domain":   domain,
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, response)
}

// addAutoRenewalCronJob adds a cron job for SSL auto-renewal
func (h *SSLAPIHandler) addAutoRenewalCronJob(domain, schedule string) error {
	// Create cron entry for the specific domain
	cronEntry := fmt.Sprintf("%s %s %s", schedule, filepath.Join(privycsBasePath(), "scripts", "ssl", "auto-renew.sh"), domain)
	cronComment := fmt.Sprintf("# Privycs SSL Auto-Renewal for %s", domain)

	// Read current crontab
	cmd := exec.Command("crontab", "-l")
	output, err := cmd.Output()
	if err != nil {
		// If no crontab exists, create empty one
		output = []byte("")
	}

	currentCrontab := string(output)

	// Check if entry already exists
	if strings.Contains(currentCrontab, fmt.Sprintf("auto-renew.sh %s", domain)) {
		return fmt.Errorf("auto-renewal already configured for domain %s", domain)
	}

	// Add new cron entry
	newCrontab := currentCrontab
	if newCrontab != "" && !strings.HasSuffix(newCrontab, "\n") {
		newCrontab += "\n"
	}
	newCrontab += cronComment + "\n"
	newCrontab += cronEntry + "\n"

	// Write updated crontab
	cmd = exec.Command("crontab", "-")
	cmd.Stdin = strings.NewReader(newCrontab)
	return cmd.Run()
}

// removeAutoRenewalCronJob removes the cron job for SSL auto-renewal
func (h *SSLAPIHandler) removeAutoRenewalCronJob(domain string) error {
	// Read current crontab
	cmd := exec.Command("crontab", "-l")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("no crontab found")
	}

	currentCrontab := string(output)
	lines := strings.Split(currentCrontab, "\n")

	// Filter out lines related to this domain
	var filteredLines []string
	skipNext := false

	for _, line := range lines {
		if strings.Contains(line, fmt.Sprintf("# Privycs SSL Auto-Renewal for %s", domain)) {
			skipNext = true
			continue
		}
		if skipNext && strings.Contains(line, fmt.Sprintf("auto-renew.sh %s", domain)) {
			skipNext = false
			continue
		}
		if line != "" {
			filteredLines = append(filteredLines, line)
		}
	}

	// Write updated crontab
	newCrontab := strings.Join(filteredLines, "\n")
	if newCrontab != "" {
		newCrontab += "\n"
	}

	cmd = exec.Command("crontab", "-")
	cmd.Stdin = strings.NewReader(newCrontab)
	return cmd.Run()
}

// checkAutoRenewalStatus checks if auto-renewal is configured for a domain
func (h *SSLAPIHandler) checkAutoRenewalStatus(domain string) (bool, string, error) {
	cmd := exec.Command("crontab", "-l")
	output, err := cmd.Output()
	if err != nil {
		return false, "", nil // No crontab means not enabled
	}

	currentCrontab := string(output)
	lines := strings.Split(currentCrontab, "\n")

	for _, line := range lines {
		if strings.Contains(line, fmt.Sprintf("auto-renew.sh %s", domain)) {
			// Extract schedule from cron line
			parts := strings.Fields(line)
			if len(parts) >= 5 {
				schedule := strings.Join(parts[:5], " ")
				return true, schedule, nil
			}
		}
	}

	return false, "", nil
}
