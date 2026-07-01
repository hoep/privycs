package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// defaultS2STunnelPool is the single, documented default for the site-to-site
// tunnel-network pool: a private /16 out of which the wizard hands out one /24
// per tunnel. It is used ONLY as the schema-column default and as the fallback
// when server_settings has no row yet -- the running suggestion logic reads the
// operator-configurable server_settings.s2s_tunnel_pool_cidr instead of baking a
// subnet into the code. Operators can point s2s tunnels at any private /16.
const defaultS2STunnelPool = "10.100.0.0/16"

// ensureS2STunnelPoolSchema adds the configurable site-to-site tunnel-network
// pool column to server_settings. The column default preserves the historical
// range so existing installs behave identically until an operator changes it.
func ensureS2STunnelPoolSchema(db *sql.DB) {
	stmt := "ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS s2s_tunnel_pool_cidr TEXT DEFAULT '" + defaultS2STunnelPool + "'"
	if _, err := db.ExecContext(context.Background(), stmt); err != nil {
		logger.Info("[S2STunnelPool] Migration warning: %v", err)
	}
	logger.Info("[S2STunnelPool] Schema migration completed")
}
