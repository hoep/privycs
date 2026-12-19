package main

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Recording what is actually installed.
//
// Certificate facts -- validity, issuer, expiry -- lived only on disk. The status
// endpoint parses them per request (parseCertificateForDomain, which is wildcard aware:
// a subdomain is served by the "*.example.com" certificate whose certbot lineage is
// named "example.com"). Nothing wrote them anywhere, so nothing else could use them.
//
// Two consequences this fixes:
//
//   - ssl_dashboard had no certificate to join to, so every row read "unknown".
//   - Expiry monitoring compared the wrong column. checkCertificates selected
//     ssl_configurations.updated_at and scanned it as the expiry date, which its own
//     comment explained: "The table has no ssl_expiry_date column". Measured here,
//     updated_at was 2026-08-04 while the certificate expires 2026-11-02 -- the monitor
//     believed a live certificate had expired 52 days earlier and could not see the one
//     expiring in 38.
//
// This sweep reads the certificate on disk for each active configuration and records it.
// It is the only writer of ssl_certificates.

// sslRecordTimeout bounds one sweep. Parsing a handful of files is fast; the budget is
// there so a stuck filesystem cannot hold the worker.
const sslRecordTimeout = 60 * time.Second

// recordCertificateInventory refreshes ssl_certificates from the certificates on disk.
//
// A configuration whose certificate cannot be read is recorded as invalid rather than
// skipped: "we looked and there is nothing usable" is a fact worth keeping, and it is
// what makes the dashboard's 'invalid' state meaningful. Only a row that could not be
// written at all is dropped, with a log line.
func recordCertificateInventory(db *sql.DB) {
	if db == nil {
		logger.Warning("ssl: no database handle, skipping certificate inventory")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), sslRecordTimeout)
	defer cancel()

	rows, err := db.QueryContext(ctx,
		`SELECT id, domain FROM ssl_configurations WHERE is_active = true`)
	if err != nil {
		logger.Error("ssl: cannot list active configurations: %v", err)
		return
	}

	var targets []sslConfigTarget
	for rows.Next() {
		var t sslConfigTarget
		if err := rows.Scan(&t.configID, &t.domain); err != nil {
			logger.Warning("ssl: cannot read configuration row: %v", err)
			continue
		}
		targets = append(targets, t)
	}
	if err := rows.Err(); err != nil {
		logger.Warning("ssl: configuration list ended early: %v", err)
	}
	if cerr := rows.Close(); cerr != nil {
		logger.Warning("ssl: cannot close configuration rows: %v", cerr)
	}

	helper := &SSLCertificateHelper{}
	var recorded, unreadable int
	// Domains and lineages the configuration pass recorded; the lineage pass
	// below must not record the same certificate a second time.
	covered := map[string]bool{}
	for _, t := range targets {
		covered[t.domain] = true
	}

	for _, t := range targets {
		certInfo, certPath, parseErr := helper.parseCertificateForDomain(t.domain)

		if parseErr != nil {
			// No usable certificate. Recorded as invalid so the dashboard can say so.
			if err := upsertCertificateRecord(ctx, db, t.configID, t.domain,
				certificateRecord{valid: false}); err != nil {
				logger.Error("ssl: cannot record missing certificate for %s: %v", t.domain, err)
				continue
			}
			unreadable++
			continue
		}

		rec := certificateRecord{
			valid:        time.Now().Before(certInfo.NotAfter) && time.Now().After(certInfo.NotBefore),
			issuer:       certInfo.Issuer.String(),
			subject:      certInfo.Subject.String(),
			serialNumber: certInfo.SerialNumber.String(),
			// A wildcard certificate names "*.example.com" among its DNS names. The
			// status endpoint reports the same thing from the same source.
			wildcard:  certificateCoversWildcard(certInfo.DNSNames),
			path:      certPath,
			issuedAt:  certInfo.NotBefore,
			expiresAt: certInfo.NotAfter,
			lineage:   lineageFromPath(certPath),
		}

		covered[rec.lineage] = true
		if err := upsertCertificateRecord(ctx, db, t.configID, t.domain, rec); err != nil {
			logger.Error("ssl: cannot record certificate for %s: %v", t.domain, err)
			continue
		}
		recorded++
	}

	// With the inventory current, record where each certificate is actually being
	// served. See ssl_service_deployments_recorder.go.
	// Every other certbot lineage (IPsec IKE, Web Access, ...) has no row in
	// ssl_configurations and used to be invisible to the expiry warning: a
	// failed renewal showed only in the certbot log.
	recordLineageCertificates(ctx, db, helper, covered)

	recordServiceDeployments(ctx, db)

	switch {
	case recorded == 0 && unreadable == 0:
		logger.Debug("ssl: no active configurations to record")
	case unreadable > 0:
		logger.Info("ssl: recorded %d certificate(s), %d configuration(s) had none readable",
			recorded, unreadable)
	default:
		logger.Debug("ssl: recorded %d certificate(s)", recorded)
	}
}

