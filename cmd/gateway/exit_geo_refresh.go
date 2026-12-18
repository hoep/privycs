package main

import (
	"context"
	"database/sql"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Exit geo country
//
// Geo routing (geo_nearest) picked exits by the country the provider names
// (provider_country_code). Streaming and CDN services decide by geolocation
// databases instead: Mullvad's at-vie-wg-002 is in Vienna for Mullvad but in
// Romania for MaxMind (the network belongs to M247 Europe SRL), so a client
// "in Austria" got an exit that n-tv treats as Romanian and blocks videos on.
// The gateway now stores the GeoLite2 country of each exit's endpoint in
// wireguard_peers.geo_country_code; exit selection uses it before the
// provider's country (owner decision 2026-12-18: an exit counts as its geo
// country).

const (
	exitGeoRefreshInitialDelay = time.Minute
	exitGeoRefreshInterval     = 6 * time.Hour
)

// StartExitGeoRefresher keeps the exits' geo country current (new exits,
// GeoLite2 database updates).
func (g *Gateway) StartExitGeoRefresher() {
	time.Sleep(exitGeoRefreshInitialDelay)
	ticker := time.NewTicker(exitGeoRefreshInterval)
	defer ticker.Stop()
	for {
		g.refreshExitGeoOnce()
		<-ticker.C
	}
}

func (g *Gateway) refreshExitGeoOnce() {
	if g.dbManager == nil || !g.isGeolocationDBAvailable() {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	changed, err := refreshExitGeoCountries(ctx, db, func(ip string) (string, error) {
		geo, err := g.lookupIP(ip)
		return geo.CountryCode, err
	})
	if err != nil {
		logger.Warning("[ExitGeo] refresh failed: %v", err)
		return
	}
	if changed > 0 {
		logger.Info("[ExitGeo] updated the geo country of %d exit(s)", changed)
	}
}

// refreshExitGeoCountries looks up each provider exit's endpoint IP and stores
// its country when it differs from the stored one. Hostname endpoints are
// skipped (no lookup through DNS from here). Returns the number of updates.
func refreshExitGeoCountries(ctx context.Context, db *sql.DB, lookup func(ip string) (string, error)) (int, error) {
	repo := repository.NewWireGuardSQL(db)
	rows, err := repo.ProviderExitEndpointsRows(ctx)
	if err != nil {
		return 0, err
	}
	type exitRow struct {
		id               int
		endpoint, stored string
	}
	var exits []exitRow
	for rows.Next() {
		var e exitRow
		if err := rows.Scan(&e.id, &e.endpoint, &e.stored); err != nil {
			_ = rows.Close()
			return 0, err
		}
		exits = append(exits, e)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()

	changed := 0
	for _, e := range exits {
		country, ok := geoCountryFor(e.endpoint, e.stored, lookup)
		if !ok {
			continue
		}
		if err := repo.SetPeerGeoCountry(ctx, e.id, country); err != nil {
			return changed, err
		}
		changed++
	}

	// OpenVPN and IPsec exits: same rule, their server address.
	for _, kind := range []string{"openvpn", "ipsec"} {
		n, err := refreshOverlayExitGeo(ctx, repo, kind, lookup)
		changed += n
		if err != nil {
			return changed, err
		}
	}
	return changed, nil
}

// refreshOverlayExitGeo updates the geo country of OpenVPN or IPsec exits.
func refreshOverlayExitGeo(ctx context.Context, repo *repository.WireGuardSQL, kind string, lookup func(ip string) (string, error)) (int, error) {
	rows, err := repo.OverlayExitServerAddressesRows(ctx, kind)
	if err != nil {
		return 0, err
	}
	type exitRow struct {
		id              int
		address, stored string
	}
	var exits []exitRow
	for rows.Next() {
		var e exitRow
		if err := rows.Scan(&e.id, &e.address, &e.stored); err != nil {
			_ = rows.Close()
			return 0, err
		}
		exits = append(exits, e)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()

	changed := 0
	for _, e := range exits {
		country, ok := geoCountryFor(e.address, e.stored, lookup)
		if !ok {
			continue
		}
		if err := repo.SetOverlayExitGeoCountry(ctx, kind, e.id, country); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}

// geoCountryFor looks up an exit address and reports the country to store,
// or false when the address is no IP, the lookup failed or nothing changed.
func geoCountryFor(address, stored string, lookup func(ip string) (string, error)) (string, bool) {
	ip := endpointIP(address)
	if ip == "" {
		return "", false
	}
	country, err := lookup(ip)
	country = strings.ToUpper(strings.TrimSpace(country))
	if err != nil || len(country) != 2 || country == stored {
		return "", false
	}
	return country, true
}

// endpointIP returns the IP of a "host:port" / "[v6]:port" endpoint, or ""
// when the host is not an IP literal.
func endpointIP(endpoint string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(endpoint))
	if err != nil {
		host = strings.Trim(strings.TrimSpace(endpoint), "[]")
	}
	if net.ParseIP(host) == nil {
		return ""
	}
	return host
}
