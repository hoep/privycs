//go:build integration

package main

import (
	"context"
	"testing"
)

// TestDNSSyncStatusRace pins the push/ack bookkeeping against a REAL
// PostgreSQL (the config_version trigger matters): a configuration saved
// while a push is in flight must stay "pending" until it is delivered.
//
// Before v0.9.6.1 the ack of the older push set "synced" unconditionally and
// the newer configuration was never sent (seen on the demo 2026-12-18).
func TestDNSSyncStatusRace(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "dns-race-agent-01"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`, agentID, "dns-race-host"); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO dns_configurations (agent_id) VALUES ($1)`, agentID); err != nil {
		t.Fatalf("seed dns config: %v", err)
	}
	repo := NewDNSRepository(db)
	status := func() (string, int) {
		var s string
		var v int
		if err := db.QueryRowContext(ctx, `SELECT sync_status, config_version FROM dns_configurations WHERE agent_id = $1`, agentID).Scan(&s, &v); err != nil {
			t.Fatalf("read status: %v", err)
		}
		return s, v
	}

	// Push 1 is prepared from version v and marked started.
	_, v := status()
	if ok, err := repo.MarkSyncStartedAtVersion(ctx, agentID, v); err != nil || !ok {
		t.Fatalf("start at current version: ok=%v err=%v", ok, err)
	}

	// The admin saves a change while push 1 is in flight.
	on := true
	if _, err := repo.UpdateDNSConfig(ctx, agentID, &UpdateDNSConfigRequest{DNSSECEnabled: &on}, nil); err != nil {
		t.Fatalf("save: %v", err)
	}

	// The ack of push 1 must not mark the newer configuration as synced.
	if current, err := repo.FinishSync(ctx, agentID, "synced", nil); err != nil || current {
		t.Fatalf("ack of the older push: current=%v err=%v", current, err)
	}
	if s, _ := status(); s != "pending" {
		t.Fatalf("newer config must stay pending, got %q", s)
	}

	// A payload built from the old version is stale and must not start.
	if ok, _ := repo.MarkSyncStartedAtVersion(ctx, agentID, v); ok {
		t.Fatal("a stale payload was marked as started")
	}

	// The worker's next push (current version) goes through and is acked.
	_, v2 := status()
	if ok, err := repo.MarkSyncStartedAtVersion(ctx, agentID, v2); err != nil || !ok {
		t.Fatalf("start newer config: ok=%v err=%v", ok, err)
	}
	warn := "DNSSEC validation not enabled: dnsmasq is not installed"
	if current, err := repo.FinishSync(ctx, agentID, "synced", &warn); err != nil || !current {
		t.Fatalf("ack of the current push: current=%v err=%v", current, err)
	}
	var s string
	var lastErr *string
	if err := db.QueryRowContext(ctx, `SELECT sync_status, last_sync_error FROM dns_configurations WHERE agent_id = $1`, agentID).Scan(&s, &lastErr); err != nil {
		t.Fatal(err)
	}
	if s != "synced" || lastErr == nil || *lastErr != warn {
		t.Fatalf("want synced with warning, got %q %v", s, lastErr)
	}
}
