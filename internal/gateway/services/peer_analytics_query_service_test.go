package services

import (
	"testing"
	"time"
)

// Golden values captured from cmd/gateway's selectAdaptiveTable before
// extraction: bucket -> aggregation table, unknown -> minute table.
func TestSelectAdaptiveTable(t *testing.T) {
	cases := []struct{ in, want string }{
		{"1h", "peer_traffic_metrics_1min"},
		{"1d", "peer_traffic_metrics_hourly"},
		{"1w", "peer_traffic_metrics_hourly"},
		{"1m", "peer_traffic_metrics_daily"},
		{"1y", "peer_traffic_metrics_daily"},
		{"", "peer_traffic_metrics_1min"},      // default
		{"bogus", "peer_traffic_metrics_1min"}, // default
	}
	for _, c := range cases {
		if got := SelectAdaptiveTable(c.in); got != c.want {
			t.Errorf("SelectAdaptiveTable(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// CalculateStartTime is relative to time.Now(); assert the offset for each
// bucket is within a tolerance window (clock advances between the call and the
// assertion). Pins the switch dispatch and the unknown -> 1h fallback.
func TestCalculateStartTime(t *testing.T) {
	cases := []struct {
		in   string
		back time.Duration
	}{
		{"1h", time.Hour},
		{"1d", 24 * time.Hour},
		{"1w", 7 * 24 * time.Hour},
		{"1m", 30 * 24 * time.Hour},
		{"1y", 365 * 24 * time.Hour},
		{"", time.Hour},      // default -> 1h
		{"bogus", time.Hour}, // default -> 1h
	}
	const tol = 5 * time.Second
	for _, c := range cases {
		got := time.Since(CalculateStartTime(c.in))
		diff := got - c.back
		if diff < -tol || diff > tol {
			t.Errorf("CalculateStartTime(%q) offset = %v, want ~%v (tol %v)", c.in, got, c.back, tol)
		}
	}
}

// Golden values captured from cmd/gateway's buildPtmFilter before extraction.
// Pins placeholder numbering from baseArgIdx, the empty-field omission, and the
// gap-free sequence when only one field is set.
func TestBuildPtmFilter(t *testing.T) {
	t.Run("both set from idx 2", func(t *testing.T) {
		frag, args := BuildPtmFilter("agent-1", "wg0", 2)
		wantFrag := " AND ptm.agent_id = $2 AND ptm.interface_name = $3"
		if frag != wantFrag {
			t.Errorf("fragment = %q, want %q", frag, wantFrag)
		}
		if len(args) != 2 || args[0] != "agent-1" || args[1] != "wg0" {
			t.Errorf("args = %v, want [agent-1 wg0]", args)
		}
	})
	t.Run("only agent -> single placeholder at baseIdx", func(t *testing.T) {
		frag, args := BuildPtmFilter("agent-1", "", 2)
		if frag != " AND ptm.agent_id = $2" {
			t.Errorf("fragment = %q", frag)
		}
		if len(args) != 1 || args[0] != "agent-1" {
			t.Errorf("args = %v, want [agent-1]", args)
		}
	})
	t.Run("only interface -> placeholder at baseIdx (no gap)", func(t *testing.T) {
		frag, args := BuildPtmFilter("", "wg0", 2)
		if frag != " AND ptm.interface_name = $2" {
			t.Errorf("fragment = %q", frag)
		}
		if len(args) != 1 || args[0] != "wg0" {
			t.Errorf("args = %v, want [wg0]", args)
		}
	})
	t.Run("neither set -> empty fragment, nil args", func(t *testing.T) {
		frag, args := BuildPtmFilter("", "", 2)
		if frag != "" {
			t.Errorf("fragment = %q, want empty", frag)
		}
		if len(args) != 0 {
			t.Errorf("args = %v, want empty", args)
		}
	})
}
