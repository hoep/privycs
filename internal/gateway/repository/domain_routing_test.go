package repository

// Tests for domain_routing_repository.go: domain_routing_groups +
// domain_routing_rules CRUD plus the pure GetPresetServiceGroups() helper.
//
// The repo uses a simple `db *sql.DB` field (no closure / no pool wrapper),
// so the test helper is just `NewDomainRoutingRepository(db)`. ListGroups
// and GetGroup transitively call ListRules — sqlmock expectations have to
// queue the rules query AFTER each groups query in matching order.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// drGroupCols mirrors ListGroups' SELECT (13 cols). GetGroup returns 2 more
// (twin-sync) columns — see drGroupColsGet.
var drGroupCols = []string{
	"id", "agent_id", "group_name", "description",
	"exit_protocol", "exit_id", "enabled", "template_id",
	"dns_intercept_enabled", "auto_resolve_enabled", "conntrack_discovery_enabled",
	"created_at", "updated_at",
}

// drRuleCols mirrors the SELECT column order in ListRules / AddRule.
var drRuleCols = []string{
	"id", "group_id", "domain_pattern", "rule_type", "enabled", "created_at",
}

func drGroupRow(id int, name string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(drGroupCols).AddRow(
		id, "agent-1", name, "desc",
		"wireguard", 42, true, nil,
		true, true, false,
		now, now,
	)
}

// drGroupColsGet mirrors GetGroup's SELECT, which additionally returns the
// twin-sync columns source_group_id + learned_ips_synced_at (15 cols).
var drGroupColsGet = []string{
	"id", "agent_id", "group_name", "description",
	"exit_protocol", "exit_id", "enabled", "template_id",
	"dns_intercept_enabled", "auto_resolve_enabled", "conntrack_discovery_enabled",
	"source_group_id", "learned_ips_synced_at",
	"created_at", "updated_at",
}

func drGroupRowGet(id int, name string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(drGroupColsGet).AddRow(
		id, "agent-1", name, "desc",
		"wireguard", 42, true, nil,
		true, true, false,
		nil, nil,
		now, now,
	)
}

func drRuleRow(id, groupID int, pattern string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(drRuleCols).AddRow(id, groupID, pattern, "domain", true, now)
}

// ============================================================================
// ListGroups
// ============================================================================

func TestDomainRoutingRepo_ListGroups_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)

	mock.ExpectQuery(`FROM domain_routing_groups\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(drGroupRowGet(1, "netflix").AddRow(
			2, "agent-1", "youtube", "desc",
			"wireguard", 7, true, nil,
			true, true, false,
			nil, nil,
			time.Now(), time.Now(),
		))
	// ListGroups loops groups and calls ListRules for each in order.
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WithArgs(1).WillReturnRows(drRuleRow(10, 1, "netflix.com"))
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WithArgs(2).WillReturnRows(sqlmock.NewRows(drRuleCols))

	got, err := r.ListGroups(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d want 2", len(got))
	}
	if got[0].GroupName != "netflix" || len(got[0].Rules) != 1 {
		t.Errorf("group[0]: %+v", got[0])
	}
}

func TestDomainRoutingRepo_ListGroups_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.ListGroups(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_ListGroups_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	// Wrong column count -> scan error.
	mock.ExpectQuery(`FROM domain_routing_groups`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.ListGroups(context.Background(), "a"); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestDomainRoutingRepo_ListGroups_RulesError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).
		WillReturnRows(drGroupRowGet(1, "netflix"))
	mock.ExpectQuery(`FROM domain_routing_rules`).
		WillReturnError(errors.New("rules boom"))
	if _, err := r.ListGroups(context.Background(), "a"); err == nil {
		t.Fatal("expected error from nested ListRules")
	}
}

// ============================================================================
// GetGroup
// ============================================================================

func TestDomainRoutingRepo_GetGroup_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups\s+WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(drGroupRowGet(1, "netflix"))
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WithArgs(1).
		WillReturnRows(drRuleRow(10, 1, "netflix.com"))
	g, err := r.GetGroup(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if g.GroupName != "netflix" || len(g.Rules) != 1 {
		t.Errorf("group: %+v", g)
	}
}

func TestDomainRoutingRepo_GetGroup_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnError(sql.ErrNoRows)
	_, err := r.GetGroup(context.Background(), 99)
	if err == nil || err.Error() != "not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDomainRoutingRepo_GetGroup_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.GetGroup(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_GetGroup_RulesError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).
		WillReturnRows(drGroupRowGet(1, "netflix"))
	mock.ExpectQuery(`FROM domain_routing_rules`).
		WillReturnError(errors.New("rules boom"))
	if _, err := r.GetGroup(context.Background(), 1); err == nil {
		t.Fatal("expected error from nested ListRules")
	}
}

// ============================================================================
// CreateGroup
// ============================================================================

func TestDomainRoutingRepo_CreateGroup_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO domain_routing_groups`).
		WithArgs("agent-1", "netflix", "desc", "wireguard", 7, true,
			(*int)(nil), true, true, false).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(55, now, now))

	g := &DomainRoutingGroup{
		AgentID: "agent-1", GroupName: "netflix", Description: "desc",
		ExitProtocol: "wireguard", ExitID: 7, Enabled: true,
		DnsInterceptEnabled: true, AutoResolveEnabled: true,
	}
	if err := r.CreateGroup(context.Background(), g); err != nil {
		t.Fatal(err)
	}
	if g.ID != 55 {
		t.Errorf("ID not set: %d", g.ID)
	}
}

