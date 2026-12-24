package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGroupAttackSources(t *testing.T) {
	where := map[string]attackLocation{
		"192.0.2.1":  {Country: "Germany", CountryCode: "DE", Latitude: 50.1, Longitude: 8.6},
		"192.0.2.2":  {Country: "Germany", CountryCode: "DE", Latitude: 50.2, Longitude: 8.7},
		"198.51.0.1": {Country: "Japan", CountryCode: "JP", Latitude: 35.6, Longitude: 139.7},
	}
	locations, unlocated := groupAttackSources([]attackSource{
		{"192.0.2.1", "a", 3}, {"192.0.2.1", "b", 2}, {"192.0.2.2", "a", 1}, {"198.51.0.1", "b", 9}, {"10.0.0.1", "a", 4}, {"10.0.0.1", "b", 1},
	}, func(ip string) *attackLocation {
		if l, ok := where[ip]; ok {
			return &l
		}
		return nil
	})
	if len(locations) != 2 || unlocated != 5 {
		t.Fatalf("%d locations, %d unlocated", len(locations), unlocated)
	}
	if jp := locations[0]; jp.CountryCode != "JP" || jp.Count != 9 || jp.UniqueIPs != 1 || len(jp.Agents) != 1 {
		t.Errorf("first location %+v", jp)
	}
	if de := locations[1]; de.Count != 6 || de.UniqueIPs != 2 || de.Agents["a"] != 4 || de.Agents["b"] != 2 {
		t.Errorf("second location %+v", de)
	}
}

func TestHandleAttackMap_RefusesUnknownSelection(t *testing.T) {
	for _, query := range []string{"", "kind=x&range=1d", "kind=bans", "kind=alerts&range=2d"} {
		rec := httptest.NewRecorder()
		(&Gateway{}).handleAttackMap(rec, httptest.NewRequest(http.MethodGet, "/?"+query, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: %d", query, rec.Code)
		}
	}
}
