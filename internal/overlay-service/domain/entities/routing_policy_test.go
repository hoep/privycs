package entities

import (
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func TestNewRoutingPolicy(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		iface   int
		strat   value_objects.SelectionStrategy
		wantErr string
	}{
		{"happy", 1, value_objects.LowestLatency, ""},
		{"bad iface", 0, value_objects.LowestLatency, "interface_id"},
		{"bad strategy", 1, value_objects.SelectionStrategy("zzz"), "invalid selection strategy"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rp, err := NewRoutingPolicy(tc.iface, tc.strat)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				if !rp.FallbackEnabled || rp.MaxAcceptableLatencyMs != 300 {
					t.Errorf("defaults wrong: %+v", rp)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestRoutingPolicy_Validate(t *testing.T) {
	t.Parallel()
	mk := func(modify func(*RoutingPolicy)) *RoutingPolicy {
		rp := &RoutingPolicy{
			InterfaceID:                 1,
			SelectionStrategy:           value_objects.Manual,
			RotationIntervalMinutes:     60,
			MaxAcceptableLatencyMs:      300,
			LatencyCheckIntervalMinutes: 5,
		}
		if modify != nil {
			modify(rp)
		}
		return rp
	}

	cases := map[string]struct {
		rp      *RoutingPolicy
		wantErr string
	}{
		"happy":              {mk(nil), ""},
		"bad iface":          {mk(func(r *RoutingPolicy) { r.InterfaceID = 0 }), "interface_id"},
		"bad strategy":       {mk(func(r *RoutingPolicy) { r.SelectionStrategy = "zzz" }), "invalid selection strategy"},
		"rotation zero":      {mk(func(r *RoutingPolicy) { r.RotationIntervalMinutes = 0 }), "rotation_interval_minutes"},
		"latency zero":       {mk(func(r *RoutingPolicy) { r.MaxAcceptableLatencyMs = 0 }), "max_acceptable_latency_ms"},
		"latency-check zero": {mk(func(r *RoutingPolicy) { r.LatencyCheckIntervalMinutes = 0 }), "latency_check_interval_minutes"},
		"bad preferred country": {
			mk(func(r *RoutingPolicy) { r.PreferredCountries = []string{"de"} }),
			"invalid preferred_country",
		},
		"bad exclude country": {
			mk(func(r *RoutingPolicy) { r.ExcludeCountries = []string{"123"} }),
			"invalid exclude_country",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.rp.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestRoutingPolicy_ShouldRotate(t *testing.T) {
	t.Parallel()
	now := time.Now()
	old := now.Add(-2 * time.Hour)

	cases := []struct {
		name string
		rp   *RoutingPolicy
		want bool
	}{
		{"disabled", &RoutingPolicy{EnableRotation: false}, false},
		{"never rotated", &RoutingPolicy{EnableRotation: true, RotationIntervalMinutes: 60}, true},
		{"recent rotation",
			&RoutingPolicy{EnableRotation: true, RotationIntervalMinutes: 60, LastRotation: &now},
			false,
		},
		{"old rotation",
			&RoutingPolicy{EnableRotation: true, RotationIntervalMinutes: 60, LastRotation: &old},
			true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.rp.ShouldRotate(); got != tc.want {
				t.Errorf("ShouldRotate() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRoutingPolicy_GetNextRotationTime(t *testing.T) {
	t.Parallel()
	if (&RoutingPolicy{EnableRotation: false}).GetNextRotationTime() != nil {
		t.Error("disabled rotation -> nil")
	}
	if (&RoutingPolicy{EnableRotation: true, LastRotation: nil}).GetNextRotationTime() != nil {
		t.Error("never rotated -> nil")
	}
	last := time.Now().Add(-1 * time.Hour)
	rp := &RoutingPolicy{EnableRotation: true, RotationIntervalMinutes: 60, LastRotation: &last}
	next := rp.GetNextRotationTime()
	if next == nil {
		t.Fatal("expected non-nil next-rotation")
	}
	if delta := next.Sub(last); delta != 60*time.Minute {
		t.Errorf("next - last = %s, want 60m", delta)
	}
}

func TestRoutingPolicy_MarkRotated(t *testing.T) {
	t.Parallel()
	rp := &RoutingPolicy{}
	rp.MarkRotated()
	if rp.LastRotation == nil {
		t.Error("LastRotation should be set")
	}
	if rp.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}
}

func TestRoutingPolicy_SetStrategy(t *testing.T) {
	t.Parallel()
	rp := &RoutingPolicy{}
	if err := rp.SetStrategy(value_objects.Random); err != nil {
		t.Fatal(err)
	}
	if rp.SelectionStrategy != value_objects.Random {
		t.Error("strategy not updated")
	}
	if err := rp.SetStrategy(value_objects.SelectionStrategy("nope")); err == nil {
		t.Error("bad strategy should be rejected")
	}
}

func TestRoutingPolicy_SetPreferredAndExcludeCountries(t *testing.T) {
	t.Parallel()
	rp := &RoutingPolicy{}
	if err := rp.SetPreferredCountries([]string{"AT", "DE"}); err != nil {
		t.Fatal(err)
	}
	if len(rp.PreferredCountries) != 2 {
		t.Error("not stored")
	}
	if err := rp.SetPreferredCountries([]string{"DE", "deu"}); err == nil {
		t.Error("bad country should reject")
	}

	if err := rp.SetExcludeCountries([]string{"US"}); err != nil {
		t.Fatal(err)
	}
	if err := rp.SetExcludeCountries([]string{"xx"}); err == nil {
		t.Error("bad exclude should reject")
	}
}
