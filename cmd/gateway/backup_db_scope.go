package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// Database backup scopes (server_settings.backup_db_scope). See BackupTab.vue
// for the operator-facing descriptions.
const (
	backupScopeFull     = "full"     // entire DB incl. all metrics (legacy behavior)
	backupScopeStandard = "standard" // full schema + data EXCEPT operational bulk telemetry
	backupScopeLast1w   = "last_1w"  // standard + last 7 days of bulk telemetry
	backupScopeLast1m   = "last_1m"  // standard + last 30 days
	backupScopeLast1y   = "last_1y"  // standard + last 365 days
	backupScopeConfig   = "config"   // configuration + audit trail ONLY, no bulk data
)

// configScopeBulkFamilies are name fragments of table families that are pure
// telemetry: high volume, regenerable, and worthless for restoring a working
// configuration. A table whose name contains any of these is excluded from the
// config scope.
//
// These are FAMILIES, matched as substrings, because each spans many tables
// (wireguard_metrics, wireguard_metrics_1min, wireguard_metrics_hourly, ...).
var configScopeBulkFamilies = []string{
	"metrics",
	"timeseries",
	"traffic_flows",
	"latency",
	"agent_logs",
}

// configScopeBulkSuffixes are rollup-aggregate suffixes.
var configScopeBulkSuffixes = []string{"_1min", "_5min", "_1h", "_hourly", "_daily"}

// configScopeBulkTables are the individual high-volume tables that belong to no
// family above.
//
// THIS IS AN EXPLICIT LIST ON PURPOSE. The obvious alternative -- excluding by
// name suffix (_events, _history, _status, _log) -- is wrong in a way that is easy
// to miss and expensive to discover: those suffixes are worn by BOTH the bulk
// tables and the small ones that matter most. system_activity_events is 1.4 GB of
// feed; audit_events is 184 kB of compliance record. routing_sync_log is 321 MB;
// auth_audit_log is 224 kB and carries every authentication decision. A suffix
// rule cannot separate them, and getting it wrong silently drops the audit trail
// from every snapshot.
//
// An explicit list fails in the safe direction: a NEW bulk table that nobody adds
// here simply gets included, the snapshot grows, and somebody notices. The reverse
// -- a config table silently excluded -- cannot happen.
var configScopeBulkTables = []string{
	"suricata_alerts",
	"suricata_status",
	"suricata_auto_bans",
	"crowdsec_alerts",
	"crowdsec_decisions",
	"system_activity_events",
	"service_health_history",
	"web_access_health_history",
	"overlay_endpoint_history",
	"routing_sync_log",
	"agent_health_status",
}

// configScopeProtected are name fragments that NEVER get excluded, whatever else
// matches. The config scope exists to restore a working installation; these carry
// the configuration and the compliance record that make that possible.
//
// crowdsec_whitelist is the reason this list is not merely defensive: it is
// gateway-managed configuration naming every trusted network, it sits under the
// crowdsec_ prefix, and losing it means the next deployment bans your own sites.
var configScopeProtected = []string{
	"audit",
	"whitelist",
	"taxonomy",
	"_config",
	"config_",
	"settings",
	"template",
	"credential",
}

// configScopeExcludesTableData reports whether the config scope drops this
// table's DATA (its schema is always kept, so a restore recreates it empty).
func configScopeExcludesTableData(table string) bool {
	t := strings.ToLower(table)

	for _, p := range configScopeProtected {
		if strings.Contains(t, p) {
			return false
		}
	}
	for _, f := range configScopeBulkFamilies {
		if strings.Contains(t, f) {
			return true
		}
	}
	for _, sfx := range configScopeBulkSuffixes {
		if strings.HasSuffix(t, sfx) {
			return true
		}
	}
	for _, name := range configScopeBulkTables {
		if t == name {
			return true
		}
	}
	return false
}

