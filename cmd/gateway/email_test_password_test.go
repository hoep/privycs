package main

import "testing"

// The stored password may only go to the stored server and account; a test
// against another host must not receive it.
func TestTestTargetsStoredSMTP(t *testing.T) {
	stored := &SMTPConfiguration{SMTPHost: "smtp.example.test", SMTPPort: 587, Username: "ops@example.test"}
	same := &FrontendEmailTestRequest{Host: "SMTP.example.test", Port: 587, Username: "ops@example.test"}
	if !testTargetsStoredSMTP(stored, same) {
		t.Error("stored server not recognised")
	}
	for _, other := range []*FrontendEmailTestRequest{
		{Host: "evil.example.test", Port: 587, Username: "ops@example.test"},
		{Host: "smtp.example.test", Port: 25, Username: "ops@example.test"},
		{Host: "smtp.example.test", Port: 587, Username: "other@example.test"},
	} {
		if testTargetsStoredSMTP(stored, other) {
			t.Errorf("%+v: stored password would leave for another target", other)
		}
	}
	if testTargetsStoredSMTP(nil, same) {
		t.Error("nil stored config accepted")
	}
}
