package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/security"
	"github.com/lib/pq"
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

// SSLCertbotConfig represents Certbot configuration
type SSLCertbotConfig struct {
	WorkDir   string `json:"work_dir"`
	ConfigDir string `json:"config_dir"`
	LogsDir   string `json:"logs_dir"`
	LiveDir   string `json:"live_dir"`
}

// SSLNginxConfig represents Nginx configuration
type SSLNginxConfig struct {
	SitesAvailable string `json:"sites_available"`
	SitesEnabled   string `json:"sites_enabled"`
	ConfigDir      string `json:"config_dir"`
}

// SSLFrontendConfig represents frontend configuration
type SSLFrontendConfig struct {
	DistPath string `json:"dist_path"`
}

// SSLScriptsConfig represents scripts configuration
type SSLScriptsConfig struct {
	HealthMonitor      string `json:"health_monitor"`
	RenewCertificates  string `json:"renew_certificates"`
	DeployCertificates string `json:"deploy_certificates"`
}

// SSLConfig represents SSL configuration
type SSLConfig struct {
	BasePath    string            `json:"base_path"`
	ScriptsPath string            `json:"scripts_path"`
	ConfigPath  string            `json:"config_path"`
	Certbot     SSLCertbotConfig  `json:"certbot"`
	Nginx       SSLNginxConfig    `json:"nginx"`
	Frontend    SSLFrontendConfig `json:"frontend"`
	Scripts     SSLScriptsConfig  `json:"scripts"`
}

// ServicesConfig represents services configuration
type ServicesConfig struct {
	Proxy struct {
		BackendHost string `json:"backend_host"`
		BackendPort int    `json:"backend_port"`
	} `json:"proxy"`
}

// PrivycsConfig represents the main configuration structure
type PrivycsConfig struct {
	Environment  string         `json:"environment"`
	SystemConfig SystemConfig   `json:"system_config"`
	SSL          SSLConfig      `json:"ssl"`
	Services     ServicesConfig `json:"services"`
}

// getHostname detects the system hostname dynamically
func getHostname() string {
	// Try environment variable first
	if hostname := os.Getenv("PRIVYCS_HOSTNAME"); hostname != "" {
		return hostname
	}

	// Try hostname command
	if cmd := execCommand("hostname"); cmd != nil {
		if output, err := cmd.Output(); err == nil {
			if hostname := strings.TrimSpace(string(output)); hostname != "" {
				return hostname
			}
		}
	}

	// Fallback to localhost
	return "localhost"
}

// getEnvOrDefault returns environment variable value or default
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvOrDefaultPath returns environment variable path or constructs from base path
func getEnvOrDefaultPath(key, basePath, relativePath string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return filepath.Join(basePath, relativePath)
}

// getDefaultSSLConfig returns default SSL configuration with environment variable support
func getDefaultSSLConfig() SSLConfig {
	basePath := privycsBasePath()
	scriptsPath := getEnvOrDefaultPath("PRIVYCS_SSL_SCRIPTS_PATH", basePath, "scripts/ssl")

	return SSLConfig{
		BasePath:    basePath,
		ScriptsPath: scriptsPath,
		ConfigPath:  getEnvOrDefaultPath("PRIVYCS_SSL_CONFIG_PATH", scriptsPath, "config"),
		Certbot: SSLCertbotConfig{
			WorkDir:   getEnvOrDefault("PRIVYCS_CERTBOT_WORK_DIR", "/var/lib/letsencrypt"),
			ConfigDir: getEnvOrDefault("PRIVYCS_CERTBOT_CONFIG_DIR", "/etc/letsencrypt"),
			LogsDir:   getEnvOrDefault("PRIVYCS_CERTBOT_LOGS_DIR", "/var/log/letsencrypt"),
			LiveDir:   getEnvOrDefault("PRIVYCS_CERTBOT_LIVE_DIR", "/etc/letsencrypt/live"),
		},
		Nginx: SSLNginxConfig{
			SitesAvailable: getEnvOrDefault("PRIVYCS_NGINX_SITES_AVAILABLE", "/etc/nginx/sites-available"),
			SitesEnabled:   getEnvOrDefault("PRIVYCS_NGINX_SITES_ENABLED", "/etc/nginx/sites-enabled"),
			ConfigDir:      getEnvOrDefault("PRIVYCS_NGINX_CONFIG_DIR", "/etc/nginx"),
		},
		Frontend: SSLFrontendConfig{
			DistPath: getEnvOrDefaultPath("PRIVYCS_FRONTEND_DIST_PATH", basePath, "frontend/dist"),
		},
		Scripts: SSLScriptsConfig{
			HealthMonitor:      getEnvOrDefaultPath("PRIVYCS_HEALTH_MONITOR_SCRIPT", scriptsPath, "health-monitor.sh"),
			RenewCertificates:  getEnvOrDefaultPath("PRIVYCS_RENEW_CERTIFICATES_SCRIPT", scriptsPath, "renew-certificates.sh"),
			DeployCertificates: getEnvOrDefaultPath("PRIVYCS_DEPLOY_CERTIFICATES_SCRIPT", scriptsPath, "deploy-certificates.sh"),
		},
	}
}

