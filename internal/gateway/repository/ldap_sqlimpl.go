package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// LdapSQL is the production *sql.DB-backed LdapRepository.
type LdapSQL struct {
	db *sql.DB
}

// NewLdapSQL returns an LdapSQL bound to the given *sql.DB.
func NewLdapSQL(db *sql.DB) *LdapSQL {
	return &LdapSQL{db: db}
}

// ldapUpdatableColumns is the fixed allowlist of columns
// HandleUpdateLDAPConfig may patch one at a time. It bounds the column
// name interpolated into UpdateConfigField's UPDATE, so the formatted
// SQL can never carry a caller-supplied identifier. Mirrors exactly the
// 16 columns the original per-field UPDATE block touched.
var ldapUpdatableColumns = map[string]bool{
	"enabled":                 true,
	"server_url":              true,
	"bind_dn":                 true,
	"bind_password_encrypted": true,
	"base_dn":                 true,
	"search_filter":           true,
	"username_attr":           true,
	"email_attr":              true,
	"firstname_attr":          true,
	"lastname_attr":           true,
	"group_filter":            true,
	"group_dn":                true,
	"default_role":            true,
	"admin_group_dn":          true,
	"sync_interval_hours":     true,
	"use_tls":                 true,
	"skip_tls_verify":         true,
}

// GetConfigRow migrated from cmd/gateway/ldap_sync_api.go's
// HandleGetLDAPConfig. SQL preserved verbatim (21-col projection with
// COALESCE defaults + to_char(last_sync_at)).
func (r *LdapSQL) GetConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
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
	`)
}

// UpdateConfigField migrated from cmd/gateway/ldap_sync_api.go's
// HandleUpdateLDAPConfig (16 single-column UPDATE sites collapsed into
// one). The column is validated against ldapUpdatableColumns before it
// is interpolated; value binds as $1. updated_at = NOW() preserved.
func (r *LdapSQL) UpdateConfigField(ctx context.Context, column string, value interface{}) error {
	if !ldapUpdatableColumns[column] {
		return fmt.Errorf("ldap: column %q is not updatable", column)
	}
	// #nosec G201 -- column is constrained to the ldapUpdatableColumns allowlist above; never caller-supplied free text
	q := fmt.Sprintf("UPDATE ldap_configurations SET %s = $1, updated_at = NOW() WHERE id = 1", column)
	_, err := r.db.ExecContext(ctx, q, value)
	return err
}

// GetSyncRunning migrated from cmd/gateway/ldap_sync_api.go's
// HandleTriggerLDAPSync guard. SQL preserved verbatim.
func (r *LdapSQL) GetSyncRunning(ctx context.Context) (bool, error) {
	var running bool
	err := r.db.QueryRowContext(ctx,
		`SELECT sync_running FROM ldap_configurations WHERE id = 1`).Scan(&running)
	return running, err
}

// SetSyncRunning migrated from cmd/gateway/ldap_sync_api.go. The
// original literal "SET sync_running = true" is parameterised to $1
// (semantically identical for the true caller). updated_at = NOW()
// preserved.
func (r *LdapSQL) SetSyncRunning(ctx context.Context, running bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ldap_configurations SET sync_running = $1, updated_at = NOW() WHERE id = 1`, running)
	return err
}

// GetSyncStatusRow migrated from cmd/gateway/ldap_sync_api.go's
// HandleGetLDAPSyncStatus. SQL preserved verbatim.
func (r *LdapSQL) GetSyncStatusRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT sync_running,
		       to_char(last_sync_at, 'YYYY-MM-DD"T"HH24:MI:SS'),
		       last_sync_result, last_sync_error
		FROM ldap_configurations WHERE id = 1
	`)
}
