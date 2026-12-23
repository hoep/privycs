package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestGetWebAccessDNSRecordsForSync pins that active Web Access resources are
// turned into A records mapping subdomain.base_domain to the hosting proxy
// agent's internal service IP (dns_ipv4_primary), so VPN clients resolve them
// internally to the reverse proxy instead of hair-pinning via public DNS.
func TestGetWebAccessDNSRecordsForSync(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery("web_access_resources").WillReturnRows(
		sqlmock.NewRows([]string{"subdomain", "base_domain", "dns_ipv4_primary"}).
			AddRow("energy", "vpn1.example.com", "10.100.10.150").
			AddRow("n8n", "vpn1.example.com", "10.100.10.150"),
	)

	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}
	recs, err := g.getWebAccessDNSRecordsForSync(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(recs) != 2 {
		t.Fatalf("want 2 web-access records, got %d: %+v", len(recs), recs)
	}
	got := recs[0]
	if got["domain"] != "energy.vpn1.example.com" {
		t.Errorf("domain: want energy.vpn1.example.com, got %v", got["domain"])
	}
	if got["type"] != "A" {
		t.Errorf("type: want A, got %v", got["type"])
	}
	if got["value"] != "10.100.10.150" {
		t.Errorf("value: want the proxy agent internal IP, got %v", got["value"])
	}
	if got["is_wildcard"] != false {
		t.Errorf("is_wildcard: want false, got %v", got["is_wildcard"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}
