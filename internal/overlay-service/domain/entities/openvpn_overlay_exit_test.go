package entities

import (
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func TestNewOpenVPNOverlayExit(t *testing.T) {
	t.Parallel()
	e, err := NewOpenVPNOverlayExit(1, "AT-VIE-MV-001", "vpn.example.org", 1194, "udp")
	if err != nil {
		t.Fatal(err)
	}
	if e.HealthStatus != value_objects.Unknown || e.Weight != 100 || e.MaxConnections != 1000 {
		t.Errorf("defaults wrong: %+v", e)
	}

	bad := []struct {
		name, exit, host, proto string
		pid, port               int
		expect                  string
	}{
		{"bad pid", "n", "h", "udp", 0, 1194, "provider_id"},
		{"empty name", "", "h", "udp", 1, 1194, "exit_name required"},
		{"bad name", "@@@", "h", "udp", 1, 1194, "exit_name format"},
		{"empty host", "n", "", "udp", 1, 1194, "server_hostname"},
		{"bad port", "n", "h", "udp", 1, 0, "invalid port"},
		{"bad proto", "n", "h", "sctp", 1, 1194, "invalid protocol"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewOpenVPNOverlayExit(tc.pid, tc.exit, tc.host, tc.port, tc.proto)
			if err == nil || !strings.Contains(err.Error(), tc.expect) {
				t.Errorf("err=%v want %q", err, tc.expect)
			}
		})
	}
}

func TestOpenVPNOverlayExit_Validate(t *testing.T) {
	t.Parallel()
	mk := func(modify func(*OpenVPNOverlayExit)) *OpenVPNOverlayExit {
		e := &OpenVPNOverlayExit{
			ProviderID:     1,
			ExitName:       "n",
			ServerHostname: "h",
			Port:           1194,
			Protocol:       "udp",
			HealthStatus:   value_objects.Unknown,
			Weight:         100,
		}
		if modify != nil {
			modify(e)
		}
		return e
	}
	cc := "de"
	subnet := "bad"
	cases := map[string]struct {
		e   *OpenVPNOverlayExit
		msg string
	}{
		"happy":           {mk(nil), ""},
		"bad pid":         {mk(func(e *OpenVPNOverlayExit) { e.ProviderID = 0 }), "provider_id"},
		"empty name":      {mk(func(e *OpenVPNOverlayExit) { e.ExitName = "" }), "exit_name required"},
		"bad name":        {mk(func(e *OpenVPNOverlayExit) { e.ExitName = "@@@" }), "exit_name format"},
		"empty host":      {mk(func(e *OpenVPNOverlayExit) { e.ServerHostname = "" }), "server_hostname"},
		"bad port":        {mk(func(e *OpenVPNOverlayExit) { e.Port = 0 }), "invalid port"},
		"bad proto":       {mk(func(e *OpenVPNOverlayExit) { e.Protocol = "x" }), "invalid protocol"},
		"bad health":      {mk(func(e *OpenVPNOverlayExit) { e.HealthStatus = "x" }), "invalid health status"},
		"weight neg":      {mk(func(e *OpenVPNOverlayExit) { e.Weight = -1 }), "weight"},
		"weight high":     {mk(func(e *OpenVPNOverlayExit) { e.Weight = 1001 }), "weight"},
		"bad country":     {mk(func(e *OpenVPNOverlayExit) { e.CountryCode = &cc }), "country_code"},
		"bad veth subnet": {mk(func(e *OpenVPNOverlayExit) { e.VethSubnet = &subnet }), "veth_subnet"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.e.Validate()
			if tc.msg == "" {
				if err != nil {
					t.Errorf("unexpected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err=%v want %q", err, tc.msg)
			}
		})
	}
}

func TestOpenVPNOverlayExit_GeoAndNamespace(t *testing.T) {
	t.Parallel()
	e := &OpenVPNOverlayExit{}
	if err := e.SetGeoLocation("AT", "Austria", "Vienna", "Wien", 48.2, 16.4); err != nil {
		t.Fatal(err)
	}
	if *e.CountryCode != "AT" || *e.City != "Vienna" {
		t.Error("geo not stored")
	}
	if err := e.SetGeoLocation("de", "", "", "", 0, 0); err == nil {
		t.Error("bad country rejected")
	}

	if err := e.SetNamespace("ns-ovpn-1", "veth-h", "veth-n", "10.201.1.0/30"); err != nil {
		t.Fatal(err)
	}
	if !e.HasNamespace() {
		t.Error("namespace flag wrong")
	}
	if err := e.SetNamespace("", "h", "n", ""); err == nil {
		t.Error("empty ns rejected")
	}
	if err := e.SetNamespace("ns", "", "n", ""); err == nil {
		t.Error("empty veth-host rejected")
	}
	if err := e.SetNamespace("ns", "h", "", ""); err == nil {
		t.Error("empty veth-ns rejected")
	}
	if err := e.SetNamespace("ns", "h", "n", "not a cidr"); err == nil {
		t.Error("bad subnet rejected")
	}

	if name := e.GetNamespaceName(); name != "ns-ovpn-1" {
		t.Errorf("namespace name = %q", name)
	}

	e.ClearNamespace()
	if e.HasNamespace() {
		t.Error("Clear didn't clear")
	}

	e2 := &OpenVPNOverlayExit{ExitName: "myexit"}
	if name := e2.GetNamespaceName(); name != "ns-ovpn-myexit" {
		t.Errorf("default namespace name = %q", name)
	}
}

