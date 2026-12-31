package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// The certificate messages that were already sent, stored in system_config.
// They were only kept in memory, so every restart of the gateway sent them
// again.
const (
	reportedDeviceCertsKey = "reported_device_certificates"
	reportedWebCertsKey    = "reported_web_certificates"
)

// loadReportedCerts returns the stored set, empty when there is none.
func loadReportedCerts(ctx context.Context, db *sql.DB, key string) map[string]bool {
	reported := map[string]bool{}
	var raw string
	err := repository.NewSystemConfigKVSQL(db).GetValueRow(ctx, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return reported
	}
	var names []string
	if err == nil {
		err = json.Unmarshal([]byte(raw), &names)
	}
	if err != nil {
		logger.Warning("[Certificates] sent messages not readable, they may be repeated: %v", err)
	}
	for _, name := range names {
		reported[name] = true
	}
	return reported
}

func saveReportedCerts(ctx context.Context, db *sql.DB, key string, reported map[string]bool) {
	names := make([]string, 0, len(reported))
	for name := range reported {
		names = append(names, name)
	}
	raw, err := json.Marshal(names)
	if err == nil {
		err = repository.NewSystemConfigKVSQL(db).UpsertValue(ctx, key, string(raw))
	}
	if err != nil {
		logger.Warning("[Certificates] sent messages not stored, they are repeated after a restart: %v", err)
	}
}
