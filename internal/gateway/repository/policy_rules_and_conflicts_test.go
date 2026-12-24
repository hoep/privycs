package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// The new rules of a policy are stored as a whole or not at all.
func TestReplacePolicyRules(t *testing.T) {
	t.Parallel()
	rules := []PostureRuleInput{{"os_version", ">=", "12"}, {"firewall", "==", "true"}}
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	r := NewPostureSQL(db)

	expect := func() {
		mock.ExpectBegin()
		mock.ExpectQuery(`FOR UPDATE`).WithArgs(3).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
		mock.ExpectExec(`DELETE FROM posture_policy_rules`).WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
	}
	expect()
	mock.ExpectExec(`INSERT INTO posture_policy_rules`).WithArgs(3, "os_version", ">=", "12").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO posture_policy_rules`).WithArgs(3, "firewall", "==", "true").WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectCommit()
	if err := r.ReplacePolicyRules(context.Background(), 3, rules); err != nil {
		t.Fatal(err)
	}

	expect()
	mock.ExpectExec(`INSERT INTO posture_policy_rules`).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()
	if r.ReplacePolicyRules(context.Background(), 3, rules) == nil {
		t.Error("a failed rule must fail the change")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// A rule is deleted only through the policy it belongs to.
func TestDeletePolicyRuleOfPolicyAndDescription(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	r := NewPostureSQL(db)
	mock.ExpectExec(`DELETE FROM posture_policy_rules WHERE id = \$1 AND policy_id = \$2`).WithArgs(7, 3).WillReturnResult(sqlmock.NewResult(0, 0))
	if n, err := r.DeletePolicyRuleOfPolicy(context.Background(), 3, 7); n != 0 || err != nil {
		t.Errorf("%d %v", n, err)
	}
	mock.ExpectExec(`DELETE`).WillReturnError(errors.New("boom"))
	if _, err := r.DeletePolicyRuleOfPolicy(context.Background(), 3, 7); err == nil {
		t.Error("expected an error")
	}
	mock.ExpectExec(`SET description = \$1`).WithArgs("", 3).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.SetPolicyDescription(context.Background(), 3, ""); err != nil {
		t.Error(err)
	}
}

func TestEndpointConflicts(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	r := NewWireGuardSQL(db)
	mock.ExpectQuery(`UPDATE wireguard_peers`).WithArgs("site", "wg0", "KEY").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(5, nil))
	if id, name, err := r.MarkPeerEndpointConflict(context.Background(), "site", "wg0", "KEY"); id != 5 || name != "" || err != nil {
		t.Errorf("%d %q %v", id, name, err)
	}
	mock.ExpectQuery(`make_interval`).WithArgs(24).
		WillReturnRows(sqlmock.NewRows([]string{"id", "at"}).AddRow(5, time.Now()).AddRow(6, time.Now()))
	if got, err := r.ListRecentEndpointConflicts(context.Background(), 24); len(got) != 2 || !got[5].Valid || err != nil {
		t.Errorf("%v %v", got, err)
	}
	mock.ExpectQuery(`make_interval`).WillReturnRows(sqlmock.NewRows([]string{"id", "at"}).AddRow("x", nil))
	if _, err := r.ListRecentEndpointConflicts(context.Background(), 24); err == nil {
		t.Error("an unreadable row must be an error")
	}
	mock.ExpectQuery(`make_interval`).WillReturnError(errors.New("boom"))
	if _, err := r.ListRecentEndpointConflicts(context.Background(), 24); err == nil {
		t.Error("expected an error")
	}
}

func TestGetServerHealthRanking(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	cols := []string{"agent_id", "gateway_id", "hostname", "latency_ms", "packet_loss_percent", "cpu_usage_percent",
		"memory_usage_percent", "vpn_active_connections", "vpn_total_peers", "health_score"}
	mock.ExpectQuery(`v_site_health_ranking`).WithArgs("a").WillReturnRows(sqlmock.NewRows(cols).
		AddRow("a", "g", "one", 10.0, 0.0, 5.0, 20.0, 1, 2, 10.0).
		AddRow("a", "g", "two", 90.0, 1.0, 50.0, 60.0, 3, 4, 60.0))
	got, err := r.GetServerHealthRanking(context.Background(), "a")
	if err != nil || len(got) != 2 || got[0].Rank != 1 || got[1].Rank != 2 || got[1].Hostname != "two" {
		t.Errorf("%v %v", got, err)
	}
	mock.ExpectQuery(`v_site_health_ranking`).WillReturnError(errors.New("boom"))
	if _, err := r.GetServerHealthRanking(context.Background(), "a"); err == nil {
		t.Error("expected an error")
	}
}
