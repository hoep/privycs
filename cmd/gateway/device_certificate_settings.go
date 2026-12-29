package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// How long the certificates of VPN devices (OpenVPN and IPSec) are valid.
// Stored in system_config as JSON; it counts for certificates issued from then
// on.
//
//	GET /api/v1/settings/device-certificates
//	PUT /api/v1/settings/device-certificates

const (
	deviceCertConfigKey    = "device_certificates"
	deviceCertDefaultYears = 5
	deviceCertMinYears     = 1
	deviceCertMaxYears     = 10
)

type deviceCertSettings struct {
	ValidityYears int `json:"validity_years"`
}

func (s deviceCertSettings) valid() bool {
	return s.ValidityYears >= deviceCertMinYears && s.ValidityYears <= deviceCertMaxYears
}

func loadDeviceCertSettings(ctx context.Context, db *sql.DB) (deviceCertSettings, error) {
	settings := deviceCertSettings{ValidityYears: deviceCertDefaultYears}
	var stored sql.NullString
	err := repository.NewSystemConfigKVSQL(db).GetValueRow(ctx, deviceCertConfigKey).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && stored.String == "") {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	var read deviceCertSettings
	if err := json.Unmarshal([]byte(stored.String), &read); err != nil {
		return settings, err
	}
	if !read.valid() {
		return settings, fmt.Errorf("stored validity of %d years is out of range", read.ValidityYears)
	}
	return read, nil
}

// deviceCertDays is the validity in days for a device certificate issued now
// by the CA. A certificate never outlives its CA.
func (g *Gateway) deviceCertDays(ctx context.Context, caPEM string) int {
	settings, err := loadDeviceCertSettings(ctx, g.dbManager.GetDB())
	if err != nil {
		logger.Warning("Device certificate validity not readable, using %d years: %v", settings.ValidityYears, err)
	}
	now := time.Now()
	return certDaysWithinCA(now, now.AddDate(settings.ValidityYears, 0, 0), caPEM)
}

// certDaysWithinCA returns the whole days from now until the wanted end, or
// until the CA's own end when that comes first.
func certDaysWithinCA(now, until time.Time, caPEM string) int {
	if ca := parseCertificatePEM(caPEM); ca != nil && ca.NotAfter.Before(until) {
		until = ca.NotAfter
	}
	return max(1, int(until.Sub(now).Hours()/24))
}

// HandleGetDeviceCertSettings returns the validity of new device certificates.
func (g *Gateway) HandleGetDeviceCertSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := loadDeviceCertSettings(r.Context(), g.dbManager.GetDB())
	if err != nil {
		logger.Error("Failed to load the device certificate settings: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load configuration", nil)
		return
	}
	g.respondJSON(w, map[string]interface{}{"success": true, "config": settings})
}

// HandleUpdateDeviceCertSettings stores the validity of new device
// certificates.
func (g *Gateway) HandleUpdateDeviceCertSettings(w http.ResponseWriter, r *http.Request) {
	var settings deviceCertSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON", nil)
		return
	}
	if !settings.valid() {
		respondWithError(w, http.StatusBadRequest,
			fmt.Sprintf("The validity must be between %d and %d years", deviceCertMinYears, deviceCertMaxYears), nil)
		return
	}
	value, err := json.Marshal(settings)
	if err == nil {
		err = repository.NewSystemConfigKVSQL(g.dbManager.GetDB()).UpsertValue(r.Context(), deviceCertConfigKey, string(value))
	}
	if err != nil {
		logger.Error("Failed to save the device certificate settings: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save configuration", nil)
		return
	}
	g.respondJSON(w, map[string]interface{}{"success": true, "config": settings})
}
