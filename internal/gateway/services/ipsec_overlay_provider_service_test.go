package services

import "testing"

func TestValidateIPSecOverlayProviderCreate(t *testing.T) {
	cases := []struct {
		name                                     string
		agentID, provName, providerType, authMet string
		wantMsg                                  string // "" => valid
	}{
		{"valid", "agent-1", "Mullvad SE", "mullvad", "psk", ""},
		{"missing agent_id", "", "Mullvad SE", "mullvad", "psk", "agent_id and name are required"},
		{"missing name", "agent-1", "", "mullvad", "psk", "agent_id and name are required"},
		{"both missing", "", "", "mullvad", "psk", "agent_id and name are required"},
		{"missing provider_type", "agent-1", "Mullvad SE", "", "psk", "provider_type is required (mullvad, nordvpn, custom)"},
		{"missing auth_method", "agent-1", "Mullvad SE", "mullvad", "", "auth_method is required (psk, certificate, eap)"},
		// Ordering: agent/name checked before provider_type before auth_method.
		{"all missing -> agent/name message first", "", "", "", "", "agent_id and name are required"},
		{"provider_type missing wins over auth_method", "agent-1", "n", "", "", "provider_type is required (mullvad, nordvpn, custom)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateIPSecOverlayProviderCreate(c.agentID, c.provName, c.providerType, c.authMet)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateIPSecOverlayProviderCreate(%q,%q,%q,%q) = %q, want %q",
					c.agentID, c.provName, c.providerType, c.authMet, got, c.wantMsg)
			}
		})
	}
}
