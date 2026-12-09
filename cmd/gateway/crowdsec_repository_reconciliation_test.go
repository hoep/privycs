package main

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ===== MarkExpiredDecisionsInactive =====

func TestMarkExpiredDecisionsInactive_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	// Pin the exclusion set: suricata MUST NOT be excluded from expiry (its bans carry
	// a self-contained expires_at and have to follow it), while manual/cscli/test stay
	// excluded. Re-adding 'suricata' here makes this regex stop matching -> test fails.
	mock.ExpectExec(`origin NOT IN \('manual', 'cscli', 'test'\)`).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 5))
	n, err := r.MarkExpiredDecisionsInactive("agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Errorf("got %d, want 5", n)
	}
}

func TestMarkExpiredDecisionsInactive_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	mock.ExpectExec(`UPDATE crowdsec_decisions`).
		WillReturnError(errors.New("boom"))
	if _, err := r.MarkExpiredDecisionsInactive("agent-1"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetUnsynchronizedSuricataBans =====

func TestGetUnsynchronizedSuricataBans_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	cols := []string{
		"id", "agent_id", "decision_id", "ip_address", "decision_type", "origin",
		"scenario", "scope", "value", "duration", "created_at", "expires_at",
		"is_active", "reason", "metadata", "created_by", "updated_at", "cidr_range",
	}
	mock.ExpectQuery(`FROM crowdsec_decisions\s+WHERE agent_id = \$1\s+AND origin = 'suricata'`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(cols))

	got, err := r.GetUnsynchronizedSuricataBans("agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("empty expected, got %v", got)
	}
}

// inet arrives as text: the scanned address must be the IP, not its ASCII
// bytes (logged as "?3132..." before).
func TestGetUnsynchronizedSuricataBans_ParsesInetText(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	cols := []string{
		"id", "agent_id", "decision_id", "ip_address", "decision_type", "origin",
		"scenario", "scope", "value", "duration", "created_at", "expires_at",
		"is_active", "reason", "metadata", "created_by", "updated_at", "cidr_range",
	}
	now := time.Now()
	mock.ExpectQuery(`FROM crowdsec_decisions`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			int64(7), "agent-1", nil, "122.100.139.67", "ban", "suricata",
			nil, "Ip", "122.100.139.67", nil, now, now, true, nil, []byte(`{}`), nil, now, nil))

	got, err := r.GetUnsynchronizedSuricataBans("agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].IPAddress.String() != "122.100.139.67" {
		t.Fatalf("got %+v, want IP 122.100.139.67", got)
	}
}

func TestGetUnsynchronizedSuricataBans_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	mock.ExpectQuery(`FROM crowdsec_decisions`).
		WillReturnError(errors.New("boom"))
	if _, err := r.GetUnsynchronizedSuricataBans("agent-1"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== MarkUnsynchronizedSuricataBansInactive =====

func TestMarkUnsynchronizedSuricataBansInactive_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	mock.ExpectExec(`UPDATE crowdsec_decisions\s+SET is_active = false.*AND origin = 'suricata'`).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 3))
	n, err := r.MarkUnsynchronizedSuricataBansInactive("agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("got %d, want 3", n)
	}
}

func TestMarkUnsynchronizedSuricataBansInactive_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	mock.ExpectExec(`UPDATE crowdsec_decisions`).
		WillReturnError(errors.New("boom"))
	if _, err := r.MarkUnsynchronizedSuricataBansInactive("a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== MarkOrphanedDecisionsInactive =====

func TestMarkOrphanedDecisionsInactive_EmptyIPs(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	// Empty activeIPs -> the "no active IPs" branch fires (different query
	// without host()/ALL($2) clause).
	mock.ExpectExec(`UPDATE crowdsec_decisions\s+SET is_active = false`).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 7))
	n, err := r.MarkOrphanedDecisionsInactive("agent-1", map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if n != 7 {
		t.Errorf("got %d, want 7", n)
	}
}

func TestMarkOrphanedDecisionsInactive_WithActiveIPs(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	mock.ExpectExec(`host\(ip_address\) != ALL\(\$2\)`).
		WithArgs("agent-1", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 2))
	n, err := r.MarkOrphanedDecisionsInactive("agent-1", map[string]bool{
		"1.2.3.4": true,
		"5.6.7.8": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("got %d, want 2", n)
	}
}

func TestMarkOrphanedDecisionsInactive_EmptyIPs_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	mock.ExpectExec(`UPDATE crowdsec_decisions`).
		WillReturnError(errors.New("boom"))
	if _, err := r.MarkOrphanedDecisionsInactive("a", map[string]bool{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestMarkOrphanedDecisionsInactive_WithIPs_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	mock.ExpectExec(`UPDATE crowdsec_decisions`).
		WillReturnError(errors.New("boom"))
	if _, err := r.MarkOrphanedDecisionsInactive("a", map[string]bool{"x": true}); err == nil {
		t.Fatal("expected error")
	}
}
