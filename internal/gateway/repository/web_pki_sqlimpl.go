package repository

import (
	"context"
	"database/sql"
)

// WebPKISQL is the production *sql.DB-backed WebPKIRepository.
type WebPKISQL struct {
	db *sql.DB
}

// NewWebPKISQL returns a WebPKISQL bound to the given *sql.DB.
func NewWebPKISQL(db *sql.DB) *WebPKISQL {
	return &WebPKISQL{db: db}
}

// GetWebCARow -- GetWebCA. SQL preserved verbatim.
func (r *WebPKISQL) GetWebCARow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, common_name, ca_cert_pem, ca_key_pem, key_type,
		       serial_counter, created_at, expires_at, fingerprint_sha256
		FROM web_pki_ca ORDER BY id DESC LIMIT 1
	`)
}

// InsertWebCARow -- GetOrCreateWebCA insert. SQL preserved verbatim
// (RETURNING id; 7 values variadic).
func (r *WebPKISQL) InsertWebCARow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO web_pki_ca (common_name, ca_cert_pem, ca_key_pem, key_type, serial_counter, expires_at, fingerprint_sha256)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, args...)
}

// GetWebCertBySuffixRow -- GetOrCreateWebCertForSuffix existing-cert
// lookup. SQL preserved verbatim.
func (r *WebPKISQL) GetWebCertBySuffixRow(ctx context.Context, suffix string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, created_at, expires_at
		FROM web_pki_certificates WHERE domain_suffix = $1
	`, suffix)
}

// DeleteWebCert -- expiring-cert delete. SQL preserved verbatim.
func (r *WebPKISQL) DeleteWebCert(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM web_pki_certificates WHERE id = $1`, id)
	return err
}

// IncrementCASerialRow -- next-serial bump. SQL preserved verbatim
// (UPDATE ... RETURNING serial_counter).
func (r *WebPKISQL) IncrementCASerialRow(ctx context.Context, caID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		UPDATE web_pki_ca SET serial_counter = serial_counter + 1
		WHERE id = $1 RETURNING serial_counter
	`, caID)
}

// InsertWebCertRow -- GetOrCreateWebCertForSuffix insert. SQL preserved
// verbatim (RETURNING id; 6 values variadic).
func (r *WebPKISQL) InsertWebCertRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO web_pki_certificates (ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, args...)
}

// ListWebCertsRows -- GetAllWebCertificates. SQL preserved verbatim.
func (r *WebPKISQL) ListWebCertsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, created_at, expires_at
		FROM web_pki_certificates ORDER BY domain_suffix
	`)
}
