package main

import (
	"testing"
	"time"
)

// TestShouldRefreshAptCache pins the throttle that gates the auto-collector's
// apt-get update: refresh right after a restart (no prior refresh recorded) and
// once the last refresh is older than the window, but not while it is still fresh
// -- so a healthy cache is not re-fetched every hour.
func TestShouldRefreshAptCache(t *testing.T) {
	now := time.Date(2026, 7, 23, 12, 0, 0, 0, time.UTC)
	const maxAge = 3 * time.Hour

	cases := []struct {
		name        string
		lastRefresh time.Time
		want        bool
	}{
		{"never refreshed (zero) -> refresh", time.Time{}, true},
		{"refreshed just now -> skip", now, false},
		{"refreshed 1h ago -> skip", now.Add(-1 * time.Hour), false},
		{"refreshed exactly at window -> skip", now.Add(-maxAge), false},
		{"refreshed just past window -> refresh", now.Add(-maxAge - time.Second), true},
		{"refreshed 6h ago -> refresh", now.Add(-6 * time.Hour), true},
	}
	for _, c := range cases {
		if got := shouldRefreshAptCache(c.lastRefresh, now, maxAge); got != c.want {
			t.Errorf("%s: shouldRefreshAptCache = %v, want %v", c.name, got, c.want)
		}
	}
}
