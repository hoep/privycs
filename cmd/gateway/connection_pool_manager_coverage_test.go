// connection_pool_manager_coverage_test.go
//
// Unit coverage for connection_pool_manager.go pure / sqlmock-able functions.
// No real DB, no network, no exec. The goroutine-spawning constructor
// (NewConnectionPoolManager) and timer/monitor loops are deliberately NOT
// exercised; we build ConnectionPoolManager via struct literals so no
// background work is started.
//
// Functions covered:
//   - resolveMaxOpenConns          (env-var parse: default / valid / invalid / zero)
//   - GetDefaultDatabaseConfig     (default-config shape + env override)
//   - (*ConnectionPoolManager) GetDB
//   - (*ConnectionPoolManager) GetConnectionStats
//   - (*ConnectionPoolManager) IsHealthy        (nil checker + real checker)
//   - (*ConnectionPoolManager) testConnectionPool (sqlmock happy + ping err + query err + begin err)
//   - (*ConnectionPoolManager) Close            (nil-db, real sqlmock db)

package main

import (
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCpmCovResolveMaxOpenConns(t *testing.T) {
	// Unset -> default
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "")
	if got := resolveMaxOpenConns(); got != defaultMaxOpenConns {
		t.Fatalf("empty env: want %d, got %d", defaultMaxOpenConns, got)
	}

	// Valid positive override
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "123")
	if got := resolveMaxOpenConns(); got != 123 {
		t.Fatalf("valid override: want 123, got %d", got)
	}

	// Non-numeric -> falls back to default
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "not-a-number")
	if got := resolveMaxOpenConns(); got != defaultMaxOpenConns {
		t.Fatalf("malformed override: want %d, got %d", defaultMaxOpenConns, got)
	}

	// Zero/negative -> falls back to default
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "0")
	if got := resolveMaxOpenConns(); got != defaultMaxOpenConns {
		t.Fatalf("zero override: want %d, got %d", defaultMaxOpenConns, got)
	}
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "-5")
	if got := resolveMaxOpenConns(); got != defaultMaxOpenConns {
		t.Fatalf("negative override: want %d, got %d", defaultMaxOpenConns, got)
	}
}

func TestCpmCovGetDefaultDatabaseConfig(t *testing.T) {
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "")
	cfg := GetDefaultDatabaseConfig()

	if cfg.Host != "localhost" {
		t.Errorf("Host: want localhost, got %q", cfg.Host)
	}
	if cfg.Port != 5432 {
		t.Errorf("Port: want 5432, got %d", cfg.Port)
	}
	if cfg.Name != "privycs" {
		t.Errorf("Name: want privycs, got %q", cfg.Name)
	}
	if cfg.Username != "privycs" {
		t.Errorf("Username: want privycs, got %q", cfg.Username)
	}
	if cfg.SSLMode != "disable" {
		t.Errorf("SSLMode: want disable, got %q", cfg.SSLMode)
	}
	if cfg.MaxOpenConns != defaultMaxOpenConns {
		t.Errorf("MaxOpenConns: want %d, got %d", defaultMaxOpenConns, cfg.MaxOpenConns)
	}
	if cfg.MaxConnections != defaultMaxOpenConns {
		t.Errorf("MaxConnections: want %d, got %d", defaultMaxOpenConns, cfg.MaxConnections)
	}
	// Idle baseline is ~20% (maxOpen/5).
	if cfg.MaxIdleConns != defaultMaxOpenConns/5 {
		t.Errorf("MaxIdleConns: want %d, got %d", defaultMaxOpenConns/5, cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime != time.Hour {
		t.Errorf("ConnMaxLifetime: want 1h, got %v", cfg.ConnMaxLifetime)
	}
	if cfg.ConnectTimeout != 30*time.Second {
		t.Errorf("ConnectTimeout: want 30s, got %v", cfg.ConnectTimeout)
	}

	// Env override propagates into derived idle baseline.
	t.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", "200")
	cfg2 := GetDefaultDatabaseConfig()
	if cfg2.MaxOpenConns != 200 {
		t.Errorf("override MaxOpenConns: want 200, got %d", cfg2.MaxOpenConns)
	}
	if cfg2.MaxIdleConns != 40 {
		t.Errorf("override MaxIdleConns: want 40, got %d", cfg2.MaxIdleConns)
	}
}

func TestCpmCovGetDBAndStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	cpm := &ConnectionPoolManager{currentDB: db}

	if got := cpm.GetDB(); got != db {
		t.Fatalf("GetDB returned a different handle")
	}

	// GetConnectionStats just proxies *sql.DB.Stats(); assert it is reachable.
	stats := cpm.GetConnectionStats()
	if stats.MaxOpenConnections < 0 {
		t.Fatalf("unexpected negative MaxOpenConnections: %d", stats.MaxOpenConnections)
	}
	_ = mock // no expectations needed for Stats/GetDB
}

