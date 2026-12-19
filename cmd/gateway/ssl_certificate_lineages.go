package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lib/pq"

	"github.com/hoep/privycs/pkg/logger"
)

// sslConfigTarget is one active row of ssl_configurations.
type sslConfigTarget struct {
	configID int
	domain   string
}

// certbot directories; variables so tests can point them at a temp dir.
var (
	certbotRenewalDir = "/etc/letsencrypt/renewal"
	certbotLiveDir    = "/etc/letsencrypt/live"
)

// listCertbotLineages returns the lineages certbot renews: one per
// renewal/<lineage>.conf. A live/ directory without that file is never
// renewed (five such leftovers had been expired for months on 2026-12-19),
// so it is not an active certificate.
func listCertbotLineages() ([]string, error) {
	entries, err := os.ReadDir(certbotRenewalDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var lineages []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".conf") {
			continue
		}
		lineages = append(lineages, strings.TrimSuffix(name, ".conf"))
	}
	return lineages, nil
}

// recordLineageCertificates records every renewed certbot lineage that no
// active configuration already covers, keyed by lineage name and without a
// configuration, and removes rows of lineages that no longer exist so a
// deleted certificate is not reported as expired forever.
func recordLineageCertificates(ctx context.Context, db *sql.DB, helper *SSLCertificateHelper, covered map[string]bool) {
	lineages, err := listCertbotLineages()
	if err != nil {
		logger.Warning("ssl: cannot list certbot lineages: %v", err)
		return
	}

	for _, lineage := range lineages {
		if covered[lineage] {
			continue
		}
		certPath := filepath.Join(certbotLiveDir, lineage, "cert.pem")
		cert, perr := helper.parseCertificateFile(certPath)
		rec := certificateRecord{valid: false, path: certPath, lineage: lineage}
		if perr == nil {
			now := time.Now()
			rec = certificateRecord{
				valid:        now.Before(cert.NotAfter) && now.After(cert.NotBefore),
				issuer:       cert.Issuer.String(),
				subject:      cert.Subject.String(),
				serialNumber: cert.SerialNumber.String(),
				wildcard:     certificateCoversWildcard(cert.DNSNames),
				path:         certPath,
				issuedAt:     cert.NotBefore,
				expiresAt:    cert.NotAfter,
				lineage:      lineage,
			}
		} else {
			logger.Warning("ssl: cannot read certificate of lineage %s: %v", lineage, perr)
		}
		if err := upsertCertificateRecord(ctx, db, nil, lineage, rec); err != nil {
			logger.Error("ssl: cannot record lineage %s: %v", lineage, err)
		}
	}

	if _, err := db.ExecContext(ctx, `
		DELETE FROM ssl_certificates
		WHERE configuration_id IS NULL AND NOT (domain = ANY($1))`, pq.Array(lineages)); err != nil {
		logger.Warning("ssl: cannot prune removed lineages: %v", err)
	}
}
