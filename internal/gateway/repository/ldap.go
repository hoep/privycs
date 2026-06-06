package repository

import (
	"context"
	"database/sql"
)

// LdapRepository abstracts SQL access for the single-row
// ldap_configurations table (id = 1): the full config projection, the
// per-field partial-update writes, and the sync-status read/write the
// LDAP sync worker and API handlers share.
//
// Scope (Phase 2.34): the 21 inline-SQL sites in
// cmd/gateway/ldap_sync_api.go. All LDAP business logic (bind, search,
// user reconcile, credential encryption) stays in the handlers/service;
// only the SQL boundary moves here. bind_password_encrypted is stored
// and returned as opaque text -- this repository never encrypts or
// decrypts (key handling stays in the handler via agentKeyManager).
type LdapRepository interface {
	// GetConfigRow returns *sql.Row with the 21-col config projection
	// used by HandleGetLDAPConfig (COALESCE defaults preserved verbatim,
	// including the to_char(last_sync_at) formatting). Pattern-D
	// row-handoff: the anonymous scan struct lives in package main.
	GetConfigRow(ctx context.Context) *sql.Row

	// UpdateConfigField writes one column of the id=1 row with
	// updated_at = NOW(). Collapses the 16 single-column UPDATE sites of
	// HandleUpdateLDAPConfig, each previously a verbatim
	// "UPDATE ldap_configurations SET <col> = $1, updated_at = NOW()
	// WHERE id = 1". column is validated against ldapUpdatableColumns; an
	// unknown column returns an error and writes nothing.
	UpdateConfigField(ctx context.Context, column string, value interface{}) error

	// GetSyncRunning returns the sync_running flag (the
	// HandleTriggerLDAPSync already-running guard).
	GetSyncRunning(ctx context.Context) (bool, error)

	// SetSyncRunning sets sync_running with updated_at = NOW(). The
	// original "SET sync_running = true" literal is parameterised to $1
	// (semantically identical for the true caller; also lets a caller
	// clear the flag).
	SetSyncRunning(ctx context.Context, running bool) error

	// GetSyncStatusRow returns *sql.Row with (sync_running,
	// to_char(last_sync_at), last_sync_result, last_sync_error) for
	// HandleGetLDAPSyncStatus. Pattern-D row-handoff.
	GetSyncStatusRow(ctx context.Context) *sql.Row

	// --- schema bootstrap (ldap_sync_migration.go) ---

	// CreateLDAPConfigTable creates the singleton ldap_configurations table
	// (CREATE TABLE IF NOT EXISTS, idempotent DDL).
	CreateLDAPConfigTable(ctx context.Context) error
	// SeedLDAPConfigRow inserts the id=1 singleton row (ON CONFLICT DO
	// NOTHING).
	SeedLDAPConfigRow(ctx context.Context) error
	// AddUserLDAPSourceColumn adds users.ldap_source (idempotent ALTER).
	AddUserLDAPSourceColumn(ctx context.Context) error
	// AddUserLDAPDNColumn adds users.ldap_dn (idempotent ALTER).
	AddUserLDAPDNColumn(ctx context.Context) error
	// AddUserRoleOverrideColumn adds users.role_override (idempotent ALTER).
	AddUserRoleOverrideColumn(ctx context.Context) error
}
