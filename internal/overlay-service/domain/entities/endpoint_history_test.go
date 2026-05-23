package entities

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewEndpointHistory(t *testing.T) {
	t.Parallel()
	pid := uuid.New()
	tests := []struct {
		name    string
		iface   int
		pid     *uuid.UUID
		ev      EventType
		tr      TriggerType
		wantErr string
	}{
		{"happy activated", 1, &pid, EventActivated, TriggerManual, ""},
		{"happy nil providerID", 1, nil, EventDeactivated, TriggerAutomatic, ""},
		{"bad iface", 0, &pid, EventActivated, TriggerManual, "interface_id"},
		{"bad event", 1, &pid, EventType("zzz"), TriggerManual, "invalid event_type"},
		{"bad trigger", 1, &pid, EventActivated, TriggerType("nope"), "invalid trigger_type"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, err := NewEndpointHistory(tc.iface, tc.pid, tc.ev, tc.tr)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				if h.ID == uuid.Nil {
					t.Error("missing UUID")
				}
				if h.Metadata == nil {
					t.Error("Metadata should be initialised")
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestEndpointHistory_Validate(t *testing.T) {
	t.Parallel()
	h := &EndpointHistory{InterfaceID: 1, EventType: EventActivated, TriggerType: TriggerManual}
	if err := h.Validate(); err != nil {
		t.Errorf("happy path: %v", err)
	}
	h.InterfaceID = 0
	if h.Validate() == nil {
		t.Error("bad iface should fail")
	}
	h = &EndpointHistory{InterfaceID: 1, EventType: EventType("zzz"), TriggerType: TriggerManual}
	if h.Validate() == nil {
		t.Error("bad event should fail")
	}
	h = &EndpointHistory{InterfaceID: 1, EventType: EventActivated, TriggerType: TriggerType("zzz")}
	if h.Validate() == nil {
		t.Error("bad trigger should fail")
	}
}

func TestEndpointHistory_SetProviderSnapshotAndInfo(t *testing.T) {
	t.Parallel()
	h := &EndpointHistory{}
	h.SetProviderSnapshot("Mullvad", "AT", "vpn.mullvad.net:1301", 45)
	if h.ProviderName == nil || *h.ProviderName != "Mullvad" ||
		h.CountryCode == nil || *h.CountryCode != "AT" ||
		h.Endpoint == nil || *h.Endpoint != "vpn.mullvad.net:1301" ||
		h.LatencyMs == nil || *h.LatencyMs != 45 {
		t.Errorf("snapshot fields wrong: %+v", h)
	}

	cc := "DE"
	lat := 12
	h2 := &EndpointHistory{}
	h2.SetProviderInfo("NordVPN", &cc, "ep:1194", &lat)
	if *h2.ProviderName != "NordVPN" || *h2.CountryCode != "DE" || *h2.Endpoint != "ep:1194" || *h2.LatencyMs != 12 {
		t.Error("SetProviderInfo fields wrong")
	}

	// nil-tolerant overload
	h3 := &EndpointHistory{}
	h3.SetProviderInfo("X", nil, "ep:1", nil)
	if h3.CountryCode != nil {
		t.Error("nil country pointer should remain nil")
	}
}

func TestEndpointHistory_TimestampsAndDuration(t *testing.T) {
	t.Parallel()
	h := &EndpointHistory{}
	if h.GetActiveDuration() != nil {
		t.Error("no timestamps -> nil duration")
	}
	h.MarkActivated()
	if h.ActivatedAt == nil {
		t.Error("MarkActivated should set timestamp")
	}
	// Only one timestamp set -> still nil duration.
	if h.GetActiveDuration() != nil {
		t.Error("only activated -> nil duration")
	}
	// Force deactivation in the future to get positive duration.
	future := time.Now().Add(5 * time.Minute)
	h.DeactivatedAt = &future
	d := h.GetActiveDuration()
	if d == nil || *d <= 0 {
		t.Errorf("duration should be > 0, got %v", d)
	}

	// MarkDeactivated also works
	h2 := &EndpointHistory{}
	h2.MarkDeactivated()
	if h2.DeactivatedAt == nil {
		t.Error("MarkDeactivated should set timestamp")
	}
}

func TestEndpointHistory_AddMetadata(t *testing.T) {
	t.Parallel()
	h := &EndpointHistory{}
	h.AddMetadata("reason", "scheduled")
	if h.Metadata["reason"] != "scheduled" {
		t.Errorf("metadata not stored: %+v", h.Metadata)
	}
	// AddMetadata initialises the map if nil.
	h2 := &EndpointHistory{Metadata: nil}
	h2.AddMetadata("k", 1)
	if h2.Metadata["k"] != 1 {
		t.Errorf("metadata init failed")
	}
}
