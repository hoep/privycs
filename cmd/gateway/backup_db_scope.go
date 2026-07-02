package main

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

// Database backup scopes (server_settings.backup_db_scope). See BackupTab.vue
// for the operator-facing descriptions.
const (
	backupScopeFull     = "full"     // entire DB incl. all metrics (legacy behavior)
	backupScopeStandard = "standard" // full schema + data EXCEPT operational bulk telemetry
	backupScopeLast1w   = "last_1w"  // standard + last 7 days of bulk telemetry
	backupScopeLast1m   = "last_1m"  // standard + last 30 days
	backupScopeLast1y   = "last_1y"  // standard + last 365 days
)

// isValidBackupScope reports whether s is a recognized backup scope.
func isValidBackupScope(s string) bool {
	switch s {
	case backupScopeFull, backupScopeStandard, backupScopeLast1w, backupScopeLast1m, backupScopeLast1y:
		return true
	}
	return false
}

// scopeWindowDays returns the retention window (days) for a last_* scope, or 0
// for full/standard (no per-row time window).
func scopeWindowDays(scope string) int {
	switch scope {
	case backupScopeLast1w:
		return 7
	case backupScopeLast1m:
		return 30
	case backupScopeLast1y:
		return 365
	}
	return 0
}

// safeSQLIdent guards table/column identifiers that get interpolated into the
// dump shell script -- they are internal schema names, never user input, but we
// validate defensively.
var safeSQLIdent = regexp.MustCompile(`^[a-z0-9_]+$`)

type bulkTable struct {
	table string
	tsCol string // preferred timestamp column, "" if none found
}

// operationalBulkTables returns the high-volume, regenerable telemetry tables
// (traffic metrics, timeseries, agent logs, latency) that the standard/last_*
// scopes exclude or window. It DELIBERATELY excludes security/audit tables
// (suricata_alerts, *audit*, crowdsec*) -- those are compliance-relevant and are
// always kept in full regardless of scope.
func operationalBulkTables(ctx context.Context, db *sql.DB) ([]bulkTable, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT c.relname,
		       COALESCE((
		         SELECT ic.column_name FROM information_schema.columns ic
		         WHERE ic.table_schema='public' AND ic.table_name=c.relname
		           AND ic.column_name IN ('time','timestamp','created_at','recorded_at','bucket_start')
		         ORDER BY array_position(
		           ARRAY['time','timestamp','created_at','recorded_at','bucket_start'],
		           ic.column_name::text) LIMIT 1), '') AS ts_col
		FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
		WHERE n.nspname='public' AND c.relkind='r'
		  AND (c.relname LIKE '%metric%' OR c.relname LIKE '%timeseries%'
		       OR c.relname ~ '_(1min|5min|1h|hourly|daily)$'
		       OR c.relname LIKE '%latency%' OR c.relname LIKE 'agent_logs%')
		  AND c.relname NOT LIKE '%audit%'
		  AND c.relname NOT LIKE 'suricata_alert%'
		  AND c.relname NOT LIKE 'crowdsec%'
		ORDER BY c.relname`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []bulkTable
	for rows.Next() {
		var t, ts string
		if err := rows.Scan(&t, &ts); err != nil {
			return nil, err
		}
		if !safeSQLIdent.MatchString(t) {
			continue
		}
		if ts != "" && !safeSQLIdent.MatchString(ts) {
			ts = ""
		}
		out = append(out, bulkTable{table: t, tsCol: ts})
	}
	return out, rows.Err()
}

// configuredBackupScope reads the persisted backup scope from server_settings,
// defaulting to full when unset/unreadable.
func configuredBackupScope(ctx context.Context, db *sql.DB) string {
	scope := backupScopeFull
	if db == nil {
		return scope
	}
	var s sql.NullString
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(backup_db_scope, 'full') FROM server_settings WHERE id = 1`).Scan(&s); err == nil {
		if s.Valid && isValidBackupScope(s.String) {
			scope = s.String
		}
	}
	return scope
}

// shSingleQuote wraps s in single quotes for safe embedding in a bash command.
func shSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// dbBackupPrefixes returns the pg_dump and psql command prefixes for the
// gateway's CURRENT database connection. For a LOCAL connection (the normal
// case) it preserves the historical `sudo -u postgres ... -d <name>` peer-auth
// form byte-for-byte. For a REMOTE primary -- e.g. after a failover repointed
// the gateway to the promoted standby -- it connects over TCP as the configured
// application user, so the dump always targets the primary the gateway actually
// uses rather than a stale local (demoted) node. The password is NOT embedded
// here; the caller supplies it via the PGPASSWORD environment variable so it
// never appears in the process argument list.
func dbBackupPrefixes(cfg DatabaseConfig) (pgDump, psql string, remote bool) {
	name := cfg.Name
	if !safeSQLIdent.MatchString(name) {
		name = "privycs"
	}
	host := strings.ToLower(strings.TrimSpace(cfg.Host))
	if host == "" || host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return "sudo -u postgres pg_dump -d " + name,
			"sudo -u postgres psql -d " + name + " -X", false
	}
	port := cfg.Port
	if port <= 0 {
		port = 5432
	}
	conn := fmt.Sprintf(" -h %s -p %d -U %s -d %s",
		shSingleQuote(cfg.Host), port, shSingleQuote(cfg.Username), name)
	return "pg_dump" + conn, "psql" + conn + " -X", true
}

// buildDBBackupCommand returns a `bash -c` script that writes a gzipped pg_dump
// of the privycs DB to outputPath honoring scope:
//   - full:     entire DB (unchanged behavior)
//   - standard: full schema + all data EXCEPT operational bulk-table data
//   - last_*:   standard base, then re-appends the last N days of each bulk
//     table (as concatenated gzip members) so the backup keeps a
//     recent metrics window. Schema and all security/audit data are
//     always complete.
//
// cfg is the gateway's live DB connection config; the dump follows it so a
// post-failover backup targets the current primary (see dbBackupPrefixes).
func buildDBBackupCommand(ctx context.Context, db *sql.DB, cfg DatabaseConfig, scope, outputPath string) (string, error) {
	if !isValidBackupScope(scope) {
		scope = backupScopeFull
	}
	out := shSingleQuote(outputPath)
	pgDump, psql, _ := dbBackupPrefixes(cfg)
	base := pgDump + " --format=plain --clean --if-exists"

	if scope == backupScopeFull {
		return fmt.Sprintf("set -o pipefail; %s | gzip > %s", base, out), nil
	}

	bulk, err := operationalBulkTables(ctx, db)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("set -o pipefail; ")
	b.WriteString(base)
	for _, bt := range bulk {
		b.WriteString(" --exclude-table-data=" + shSingleQuote(bt.table))
	}
	b.WriteString(" | gzip > " + out)

	// last_* : re-append a recent window of each bulk table as its own gzip
	// member (gzip concatenation decompresses as a single stream on restore).
	if days := scopeWindowDays(scope); days > 0 {
		for _, bt := range bulk {
			if bt.tsCol == "" {
				continue // no timestamp column -> cannot window, leave data out
			}
			q := fmt.Sprintf(`\copy (SELECT * FROM public.%s WHERE %s > now() - interval '%d days') TO STDOUT`,
				bt.table, bt.tsCol, days)
			hdr := "COPY public." + bt.table + " FROM stdin;"
			b.WriteString(" && { echo " + shSingleQuote(hdr) +
				"; " + psql + " -c " + shSingleQuote(q) +
				"; echo " + shSingleQuote(`\.`) + "; } | gzip >> " + out)
		}
	}
	return b.String(), nil
}
