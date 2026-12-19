package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Propagation only writes rows that differ (no version bump for unchanged rows).
func TestGlobalDNSSettingsSQL_PropagateOnlyDiffering(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`WHERE coredns_port IS DISTINCT FROM \$1 OR bind_mode IS DISTINCT FROM \$2`).
		WithArgs(5353, "internal").WillReturnResult(sqlmock.NewResult(0, 0))
	if err := NewGlobalDNSSettingsSQL(db).PropagatePortAndBindMode(context.Background(), 5353, "internal"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestGlobalDNSSettingsSQL_InheritUpstreamServers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	repo := NewGlobalDNSSettingsSQL(db)
	ctx := context.Background()

	mock.ExpectExec(`UPDATE dns_configurations SET upstream_servers = \$2::jsonb, sync_status = 'pending'\s+WHERE upstream_servers = \$1::jsonb\s+AND \$1::jsonb <> '\[\]'::jsonb`).
		WithArgs(`["10.0.0.8"]`, `["10.0.0.9"]`).WillReturnResult(sqlmock.NewResult(0, 2))
	n, err := repo.InheritUpstreamServers(ctx, []byte(`["10.0.0.8"]`), []byte(`["10.0.0.9"]`))
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}

	mock.ExpectExec(`UPDATE dns_configurations SET upstream_servers`).WillReturnError(errors.New("boom"))
	if _, err := repo.InheritUpstreamServers(ctx, []byte(`[]`), []byte(`[]`)); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestGlobalDNSSettingsSQL_SiteUsingCoreDNSAuxPort(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	repo := NewGlobalDNSSettingsSQL(db)
	ctx := context.Background()
	q := `SELECT agent_id FROM dns_configurations\s+WHERE \$1 IN \(coredns_prometheus_port, coredns_health_port, coredns_health_port \+ 1\)`

	mock.ExpectQuery(q).WithArgs(8181).WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-a"))
	if site, err := repo.SiteUsingCoreDNSAuxPort(ctx, 8181); err != nil || site != "agent-a" {
		t.Fatalf("site=%q err=%v", site, err)
	}
	mock.ExpectQuery(q).WithArgs(5353).WillReturnRows(sqlmock.NewRows([]string{"agent_id"}))
	if site, err := repo.SiteUsingCoreDNSAuxPort(ctx, 5353); err != nil || site != "" {
		t.Fatalf("no rows: site=%q err=%v", site, err)
	}
	mock.ExpectQuery(q).WithArgs(1).WillReturnError(errors.New("down"))
	if _, err := repo.SiteUsingCoreDNSAuxPort(ctx, 1); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Small row helpers that had no unit test of their own.
func TestRepositorySmallHelpers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()

	ce := NewConnectEnrollmentSQL(db)
	mock.ExpectExec(`UPDATE wireguard_peers SET user_id = \$1, updated_at = NOW\(\) WHERE id = \$2`).
		WithArgs("u1", 7).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := ce.SetPeerOwner(ctx, 7, "u1"); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users WHERE id = \$1\)`).WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	if ok, err := ce.UserExists(ctx, "u1"); err != nil || !ok {
		t.Fatalf("UserExists=%v err=%v", ok, err)
	}
	mock.ExpectExec(`SET peer_networks = COALESCE\(NULLIF\(\$1, ''\), peer_networks\)`).
		WithArgs("10.9.0.0/24", "u1", 7).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := ce.SetPeerRouterMode(ctx, 7, "10.9.0.0/24", "u1"); err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery(`SELECT COALESCE\(public_cert_domain, ''\) FROM ipsec_interfaces WHERE id = \$1`).WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"d"}).AddRow("vpn.example.org"))
	if d, err := NewIPSecSQL(db).GetInterfacePublicCertDomain(ctx, 3); err != nil || d != "vpn.example.org" {
		t.Fatalf("domain=%q err=%v", d, err)
	}

	mock.ExpectQuery(`SELECT ac.dns_ipv4_primary, ac.dns_ipv4_secondary`).WithArgs("a1").
		WillReturnRows(sqlmock.NewRows([]string{"p", "s", "p6", "s6"}).AddRow("10.0.0.1", "10.0.0.2", "", ""))
	var p, s, p6, s6 string
	if err := NewOpenVPNConfigGenSQL(db).GetAgentDNSServersAllRow(ctx, "a1").Scan(&p, &s, &p6, &s6); err != nil || p != "10.0.0.1" {
		t.Fatalf("p=%q err=%v", p, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestWebsocketAuthSQL_SetAgentCoreDNSVersion(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE agent_configurations SET coredns_version = \$2 WHERE agent_id = \$1`).
		WithArgs("agent1", "1.14.7").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWebsocketAuthSQL(db).SetAgentCoreDNSVersion(context.Background(), "agent1", "1.14.7"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
