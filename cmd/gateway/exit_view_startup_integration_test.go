//go:build integration

package main

import (
	"context"
	"testing"
)

// ensureDNSOnlyExitSchema drops and recreates unified_provider_exits on every
// gateway start. After it ran, the exit list query must still work and
// expose geo_country_code (v0.9.6.13: the startup definition lacked the
// column, the exit list returned 500 after a restart).
func TestStartupViewKeepsExitListColumns(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ensureDNSOnlyExitSchema(db)
	repo := &UnifiedVPNRepository{db: db}
	if _, err := repo.ListExitPoints(context.Background(), UnifiedExitPointFilter{}); err != nil {
		t.Fatalf("exit list after the startup view rebuild: %v", err)
	}
}
