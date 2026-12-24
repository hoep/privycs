package main

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/pem"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Backfill for OpenVPN client certificate metadata that a pre-2026-07-14 twin
// clone left behind.
//
// The clone copies each client row from the source with INSERT ... SELECT
// (interface_migration_openvpn.go). Until 2026-07-14 that column list did NOT
// include certificate_fingerprint / certificate_issued_at / certificate_expires_at,
// so every client cloned before then carries the certificate itself but none of its
// metadata. New clones are fine; the rows already on disk are not, and nothing
// re-derives them.
//
// Nothing has to be fetched to repair them: all three values are properties OF the
// certificate that is already stored in the same row, so they are derived from
// certificate_pem and are exact by construction -- the fingerprint of a copied
// certificate is necessarily the source's fingerprint.
//
// Idempotent: only rows with a certificate and a missing value are touched, and the
// UPDATE re-asserts the NULL guard so a concurrent writer cannot be clobbered.

// openvpnCertMetadata is what a stored certificate tells us about itself.
type openvpnCertMetadata struct {
	fingerprint string
	issuedAt    time.Time
	expiresAt   time.Time
}

// parseOpenVPNCertMetadata derives the metadata columns from a stored PEM.
// The fingerprint is the lowercase hex SHA-256 over the DER, matching the format
// the issuing path writes.
func parseOpenVPNCertMetadata(certPEM string) (openvpnCertMetadata, bool) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil || block.Type != "CERTIFICATE" {
		return openvpnCertMetadata{}, false
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return openvpnCertMetadata{}, false
	}
	sum := sha256.Sum256(cert.Raw)
	return openvpnCertMetadata{
		fingerprint: hex.EncodeToString(sum[:]),
		issuedAt:    cert.NotBefore,
		expiresAt:   cert.NotAfter,
	}, true
}

// ensureOpenVPNClientCertMetadataBackfill repairs client rows whose certificate is
// present but whose derived metadata is missing. Runs at startup; a failure is
// logged and never blocks boot -- the data is incomplete, not wrong, and a later
// start retries.
func ensureOpenVPNClientCertMetadataBackfill(db *sql.DB) {
	ctx := context.Background()

	rows, err := db.QueryContext(ctx, `
		SELECT id, certificate_pem
		FROM openvpn_clients
		WHERE COALESCE(certificate_pem, '') <> ''
		  AND (certificate_fingerprint IS NULL
		       OR certificate_issued_at IS NULL
		       OR certificate_expires_at IS NULL)
	`)
	if err != nil {
		logger.Info("[openvpn_cert_metadata_backfill] WARNING: scan failed: %v", err)
		return
	}
	defer rows.Close()

	type pendingRow struct {
		id      int
		certPEM string
	}
	var pending []pendingRow
	for rows.Next() {
		var r pendingRow
		if err := rows.Scan(&r.id, &r.certPEM); err != nil {
			continue
		}
		pending = append(pending, r)
	}
	if err := rows.Err(); err != nil {
		logger.Info("[openvpn_cert_metadata_backfill] WARNING: scan failed: %v", err)
		return
	}
	_ = rows.Close()

	if len(pending) == 0 {
		return
	}

	updated, unparsable := 0, 0
	for _, r := range pending {
		meta, ok := parseOpenVPNCertMetadata(r.certPEM)
		if !ok {
			// An unparsable certificate is a different defect; do not paper over it
			// with invented metadata.
			unparsable++
			continue
		}
		// The NULL guards are repeated here so this can never overwrite a value some
		// other path filled in between the scan and now.
		_, execErr := db.ExecContext(ctx, `
			UPDATE openvpn_clients
			SET certificate_fingerprint = COALESCE(certificate_fingerprint, $1),
			    certificate_issued_at   = COALESCE(certificate_issued_at, $2),
			    certificate_expires_at  = COALESCE(certificate_expires_at, $3),
			    updated_at              = NOW()
			WHERE id = $4
			  AND (certificate_fingerprint IS NULL
			       OR certificate_issued_at IS NULL
			       OR certificate_expires_at IS NULL)`,
			meta.fingerprint, meta.issuedAt, meta.expiresAt, r.id)
		if execErr != nil {
			logger.Info("[openvpn_cert_metadata_backfill] WARNING: client %d update failed: %v", r.id, execErr)
			continue
		}
		updated++
	}

	logger.Info("[openvpn_cert_metadata_backfill] repaired %d/%d client rows (%d unparsable certificates left untouched)",
		updated, len(pending), unparsable)
}
