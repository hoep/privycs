//go:build integration

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// The exit geo migration must roll back and re-apply cleanly on a real
// PostgreSQL (it recreates unified_provider_exits).
func TestExitGeoMigrationDownUp(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(b)
	}
	const base = "20261218200000_exit_geo_country_openvpn_ipsec"
	// A later migration drops the IPSec exit tables this one's down step
	// reads, so it is unwound first and re-applied last; that also proves
	// the later migration rolls back and forward cleanly.
	const later = "20261222200000_drop_ipsec_overlay_exit_tables"
	for _, step := range []string{later + ".down.sql", base + ".down.sql", base + ".up.sql", later + ".up.sql"} {
		if _, err := db.ExecContext(ctx, read(step)); err != nil {
			t.Fatalf("%s: %v", step, err)
		}
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM unified_provider_exits WHERE geo_country_code IS NULL`).Scan(&n); err != nil {
		t.Fatalf("view after re-apply: %v", err)
	}
}
