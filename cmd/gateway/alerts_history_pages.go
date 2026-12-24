package main

import (
	"math"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/internal/gateway/repository"
)

const (
	defaultHistoryHours = 24
	defaultHistoryLimit = 100
	maxHistoryLimit     = 500
)

// historyPage reads the period and the page of a request. A value that makes no
// sense counts as not given.
func historyPage(r *http.Request) (hours, limit, offset int) {
	number := func(name string, fallback, lowest, highest int) int {
		n, err := strconv.Atoi(r.URL.Query().Get(name))
		if err != nil || n < lowest {
			return fallback
		}
		if n > highest {
			return highest
		}
		return n
	}
	return number("hours", defaultHistoryHours, 1, 100*365*24),
		number("limit", defaultHistoryLimit, 1, maxHistoryLimit),
		number("offset", 0, 0, math.MaxInt32)
}

// GetAlertHistoryCounts handles GET /api/v1/alerts/history/counts
func (h *AlertsHandler) GetAlertHistoryCounts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}
	hours, _, _ := historyPage(r)
	counts, err := h.repository.CountAlertHistory(r.Context(), hours)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to count the alerts", err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"status": "success", "hours": hours, "counts": counts})
}

// GetNotificationDeliveries handles GET /api/v1/alerts/deliveries
func (h *AlertsHandler) GetNotificationDeliveries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}
	hours, limit, offset := historyPage(r)
	deliveries, total, err := repository.NewNotificationLogSQL(h.repository.getDB()).List(r.Context(),
		repository.NotificationDeliveryFilter{
			Hours:   hours,
			Channel: r.URL.Query().Get("channel"),
			Status:  r.URL.Query().Get("status"),
			Limit:   limit,
			Offset:  offset,
		})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load the delivery log", err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"status": "success", "hours": hours, "total": total, "deliveries": deliveries,
	})
}
