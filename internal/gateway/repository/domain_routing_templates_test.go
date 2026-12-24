package repository

// Addendum to domain_routing_repository_test.go (F-26) covering the 13
// functions in the Template subsystem + CreateGroupFromPreset/Template +
// ListAllGroups + GetEnabledGroupsForAgent.
//
// Helpful patterns:
// - CreateGroupFromPreset has two paths: DB-backed template (delegates to
//   CreateGroupFromTemplate) OR hardcoded preset (full tx with N domain
//   INSERTs + M CIDR INSERTs). We test the hardcoded path via a known
//   preset from GetPresetServiceGroups and the unknown-preset error path.
// - Template-read methods (GetTemplate / GetTemplateByName / ListTemplates)
//   all call ListTemplateDomains() internally per template row -- per-row
//   follow-up query expectations are required.
// - DeleteTemplate does a 2-query check-then-delete with an is_builtin
//   guard test case.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// 13-column SELECT used by ListAllGroups + GetEnabledGroupsForAgent.
var drGroupColsFull = []string{
	"id", "agent_id", "group_name", "description",
	"exit_protocol", "exit_id", "enabled", "template_id",
	"dns_intercept_enabled", "auto_resolve_enabled", "conntrack_discovery_enabled",
	"created_at", "updated_at",
}

// 9-column SELECT used by all template-read methods.
var drTemplateCols = []string{
	"id", "name", "display_name", "description", "icon",
	"category", "is_builtin", "created_at", "updated_at",
}

// 5-column SELECT used by ListTemplateDomains (entry_type COALESCE'd to 'domain').
var drTemplateDomainCols = []string{
	"id", "template_id", "domain_pattern", "entry_type", "created_at",
}

// ============================================================================
// CreateGroupFromPreset -- 2 paths: DB-backed template OR hardcoded fallback
// ============================================================================

func TestDomainRoutingRepo_CreateGroupFromPreset_DBTemplatePath(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now().Truncate(time.Second)

	// Step 1: GetTemplateByName SELECT -> finds template
	mock.ExpectQuery(`FROM domain_service_templates\s+WHERE name = \$1`).
		WithArgs("netflix").
		WillReturnRows(sqlmock.NewRows(drTemplateCols).AddRow(
			42, "netflix", "Netflix", "Streaming", "film",
			"streaming", true, now, now,
		))
	// Step 2: ListTemplateDomains (called from GetTemplateByName) -> empty
	mock.ExpectQuery(`FROM domain_service_template_domains\s+WHERE template_id = \$1`).
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols))
	// Step 3: CreateGroupFromTemplate -> GetTemplate -> SELECT template (id) + ListTemplateDomains
	mock.ExpectQuery(`FROM domain_service_templates\s+WHERE id = \$1`).
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows(drTemplateCols).AddRow(
			42, "netflix", "Netflix", "Streaming", "film",
			"streaming", true, now, now,
		))
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols))
	// Step 4: tx Begin + INSERT group + Commit
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO domain_routing_groups`).
		WithArgs("agent-1", "Netflix", "Streaming", "wireguard", 7, 42, true, true, false).
		WillReturnRows(sqlmock.NewRows(drGroupColsFull).AddRow(
			100, "agent-1", "Netflix", "Streaming",
			"wireguard", 7, true, 42,
			true, true, false, now, now,
		))
	// No domain inserts because template had 0 domains
	mock.ExpectCommit()
	// Step 5: ListRules after commit -> empty (returns nil slice)
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WithArgs(100).
		WillReturnRows(sqlmock.NewRows(drRuleCols))

	got, err := r.CreateGroupFromPreset(context.Background(), "agent-1", "netflix", "wireguard", 7, NewGroupOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 100 || got.GroupName != "Netflix" {
		t.Errorf("got = %+v", got)
	}
}

func TestDomainRoutingRepo_CreateGroupFromPreset_HardcodedFallback(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now().Truncate(time.Second)

	// Step 1: GetTemplateByName -> NOT found -> fall back to hardcoded preset
	mock.ExpectQuery(`FROM domain_service_templates\s+WHERE name = \$1`).
		WithArgs("youtube").
		WillReturnError(sql.ErrNoRows)

	// Step 2: tx Begin
	mock.ExpectBegin()
	// Step 3: INSERT group
	mock.ExpectQuery(`INSERT INTO domain_routing_groups`).
		WillReturnRows(sqlmock.NewRows(drGroupColsFull).AddRow(
			200, "agent-1", "YouTube", "YouTube video streaming domains (DNS-based, shares Google infrastructure)",
			"wireguard", 7, true, nil,
			true, true, false, now, now,
		))
	// Step 4: N domain INSERTs (youtube has 7 domains, 0 CIDRs)
	preset := lookupPreset(t, "youtube")
	for range preset.Domains {
		mock.ExpectExec(`INSERT INTO domain_routing_rules.*rule_type.*VALUES \(\$1, \$2, 'domain'\)`).
			WillReturnResult(sqlmock.NewResult(1, 1))
	}
	// youtube has no CIDRs -> no CIDR loop expectations
	mock.ExpectCommit()
	// Step 5: ListRules follow-up
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WithArgs(200).
		WillReturnRows(sqlmock.NewRows(drRuleCols))

	got, err := r.CreateGroupFromPreset(context.Background(), "agent-1", "youtube", "wireguard", 7, NewGroupOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 200 {
		t.Errorf("ID = %d", got.ID)
	}
}

func TestDomainRoutingRepo_CreateGroupFromPreset_NetflixWithCIDRs(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now().Truncate(time.Second)

	// Force the hardcoded path by returning ErrNoRows from template lookup.
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO domain_routing_groups`).
		WillReturnRows(sqlmock.NewRows(drGroupColsFull).AddRow(
			300, "agent-1", "Netflix", "desc",
			"wireguard", 1, true, nil,
			true, true, false, now, now,
		))
	preset := lookupPreset(t, "netflix")
	if len(preset.CIDRs) == 0 {
		t.Skip("netflix preset has no CIDRs anymore -- test premise invalidated")
	}
	for range preset.Domains {
		mock.ExpectExec(`INSERT INTO domain_routing_rules.*rule_type.*'domain'`).
			WillReturnResult(sqlmock.NewResult(1, 1))
	}
	for range preset.CIDRs {
		mock.ExpectExec(`INSERT INTO domain_routing_rules.*rule_type.*'ip_range'`).
			WillReturnResult(sqlmock.NewResult(1, 1))
	}
	mock.ExpectCommit()
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WillReturnRows(sqlmock.NewRows(drRuleCols))

	got, err := r.CreateGroupFromPreset(context.Background(), "agent-1", "netflix", "wireguard", 1, NewGroupOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 300 {
		t.Errorf("ID = %d", got.ID)
	}
}

