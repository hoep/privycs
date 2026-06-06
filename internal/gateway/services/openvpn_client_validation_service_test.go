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

// Pins the exit-name validator. It shares the charset/placeholder/alnum checks
// with the client validator but uses the "exit_name" field prefix and does NOT
// check emptiness (the exit handler folds that into a combined required check).
func TestValidateOpenVPNExitName(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantMsg string // "" => valid (nil)
	}{
		{"valid", "AT-VIE-MV-001", ""},
		// No empty-check here: "" falls through to the alnum check (which a `+`
		// pattern rejects). Moot in practice -- the handler's combined required
		// check catches an empty exit_name before this validator is reached.
		{"empty -> alnum (handler guards empty earlier)", "", "exit_name must contain only letters, numbers, dashes, and underscores"},
		{"space -> invalid chars", "exit one", "exit_name contains invalid characters (spaces and special characters not allowed)"},
		{"placeholder", "PLACEHOLDER", "exit_name appears to be a placeholder - please provide a meaningful name"},
		{"dot -> charset", "exit.1", "exit_name must contain only letters, numbers, dashes, and underscores"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateOpenVPNExitName(c.in)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateOpenVPNExitName(%q) msg = %q, want %q", c.in, got, c.wantMsg)
			}
		})
	}
}

// Pins the exit-RENAME validator's DELIBERATELY-LENIENT behaviour: only
// required + namespace-safe charset, NO placeholder and NO alnum checks. The
// "todo"/"host.local" cases prove the divergence from the strict validators
// above -- both are ACCEPTED here.
func TestValidateOpenVPNExitRename(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantMsg string // "" => valid (nil)
	}{
		{"valid simple", "exit-eu-1", ""},
		{"empty -> required", "", "new_exit_name is required"},
		{"space -> invalid chars", "exit one", "new_exit_name contains invalid characters (spaces and special characters not allowed)"},
		{"shell meta -> invalid chars", "a;rm", "new_exit_name contains invalid characters (spaces and special characters not allowed)"},
		{"backtick -> invalid chars", "a`b", "new_exit_name contains invalid characters (spaces and special characters not allowed)"},
		// Divergence proofs: the strict validators reject these, rename accepts.
		{"placeholder 'todo' ACCEPTED (no placeholder check)", "todo", ""},
		{"dotted name ACCEPTED (no alnum check)", "host.local", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateOpenVPNExitRename(c.in)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateOpenVPNExitRename(%q) msg = %q, want %q", c.in, got, c.wantMsg)
			}
		})
	}
}
