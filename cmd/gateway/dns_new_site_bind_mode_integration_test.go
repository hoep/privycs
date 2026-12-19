//go:build integration

package main

import (
	"context"
	"testing"
)

// A new site takes the global bind mode, whichever path creates its row; with
// no global row it gets internal (the old default "all" exposed CoreDNS on
// public IPs).
func TestNewSiteDNSConfigTakesGlobalBindMode(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	repo := NewDNSRepository(db)

	bindOf := func(id string) string {
		t.Helper()
		var b string
		if err := db.QueryRowContext(ctx, `SELECT bind_mode FROM dns_configurations WHERE agent_id = $1`, id).Scan(&b); err != nil {
			t.Fatalf("read %s: %v", id, err)
		}
		return b
	}

	// No global row yet.
	if _, err := db.ExecContext(ctx, `DELETE FROM global_dns_settings`); err != nil {
		t.Fatal(err)
	}
	repo.EnsureDNSConfigExists(ctx, "bind-new-noglobal", nil)
	if got := bindOf("bind-new-noglobal"); got != "internal" {
		t.Errorf("without global row: bind_mode %q, want internal", got)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO dns_configurations (agent_id) VALUES ('bind-new-columndefault')`); err != nil {
		t.Fatal(err)
	}
	if got := bindOf("bind-new-columndefault"); got != "internal" {
		t.Errorf("column default: bind_mode %q, want internal", got)
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO global_dns_settings (id, domain_suffix, domain_suffixes, coredns_port, bind_mode)
		 VALUES (1, 'bind.internal', '["bind.internal"]', 5353, 'localhost')`); err != nil {
		t.Fatalf("seed global: %v", err)
	}
	repo.EnsureDNSConfigExists(ctx, "bind-new-ensure", nil)
	if _, err := repo.CreateDNSConfig(ctx, &CreateDNSConfigRequest{AgentID: "bind-new-create", UpstreamServers: []string{}}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	explicit := "veth"
	if _, err := repo.CreateDNSConfig(ctx, &CreateDNSConfigRequest{AgentID: "bind-new-explicit", UpstreamServers: []string{}, BindMode: &explicit}, nil); err != nil {
		t.Fatalf("create explicit: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO agent_configurations (agent_id, agent_hostname, coredns_installed) VALUES ('bind-new-capable', 'h', true)`); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	g.ensureDNSConfigForCapableAgent("bind-new-capable")

	for id, want := range map[string]string{
		"bind-new-ensure":   "localhost",
		"bind-new-create":   "localhost",
		"bind-new-explicit": "veth",
		"bind-new-capable":  "localhost",
	} {
		if got := bindOf(id); got != want {
			t.Errorf("%s: bind_mode %q, want %q", id, got, want)
		}
	}
}
