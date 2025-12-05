package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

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
