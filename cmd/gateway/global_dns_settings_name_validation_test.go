package main

import (
	"context"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// Invalid names and addresses are refused before anything is stored: suffixes
// become zone file names and Corefile zones on every agent, hostnames and IPs
// become zone file lines.
func TestUpdateGlobalDNSSettings_RejectsUnsafeValues(t *testing.T) {
	base := func() *GlobalDNSSettings {
		return &GlobalDNSSettings{
			DomainSuffixes: []string{"privycs.vpn"},
			CoreDNSPort:    5353,
			BindMode:       "internal",
		}
	}
	cases := []struct {
		name   string
		mutate func(s *GlobalDNSSettings)
		want   string
	}{
		{"path traversal suffix", func(s *GlobalDNSSettings) { s.DomainSuffixes = []string{"../../etc/cron.d/x"} }, "domain suffix"},
		{"newline suffix", func(s *GlobalDNSSettings) { s.DomainSuffixes = []string{"vpn\n. {"} }, "domain suffix"},
		{"duplicate suffix", func(s *GlobalDNSSettings) { s.DomainSuffixes = []string{"a.vpn", "a.vpn"} }, "twice"},
		{"bad forwarder", func(s *GlobalDNSSettings) { s.UpstreamForwardServers = []string{"dns.example"} }, "upstream forward server"},
		{"newline hostname", func(s *GlobalDNSSettings) {
			s.InternalDNSRecords = []InternalDNSRecord{{Hostname: "gw\n@ IN NS evil.", IP: "10.0.0.1", Type: "A"}}
		}, "hostname"},
		{"ip not an address", func(s *GlobalDNSSettings) {
			s.InternalDNSRecords = []InternalDNSRecord{{Hostname: "gw", IP: "10.0.0.1 ; x", Type: "A"}}
		}, "not an IP address"},
		{"family mismatch", func(s *GlobalDNSSettings) {
			s.InternalDNSRecords = []InternalDNSRecord{{Hostname: "gw", IP: "fd00::1", Type: "A"}}
		}, "IPv4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := base()
			c.mutate(s)
			// nil DB: validation must fail before any query.
			err := UpdateGlobalDNSSettings(context.Background(), nil, s)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("expected error containing %q, got %v", c.want, err)
			}
		})
	}
}

// Surrounding blanks in a forwarder are trimmed, not rejected. A bad record
// (checked after the forwarders) stops the call before the nil DB is used.
func TestUpdateGlobalDNSSettings_TrimsForwarders(t *testing.T) {
	s := &GlobalDNSSettings{
		DomainSuffixes:         []string{"privycs.vpn"},
		CoreDNSPort:            5353,
		BindMode:               "internal",
		UpstreamForwardServers: []string{" 10.0.0.53 "},
		InternalDNSRecords:     []InternalDNSRecord{{Hostname: "gw", IP: "x", Type: "A"}},
	}
	err := UpdateGlobalDNSSettings(context.Background(), nil, s)
	if err == nil || strings.Contains(err.Error(), "upstream forward server") {
		t.Fatalf("expected the record error, got %v", err)
	}
	if s.UpstreamForwardServers[0] != "10.0.0.53" {
		t.Errorf("forwarder not trimmed: %q", s.UpstreamForwardServers[0])
	}
}

// Ports a site's CoreDNS can never take are refused globally too, and so is a
// port that a site already uses for Prometheus, health or readiness.
func TestUpdateGlobalDNSSettings_RejectsUnusablePorts(t *testing.T) {
	for _, port := range []int{53, 853, 8080} {
		s := &GlobalDNSSettings{DomainSuffixes: []string{"privycs.vpn"}, CoreDNSPort: port, BindMode: "internal"}
		if err := UpdateGlobalDNSSettings(context.Background(), nil, s); err == nil || !strings.Contains(err.Error(), "reserved") {
			t.Errorf("port %d: expected reserved error, got %v", port, err)
		}
	}

	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT agent_id FROM dns_configurations").WithArgs(8181).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-x"))
	s := &GlobalDNSSettings{DomainSuffixes: []string{"privycs.vpn"}, CoreDNSPort: 8181, BindMode: "internal"}
	err := UpdateGlobalDNSSettings(context.Background(), db, s)
	if err == nil || !strings.Contains(err.Error(), "agent-x") {
		t.Fatalf("expected aux-port collision naming the site, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
