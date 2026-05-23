package main

import (
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
)

// HandleGetLDAPConfig returns the current LDAP configuration (password excluded)
func (g *Gateway) HandleGetLDAPConfig(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	var config struct {
		Enabled           bool    `json:"enabled"`
		ServerURL         string  `json:"server_url"`
		BindDN            string  `json:"bind_dn"`
		HasPassword       bool    `json:"has_password"`
		BaseDN            string  `json:"base_dn"`
		SearchFilter      string  `json:"search_filter"`
		UsernameAttr      string  `json:"username_attr"`
		EmailAttr         string  `json:"email_attr"`
		FirstNameAttr     string  `json:"firstname_attr"`
		LastNameAttr      string  `json:"lastname_attr"`
		GroupFilter       string  `json:"group_filter"`
		GroupDN           string  `json:"group_dn"`
		DefaultRole       string  `json:"default_role"`
		AdminGroupDN      string  `json:"admin_group_dn"`
		SyncIntervalHours int     `json:"sync_interval_hours"`
		UseTLS            bool    `json:"use_tls"`
		SkipTLSVerify     bool    `json:"skip_tls_verify"`
		SyncRunning       bool    `json:"sync_running"`
		LastSyncAt        *string `json:"last_sync_at"`
		LastSyncResult    string  `json:"last_sync_result"`
		LastSyncError     string  `json:"last_sync_error"`
	}

	var bindPasswordEncrypted string
	var lastSyncAt *string

	err := db.QueryRowContext(r.Context(), `
		SELECT COALESCE(enabled, false), COALESCE(server_url, ''), COALESCE(bind_dn, ''),
		       COALESCE(bind_password_encrypted, ''),
		       COALESCE(base_dn, ''), COALESCE(search_filter, '(objectClass=user)'),
		       COALESCE(username_attr, 'sAMAccountName'), COALESCE(email_attr, 'mail'),
		       COALESCE(firstname_attr, 'givenName'), COALESCE(lastname_attr, 'sn'),
		       COALESCE(group_filter, ''), COALESCE(group_dn, ''),
		       COALESCE(default_role, 'user'), COALESCE(admin_group_dn, ''),
		       COALESCE(sync_interval_hours, 6),
		       COALESCE(use_tls, true), COALESCE(skip_tls_verify, false),
		       COALESCE(sync_running, false),
		       to_char(last_sync_at, 'YYYY-MM-DD"T"HH24:MI:SS'),
		       COALESCE(last_sync_result, ''), COALESCE(last_sync_error, '')
		FROM ldap_configurations WHERE id = 1
	`).Scan(
		&config.Enabled, &config.ServerURL, &config.BindDN, &bindPasswordEncrypted,
		&config.BaseDN, &config.SearchFilter, &config.UsernameAttr, &config.EmailAttr,
		&config.FirstNameAttr, &config.LastNameAttr, &config.GroupFilter, &config.GroupDN,
		&config.DefaultRole, &config.AdminGroupDN, &config.SyncIntervalHours,
		&config.UseTLS, &config.SkipTLSVerify, &config.SyncRunning,
		&lastSyncAt, &config.LastSyncResult, &config.LastSyncError,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load LDAP configuration", err)
		return
	}

	config.HasPassword = bindPasswordEncrypted != ""
	config.LastSyncAt = lastSyncAt

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    config,
	})
}

