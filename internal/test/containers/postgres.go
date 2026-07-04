// Package containers provides reusable testcontainers-go helpers for spinning
// up real backing services (currently PostgreSQL) inside integration tests.
//
// The PostgresContainer helper starts a throwaway PostgreSQL container, applies
// the project's golang-migrate baseline (and any incremental migrations) to
// reproduce the production schema, and returns a ready-to-use *sql.DB. It is a
// plain test helper (no build tag) so it can be imported by integration tests
// that are themselves guarded by //go:build integration.
package containers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	// lib/pq is the database/sql driver already used across the project.
	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	postgresImage = "postgres:17-alpine"
	postgresDB    = "privycs"
	postgresUser  = "privycs"
	postgresPass  = "privycs_test"
)

// PostgresContainer starts a real PostgreSQL container, applies every
// migrations/*.up.sql file (in sorted filename order) to recreate the
// production schema, and returns an open *sql.DB connected to it.
//
// The container and the *sql.DB are torn down automatically via t.Cleanup.
//
// If Docker is unavailable (e.g. on a CI runner without a Docker daemon) the
// test is skipped rather than failed, so suites stay green where containers
// cannot run.
func PostgresContainer(t *testing.T) *sql.DB {
	t.Helper()

	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		postgresImage,
		postgres.WithDatabase(postgresDB),
		postgres.WithUsername(postgresUser),
		postgres.WithPassword(postgresPass),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(120*time.Second),
		),
	)
	if err != nil {
		if isDockerUnavailable(err) {
			t.Skipf("skipping: Docker is unavailable for testcontainers: %v", err)
		}
		t.Fatalf("failed to start postgres container: %v", err)
	}

	t.Cleanup(func() {
		// Use a fresh context so cleanup runs even if the test's context was
		// cancelled.
		if termErr := pgContainer.Terminate(context.Background()); termErr != nil {
			t.Logf("failed to terminate postgres container: %v", termErr)
		}
	})

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("failed to build postgres connection string: %v", err)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("failed to open postgres connection: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Logf("failed to close postgres db: %v", closeErr)
		}
	})

	// The wait strategy already guarantees the server is accepting
	// connections, but confirm the database/sql pool can actually reach it.
	if err := waitForPing(ctx, db); err != nil {
		t.Fatalf("postgres did not become reachable: %v", err)
	}

	if err := applyMigrations(t, db); err != nil {
		t.Fatalf("failed to apply migrations: %v", err)
	}

	return db
}

// waitForPing retries db.Ping for a short window so the connection pool has a
// chance to establish itself after the container reports ready.
func waitForPing(ctx context.Context, db *sql.DB) error {
	deadline := time.Now().Add(30 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		lastErr = db.PingContext(pingCtx)
		cancel()
		if lastErr == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return lastErr
}

// applyMigrations reads every migrations/*.up.sql file in sorted filename order
// and executes each file's full contents in a single Exec. PostgreSQL (via
// lib/pq) runs multi-statement SQL in one Exec, which matches how the baseline
// dump is structured.
func applyMigrations(t *testing.T, db *sql.DB) error {
	t.Helper()

	migrationsDir, err := findMigrationsDir()
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir %q: %w", migrationsDir, err)
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(e.Name(), ".up.sql") {
			files = append(files, e.Name())
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("no *.up.sql migrations found in %q", migrationsDir)
	}
	sort.Strings(files)

	for _, name := range files {
		path := filepath.Join(migrationsDir, name)
		// #nosec G304 -- path is a repo migrations/*.up.sql file discovered by glob, not user input (test-only harness).
		sqlBytes, readErr := os.ReadFile(path)
		if readErr != nil {
			return fmt.Errorf("read migration %q: %w", name, readErr)
		}
		// The pg_dump baseline contains
		//   SELECT pg_catalog.set_config('search_path', '', false);
		// which pins the connection's search_path to EMPTY for the rest of the
		// session. Because database/sql pools connections, a later migration may
		// reuse that connection and inherit the empty search_path. Migrations
		// that reference tables by UNQUALIFIED name via `ALTER TABLE IF EXISTS
		// <t>` then fail to resolve <t> and -- crucially -- `IF EXISTS` swallows
		// the "relation does not exist" as a silent no-op, so the migration
		// appears to succeed while adding nothing (observed: backup_db_scope
		// never created -> integration handlers 500). Prepend an explicit
		// search_path reset to every file's Exec so unqualified names always
		// resolve to public, matching how migrations run in production. Runs in
		// the same Exec (one connection), so it is immune to pool reuse.
		stmt := `SET search_path TO "$user", public;` + "\n" + stripPsqlMetaCommands(string(sqlBytes))
		if _, execErr := db.Exec(stmt); execErr != nil {
			return fmt.Errorf("migration %q failed: %w", name, execErr)
		}
		t.Logf("applied migration %s", name)
	}

	return nil
}

// stripPsqlMetaCommands removes psql client meta-commands (lines beginning with
// a backslash, e.g. \restrict / \unrestrict emitted by pg_dump 17+) that are
// not valid server-side SQL. The database/sql driver executes SQL directly
// against the server and does not understand these client-only directives.
func stripPsqlMetaCommands(sqlText string) string {
	lines := strings.Split(sqlText, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), `\`) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

// findMigrationsDir locates the project's migrations/ directory by walking up
// from this source file's location until it finds a directory containing both
// go.mod and migrations/.
func findMigrationsDir() (string, error) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("unable to resolve caller for migrations dir lookup")
	}

	dir := filepath.Dir(thisFile)
	for {
		candidate := filepath.Join(dir, "migrations")
		goMod := filepath.Join(dir, "go.mod")
		if dirExists(candidate) && fileExists(goMod) {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("could not locate repo root (go.mod + migrations/) walking up from " + filepath.Dir(thisFile))
		}
		dir = parent
	}
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// isDockerUnavailable reports whether the error from starting a container looks
// like a "no usable Docker daemon" condition (as opposed to a real failure
// inside an otherwise-working Docker).
func isDockerUnavailable(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	needles := []string{
		"cannot connect to the docker daemon",
		"docker daemon",
		"permission denied while trying to connect",
		"is the docker daemon running",
		"no such host",
		"failed to find a working docker",
		"rootless docker not found",
		"could not find a working docker",
		"dial unix /var/run/docker.sock",
		"connect: connection refused",
	}
	for _, n := range needles {
		if strings.Contains(msg, n) {
			return true
		}
	}
	return false
}
