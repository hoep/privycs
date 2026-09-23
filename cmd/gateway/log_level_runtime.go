package main

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Runtime log level.
//
// The settings page has always offered a log level, and it has never done
// anything. The value went into server_settings.system_log_level, which nothing
// read: the gateway takes its level from logging.level in privycs.json at
// startup, before any database connection exists. On 2026-09-21 the stored value
// was "debug" while the gateway ran at INFO -- the page showed a control that
// governed nothing, which is worse than offering no control at all.
//
// Precedence, from weakest to strongest:
//
//  1. logging.level in privycs.json -- the bootstrap level. It has to come first
//     because the logger must exist before the database is reachable.
//  2. system_log_level in server_settings -- the operator's stored choice,
//     applied as soon as the database is available.
//  3. PRIVYCS_LOG_LEVEL -- an explicit pin for the run, for the case where the
//     stored value is the reason you cannot see what is happening.
//
// A save through the settings API always takes effect immediately, even under a
// PRIVYCS_LOG_LEVEL pin: a human just asked for it. The pin returns on the next
// restart, and the save path says so out loud rather than letting the page
// disagree with the process again.

// logLevelEnvVar pins the level for one run, overriding the stored setting.
const logLevelEnvVar = "PRIVYCS_LOG_LEVEL"

// storedLogLevelTimeout bounds the startup read. A slow or unreachable database
// must not hold up the gateway for the sake of a log level.
const storedLogLevelTimeout = 5 * time.Second

// setRuntimeLogLevel applies a level to both global loggers and returns what was
// applied.
//
// ParseLogLevel maps anything it does not recognise to INFO, so a malformed
// stored value cannot turn the gateway verbose by accident. The event logger
// carries its own Logger and needs its own call -- see SetGlobalEventLevel.
func setRuntimeLogLevel(level string) logger.LogLevel {
	parsed := logger.ParseLogLevel(level)
	logger.SetGlobalLevel(parsed)
	logger.SetGlobalEventLevel(parsed)
	return parsed
}

// logLevelIsPinned reports whether PRIVYCS_LOG_LEVEL pins the level for this run.
func logLevelIsPinned() (string, bool) {
	pinned := strings.TrimSpace(os.Getenv(logLevelEnvVar))
	return pinned, pinned != ""
}

// applyStoredLogLevel applies server_settings.system_log_level once the database
// is available. Called from main after the gateway is constructed.
//
// Every outcome is reported, because a log level that silently fails to apply is
// the bug this function exists to fix.
func applyStoredLogLevel(ctx context.Context, db *sql.DB) {
	if db == nil {
		logger.Warning("log level: no database handle, keeping the level from the "+
			"configuration file (%s)", logger.GetGlobalLevel())
		return
	}

	if pinned, ok := logLevelIsPinned(); ok {
		logger.Info("log level: %s pins this run to %s, the stored setting is not applied",
			logLevelEnvVar, logger.ParseLogLevel(pinned))
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, storedLogLevelTimeout)
	defer cancel()

	stored, err := repository.NewServerSettingsSQL(db).GetSystemLogLevel(readCtx)
	if err != nil {
		logger.Warning("log level: cannot read the stored setting, keeping %s: %v",
			logger.GetGlobalLevel(), err)
		return
	}
	if strings.TrimSpace(stored) == "" {
		logger.Info("log level: nothing stored, keeping %s from the configuration file",
			logger.GetGlobalLevel())
		return
	}

	previous := logger.GetGlobalLevel()
	applied := setRuntimeLogLevel(stored)
	if applied == previous {
		logger.Info("log level: stored setting %q matches the running level %s",
			stored, applied)
		return
	}
	logger.Info("log level: applied the stored setting %q, %s -> %s",
		stored, previous, applied)
}

// applySavedLogLevel applies a level that an operator has just saved through the
// settings API, and returns the level now in force.
//
// It applies even under a PRIVYCS_LOG_LEVEL pin, and says so: a page that accepts
// a value the process ignores is exactly the defect being fixed here.
func applySavedLogLevel(level string) logger.LogLevel {
	previous := logger.GetGlobalLevel()
	applied := setRuntimeLogLevel(level)

	if pinned, ok := logLevelIsPinned(); ok {
		logger.Warning("log level: applied the saved setting %q (%s -> %s), but %s=%q "+
			"will pin %s again on the next restart",
			level, previous, applied, logLevelEnvVar, pinned, logger.ParseLogLevel(pinned))
		return applied
	}

	if applied == previous {
		logger.Info("log level: saved setting %q is already the running level %s",
			level, applied)
		return applied
	}
	logger.Info("log level: applied the saved setting %q, %s -> %s", level, previous, applied)
	return applied
}