// getDefaultServicesConfig returns default services configuration with environment variable support
func getDefaultServicesConfig() ServicesConfig {
	var config ServicesConfig
	config.Proxy.BackendHost = getEnvOrDefault("PRIVYCS_BACKEND_HOST", "localhost")

	// Parse backend port
	if portStr := os.Getenv("PRIVYCS_BACKEND_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil && port > 0 {
			config.Proxy.BackendPort = port
		} else {
			config.Proxy.BackendPort = defaultGatewayPort // fallback on parse error
		}
	} else {
		config.Proxy.BackendPort = defaultGatewayPort
	}

	return config
}

// loadPrivycsConfig loads configuration from privycs.json with environment variable override support
func loadPrivycsConfig() (*PrivycsConfig, error) {
	// Resolve dynamically (PRIVYCS_CONFIG[_PATH] env -> /etc/privycs -> in-tree)
	configPath := privycsConfigPath()

	// Create default config with dynamic values
	defaultConfig := &PrivycsConfig{
		Environment: getEnvOrDefault("PRIVYCS_ENVIRONMENT", "development"),
		SystemConfig: SystemConfig{
			Hostname:         getHostname(),
			Domain:           getEnvOrDefault("PRIVYCS_DOMAIN", "privycs.local"),
			ProductionDomain: getEnvOrDefault("PRIVYCS_PRODUCTION_DOMAIN", getHostname()),
			Subdomains: SubdomainConfig{
				App:     getEnvOrDefault("PRIVYCS_SUBDOMAIN_APP", "app"),
				Gateway: getEnvOrDefault("PRIVYCS_SUBDOMAIN_GATEWAY", "gateway"),
			},
		},
		SSL:      getDefaultSSLConfig(),
		Services: getDefaultServicesConfig(),
	}

	// Try to load from file
	// Validate path to prevent directory traversal
	if err := security.ValidatePath(configPath); err != nil {
		logger.Info("Config path validation failed for '%s', using defaults: %v", configPath, err)
		return defaultConfig, nil
	}

	data, err := os.ReadFile(configPath) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		logger.Info("Config file not found at %s, using defaults with environment variables", configPath)
		return defaultConfig, nil
	}

	var config PrivycsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		logger.Info("Failed to parse config file, using defaults: %v", err)
		return defaultConfig, nil
	}

	// Override with environment variables if they exist
	if hostname := getHostname(); hostname != "localhost" || os.Getenv("PRIVYCS_HOSTNAME") != "" {
		config.SystemConfig.Hostname = hostname
	}

	if domain := os.Getenv("PRIVYCS_DOMAIN"); domain != "" {
		config.SystemConfig.Domain = domain
	}

	if prodDomain := os.Getenv("PRIVYCS_PRODUCTION_DOMAIN"); prodDomain != "" {
		config.SystemConfig.ProductionDomain = prodDomain
	}

	// Ensure SSL config exists, use defaults if missing
	if config.SSL.BasePath == "" {
		config.SSL = getDefaultSSLConfig()
	}

	// Ensure Services config exists, use defaults if missing
	if config.Services.Proxy.BackendHost == "" {
		config.Services = getDefaultServicesConfig()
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
		Wildcard          bool            `json:"wildcard"`
		KeySize           int             `json:"keySize"`
		RenewalFrequency  string          `json:"renewalFrequency"`
		RenewalThreshold  int             `json:"renewalThreshold"`
		AutoDeployment    bool            `json:"autoDeployment"`
		DeploymentTargets []string        `json:"deploymentTargets"`
		HotReload         bool            `json:"hotReload"`
		WebhookURL        *string         `json:"webhookUrl"`
		NotificationLevel string          `json:"notificationLevel"`
	}

	// The credentials column is now one opaque string (ciphertext, or legacy
	// plaintext JSON). Scan it as such and decode below.
	var storedCredentials string
	err := repository.NewSSLConfigSQL(h.getDB()).GetSSLConfigByDomainRow(r.Context(), domain).Scan(
		&config.ID, &config.Domain, &config.Email, &config.CertificateType,
		&config.DNSProvider, &storedCredentials, &config.AutoRenewal,
		&config.Wildcard, &config.KeySize, &config.RenewalFrequency, &config.RenewalThreshold,
		&config.AutoDeployment, pq.Array(&config.DeploymentTargets), &config.HotReload,
		&config.WebhookURL, &config.NotificationLevel,
	)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Configuration not found", nil)
		return
	}
	if err != nil {
		logger.Info("Error fetching SSL configuration: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	// Secrets are write-only: the response says whether a token is stored
	// (with its last four characters), never the token. A decode failure is
	// not fatal -- the rest of the configuration is still worth showing.
	if creds, derr := decodeDNSCredentials(storedCredentials); derr != nil {
		logger.Warning("SSL config %s: DNS credentials unreadable: %v", domain, derr)
		config.DNSCredentials = json.RawMessage(`{}`)
	} else if encoded, merr := json.Marshal(redactDNSCredentials(creds)); merr == nil {
		config.DNSCredentials = encoded
	} else {
		config.DNSCredentials = json.RawMessage(`{}`)
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, config)
}

// GetDefaultConfiguration returns the most recent SSL configuration or default values
func (h *SSLAPIHandler) GetDefaultConfiguration(w http.ResponseWriter, r *http.Request) {
	// Simple config structure matching frontend expectations
	var config struct {
		Domain          string `json:"domain"`
		Email           string `json:"email"`
		DNSProvider     string `json:"dnsProvider"`
		APIToken        string `json:"apiToken"`
		APITokenSet     bool   `json:"apiTokenSet"`
		APITokenHint    string `json:"apiTokenHint,omitempty"`
		AccountID       string `json:"accountId"`
		AutoRenewal     bool   `json:"autoRenewal"`
		Wildcard        bool   `json:"wildcard"`
		CertificateType string `json:"certificateType"`
		KeySize         int    `json:"keySize"`
	}

	// Try to get the most recent configuration. apiToken and accountId used to
	// be projected out of the JSON in SQL; the value is ciphertext now, so the
	// query returns it whole and it is decoded here.
	var storedCredentials string
	err := repository.NewSSLConfigSQL(h.getDB()).GetDefaultSSLConfigRow(r.Context()).Scan(
		&config.Domain, &config.Email, &config.DNSProvider,
		&storedCredentials, &config.AutoRenewal,
		&config.Wildcard, &config.CertificateType, &config.KeySize,
	)
	if err == nil {
		if creds, derr := decodeDNSCredentials(storedCredentials); derr != nil {
			logger.Warning("Default SSL config: DNS credentials unreadable: %v", derr)
		} else {
			// Write-only: report that a token is stored, never the token.
			config.APITokenSet = creds["apiToken"] != ""
			config.APITokenHint = secretHint(creds["apiToken"])
			config.AccountID = creds["accountId"]
		}
	}

	if err == sql.ErrNoRows {
		// Return default values if no configuration exists
		config.Domain = ""
		config.Email = ""
		config.DNSProvider = "cloudflare"
		config.APIToken = ""
		config.APITokenSet = false
		config.APITokenHint = ""
		config.AccountID = ""
		config.AutoRenewal = true
		config.Wildcard = false
		config.CertificateType = "rsa"
		config.KeySize = 2048
	} else if err != nil {
		logger.Info("Error fetching SSL configuration: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	// Discover actual certificate domains from Let's Encrypt live directory
	certDomains := h.discoverCertificateDomains()

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success":             true,
		"config":              config,
		"certificate_domains": certDomains,
	})
}

// discoverCertificateDomains returns the certificates certbot still MANAGES.
//
// It used to return everything under live/ that had a cert.pem, which is not
// the same thing. A retired lineage keeps its certificate and key on disk by
// design -- retire_orphan_ike_lineages in update.sh moves only the renewal
// config to renewal-disabled/, so that putting the file back is enough if
// something turns out to depend on it. Those leftovers then never renew, expire
// on schedule, and the dashboard reported them as expired certificates:
// "ipsMobile1.vpn1.example.com -3d" sitting next to a perfectly healthy
// "ipsmobile1.vpn1.example.com" that runs for another 56 days, differing
// only in case. Three of them turned a working renewal into an apparent
// outage, and the two without a dot in the name were hidden by the domain
// filter, which made the list look arbitrary on top.
//
// The authority on "managed" is the renewal config, not the presence of a file.
// Uses sudo because /etc/letsencrypt/live/ is root-only (drwx------).
func (h *SSLAPIHandler) discoverCertificateDomains() []string {
	sslConfig := getDefaultSSLConfig()
	liveDir := sslConfig.Certbot.LiveDir
	renewalDir := filepath.Join(sslConfig.Certbot.ConfigDir, "renewal")

	// Use sudo ls because the live directory is root-only
	cmd := execCommand("sudo", "ls", "-1", liveDir) // #nosec G204 -- liveDir from config
	output, err := cmd.Output()
	if err != nil {
		logger.Warning("Cannot list certificate directory %s: %v", liveDir, err)
		return []string{}
	}

	var domains []string
	for _, name := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		name = strings.TrimSpace(name)
		if name == "" || name == "README" || strings.HasPrefix(name, ".") {
			continue
		}
		// Verify it looks like a domain (contains a dot) and cert.pem exists
		if !strings.Contains(name, ".") {
			continue
		}
		certPath := filepath.Join(liveDir, name, "cert.pem")
		checkCmd := execCommand("sudo", "test", "-f", certPath) // #nosec G204 -- path from config
		if checkCmd.Run() != nil {
			continue
		}
		// A lineage certbot no longer renews is not a certificate this system
		// has anything to say about. Reporting it invites the reader to chase a
		// renewal failure that is not happening.
		renewalPath := filepath.Join(renewalDir, name+".conf")
		renewalCmd := execCommand("sudo", "test", "-f", renewalPath) // #nosec G204 -- path from config
		if renewalCmd.Run() != nil {
			logger.Debug("Certificate %s has no renewal config -- retired, not reporting it", name)
			continue
		}
		domains = append(domains, name)
	}
	return domains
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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// An empty token keeps the stored one: GET no longer returns it, so the
	// form sends the field empty unless the operator enters a new token.
	if config.APIToken == "" {
		stored, serr := storedDNSCredentials(r.Context(), h.getDB(), config.Domain)
		if serr != nil {
			logger.Error("Refusing to save SSL configuration: stored credentials unreadable: %v", serr)
			respondWithError(w, http.StatusInternalServerError, "Stored DNS credentials are unreadable; enter the API token again", nil)
			return
		}
		config.APIToken = stored["apiToken"]
	}

	// Build the DNS credentials and seal them. json.Marshal rather than
	// fmt.Sprintf: a token containing a quote or backslash used to produce
	// malformed JSON that only failed much later, at certificate issuance.
	credentialJSON, cerr := json.Marshal(map[string]string{
		"apiToken":  config.APIToken,
		"accountId": config.AccountID,
	})
	if cerr != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to encode DNS credentials", cerr)
		return
	}
	dnsCredentials, cerr := encodeDNSCredentials(credentialJSON)
	if cerr != nil {
		logger.Error("Refusing to save SSL configuration: %v", cerr)
		respondWithError(w, http.StatusInternalServerError, "Failed to encrypt DNS credentials", nil)
		return
	}

	var id int
	err := repository.NewSSLConfigSQL(h.getDB()).UpsertSSLConfigRow(r.Context(),
		config.Domain, config.Email, config.CertificateType, config.DNSProvider,
		dnsCredentials, config.AutoRenewal, config.Wildcard, config.KeySize,
	).Scan(&id)

	if err != nil {
		logger.Info("Error saving SSL configuration: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save configuration", nil)
		return
	}

	// Log event
	h.logEvent(config.Domain, "configuration_saved", "info", "SSL configuration saved", nil)

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"id":      id,
		"message": "Configuration saved successfully",
	})
}

// UpdateConfiguration updates existing SSL configuration
func (h *SSLAPIHandler) UpdateConfiguration(w http.ResponseWriter, r *http.Request) {
	h.SaveConfiguration(w, r) // Reuse save logic with ON CONFLICT
}
