package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ServerSettingsAPIHandler handles server settings configuration API endpoints
type ServerSettingsAPIHandler struct {
	gateway *Gateway
	db      *sql.DB
	// auditLogger records configuration changes into audit_events. See
	// audit_config_change.go for why this endpoint is where that record starts.
	auditLogger *AuditLogger
}

// NewServerSettingsAPIHandler creates a new server settings API handler
func NewServerSettingsAPIHandler(gateway *Gateway) *ServerSettingsAPIHandler {
	db := gateway.dbManager.GetDB()
	return &ServerSettingsAPIHandler{
		gateway:     gateway,
		db:          db,
		auditLogger: NewAuditLogger(db),
	}
}

// RegisterServerSettingsRoutes registers all server settings API routes
// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *ServerSettingsAPIHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (h *ServerSettingsAPIHandler) RegisterServerSettingsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Main settings endpoints (protected)
	router.HandleFunc("/api/v1/server/settings", authMiddleware.RequireAdmin(h.GetSettings)).Methods("GET")
	router.HandleFunc("/api/v1/server/settings", authMiddleware.RequireAdmin(h.SaveAllSettings)).Methods("POST")

	// Individual category endpoints (protected)
	router.HandleFunc("/api/v1/server/settings/system", authMiddleware.RequireAdmin(h.SaveSystemSettings)).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/network", authMiddleware.RequireAdmin(h.SaveNetworkSettings)).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/security", authMiddleware.RequireAdmin(h.SaveSecuritySettings)).Methods("POST")
	router.HandleFunc("/api/v1/server/settings/backup", authMiddleware.RequireAdmin(h.SaveBackupSettings)).Methods("POST")
}

// GetSettings retrieves all server settings
func (h *ServerSettingsAPIHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.loadSettings(r.Context())
	if err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success":  true,
		"settings": settings,
	}

	h.sendJSON(w, response)
}

// loadSettings reads the single server_settings row and returns it as a
// ServerSettings, falling back to the built-in defaults when no row exists.
//
// This is the ONE scan site for those fourteen columns. It was extracted from
// GetSettings when configuration-change auditing needed the prior state: a
// second scan of the same column list is how a squash or a column rename ends up
// half-applied (see the openvpnInterfaceSelectQuery class of bug), so the audit
// path reuses this loader instead of repeating it.
//
// The error returned is already phrased for the client; the detail goes to the
// log, as it did before.
func (h *ServerSettingsAPIHandler) loadSettings(ctx context.Context) (*ServerSettings, error) {
	// First ensure the table exists
	if err := h.ensureServerSettingsTable(); err != nil {
		logger.Info("Error ensuring server settings table: %v", err)
		return nil, errors.New("Database table initialization failed")
	}

	settings := &ServerSettings{}

	var systemHostname, systemTimezone, systemLogLevel sql.NullString
	var networkPrimaryDNS, networkSecondaryDNS, networkDefaultGateway sql.NullString
	var securityFirewallEnabled, securityAutoUpdates, securitySSHKeyAuth sql.NullBool
	var backupAutomaticBackups sql.NullBool
	var backupRetention, backupLocation sql.NullString
	var updatedAt sql.NullTime

	err := repository.NewServerSettingsSQL(h.db).GetServerSettingsRow(ctx).Scan(
		&settings.ID, &systemHostname, &systemTimezone, &systemLogLevel,
		&networkPrimaryDNS, &networkSecondaryDNS, &networkDefaultGateway,
		&securityFirewallEnabled, &securityAutoUpdates, &securitySSHKeyAuth,
		&backupAutomaticBackups, &backupRetention, &backupLocation,
		&updatedAt,
	)

	switch {
	case err == sql.ErrNoRows:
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
				BackupLocation:   gatewayBackupDir,
			},
		}
	case err != nil:
		logger.Info("Error fetching server settings: %v", err)
		return nil, errors.New("Failed to fetch server settings")
	default:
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
	return settings, nil
}

// SaveSystemSettings saves system configuration settings
