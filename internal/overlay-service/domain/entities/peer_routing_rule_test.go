package entities

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func mustUUID(t *testing.T) uuid.UUID {
	t.Helper()
	u, err := uuid.NewRandom()
	if err != nil {
		t.Fatalf("uuid.NewRandom: %v", err)
	}
	return u
}

// ===== NewPeerRoutingRuleByCountry =====

func TestNewPeerRoutingRuleByCountry_Valid(t *testing.T) {
	t.Parallel()
	r, err := NewPeerRoutingRuleByCountry(1, "DE", mustUUID(t))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if r.PeerCountryCode == nil || *r.PeerCountryCode != "DE" {
		t.Errorf("country mismatch: %+v", r.PeerCountryCode)
	}
	if !r.IsGeoBasedRule() {
		t.Error("should be geo-based")
	}
	if !r.Enabled {
		t.Error("should default to enabled")
	}
	if r.Priority != 0 {
		t.Error("priority should default to 0")
	}
}

func TestNewPeerRoutingRuleByCountry_InvalidInputs(t *testing.T) {
	t.Parallel()
	u := mustUUID(t)
	tests := []struct {
		name    string
		sid     int
		country string
		rid     uuid.UUID
		msg     string
	}{
		{"sid zero", 0, "DE", u, "server_interface_id"},
		{"sid negative", -1, "DE", u, "server_interface_id"},
		{"country empty", 1, "", u, "country_code required"},
		{"country lowercase", 1, "de", u, "invalid country_code"},
		{"country three letters", 1, "DEU", u, "invalid country_code"},
		{"country with digits", 1, "D1", u, "invalid country_code"},
		{"uuid nil", 1, "DE", uuid.Nil, "routing_interface_id required"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewPeerRoutingRuleByCountry(tc.sid, tc.country, tc.rid)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("error %q should contain %q", err, tc.msg)
			}
		})
	}
}

// ===== NewPeerRoutingRuleByPeer =====

func TestNewPeerRoutingRuleByPeer_Valid(t *testing.T) {
	t.Parallel()
	r, err := NewPeerRoutingRuleByPeer(1, 42, mustUUID(t))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if r.PeerID == nil || *r.PeerID != 42 {
		t.Errorf("peer id mismatch: %+v", r.PeerID)
	}
	if !r.IsPeerSpecificRule() {
		t.Error("should be peer-specific")
	}
	if r.IsGeoBasedRule() {
		t.Error("should not be geo-based")
	}
}

func TestNewPeerRoutingRuleByPeer_InvalidInputs(t *testing.T) {
	t.Parallel()
	u := mustUUID(t)
	tests := []struct {
		name string
		sid  int
		pid  int
		rid  uuid.UUID
		msg  string
	}{
		{"sid invalid", 0, 5, u, "server_interface_id"},
		{"pid zero", 1, 0, u, "peer_id"},
		{"pid negative", 1, -1, u, "peer_id"},
		{"uuid nil", 1, 5, uuid.Nil, "routing_interface_id required"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewPeerRoutingRuleByPeer(tc.sid, tc.pid, tc.rid)
			if err == nil || !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err = %v, want substring %q", err, tc.msg)
			}
		})
	}
}

// ===== Validate =====

func TestPeerRoutingRule_Validate_HappyPaths(t *testing.T) {
	t.Parallel()
	u := mustUUID(t)
	country := "AT"
	pid := 5

	cases := map[string]*PeerRoutingRule{
		"country rule": {
			ServerInterfaceID:  1,
			PeerCountryCode:    &country,
			RoutingInterfaceID: u,
		},
		"peer rule": {
			ServerInterfaceID:  1,
			PeerID:             &pid,
			RoutingInterfaceID: u,
		},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			if err := r.Validate(); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestPeerRoutingRule_Validate_Failures(t *testing.T) {
	t.Parallel()
	u := mustUUID(t)
	empty := ""
	pid := 5
	badCountry := "de"

	cases := map[string]struct {
		r   *PeerRoutingRule
		msg string
	}{
		"bad sid": {
			r:   &PeerRoutingRule{ServerInterfaceID: 0, RoutingInterfaceID: u, PeerID: &pid},
			msg: "server_interface_id",
		},
		"nil uuid": {
			r:   &PeerRoutingRule{ServerInterfaceID: 1, RoutingInterfaceID: uuid.Nil, PeerID: &pid},
			msg: "routing_interface_id required",
		},
		"neither selector": {
			r:   &PeerRoutingRule{ServerInterfaceID: 1, RoutingInterfaceID: u},
			msg: "either peer_country_code or peer_id required",
		},
		"empty country only": {
			r:   &PeerRoutingRule{ServerInterfaceID: 1, RoutingInterfaceID: u, PeerCountryCode: &empty},
			msg: "either peer_country_code or peer_id required",
		},
		"both selectors": {
			r: &PeerRoutingRule{
				ServerInterfaceID: 1, RoutingInterfaceID: u,
				PeerCountryCode: &badCountry, PeerID: &pid,
			},
			msg: "cannot set both",
		},
		"bad country format": {
			r: &PeerRoutingRule{
				ServerInterfaceID: 1, RoutingInterfaceID: u,
				PeerCountryCode: &badCountry,
			},
			msg: "invalid country_code",
		},
		"negative priority": {
			r: &PeerRoutingRule{
				ServerInterfaceID: 1, RoutingInterfaceID: u,
				PeerID: &pid, Priority: -1,
			},
			msg: "priority cannot be negative",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.r.Validate()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err %q should contain %q", err, tc.msg)
			}
		})
	}
}

// ===== Enable / Disable / SetPriority =====

func TestPeerRoutingRule_EnableDisable(t *testing.T) {
	t.Parallel()
	r := &PeerRoutingRule{Enabled: false}
	r.Enable()
	if !r.Enabled {
		t.Error("Enable should set Enabled=true")
	}
	if r.UpdatedAt.IsZero() {
		t.Error("Enable should bump UpdatedAt")
	}
	r.Disable()
	if r.Enabled {
		t.Error("Disable should set Enabled=false")
	}
}

func TestPeerRoutingRule_SetPriority(t *testing.T) {
	t.Parallel()
	r := &PeerRoutingRule{}
	if err := r.SetPriority(10); err != nil {
		t.Fatal(err)
	}
	if r.Priority != 10 {
		t.Errorf("priority = %d, want 10", r.Priority)
	}
	if err := r.SetPriority(-1); err == nil {
		t.Error("negative priority should be rejected")
	}
}

// ===== GetSelectorDescription =====

func TestPeerRoutingRule_GetSelectorDescription(t *testing.T) {
	t.Parallel()
	country := "DE"
	pid := 7
	geo := &PeerRoutingRule{PeerCountryCode: &country}
	peer := &PeerRoutingRule{PeerID: &pid}
	none := &PeerRoutingRule{}

	if d := geo.GetSelectorDescription(); !strings.Contains(d, "Country") || !strings.Contains(d, "DE") {
		t.Errorf("geo description = %q", d)
	}
	if d := peer.GetSelectorDescription(); !strings.Contains(d, "Peer ID") || !strings.Contains(d, "7") {
		t.Errorf("peer description = %q", d)
	}
	if d := none.GetSelectorDescription(); d != "Unknown" {
		t.Errorf("empty rule should describe as Unknown, got %q", d)
	}
}
