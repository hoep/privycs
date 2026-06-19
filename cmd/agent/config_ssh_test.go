package main

import (
	"strings"
	"testing"
)

// TestSSHSetSSHPortValidation exercises the exec/IO-free input-validation
// branch of (*WebSocketAgent).setSSHPort. The function rejects port numbers
// outside the valid TCP range (1..65535) and returns a descriptive error
// BEFORE attempting any privileged detection/exec. Valid ports fall through
// to detectSSHPort()/setSSHPort{Systemd,Legacy} which shell out to
// systemctl/ss/sshd and are therefore deliberately NOT exercised here.
//
// This is a security-relevant guard: a caller-supplied port is the only
// untrusted input, and an out-of-range value must never reach the config
// writers. We assert the boundaries (0, negative, 65536, larger) precisely.
func TestSSHSetSSHPortValidation(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name      string
		port      int
		errSubstr string
	}{
		{
			name:      "zero is rejected",
			port:      0,
			errSubstr: "invalid port number",
		},
		{
			name:      "negative is rejected",
			port:      -1,
			errSubstr: "invalid port number",
		},
		{
			name:      "far negative is rejected",
			port:      -65535,
			errSubstr: "invalid port number",
		},
		{
			name:      "above max is rejected",
			port:      65536,
			errSubstr: "invalid port number",
		},
		{
			name:      "way above max is rejected",
			port:      100000,
			errSubstr: "invalid port number",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := w.setSSHPort(tt.port)
			if err == nil {
				t.Fatalf("setSSHPort(%d) = nil error, want error containing %q", tt.port, tt.errSubstr)
			}
			if !strings.Contains(err.Error(), tt.errSubstr) {
				t.Fatalf("setSSHPort(%d) error = %q, want substring %q", tt.port, err.Error(), tt.errSubstr)
			}
			// The rejected port must be echoed back in the error so an
			// operator can see what was attempted.
			if !strings.Contains(err.Error(), itoaTest(tt.port)) {
				t.Errorf("setSSHPort(%d) error = %q, expected it to include the attempted port number", tt.port, err.Error())
			}
		})
	}
}

// itoaTest is a tiny local int->string helper so the test stays in the
// standard-library-only import set already used by sibling tests.
func itoaTest(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
