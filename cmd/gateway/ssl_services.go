package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"os/exec"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/security"
)

// GetServiceStatus returns service deployment status

func (h *SSLAPIHandler) GetServiceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	query := `
		SELECT service_name, service_type, deployment_status, health_status,
		       last_deployed, last_reloaded, health_checked_at
		FROM ssl_service_deployments sd
		JOIN ssl_certificates c ON c.id = sd.certificate_id
		WHERE c.domain = $1
		ORDER BY service_name
	`

	rows, err := h.getDB().QueryContext(r.Context(), query, domain)
	if err != nil {
		logger.Info("Error fetching service status: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var services []map[string]interface{}
	for rows.Next() {
		var service struct {
			Name             string     `json:"name"`
			Type             string     `json:"type"`
			DeploymentStatus string     `json:"deploymentStatus"`
			HealthStatus     string     `json:"healthStatus"`
			LastDeployed     *time.Time `json:"lastDeployed"`
			LastReloaded     *time.Time `json:"lastReloaded"`
			HealthCheckedAt  *time.Time `json:"healthCheckedAt"`
		}

		err := rows.Scan(&service.Name, &service.Type, &service.DeploymentStatus,
			&service.HealthStatus, &service.LastDeployed, &service.LastReloaded,
			&service.HealthCheckedAt)
		if err != nil {
			continue
		}

		services = append(services, map[string]interface{}{
			"name":             service.Name,
			"type":             service.Type,
			"deploymentStatus": service.DeploymentStatus,
			"healthStatus":     service.HealthStatus,
			"lastDeployed":     service.LastDeployed,
			"lastReloaded":     service.LastReloaded,
			"healthCheckedAt":  service.HealthCheckedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, services)
}

// ReloadServices reloads certificates in services
func (h *SSLAPIHandler) ReloadServices(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Services     []string `json:"services"`
		ForceRestart bool     `json:"forceRestart"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	results := []map[string]interface{}{}

	for _, service := range request.Services {
		success := false
		message := ""

		switch service {
		case "gateway":
			// Reload Gateway certificates
			if h.gateway.tlsConfig != nil {
				certFile := h.gateway.config.CertFile
				keyFile := h.gateway.config.KeyFile

				cert, err := tls.LoadX509KeyPair(certFile, keyFile)
				if err == nil {
					h.gateway.tlsConfig.Certificates = []tls.Certificate{cert}
					success = true
					message = "Gateway certificates reloaded"
				} else {
					message = fmt.Sprintf("Failed to reload Gateway: %v", err)
				}
			} else {
				message = "Gateway TLS not configured"
			}

		case "agent":
			// Reload Agent services via systemctl
			// Validate command
			if err := security.ValidateCommand("sudo"); err != nil {
				message = fmt.Sprintf("Command validation failed: %v", err)
				break
			}

			action := "reload"
			if request.ForceRestart {
				action = "restart"
			}

			args := []string{"systemctl", action, "privycs-agent"}
			if err := security.ValidateArguments(args); err != nil {
				message = fmt.Sprintf("Argument validation failed: %v", err)
				break
			}

			cmd := exec.Command("sudo", args...)
			if output, err := cmd.CombinedOutput(); err == nil {
				success = true
				message = "Agent service reloaded"
			} else {
				message = fmt.Sprintf("Failed to reload Agent: %s", output)
			}

		default:
			message = fmt.Sprintf("Unknown service: %s", service)
		}

		results = append(results, map[string]interface{}{
			"service": service,
			"success": success,
			"message": message,
		})

		if success {
			h.logEvent("", "service_reloaded", "info", message, map[string]interface{}{
				"service": service,
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"results": results,
	})
}

// GetAvailableServices returns list of available services
func (h *SSLAPIHandler) GetAvailableServices(w http.ResponseWriter, r *http.Request) {
	services := []map[string]interface{}{
		{
			"id":          "gateway",
			"name":        "Privycs Gateway",
			"description": "Main gateway service",
			"status":      "active",
		},
		{
			"id":          "agent",
			"name":        "Privycs Agent",
			"description": "VPN agent service",
			"status":      "active",
		},
		{
			"id":          "cert-manager",
			"name":        "Certificate Manager",
			"description": "Certificate management service",
			"status":      "active",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, services)
}
