package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

// SubdomainConfig represents subdomain configuration
type SubdomainConfig struct {
	App     string `json:"app"`
	Gateway string `json:"gateway"`
}

// SystemConfig represents system configuration
type SystemConfig struct {
	Hostname         string          `json:"hostname"`
	Domain           string          `json:"domain"`
	ProductionDomain string          `json:"production_domain"`
	Subdomains       SubdomainConfig `json:"subdomains"`
}

// PrivycsConfig represents the main configuration structure
type PrivycsConfig struct {
	Environment  string       `json:"environment"`
	SystemConfig SystemConfig `json:"system_config"`
}

// loadPrivycsConfig loads configuration from privycs.json
func loadPrivycsConfig() (*PrivycsConfig, error) {
	configPath := "/home/privycs/projects/privycs/config/privycs.json"

	data, err := os.ReadFile(configPath)
	if err != nil {
		return &PrivycsConfig{
			SystemConfig: SystemConfig{
				ProductionDomain: "privycs.com",
				Subdomains: SubdomainConfig{
					App:     "app",
					Gateway: "gateway",
				},
			},
		}, nil // Return defaults instead of error
	}

	var config PrivycsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return &PrivycsConfig{
			SystemConfig: SystemConfig{
				ProductionDomain: "privycs.com",
				Subdomains: SubdomainConfig{
					App:     "app",
					Gateway: "gateway",
				},
			},
		}, nil // Return defaults instead of error
	}

	return &config, nil
}

// GetConfiguration retrieves SSL configuration for a domain
func (h *SSLAPIHandler) GetConfiguration(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var config struct {
		ID                int             `json:"id"`
		Domain            string          `json:"domain"`
		Email             string          `json:"email"`
		CertificateType   string          `json:"certificateType"`
		DNSProvider       string          `json:"dnsProvider"`
		DNSCredentials    json.RawMessage `json:"dnsCredentials"`
		AutoRenewal       bool            `json:"autoRenewal"`
		RenewalFrequency  string          `json:"renewalFrequency"`
		RenewalThreshold  int             `json:"renewalThreshold"`
		AutoDeployment    bool            `json:"autoDeployment"`
		DeploymentTargets []string        `json:"deploymentTargets"`
		HotReload         bool            `json:"hotReload"`
		WebhookURL        *string         `json:"webhookUrl"`
		NotificationLevel string          `json:"notificationLevel"`
	}

	query := `
		SELECT id, domain, email, certificate_type, dns_provider, dns_credentials,
		       auto_renewal, renewal_frequency, renewal_threshold, auto_deployment,
		       deployment_targets, hot_reload, webhook_url, notification_level
		FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`

	err := h.db.QueryRow(query, domain).Scan(
		&config.ID, &config.Domain, &config.Email, &config.CertificateType,
		&config.DNSProvider, &config.DNSCredentials, &config.AutoRenewal,
		&config.RenewalFrequency, &config.RenewalThreshold, &config.AutoDeployment,
		&config.DeploymentTargets, &config.HotReload, &config.WebhookURL,
		&config.NotificationLevel,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "Configuration not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Error fetching SSL configuration: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// GetDefaultConfiguration returns the most recent SSL configuration or default values
func (h *SSLAPIHandler) GetDefaultConfiguration(w http.ResponseWriter, r *http.Request) {
	// Simple config structure matching frontend expectations
	var config struct {
		Domain          string `json:"domain"`
		Email           string `json:"email"`
		DNSProvider     string `json:"dnsProvider"`
		APIToken        string `json:"apiToken"`
		AccountID       string `json:"accountId"`
		AutoRenewal     bool   `json:"autoRenewal"`
		Wildcard        bool   `json:"wildcard"`
		CertificateType string `json:"certificateType"`
		KeySize         int    `json:"keySize"`
	}

	// Try to get the most recent configuration
	query := `
		SELECT domain, email, dns_provider, 
		       COALESCE(dns_credentials->>'apiToken', '') as api_token,
		       COALESCE(dns_credentials->>'accountId', '') as account_id,
		       auto_renewal, wildcard, certificate_type, key_size
		FROM ssl_configurations 
		WHERE is_active = true 
		ORDER BY updated_at DESC 
		LIMIT 1
	`

	err := h.db.QueryRow(query).Scan(
		&config.Domain, &config.Email, &config.DNSProvider,
		&config.APIToken, &config.AccountID, &config.AutoRenewal,
		&config.Wildcard, &config.CertificateType, &config.KeySize,
	)

	if err == sql.ErrNoRows {
		// Return default values if no configuration exists
		config = struct {
			Domain          string `json:"domain"`
			Email           string `json:"email"`
			DNSProvider     string `json:"dnsProvider"`
			APIToken        string `json:"apiToken"`
			AccountID       string `json:"accountId"`
			AutoRenewal     bool   `json:"autoRenewal"`
			Wildcard        bool   `json:"wildcard"`
			CertificateType string `json:"certificateType"`
			KeySize         int    `json:"keySize"`
		}{
			Domain:          "",
			Email:           "",
			DNSProvider:     "cloudflare",
			APIToken:        "",
			AccountID:       "",
			AutoRenewal:     true,
			Wildcard:        false,
			CertificateType: "rsa",
			KeySize:         2048,
		}
	} else if err != nil {
		log.Printf("Error fetching SSL configuration: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	}); err != nil {
		log.Printf("Error encoding SSL configuration: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// SaveConfiguration saves a new SSL configuration
func (h *SSLAPIHandler) SaveConfiguration(w http.ResponseWriter, r *http.Request) {
	// Simple config structure matching frontend expectations
	var config struct {
		Domain          string `json:"domain"`
		Email           string `json:"email"`
		DNSProvider     string `json:"dnsProvider"`
		APIToken        string `json:"apiToken"`
		AccountID       string `json:"accountId"`
		AutoRenewal     bool   `json:"autoRenewal"`
		Wildcard        bool   `json:"wildcard"`
		CertificateType string `json:"certificateType"`
		KeySize         int    `json:"keySize"`
	}

	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Create DNS credentials JSON
	dnsCredentials := fmt.Sprintf(`{"apiToken": "%s", "accountId": "%s"}`, config.APIToken, config.AccountID)

	query := `
		INSERT INTO ssl_configurations (
			domain, email, certificate_type, dns_provider, dns_credentials,
			auto_renewal, wildcard, key_size
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (domain) DO UPDATE SET
			email = EXCLUDED.email,
			certificate_type = EXCLUDED.certificate_type,
			dns_provider = EXCLUDED.dns_provider,
			dns_credentials = EXCLUDED.dns_credentials,
			auto_renewal = EXCLUDED.auto_renewal,
			wildcard = EXCLUDED.wildcard,
			key_size = EXCLUDED.key_size,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`

	var id int
	err := h.db.QueryRow(query,
		config.Domain, config.Email, config.CertificateType, config.DNSProvider,
		dnsCredentials, config.AutoRenewal, config.Wildcard, config.KeySize,
	).Scan(&id)

	if err != nil {
		log.Printf("Error saving SSL configuration: %v", err)
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	// Log event
	h.logEvent(config.Domain, "configuration_saved", "info", "SSL configuration saved", nil)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"id":      id,
		"message": "Configuration saved successfully",
	})
}

// UpdateConfiguration updates existing SSL configuration
func (h *SSLAPIHandler) UpdateConfiguration(w http.ResponseWriter, r *http.Request) {
	h.SaveConfiguration(w, r) // Reuse save logic with ON CONFLICT
}
