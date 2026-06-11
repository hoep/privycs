package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureOpenVPNExtendedSchema adds columns that were added after the initial
// openvpn_interfaces table creation (migration 058). Called on gateway startup
// to ensure new installs and upgrades both have the required columns.
func ensureOpenVPNExtendedSchema(db *sql.DB) {
	columns := []struct {
		name string
		def  string
	}{
		{"tun_mtu", "INTEGER DEFAULT 1420"},
		{"description", "TEXT DEFAULT ''"},
	}

	for _, col := range columns {
		_, err := db.ExecContext(context.Background(),
			"ALTER TABLE openvpn_interfaces ADD COLUMN IF NOT EXISTS "+col.name+" "+col.def)
		if err != nil {
			logger.Warning("[OpenVPN] Failed to add column %s: %v", col.name, err)
		}
	}

	logger.Info("[OpenVPN] Extended schema migration complete")
}
