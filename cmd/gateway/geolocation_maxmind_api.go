package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

var maxmindAccountIDPattern = regexp.MustCompile(`^[0-9]{1,12}$`)

// handleGetGeoMaxMind reports the MaxMind account ID and whether a license
// key is stored. The key itself is write-only.
func (g *Gateway) handleGetGeoMaxMind(w http.ResponseWriter, r *http.Request) {
	creds := loadGeoCredentials(r.Context(), g.geoDB())
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":          true,
		"account_id":       creds.AccountID,
		"license_key_set":  creds.LicenseKey != "",
		"license_key_hint": secretHint(creds.LicenseKey),
		"source":           map[bool]string{true: geoSourceMaxMind, false: geoSourceMirror}[creds.usable()],
	})
}

// handleSetGeoMaxMind stores the MaxMind credentials. An empty license_key
// keeps the stored one; clear_license_key removes it.
func (g *Gateway) handleSetGeoMaxMind(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID       string `json:"account_id"`
		LicenseKey      string `json:"license_key"`
		ClearLicenseKey bool   `json:"clear_license_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.AccountID != "" && !maxmindAccountIDPattern.MatchString(req.AccountID) {
		respondWithError(w, http.StatusBadRequest, "MaxMind account ID must be numeric", nil)
		return
	}
	db := g.geoDB()
	if db == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}
	var key interface{}
	switch {
	case req.ClearLicenseKey:
		key = ""
	case req.LicenseKey != "":
		key = EncryptedString(req.LicenseKey)
	}
	if err := repository.NewServerSettingsSQL(db).SetGeoMaxMindCredentials(r.Context(), req.AccountID, key); err != nil {
		logger.Error("geolocation: cannot save MaxMind credentials: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save MaxMind credentials", nil)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{"success": true, "message": "MaxMind credentials saved"})
}

// geoAutoUpdateEnabled keeps the weekly update off under go test: it
// downloads from the internet and replaces the databases on disk.
var geoAutoUpdateEnabled = !testing.Testing()

// geoAutoUpdateMaxAge is how old the installed City database may get before
// the scheduler looks for a newer one. GeoLite2 is published twice a week.
const geoAutoUpdateMaxAge = 7 * 24 * time.Hour

// geoUpdateDue reports whether the installed database is old enough (or
// missing) for the weekly check.
func geoUpdateDue(modTime time.Time, exists bool, now time.Time) bool {
	return !exists || now.Sub(modTime) >= geoAutoUpdateMaxAge
}

// startGeoAutoUpdate checks once a day and updates the GeoLite2 databases
// when the installed ones are a week old. They were only ever updated by
// hand; on 2026-12-19 they were three months old.
func (g *Gateway) startGeoAutoUpdate() {
	if !geoAutoUpdateEnabled {
		return
	}
	go func() {
		// First check shortly after start, then daily.
		timer := time.NewTimer(10 * time.Minute)
		defer timer.Stop()
		for range timer.C {
			g.runGeoAutoUpdate()
			timer.Reset(24 * time.Hour)
		}
	}()
}

func (g *Gateway) runGeoAutoUpdate() {
	info, err := os.Stat(geolocationDBPath)
	exists := err == nil
	var mod time.Time
	if exists {
		mod = info.ModTime()
	}
	if !geoUpdateDue(mod, exists, time.Now()) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	creds := loadGeoCredentials(ctx, g.geoDB())
	current := installedGeoVersion()
	if latest, _, err := latestGeoVersion(ctx, creds); err == nil && latest != "" && latest == current && exists {
		// Nothing newer yet: refresh the timestamp so the next check is a
		// week from now rather than tomorrow.
		now := time.Now()
		_ = os.Chtimes(geolocationDBPath, now, now)
		return
	}
	version, source, err := installLatestGeoDatabases(ctx, creds)
	if err != nil {
		logger.Error("geolocation: automatic update failed (%s): %v", source, err)
		if g.notificationDispatcher != nil {
			g.notificationDispatcher.Dispatch(NotificationEvent{
				Type:     "geolocation_update_failed",
				Title:    "Geolocation database update failed",
				Message:  "The weekly GeoLite2 update failed: " + err.Error(),
				Severity: SeverityWarning,
				Category: "maintenance",
			})
		}
		return
	}
	logger.Info("geolocation: databases updated to %s (source %s)", version, source)
}
