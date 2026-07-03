package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Tests in this file cover crowdsec_repository.go DB-backed functions using
// Strategy 1 (DB-error path): a sqlmock-backed *sql.DB with no expectations
// registered means the first query fails, exercising the error-handling
// code paths.

func D2CrowRepoNewRepository(t *testing.T) *CrowdSecRepository {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewCrowdSecRepository(func() *sql.DB { return db })
}

func TestD2CrowRepoGetActiveDecisionsFailsOnDBError(t *testing.T) {
	r := D2CrowRepoNewRepository(t)
	decisions, err := r.GetActiveDecisions(context.Background(), "agent-1")
	if err == nil {
		t.Fatal("expected error from GetActiveDecisions with no DB expectations, got nil")
	}
	if decisions != nil {
		t.Fatalf("expected nil decisions on error, got %+v", decisions)
	}
}

func TestD2CrowRepoGetAlertsFailsOnDBError(t *testing.T) {
	r := D2CrowRepoNewRepository(t)
	alerts, err := r.GetAlerts(context.Background(), "agent-1", 50)
	if err == nil {
		t.Fatal("expected error from GetAlerts with no DB expectations, got nil")
	}
	if alerts != nil {
		t.Fatalf("expected nil alerts on error, got %+v", alerts)
	}
}

func TestD2CrowRepoGetStatisticsFailsOnDBError(t *testing.T) {
	r := D2CrowRepoNewRepository(t)
	stats, err := r.GetStatistics(context.Background(), "agent-1")
	if err == nil {
		t.Fatal("expected error from GetStatistics with no DB expectations, got nil")
	}
	if stats != nil {
		t.Fatalf("expected nil stats on error, got %+v", stats)
	}
}
