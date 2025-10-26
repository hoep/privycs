package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/lib/pq"
)

// ServerSettingsAPIHandler handles server settings configuration API endpoints
type ServerSettingsAPIHandler struct {
	gateway *Gateway
	db      *sql.DB
}

// NewServerSettingsAPIHandler creates a new server settings API handler
func NewServerSettingsAPIHandler(gateway *Gateway) *ServerSettingsAPIHandler {
	return &ServerSettingsAPIHandler{
		gateway: gateway,
		db:      gateway.dbManager.GetDB(),
	}
}

// ServerSettings represents the complete server settings structure
type ServerSettings struct {
	ID        int               `json:"id,omitempty"`
	System    *SystemSettings   `json:"system"`
	Network   *NetworkSettings  `json:"network"`
	Security  *SecuritySettings `json:"security"`
	Backup    *BackupSettings   `json:"backup"`
	UpdatedAt time.Time         `json:"updated_at,omitempty"`
}

// SystemSettings represents system configuration
type SystemSettings struct {
	Hostname string `json:"hostname"`
	Timezone string `json:"timezone"`
	LogLevel string `json:"logLevel"`
}

// NetworkSettings represents network configuration
type NetworkSettings struct {
	PrimaryDNS     string `json:"primaryDns"`
	SecondaryDNS   string `json:"secondaryDns"`
	DefaultGateway string `json:"defaultGateway"`
}

// SecuritySettings represents security configuration
type SecuritySettings struct {
	FirewallEnabled      bool `json:"firewallEnabled"`
	AutoSecurityUpdates  bool `json:"autoSecurityUpdates"`
	SSHKeyAuthentication bool `json:"sshKeyAuthentication"`
}

// BackupSettings represents backup configuration
type BackupSettings struct {
	AutomaticBackups bool   `json:"automaticBackups"`
	BackupRetention  string `json:"backupRetention"`
	BackupLocation   string `json:"backupLocation"`
}

// RegisterServerSettingsRoutes registers all server settings API routes
// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *ServerSettingsAPIHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func (h *ServerSettingsAPIHandler) RegisterServerSettingsRoutes(router *mux.Router) {
	// Main settings endpoints
	router.HandleFunc("/api/v1/server/settings", h.GetSettings).Methods("GET")
	router.HandleFunc("/api/v1/server/settings", h.SaveAllSettings).Methods("POST")

	// Individual category endpoints
	router.HandleFunc("/api/v1/server/settings/system", h.SaveSystemSettings).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/network", h.SaveNetworkSettings).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/security", h.SaveSecuritySettings).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/backup", h.SaveBackupSettings).Methods("POST")
}

