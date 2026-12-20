package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/pkg/security"
)

type ConfigAPIHandler struct {
	configPath string
	mu         sync.RWMutex
	// dbControl connects the database section to the live database: a
	// changed password is rotated (role, pool and file together) and changed
	// connection details are tested before they are saved. nil in tests and
	// tools without a database; the database section then refuses changes
	// to the password and connection details.
	dbControl *configDBControl
}

// configDBControl is what the database settings need from the gateway.
type configDBControl struct {
	rotate  func(ctx context.Context, username, newPassword string) error
	current func() DatabaseConfig
	test    func(DatabaseConfig) error
}

func NewConfigAPIHandler() *ConfigAPIHandler {
	return &ConfigAPIHandler{
		configPath: privycsConfigPath(),
	}
}

func (h *ConfigAPIHandler) enableCORS(w http.ResponseWriter) {
	// CORS is handled by nginx - don't add duplicate headers
	// Only set Content-Type for JSON responses
	w.Header().Set("Content-Type", "application/json")
}

// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *ConfigAPIHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (h *ConfigAPIHandler) handleConfigPrivycs(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	// Read the configuration file
	data, err := os.ReadFile(h.configPath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	// Parse the configuration
	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	// Send the configuration without its secrets (database password, JWT
	// signing secret, agent token): they used to reach the browser in clear.
	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"config":  redactSecretConfig(config),
	})
}

func (h *ConfigAPIHandler) handleConfigPrivycsSystem(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	// Read the request body
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Invalid request body: %v", err),
		})
		return
	}
	if msg := validateSystemConfigUpdate(updates); msg != "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		h.respondJSON(w, map[string]interface{}{"success": false, "error": msg})
		return
	}

	// Read existing configuration
	data, err := os.ReadFile(h.configPath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	// Update system configuration
	if env, ok := updates["environment"]; ok {
		config["environment"] = env
	}
	if sysConfig, ok := updates["system_config"]; ok {
		config["system_config"] = mergeConfigSection(config["system_config"], sysConfig)
	}
	if logging, ok := updates["logging"]; ok {
		config["logging"] = mergeConfigSection(config["logging"], logging)
	}

	// Save the updated configuration
	if err := h.saveConfig(config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to save configuration: %v", err),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "System configuration saved successfully",
	})
}

func (h *ConfigAPIHandler) handleConfigPrivycsNetwork(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	// Read the request body
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Invalid request body: %v", err),
		})
		return
	}
	if msg := validateNetworkConfigUpdate(updates); msg != "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		h.respondJSON(w, map[string]interface{}{"success": false, "error": msg})
		return
	}

	// Read existing configuration
	data, err := os.ReadFile(h.configPath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	// Update network configuration
	if gateway, ok := updates["gateway"]; ok {
		config["gateway"] = mergeConfigSection(config["gateway"], gateway)
	}
	if frontend, ok := updates["frontend"]; ok {
		config["frontend"] = mergeConfigSection(config["frontend"], frontend)
	}
	if agent, ok := updates["agent"]; ok {
		config["agent"] = mergeConfigSection(config["agent"], agent)
	}

	// Save the updated configuration
	if err := h.saveConfig(config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to save configuration: %v", err),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Network configuration saved successfully",
	})
}

func (h *ConfigAPIHandler) handleConfigPrivycsSecurity(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	// Read the request body
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Invalid request body: %v", err),
		})
		return
	}

	// Read existing configuration
	data, err := os.ReadFile(h.configPath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	// Update security configuration
	if security, ok := updates["security"]; ok {
		config["security"] = mergeConfigSection(config["security"], security)
	}

	// Save the updated configuration
	if err := h.saveConfig(config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to save configuration: %v", err),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Security configuration saved successfully",
	})
}

func (h *ConfigAPIHandler) handleConfigPrivycsDatabase(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	// Read the request body
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Invalid request body: %v", err),
		})
		return
	}

	// Read existing configuration
	data, err := os.ReadFile(h.configPath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	// Update database configuration. The password and connection details
	// are not just written: a new password is rotated in PostgreSQL first, and
	// new connection details must connect. Writing only the file used to leave
	// the role unchanged, so the gateway had no database after its next start.
	if database, ok := updates["database"]; ok {
		incoming, _ := database.(map[string]interface{})
		stored, _ := config["database"].(map[string]interface{})
		if err := h.applyDatabaseChanges(r.Context(), incoming, stored); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			h.respondJSON(w, map[string]interface{}{"success": false, "error": err.Error(), "message": err.Error()})
			return
		}
		// A rotation rewrote the file; merge into what is on disk now.
		if fresh, rerr := os.ReadFile(h.configPath); rerr == nil {
			var reloaded map[string]interface{}
			if json.Unmarshal(fresh, &reloaded) == nil {
				config = reloaded
			}
		}
		if incoming != nil {
			delete(incoming, "password") // rotated above (or unchanged)
		}
		config["database"] = mergeConfigSection(config["database"], incoming)
	}

	// Save the updated configuration
	if err := h.saveConfig(config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to save configuration: %v", err),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Database configuration saved successfully",
	})
}

