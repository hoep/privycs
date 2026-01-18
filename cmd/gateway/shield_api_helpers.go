package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// CityCoordinates represents geographic coordinates for a city
type CityCoordinates struct {
	Latitude  float64
	Longitude float64
}

// cityCoordinatesMap contains coordinates for major VPN provider cities
// Used to enrich exit point geo data when database values are missing
var cityCoordinatesMap = map[string]CityCoordinates{
	// Germany
	"frankfurt":      {50.1169, 8.6837},
	"berlin":         {52.5200, 13.4050},
	"munich":         {48.1351, 11.5820},
	"dusseldorf":     {51.2277, 6.7735},
	"hamburg":        {53.5511, 9.9937},
	// Austria
	"vienna":         {48.2082, 16.3738},
	"salzburg":       {47.8095, 13.0550},
	"graz":           {47.0707, 15.4395},
	// Switzerland
	"zurich":         {47.3769, 8.5417},
	"geneva":         {46.2044, 6.1432},
	// Netherlands
	"amsterdam":      {52.3676, 4.9041},
	"rotterdam":      {51.9225, 4.4792},
	// UK
	"london":         {51.5074, -0.1278},
	"manchester":     {53.4808, -2.2426},
	// France
	"paris":          {48.8566, 2.3522},
	"marseille":      {43.2965, 5.3698},
	// USA
	"new york":       {40.7128, -74.0060},
	"los angeles":    {34.0522, -118.2437},
	"chicago":        {41.8781, -87.6298},
	"miami":          {25.7617, -80.1918},
	"dallas":         {32.7767, -96.7970},
	"seattle":        {47.6062, -122.3321},
	"san francisco":  {37.7749, -122.4194},
	"atlanta":        {33.7490, -84.3880},
	"denver":         {39.7392, -104.9903},
	"phoenix":        {33.4484, -112.0740},
	"ashburn":        {39.0438, -77.4874},
	// Canada
	"toronto":        {43.6532, -79.3832},
	"montreal":       {45.5017, -73.5673},
	"vancouver":      {49.2827, -123.1207},
	// Japan
	"tokyo":          {35.6762, 139.6503},
	"osaka":          {34.6937, 135.5023},
	// Singapore
	"singapore":      {1.3521, 103.8198},
	// Australia
	"sydney":         {-33.8688, 151.2093},
	"melbourne":      {-37.8136, 144.9631},
	// Other European
	"stockholm":      {59.3293, 18.0686},
	"copenhagen":     {55.6761, 12.5683},
	"oslo":           {59.9139, 10.7522},
	"helsinki":       {60.1699, 24.9384},
	"warsaw":         {52.2297, 21.0122},
	"prague":         {50.0755, 14.4378},
	"budapest":       {47.4979, 19.0402},
	"bucharest":      {44.4268, 26.1025},
	"sofia":          {42.6977, 23.3219},
	"madrid":         {40.4168, -3.7038},
	"barcelona":      {41.3851, 2.1734},
	"lisbon":         {38.7223, -9.1393},
	"rome":           {41.9028, 12.4964},
	"milan":          {45.4642, 9.1900},
	"dublin":         {53.3498, -6.2603},
	"brussels":       {50.8503, 4.3517},
	// Asia
	"hong kong":      {22.3193, 114.1694},
	"seoul":          {37.5665, 126.9780},
	"taipei":         {25.0330, 121.5654},
	"mumbai":         {19.0760, 72.8777},
	// South America
	"sao paulo":      {-23.5505, -46.6333},
	"buenos aires":   {-34.6037, -58.3816},
	// Middle East
	"dubai":          {25.2048, 55.2708},
	"tel aviv":       {32.0853, 34.7818},
}

// lookupCityCoordinates returns coordinates for a city name
// Returns nil if city is not found in the map
func lookupCityCoordinates(city string) *CityCoordinates {
	if city == "" {
		return nil
	}

	// Normalize city name: lowercase, trim spaces
	normalizedCity := strings.ToLower(strings.TrimSpace(city))

	// Try direct lookup
	if coords, ok := cityCoordinatesMap[normalizedCity]; ok {
		return &coords
	}

	// Try partial match (e.g., "Frankfurt am Main" -> "frankfurt")
	for key, coords := range cityCoordinatesMap {
		if strings.Contains(normalizedCity, key) {
			return &coords
		}
	}

	return nil
}

