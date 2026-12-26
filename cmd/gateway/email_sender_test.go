package main

// Tests for email_sender.go -- MIME message construction and the
// test-mode short-circuit of SendEmail.
//
// The actual SMTP transport (sendSMTPEmail) opens a real socket and is
// out of scope here; we cover SendEmail's TestMode path plus the pure
// message-builder branches (text-only, HTML-only, multipart/alternative)
// and the helper functions writeAltBody / loadInlineLogo.

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// CONTRACT PIN: TestMode short-circuits BEFORE any network I/O and returns
// nil. A regression that dialled SMTP in test mode would hang CI.
func TestSendEmail_TestModeShortCircuits(t *testing.T) {
	s := &EmailService{}
	cfg := &SMTPConfiguration{TestMode: true, FromEmail: "from@example.com", FromName: "From"}
	item := &EmailQueueItem{ToEmail: "to@example.com", Subject: "hi", TextContent: "body"}
	assert.NoError(t, s.SendEmail(item, cfg))
}

func TestBuildEmailMessage_TextOnly(t *testing.T) {
	s := &EmailService{}
	cfg := &SMTPConfiguration{FromEmail: "from@example.com", FromName: "Sender"}
	item := &EmailQueueItem{ToEmail: "to@example.com", Subject: "Subj", TextContent: "plain body"}

	msg, err := s.buildEmailMessage(item, cfg)
	require.NoError(t, err)
	assert.Contains(t, msg, "From: Sender <from@example.com>")
	assert.Contains(t, msg, "To: to@example.com")
	assert.Contains(t, msg, "Subject: Subj")
	assert.Contains(t, msg, "Content-Type: text/plain; charset=utf-8")
	assert.Contains(t, msg, "plain body")
	// No multipart for text-only.
	assert.NotContains(t, msg, "multipart/alternative")
}

func TestBuildEmailMessage_HTMLOnly(t *testing.T) {
	s := &EmailService{}
	cfg := &SMTPConfiguration{FromEmail: "from@example.com", FromName: "Sender"}
	item := &EmailQueueItem{ToEmail: "to@example.com", Subject: "Subj", HTMLContent: "<b>hi</b>"}

	msg, err := s.buildEmailMessage(item, cfg)
	require.NoError(t, err)
	assert.Contains(t, msg, "Content-Type: text/html; charset=utf-8")
	assert.Contains(t, msg, "<b>hi</b>")
	assert.NotContains(t, msg, "multipart/alternative")
}

// CONTRACT PIN: when both text and HTML are present (and no inline-logo
// cid reference) the body is wrapped in a single multipart/alternative.
func TestBuildEmailMessage_MultipartAlternative(t *testing.T) {
	s := &EmailService{}
	cfg := &SMTPConfiguration{FromEmail: "from@example.com", FromName: "Sender"}
	item := &EmailQueueItem{
		ToEmail:     "to@example.com",
		Subject:     "Subj",
		TextContent: "plain part",
		HTMLContent: "<p>html part</p>",
	}

	msg, err := s.buildEmailMessage(item, cfg)
	require.NoError(t, err)
	assert.Contains(t, msg, "multipart/alternative")
	assert.Contains(t, msg, "plain part")
	assert.Contains(t, msg, "<p>html part</p>")
	// Without a cid:privycs-logo reference there must be no related wrapper.
	assert.NotContains(t, msg, "multipart/related")
}

// Optional headers: CC list, ToName and Reply-To all appear when set.
func TestBuildEmailMessage_OptionalHeaders(t *testing.T) {
	s := &EmailService{}
	cfg := &SMTPConfiguration{
		FromEmail:    "from@example.com",
		FromName:     "Sender",
		ReplyToEmail: "reply@example.com",
	}
	item := &EmailQueueItem{
		ToEmail:     "to@example.com",
		ToName:      "Recipient",
		CCEmails:    []string{"cc1@example.com", "cc2@example.com"},
		Subject:     "Subj",
		TextContent: "body",
	}

	msg, err := s.buildEmailMessage(item, cfg)
	require.NoError(t, err)
	assert.Contains(t, msg, "To: Recipient <to@example.com>\r\n")
	assert.Contains(t, msg, "Cc: cc1@example.com, cc2@example.com")
	assert.Contains(t, msg, "Reply-To: reply@example.com")
}

// writeAltBody emits a self-contained multipart/alternative entity with
// both parts and a closing boundary.
func TestWriteAltBody_StructureAndClosingBoundary(t *testing.T) {
	var buf bytes.Buffer
	writeAltBody(&buf, "text body", "<i>html body</i>")
	out := buf.String()

	assert.Contains(t, out, "Content-Type: multipart/alternative; boundary=")
	assert.Contains(t, out, "text body")
	assert.Contains(t, out, "<i>html body</i>")
	// Closing boundary marker "--<boundary>--".
	assert.True(t, strings.Contains(out, "--\r\n") && strings.HasSuffix(strings.TrimSpace(out), "--"),
		"must end with a closing MIME boundary")
}

// loadInlineLogo returns ("", false) when the fixed asset path is not
// reachable from the test working directory (cmd/gateway), which is the
// normal case in unit tests.
func TestLoadInlineLogo_MissingAssetReturnsFalse(t *testing.T) {
	_, ok := loadInlineLogo()
	assert.False(t, ok, "logo asset is not present relative to cmd/gateway during tests")
}

// A mail in another language than English arrives as it was written.
func TestBuildEmailMessage_BeyondASCII(t *testing.T) {
	subject := "[KRITISCH] Gerät gesperrt: " + strings.Repeat("Müller ", 12)
	text, html := "Größe = 5 €\nZeile 2", "<p>"+strings.Repeat("Prüfung für é ", 200)+"</p>"
	msg, err := (&EmailService{}).buildEmailMessage(
		&EmailQueueItem{ToEmail: "to@example.com", Subject: subject, TextContent: text, HTMLContent: html},
		&SMTPConfiguration{FromEmail: "from@example.com", FromName: "Büro"})
	require.NoError(t, err)
	for _, line := range strings.Split(msg, "\r\n") {
		assert.LessOrEqual(t, len(line), 998)
	}
	assert.Equal(t, -1, strings.IndexFunc(msg, func(r rune) bool { return r > 126 }))

	parsed, err := mail.ReadMessage(strings.NewReader(msg))
	require.NoError(t, err)
	got, err := new(mime.WordDecoder).DecodeHeader(parsed.Header.Get("Subject"))
	require.NoError(t, err)
	assert.Equal(t, strings.TrimSpace(subject), strings.TrimSpace(got))
	from, err := parsed.Header.AddressList("From")
	require.NoError(t, err)
	assert.Equal(t, "Büro", from[0].Name)

	_, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	require.NoError(t, err)
	parts := multipart.NewReader(parsed.Body, params["boundary"])
	for _, want := range []string{text, html} {
		part, err := parts.NextPart()
		require.NoError(t, err)
		body, err := io.ReadAll(part)
		require.NoError(t, err)
		assert.Equal(t, want, strings.ReplaceAll(strings.TrimSpace(string(body)), "\r\n", "\n"))
	}
}
