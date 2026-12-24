package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDomainRoutingRepository_FindGroupByNameForAgent_NotFound verifies the
// ErrNoRows path returns (nil, nil) so the caller can treat "no group" as a
// non-error miss.
func TestDomainRoutingRepository_FindGroupByNameForAgent_NotFound(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT id FROM domain_routing_groups WHERE agent_id`).
		WithArgs("agent-1", "grp").
		WillReturnError(sql.ErrNoRows)
	group, err := NewDomainRoutingRepository(db).FindGroupByNameForAgent(context.Background(), "agent-1", "grp")
	if err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
	if group != nil {
		t.Fatalf("expected nil group, got %+v", group)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDomainRoutingRepository_FindGroupByNameForAgent_QueryError verifies a
// non-ErrNoRows query error is wrapped and returned.
func TestDomainRoutingRepository_FindGroupByNameForAgent_QueryError(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT id FROM domain_routing_groups WHERE agent_id`).
		WithArgs("agent-1", "grp").
		WillReturnError(errors.New("boom"))
	_, err := NewDomainRoutingRepository(db).FindGroupByNameForAgent(context.Background(), "agent-1", "grp")
	if err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDomainRoutingRepository_ListSyncedTargetGroups verifies the synced-copy
// reader scans id/agent_id/source_group_id.
func TestDomainRoutingRepository_ListSyncedTargetGroups(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM domain_routing_groups\s+WHERE source_group_id IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "source_group_id"}).
			AddRow(2, "agent-2", 1).
			AddRow(3, "agent-3", 1))
	out, err := NewDomainRoutingRepository(db).ListSyncedTargetGroups(context.Background())
	if err != nil {
		t.Fatalf("ListSyncedTargetGroups: %v", err)
	}
	if len(out) != 2 || out[0].ID != 2 || out[1].SourceGroupID != 1 {
		t.Errorf("got %+v", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDomainRoutingRepository_ListSyncedTargetGroups_Error verifies the
// query-error path.
func TestDomainRoutingRepository_ListSyncedTargetGroups_Error(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnError(errors.New("boom"))
	if _, err := NewDomainRoutingRepository(db).ListSyncedTargetGroups(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDomainRoutingRepository_CopyGroupToAgent verifies the full copy
// sequence: load source group + rules, insert the copy in a transaction,
// copy each rule, commit, and reload the new group's rules.
func TestDomainRoutingRepository_CopyGroupToAgent(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()

	groupCols := []string{
		"id", "agent_id", "group_name", "description", "exit_protocol", "exit_id",
		"enabled", "template_id", "dns_intercept_enabled", "auto_resolve_enabled",
		"conntrack_discovery_enabled", "source_group_id", "learned_ips_synced_at",
		"created_at", "updated_at",
	}
	ruleCols := []string{"id", "group_id", "domain_pattern", "rule_type", "enabled", "created_at"}
	now := time.Now()

	// GetGroup(sourceGroupID): source group row...
	mock.ExpectQuery(`FROM domain_routing_groups\s+WHERE id`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows(groupCols).
			AddRow(1, "agent-1", "grp", "desc", "wireguard", 5, true, nil, true, true, true, nil, nil, now, now))
	// ...and its rules.
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows(ruleCols).
			AddRow(10, 1, "example.com", "domain", true, now))

	// Insert the copy inside a transaction.
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO domain_routing_groups`).
		WillReturnRows(sqlmock.NewRows(groupCols).
			AddRow(2, "agent-2", "grp", "desc", "wireguard", 9, true, nil, true, true, true, 1, nil, now, now))
	mock.ExpectExec(`INSERT INTO domain_routing_rules`).
		WithArgs(2, "example.com", "domain", true).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// Reload the new group's rules.
	mock.ExpectQuery(`FROM domain_routing_rules\s+WHERE group_id`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows(ruleCols).
			AddRow(20, 2, "example.com", "domain", true, now))

	group, err := NewDomainRoutingRepository(db).CopyGroupToAgent(context.Background(), 1, "agent-2", "wireguard", 9, true)
	if err != nil {
		t.Fatalf("CopyGroupToAgent: %v", err)
	}
	if group.ID != 2 || group.AgentID != "agent-2" || group.ExitID != 9 {
		t.Errorf("got %+v", group)
	}
	if len(group.Rules) != 1 {
		t.Errorf("expected 1 reloaded rule, got %d", len(group.Rules))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDomainRoutingRepository_MergeLearnedIPsFromSource verifies the CTE merge
// returns (changed, mergedCount).
func TestDomainRoutingRepository_MergeLearnedIPsFromSource(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WITH tgt AS`).
		WithArgs(5, learnedIPLifetime).
		WillReturnRows(sqlmock.NewRows([]string{"changed", "merged_count", "complete"}).AddRow(true, 7, true))
	changed, count, err := NewDomainRoutingRepository(db).MergeLearnedIPsFromSource(context.Background(), 5)
	if err != nil {
		t.Fatalf("MergeLearnedIPsFromSource: %v", err)
	}
	if !changed || count != 7 {
		t.Errorf("got changed=%v count=%d", changed, count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDomainRoutingRepository_MergeLearnedIPsFromSource_Error verifies the
// scan-error path returns wrapped error and zero values.
func TestDomainRoutingRepository_MergeLearnedIPsFromSource_Error(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WITH tgt AS`).
		WithArgs(5, learnedIPLifetime).
		WillReturnError(errors.New("boom"))
	changed, count, err := NewDomainRoutingRepository(db).MergeLearnedIPsFromSource(context.Background(), 5)
	if err == nil {
		t.Fatal("expected error")
	}
	if changed || count != 0 {
		t.Errorf("got changed=%v count=%d", changed, count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestDomainRoutingRepository_MergeLearnedIPsFromSource_DomainsDiffer(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`WITH tgt AS`).
		WillReturnRows(sqlmock.NewRows([]string{"changed", "merged_count", "complete"}).AddRow(false, 7, false))
	if _, _, err := NewDomainRoutingRepository(db).MergeLearnedIPsFromSource(context.Background(), 5); !errors.Is(err, ErrDomainsDiffer) {
		t.Fatalf("got %v", err)
	}
}