// enrichExitPointCoordinates enriches exit point geo coordinates based on city name
// This is used when database geo_latitude/geo_longitude are NULL or 0
func (g *Gateway) enrichExitPointCoordinates(shields []ShieldConnection) {
	for i := range shields {
		// Only enrich if exit coordinates are 0 (not set) but we have exit city
		if (shields[i].ExitLatitude == 0 && shields[i].ExitLongitude == 0) && shields[i].ExitCity != "" {
			if coords := lookupCityCoordinates(shields[i].ExitCity); coords != nil {
				shields[i].ExitLatitude = coords.Latitude
				shields[i].ExitLongitude = coords.Longitude
				logger.Debug("Enriched exit point %s with city coords: %s (%.4f, %.4f)",
					shields[i].ExitPeerName, shields[i].ExitCity, coords.Latitude, coords.Longitude)
			} else {
				logger.Debug("No coordinates found for exit city: %s", shields[i].ExitCity)
			}
		}
	}
}

// HandleGetShieldStats returns statistics for active shields
// GET /api/v1/vpn/overlay/shield-stats
func (g *Gateway) HandleGetShieldStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	logger.Debug("GET /api/v1/vpn/overlay/shield-stats")

	// Query all active shields
	query := `
		SELECT
			osc.latency_ms,
			osc.client_country_code
		FROM overlay_shield_connections osc
		WHERE osc.connection_status = 'active'
		  AND osc.updated_at > NOW() - INTERVAL '5 minutes'
	`

	rows, err := g.dbManager.GetDB().QueryContext(ctx, query)
	if err != nil {
		logger.Error("Failed to query shield stats: %v", err)
		http.Error(w, "Database query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	shields := []ShieldConnection{}
	for rows.Next() {
		var shield ShieldConnection
		if err := rows.Scan(&shield.LatencyMs, &shield.ClientCountryCode); err != nil {
			continue
		}
		shields = append(shields, shield)
	}

	stats := g.calculateShieldStats(shields)

	response := map[string]interface{}{
		"status":    "success",
		"stats":     stats,
		"timestamp": time.Now().Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// calculateShieldStats generates statistics for active shields
func (g *Gateway) calculateShieldStats(shields []ShieldConnection) map[string]interface{} {
	if len(shields) == 0 {
		return map[string]interface{}{
			"total_active":       0,
			"countries":          0,
			"avg_latency_ms":     0,
			"latency_excellent":  0,
			"latency_good":       0,
			"latency_acceptable": 0,
			"latency_poor":       0,
		}
	}

	countrySet := make(map[string]bool)
	var totalLatency float64
	latencyBuckets := map[string]int{
		"excellent":  0, // < 50ms
		"good":       0, // 50-100ms
		"acceptable": 0, // 100-200ms
		"poor":       0, // > 200ms
	}

	for _, shield := range shields {
		if shield.ClientCountryCode != "" {
			countrySet[shield.ClientCountryCode] = true
		}
		totalLatency += shield.LatencyMs

		// Categorize latency
		if shield.LatencyMs < 50 {
			latencyBuckets["excellent"]++
		} else if shield.LatencyMs < 100 {
			latencyBuckets["good"]++
		} else if shield.LatencyMs < 200 {
			latencyBuckets["acceptable"]++
		} else {
			latencyBuckets["poor"]++
		}
	}

	return map[string]interface{}{
		"total_active":       len(shields),
		"countries":          len(countrySet),
		"avg_latency_ms":     totalLatency / float64(len(shields)),
		"latency_excellent":  latencyBuckets["excellent"],
		"latency_good":       latencyBuckets["good"],
		"latency_acceptable": latencyBuckets["acceptable"],
		"latency_poor":       latencyBuckets["poor"],
	}
}
