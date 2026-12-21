package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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

// --- LDAP sync-service queries (migrated from
// cmd/gateway/ldap_sync_service.go, Phase 2.43). The users-table writes
// here are LDAP-sync-specific operations on the LDAP domain. ---

// GetConfigForSyncRow -- loadLDAPConfig. SQL preserved verbatim (21-col
// RAW projection, no COALESCE/to_char -- distinct from GetConfigRow which
// the API handler uses with display defaults). Pattern-D row-handoff.
func (r *LdapSQL) GetConfigForSyncRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT enabled, server_url, bind_dn, bind_password_encrypted,
		       base_dn, search_filter, username_attr, email_attr,
		       firstname_attr, lastname_attr, group_filter, group_dn,
		       default_role, admin_group_dn, sync_interval_hours,
		       use_tls, skip_tls_verify, sync_running,
		       last_sync_at, last_sync_result, last_sync_error
		FROM ldap_configurations WHERE id = 1
	`)
}

// GetUserForSyncRow -- the per-user existence/state lookup. SQL preserved
// verbatim. Pattern-D row-handoff.
func (r *LdapSQL) GetUserForSyncRow(ctx context.Context, email string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, COALESCE(ldap_source, false), is_active, role, COALESCE(role_override, false) FROM users WHERE email = $1`,
		email)
}

// InsertLDAPUser -- new-LDAP-user branch. SQL preserved verbatim
// (is_active/ldap_source literal true).
func (r *LdapSQL) InsertLDAPUser(ctx context.Context, id, email, passwordHash, role, firstName, lastName, dn string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash, role, first_name, last_name,
		                   is_active, ldap_source, ldap_dn, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, true, true, $7, NOW(), NOW())
	`, id, email, passwordHash, role, firstName, lastName, dn)
	return err
}

// UpdateLDAPUser -- existing-LDAP-user update branch. It leaves is_active
// alone: an admin's manual deactivation must survive the next sync.
func (r *LdapSQL) UpdateLDAPUser(ctx context.Context, firstName, lastName, role, dn, id string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users SET first_name = $1, last_name = $2, role = $3,
		       ldap_dn = $4, updated_at = NOW()
		WHERE id = $5
	`, firstName, lastName, role, dn, id)
	return err
}

// AddLDAPAuthToUser -- local/OAuth-user gets LDAP as an additional auth
// method. role_override keeps the local role: from the next sync on the user
// counts as an LDAP user, and the sync would otherwise overwrite the role
// with the default role (demoting a local admin).
func (r *LdapSQL) AddLDAPAuthToUser(ctx context.Context, dn, id string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users SET ldap_source = true, ldap_dn = $1, role_override = true, updated_at = NOW()
		WHERE id = $2
	`, dn, id)
	return err
}

// DeactivateLDAPUsersNotIn deactivates ldap_source users whose email is
// NOT in the supplied set (the still-present directory users). The
// builder is lifted here from the handler: only $N placeholder indices
// are interpolated, every email is bound via args. Returns rows affected.
func (r *LdapSQL) DeactivateLDAPUsersNotIn(ctx context.Context, emails []string) (int64, error) {
	placeholders := make([]string, len(emails))
	args := make([]interface{}, len(emails))
	for i, email := range emails {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = email
	}
	// #nosec G201 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query := fmt.Sprintf(
		`UPDATE users SET is_active = false, updated_at = NOW() WHERE ldap_source = true AND is_active = true AND email NOT IN (%s)`,
		strings.Join(placeholders, ","),
	)
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// RevokeSessionsOfInactiveUsers ends the sessions of every deactivated user
// (run after a sync deactivated users). Returns sessions revoked.
func (r *LdapSQL) RevokeSessionsOfInactiveUsers(ctx context.Context) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE user_sessions SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE revoked = false
		  AND user_id IN (SELECT id FROM users WHERE is_active = false)`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// DeactivateAllLDAPUsers -- the no-directory-users branch. SQL preserved
// verbatim. Returns rows affected.
func (r *LdapSQL) DeactivateAllLDAPUsers(ctx context.Context) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE users SET is_active = false, updated_at = NOW() WHERE ldap_source = true AND is_active = true`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// UpdateSyncStatus -- updateSyncStatus. SQL preserved verbatim.
func (r *LdapSQL) UpdateSyncStatus(ctx context.Context, resultText, errorText string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ldap_configurations
		SET last_sync_at = NOW(), last_sync_result = $1, last_sync_error = $2, updated_at = NOW()
		WHERE id = 1
	`, resultText, errorText)
	return err
}

// --- schema bootstrap (ldap_sync_migration.go) ---

// CreateLDAPConfigTable -- ensureLDAPSyncSchema table create. SQL preserved
// verbatim.
func (r *LdapSQL) CreateLDAPConfigTable(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ldap_configurations (
		id INTEGER PRIMARY KEY DEFAULT 1,
		enabled BOOLEAN DEFAULT false,
		server_url TEXT DEFAULT '',
		bind_dn TEXT DEFAULT '',
		bind_password_encrypted TEXT DEFAULT '',
		base_dn TEXT DEFAULT '',
		search_filter TEXT DEFAULT '(objectClass=user)',
		username_attr TEXT DEFAULT 'sAMAccountName',
		email_attr TEXT DEFAULT 'mail',
		firstname_attr TEXT DEFAULT 'givenName',
		lastname_attr TEXT DEFAULT 'sn',
		group_filter TEXT DEFAULT '',
		group_dn TEXT DEFAULT '',
		default_role TEXT DEFAULT 'user',
		admin_group_dn TEXT DEFAULT '',
		sync_interval_hours INTEGER DEFAULT 6,
		use_tls BOOLEAN DEFAULT true,
		skip_tls_verify BOOLEAN DEFAULT false,
		sync_running BOOLEAN DEFAULT false,
		last_sync_at TIMESTAMP,
		last_sync_result TEXT DEFAULT '',
		last_sync_error TEXT DEFAULT '',
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW(),
		CONSTRAINT ldap_single_row CHECK (id = 1)
	)`)
	return err
}

// SeedLDAPConfigRow -- ensureLDAPSyncSchema default row. SQL preserved verbatim.
func (r *LdapSQL) SeedLDAPConfigRow(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO ldap_configurations (id) VALUES (1) ON CONFLICT DO NOTHING`)
	return err
}

// AddUserLDAPSourceColumn -- ensureLDAPSyncSchema ALTER. SQL preserved verbatim.
func (r *LdapSQL) AddUserLDAPSourceColumn(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_source BOOLEAN DEFAULT false`)
	return err
}

// AddUserLDAPDNColumn -- ensureLDAPSyncSchema ALTER. SQL preserved verbatim.
func (r *LdapSQL) AddUserLDAPDNColumn(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_dn TEXT DEFAULT ''`)
	return err
}

// AddUserRoleOverrideColumn -- ensureLDAPSyncSchema ALTER. SQL preserved
// verbatim.
func (r *LdapSQL) AddUserRoleOverrideColumn(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `ALTER TABLE users ADD COLUMN IF NOT EXISTS role_override BOOLEAN DEFAULT false`)
	return err
}