// isValidBackupScope reports whether s is a recognized backup scope.
func isValidBackupScope(s string) bool {
	switch s {
	case backupScopeFull, backupScopeStandard, backupScopeLast1w, backupScopeLast1m, backupScopeLast1y,
		backupScopeConfig:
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
		  -- crowdsec_ spans two unrelated kinds of table: security records
		  -- (alerts, decisions, whitelist, taxonomy) that are compliance-relevant,
		  -- and performance metrics that are pure telemetry. A prefix cannot tell
		  -- them apart.
		  --
		  -- The blanket NOT LIKE 'crowdsec%' this replaces protected nothing it was
		  -- meant to protect and spared 2.8 GB it was not. Measured on this schema:
		  -- the security tables match none of the bulk patterns above, so they were
		  -- never candidates for exclusion, while crowdsec_metrics and its four
		  -- rollups match %metric% and were rescued by the prefix alone.
		  AND NOT (c.relname LIKE 'crowdsec%' AND c.relname NOT LIKE '%metric%')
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

// configScopeExcludedTables lists the tables whose data the config scope drops,
// read from the live catalog so a table added since this build is classified too.
//
// The names are logged by the caller. That is deliberate: the classification is a
// judgement made by pattern, and a judgement nobody can see is one nobody can
// correct. A config table that starts matching a bulk family shows up in that log
// line instead of quietly vanishing from every snapshot.
func configScopeExcludedTables(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT c.relname
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r','p')
		ORDER BY c.relname`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		if !safeSQLIdent.MatchString(t) {
			continue
		}
		if configScopeExcludesTableData(t) {
			out = append(out, t)
		}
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

	// config: configuration and audit trail only. Schema stays complete, so a
	// restore recreates every excluded table empty and the product starts; what it
	// will not have is history. This scope is a COMPLEMENT to the nightly dump,
	// never a replacement -- see backupScopeConfig.
	if scope == backupScopeConfig {
		excluded, err := configScopeExcludedTables(ctx, db)
		if err != nil {
			return "", err
		}
		var cb strings.Builder
		cb.WriteString("set -o pipefail; ")
		cb.WriteString(base)
		for _, t := range excluded {
			cb.WriteString(" --exclude-table-data=" + shSingleQuote(t))
		}
		cb.WriteString(" | gzip > " + out)
		logger.Info("[Backup] config scope excludes the data of %d bulk table(s): %s",
			len(excluded), strings.Join(excluded, " "))
		return cb.String(), nil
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

// dumpDatabase writes a dump of the given scope to outputPath. A dump that
// failed is removed: it would show up as a backup, and retention, which always
// keeps the newest file, would keep it in place of the last good one.
func (g *Gateway) dumpDatabase(ctx context.Context, scope, outputPath string) (size int64, err error) {
	defer func() {
		if err != nil {
			_ = os.Remove(outputPath)
		}
	}()
	cfg := g.connectionPool.GetConfig()
	script, err := buildDBBackupCommand(ctx, g.connectionPool.GetDB(), cfg, scope, outputPath)
	if err != nil {
		return 0, fmt.Errorf("build backup command: %w", err)
	}
	// A dump contains password hashes and encrypted keys: readable for the
	// gateway user only.
	// #nosec G204 -- script is built from a constant pg_dump/psql pipeline plus
	// allowlisted internal schema identifiers (safeSQLIdent), never user input
	cmd := exec.CommandContext(ctx, "bash", "-c", "umask 077; "+script)
	// The password goes through the environment, not the argument list. The
	// local path (sudo, peer authentication) ignores it.
	cmd.Env = append(os.Environ(), "PGPASSWORD="+cfg.Password)
	if out, err := cmd.CombinedOutput(); err != nil {
		return 0, fmt.Errorf("pg_dump failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	info, err := os.Stat(outputPath)
	if err != nil {
		return 0, fmt.Errorf("backup file missing: %w", err)
	}
	if info.Size() < 1000 {
		return 0, fmt.Errorf("backup file is empty: %s", filepath.Base(outputPath))
	}
	return info.Size(), nil
}

// usableBackupDir returns the configured directory, or the local one while the
// remote share is not mounted. Writing to the mount point anyway puts the file
// on the local disk, where it is hidden as soon as the share is back.
func usableBackupDir(location string) string {
	if location == "" || filepath.Clean(location) == filepath.Clean(gatewayBackupDir) {
		return gatewayBackupDir
	}
	if err := execCommand("mountpoint", "-q", location).Run(); err != nil {
		logger.Warning("[Backup] %s is not mounted, using %s", location, gatewayBackupDir)
		return gatewayBackupDir
	}
	return location
}
