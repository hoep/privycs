package services

import (
	"testing"
	"time"
)

func TestValidateExpiresAtFuture(t *testing.T) {
	// Fixed reference instant -- the test is clock-injected, never wall-clock.
	now := time.Date(2026, 6, 5, 12, 0, 0, 0, time.UTC)

	ptr := func(t time.Time) *time.Time { return &t }

	cases := []struct {
		name      string
		expiresAt *time.Time
		wantMsg   string // "" => valid (nil)
	}{
		{"nil -> valid (no change)", nil, ""},
		{"30 min ahead -> valid", ptr(now.Add(30 * time.Minute)), ""},
		{"exactly 15 min ahead -> valid (boundary, not Before)", ptr(now.Add(15 * time.Minute)), ""},
		{"14m59s ahead -> too soon", ptr(now.Add(15*time.Minute - time.Second)), "expires_at must be at least 15 minutes in the future"},
		{"now -> too soon", ptr(now), "expires_at must be at least 15 minutes in the future"},
		{"in the past -> too soon", ptr(now.Add(-time.Hour)), "expires_at must be at least 15 minutes in the future"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateExpiresAtFuture(c.expiresAt, now)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateExpiresAtFuture(%v, now) = %q, want %q", c.expiresAt, got, c.wantMsg)
			}
		})
	}
}
