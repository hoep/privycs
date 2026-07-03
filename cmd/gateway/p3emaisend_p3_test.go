package main

// Coverage for cmd/gateway/email_sender.go
// Prefix: P3EmaiSend
//
// SendEmail's TestMode branch returns immediately with no I/O. loadInlineLogo
// reads a fixed relative asset path ("frontend/public/privycs.png") that does
// not exist relative to the cmd/gateway package directory (where `go test`
// runs), so it deterministically returns ("", false) here; we still avoid a
// hard assertion in case the asset is ever vendored alongside the test binary.
// sendSMTPEmail is exercised against an address nothing listens on, which
// fails fast with a connection error -- no real network dependency.

import (
	"testing"
	"time"
)

func TestP3EmaiSendSendEmailTestMode(t *testing.T) {
	s := &EmailService{}

	email := &EmailQueueItem{
		ToEmail: "someone@example.com",
		Subject: "hello",
	}
	smtpConfig := &SMTPConfiguration{
		TestMode: true,
	}

	if err := s.SendEmail(email, smtpConfig); err != nil {
		t.Fatalf("expected nil error in TestMode, got %v", err)
	}
}

func TestP3EmaiSendLoadInlineLogo(t *testing.T) {
	logo, ok := loadInlineLogo()
	if !ok {
		if logo != "" {
			t.Fatalf("expected empty logo string when ok is false, got %q", logo)
		}
		return
	}
	if logo == "" {
		t.Fatal("expected non-empty logo string when ok is true")
	}
}

func TestP3EmaiSendSendSMTPEmailConnectionError(t *testing.T) {
	s := &EmailService{}

	config := &SMTPConfiguration{
		SMTPHost:          "127.0.0.1",
		SMTPPort:          1, // nothing listens on port 1
		SecurityType:      "none",
		FromEmail:         "from@example.com",
		ConnectionTimeout: 2,
	}

	err := s.sendSMTPEmail(config, "to@example.com", "Subject: test\r\n\r\nbody")
	if err == nil {
		t.Fatal("expected connection error sending to an unreachable SMTP port")
	}
}

func TestP3EmaiSendSendEmailBuildsAndFailsToSend(t *testing.T) {
	// Exercises SendEmail's non-TestMode path: buildEmailMessage succeeds,
	// then sendSMTPEmail fails fast against an unreachable host, and the
	// error is wrapped as documented.
	s := &EmailService{}

	email := &EmailQueueItem{
		ToEmail:     "someone@example.com",
		Subject:     "hello",
		TextContent: "plain body",
	}
	smtpConfig := &SMTPConfiguration{
		TestMode:          false,
		SMTPHost:          "127.0.0.1",
		SMTPPort:          1,
		SecurityType:      "none",
		FromEmail:         "from@example.com",
		ConnectionTimeout: 2,
	}

	start := time.Now()
	err := s.SendEmail(email, smtpConfig)
	if err == nil {
		t.Fatal("expected an error connecting to an unreachable SMTP host")
	}
	if time.Since(start) > 15*time.Second {
		t.Fatal("SendEmail took unexpectedly long against an unreachable host")
	}
}