// GetSettings retrieves all server settings
func (h *ServerSettingsAPIHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	// First ensure the table exists
	if err := h.ensureServerSettingsTable(); err != nil {
		log.Printf("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	settings := &ServerSettings{}

	query := `
		SELECT id, system_hostname, system_timezone, system_log_level,
		       network_primary_dns, network_secondary_dns, network_default_gateway,
		       security_firewall_enabled, security_auto_updates, security_ssh_key_auth,
		       backup_automatic_backups, backup_retention, backup_location,
		       updated_at
		FROM server_settings
		WHERE id = 1
	`

	var systemHostname, systemTimezone, systemLogLevel sql.NullString
	var networkPrimaryDNS, networkSecondaryDNS, networkDefaultGateway sql.NullString
	var securityFirewallEnabled, securityAutoUpdates, securitySSHKeyAuth sql.NullBool
	var backupAutomaticBackups sql.NullBool
	var backupRetention, backupLocation sql.NullString
	var updatedAt sql.NullTime

	err := h.db.QueryRow(query).Scan(
		&settings.ID, &systemHostname, &systemTimezone, &systemLogLevel,
		&networkPrimaryDNS, &networkSecondaryDNS, &networkDefaultGateway,
		&securityFirewallEnabled, &securityAutoUpdates, &securitySSHKeyAuth,
		&backupAutomaticBackups, &backupRetention, &backupLocation,
		&updatedAt,
	)

	if err == sql.ErrNoRows {
		// Return default settings if no configuration exists
		settings = &ServerSettings{
			System: &SystemSettings{
				Hostname: "",
				Timezone: "UTC",
				LogLevel: "info",
			},
			Network: &NetworkSettings{
				PrimaryDNS:     "",
				SecondaryDNS:   "",
				DefaultGateway: "",
			},
			Security: &SecuritySettings{
				FirewallEnabled:      true,
				AutoSecurityUpdates:  true,
				SSHKeyAuthentication: false,
			},
			Backup: &BackupSettings{
				AutomaticBackups: true,
				BackupRetention:  "30",
				BackupLocation:   "/var/backups/privycs",
			},
		}
	} else if err != nil {
		log.Printf("Error fetching server settings: %v", err)
		h.sendError(w, "Failed to fetch server settings", http.StatusInternalServerError)
		return
	} else {
		// Convert nullable database values to struct
		settings.System = &SystemSettings{
			Hostname: systemHostname.String,
			Timezone: systemTimezone.String,
			LogLevel: systemLogLevel.String,
		}
		settings.Network = &NetworkSettings{
			PrimaryDNS:     networkPrimaryDNS.String,
			SecondaryDNS:   networkSecondaryDNS.String,
			DefaultGateway: networkDefaultGateway.String,
		}
		settings.Security = &SecuritySettings{
			FirewallEnabled:      securityFirewallEnabled.Bool,
			AutoSecurityUpdates:  securityAutoUpdates.Bool,
			SSHKeyAuthentication: securitySSHKeyAuth.Bool,
		}
		settings.Backup = &BackupSettings{
			AutomaticBackups: backupAutomaticBackups.Bool,
			BackupRetention:  backupRetention.String,
			BackupLocation:   backupLocation.String,
		}
		if updatedAt.Valid {
			settings.UpdatedAt = updatedAt.Time
		}
	}

	response := map[string]interface{}{
		"success":  true,
		"settings": settings,
	}

	h.sendJSON(w, response)
}

// SaveSystemSettings saves system configuration settings
func (h *ServerSettingsAPIHandler) SaveSystemSettings(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Settings SystemSettings `json:"settings"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// First ensure the table exists
	if err := h.ensureServerSettingsTable(); err != nil {
		log.Printf("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	// Upsert the system settings
	query := `
		INSERT INTO server_settings (id, system_hostname, system_timezone, system_log_level, updated_at)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			system_hostname = EXCLUDED.system_hostname,
			system_timezone = EXCLUDED.system_timezone,
			system_log_level = EXCLUDED.system_log_level,
			updated_at = EXCLUDED.updated_at
	`

	_, err := h.db.Exec(query, request.Settings.Hostname, request.Settings.Timezone,
		request.Settings.LogLevel, time.Now())

	if err != nil {
		log.Printf("Error saving system settings: %v", err)
		h.sendError(w, "Failed to save system settings", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "System settings saved successfully",
	}

	h.sendJSON(w, response)
}

// SaveNetworkSettings saves network configuration settings
func (h *ServerSettingsAPIHandler) SaveNetworkSettings(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Settings NetworkSettings `json:"settings"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// First ensure the table exists
	if err := h.ensureServerSettingsTable(); err != nil {
		log.Printf("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	// Upsert the network settings
	query := `
		INSERT INTO server_settings (id, network_primary_dns, network_secondary_dns, network_default_gateway, updated_at)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			network_primary_dns = EXCLUDED.network_primary_dns,
			network_secondary_dns = EXCLUDED.network_secondary_dns,
			network_default_gateway = EXCLUDED.network_default_gateway,
			updated_at = EXCLUDED.updated_at
	`

	_, err := h.db.Exec(query, request.Settings.PrimaryDNS, request.Settings.SecondaryDNS,
		request.Settings.DefaultGateway, time.Now())

	if err != nil {
		log.Printf("Error saving network settings: %v", err)
		h.sendError(w, "Failed to save network settings", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Network settings saved successfully",
	}

	h.sendJSON(w, response)
}

// SaveSecuritySettings saves security configuration settings
func (h *ServerSettingsAPIHandler) SaveSecuritySettings(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Settings SecuritySettings `json:"settings"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// First ensure the table exists
	if err := h.ensureServerSettingsTable(); err != nil {
		log.Printf("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	// Upsert the security settings
	query := `
		INSERT INTO server_settings (id, security_firewall_enabled, security_auto_updates, security_ssh_key_auth, updated_at)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			security_firewall_enabled = EXCLUDED.security_firewall_enabled,
			security_auto_updates = EXCLUDED.security_auto_updates,
			security_ssh_key_auth = EXCLUDED.security_ssh_key_auth,
			updated_at = EXCLUDED.updated_at
	`

	_, err := h.db.Exec(query, request.Settings.FirewallEnabled, request.Settings.AutoSecurityUpdates,
		request.Settings.SSHKeyAuthentication, time.Now())

	if err != nil {
		log.Printf("Error saving security settings: %v", err)
		h.sendError(w, "Failed to save security settings", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Security settings saved successfully",
	}

	h.sendJSON(w, response)
}

// SaveBackupSettings saves backup configuration settings
func (h *ServerSettingsAPIHandler) SaveBackupSettings(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Settings BackupSettings `json:"settings"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// First ensure the table exists
	if err := h.ensureServerSettingsTable(); err != nil {
		log.Printf("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	// Upsert the backup settings
	query := `
		INSERT INTO server_settings (id, backup_automatic_backups, backup_retention, backup_location, updated_at)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			backup_automatic_backups = EXCLUDED.backup_automatic_backups,
			backup_retention = EXCLUDED.backup_retention,
			backup_location = EXCLUDED.backup_location,
			updated_at = EXCLUDED.updated_at
	`

	_, err := h.db.Exec(query, request.Settings.AutomaticBackups, request.Settings.BackupRetention,
		request.Settings.BackupLocation, time.Now())

	if err != nil {
		log.Printf("Error saving backup settings: %v", err)
		h.sendError(w, "Failed to save backup settings", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Backup settings saved successfully",
	}

	h.sendJSON(w, response)
}

// SaveAllSettings saves all server settings at once
func (h *ServerSettingsAPIHandler) SaveAllSettings(w http.ResponseWriter, r *http.Request) {
	var request ServerSettings

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// First ensure the table exists
	if err := h.ensureServerSettingsTable(); err != nil {
		log.Printf("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	// Save all settings in one transaction
	tx, err := h.db.Begin()
	if err != nil {
		h.sendError(w, "Failed to start transaction", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Printf("Warning: Failed to rollback transaction: %v", err)
		}
	}()

	query := `
		INSERT INTO server_settings (
			id, system_hostname, system_timezone, system_log_level,
			network_primary_dns, network_secondary_dns, network_default_gateway,
			security_firewall_enabled, security_auto_updates, security_ssh_key_auth,
			backup_automatic_backups, backup_retention, backup_location,
			updated_at
		) VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (id) DO UPDATE SET
			system_hostname = EXCLUDED.system_hostname,
			system_timezone = EXCLUDED.system_timezone,
			system_log_level = EXCLUDED.system_log_level,
			network_primary_dns = EXCLUDED.network_primary_dns,
			network_secondary_dns = EXCLUDED.network_secondary_dns,
			network_default_gateway = EXCLUDED.network_default_gateway,
			security_firewall_enabled = EXCLUDED.security_firewall_enabled,
			security_auto_updates = EXCLUDED.security_auto_updates,
			security_ssh_key_auth = EXCLUDED.security_ssh_key_auth,
			backup_automatic_backups = EXCLUDED.backup_automatic_backups,
			backup_retention = EXCLUDED.backup_retention,
			backup_location = EXCLUDED.backup_location,
			updated_at = EXCLUDED.updated_at
	`

	var systemHostname, systemTimezone, systemLogLevel string
	var networkPrimaryDNS, networkSecondaryDNS, networkDefaultGateway string
	var securityFirewallEnabled, securityAutoUpdates, securitySSHKeyAuth bool
	var backupAutomaticBackups bool
	var backupRetention, backupLocation string

	if request.System != nil {
		systemHostname = request.System.Hostname
		systemTimezone = request.System.Timezone
		systemLogLevel = request.System.LogLevel
	}
	if request.Network != nil {
		networkPrimaryDNS = request.Network.PrimaryDNS
		networkSecondaryDNS = request.Network.SecondaryDNS
		networkDefaultGateway = request.Network.DefaultGateway
	}
	if request.Security != nil {
		securityFirewallEnabled = request.Security.FirewallEnabled
		securityAutoUpdates = request.Security.AutoSecurityUpdates
		securitySSHKeyAuth = request.Security.SSHKeyAuthentication
	}
	if request.Backup != nil {
		backupAutomaticBackups = request.Backup.AutomaticBackups
		backupRetention = request.Backup.BackupRetention
		backupLocation = request.Backup.BackupLocation
	}

	_, err = tx.Exec(query,
		systemHostname, systemTimezone, systemLogLevel,
		networkPrimaryDNS, networkSecondaryDNS, networkDefaultGateway,
		securityFirewallEnabled, securityAutoUpdates, securitySSHKeyAuth,
		backupAutomaticBackups, backupRetention, backupLocation,
		time.Now())

	if err != nil {
		log.Printf("Error saving all server settings: %v", err)
		h.sendError(w, "Failed to save server settings", http.StatusInternalServerError)
		return
	}

	if err = tx.Commit(); err != nil {
		h.sendError(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "All server settings saved successfully",
	}

	h.sendJSON(w, response)
}

// ensureServerSettingsTable creates the server_settings table if it doesn't exist
func (h *ServerSettingsAPIHandler) ensureServerSettingsTable() error {
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS server_settings (
			id INTEGER PRIMARY KEY DEFAULT 1,
			system_hostname TEXT,
			system_timezone TEXT DEFAULT 'UTC',
			system_log_level TEXT DEFAULT 'info',
			network_primary_dns TEXT,
			network_secondary_dns TEXT,
			network_default_gateway TEXT,
			security_firewall_enabled BOOLEAN DEFAULT true,
			security_auto_updates BOOLEAN DEFAULT true,
			security_ssh_key_auth BOOLEAN DEFAULT false,
			backup_automatic_backups BOOLEAN DEFAULT true,
			backup_retention TEXT DEFAULT '30',
			backup_location TEXT DEFAULT '/var/backups/privycs',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT check_single_row CHECK (id = 1)
		)
	`

	_, err := h.db.Exec(createTableQuery)
	if err != nil {
		// Check if it's a permission error
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "42501" {
			log.Printf("Permission denied for schema public - table creation skipped")
			return nil // Don't fail - table might already exist
		}
		return fmt.Errorf("failed to create server_settings table: %v", err)
	}

	return nil
}

// sendJSON sends a JSON response
func (h *ServerSettingsAPIHandler) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

// sendError sends an error response
func (h *ServerSettingsAPIHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	h.respondJSON(w, map[string]interface{}{
		"success": false,
		"message": message,
	})
}
