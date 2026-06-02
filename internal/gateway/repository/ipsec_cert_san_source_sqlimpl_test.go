package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestIPSecSQL_GetCertSANSourceRow verifies the cert-SAN backfill JOIN binds
// the remote_cert_id and returns remote_id/local_id.
func TestIPSecSQL_GetCertSANSourceRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT c.remote_id, i.local_id\s+FROM ipsec_connections c\s+JOIN ipsec_interfaces i ON c.interface_id = i.id\s+WHERE c.remote_cert_id = \$1 LIMIT 1`).
		WithArgs(33).
		WillReturnRows(sqlmock.NewRows([]string{"remote_id", "local_id"}).
			AddRow("remote@vpn", "local@vpn"))

	var remoteID, localID sql.NullString
	err = NewIPSecSQL(db).GetCertSANSourceRow(context.Background(), 33).Scan(&remoteID, &localID)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !remoteID.Valid || remoteID.String != "remote@vpn" || !localID.Valid {
		t.Errorf("got remote=%q local=%q", remoteID.String, localID.String)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
