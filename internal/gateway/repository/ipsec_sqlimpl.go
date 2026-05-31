package repository

import (
	"context"
	"database/sql"
)

// IPSecSQL is the production *sql.DB-backed implementation of IPSecRepository.
// Construct via NewIPSecSQL.
type IPSecSQL struct {
	db *sql.DB
}

// NewIPSecSQL returns an IPSecSQL bound to the given *sql.DB.
func NewIPSecSQL(db *sql.DB) *IPSecSQL {
	return &IPSecSQL{db: db}
}

// DeleteCertificatesByCAID migrated from cmd/gateway/ipsec_pki_api.go's
// deleteIPSecCA. SQL preserved verbatim per the pure-move rule.
func (r *IPSecSQL) DeleteCertificatesByCAID(ctx context.Context, caID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ipsec_certificates WHERE ca_id = $1", caID)
	return err
}

// DeleteCertificateAuthority migrated from cmd/gateway/ipsec_pki_api.go's
// deleteIPSecCA. SQL preserved verbatim per the pure-move rule.
func (r *IPSecSQL) DeleteCertificateAuthority(ctx context.Context, caID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ipsec_certificate_authorities WHERE id = $1", caID)
	return err
}
