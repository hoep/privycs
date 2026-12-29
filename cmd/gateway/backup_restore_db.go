package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// restoreUploadPath is the only route that takes a file of any size. The
// 10 MB limit for request bodies does not apply to it.
const restoreUploadPath = "/api/v1/backup/restore"

// restoreUploadLimit bounds an uploaded dump.
const restoreUploadLimit = 20 << 30

// restoreTimeout is generous: a full dump with all metrics can take many
// hours, and stopping half way only costs time (the restore is one
// transaction).
const restoreTimeout = 12 * time.Hour

// dumpEndMark is written by pg_dump as the last line of a complete dump.
const dumpEndMark = "PostgreSQL database dump complete"

// databaseBackupPrefixes are the names of the files this page manages: the
// nightly or manual dump, and the configuration snapshot.
var databaseBackupPrefixes = []string{"privycs_backup_", "privycs_config_"}

func isDatabaseBackupName(name string) bool {
	if name != filepath.Base(name) || (!strings.HasSuffix(name, ".sql.gz") && !strings.HasSuffix(name, ".sql")) {
		return false
	}
	for _, p := range databaseBackupPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// buildDBRestoreCommand returns the shell script that replaces the database
// with the dump in file.
//
//   - The file is read completely first. A damaged one would otherwise end the
//     input of psql early, and psql would commit the part it had read.
//   - The schema is emptied instead of relying on the DROP lines of the dump:
//     those fail when a newer version added a table that refers to an older one.
//   - A new server lacks what the old one had beyond the installation. Database
//     roles that the backup grants rights to are created without login, and
//     pg_repack, which the maintenance page installs, is left out.
//   - Everything is one transaction and stops at the first error, so the
//     database is either the one from the backup or unchanged.
func buildDBRestoreCommand(cfg DatabaseConfig, file string, gzipped bool) string {
	read := "cat "
	if gzipped {
		read = "gunzip -c "
	}
	read += shSingleQuote(file)
	_, psql, _ := dbBackupPrefixes(cfg)

	return "read_dump() { " + read + "; }; run_psql() { " + psql + " \"$@\"; }; end_mark=" + shSingleQuote(dumpEndMark) + "\n" +
		dbRestoreScript
}

const dbRestoreScript = `set -o pipefail
lines=$(read_dump | LC_ALL=C grep -aE "^-- $end_mark|^(GRANT|ALTER) .* TO [A-Za-z0-9_]+;$")
if [ $? -ne 0 ] || [[ "$lines" != *"$end_mark"* ]]; then
  echo 'the file is damaged or not a complete database backup' >&2
  exit 65
fi
roles=$(sed -nE 's/^.* TO ([A-Za-z0-9_]+);$/\1/p' <<< "$lines" | grep -vx PUBLIC | sort -u)

if [ "$(run_psql -tAc "SELECT 1 FROM pg_available_extensions WHERE name = 'pg_repack'" < /dev/null 2> /dev/null)" = 1 ]; then
  usable() { cat; }
else
  usable() { LC_ALL=C sed -E '/^(CREATE EXTENSION IF NOT EXISTS|COMMENT ON EXTENSION) pg_repack /d'; }
fi

{
  for role in $roles; do
    printf 'DO $$ BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '"'%s'"') THEN CREATE ROLE "%s" NOLOGIN; END IF; END $$;\n' "$role" "$role"
  done
  echo 'DROP SCHEMA public CASCADE;'
  echo 'CREATE SCHEMA public AUTHORIZATION pg_database_owner;'
  echo 'GRANT USAGE ON SCHEMA public TO PUBLIC;'
  # psql commits what it got when its input ends: make it fail instead.
  read_dump | usable || printf '\n\\.\nSELECT 1/0;\n'
} | run_psql -q -o /dev/null -v ON_ERROR_STOP=1 --single-transaction
`

// restoreDatabase runs the restore and reports the reason when it fails.
func restoreDatabase(ctx context.Context, cfg DatabaseConfig, file string) error {
	script := buildDBRestoreCommand(cfg, file, strings.HasSuffix(file, ".gz"))
	// #nosec G204 -- constant pipeline; the path is quoted and comes from the backup directory or a temp file
	cmd := exec.CommandContext(ctx, "bash", "-c", script)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+cfg.Password)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("stopped after %s", restoreTimeout)
		}
		return errors.New(restoreErrorText(stderr.String(), err))
	}
	return nil
}