// HandleUpdateLDAPConfig updates LDAP configuration fields (partial update)
func (g *Gateway) HandleUpdateLDAPConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled           *bool   `json:"enabled"`
		ServerURL         *string `json:"server_url"`
		BindDN            *string `json:"bind_dn"`
		BindPassword      *string `json:"bind_password"`
		BaseDN            *string `json:"base_dn"`
		SearchFilter      *string `json:"search_filter"`
		UsernameAttr      *string `json:"username_attr"`
		EmailAttr         *string `json:"email_attr"`
		FirstNameAttr     *string `json:"firstname_attr"`
		LastNameAttr      *string `json:"lastname_attr"`
		GroupFilter       *string `json:"group_filter"`
		GroupDN           *string `json:"group_dn"`
		DefaultRole       *string `json:"default_role"`
		AdminGroupDN      *string `json:"admin_group_dn"`
		SyncIntervalHours *int    `json:"sync_interval_hours"`
		UseTLS            *bool   `json:"use_tls"`
		SkipTLSVerify     *bool   `json:"skip_tls_verify"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON", err)
		return
	}

	db := g.connectionPool.GetDB()

	if req.Enabled != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET enabled = $1, updated_at = NOW() WHERE id = 1`, *req.Enabled)
	}
	if req.ServerURL != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET server_url = $1, updated_at = NOW() WHERE id = 1`, *req.ServerURL)
	}
	if req.BindDN != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET bind_dn = $1, updated_at = NOW() WHERE id = 1`, *req.BindDN)
	}
	if req.BindPassword != nil {
		encrypted, err := g.agentKeyManager.EncryptKey(*req.BindPassword)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt bind password", err)
			return
		}
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET bind_password_encrypted = $1, updated_at = NOW() WHERE id = 1`, encrypted)
	}
	if req.BaseDN != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET base_dn = $1, updated_at = NOW() WHERE id = 1`, *req.BaseDN)
	}
	if req.SearchFilter != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET search_filter = $1, updated_at = NOW() WHERE id = 1`, *req.SearchFilter)
	}
	if req.UsernameAttr != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET username_attr = $1, updated_at = NOW() WHERE id = 1`, *req.UsernameAttr)
	}
	if req.EmailAttr != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET email_attr = $1, updated_at = NOW() WHERE id = 1`, *req.EmailAttr)
	}
	if req.FirstNameAttr != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET firstname_attr = $1, updated_at = NOW() WHERE id = 1`, *req.FirstNameAttr)
	}
	if req.LastNameAttr != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET lastname_attr = $1, updated_at = NOW() WHERE id = 1`, *req.LastNameAttr)
	}
	if req.GroupFilter != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET group_filter = $1, updated_at = NOW() WHERE id = 1`, *req.GroupFilter)
	}
	if req.GroupDN != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET group_dn = $1, updated_at = NOW() WHERE id = 1`, *req.GroupDN)
	}
	if req.DefaultRole != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET default_role = $1, updated_at = NOW() WHERE id = 1`, *req.DefaultRole)
	}
	if req.AdminGroupDN != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET admin_group_dn = $1, updated_at = NOW() WHERE id = 1`, *req.AdminGroupDN)
	}
	if req.SyncIntervalHours != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET sync_interval_hours = $1, updated_at = NOW() WHERE id = 1`, *req.SyncIntervalHours)
	}
	if req.UseTLS != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET use_tls = $1, updated_at = NOW() WHERE id = 1`, *req.UseTLS)
	}
	if req.SkipTLSVerify != nil {
		_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET skip_tls_verify = $1, updated_at = NOW() WHERE id = 1`, *req.SkipTLSVerify)
	}

	logger.Info("[LDAP] Configuration updated")
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "LDAP configuration updated",
	})
}

// HandleTestLDAPConnection tests the LDAP connection with current settings
func (g *Gateway) HandleTestLDAPConnection(w http.ResponseWriter, r *http.Request) {
	userCount, err := testLDAPConnection(r.Context(), g)
	if err != nil {
		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"success":    false,
			"message":    "LDAP connection test failed: " + err.Error(),
			"user_count": 0,
		})
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"message":    "LDAP connection successful",
		"user_count": userCount,
	})
}

// HandleTriggerLDAPSync starts an LDAP user sync in the background
func (g *Gateway) HandleTriggerLDAPSync(w http.ResponseWriter, r *http.Request) {
	// Check if sync is already running
	db := g.connectionPool.GetDB()
	var syncRunning bool
	_ = db.QueryRowContext(r.Context(), `SELECT sync_running FROM ldap_configurations WHERE id = 1`).Scan(&syncRunning)
	if syncRunning {
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"message": "LDAP sync is already running",
		})
		return
	}

	// Mark as running and start in background
	_, _ = db.ExecContext(r.Context(), `UPDATE ldap_configurations SET sync_running = true, updated_at = NOW() WHERE id = 1`)

	go func() {
		result, err := syncUsers(r.Context(), g)
		if err != nil {
			logger.Info("[LDAP] Manual sync failed: %v", err)
		} else {
			logger.Info("[LDAP] Manual sync completed: created=%d, updated=%d, deactivated=%d",
				result.Created, result.Updated, result.Deactivated)
		}
	}()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "LDAP sync started",
	})
}

// HandleGetLDAPSyncStatus returns the current sync status
func (g *Gateway) HandleGetLDAPSyncStatus(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	var syncRunning bool
	var lastSyncResult, lastSyncError string
	var lastSyncAt *string

	err := db.QueryRowContext(r.Context(), `
		SELECT sync_running,
		       to_char(last_sync_at, 'YYYY-MM-DD"T"HH24:MI:SS'),
		       last_sync_result, last_sync_error
		FROM ldap_configurations WHERE id = 1
	`).Scan(&syncRunning, &lastSyncAt, &lastSyncResult, &lastSyncError)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get sync status", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"sync_running":     syncRunning,
			"last_sync_at":     lastSyncAt,
			"last_sync_result": lastSyncResult,
			"last_sync_error":  lastSyncError,
		},
	})
}