func TestDomainRoutingRepo_CreateGroupFromPreset_UnknownPreset(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	// Template lookup fails AND preset name doesn't match any hardcoded one -> error.
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(sql.ErrNoRows)
	_, err := r.CreateGroupFromPreset(context.Background(), "agent-1", "definitely-not-a-preset", "wireguard", 1, NewGroupOptions{})
	if err == nil {
		t.Fatal("expected 'unknown preset' error")
	}
}

func TestDomainRoutingRepo_CreateGroupFromPreset_BeginError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin().WillReturnError(errors.New("begin boom"))
	if _, err := r.CreateGroupFromPreset(context.Background(), "agent-1", "youtube", "wireguard", 1, NewGroupOptions{}); err == nil {
		t.Fatal("expected begin error")
	}
}

// lookupPreset finds a preset by name from GetPresetServiceGroups(). Fails
// the test if the named preset has been removed from the catalog.
func lookupPreset(t *testing.T, name string) *DomainRoutingPreset {
	t.Helper()
	for _, p := range GetPresetServiceGroups() {
		if p.Name == name {
			return &p
		}
	}
	t.Fatalf("preset %q not in catalog", name)
	return nil
}

// ============================================================================
// CreateGroupFromTemplate (called directly, not via Preset)
// ============================================================================

