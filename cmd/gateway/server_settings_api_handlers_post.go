package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// SaveSystemSettings saves system settings only
func (h *ServerSettingsAPIHandler) SaveSystemSettings(w http.ResponseWriter, r *http.Request) {
	var systemReq struct {
		System *SystemSettings `json:"system"`
	}

	if err := json.NewDecoder(r.Body).Decode(&systemReq); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Ensure table exists
	if err := h.ensureServerSettingsTable(); err != nil {
		logger.Info("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	query := `
		INSERT INTO server_settings (id, system_hostname, system_timezone, system_log_level, updated_at)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			system_hostname = EXCLUDED.system_hostname,
			system_timezone = EXCLUDED.system_timezone,
			system_log_level = EXCLUDED.system_log_level,
			updated_at = EXCLUDED.updated_at
	`

	// Capture what this change replaces, for the audit record.
	priorSettings := h.priorSettingsForAudit(r.Context())

	// The host is changed BEFORE the value is stored. A stored setting that the
	// host refused is the defect this work removes, so a failure here fails the
	// request and writes nothing. See host_settings_sequence.go.
	if hostErr := applySystemHostSettings(r.Context(), systemReq.System); hostErr != nil {
		logger.Warning("Refusing to store system settings the host rejected: %v", hostErr)
		h.sendError(w, hostSettingsError(hostErr), http.StatusBadRequest)
		return
	}

	_, err := h.db.ExecContext(r.Context(), query, systemReq.System.Hostname, systemReq.System.Timezone, systemReq.System.LogLevel, time.Now())
	if err != nil {
		logger.Info("Error saving system settings: %v", err)
		h.sendError(w, "Failed to save system settings", http.StatusInternalServerError)
		return
	}

	// The stored level governs the running process, so apply it here rather than
	// waiting for a restart. See log_level_runtime.go.
	applySavedLogLevel(systemReq.System.LogLevel)

	h.recordConfigChange(r, auditSectionSystem,
		priorSection(priorSettings, auditSectionSystem), systemReq.System)

	response := map[string]interface{}{
		"success": true,
		"message": "System settings saved successfully",
	}
	h.sendJSON(w, response)
}

// SaveNetworkSettings saves network settings only
func (h *ServerSettingsAPIHandler) SaveNetworkSettings(w http.ResponseWriter, r *http.Request) {
	var networkReq struct {
		Network *NetworkSettings `json:"network"`
	}

	if err := json.NewDecoder(r.Body).Decode(&networkReq); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if err := h.ensureServerSettingsTable(); err != nil {
		logger.Info("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	query := `
		INSERT INTO server_settings (id, network_primary_dns, network_secondary_dns, network_default_gateway, updated_at)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			network_primary_dns = EXCLUDED.network_primary_dns,
			network_secondary_dns = EXCLUDED.network_secondary_dns,
			network_default_gateway = EXCLUDED.network_default_gateway,
			updated_at = EXCLUDED.updated_at
	`

	// Capture what this change replaces, for the audit record.
	priorSettings := h.priorSettingsForAudit(r.Context())

	_, err := h.db.ExecContext(r.Context(), query, networkReq.Network.PrimaryDNS, networkReq.Network.SecondaryDNS, networkReq.Network.DefaultGateway, time.Now())
	if err != nil {
		logger.Info("Error saving network settings: %v", err)
		h.sendError(w, "Failed to save network settings", http.StatusInternalServerError)
		return
	}

	h.recordConfigChange(r, auditSectionNetwork,
		priorSection(priorSettings, auditSectionNetwork), networkReq.Network)

	response := map[string]interface{}{
		"success": true,
		"message": "Network settings saved successfully",
	}
	h.sendJSON(w, response)
}

// SaveSecuritySettings saves security settings only
func (h *ServerSettingsAPIHandler) SaveSecuritySettings(w http.ResponseWriter, r *http.Request) {
	var securityReq struct {
		Security *SecuritySettings `json:"security"`
	}

	if err := json.NewDecoder(r.Body).Decode(&securityReq); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if err := h.ensureServerSettingsTable(); err != nil {
		logger.Info("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	query := `
		INSERT INTO server_settings (id, security_firewall_enabled, security_auto_updates, security_ssh_key_auth, updated_at)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			security_firewall_enabled = EXCLUDED.security_firewall_enabled,
			security_auto_updates = EXCLUDED.security_auto_updates,
			security_ssh_key_auth = EXCLUDED.security_ssh_key_auth,
			updated_at = EXCLUDED.updated_at
	`

	// Capture what this change replaces, for the audit record.
	priorSettings := h.priorSettingsForAudit(r.Context())

	// Host first, store second -- see SaveSystemSettings. FirewallEnabled is
	// stored but not applied; host_settings_sequence.go says why.
	if hostErr := applySecurityHostSettings(r.Context(), securityReq.Security); hostErr != nil {
		logger.Warning("Refusing to store security settings the host rejected: %v", hostErr)
		h.sendError(w, hostSettingsError(hostErr), http.StatusBadRequest)
		return
	}

	_, err := h.db.ExecContext(r.Context(), query, securityReq.Security.FirewallEnabled, securityReq.Security.AutoSecurityUpdates,
		securityReq.Security.SSHKeyAuthentication, time.Now())
	if err != nil {
		logger.Info("Error saving security settings: %v", err)
		h.sendError(w, "Failed to save security settings", http.StatusInternalServerError)
		return
	}

	h.recordConfigChange(r, auditSectionSecurity,
		priorSection(priorSettings, auditSectionSecurity), securityReq.Security)

	response := map[string]interface{}{
		"success": true,
		"message": "Security settings saved successfully",
	}
	h.sendJSON(w, response)
}

// SaveBackupSettings saves backup settings only
func (h *ServerSettingsAPIHandler) SaveBackupSettings(w http.ResponseWriter, r *http.Request) {
	var backupReq struct {
		Backup *BackupSettings `json:"backup"`
	}

	if err := json.NewDecoder(r.Body).Decode(&backupReq); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if err := h.ensureServerSettingsTable(); err != nil {
		logger.Info("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	query := `
		INSERT INTO server_settings (id, backup_automatic_backups, backup_retention, backup_location, updated_at)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			backup_automatic_backups = EXCLUDED.backup_automatic_backups,
			backup_retention = EXCLUDED.backup_retention,
			backup_location = EXCLUDED.backup_location,
			updated_at = EXCLUDED.updated_at
	`

	// Capture what this change replaces, for the audit record.
	priorSettings := h.priorSettingsForAudit(r.Context())

	_, err := h.db.ExecContext(r.Context(), query, backupReq.Backup.AutomaticBackups, backupReq.Backup.BackupRetention, backupReq.Backup.BackupLocation, time.Now())
	if err != nil {
		logger.Info("Error saving backup settings: %v", err)
		h.sendError(w, "Failed to save backup settings", http.StatusInternalServerError)
		return
	}

	h.recordConfigChange(r, auditSectionBackup,
		priorSection(priorSettings, auditSectionBackup), backupReq.Backup)

	response := map[string]interface{}{
		"success": true,
		"message": "Backup settings saved successfully",
	}
	h.sendJSON(w, response)
}

// SaveAllSettings saves all server settings at once
func (h *ServerSettingsAPIHandler) SaveAllSettings(w http.ResponseWriter, r *http.Request) {
	var settings ServerSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		h.sendError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if err := h.ensureServerSettingsTable(); err != nil {
		logger.Info("Error ensuring server settings table: %v", err)
		h.sendError(w, "Database table initialization failed", http.StatusInternalServerError)
		return
	}

	// Capture what this change replaces, for the audit record. Taken before
	// the transaction opens: loadSettings reads through h.db, not tx.
	priorSettings := h.priorSettingsForAudit(r.Context())

	// Host first, store second. Both sections are applied before the transaction
	// opens, and each applier reverts its own changes if a later one fails, so a
	// rejected host change leaves neither the host nor the database altered.
	if hostErr := applySystemHostSettings(r.Context(), settings.System); hostErr != nil {
		logger.Warning("Refusing to store settings the host rejected: %v", hostErr)
		h.sendError(w, hostSettingsError(hostErr), http.StatusBadRequest)
		return
	}
	if hostErr := applySecurityHostSettings(r.Context(), settings.Security); hostErr != nil {
		logger.Warning("Refusing to store settings the host rejected: %v", hostErr)
		h.sendError(w, hostSettingsError(hostErr), http.StatusBadRequest)
		return
	}

	tx, err := h.db.Begin()
	if err != nil {
		h.sendError(w, "Failed to start transaction", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			logger.Warning("failed to rollback transaction: %v", err)
		}
	}()

	query := `
		INSERT INTO server_settings (
			id, system_hostname, system_timezone, system_log_level,
			network_primary_dns, network_secondary_dns, network_default_gateway,
			security_firewall_enabled, security_auto_updates, security_ssh_key_auth,
			backup_automatic_backups, backup_retention, backup_location, updated_at
		)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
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

	_, err = tx.ExecContext(r.Context(), query,
		settings.System.Hostname, settings.System.Timezone, settings.System.LogLevel,
		settings.Network.PrimaryDNS, settings.Network.SecondaryDNS, settings.Network.DefaultGateway,
		settings.Security.FirewallEnabled, settings.Security.AutoSecurityUpdates, settings.Security.SSHKeyAuthentication,
		settings.Backup.AutomaticBackups, settings.Backup.BackupRetention, settings.Backup.BackupLocation,
		time.Now(),
	)

	if err != nil {
		logger.Info("Error saving settings: %v", err)
		h.sendError(w, "Failed to save server settings", http.StatusInternalServerError)
		return
	}

	if err = tx.Commit(); err != nil {
		h.sendError(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	// SaveAllSettings writes system_log_level too, so it applies it too --
	// otherwise the level would take effect through one endpoint and not the
	// other. See log_level_runtime.go.
	applySavedLogLevel(settings.System.LogLevel)

	h.recordConfigChange(r, auditSectionAll,
		priorSection(priorSettings, auditSectionAll), &settings)

	response := map[string]interface{}{
		"success":   true,
		"message":   "Server settings saved successfully",
		"timestamp": time.Now(),
	}
	h.sendJSON(w, response)
}
