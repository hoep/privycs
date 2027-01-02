package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// The statistics endpoints accept the known time ranges and refuse everything
// else with 400, without asking the database.
func TestCrowdSecStatistics_TimeRange(t *testing.T) {
	type endpoint struct {
		handler func(*Gateway) http.HandlerFunc
		table   string
		columns []string
	}
	endpoints := map[string]endpoint{
		"alert": {func(g *Gateway) http.HandlerFunc { return g.handleGetCrowdSecAlertStatistics },
			"crowdsec_alerts", []string{"total", "last_hour", "last_24h"}},
		"decision": {func(g *Gateway) http.HandlerFunc { return g.handleGetCrowdSecDecisionStatistics },
			"crowdsec_decisions", []string{"total", "active", "expired", "manual", "community", "ban"}},
	}
	call := func(g *Gateway, e endpoint, timeRange string) int {
		req := httptest.NewRequest(http.MethodGet, "/x?time_range="+url.QueryEscape(timeRange), nil)
		rec := httptest.NewRecorder()
		e.handler(g)(rec, mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"}))
		return rec.Code
	}
	for name, e := range endpoints {
		for timeRange, condition := range map[string]string{
			"": `\$1$`, "all": `\$1$`, "1h": `INTERVAL '1h'$`, "24h": `INTERVAL '24h'$`,
			"7d": `INTERVAL '7d'$`, "30d": `INTERVAL '30d'$`, "1y": `INTERVAL '1y'$`,
		} {
			g, mock := newReadHandlerGateway(t)
			row := sqlmock.NewRows(e.columns)
			switch len(e.columns) {
			case 3:
				row.AddRow(1, 1, 1)
			default:
				row.AddRow(1, 1, 1, 1, 1, 1)
			}
			mock.ExpectQuery("FROM " + e.table + `\s+WHERE agent_id = .*` + condition).WithArgs("agent-1").WillReturnRows(row)
			if code := call(g, e, timeRange); code != http.StatusOK {
				t.Errorf("%s statistics, %q: status %d", name, timeRange, code)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("%s statistics, %q: %v", name, timeRange, err)
			}
		}
		for _, timeRange := range []string{"bogus", "1h'", "1 hour", "-1h"} {
			g, _ := newReadHandlerGateway(t) // any query fails: none is expected
			if code := call(g, e, timeRange); code != http.StatusBadRequest {
				t.Errorf("%s statistics, %q: status %d, want 400", name, timeRange, code)
			}
		}
	}
}