// restoreErrorText picks the lines that name the cause: psql also prints
// notices, and those come first.
func restoreErrorText(stderr string, err error) string {
	var lines []string
	for _, l := range strings.Split(stderr, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.Contains(l, "NOTICE:") && !strings.HasPrefix(l, "drop cascades to") {
			lines = append(lines, l)
		}
	}
	for i, l := range lines {
		if strings.Contains(l, "ERROR:") || strings.Contains(l, "FATAL:") {
			lines = lines[i:]
			break
		}
	}
	if len(lines) == 0 {
		return err.Error()
	}
	if len(lines) > 4 {
		lines = lines[:4]
	}
	return strings.Join(lines, " ")
}

// HandleRestoreBackup replaces the database with a backup. The body is either
// JSON {"name": "..."} for a file that is already on this server, or a
// multipart upload with the field "backup".
func (h *BackupRestoreHandler) HandleRestoreBackup(w http.ResponseWriter, r *http.Request) {
	operationsMutex.RLock()
	op, exists := runningOperations["backup_restore"]
	running := exists && op.Status == "running"
	operationsMutex.RUnlock()
	if running {
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"message": "A restore operation is already running",
		})
		return
	}

	file, name, uploaded, ok := h.restoreSource(w, r)
	if !ok {
		return
	}
	opID := setOperationRunning("backup_restore", name)

	go func() {
		if uploaded {
			defer func() { _ = os.Remove(file) }()
		}
		// Not the request's context: that one ends with the answer below.
		ctx, cancel := context.WithTimeout(context.Background(), restoreTimeout)
		defer cancel()

		logger.Info("[Restore] Starting restore from %s", name)
		if err := restoreDatabase(ctx, h.gateway.connectionPool.GetConfig(), file); err != nil {
			logger.Error("[Restore] Restore from %s failed: %v", name, err)
			setOperationCompleted("backup_restore", false, "",
				fmt.Sprintf("Restore failed, the database was not changed: %v", err))
			return
		}
		logger.Info("[Restore] Restore completed from %s", name)
		setOperationCompleted("backup_restore", true, fmt.Sprintf("Database restored from %s. "+
			"If the backup comes from an older version, run the database migrations; then restart the gateway.", name), "")
	}()

	respondWithJSON(w, http.StatusAccepted, map[string]interface{}{
		"success":      true,
		"message":      "Restore operation started",
		"operation_id": opID,
	})
}

// restoreSource finds the dump to restore. It answers the request itself when
// there is none.
func (h *BackupRestoreHandler) restoreSource(w http.ResponseWriter, r *http.Request) (file, name string, uploaded, ok bool) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid request", err)
			return "", "", false, false
		}
		if !isDatabaseBackupName(req.Name) {
			respondWithError(w, http.StatusBadRequest, "Invalid backup filename", nil)
			return "", "", false, false
		}
		if file = h.findBackupFile(r.Context(), req.Name); file == "" {
			respondWithError(w, http.StatusNotFound, "Backup file not found", nil)
			return "", "", false, false
		}
		return file, req.Name, false, true
	}

	file, name, err := receiveRestoreUpload(w, r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return "", "", false, false
	}
	return file, name, true, true
}

// receiveRestoreUpload writes the uploaded dump next to the other backups. The
// temp directory is memory on many systems and too small for a dump.
func receiveRestoreUpload(w http.ResponseWriter, r *http.Request) (file, name string, err error) {
	// An upload takes longer than any other request.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(restoreTimeout))
	_ = rc.SetWriteDeadline(time.Now().Add(restoreTimeout))
	r.Body = http.MaxBytesReader(w, r.Body, restoreUploadLimit)

	parts, err := r.MultipartReader()
	if err != nil {
		return "", "", errors.New("no backup file provided")
	}
	for {
		part, err := parts.NextPart()
		if err != nil {
			return "", "", errors.New("no backup file provided")
		}
		if part.FormName() != "backup" {
			continue
		}
		name = filepath.Base(part.FileName())
		suffix := ".sql"
		switch {
		case strings.HasSuffix(name, ".sql.gz"):
			suffix = ".sql.gz"
		case !strings.HasSuffix(name, ".sql"):
			return "", "", errors.New("invalid backup file format (expected .sql or .sql.gz)")
		}
		if err := ensureBackupDirWritable(gatewayBackupDir); err != nil {
			return "", "", err
		}
		tmp, err := os.CreateTemp(gatewayBackupDir, ".restore_upload_*"+suffix)
		if err != nil {
			return "", "", fmt.Errorf("could not store the upload: %w", err)
		}
		_, err = io.Copy(tmp, part)
		if cerr := tmp.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			_ = os.Remove(tmp.Name())
			return "", "", fmt.Errorf("could not store the upload: %w", err)
		}
		return tmp.Name(), name, nil
	}
}
