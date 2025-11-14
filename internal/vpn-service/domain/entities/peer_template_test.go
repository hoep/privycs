package entities

import (
	"testing"
)

func TestPeerTemplate_Validate(t *testing.T) {
	tests := []struct {
		name    string
		pt      PeerTemplate
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid full tunnel template",
			pt: PeerTemplate{
				TemplateName:        "Full VPN Template",
				InterfaceID:         1,
				TunnelType:          TunnelTypeFull,
				ServerNetworks:      []string{},
				PeerNetworks:        []string{},
				PersistentKeepalive: 25,
				PeerType:            "client",
			},
			wantErr: false,
		},
		{
			name: "valid split tunnel template with networks",
			pt: PeerTemplate{
				TemplateName:        "Split VPN Template",
				InterfaceID:         1,
				TunnelType:          TunnelTypeSplit,
				ServerNetworks:      []string{"10.0.0.0/8", "172.16.0.0/12"},
				PeerNetworks:        []string{"192.168.1.0/24"},
				PersistentKeepalive: 0,
				PeerType:            "server",
			},
			wantErr: false,
		},
		{
			name: "empty template name",
			pt: PeerTemplate{
				TemplateName: "",
				InterfaceID:  1,
				TunnelType:   TunnelTypeFull,
			},
			wantErr: true,
			errMsg:  "template name is required",
		},
		{
			name: "template name too long",
			pt: PeerTemplate{
				TemplateName: string(make([]byte, 101)),
				InterfaceID:  1,
				TunnelType:   TunnelTypeFull,
			},
			wantErr: true,
			errMsg:  "template name cannot exceed 100 characters",
		},
		{
			name: "zero interface ID",
			pt: PeerTemplate{
				TemplateName: "Test Template",
				InterfaceID:  0,
				TunnelType:   TunnelTypeFull,
			},
			wantErr: true,
			errMsg:  "invalid interface ID",
		},
		{
			name: "invalid tunnel type",
			pt: PeerTemplate{
				TemplateName: "Test Template",
				InterfaceID:  1,
				TunnelType:   "invalid",
				PeerType:     "client",
			},
			wantErr: true,
			errMsg:  "invalid tunnel type",
		},
		{
			name: "split tunnel without networks",
			pt: PeerTemplate{
				TemplateName:   "Split Template",
				InterfaceID:    1,
				TunnelType:     TunnelTypeSplit,
				ServerNetworks: []string{},
				PeerNetworks:   []string{},
				PeerType:       "client",
			},
			wantErr: true,
			errMsg:  "split tunnel requires at least one",
		},
		{
			name: "negative keepalive",
			pt: PeerTemplate{
				TemplateName:        "Test Template",
				InterfaceID:         1,
				TunnelType:          TunnelTypeFull,
				PersistentKeepalive: -1,
				PeerType:            "client",
			},
			wantErr: true,
			errMsg:  "keepalive must be between 0 and 300 seconds",
		},
		{
			name: "keepalive too large",
			pt: PeerTemplate{
				TemplateName:        "Test Template",
				InterfaceID:         1,
				TunnelType:          TunnelTypeFull,
				PersistentKeepalive: 301,
				PeerType:            "client",
			},
			wantErr: true,
			errMsg:  "keepalive must be between 0 and 300 seconds",
		},
		{
			name: "invalid server network CIDR",
			pt: PeerTemplate{
				TemplateName:        "Test Template",
				InterfaceID:         1,
				TunnelType:          TunnelTypeSplit,
				ServerNetworks:      []string{"invalid-cidr"},
				PersistentKeepalive: 0,
				PeerType:            "client",
			},
			wantErr: true,
			errMsg:  "invalid server networks",
		},
		{
			name: "invalid peer network CIDR",
			pt: PeerTemplate{
				TemplateName:        "Test Template",
				InterfaceID:         1,
				TunnelType:          TunnelTypeSplit,
				ServerNetworks:      []string{"10.0.0.0/8"},
				PeerNetworks:        []string{"999.999.999.999/32"},
				PersistentKeepalive: 0,
				PeerType:            "client",
			},
			wantErr: true,
			errMsg:  "invalid peer networks",
		},
		{
			name: "invalid peer type",
			pt: PeerTemplate{
				TemplateName: "Test Template",
				InterfaceID:  1,
				TunnelType:   TunnelTypeFull,
				PeerType:     "invalid-type",
			},
			wantErr: true,
			errMsg:  "invalid peer type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.pt.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("PeerTemplate.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil && tt.errMsg != "" {
				// Check if error message contains expected substring
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("PeerTemplate.Validate() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestValidateNetwork(t *testing.T) {
	tests := []struct {
		name    string
		network string
		wantErr bool
	}{
		{
			name:    "valid IPv4 /8",
			network: "10.0.0.0/8",
			wantErr: false,
		},
		{
			name:    "valid IPv4 /16",
			network: "172.16.0.0/16",
			wantErr: false,
		},
		{
			name:    "valid IPv4 /24",
			network: "192.168.1.0/24",
			wantErr: false,
		},
		{
			name:    "valid IPv4 /32",
			network: "10.0.0.1/32",
			wantErr: false,
		},
		{
			name:    "valid IPv6",
			network: "fd00::/64",
			wantErr: false,
		},
		{
			name:    "invalid CIDR format",
			network: "10.0.0.0",
			wantErr: true,
		},
		{
			name:    "invalid IP address",
			network: "999.999.999.999/24",
			wantErr: true,
		},
		{
			name:    "invalid prefix",
			network: "10.0.0.0/33",
			wantErr: true,
		},
		{
			name:    "empty network",
			network: "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNetwork(tt.network)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateNetwork() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPeerTemplate_GetAllowedIPs(t *testing.T) {
	tests := []struct {
		name     string
		pt       PeerTemplate
		expected []string
	}{
		{
			name: "full tunnel",
			pt: PeerTemplate{
				TunnelType:     TunnelTypeFull,
				ServerNetworks: []string{"10.0.0.0/8"},
				PeerNetworks:   []string{"192.168.1.0/24"},
			},
			expected: []string{"0.0.0.0/0", "::/0"},
		},
		{
			name: "split tunnel with both networks",
			pt: PeerTemplate{
				TunnelType:     TunnelTypeSplit,
				ServerNetworks: []string{"10.0.0.0/8", "172.16.0.0/12"},
				PeerNetworks:   []string{"192.168.1.0/24", "192.168.2.0/24"},
			},
			expected: []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.1.0/24", "192.168.2.0/24"},
		},
		{
			name: "split tunnel server networks only",
			pt: PeerTemplate{
				TunnelType:     TunnelTypeSplit,
				ServerNetworks: []string{"10.0.0.0/8"},
				PeerNetworks:   []string{},
			},
			expected: []string{"10.0.0.0/8"},
		},
		{
			name: "split tunnel peer networks only",
			pt: PeerTemplate{
				TunnelType:     TunnelTypeSplit,
				ServerNetworks: []string{},
				PeerNetworks:   []string{"192.168.1.0/24"},
			},
			expected: []string{"192.168.1.0/24"},
		},
		{
			name: "split tunnel no networks",
			pt: PeerTemplate{
				TunnelType:     TunnelTypeSplit,
				ServerNetworks: []string{},
				PeerNetworks:   []string{},
			},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pt.GetAllowedIPs()
			if len(got) != len(tt.expected) {
				t.Errorf("GetAllowedIPs() length = %v, want %v", len(got), len(tt.expected))
				return
			}
			for i, v := range got {
				if v != tt.expected[i] {
					t.Errorf("GetAllowedIPs()[%d] = %v, want %v", i, v, tt.expected[i])
				}
			}
		})
	}
}

func TestPeerTemplate_GetDisplayName(t *testing.T) {
	tests := []struct {
		name     string
		pt       PeerTemplate
		expected string
	}{
		{
			name: "returns template name",
			pt: PeerTemplate{
				TemplateName:  "Test Template",
				InterfaceName: "wg0",
			},
			expected: "Test Template",
		},
		{
			name: "returns template name without interface",
			pt: PeerTemplate{
				TemplateName:  "Another Template",
				InterfaceName: "",
			},
			expected: "Another Template",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pt.GetDisplayName()
			if got != tt.expected {
				t.Errorf("GetDisplayName() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestPeerTemplate_Clone(t *testing.T) {
	original := PeerTemplate{
		ID:                  1,
		TemplateName:        "Original Template",
		InterfaceID:         2,
		InterfaceName:       "wg0",
		TunnelType:          TunnelTypeSplit,
		ServerNetworks:      []string{"10.0.0.0/8"},
		PeerNetworks:        []string{"192.168.1.0/24"},
		PersistentKeepalive: 25,
		PeerType:            "client",
		Description:         "Test description",
		CreatedBy:           "test@example.com",
	}

	clone := original.Clone()

	// Verify all fields are copied (Clone creates exact copy)
	if clone.ID != original.ID {
		t.Errorf("Clone() ID = %v, want %v", clone.ID, original.ID)
	}
	if clone.TemplateName != original.TemplateName {
		t.Errorf("Clone() TemplateName = %v, want %v", clone.TemplateName, original.TemplateName)
	}
	if clone.InterfaceID != original.InterfaceID {
		t.Error("Clone() should copy InterfaceID")
	}
	if clone.TunnelType != original.TunnelType {
		t.Error("Clone() should copy TunnelType")
	}
	if len(clone.ServerNetworks) != len(original.ServerNetworks) {
		t.Error("Clone() should copy ServerNetworks")
	}
	if len(clone.PeerNetworks) != len(original.PeerNetworks) {
		t.Error("Clone() should copy PeerNetworks")
	}

	// Verify deep copy of slices (modifying clone shouldn't affect original)
	clone.ServerNetworks[0] = "modified"
	if original.ServerNetworks[0] == "modified" {
		t.Error("Clone() should create deep copy of ServerNetworks - modifications to clone affected original")
	}

	clone.PeerNetworks[0] = "modified2"
	if original.PeerNetworks[0] == "modified2" {
		t.Error("Clone() should create deep copy of PeerNetworks - modifications to clone affected original")
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
