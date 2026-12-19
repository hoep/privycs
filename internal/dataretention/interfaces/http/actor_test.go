package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

func TestActorOr(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	if got := actorOr(r, "body"); got != "body" {
		t.Fatalf("no actor: got %q, want fallback", got)
	}
	if got := actorOr(WithActor(r, ""), "body"); got != "body" {
		t.Fatalf("empty actor: got %q, want fallback", got)
	}
	if got := actorOr(WithActor(r, "ops@example.test"), "body"); got != "ops@example.test" {
		t.Fatalf("actor: got %q", got)
	}
}

// TestGetAvailablePresets_MatchApplyPreset: every value the preset list shows
// must be the value applying that preset writes.
func TestGetAvailablePresets_MatchApplyPreset(t *testing.T) {
	list := getAvailablePresets()
	if len(list) != 4 {
		t.Fatalf("got %d presets, want 4", len(list))
	}
	for _, p := range list {
		preset := p["preset"].(entities.Preset)
		var rc entities.RetentionConfig
		if err := rc.ApplyPreset(preset); err != nil {
			t.Fatalf("%s: %v", preset, err)
		}
		checks := map[string]int{
			"raw_hours":           rc.RawRetentionHours,
			"one_min_days":        rc.OneMinRetentionDays,
			"five_min_days":       rc.FiveMinRetentionDays,
			"hourly_days":         rc.HourlyRetentionDays,
			"daily_days":          rc.DailyRetentionDays,
			"non_aggregated_days": rc.NonAggregatedRetentionDays,
			"agent_logs_days":     entities.PresetAgentLogsDays(preset),
		}
		for key, want := range checks {
			if got, _ := p[key].(int); got != want {
				t.Errorf("%s %s = %v, want %d", preset, key, p[key], want)
			}
		}
		if rc.HourlyRetentionDays == 0 || rc.DailyRetentionDays == 0 {
			t.Errorf("%s keeps hourly or daily forever; presets define a period", preset)
		}
	}
}
