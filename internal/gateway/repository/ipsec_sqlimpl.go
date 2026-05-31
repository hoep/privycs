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

// RevokeCertificate migrated from cmd/gateway/ipsec_pki_api.go's
// revokeIPSecCertificate. SQL preserved verbatim.
func (r *IPSecSQL) RevokeCertificate(ctx context.Context, certID int, reason string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ipsec_certificates SET revoked = true, revoked_at = NOW(), revocation_reason = $2 WHERE id = $1",
		certID, reason,
	)
	return err
}

// ListRevokedSerials migrated from cmd/gateway/ipsec_pki_api.go's
// getIPSecRevokedCertificates. SQL preserved verbatim. Per-row scan errors
// are silently skipped to match the original handler.
func (r *IPSecSQL) ListRevokedSerials(ctx context.Context, caID int) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT serial_number FROM ipsec_certificates WHERE ca_id = $1 AND revoked_at IS NOT NULL",
		caID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	serials := []string{}
	for rows.Next() {
		var serial string
		if err := rows.Scan(&serial); err != nil {
			continue
		}
		serials = append(serials, serial)
	}
	return serials, nil
}

// SetCertificateEncryptedPrivateKey migrated from
// cmd/gateway/ipsec_key_crypto.go's encryption migration loop. SQL preserved
// verbatim. This method does NOT encrypt; the caller is responsible for
// providing an already-enveloped key blob.
func (r *IPSecSQL) SetCertificateEncryptedPrivateKey(ctx context.Context, certID int, encryptedKey string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_certificates SET private_key_encrypted = $1 WHERE id = $2`,
		encryptedKey, certID,
	)
	return err
}