func TestDomainRoutingRepo_CreateGroupFromTemplate_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now().Truncate(time.Second)
	// GetTemplate: SELECT template
	mock.ExpectQuery(`FROM domain_service_templates\s+WHERE id = \$1`).
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows(drTemplateCols).AddRow(
			42, "custom", "Custom Template", "desc", "icon",
			"category", false, now, now,
		))
	// GetTemplate -> ListTemplateDomains (2 domains, mixed entry_type)
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols).
			AddRow(1, 42, "example.com", "domain", now).
			AddRow(2, 42, "10.0.0.0/24", "ip_range", now))
	// tx Begin + INSERT group
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO domain_routing_groups.*template_id`).
		WithArgs("agent-1", "Custom Template", "desc", "wireguard", 5, 42, true, true, false).
		WillReturnRows(sqlmock.NewRows(drGroupColsFull).AddRow(
			999, "agent-1", "Custom Template", "desc",
			"wireguard", 5, true, 42,
			true, true, false, now, now,
		))
	// 2 rule INSERTs (one per template domain)
	mock.ExpectExec(`INSERT INTO domain_routing_rules.*VALUES \(\$1, \$2, \$3\)`).
		WithArgs(999, "example.com", "domain").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO domain_routing_rules`).
		WithArgs(999, "10.0.0.0/24", "ip_range").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WithArgs(999).
		WillReturnRows(sqlmock.NewRows(drRuleCols))

	got, err := r.CreateGroupFromTemplate(context.Background(), "agent-1", 42, "wireguard", 5, NewGroupOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 999 {
		t.Errorf("ID = %d", got.ID)
	}
}

func TestDomainRoutingRepo_CreateGroupFromTemplate_TemplateNotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(sql.ErrNoRows)
	if _, err := r.CreateGroupFromTemplate(context.Background(), "agent-1", 99, "wireguard", 1, NewGroupOptions{}); err == nil {
		t.Fatal("expected template-not-found error")
	}
}

// ============================================================================
// ListAllGroups (admin view across all agents)
// ============================================================================

func TestDomainRoutingRepo_ListAllGroups_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups\s+ORDER BY agent_id, group_name`).
		WillReturnRows(drGroupRowGet(1, "netflix").AddRow(
			2, "agent-2", "spotify", "",
			"wireguard", 8, false, nil,
			false, false, false, nil, nil, time.Now(), time.Now(),
		))
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1`).
		WithArgs(1).WillReturnRows(drRuleRow(10, 1, "netflix.com"))
	mock.ExpectQuery(`FROM domain_routing_rules`).
		WithArgs(2).WillReturnRows(sqlmock.NewRows(drRuleCols))
	got, err := r.ListAllGroups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestDomainRoutingRepo_ListAllGroups_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.ListAllGroups(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_ListAllGroups_RulesError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(drGroupRowGet(1, "x"))
	mock.ExpectQuery(`FROM domain_routing_rules`).WillReturnError(errors.New("rules boom"))
	if _, err := r.ListAllGroups(context.Background()); err == nil {
		t.Fatal("expected error from nested ListRules")
	}
}

// ============================================================================
// GetEnabledGroupsForAgent -- uses its OWN rule query (enabled=true), not ListRules
// ============================================================================

func TestDomainRoutingRepo_GetEnabledGroupsForAgent_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups\s+WHERE agent_id = \$1 AND enabled = true`).
		WithArgs("agent-1").
		WillReturnRows(drGroupRow(1, "netflix"))
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1 AND enabled = true`).
		WithArgs(1).
		WillReturnRows(drRuleRow(10, 1, "netflix.com"))
	got, err := r.GetEnabledGroupsForAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got[0].Rules) != 1 {
		t.Errorf("got = %+v", got)
	}
}

func TestDomainRoutingRepo_GetEnabledGroupsForAgent_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.GetEnabledGroupsForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_GetEnabledGroupsForAgent_RulesError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(drGroupRow(1, "x"))
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id = \$1 AND enabled = true`).
		WillReturnError(errors.New("rules boom"))
	if _, err := r.GetEnabledGroupsForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// ListTemplates (calls ListTemplateDomains per row)
// ============================================================================

func TestDomainRoutingRepo_ListTemplates_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM domain_service_templates\s+ORDER BY is_builtin DESC`).
		WillReturnRows(sqlmock.NewRows(drTemplateCols).
			AddRow(1, "netflix", "Netflix", "Streaming", "film", "streaming", true, now, now).
			AddRow(2, "custom", "Custom", "", "", "", false, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).WithArgs(1).
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols).
			AddRow(10, 1, "netflix.com", "domain", now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).WithArgs(2).
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols))
	got, err := r.ListTemplates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || len(got[0].Domains) != 1 {
		t.Errorf("got = %+v", got)
	}
}

