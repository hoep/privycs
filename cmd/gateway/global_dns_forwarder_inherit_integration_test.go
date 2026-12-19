//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Saving new global forwarders moves only the sites that still used the
// previous ones; a site with its own upstreams and a site on automatic (empty
// list) keep theirs. A second save with the same values changes nothing (no
// config_version bump, so no re-sync).
func TestGlobalDNSForwardersInheritedBySitesOnPreviousValue(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	g.agents = map[string]*AgentConnection{}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO global_dns_settings (id, domain_suffix, domain_suffixes, upstream_forward_servers, coredns_port, bind_mode)
		 VALUES (1, 'inherit.internal', '["inherit.internal"]', '["10.0.0.8","10.0.1.8"]', 5353, 'internal')
		 ON CONFLICT (id) DO UPDATE SET upstream_forward_servers = EXCLUDED.upstream_forward_servers,
		     coredns_port = 5353, bind_mode = 'internal'`); err != nil {
		t.Fatalf("seed global: %v", err)
	}
	seed := map[string]string{
		"inherit-follows": `["10.0.0.8","10.0.1.8"]`,
		"inherit-own":     `["192.0.2.53"]`,
		"inherit-auto":    `[]`,
	}
	for id, ups := range seed {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO dns_configurations (agent_id, upstream_servers, coredns_port, bind_mode) VALUES ($1, $2::jsonb, 5353, 'internal')`,
			id, ups); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}

	put := func() {
		t.Helper()
		body, _ := json.Marshal(GlobalDNSSettings{
			DomainSuffixes:         []string{"inherit.internal"},
			CoreDNSPort:            5353,
			BindMode:               "internal",
			UpstreamForwardEnabled: true,
			UpstreamForwardServers: []string{"10.0.0.9", "10.0.1.9"},
		})
		rr := httptest.NewRecorder()
		NewGlobalDNSSettingsAPIHandler(g.dbManager.GetDB, g).
			HandleUpdateGlobalDNSSettings(rr, httptest.NewRequest(http.MethodPut, "/api/v1/settings/dns", bytes.NewReader(body)))
		if rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte(`"applied":true`)) {
			t.Fatalf("PUT: %d %s", rr.Code, rr.Body.String())
		}
	}
	read := func(id string) (string, int) {
		t.Helper()
		var ups string
		var ver int
		if err := db.QueryRowContext(ctx,
			`SELECT upstream_servers::text, config_version FROM dns_configurations WHERE agent_id = $1`, id).
			Scan(&ups, &ver); err != nil {
			t.Fatalf("read %s: %v", id, err)
		}
		return ups, ver
	}

	put()
	want := map[string]string{
		"inherit-follows": `["10.0.0.9", "10.0.1.9"]`,
		"inherit-own":     `["192.0.2.53"]`,
		"inherit-auto":    `[]`,
	}
	versions := map[string]int{}
	for id, w := range want {
		got, ver := read(id)
		if got != w {
			t.Errorf("%s: upstreams %s, want %s", id, got, w)
		}
		versions[id] = ver
	}

	put()
	for id := range want {
		if _, ver := read(id); ver != versions[id] {
			t.Errorf("%s: unchanged save bumped config_version %d -> %d", id, versions[id], ver)
		}
	}
}