func TestCpmCovIsHealthy(t *testing.T) {
	// nil health checker -> not healthy
	cpm := &ConnectionPoolManager{}
	if cpm.IsHealthy() {
		t.Fatalf("nil healthChecker should report unhealthy")
	}

	// real checker, freshly constructed defaults to isHealthy=false
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	hc := NewHealthChecker(db, 30*time.Second, 5*time.Second)
	cpm.healthChecker = hc
	if cpm.IsHealthy() {
		t.Fatalf("fresh healthChecker reports healthy before any check")
	}
}

func TestCpmCovTestConnectionPoolHappy(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectPing()
	mock.ExpectQuery("SELECT 1").WillReturnRows(sqlmock.NewRows([]string{"?column?"}).AddRow(1))
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT 1").WillReturnRows(sqlmock.NewRows([]string{"?column?"}).AddRow(1))
	mock.ExpectRollback()

	cpm := &ConnectionPoolManager{currentDB: db}
	if err := cpm.testConnectionPool(db); err != nil {
		t.Fatalf("testConnectionPool happy path: %v", err)
	}
}

func TestCpmCovTestConnectionPoolPingError(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectPing().WillReturnError(errCpmCov("ping down"))

	cpm := &ConnectionPoolManager{currentDB: db}
	if err := cpm.testConnectionPool(db); err == nil {
		t.Fatalf("expected ping error to propagate")
	}
}

func TestCpmCovTestConnectionPoolQueryError(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectPing()
	mock.ExpectQuery("SELECT 1").WillReturnError(errCpmCov("query failed"))

	cpm := &ConnectionPoolManager{currentDB: db}
	if err := cpm.testConnectionPool(db); err == nil {
		t.Fatalf("expected query error to propagate")
	}
}

func TestCpmCovTestConnectionPoolBeginError(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectPing()
	mock.ExpectQuery("SELECT 1").WillReturnRows(sqlmock.NewRows([]string{"?column?"}).AddRow(1))
	mock.ExpectBegin().WillReturnError(errCpmCov("begin failed"))

	cpm := &ConnectionPoolManager{currentDB: db}
	if err := cpm.testConnectionPool(db); err == nil {
		t.Fatalf("expected begin error to propagate")
	}
}

func TestCpmCovCloseNilDB(t *testing.T) {
	// No db, no checker, no watcher -> Close returns nil cleanly.
	cpm := &ConnectionPoolManager{}
	if err := cpm.Close(); err != nil {
		t.Fatalf("Close on empty manager: %v", err)
	}
}

func TestCpmCovCloseWithDB(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	mock.ExpectClose()

	cpm := &ConnectionPoolManager{currentDB: db}
	if err := cpm.Close(); err != nil {
		t.Fatalf("Close with db: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// errCpmCov is a tiny error type local to this file to avoid colliding with
// helpers declared in other _coverage_test.go files in package main.
type errCpmCovType string

func (e errCpmCovType) Error() string { return string(e) }

func errCpmCov(msg string) error { return errCpmCovType(msg) }
