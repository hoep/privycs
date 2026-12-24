package main

import (
	"context"
	"fmt"
	"math"
	"net"
	"net/http"
	"sort"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/oschwald/geoip2-golang"
)

// attackSource counts the bans or alerts of one address on one site.
type attackSource struct {
	IP      string
	AgentID string
	Count   int
}

// AttackSources counts the bans in force or the alerts of both engines per
// address and site.
func (r *CrowdSecRepository) AttackSources(ctx context.Context, kind string, f banListFilter) ([]attackSource, error) {
	query := `SELECT HOST(ip), agent_id, SUM(n) FROM (
			SELECT src_ip AS ip, agent_id, COUNT(*) AS n FROM suricata_alerts
			WHERE timestamp >= $1 AND ($2 = '' OR agent_id = $2) GROUP BY 1, 2
			UNION ALL
			SELECT ip_address, agent_id, COUNT(*) FROM crowdsec_alerts
			WHERE created_at >= $1 AND ip_address IS NOT NULL AND ` + crowdsecOwnAlert + ` AND ($2 = '' OR agent_id = $2) GROUP BY 1, 2
		) s GROUP BY 1, 2`
	if kind == "bans" {
		query = `SELECT HOST(ip_address), agent_id, COUNT(*) FROM crowdsec_decisions
			WHERE is_active AND (expires_at IS NULL OR expires_at > NOW())
				AND created_at >= $1 AND ($2 = '' OR agent_id = $2) GROUP BY 1, 2`
	}
	rows, err := r.getDB().QueryContext(ctx, query, f.Since, f.AgentID)
	var sources []attackSource
	err = readRows(rows, err, func() error {
		var s attackSource
		if err := rows.Scan(&s.IP, &s.AgentID, &s.Count); err != nil {
			return err
		}
		sources = append(sources, s)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query attack sources: %w", err)
	}
	return sources, nil
}

// attackLocation is one point of the map.
type attackLocation struct {
	Country     string         `json:"country"`
	CountryCode string         `json:"country_code"`
	Latitude    float64        `json:"latitude"`
	Longitude   float64        `json:"longitude"`
	Count       int            `json:"count"`
	UniqueIPs   int            `json:"unique_ips"`
	Agents      map[string]int `json:"agents"`
}

// groupAttackSources joins the addresses within about 100 km to one point.
// locate returns nil for an address without a known position; those are only
// counted.
func groupAttackSources(sources []attackSource, locate func(ip string) *attackLocation) (locations []*attackLocation, unlocated int) {
	points := map[string]*attackLocation{}
	byIP := map[string]*attackLocation{}
	for _, source := range sources {
		point, seen := byIP[source.IP]
		if !seen {
			if found := locate(source.IP); found != nil {
				key := fmt.Sprintf("%s_%.0f_%.0f", found.CountryCode, math.Round(found.Latitude), math.Round(found.Longitude))
				if points[key] == nil {
					found.Agents = map[string]int{}
					points[key] = found
				}
				point = points[key]
				point.UniqueIPs++
			}
			byIP[source.IP] = point
		}
		if point == nil {
			unlocated += source.Count
			continue
		}
		point.Count += source.Count
		point.Agents[source.AgentID] += source.Count
	}
	locations = make([]*attackLocation, 0, len(points))
	for _, point := range points {
		locations = append(locations, point)
	}
	sort.Slice(locations, func(i, j int) bool {
		if locations[i].Count != locations[j].Count {
			return locations[i].Count > locations[j].Count
		}
		return locations[i].Country < locations[j].Country
	})
	return locations, unlocated
}

// handleAttackMap returns where the banned or attacking addresses are.
func (g *Gateway) handleAttackMap(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind != "bans" && kind != "alerts" {
		respondWithError(w, http.StatusBadRequest, "kind must be bans or alerts", nil)
		return
	}
	filter, err := parseBanListFilter(withoutQuery(r, "kind"))
	if err != nil || filter.Since.IsZero() {
		respondWithError(w, http.StatusBadRequest, "Invalid time range", err)
		return
	}
	database, err := geoip2.Open(geolocationDBPath)
	if err != nil {
		respondWithError(w, http.StatusServiceUnavailable, "The geolocation database is not installed", err)
		return
	}
	defer func() { _ = database.Close() }()

	ctx, cancel := context.WithTimeout(r.Context(), alertQueryTimeout)
	defer cancel()
	sources, err := NewCrowdSecRepository(g.dbManager.GetDB).AttackSources(ctx, kind, filter)
	if err != nil {
		logger.Error("Failed to load the attack map: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the attack sources", err)
		return
	}
	locations, unlocated := groupAttackSources(sources, func(ip string) *attackLocation {
		record, err := database.City(net.ParseIP(ip))
		if err != nil || (record.Location.Latitude == 0 && record.Location.Longitude == 0) {
			return nil
		}
		return &attackLocation{
			Country: record.Country.Names["en"], CountryCode: record.Country.IsoCode,
			Latitude: record.Location.Latitude, Longitude: record.Location.Longitude,
		}
	})
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"success": true, "locations": locations, "unlocated": unlocated})
}

// withoutQuery returns the request without one query parameter.
func withoutQuery(r *http.Request, name string) *http.Request {
	clone := r.Clone(r.Context())
	query := clone.URL.Query()
	query.Del(name)
	clone.URL.RawQuery = query.Encode()
	return clone
}
