package main

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// isNull matches an argument that reaches the driver as NULL.
type isNull struct{}

func (isNull) Match(v driver.Value) bool { return v == nil }

// The Endpoints page sends no DNS servers. Until v0.9.6.39 its every save
// wrote them as empty strings; now a request without them keeps them.
func TestEndpointsSave_WithoutDNSKeepsStoredDNS(t *testing.T) {
	var req UpdateEndpointsRequest
	if err := json.Unmarshal([]byte(`{"public_ipv4":"203.0.113.7","public_fqdn":"vpn.example.com","endpoint_preference":"auto"}`), &req); err != nil {
		t.Fatal(err)
	}
	if req.DNSIPv4Primary != nil || req.DNSIPv6Secondary != nil {
		t.Fatal("absent DNS fields must stay nil")
	}

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectExec(`dns_ipv4_primary = COALESCE\(\$5, dns_ipv4_primary\)`).
		WithArgs("203.0.113.7", "", "vpn.example.com", "auto", isNull{}, isNull{}, isNull{}, isNull{}, "a1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repository.NewAgentConfigEndpointsSQL(db).UpdateAgentEndpoints(context.Background(),
		req.PublicIPv4, req.PublicIPv6, req.PublicFQDN, req.EndpointPreference,
		req.DNSIPv4Primary, req.DNSIPv4Secondary, req.DNSIPv6Primary, req.DNSIPv6Secondary, "a1"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
