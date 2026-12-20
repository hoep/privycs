package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestThresholdReached(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	svc := NewSuricataAutoBanService(func() *sql.DB { return db }, nil, nil, nil)
	ts := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	alert := &SuricataAlertEvent{AgentID: "a1", SrcIP: "203.0.113.7", Timestamp: ts}

	// threshold 1 and an unparsable window ban on the first alert, no query.
	for _, cfg := range []*SuricataConfig{{ThresholdCount: 1, ThresholdWindow: "5m"}, {ThresholdCount: 3, ThresholdWindow: "1d"}} {
		if ok, _, err := svc.thresholdReached(context.Background(), alert, cfg); !ok || err != nil {
			t.Errorf("%+v: want ban on first alert, got %v %v", cfg, ok, err)
		}
	}

	cfg := &SuricataConfig{ThresholdCount: 2, ThresholdWindow: "60m"}
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM suricata_alerts`).
		WithArgs("a1", "203.0.113.7", ts.Add(-time.Hour), ts, suricataEngineEventSIDMin, suricataEngineEventSIDMax).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	if ok, n, err := svc.thresholdReached(context.Background(), alert, cfg); ok || n != 1 || err != nil {
		t.Errorf("1 of 2 alerts: want no ban, got %v %d %v", ok, n, err)
	}
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM suricata_alerts`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	if ok, _, err := svc.thresholdReached(context.Background(), alert, cfg); !ok || err != nil {
		t.Errorf("2 of 2 alerts: want ban, got %v %v", ok, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateEndpointsRequest(t *testing.T) {
	empty := ""
	bad6 := "10.0.0.1"
	if err := validateEndpointsRequest(&UpdateEndpointsRequest{PublicIPv4: "198.51.100.4", PublicIPv6: "2001:db8::1", PublicFQDN: "vpn.example.com", EndpointPreference: "auto", DNSIPv4Primary: &empty}); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	for _, r := range []*UpdateEndpointsRequest{
		{PublicIPv4: "2001:db8::1"},
		{PublicIPv6: "198.51.100.4"},
		{PublicFQDN: "not a host"},
		{EndpointPreference: "dns"},
		{DNSIPv6Primary: &bad6},
	} {
		if err := validateEndpointsRequest(r); err == nil {
			t.Errorf("accepted %+v", r)
		}
	}
}
