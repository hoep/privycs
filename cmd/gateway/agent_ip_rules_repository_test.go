package main

// Sqlmock tests for agent_ip_rules_repository.go.
//
// Covers every exported method (ListForAgent, Get, Create, Update, SetEnabled,
// Delete) plus the NewAgentIPRulesRepository constructor, IsValidIPRuleAction,
// and the nullStringPtr / ternaryString helpers. Column order in the mocked
// rows mirrors the 16-column SELECT and scanIPRule Scan destinations exactly.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/testutil"
)

func newAgentIPRulesRepoForTest(t *testing.T) (*AgentIPRulesRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	repo, err := NewAgentIPRulesRepository(&ConnectionPoolManager{currentDB: db})
	if err != nil {
		t.Fatalf("NewAgentIPRulesRepository: %v", err)
	}
	return repo, mock
}

// ipRuleCols mirrors the SELECT column order in ListForAgent/Get and the Scan
// destinations in scanIPRule (16 columns).
var ipRuleCols = []string{
	"id", "agent_id", "rule_name", "description",
	"from_cidr_text", "to_cidr_text",
	"fwmark", "fwmask", "priority", "action", "table_id", "enabled",
	"created_at", "updated_at", "created_by", "updated_by",
}

// ipRuleFullRow returns a single row with all nullable fields populated so every
// unwrap branch in scanIPRule fires.
func ipRuleFullRow(id, agentID string) *sqlmock.Rows {
	now := time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC)
	createdBy := uuid.New()
	updatedBy := uuid.New()
	return sqlmock.NewRows(ipRuleCols).AddRow(
		id, agentID, "block-lan", "desc text",
		"10.0.0.0/24", "192.168.0.0/16",
		int64(100), int64(255), 1000, "lookup", 200, true,
		now, now, createdBy, updatedBy,
	)
}

// ipRuleNullRow returns a row with every nullable column NULL so the negative
// branches of scanIPRule fire (Description/FromCIDR/ToCIDR/Fwmark/Fwmask/TableID
// stay nil; CreatedBy/UpdatedBy stay nil).
func ipRuleNullRow(id, agentID string) *sqlmock.Rows {
	now := time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows(ipRuleCols).AddRow(
		id, agentID, "min-rule", nil,
		nil, nil,
		nil, nil, 500, "blackhole", nil, false,
		now, now, nil, nil,
	)
}

// ===== Constructor =====

func TestAgentIPRules_NewRepo_NilPool(t *testing.T) {
	t.Parallel()
	if _, err := NewAgentIPRulesRepository(nil); err == nil {
		t.Fatal("expected error for nil pool")
	}
}

func TestAgentIPRules_NewRepo_NilDB(t *testing.T) {
	t.Parallel()
	if _, err := NewAgentIPRulesRepository(&ConnectionPoolManager{currentDB: nil}); err == nil {
		t.Fatal("expected error for pool without database")
	}
}

func TestAgentIPRules_NewRepo_Happy(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	repo, err := NewAgentIPRulesRepository(&ConnectionPoolManager{currentDB: db})
	if err != nil || repo == nil {
		t.Fatalf("expected repo, got repo=%v err=%v", repo, err)
	}
}

// ===== IsValidIPRuleAction =====

func TestAgentIPRules_IsValidIPRuleAction(t *testing.T) {
	t.Parallel()
	valid := []string{"lookup", "blackhole", "unreachable", "prohibit"}
	for _, s := range valid {
		if !IsValidIPRuleAction(s) {
			t.Errorf("%q should be valid", s)
		}
	}
	invalid := []string{"", "drop", "LOOKUP", "accept"}
	for _, s := range invalid {
		if IsValidIPRuleAction(s) {
			t.Errorf("%q should be invalid", s)
		}
	}
}

// ===== ListForAgent =====

