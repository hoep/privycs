package main

import (
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// HandleBandwidthHistory returns aggregated bandwidth data for dashboard charts
func (g *Gateway) HandleBandwidthHistory(w http.ResponseWriter, r *http.Request) {
	rangeParam := r.URL.Query().Get("range")
	if rangeParam == "" {
		rangeParam = "24h"
	}

	var interval string
	var table string
	var since time.Time
	now := time.Now()

	switch rangeParam {
	case "1h":
		since = now.Add(-1 * time.Hour)
		table = "network_metrics_1min"
		interval = "minute"
	case "24h":
		since = now.Add(-24 * time.Hour)
		table = "network_metrics_5min"
		interval = "hour"
	case "7d":
		since = now.Add(-7 * 24 * time.Hour)
		table = "network_metrics_hourly"
		interval = "hour"
	case "30d":
		since = now.Add(-30 * 24 * time.Hour)
		table = "network_metrics_daily"
		interval = "day"
	default:
		respondWithError(w, http.StatusBadRequest, "Invalid range. Use 1h, 24h, 7d, or 30d", nil)
		return
	}

	db := g.connectionPool.GetDB()

	rows, err := repository.NewDashboardSQL(db).QueryBandwidthHistoryRows(r.Context(), interval, table, since)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query bandwidth data", err)
		return
	}
	defer rows.Close()

	type BandwidthPoint struct {
		Time string `json:"time"`
		RX   int64  `json:"rx"`
		TX   int64  `json:"tx"`
	}

	var data []BandwidthPoint
	for rows.Next() {
		var bp BandwidthPoint
		var t time.Time
		if err := rows.Scan(&t, &bp.RX, &bp.TX); err != nil {
			continue
		}
		bp.Time = t.Format(time.RFC3339)
		data = append(data, bp)
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query bandwidth data", err)
		return
	}

	if data == nil {
		data = []BandwidthPoint{}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    data,
		"range":   rangeParam,
	})
}
