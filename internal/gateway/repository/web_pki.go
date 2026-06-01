package repository

import (
	"context"
	"database/sql"
)

// WebPKIRepository abstracts SQL access for the internal Web PKI
// (cmd/gateway/web_pki_crypto.go): the web_pki_ca root and the
// web_pki_certificates wildcard certs. The repository stores/retrieves
// the PEM blobs; all key generation and signing stay in the crypto code.
//
// Scope (Phase 2.52): the 7 inline-SQL sites in web_pki_crypto.go.
type WebPKIRepository interface {
	// GetWebCARow returns the most recent CA row (Pattern-D; ErrNoRows =>
	// none yet).
	GetWebCARow(ctx context.Context) *sql.Row
	// InsertWebCARow stores a new CA and returns its id (Pattern-D
	// RETURNING; 7 values variadic).
	InsertWebCARow(ctx context.Context, args ...interface{}) *sql.Row
	// GetWebCertBySuffixRow returns the cert for a domain suffix
	// (Pattern-D).
	GetWebCertBySuffixRow(ctx context.Context, suffix string) *sql.Row
	// DeleteWebCert removes a cert by id (renewal path).
	DeleteWebCert(ctx context.Context, id int) error
	// IncrementCASerialRow bumps the CA serial_counter and returns the
	// new value (Pattern-D RETURNING).
	IncrementCASerialRow(ctx context.Context, caID int) *sql.Row
	// InsertWebCertRow stores a new cert and returns its id (Pattern-D
	// RETURNING; 6 values variadic).
	InsertWebCertRow(ctx context.Context, args ...interface{}) *sql.Row
	// ListWebCertsRows returns all stored certs (Pattern-D row-handoff).
	ListWebCertsRows(ctx context.Context) (*sql.Rows, error)
}
