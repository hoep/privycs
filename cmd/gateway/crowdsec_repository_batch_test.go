package main

// Tests for crowdsec_repository_batch.go's UpsertDecisionsBatch.
//
// The batch upsert internally constructs a TaxonomyRepository to classify
// scenarios. For tests that supply decisions WITHOUT scenarios, classification
// is skipped (the loop's `if d.Scenario != nil && *d.Scenario != ""` guard
// means the taxonomy repo is never queried). All tests below use nil/empty
// scenarios so we only need to mock the upsert INSERT itself.

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// makeBareDecision returns a minimal *CrowdSecDecision with nil scenario so
// the batch upsert skips taxonomy classification entirely.
func makeBareDecision(agent, ip string) *CrowdSecDecision {
	return &CrowdSecDecision{
		AgentID:      agent,
		IPAddress:    net.ParseIP(ip),
		DecisionType: "ban",
		Origin:       "crowdsec",
	}
}

func TestUpsertDecisionsBatch_Empty(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	n, err := r.UpsertDecisionsBatch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("empty batch should return 0, got %d", n)
	}
	n2, err := r.UpsertDecisionsBatch(context.Background(), []*CrowdSecDecision{})
	if err != nil || n2 != 0 {
		t.Errorf("empty slice should return 0, got %d, %v", n2, err)
	}
}

func TestUpsertDecisionsBatch_SingleChunk(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).
		WillReturnResult(sqlmock.NewResult(0, 3))

	decisions := []*CrowdSecDecision{
		makeBareDecision("a1", "1.2.3.4"),
		makeBareDecision("a1", "5.6.7.8"),
		makeBareDecision("a2", "9.10.11.12"),
	}
	n, err := r.UpsertDecisionsBatch(context.Background(), decisions)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("expected 3 affected, got %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestUpsertDecisionsBatch_ChunksByLimit(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	// chunkSize = 1500. With 1600 decisions we expect 2 ExecContext calls
	// (one full chunk of 1500, one tail of 100).
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnResult(sqlmock.NewResult(0, 1500))
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnResult(sqlmock.NewResult(0, 100))

	decisions := make([]*CrowdSecDecision, 1600)
	for i := range decisions {
		decisions[i] = makeBareDecision("a", "10.0.0.1")
	}
	n, err := r.UpsertDecisionsBatch(context.Background(), decisions)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1600 {
		t.Errorf("expected total 1600, got %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestUpsertDecisionsBatch_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).
		WillReturnError(errors.New("connection lost"))

	_, err := r.UpsertDecisionsBatch(context.Background(), []*CrowdSecDecision{
		makeBareDecision("a", "1.2.3.4"),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUpsertDecisionsBatch_PartialFailureReturnsCount(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	// First chunk succeeds, second fails. The function should return the
	// running total + the error.
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnResult(sqlmock.NewResult(0, 1500))
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnError(errors.New("boom"))

	decisions := make([]*CrowdSecDecision, 1600)
	for i := range decisions {
		decisions[i] = makeBareDecision("a", "10.0.0.1")
	}
	n, err := r.UpsertDecisionsBatch(context.Background(), decisions)
	if err == nil {
		t.Fatal("expected error from second chunk")
	}
	if n != 1500 {
		t.Errorf("partial-fail should return running total 1500, got %d", n)
	}
}
