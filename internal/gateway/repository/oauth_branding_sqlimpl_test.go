package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOAuthSQL_ListBrandableProvidersRows verifies the brandable-providers read.
func TestOAuthSQL_ListBrandableProvidersRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id, provider_type, icon_url, button_color FROM oauth_providers WHERE provider_type IN \('google', 'github', 'microsoft'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "provider_type", "icon_url", "button_color"}).
			AddRow("1", "google", "data:...", "#FFFFFF"))

	rows, err := NewOAuthSQL(db).ListBrandableProvidersRows(context.Background())
	if err != nil {
		t.Fatalf("ListBrandableProvidersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOAuthSQL_UpdateProviderBranding verifies the branding update binds its
// three values.
func TestOAuthSQL_UpdateProviderBranding(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE oauth_providers SET icon_url = \$1, button_color = \$2 WHERE id = \$3`).
		WithArgs("data:icon", "#24292e", "2").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOAuthSQL(db).UpdateProviderBranding(context.Background(), "data:icon", "#24292e", "2"); err != nil {
		t.Fatalf("UpdateProviderBranding: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
