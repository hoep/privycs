package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOpenVPNSQL_InsertTrafficTimeseries(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO openvpn_traffic_timeseries.+ON CONFLICT \(time, agent_id, interface_name, common_name\) DO UPDATE`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	vals := make([]interface{}, 12)
	for i := range vals {
		vals[i] = i
	}
	if err := NewOpenVPNSQL(db).InsertTrafficTimeseries(context.Background(), vals...); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SetClientAssignedIPv6IfEmpty pins the CORRECTED backfill.
//
// The expectation this test used to carry was itself the bug: it asserted
//
//	WHERE certificate_cn = $2 AND (assigned_ipv6 IS NULL OR assigned_ipv6 = '')
//
// which passed under sqlmock (a regexp never type-checks anything) while Postgres
// rejected it on EVERY real call -- assigned_ipv6 is INET, an empty string literal
// is not a valid inet, and the coercion fails during parse analysis, so the IS NULL
// branch OR-ed next to it never even gets a chance to run. Verified live:
//
//	ERROR:  invalid input syntax for type inet: ""
//
// The caller only logs and continues, so the feature was dead in silence. A green
// test over a statement the server refuses is worse than no test, so the expectation
// now tracks the statement that actually executes.
//
// Two things are pinned, and both matter:
//   - IS NULL is the ENTIRE emptiness condition (an inet has no empty-string state),
//     and the bind is cast so the driver cannot infer a wrong type for it.
//   - the UPDATE is SCOPED BY SUBNET CONTAINMENT, not by CN alone. certificate_cn is
//     not unique -- live, each shielded CN exists once per twin (4 rows: 'Laptop1-
//     Shielded', 'Alice-IPhone-Shielded', ... each x4) on four different agents, each
//     running its own /64. A CN-only UPDATE would stamp the first agent's observed
//     address onto all four rows, and the IS NULL guard would then freeze that wrong
//     address in permanently. Turning this statement back on unscoped would not have
//     restored the feature, it would have corrupted three rows out of every four.
func TestOpenVPNSQL_SetClientAssignedIPv6IfEmpty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE openvpn_clients AS oc\s+SET assigned_ipv6 = \$1::inet, updated_at = NOW\(\)\s+FROM openvpn_interfaces AS oi\s+WHERE oi\.id = oc\.interface_id\s+AND oc\.certificate_cn = \$2\s+AND oc\.assigned_ipv6 IS NULL\s+AND \$1::inet << NULLIF\(oi\.server_network_ipv6, ''\)::inet`).
		WithArgs("fd00::1", "cnA").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewOpenVPNSQL(db).SetClientAssignedIPv6IfEmpty(context.Background(), "fd00::1", "cnA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("RowsAffected = %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_SetClientAssignedIPv6IfEmpty_NeverComparesInetToEmptyString is the
// standing regression guard for the parse-time failure above: an inet column may
// never be compared against an empty string literal here, in any spelling.
func TestOpenVPNSQL_SetClientAssignedIPv6IfEmpty_NeverComparesInetToEmptyString(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_clients`).
		WithArgs("fd00::1", "cnA").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := NewOpenVPNSQL(db).SetClientAssignedIPv6IfEmpty(context.Background(), "fd00::1", "cnA"); err != nil {
		t.Fatalf("err: %v", err)
	}

	sqlMustNotMatch(t, seen, `assigned_ipv6\s*=\s*''`,
		"assigned_ipv6 is INET: comparing it to '' makes Postgres reject the whole "+
			"statement at parse time, so the backfill silently never runs")
	sqlMustMatch(t, seen, `<<\s*NULLIF\(oi\.server_network_ipv6, ''\)::inet`,
		"the backfill must be scoped to the interface whose /64 contains the reported "+
			"address -- certificate_cn alone is not unique across twins")
}
