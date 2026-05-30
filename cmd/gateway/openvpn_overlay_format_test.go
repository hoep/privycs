package main

// Coverage tests for formatExitResponse (Phase F-223).

import (
	"testing"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// CONTRACT PIN: formatExitResponse projects every persisted field of
// OpenVPNOverlayExit into the JSON envelope. Pinning the key set
// catches accidental omissions when the entity struct grows.
func TestFormatExitResponse_AllKeysPresent(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	encPw := "AESENC:..."
	desc := "test"
	exit := &entities.OpenVPNOverlayExit{
		ID:                    42,
		ProviderID:            1,
		ExitName:              "AT-VIE-001",
		Description:           &desc,
		ServerHostname:        "vpn.example.com",
		Port:                  1194,
		Protocol:              "udp",
		AuthPasswordEncrypted: &encPw,
		HealthStatus:          value_objects.Healthy,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}
	got := g.formatExitResponse(exit)
	for _, want := range []string{
		"id", "provider_id", "exit_name", "description",
		"server_hostname", "server_ip", "port", "protocol",
		"cipher", "auth", "auth_username", "has_auth_password",
		"extra_config", "country_code", "country_name", "city", "region",
		"latitude", "longitude", "network_namespace",
		"veth_host", "veth_namespace", "veth_subnet", "tunnel_ip",
		"is_active", "health_status", "latency_ms", "last_health_check",
		"consecutive_failures", "bytes_received", "bytes_sent",
		"max_connections", "current_connections", "weight",
		"autostart", "config_hash", "created_at", "updated_at",
	} {
		if _, ok := got[want]; !ok {
			t.Errorf("response missing key %q", want)
		}
	}
}

// CONTRACT PIN: has_auth_password is true only when the
// AuthPasswordEncrypted pointer is non-nil AND points to a
// non-empty string. The frontend hides the password input when
// this flag is true so a misreport here would leak credentials
// to the UI.
func TestFormatExitResponse_HasAuthPasswordTrueOnlyForNonEmpty(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	empty := ""
	enc := "AES..."

	cases := []struct {
		name string
		pw   *string
		want bool
	}{
		{"nil pointer", nil, false},
		{"empty string", &empty, false},
		{"encrypted value", &enc, true},
	}
	for _, c := range cases {
		exit := &entities.OpenVPNOverlayExit{AuthPasswordEncrypted: c.pw}
		got := g.formatExitResponse(exit)
		if got["has_auth_password"].(bool) != c.want {
			t.Errorf("%s: has_auth_password got %v want %v",
				c.name, got["has_auth_password"], c.want)
		}
	}
}

// CONTRACT PIN: health_status is rendered via HealthStatus.String().
// The string form is what the dashboard's status pill reads; a
// drift to the int form would render "0" / "1" instead.
func TestFormatExitResponse_HealthStatusAsString(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	exit := &entities.OpenVPNOverlayExit{
		HealthStatus: value_objects.Healthy,
	}
	got := g.formatExitResponse(exit)
	hs, ok := got["health_status"].(string)
	if !ok {
		t.Fatalf("health_status not a string: %T %v",
			got["health_status"], got["health_status"])
	}
	if hs == "" {
		t.Error("health_status string must be non-empty")
	}
}
