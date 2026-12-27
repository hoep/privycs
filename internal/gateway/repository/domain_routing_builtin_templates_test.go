package repository

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestBuiltinDomainTemplates_Content(t *testing.T) {
	var templates []builtinDomainTemplate
	if err := json.Unmarshal(builtinDomainTemplates, &templates); err != nil {
		t.Fatal(err)
	}
	if len(templates) != 24 {
		t.Errorf("%d templates, want 24", len(templates))
	}
	names := map[string]bool{}
	for _, tpl := range templates {
		if tpl.Name == "" || tpl.DisplayName == "" || len(tpl.Domains) == 0 || names[tpl.Name] {
			t.Errorf("template incomplete or twice: %+v", tpl)
		}
		names[tpl.Name] = true
		for _, r := range tpl.IPRanges {
			if _, _, err := net.ParseCIDR(r); err != nil {
				t.Errorf("%s: %v", tpl.Name, err)
			}
		}
	}
}

func TestEnsureBuiltinTemplates(t *testing.T) {
	boom := errors.New("boom")
	exists := func(m sqlmock.Sqlmock, v bool) {
		m.ExpectBegin()
		m.ExpectQuery("SELECT EXISTS").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(v))
	}
	for name, c := range map[string]struct {
		expect  func(sqlmock.Sqlmock)
		created int
		fails   bool
	}{
		"new installation, one name taken": {func(m sqlmock.Sqlmock) {
			exists(m, false)
			m.ExpectExec("INSERT INTO domain_service_templates").WillReturnResult(sqlmock.NewResult(0, 0))
			for i := 0; i < 23; i++ {
				m.ExpectExec("INSERT INTO domain_service_templates").WillReturnResult(sqlmock.NewResult(0, 5))
			}
			m.ExpectCommit()
		}, 23, false},
		"templates are there": {func(m sqlmock.Sqlmock) { exists(m, true); m.ExpectRollback() }, 0, false},
		"no connection":       {func(m sqlmock.Sqlmock) { m.ExpectBegin().WillReturnError(boom) }, 0, true},
		"unreadable": {func(m sqlmock.Sqlmock) {
			m.ExpectBegin()
			m.ExpectQuery("SELECT EXISTS").WillReturnError(boom)
			m.ExpectRollback()
		}, 0, true},
		"insert fails": {func(m sqlmock.Sqlmock) {
			exists(m, false)
			m.ExpectExec("INSERT INTO domain_service_templates").WillReturnError(boom)
			m.ExpectRollback()
		}, 0, true},
	} {
		t.Run(name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			c.expect(mock)
			n, err := NewDomainRoutingRepository(db).EnsureBuiltinTemplates(context.Background())
			if n != c.created || (err != nil) != c.fails {
				t.Errorf("created %d, error %v", n, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Error(err)
			}
		})
	}
}
