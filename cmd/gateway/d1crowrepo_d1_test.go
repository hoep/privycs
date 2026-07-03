package main

// Tests for the GetActiveDecisions / GetAlerts / GetStatistics functions in
// cmd/gateway/crowdsec_repository.go.
//
// Strategy: reuse the existing newCrowdSecRepoForTest helper (defined in
// crowdsec_repository_history_test.go) which returns a *CrowdSecRepository
// backed by a fresh sqlmock DB. With no expectations registered, the first
// query in each function errors out and the function returns its
// documented error.

import (
	"context"
	"testing"
)

func TestD1CrowRepo_GetActiveDecisions_DBError(t *testing.T) {
	t.Parallel()
	r, _ := newCrowdSecRepoForTest(t)
	ctx := context.Background()

	decisions, err := r.GetActiveDecisions(ctx, "agent-1")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if decisions != nil {
		t.Errorf("expected nil decisions on error, got %+v", decisions)
	}
}

func TestD1CrowRepo_GetAlerts_DBError(t *testing.T) {
	t.Parallel()
	r, _ := newCrowdSecRepoForTest(t)
	ctx := context.Background()

	alerts, err := r.GetAlerts(ctx, "agent-1", 50)
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if alerts != nil {
		t.Errorf("expected nil alerts on error, got %+v", alerts)
	}
}

func TestD1CrowRepo_GetStatistics_DBError(t *testing.T) {
	t.Parallel()
	r, _ := newCrowdSecRepoForTest(t)
	ctx := context.Background()

	stats, err := r.GetStatistics(ctx, "agent-1")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if stats != nil {
		t.Errorf("expected nil stats on error, got %+v", stats)
	}
}