func TestAgentIPRules_ListForAgent_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	rows := ipRuleFullRow("11111111-1111-1111-1111-111111111111", "agent-1")
	// Second row with NULLs to exercise the negative scan branches.
	now := time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC)
	rows.AddRow(
		"22222222-2222-2222-2222-222222222222", "agent-1", "min-rule", nil,
		nil, nil,
		nil, nil, 500, "blackhole", nil, false,
		now, now, nil, nil,
	)
	// enabledOnly=false -> no "AND enabled = true" clause.
	mock.ExpectQuery(`FROM agent_ip_rules\s+WHERE agent_id = \$1\s+ORDER BY priority ASC`).
		WithArgs("agent-1").
		WillReturnRows(rows)

	got, err := r.ListForAgent(context.Background(), "agent-1", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].RuleName != "block-lan" || got[0].FromCIDR == nil || *got[0].FromCIDR != "10.0.0.0/24" {
		t.Errorf("row0 not unwrapped: %+v", got[0])
	}
	if got[0].Fwmark == nil || *got[0].Fwmark != 100 || got[0].TableID == nil || *got[0].TableID != 200 {
		t.Errorf("row0 numeric pointers not unwrapped: %+v", got[0])
	}
	if got[0].CreatedBy == nil {
		t.Errorf("row0 CreatedBy not unwrapped")
	}
	// Row1 nullable fields must remain nil.
	if got[1].Description != nil || got[1].FromCIDR != nil || got[1].Fwmark != nil || got[1].TableID != nil {
		t.Errorf("row1 nulls not nil: %+v", got[1])
	}
}

func TestAgentIPRules_ListForAgent_EnabledOnly(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	mock.ExpectQuery(`WHERE agent_id = \$1\s+AND enabled = true\s+ORDER BY priority ASC`).
		WithArgs("agent-1").
		WillReturnRows(ipRuleFullRow("33333333-3333-3333-3333-333333333333", "agent-1"))
	got, err := r.ListForAgent(context.Background(), "agent-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestAgentIPRules_ListForAgent_Empty(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	mock.ExpectQuery(`FROM agent_ip_rules`).
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows(ipRuleCols))
	got, err := r.ListForAgent(context.Background(), "agent-x", false)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected non-nil empty slice")
	}
	if len(got) != 0 {
		t.Errorf("len = %d", len(got))
	}
}

func TestAgentIPRules_ListForAgent_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	mock.ExpectQuery(`FROM agent_ip_rules`).WillReturnError(errors.New("boom"))
	if _, err := r.ListForAgent(context.Background(), "agent-1", false); err == nil {
		t.Fatal("expected query error")
	}
}

func TestAgentIPRules_ListForAgent_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	// Single-column row -> scan destination mismatch -> scanIPRule returns error.
	mock.ExpectQuery(`FROM agent_ip_rules`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("only-one-col"))
	if _, err := r.ListForAgent(context.Background(), "agent-1", false); err == nil {
		t.Fatal("expected scan error")
	}
}

// ===== Get =====

func TestAgentIPRules_Get_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM agent_ip_rules\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(ipRuleNullRow(id.String(), "agent-1"))
	got, err := r.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.RuleName != "min-rule" || got.Action != "blackhole" {
		t.Errorf("got = %+v", got)
	}
	if got.Description != nil || got.Fwmark != nil || got.CreatedBy != nil {
		t.Errorf("null fields should stay nil: %+v", got)
	}
}

func TestAgentIPRules_Get_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM agent_ip_rules\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(ipRuleCols)) // empty -> sql.ErrNoRows
	_, err := r.Get(context.Background(), id)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestAgentIPRules_Get_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM agent_ip_rules`).WithArgs(id).WillReturnError(errors.New("boom"))
	if _, err := r.Get(context.Background(), id); err == nil {
		t.Fatal("expected db error")
	}
}

// ===== Create =====

func TestAgentIPRules_Create_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	now := time.Date(2026, 6, 19, 9, 0, 0, 0, time.UTC)
	from := "10.0.0.0/24"
	// RETURNING created_at, updated_at -> 2 columns.
	mock.ExpectQuery(`INSERT INTO agent_ip_rules.*RETURNING created_at, updated_at`).
		WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(now, now))
	rule := &AgentIPRule{
		AgentID:  "agent-1",
		RuleName: "block-lan",
		FromCIDR: &from,
		Priority: 1000,
		Action:   "lookup",
		Enabled:  true,
	}
	if err := r.Create(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	if rule.ID == uuid.Nil {
		t.Error("ID should be generated server-side")
	}
	if !rule.CreatedAt.Equal(now) || !rule.UpdatedAt.Equal(now) {
		t.Errorf("timestamps not taken from RETURNING: %+v", rule)
	}
}

func TestAgentIPRules_Create_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO agent_ip_rules`).WillReturnError(errors.New("boom"))
	rule := &AgentIPRule{AgentID: "agent-1", RuleName: "x", Action: "lookup"}
	if err := r.Create(context.Background(), rule); err == nil {
		t.Fatal("expected create error")
	}
}

