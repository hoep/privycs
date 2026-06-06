package services

import (
	"errors"
	"testing"
	"time"
)

func TestSiteGatewayLatencyService_ResolveHistoryWindow_Ranges(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	svc := NewSiteGatewayLatencyService()

	cases := []struct {
		timeRange  string
		wantStart  time.Time
		wantTable  string
		wantColumn string
	}{
		{"1h", now.Add(-1 * time.Hour), "site_gateway_latency", "timestamp"},
		{"6h", now.Add(-6 * time.Hour), "site_gateway_latency_5min", "time"},
		{"1d", now.Add(-24 * time.Hour), "site_gateway_latency_5min", "time"},
		{"1w", now.Add(-7 * 24 * time.Hour), "site_gateway_latency_hourly", "time"},
		{"1m", now.Add(-30 * 24 * time.Hour), "site_gateway_latency_daily", "time"},
		{"1y", now.Add(-365 * 24 * time.Hour), "site_gateway_latency_daily", "time"},
		{"", now.Add(-24 * time.Hour), "site_gateway_latency_5min", "time"}, // default -> 1d
	}
	for _, c := range cases {
		t.Run("range="+c.timeRange, func(t *testing.T) {
			w, err := svc.ResolveHistoryWindow(c.timeRange, "", "", now)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !w.End.Equal(now) {
				t.Errorf("End = %v, want %v", w.End, now)
			}
			if !w.Start.Equal(c.wantStart) {
				t.Errorf("Start = %v, want %v", w.Start, c.wantStart)
			}
			if w.Table != c.wantTable {
				t.Errorf("Table = %q, want %q", w.Table, c.wantTable)
			}
			if w.TimeColumn != c.wantColumn {
				t.Errorf("TimeColumn = %q, want %q", w.TimeColumn, c.wantColumn)
			}
		})
	}
}

func TestSiteGatewayLatencyService_ResolveHistoryWindow_InvalidRange(t *testing.T) {
	svc := NewSiteGatewayLatencyService()

	_, err := svc.ResolveHistoryWindow("99z", "", "", time.Now())
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %v", err)
	}
	if ve.Msg != "Invalid time_range (use: 1h, 6h, 1d, 1w, 1m, 1y)" {
		t.Errorf("unexpected message: %q", ve.Msg)
	}
}

func TestSiteGatewayLatencyService_ResolveHistoryWindow_FromToOverride(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	svc := NewSiteGatewayLatencyService()

	from := "2026-01-10T00:00:00Z"
	to := "2026-01-12T00:00:00Z"
	w, err := svc.ResolveHistoryWindow("1d", from, to, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFrom, _ := time.Parse(time.RFC3339, from)
	wantTo, _ := time.Parse(time.RFC3339, to)
	if !w.Start.Equal(wantFrom) || !w.End.Equal(wantTo) {
		t.Errorf("override window = [%v, %v], want [%v, %v]", w.Start, w.End, wantFrom, wantTo)
	}
	// Table still comes from the time_range, not the override.
	if w.Table != "site_gateway_latency_5min" {
		t.Errorf("Table = %q, want site_gateway_latency_5min", w.Table)
	}
}

func TestSiteGatewayLatencyService_ResolveHistoryWindow_OverrideNeedsBoth(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	svc := NewSiteGatewayLatencyService()

	// from set, to empty -> override NOT applied, falls back to the time_range window.
	w, err := svc.ResolveHistoryWindow("1h", "2026-01-10T00:00:00Z", "", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !w.Start.Equal(now.Add(-1 * time.Hour)) {
		t.Errorf("Start = %v, want time_range window (override should be ignored)", w.Start)
	}
}

func TestSiteGatewayLatencyService_ResolveHistoryWindow_BadTimestamps(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	svc := NewSiteGatewayLatencyService()

	cases := []struct {
		name, from, to, wantMsg string
	}{
		{"bad from", "nope", "2026-01-12T00:00:00Z", "Invalid 'from' timestamp format (use RFC3339)"},
		{"bad to", "2026-01-10T00:00:00Z", "nope", "Invalid 'to' timestamp format (use RFC3339)"},
		{"to before from", "2026-01-12T00:00:00Z", "2026-01-10T00:00:00Z", "'to' timestamp must be after 'from' timestamp"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := svc.ResolveHistoryWindow("1d", c.from, c.to, now)
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
			if ve.Msg != c.wantMsg {
				t.Errorf("Msg = %q, want %q", ve.Msg, c.wantMsg)
			}
		})
	}
}