func (h *ConfigAPIHandler) saveConfig(config map[string]interface{}) error {
	// Create a backup of the current configuration
	backupPath := h.configPath + ".backup"
	if data, err := os.ReadFile(h.configPath); err == nil {
		// Configuration backup - owner only for security
		if err := os.WriteFile(backupPath, data, 0600); err != nil {
			logger.Warning("Failed to create configuration backup: %v", err)
		}
	}

	// Marshal the configuration with indentation
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal configuration: %v", err)
	}

	// Write to a temporary file first
	tempFile := h.configPath + ".tmp"
	// Temporary configuration file - owner only for security
	if err := os.WriteFile(tempFile, data, 0600); err != nil {
		return fmt.Errorf("failed to write temporary file: %v", err)
	}

	// Rename the temporary file to the actual configuration file
	if err := os.Rename(tempFile, h.configPath); err != nil {
		// Try to restore from backup if rename fails
		// Validate backup path
		if verr := security.ValidatePath(backupPath); verr == nil {
			// #nosec G304 -- Path validated by security.ValidatePath above
			if backupData, berr := os.ReadFile(backupPath); berr == nil {
				// Configuration restore - owner only for security
				if werr := os.WriteFile(h.configPath, backupData, 0600); werr != nil {
					logger.Info("Critical: Failed to restore configuration from backup: %v", werr)
				}
			}
		}
		return fmt.Errorf("failed to save configuration: %v", err)
	}

	return nil
}

// databaseConnectionKeys are the database settings that decide whether the
// gateway can connect at all.
var databaseConnectionKeys = []string{"host", "port", "name", "username", "ssl_mode"}

// applyDatabaseChanges rotates a changed password and tests changed
// connection details before anything is saved.
func (h *ConfigAPIHandler) applyDatabaseChanges(ctx context.Context, incoming, stored map[string]interface{}) error {
	if incoming == nil {
		return nil
	}
	newPassword, _ := incoming["password"].(string)
	storedPassword, _ := stored["password"].(string)
	passwordChanged := newPassword != "" && newPassword != storedPassword

	connChanged := false
	for _, k := range databaseConnectionKeys {
		if v, ok := incoming[k]; ok && fmt.Sprint(v) != fmt.Sprint(stored[k]) {
			connChanged = true
		}
	}
	if !passwordChanged && !connChanged {
		return nil
	}
	if h.dbControl == nil {
		return fmt.Errorf("database password and connection details cannot be changed here")
	}
	if passwordChanged && connChanged {
		return fmt.Errorf("change the password and the connection details in two separate saves")
	}
	if passwordChanged {
		username, _ := stored["username"].(string)
		if err := h.dbControl.rotate(ctx, username, newPassword); err != nil {
			return fmt.Errorf("password not changed: %w", err)
		}
		return nil
	}
	// New connection details: they must work with the current password.
	cfg := h.dbControl.current()
	if v, ok := incoming["host"].(string); ok && v != "" {
		cfg.Host = v
	}
	if v, ok := incoming["port"].(float64); ok && v > 0 {
		cfg.Port = int(v)
	}
	if v, ok := incoming["name"].(string); ok && v != "" {
		cfg.Name = v
	}
	if v, ok := incoming["username"].(string); ok && v != "" {
		cfg.Username = v
	}
	if v, ok := incoming["ssl_mode"].(string); ok && v != "" {
		cfg.SSLMode = v
	}
	if err := h.dbControl.test(cfg); err != nil {
		return fmt.Errorf("the new connection details do not connect, nothing saved: %w", err)
	}
	return nil
}

// validateSystemConfigUpdate checks the domain of a system save: it becomes
// the passkey domain and the sign-in cookie domain. "" when valid.
func validateSystemConfigUpdate(updates map[string]interface{}) string {
	sc, ok := updates["system_config"].(map[string]interface{})
	if !ok {
		return ""
	}
	if v, present := sc["domain"]; present {
		d, isStr := v.(string)
		if !isStr || (d != "" && (d != strings.ToLower(d) || !isValidFQDN(d))) {
			return "domain must be a lowercase DNS name such as example.com"
		}
	}
	return ""
}

// validateNetworkConfigUpdate checks the gateway listen address and the API
// base URL of a network save. "" when valid.
func validateNetworkConfigUpdate(updates map[string]interface{}) string {
	if gw, ok := updates["gateway"].(map[string]interface{}); ok {
		if v, present := gw["host"]; present {
			hst, isStr := v.(string)
			if !isStr || (net.ParseIP(hst) == nil && hst != "localhost" && !isValidFQDN(hst)) {
				return "gateway host must be an IP address, localhost or a DNS name"
			}
		}
		if v, present := gw["port"]; present {
			p, isNum := v.(float64)
			if !isNum || p != float64(int(p)) || p < 1 || p > 65535 {
				return "gateway port must be between 1 and 65535"
			}
		}
	}
	if fe, ok := updates["frontend"].(map[string]interface{}); ok {
		if v, present := fe["api_base_url"]; present {
			raw, isStr := v.(string)
			u, err := url.Parse(raw)
			if !isStr || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return "API base URL must be an http(s) URL such as https://app.example.com"
			}
		}
	}
	return ""
}
