package repository

import "context"

// AdminConfigRepository covers SQL access to singleton-style admin
// configuration tables (currently ldap_configurations, with smtp_*
// and similar to follow as they are migrated out of cmd/gateway).
//
// "Singleton-style" means the table holds at most one logical row per
// type and is keyed either by a hard-coded id (id = 1) or by a small,
// integer-typed primary key.
//
// Scope: cmd/gateway/ldap_sync_service.go currently inlines two
// statements that fit this seam (start-sync / end-sync flag toggle on
// id = 1). The method-set growth policy mirrors the other repositories
// in this package -- one method per consolidated cmd/gateway call
// site, SQL preserved verbatim, audits diff-clean per PR.
type AdminConfigRepository interface {
	// SetLDAPSyncRunning toggles ldap_configurations.sync_running for
	// the singleton row (id = 1). Called twice in cmd/gateway/
	// ldap_sync_service.go: once at the start of a sync (true) and
	// once in a deferred cleanup (false). Both sites are fire-and-
	// forget at the call site -- a transient failure must not stop
	// the sync attempt itself.
	SetLDAPSyncRunning(ctx context.Context, running bool) error
}
