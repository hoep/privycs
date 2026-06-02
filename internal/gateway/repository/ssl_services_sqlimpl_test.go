package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSSLServicesSQL_ListServiceDeploymentsByDomainRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ssl_service_deployments sd\s+JOIN ssl_certificates c ON c.id = sd.certificate_id\s+WHERE c.domain = \$1`).
		WithArgs("example.com").
		WillReturnRows(sqlmock.NewRows([]string{"service_name"}).AddRow("nginx"))

	rows, err := NewSSLServicesSQL(db).ListServiceDeploymentsByDomainRows(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