// certificateRecord is what one sweep learned about one domain's certificate.
type certificateRecord struct {
	valid        bool
	issuer       string
	subject      string
	serialNumber string
	wildcard     bool
	path         string
	issuedAt     time.Time
	expiresAt    time.Time
	lineage      string
}

// upsertCertificateRecord writes one row, replacing what was there for that domain.
//
// Keyed on domain rather than on configuration_id: the unique constraint is on domain,
// and a certificate can outlive the configuration row that asked for it.
func upsertCertificateRecord(
	ctx context.Context,
	db *sql.DB,
	configID interface{},
	domain string,
	rec certificateRecord,
) error {
	// Zero times are written as NULL: a record for a certificate that could not be read
	// must not claim it was issued at the zero instant.
	var issuedAt, expiresAt interface{}
	if !rec.issuedAt.IsZero() {
		issuedAt = rec.issuedAt
	}
	if !rec.expiresAt.IsZero() {
		expiresAt = rec.expiresAt
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO ssl_certificates (
			configuration_id, domain, is_valid, issuer, subject, serial_number,
			is_wildcard, certificate_path, issued_at, expires_at, lineage,
			last_validated, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
		          CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (domain) DO UPDATE SET
			configuration_id = EXCLUDED.configuration_id,
			is_valid         = EXCLUDED.is_valid,
			issuer           = EXCLUDED.issuer,
			subject          = EXCLUDED.subject,
			serial_number    = EXCLUDED.serial_number,
			is_wildcard      = EXCLUDED.is_wildcard,
			certificate_path = EXCLUDED.certificate_path,
			issued_at        = EXCLUDED.issued_at,
			expires_at       = EXCLUDED.expires_at,
			lineage          = EXCLUDED.lineage,
			last_validated   = CURRENT_TIMESTAMP,
			updated_at       = CURRENT_TIMESTAMP
	`, configID, domain, rec.valid, nullIfEmpty(rec.issuer), nullIfEmpty(rec.subject),
		nullIfEmpty(rec.serialNumber), rec.wildcard, nullIfEmpty(rec.path),
		issuedAt, expiresAt, nullIfEmpty(rec.lineage))
	return err
}

// certificateCoversWildcard reports whether any of the certificate's names is a wildcard.
func certificateCoversWildcard(dnsNames []string) bool {
	for _, name := range dnsNames {
		if strings.HasPrefix(name, "*.") {
			return true
		}
	}
	return false
}

// lineageFromPath extracts the certbot lineage from a path like
// /etc/letsencrypt/live/example.com/cert.pem. The lineage is not always the domain --
// that is the whole reason parseCertificateForDomain walks up parent domains -- so
// recording it keeps the database consistent with what was actually read.
func lineageFromPath(certPath string) string {
	if certPath == "" {
		return ""
	}
	parts := strings.Split(strings.Trim(certPath, "/"), "/")
	if len(parts) < 2 {
		return ""
	}
	// The lineage directory is the parent of the certificate file.
	return parts[len(parts)-2]
}
