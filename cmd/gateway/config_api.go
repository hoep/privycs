package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/security"
)

type ConfigAPIHandler struct {
	configPath string
	mu         sync.RWMutex
}

func NewConfigAPIHandler() *ConfigAPIHandler {
	return &ConfigAPIHandler{
		configPath: "/home/privycs/projects/privycs/config/privycs.json",
	}
}

func (h *ConfigAPIHandler) RegisterConfigRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/config/privycs", h.handleConfigPrivycs).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/config/privycs/system", h.handleConfigPrivycsSystem).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/config/privycs/network", h.handleConfigPrivycsNetwork).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/config/privycs/security", h.handleConfigPrivycsSecurity).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/config/privycs/database", h.handleConfigPrivycsDatabase).Methods("POST", "OPTIONS")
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

	// Send the configuration
	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"config":  config,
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
		config["system_config"] = sysConfig
	}
	if logging, ok := updates["logging"]; ok {
		config["logging"] = logging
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
		config["gateway"] = gateway
	}
	if frontend, ok := updates["frontend"]; ok {
		config["frontend"] = frontend
	}
	if agent, ok := updates["agent"]; ok {
		config["agent"] = agent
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
		config["security"] = security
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

	// Update database configuration
	if database, ok := updates["database"]; ok {
		config["database"] = database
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