func TestDomainRoutingRepo_CreateGroup_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`INSERT INTO domain_routing_groups`).
		WillReturnError(errors.New("boom"))
	err := r.CreateGroup(context.Background(), &DomainRoutingGroup{AgentID: "a", GroupName: "n"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// UpdateGroup
// ============================================================================

func TestDomainRoutingRepo_UpdateGroup_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`UPDATE domain_routing_groups\s+SET group_name`).
		WithArgs(1, "n", "d", "wireguard", 7, true, true, false, true).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateGroup(context.Background(), 1, "n", "d", "wireguard", 7, true, true, false, true); err != nil {
		t.Fatal(err)
	}
}

func TestDomainRoutingRepo_UpdateGroup_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`UPDATE domain_routing_groups`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.UpdateGroup(context.Background(), 1, "n", "d", "wireguard", 7, true, true, false, true)
	if err == nil || err.Error() != "not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDomainRoutingRepo_UpdateGroup_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`UPDATE domain_routing_groups`).
		WillReturnError(errors.New("boom"))
	if err := r.UpdateGroup(context.Background(), 1, "n", "d", "x", 1, true, true, false, true); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// DeleteGroup
// ============================================================================

func TestDomainRoutingRepo_DeleteGroup_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`DELETE FROM domain_routing_groups WHERE id = \$1`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteGroup(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
}

func TestDomainRoutingRepo_DeleteGroup_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`DELETE FROM domain_routing_groups`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteGroup(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_DeleteGroup_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`DELETE FROM domain_routing_groups`).
		WillReturnError(errors.New("boom"))
	if err := r.DeleteGroup(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// ListRules
// ============================================================================

func TestDomainRoutingRepo_ListRules_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WithArgs(1).
		WillReturnRows(drRuleRow(10, 1, "a.com").AddRow(11, 1, "b.com", "domain", true, time.Now()))
	got, err := r.ListRules(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d", len(got))
	}
}

func TestDomainRoutingRepo_ListRules_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_rules`).WillReturnError(errors.New("boom"))
	if _, err := r.ListRules(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_ListRules_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_rules`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.ListRules(context.Background(), 1); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// AddRule
// ============================================================================

func TestDomainRoutingRepo_AddRule_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`INSERT INTO domain_routing_rules`).
		WithArgs(1, "netflix.com", "domain").
		WillReturnRows(drRuleRow(10, 1, "netflix.com"))
	rule, err := r.AddRule(context.Background(), 1, "netflix.com", "domain")
	if err != nil {
		t.Fatal(err)
	}
	if rule.ID != 10 || rule.DomainPattern != "netflix.com" {
		t.Errorf("rule: %+v", rule)
	}
}

func TestDomainRoutingRepo_AddRule_EmptyTypeDefaults(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	// Empty ruleType should be auto-set to "domain" before the INSERT.
	mock.ExpectQuery(`INSERT INTO domain_routing_rules`).
		WithArgs(1, "x.com", "domain").
		WillReturnRows(drRuleRow(11, 1, "x.com"))
	if _, err := r.AddRule(context.Background(), 1, "x.com", ""); err != nil {
		t.Fatal(err)
	}
}

func TestDomainRoutingRepo_AddRule_Exists(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)INSERT INTO domain_routing_rules.*WHERE NOT EXISTS`).WillReturnRows(sqlmock.NewRows(drRuleCols))
	if _, err := NewDomainRoutingRepository(db).AddRule(context.Background(), 1, "x.com", "domain"); !errors.Is(err, ErrDomainRuleExists) {
		t.Fatalf("got %v", err)
	}
}

func TestDomainRoutingRepo_AddRule_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`INSERT INTO domain_routing_rules`).
		WillReturnError(errors.New("boom"))
	if _, err := r.AddRule(context.Background(), 1, "x", "domain"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// RemoveRule
// ============================================================================

func TestDomainRoutingRepo_RemoveRule_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`(?s)DELETE FROM domain_routing_rules.*UPDATE domain_routing_groups`).
		WithArgs(10).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.RemoveRule(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
}

func TestDomainRoutingRepo_RemoveRule_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`DELETE FROM domain_routing_rules`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.RemoveRule(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_RemoveRule_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`DELETE FROM domain_routing_rules`).
		WillReturnError(errors.New("boom"))
	if err := r.RemoveRule(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// NewDomainRoutingRepository (constructor) + GetPresetServiceGroups (pure)
// ============================================================================

func TestNewDomainRoutingRepository(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	if r == nil || r.db == nil {
		t.Fatal("constructor did not initialise repo")
	}
}

func TestGetPresetServiceGroups(t *testing.T) {
	t.Parallel()
	presets := GetPresetServiceGroups()
	if len(presets) == 0 {
		t.Fatal("expected at least one preset")
	}
	// Spot-check the Netflix preset is present, well-formed, and has CIDRs.
	var seenNetflix bool
	for _, p := range presets {
		if p.Name == "netflix" {
			seenNetflix = true
			if p.DisplayName == "" || len(p.Domains) == 0 || len(p.CIDRs) == 0 {
				t.Errorf("netflix preset malformed: %+v", p)
			}
		}
		if p.Name == "" || p.DisplayName == "" {
			t.Errorf("preset missing required field: %+v", p)
		}
	}
	if !seenNetflix {
		t.Error("netflix preset missing from catalog")
	}
}