func TestDomainRoutingRepo_ListTemplates_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(errors.New("boom"))
	if _, err := r.ListTemplates(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_ListTemplates_DomainsError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now()
	mock.ExpectQuery(`FROM domain_service_templates`).
		WillReturnRows(sqlmock.NewRows(drTemplateCols).
			AddRow(1, "x", "X", "", "", "", false, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WillReturnError(errors.New("domains boom"))
	if _, err := r.ListTemplates(context.Background()); err == nil {
		t.Fatal("expected nested ListTemplateDomains error")
	}
}

// ============================================================================
// GetTemplate / GetTemplateByName
// ============================================================================

func TestDomainRoutingRepo_GetTemplate_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now()
	mock.ExpectQuery(`FROM domain_service_templates\s+WHERE id = \$1`).WithArgs(1).
		WillReturnRows(sqlmock.NewRows(drTemplateCols).
			AddRow(1, "netflix", "Netflix", "desc", "icon", "streaming", true, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).WithArgs(1).
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols).
			AddRow(10, 1, "netflix.com", "domain", now))
	got, err := r.GetTemplate(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "netflix" || len(got.Domains) != 1 {
		t.Errorf("got = %+v", got)
	}
}

func TestDomainRoutingRepo_GetTemplate_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(sql.ErrNoRows)
	_, err := r.GetTemplate(context.Background(), 99)
	if err == nil || err.Error() != "not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDomainRoutingRepo_GetTemplate_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(errors.New("boom"))
	if _, err := r.GetTemplate(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_GetTemplate_DomainsError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now()
	mock.ExpectQuery(`FROM domain_service_templates`).
		WillReturnRows(sqlmock.NewRows(drTemplateCols).
			AddRow(1, "x", "X", "", "", "", false, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WillReturnError(errors.New("domains boom"))
	if _, err := r.GetTemplate(context.Background(), 1); err == nil {
		t.Fatal("expected nested error")
	}
}

func TestDomainRoutingRepo_GetTemplateByName_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now()
	mock.ExpectQuery(`FROM domain_service_templates\s+WHERE name = \$1`).WithArgs("custom").
		WillReturnRows(sqlmock.NewRows(drTemplateCols).
			AddRow(5, "custom", "Custom", "", "", "", false, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols))
	got, err := r.GetTemplateByName(context.Background(), "custom")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 5 {
		t.Errorf("ID = %d", got.ID)
	}
}

func TestDomainRoutingRepo_GetTemplateByName_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(sql.ErrNoRows)
	_, err := r.GetTemplateByName(context.Background(), "missing")
	if err == nil || err.Error() != "not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDomainRoutingRepo_GetTemplateByName_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_templates`).WillReturnError(errors.New("boom"))
	if _, err := r.GetTemplateByName(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_GetTemplateByName_DomainsError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now()
	mock.ExpectQuery(`FROM domain_service_templates`).
		WillReturnRows(sqlmock.NewRows(drTemplateCols).
			AddRow(1, "x", "X", "", "", "", false, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WillReturnError(errors.New("domains boom"))
	if _, err := r.GetTemplateByName(context.Background(), "x"); err == nil {
		t.Fatal("expected nested error")
	}
}

// ============================================================================
// CreateTemplate / UpdateTemplate / DeleteTemplate
// ============================================================================

func TestDomainRoutingRepo_CreateTemplate_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO domain_service_templates.*is_builtin.*VALUES.*false`).
		WithArgs("mytpl", "My Template", "desc", "icon", "cat").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(7, now, now))
	tmpl := &DomainServiceTemplate{
		Name: "mytpl", DisplayName: "My Template", Description: "desc",
		Icon: "icon", Category: "cat",
	}
	if err := r.CreateTemplate(context.Background(), tmpl); err != nil {
		t.Fatal(err)
	}
	if tmpl.ID != 7 {
		t.Errorf("ID = %d", tmpl.ID)
	}
}

func TestDomainRoutingRepo_CreateTemplate_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`INSERT INTO domain_service_templates`).WillReturnError(errors.New("boom"))
	if err := r.CreateTemplate(context.Background(), &DomainServiceTemplate{Name: "x"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_UpdateTemplate_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`UPDATE domain_service_templates\s+SET display_name = \$2`).
		WithArgs(1, "newname", "newdesc", "newicon", "newcat").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateTemplate(context.Background(), 1, "newname", "newdesc", "newicon", "newcat"); err != nil {
		t.Fatal(err)
	}
}

func TestDomainRoutingRepo_UpdateTemplate_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`UPDATE domain_service_templates`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.UpdateTemplate(context.Background(), 1, "n", "d", "i", "c")
	if err == nil || err.Error() != "not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDomainRoutingRepo_UpdateTemplate_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`UPDATE domain_service_templates`).WillReturnError(errors.New("boom"))
	if err := r.UpdateTemplate(context.Background(), 1, "n", "d", "i", "c"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_DeleteTemplate_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	// Step 1: SELECT is_builtin -> false
	mock.ExpectQuery(`SELECT is_builtin FROM domain_service_templates WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"is_builtin"}).AddRow(false))
	// Step 2: DELETE
	mock.ExpectExec(`DELETE FROM domain_service_templates WHERE id = \$1`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteTemplate(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
}

func TestDomainRoutingRepo_DeleteTemplate_BuiltinRejected(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`SELECT is_builtin FROM domain_service_templates`).
		WillReturnRows(sqlmock.NewRows([]string{"is_builtin"}).AddRow(true))
	// No DELETE expected — production rejects with "cannot delete built-in template"
	err := r.DeleteTemplate(context.Background(), 1)
	if err == nil {
		t.Fatal("expected built-in rejection")
	}
}

func TestDomainRoutingRepo_DeleteTemplate_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`SELECT is_builtin FROM domain_service_templates`).
		WillReturnError(sql.ErrNoRows)
	err := r.DeleteTemplate(context.Background(), 99)
	if err == nil || err.Error() != "not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDomainRoutingRepo_DeleteTemplate_CheckError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`SELECT is_builtin`).WillReturnError(errors.New("check boom"))
	if err := r.DeleteTemplate(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_DeleteTemplate_DeleteError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`SELECT is_builtin`).
		WillReturnRows(sqlmock.NewRows([]string{"is_builtin"}).AddRow(false))
	mock.ExpectExec(`DELETE FROM domain_service_templates`).WillReturnError(errors.New("delete boom"))
	if err := r.DeleteTemplate(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_DeleteTemplate_DeleteRowsZero(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`SELECT is_builtin`).
		WillReturnRows(sqlmock.NewRows([]string{"is_builtin"}).AddRow(false))
	mock.ExpectExec(`DELETE FROM domain_service_templates`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.DeleteTemplate(context.Background(), 1)
	if err == nil || err.Error() != "not found" {
		t.Errorf("err = %v", err)
	}
}

// ============================================================================
// ListTemplateDomains / AddTemplateDomain / RemoveTemplateDomain
// ============================================================================

func TestDomainRoutingRepo_ListTemplateDomains_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now()
	mock.ExpectQuery(`FROM domain_service_template_domains\s+WHERE template_id = \$1`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols).
			AddRow(10, 1, "example.com", "domain", now).
			AddRow(11, 1, "10.0.0.0/24", "ip_range", now))
	got, err := r.ListTemplateDomains(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].EntryType != "ip_range" {
		t.Errorf("got = %+v", got)
	}
}

