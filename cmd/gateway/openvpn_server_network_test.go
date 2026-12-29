package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestOpenVPNServerNetwork(t *testing.T) {
	for _, tc := range []struct{ value, stored, want string }{
		{"10.8.0.0/24", "", "10.8.0.254/24"},
		{"10.8.0.0/16", "", "10.8.255.254/16"},
		{"10.8.0.0/24", "10.8.0.1/24", "10.8.0.1/24"},
		{"10.8.0.0/24", "10.9.0.1/24", "10.8.0.254/24"},
		{"10.8.0.1/24", "", "10.8.0.1/24"},
		{"10.8.0.0/31", "", "10.8.0.0/31"},
		{"fd00::/64", "", "fd00::/64"},
		{"", "", ""},
		{"nonsense", "", "nonsense"},
	} {
		if got := openVPNServerNetwork(tc.value, tc.stored); got != tc.want {
			t.Errorf("%q with %q stored: %q, want %q", tc.value, tc.stored, got, tc.want)
		}
	}
}

func TestOpenVPNUpdateBody_OnlySentFields(t *testing.T) {
	port, autostart := 1195, false
	got := openVPNUpdateBody(UpdateUnifiedInterfaceRequest{
		ListenPort: &port, Autostart: &autostart, ProtocolConfig: map[string]interface{}{"cipher": "AES-128-GCM"},
	})
	want := map[string]interface{}{"listen_port": 1195, "autostart": false, "cipher": "AES-128-GCM"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	name, role, mode := "a", "server", "server"
	got = openVPNUpdateBody(UpdateUnifiedInterfaceRequest{InterfaceName: &name, InterfaceRole: &role, InterfaceMode: &mode})
	if len(got) != 3 || got["interface_role"] != "server" {
		t.Errorf("got %v", got)
	}
}

func TestRespondAgentCommandError_NamesTheReason(t *testing.T) {
	w := httptest.NewRecorder()
	respondAgentCommandError(w, fmt.Errorf("agent error: %w", siteCommandError("no TUN device")))
	if got := decodeSiteOfflineBody(t, w)["message"]; w.Code != http.StatusInternalServerError || got != "The site could not carry out the command: no TUN device" {
		t.Errorf("%d %v", w.Code, got)
	}
	w = httptest.NewRecorder()
	respondAgentCommandError(w, errors.New("write failed"))
	if got := decodeSiteOfflineBody(t, w)["message"]; got != "failed to send command to agent" {
		t.Errorf("not sent: %v", got)
	}
}