func TestOpenVPNOverlayExit_IPAndCredsAndConfig(t *testing.T) {
	t.Parallel()
	e := &OpenVPNOverlayExit{}
	if err := e.SetTunnelIP("10.0.0.5"); err != nil {
		t.Fatal(err)
	}
	if *e.TunnelIP != "10.0.0.5" {
		t.Error("tunnel IP not stored")
	}
	if err := e.SetTunnelIP(""); err != nil {
		t.Error("empty should clear")
	}
	if e.TunnelIP != nil {
		t.Error("empty should null")
	}
	if err := e.SetTunnelIP("bad"); err == nil {
		t.Error("bad IP rejected")
	}

	if err := e.SetServerIP("198.51.100.5"); err != nil {
		t.Fatal(err)
	}
	if *e.ServerIP != "198.51.100.5" {
		t.Error("server IP not stored")
	}
	if err := e.SetServerIP("bad"); err == nil {
		t.Error("bad IP rejected")
	}
	if err := e.SetServerIP(""); err != nil {
		t.Error("empty should clear")
	}

	cipher := "AES-128-CBC"
	auth := "SHA512"
	e.SetOverrides(&cipher, &auth)
	if e.Cipher != &cipher || e.Auth != &auth {
		t.Error("overrides not stored")
	}

	e.SetAuthCredentials("alice", "encrypted")
	if !e.HasAuthCredentials() {
		t.Error("creds should be set")
	}
	e.SetAuthCredentials("", "")
	if e.HasAuthCredentials() {
		t.Error("empty creds should clear")
	}

	e.SetExtraConfig("verb 4")
	if *e.ExtraConfig != "verb 4" {
		t.Error("extra config not stored")
	}
	e.SetExtraConfig("")
	if e.ExtraConfig != nil {
		t.Error("empty extra clears")
	}

	e.SetConfigHash("deadbeef")
	if *e.ConfigHash != "deadbeef" {
		t.Error("hash not stored")
	}
	e.SetConfigHash("")
	if e.ConfigHash != nil {
		t.Error("empty hash clears")
	}

	e.SetDescription("my exit")
	if *e.Description != "my exit" {
		t.Error("desc")
	}
	e.SetDescription("")
	if e.Description != nil {
		t.Error("empty desc clears")
	}
}

func TestOpenVPNOverlayExit_Lifecycle(t *testing.T) {
	t.Parallel()
	e := &OpenVPNOverlayExit{}
	e.Activate()
	if !e.IsActive || e.LastConnectedAt == nil {
		t.Error("Activate state")
	}
	e.Deactivate()
	if e.IsActive {
		t.Error("Deactivate")
	}

	e.UpdateHealth(50, value_objects.Healthy)
	if e.HealthStatus != value_objects.Healthy || *e.LatencyMs != 50 {
		t.Error("UpdateHealth wrong")
	}

	e.RecordFailure("connection refused")
	if e.ConsecutiveFailures != 1 || e.HealthStatus != value_objects.Degraded {
		t.Errorf("RecordFailure wrong: %+v", e)
	}
	e.RecordFailure("timeout")
	e.RecordFailure("timeout")
	if e.HealthStatus != value_objects.Unreachable {
		t.Errorf("3 failures should -> Unreachable, got %q", e.HealthStatus)
	}
	// UpdateHealth resets ConsecutiveFailures on Healthy
	e.UpdateHealth(40, value_objects.Healthy)
	if e.ConsecutiveFailures != 0 {
		t.Error("Healthy should reset failures")
	}

	e.UpdateTrafficStats(1024, 512)
	if e.BytesReceived != 1024 {
		t.Error("traffic")
	}

	if err := e.SetWeight(200); err != nil {
		t.Fatal(err)
	}
	if e.Weight != 200 {
		t.Error("weight")
	}
	if err := e.SetWeight(2000); err == nil {
		t.Error("bad weight rejected")
	}

	e.SetAutostart(true)
	if !e.Autostart {
		t.Error("autostart")
	}
}

func TestOpenVPNOverlayExit_Predicates(t *testing.T) {
	t.Parallel()
	e := &OpenVPNOverlayExit{HealthStatus: value_objects.Healthy}
	if !e.IsHealthy() {
		t.Error("Healthy")
	}
	e.HealthStatus = value_objects.Degraded
	if e.IsHealthy() {
		t.Error("Degraded is not Healthy")
	}

	e.IsActive = true
	if !e.IsOperational() {
		t.Error("Active+Degraded should be operational")
	}
	e.HealthStatus = value_objects.Unreachable
	if e.IsOperational() {
		t.Error("Unreachable is not operational")
	}

	e2 := &OpenVPNOverlayExit{}
	if !e2.ShouldCheckHealth(5) {
		t.Error("never-checked should need check")
	}
	now := time.Now()
	e2.LastHealthCheck = &now
	if e2.ShouldCheckHealth(5) {
		t.Error("recent check should not need")
	}
}