func TestDomainRoutingRepo_ListTemplateDomains_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_template_domains`).WillReturnError(errors.New("boom"))
	if _, err := r.ListTemplateDomains(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_ListTemplateDomains_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.ListTemplateDomains(context.Background(), 1); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestDomainRoutingRepo_AddTemplateDomain_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO domain_service_template_domains.*VALUES \(\$1, \$2, \$3\).*RETURNING`).
		WithArgs(1, "example.com", "domain").
		WillReturnRows(sqlmock.NewRows(drTemplateDomainCols).
			AddRow(10, 1, "example.com", "domain", now))
	got, err := r.AddTemplateDomain(context.Background(), 1, "example.com", "domain")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 10 {
		t.Errorf("ID = %d", got.ID)
	}
}

func TestDomainRoutingRepo_AddTemplateDomain_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectQuery(`INSERT INTO domain_service_template_domains`).WillReturnError(errors.New("boom"))
	if _, err := r.AddTemplateDomain(context.Background(), 1, "x", "domain"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_RemoveTemplateDomain_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`DELETE FROM domain_service_template_domains WHERE id = \$1`).
		WithArgs(10).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.RemoveTemplateDomain(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
}

func TestDomainRoutingRepo_RemoveTemplateDomain_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`DELETE FROM domain_service_template_domains`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.RemoveTemplateDomain(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestDomainRoutingRepo_RemoveTemplateDomain_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDomainRoutingRepository(db)
	mock.ExpectExec(`DELETE FROM domain_service_template_domains`).
		WillReturnError(errors.New("boom"))
	if err := r.RemoveTemplateDomain(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}
