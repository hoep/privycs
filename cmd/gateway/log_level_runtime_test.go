package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/testutil"
)

// withRestoredLogLevel puts both global loggers back afterwards. Without this a
// test that raises the level leaks into every test that runs after it.
func withRestoredLogLevel(t *testing.T) {
	t.Helper()
	mainLevel := logger.GetGlobalLevel()
	eventLevel := logger.GetGlobalEventLevel()
	t.Cleanup(func() {
		logger.SetGlobalLevel(mainLevel)
		logger.SetGlobalEventLevel(eventLevel)
	})
}

// TestSetRuntimeLogLevelReachesBothLoggers is the point of the change. The event
// logger holds its own Logger, so a level change that only calls SetGlobalLevel
// would leave it emitting Info-level events at an ERROR setting.
func TestSetRuntimeLogLevelReachesBothLoggers(t *testing.T) {
	withRestoredLogLevel(t)
	logger.InitGlobalLogger("gateway", logger.INFO)
	logger.InitGlobalEventLogger("gateway", logger.INFO)

	if got := setRuntimeLogLevel("error"); got != logger.ERROR {
		t.Fatalf("applied = %v, want ERROR", got)
	}
	if got := logger.GetGlobalLevel(); got != logger.ERROR {
		t.Errorf("main logger = %v, want ERROR", got)
	}
	if got := logger.GetGlobalEventLevel(); got != logger.ERROR {
		t.Errorf("event logger = %v, want ERROR -- it carries its own Logger and "+
			"needs its own call, otherwise it keeps logging events at Info", got)
	}
}

// TestMalformedLevelFallsBackToInfo: a stored value nobody validated must not be
// able to turn the gateway verbose.
func TestMalformedLevelFallsBackToInfo(t *testing.T) {
	withRestoredLogLevel(t)
	logger.InitGlobalLogger("gateway", logger.WARNING)
	logger.InitGlobalEventLogger("gateway", logger.WARNING)

	for _, bad := range []string{"", "verbose", "TRACE-ish", "0"} {
		if got := setRuntimeLogLevel(bad); got != logger.INFO {
			t.Errorf("setRuntimeLogLevel(%q) = %v, want INFO", bad, got)
		}
	}
	// TRACE is a real level and must still be reachable.
	if got := setRuntimeLogLevel("trace"); got != logger.TRACE {
		t.Errorf("trace = %v, want TRACE", got)
	}
}

// TestStoredLevelIsAppliedAtStartup covers the fix: the value in
// server_settings.system_log_level now governs the running process.
func TestStoredLevelIsAppliedAtStartup(t *testing.T) {
	withRestoredLogLevel(t)
	t.Setenv(logLevelEnvVar, "")
	logger.InitGlobalLogger("gateway", logger.INFO)
	logger.InitGlobalEventLogger("gateway", logger.INFO)

	db, mock := gwMockDBOnly(t)
	mock.ExpectQuery("SELECT system_log_level FROM server_settings").
		WillReturnRows(sqlmock.NewRows([]string{"system_log_level"}).AddRow("debug"))

	applyStoredLogLevel(context.Background(), db)

	if got := logger.GetGlobalLevel(); got != logger.DEBUG {
		t.Errorf("main logger = %v, want DEBUG from the stored setting; before this "+
			"change the stored value was read by nothing", got)
	}
	if got := logger.GetGlobalEventLevel(); got != logger.DEBUG {
		t.Errorf("event logger = %v, want DEBUG", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("stored level not read: %v", err)
	}
}

// TestEnvPinBeatsStoredLevelAtStartup covers the escape hatch: when the stored
// value is the reason you cannot see anything, PRIVYCS_LOG_LEVEL wins and the
// database is not even consulted.
func TestEnvPinBeatsStoredLevelAtStartup(t *testing.T) {
	withRestoredLogLevel(t)
	t.Setenv(logLevelEnvVar, "trace")
	logger.InitGlobalLogger("gateway", logger.TRACE)
	logger.InitGlobalEventLogger("gateway", logger.TRACE)

	db, mock := gwMockDBOnly(t)
	// deliberately NO query expectation

	applyStoredLogLevel(context.Background(), db)

	if got := logger.GetGlobalLevel(); got != logger.TRACE {
		t.Errorf("main logger = %v, want TRACE; the pin must not be overridden", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the database must not be consulted under a pin: %v", err)
	}
}

// TestUnsetAndUnreadableStoredLevelKeepTheBootLevel: neither an empty column nor
// a failing read may guess a level.
func TestUnsetAndUnreadableStoredLevelKeepTheBootLevel(t *testing.T) {
	withRestoredLogLevel(t)
	t.Setenv(logLevelEnvVar, "")

	for _, tc := range []struct {
		name  string
		setup func(sqlmock.Sqlmock)
	}{
		{"no row", func(m sqlmock.Sqlmock) {
			m.ExpectQuery("SELECT system_log_level").
				WillReturnRows(sqlmock.NewRows([]string{"system_log_level"}))
		}},
		{"null column", func(m sqlmock.Sqlmock) {
			m.ExpectQuery("SELECT system_log_level").
				WillReturnRows(sqlmock.NewRows([]string{"system_log_level"}).AddRow(nil))
		}},
		{"read fails", func(m sqlmock.Sqlmock) {
			m.ExpectQuery("SELECT system_log_level").WillReturnError(context.DeadlineExceeded)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logger.InitGlobalLogger("gateway", logger.WARNING)
			logger.InitGlobalEventLogger("gateway", logger.WARNING)
			db, mock := gwMockDBOnly(t)
			tc.setup(mock)

			applyStoredLogLevel(context.Background(), db)

			if got := logger.GetGlobalLevel(); got != logger.WARNING {
				t.Errorf("level = %v, want the boot level WARNING kept", got)
			}
		})
	}
}

// TestNilDatabaseKeepsTheBootLevel: a gateway without a database handle must not
// panic on the way up.
func TestNilDatabaseKeepsTheBootLevel(t *testing.T) {
	withRestoredLogLevel(t)
	logger.InitGlobalLogger("gateway", logger.WARNING)
	logger.InitGlobalEventLogger("gateway", logger.WARNING)

	applyStoredLogLevel(context.Background(), nil)

	if got := logger.GetGlobalLevel(); got != logger.WARNING {
		t.Errorf("level = %v, want WARNING", got)
	}
}

// TestSavedLevelAppliesEvenUnderAPin: a page that accepts a value the process
// ignores is the defect being fixed, so an explicit save always takes effect.
func TestSavedLevelAppliesEvenUnderAPin(t *testing.T) {
	withRestoredLogLevel(t)
	t.Setenv(logLevelEnvVar, "trace")
	logger.InitGlobalLogger("gateway", logger.TRACE)
	logger.InitGlobalEventLogger("gateway", logger.TRACE)

	if got := applySavedLogLevel("warning"); got != logger.WARNING {
		t.Fatalf("applied = %v, want WARNING", got)
	}
	if got := logger.GetGlobalLevel(); got != logger.WARNING {
		t.Errorf("main logger = %v, want WARNING -- a human just asked for it", got)
	}
	if got := logger.GetGlobalEventLevel(); got != logger.WARNING {
		t.Errorf("event logger = %v, want WARNING", got)
	}
}

// gwMockDBOnly returns just the mocked *sql.DB, for the functions that take a
// handle rather than a Gateway.
func gwMockDBOnly(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	return testutil.NewSQLMock(t)
}