// ===== Update =====

func TestAgentIPRules_Update_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	now := time.Date(2026, 6, 19, 10, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`UPDATE agent_ip_rules SET.*WHERE id = \$1\s+RETURNING updated_at`).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now))
	rule := &AgentIPRule{ID: id, AgentID: "agent-1", RuleName: "renamed", Action: "lookup", Priority: 5}
	if err := r.Update(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	if !rule.UpdatedAt.Equal(now) {
		t.Errorf("UpdatedAt not taken from RETURNING: %v", rule.UpdatedAt)
	}
}

func TestAgentIPRules_Update_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`UPDATE agent_ip_rules SET`).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"})) // empty -> sql.ErrNoRows
	rule := &AgentIPRule{ID: id, RuleName: "x", Action: "lookup"}
	if err := r.Update(context.Background(), rule); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestAgentIPRules_Update_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	mock.ExpectQuery(`UPDATE agent_ip_rules SET`).WillReturnError(errors.New("boom"))
	rule := &AgentIPRule{ID: uuid.New(), RuleName: "x", Action: "lookup"}
	if err := r.Update(context.Background(), rule); err == nil {
		t.Fatal("expected update error")
	}
}

// ===== SetEnabled =====

func TestAgentIPRules_SetEnabled_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	updatedBy := uuid.New()
	mock.ExpectExec(`UPDATE agent_ip_rules\s+SET enabled = \$2, updated_at = NOW\(\), updated_by = \$3\s+WHERE id = \$1`).
		WithArgs(id, true, updatedBy).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.SetEnabled(context.Background(), id, true, &updatedBy); err != nil {
		t.Fatal(err)
	}
}

func TestAgentIPRules_SetEnabled_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE agent_ip_rules`).
		WithArgs(id, false, nil).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.SetEnabled(context.Background(), id, false, nil); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestAgentIPRules_SetEnabled_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	mock.ExpectExec(`UPDATE agent_ip_rules`).WillReturnError(errors.New("boom"))
	if err := r.SetEnabled(context.Background(), uuid.New(), true, nil); err == nil {
		t.Fatal("expected exec error")
	}
}

// ===== Delete =====

func TestAgentIPRules_Delete_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`DELETE FROM agent_ip_rules WHERE id = \$1`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.Delete(context.Background(), id); err != nil {
		t.Fatal(err)
	}
}

func TestAgentIPRules_Delete_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`DELETE FROM agent_ip_rules`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.Delete(context.Background(), id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestAgentIPRules_Delete_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAgentIPRulesRepoForTest(t)
	mock.ExpectExec(`DELETE FROM agent_ip_rules`).WillReturnError(errors.New("boom"))
	if err := r.Delete(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected delete error")
	}
}

// ===== Helpers =====

func TestAgentIPRules_NullStringPtr(t *testing.T) {
	t.Parallel()
	if nullStringPtr(nil) != nil {
		t.Error("nil pointer should map to nil")
	}
	empty := ""
	if nullStringPtr(&empty) != nil {
		t.Error("empty string should map to nil")
	}
	val := "10.0.0.0/8"
	if got := nullStringPtr(&val); got != "10.0.0.0/8" {
		t.Errorf("non-empty string should round-trip, got %v", got)
	}
}

func TestAgentIPRules_TernaryString(t *testing.T) {
	t.Parallel()
	if ternaryString(true, "a", "b") != "a" {
		t.Error("true should pick ifTrue")
	}
	if ternaryString(false, "a", "b") != "b" {
		t.Error("false should pick ifFalse")
	}
}
