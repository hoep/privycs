package services

import "testing"

func TestValidateIPSecEAPUserCreate(t *testing.T) {
	cases := []struct {
		name               string
		username, password string
		wantMsg            string // "" => valid
	}{
		{"valid", "alice", "secret123", ""},
		{"empty username -> required", "", "secret123", "Username is required"},
		{"empty username takes precedence over short password", "", "x", "Username is required"},
		{"5-char password -> too short", "alice", "12345", "Password must be at least 6 characters"},
		{"exactly 6 chars -> valid (boundary)", "alice", "123456", ""},
		{"empty password -> too short", "alice", "", "Password must be at least 6 characters"},
		// len() is BYTE length, not rune count: "café" is 4 runes but 5 bytes
		// (é = 2 bytes), so it is rejected as too short -- pins the byte semantics.
		{"4-rune/5-byte password -> too short", "alice", "café", "Password must be at least 6 characters"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateIPSecEAPUserCreate(c.username, c.password)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateIPSecEAPUserCreate(%q,%q) = %q, want %q", c.username, c.password, got, c.wantMsg)
			}
		})
	}
}
