package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newPostureMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// TestPostureSQL_GetPostureReportStateRow verifies the per-agent state read.
func TestPostureSQL_GetPostureReportStateRow(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM posture_reports WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"compliance_status", "consecutive_non_compliant", "last_enforcement_at", "last_enforcement_action"}).
			AddRow("compliant", 0, nil, "block"))

	var status, action string
	var cnt int
	var last sql.NullTime
	if err := NewPostureSQL(db).GetPostureReportStateRow(context.Background(), "agent-1").Scan(&status, &cnt, &last, &action); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if status != "compliant" || action != "block" {
		t.Errorf("status, action = %q, %q; want compliant, block", status, action)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_UpsertDegradedPostureReport covers happy path and exec error.
func TestPostureSQL_UpsertDegradedPostureReport(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO posture_reports`).
			WithArgs("agent-1", []byte("{}")).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := NewPostureSQL(db).UpsertDegradedPostureReport(context.Background(), "agent-1", []byte("{}")); err != nil {
			t.Fatalf("UpsertDegradedPostureReport: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO posture_reports`).
			WillReturnError(errors.New("boom"))

		if err := NewPostureSQL(db).UpsertDegradedPostureReport(context.Background(), "agent-1", []byte("{}")); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_InsertPostureHistory covers happy path and exec error.
func TestPostureSQL_InsertPostureHistory(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO posture_report_history`).
			WithArgs("agent-1", "compliant", []byte("[]"), []byte("{}")).
			WillReturnResult(sqlmock.NewResult(1, 1))

		err := NewPostureSQL(db).InsertPostureHistory(context.Background(), "agent-1", "compliant", []byte("[]"), []byte("{}"))
		if err != nil {
			t.Fatalf("InsertPostureHistory: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO posture_report_history`).
			WillReturnError(errors.New("boom"))

		err := NewPostureSQL(db).InsertPostureHistory(context.Background(), "agent-1", "compliant", []byte("[]"), []byte("{}"))
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_UpsertPostureReport covers happy path and exec error.
func TestPostureSQL_UpsertPostureReport(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO posture_reports`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		err := NewPostureSQL(db).UpsertPostureReport(context.Background(), "agent-1", []byte("{}"), "compliant", []byte("[]"), 0, nil)
		if err != nil {
			t.Fatalf("UpsertPostureReport: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO posture_reports`).
			WillReturnError(errors.New("boom"))

		err := NewPostureSQL(db).UpsertPostureReport(context.Background(), "agent-1", []byte("{}"), "non_compliant", []byte("[]"), 3, nil)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_SetPostureEnforcement covers happy path and exec error.
func TestPostureSQL_SetPostureEnforcement(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE posture_reports SET last_enforcement_at = NOW`).
			WithArgs("agent-1", "enforce").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewPostureSQL(db).SetPostureEnforcement(context.Background(), "agent-1", "enforce"); err != nil {
			t.Fatalf("SetPostureEnforcement: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE posture_reports`).
			WithArgs("agent-1", "none").
			WillReturnError(errors.New("boom"))

		if err := NewPostureSQL(db).SetPostureEnforcement(context.Background(), "agent-1", "none"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_ListActivePostureRulesRows covers happy path and query error.
func TestPostureSQL_ListActivePostureRulesRows(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM posture_policies p\s+JOIN posture_policy_rules`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "name", "action", "check_type", "operator", "expected_value"}).
				AddRow(1, "p1", "block", "os", "eq", "linux"))

		rows, err := NewPostureSQL(db).ListActivePostureRulesRows(context.Background())
		if err != nil {
			t.Fatalf("ListActivePostureRulesRows: %v", err)
		}
		defer func() { _ = rows.Close() }()
		if !rows.Next() {
			t.Fatal("expected a row")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM posture_policies p`).
			WillReturnError(errors.New("boom"))

		if _, err := NewPostureSQL(db).ListActivePostureRulesRows(context.Background()); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_ListPoliciesRows covers the policy list read.
func TestPostureSQL_ListPoliciesRows(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM posture_policies ORDER BY priority`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "action", "enabled", "priority", "created_at", "updated_at"}).
			AddRow(1, "p1", "d", "block", true, 10, "t1", "t2"))

	rows, err := NewPostureSQL(db).ListPoliciesRows(context.Background())
	if err != nil {
		t.Fatalf("ListPoliciesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_CountPolicyRules covers happy path and query error.
func TestPostureSQL_CountPolicyRules(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM posture_policy_rules WHERE policy_id = \$1`).
			WithArgs(5).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

		n, err := NewPostureSQL(db).CountPolicyRules(context.Background(), 5)
		if err != nil {
			t.Fatalf("CountPolicyRules: %v", err)
		}
		if n != 3 {
			t.Errorf("n = %d, want 3", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM posture_policy_rules`).
			WithArgs(5).
			WillReturnError(errors.New("boom"))

		if _, err := NewPostureSQL(db).CountPolicyRules(context.Background(), 5); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_InsertPolicyRow verifies the policy insert returns its id.
func TestPostureSQL_InsertPolicyRow(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO posture_policies`).
		WithArgs("p1", "d", "block", true, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	var id int
	if err := NewPostureSQL(db).InsertPolicyRow(context.Background(), "p1", "d", "block", true, 10).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 99 {
		t.Errorf("id = %d, want 99", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_GetPolicyRow verifies the single-policy read.
func TestPostureSQL_GetPolicyRow(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM posture_policies WHERE id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"name", "description", "action", "enabled", "priority", "created_at", "updated_at"}).
			AddRow("p1", "d", "block", true, 10, "t1", "t2"))

	var name string
	var desc, action string
	var enabled bool
	var priority int
	var c, u string
	err := NewPostureSQL(db).GetPolicyRow(context.Background(), 5).Scan(&name, &desc, &action, &enabled, &priority, &c, &u)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "p1" {
		t.Errorf("name = %q, want p1", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_ListPolicyRulesRows covers the per-policy rule list read.
func TestPostureSQL_ListPolicyRulesRows(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM posture_policy_rules WHERE policy_id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "check_type", "operator", "expected_value", "created_at"}).
			AddRow(1, "os", "eq", "linux", "t1"))

	rows, err := NewPostureSQL(db).ListPolicyRulesRows(context.Background(), 5)
	if err != nil {
		t.Fatalf("ListPolicyRulesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_UpdatePolicy covers happy path and exec error.
func TestPostureSQL_UpdatePolicy(t *testing.T) {
	enabled := true
	priority := 5

	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE posture_policies`).
			WillReturnResult(sqlmock.NewResult(0, 1))

		n, err := NewPostureSQL(db).UpdatePolicy(context.Background(), "p1", "d", "block", &enabled, &priority, 5)
		if err != nil {
			t.Fatalf("UpdatePolicy: %v", err)
		}
		if n != 1 {
			t.Errorf("rows = %d, want 1", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE posture_policies`).
			WillReturnError(errors.New("boom"))

		if _, err := NewPostureSQL(db).UpdatePolicy(context.Background(), "p1", "d", "block", &enabled, &priority, 5); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_DeletePolicy covers happy path and exec error.
func TestPostureSQL_DeletePolicy(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM posture_policies WHERE id = \$1`).
			WithArgs(5).
			WillReturnResult(sqlmock.NewResult(0, 1))

		n, err := NewPostureSQL(db).DeletePolicy(context.Background(), 5)
		if err != nil {
			t.Fatalf("DeletePolicy: %v", err)
		}
		if n != 1 {
			t.Errorf("rows = %d, want 1", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM posture_policies`).
			WithArgs(5).
			WillReturnError(errors.New("boom"))

		if _, err := NewPostureSQL(db).DeletePolicy(context.Background(), 5); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_InsertPolicyRuleRow verifies the rule insert returns its id.
func TestPostureSQL_InsertPolicyRuleRow(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO posture_policy_rules`).
		WithArgs(5, "os", "eq", "linux").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	var id int
	if err := NewPostureSQL(db).InsertPolicyRuleRow(context.Background(), 5, "os", "eq", "linux").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 {
		t.Errorf("id = %d, want 7", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_DeletePolicyRule covers happy path and exec error.
func TestPostureSQL_DeletePolicyRule(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM posture_policy_rules WHERE id = \$1`).
			WithArgs(7).
			WillReturnResult(sqlmock.NewResult(0, 1))

		n, err := NewPostureSQL(db).DeletePolicyRule(context.Background(), 7)
		if err != nil {
			t.Fatalf("DeletePolicyRule: %v", err)
		}
		if n != 1 {
			t.Errorf("rows = %d, want 1", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM posture_policy_rules`).
			WithArgs(7).
			WillReturnError(errors.New("boom"))

		if _, err := NewPostureSQL(db).DeletePolicyRule(context.Background(), 7); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_ListPostureReportsRows covers the reports list read.
func TestPostureSQL_ListPostureReportsRows(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM posture_reports pr\s+LEFT JOIN agent_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "report_data", "compliance_status", "violations", "last_checked", "hostname"}).
			AddRow("agent-1", "{}", "compliant", "[]", "t1", "host"))

	rows, err := NewPostureSQL(db).ListPostureReportsRows(context.Background())
	if err != nil {
		t.Fatalf("ListPostureReportsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_GetAgentPostureReportRow verifies the per-agent report read.
func TestPostureSQL_GetAgentPostureReportRow(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM posture_reports WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"report_data", "compliance_status", "violations", "last_checked"}).
			AddRow("{}", "compliant", "[]", "t1"))

	var data, status, viol, checked string
	err := NewPostureSQL(db).GetAgentPostureReportRow(context.Background(), "agent-1").Scan(&data, &status, &viol, &checked)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if status != "compliant" {
		t.Errorf("status = %q, want compliant", status)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_ListPostureHistoryByAgentRows covers the agent history read.
func TestPostureSQL_ListPostureHistoryByAgentRows(t *testing.T) {
	db, mock := newPostureMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM posture_report_history\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"time", "compliance_status", "violations"}).
			AddRow("t1", "compliant", "[]"))

	rows, err := NewPostureSQL(db).ListPostureHistoryByAgentRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListPostureHistoryByAgentRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPostureSQL_CountPostureReportsByStatus covers happy path and query error.
func TestPostureSQL_CountPostureReportsByStatus(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM posture_reports WHERE compliance_status = \$1`).
			WithArgs("compliant").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))

		n, err := NewPostureSQL(db).CountPostureReportsByStatus(context.Background(), "compliant")
		if err != nil {
			t.Fatalf("CountPostureReportsByStatus: %v", err)
		}
		if n != 4 {
			t.Errorf("n = %d, want 4", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM posture_reports WHERE compliance_status = \$1`).
			WithArgs("compliant").
			WillReturnError(errors.New("boom"))

		if _, err := NewPostureSQL(db).CountPostureReportsByStatus(context.Background(), "compliant"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestPostureSQL_CountAgentConfigurations covers happy path and query error.
func TestPostureSQL_CountAgentConfigurations(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM agent_configurations`).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(10))

		n, err := NewPostureSQL(db).CountAgentConfigurations(context.Background())
		if err != nil {
			t.Fatalf("CountAgentConfigurations: %v", err)
		}
		if n != 10 {
			t.Errorf("n = %d, want 10", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newPostureMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM agent_configurations`).
			WillReturnError(errors.New("boom"))

		if _, err := NewPostureSQL(db).CountAgentConfigurations(context.Background()); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}
