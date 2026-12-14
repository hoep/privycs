package repository

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestIsUserInAnyGroup(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	r := &WebAccessRepository{db: db}

	mock.ExpectQuery(`SELECT EXISTS .*FROM user_group_members m\s+JOIN user_groups g ON g.id = m.user_group_id.*g.id::text = ANY\(\$2\)`).
		WithArgs("anna_berger", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	ok, err := r.IsUserInAnyGroup(context.Background(), "anna_berger", []string{"g-1"})
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	// No user or no groups: no query, not a member.
	if ok, err := r.IsUserInAnyGroup(context.Background(), "", []string{"g-1"}); ok || err != nil {
		t.Fatalf("empty user: ok=%v err=%v", ok, err)
	}
	if ok, err := r.IsUserInAnyGroup(context.Background(), "u", nil); ok || err != nil {
		t.Fatalf("no groups: ok=%v err=%v", ok, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
