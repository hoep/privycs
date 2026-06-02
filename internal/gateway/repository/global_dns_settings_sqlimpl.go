package repository

import (
	"context"
	"database/sql"
)

// GlobalDNSSettingsSQL is the production *sql.DB-backed
// GlobalDNSSettingsRepository.
type GlobalDNSSettingsSQL struct {
	db *sql.DB
}

// NewGlobalDNSSettingsSQL returns a GlobalDNSSettingsSQL bound to the given
// *sql.DB.
func NewGlobalDNSSettingsSQL(db *sql.DB) *GlobalDNSSettingsSQL {
	return &GlobalDNSSettingsSQL{db: db}
}

// PropagatePortAndBindMode -- HandleUpdateGlobalDNSSettings per-agent
// propagation. SQL preserved verbatim.
func (r *GlobalDNSSettingsSQL) PropagatePortAndBindMode(ctx context.Context, coreDNSPort int, bindMode string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE dns_configurations SET coredns_port = $1, bind_mode = $2`,
		coreDNSPort, bindMode,
	)
	return err
}
