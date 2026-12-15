package main

import (
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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

	err := repository.NewLdapSQL(db).GetConfigRow(r.Context()).Scan(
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

	repo := repository.NewLdapSQL(g.connectionPool.GetDB())

	if req.Enabled != nil {
		_ = repo.UpdateConfigField(r.Context(), "enabled", *req.Enabled)
	}
	if req.ServerURL != nil {
		_ = repo.UpdateConfigField(r.Context(), "server_url", *req.ServerURL)
	}
	if req.BindDN != nil {
		_ = repo.UpdateConfigField(r.Context(), "bind_dn", *req.BindDN)
	}
	if req.BindPassword != nil {
		encrypted, err := g.agentKeyManager.EncryptKey(*req.BindPassword)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt bind password", err)
			return
		}
		_ = repo.UpdateConfigField(r.Context(), "bind_password_encrypted", encrypted)
	}
	if req.BaseDN != nil {
		_ = repo.UpdateConfigField(r.Context(), "base_dn", *req.BaseDN)
	}
	if req.SearchFilter != nil {
		_ = repo.UpdateConfigField(r.Context(), "search_filter", *req.SearchFilter)
	}
	if req.UsernameAttr != nil {
		_ = repo.UpdateConfigField(r.Context(), "username_attr", *req.UsernameAttr)
	}
	if req.EmailAttr != nil {
		_ = repo.UpdateConfigField(r.Context(), "email_attr", *req.EmailAttr)
	}
	if req.FirstNameAttr != nil {
		_ = repo.UpdateConfigField(r.Context(), "firstname_attr", *req.FirstNameAttr)
	}
	if req.LastNameAttr != nil {
		_ = repo.UpdateConfigField(r.Context(), "lastname_attr", *req.LastNameAttr)
	}
	if req.GroupFilter != nil {
		_ = repo.UpdateConfigField(r.Context(), "group_filter", *req.GroupFilter)
	}
	if req.GroupDN != nil {
		_ = repo.UpdateConfigField(r.Context(), "group_dn", *req.GroupDN)
	}
	if req.DefaultRole != nil {
		_ = repo.UpdateConfigField(r.Context(), "default_role", *req.DefaultRole)
	}
	if req.AdminGroupDN != nil {
		_ = repo.UpdateConfigField(r.Context(), "admin_group_dn", *req.AdminGroupDN)
	}
	if req.SyncIntervalHours != nil {
		_ = repo.UpdateConfigField(r.Context(), "sync_interval_hours", *req.SyncIntervalHours)
	}
	if req.UseTLS != nil {
		_ = repo.UpdateConfigField(r.Context(), "use_tls", *req.UseTLS)
	}
	if req.SkipTLSVerify != nil {
		_ = repo.UpdateConfigField(r.Context(), "skip_tls_verify", *req.SkipTLSVerify)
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
	// Check if sync is already running (in this process; see ldapSyncActive)
	if ldapSyncActive.Load() {
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"message": "LDAP sync is already running",
		})
		return
	}

	// Start in background, detached from the request: its context is
	// cancelled as soon as this handler answers. syncUsers marks and clears
	// sync_running itself.
	ctx, cancel := ldapManualSyncContext(r.Context())
	go func() {
		defer cancel()
		result, err := syncUsers(ctx, g)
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
	var syncRunning bool
	var lastSyncResult, lastSyncError string
	var lastSyncAt *string

	err := repository.NewLdapSQL(g.connectionPool.GetDB()).GetSyncStatusRow(r.Context()).
		Scan(&syncRunning, &lastSyncAt, &lastSyncResult, &lastSyncError)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get sync status", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			// The column can be stale after an aborted run; the process knows.
			"sync_running":     syncRunning && ldapSyncActive.Load(),
			"last_sync_at":     lastSyncAt,
			"last_sync_result": lastSyncResult,
			"last_sync_error":  lastSyncError,
		},
	})
}
