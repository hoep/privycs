package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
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

// RegisterServerSettingsRoutes registers all server settings API routes
// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *ServerSettingsAPIHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func (h *ServerSettingsAPIHandler) RegisterServerSettingsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Main settings endpoints (protected)
	router.HandleFunc("/api/v1/server/settings", authMiddleware.RequireAuthentication(h.GetSettings)).Methods("GET")
	router.HandleFunc("/api/v1/server/settings", authMiddleware.RequireAuthentication(h.SaveAllSettings)).Methods("POST")

	// Individual category endpoints (protected)
	router.HandleFunc("/api/v1/server/settings/system", authMiddleware.RequireAuthentication(h.SaveSystemSettings)).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/network", authMiddleware.RequireAuthentication(h.SaveNetworkSettings)).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/security", authMiddleware.RequireAuthentication(h.SaveSecuritySettings)).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/backup", authMiddleware.RequireAuthentication(h.SaveBackupSettings)).Methods("POST")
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
