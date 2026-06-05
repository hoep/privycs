package services

import "testing"

// Pins the four ordered checks + exact messages of the OpenVPN client-name
// validator, captured from the original cmd/gateway handler.
func TestValidateOpenVPNClientName(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantMsg string // "" => valid (nil)
	}{
		{"valid simple", "laptop-01", ""},
		{"valid underscores", "office_user_42", ""},
		{"empty -> required", "", "client_name is required"},
		{"space -> invalid chars", "my client", "client_name contains invalid characters (spaces and special characters not allowed)"},
		{"shell meta -> invalid chars", "a;rm", "client_name contains invalid characters (spaces and special characters not allowed)"},
		{"placeholder 'example'", "example", "client_name appears to be a placeholder - please provide a meaningful name"},
		{"placeholder TODO (case-insensitive)", "todo", "client_name appears to be a placeholder - please provide a meaningful name"},
		// A dot passes the char-blacklist + placeholder but fails the alnum charset.
		{"dot -> charset", "host.local", "client_name must contain only letters, numbers, dashes, and underscores"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateOpenVPNClientName(c.in)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateOpenVPNClientName(%q) msg = %q, want %q", c.in, got, c.wantMsg)
			}
		})
	}
}
