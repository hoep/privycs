package repository

import (
	"context"
	"database/sql"
)

// ConnectSQL is the production *sql.DB-backed ConnectRepository.
type ConnectSQL struct {
	db *sql.DB
}

// NewConnectSQL returns a ConnectSQL bound to the given *sql.DB.
func NewConnectSQL(db *sql.DB) *ConnectSQL {
	return &ConnectSQL{db: db}
}

// DeleteEnrollmentToken migrated from
// cmd/gateway/connect_enrollment_db.go's DeleteConnectEnrollmentToken.
// SQL preserved verbatim.
func (r *ConnectSQL) DeleteEnrollmentToken(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM connect_enrollment_tokens WHERE id = $1`,
		id,
	)
	return err
}

// TouchClientCredentialLastUsed migrated from
// cmd/gateway/connect_enrollment_db.go's ValidateConnectJWT tail. SQL
// preserved verbatim including server-side NOW() (not time.Now()).
func (r *ConnectSQL) TouchClientCredentialLastUsed(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE connect_client_credentials SET last_used_at = NOW() WHERE peer_id = $1`,
		peerID,
	)
	return err
}
