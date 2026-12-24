package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDomainRoutingSyncSQL_GetGroupIDByRuleRow verifies the rule->group lookup
// binds the rule id.
func TestDomainRoutingSyncSQL_GetGroupIDByRuleRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT group_id FROM domain_routing_rules WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"group_id"}).AddRow(42))

	var groupID int
	if err := NewDomainRoutingSyncSQL(db).GetGroupIDByRuleRow(context.Background(), 7).Scan(&groupID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if groupID != 42 {
		t.Errorf("got %d, want 42", groupID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestDomainRulesKey(t *testing.T) {
	a := DomainRoutingRule{DomainPattern: "a.example", RuleType: "domain", Enabled: true}
	b := DomainRoutingRule{DomainPattern: "b.example", RuleType: "domain", Enabled: true}
	network := DomainRoutingRule{DomainPattern: "192.0.2.0/24", RuleType: "ip_range", Enabled: true}
	off := DomainRoutingRule{DomainPattern: "c.example", RuleType: "domain"}
	key := DomainRulesKey([]DomainRoutingRule{a, b})
	if key != DomainRulesKey([]DomainRoutingRule{network, b, off, a}) {
		t.Error("order, networks and disabled entries must not matter")
	}
	if key == DomainRulesKey([]DomainRoutingRule{a}) {
		t.Error("another list of domains has the same key")
	}
}

func TestDomainRoutingSyncSQL_StoreLearnedIPs(t *testing.T) {
	key := DomainRulesKey([]DomainRoutingRule{{DomainPattern: "a.example", RuleType: "domain", Enabled: true}})
	cases := map[string]struct {
		key                  string
		found, reads, stores bool
	}{
		"same domains":     {key, true, true, true},
		"other domains":    {"old", true, true, false},
		"site without key": {"", true, false, true},
		"group deleted":    {key, false, false, false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			mock.ExpectBegin()
			ids := sqlmock.NewRows([]string{"id"})
			if c.found {
				ids.AddRow(42)
			}
			mock.ExpectQuery(`FROM domain_routing_groups .* FOR UPDATE`).WithArgs(42, "agent-x").WillReturnRows(ids)
			if c.reads {
				mock.ExpectQuery(`SELECT domain_pattern FROM domain_routing_rules`).WithArgs(42).
					WillReturnRows(sqlmock.NewRows([]string{"domain_pattern"}).AddRow("a.example"))
			}
			if c.stores {
				mock.ExpectExec(`(?s)INSERT INTO domain_routing_learned_ips.*DO UPDATE SET last_seen`).
					WithArgs(`["192.0.2.1"]`, 42).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			} else {
				mock.ExpectRollback()
			}
			if err := NewDomainRoutingSyncSQL(db).StoreLearnedIPs(context.Background(), `["192.0.2.1"]`, 42, "agent-x", c.key); err != nil {
				t.Fatal(err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Error(err)
			}
		})
	}
}
