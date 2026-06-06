package repository

import (
	"context"
	"database/sql"
)

// TwinAutosyncRepository reads and writes the singleton twin_autosync_settings
// row (id = 1) that governs digital-twin auto-sync behaviour.
type TwinAutosyncRepository interface {
	// GetSettingsRow returns the six settings columns of the id=1 row.
	// Pattern-D row-handoff: the caller scans into its TwinAutosyncSettings.
	GetSettingsRow(ctx context.Context) *sql.Row

	// UpsertSettings inserts-or-updates the id=1 row. The six column values
	// are passed variadically (the settings struct lives in package main).
	UpsertSettings(ctx context.Context, args ...interface{}) error
}
