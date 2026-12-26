package main

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
)

// SendEmail sends an email using the specified SMTP configuration
func (s *EmailService) SendEmail(email *EmailQueueItem, smtpConfig *SMTPConfiguration) error {
	if smtpConfig.TestMode {
		logger.Info("TEST MODE: Would send email to %s with subject '%s'", email.ToEmail, email.Subject)
		return nil
	}

	// Build message
	message, err := s.buildEmailMessage(email, smtpConfig)
	if err != nil {
		return fmt.Errorf("failed to build email message: %w", err)
	}

	// Send email
	err = s.sendSMTPEmail(smtpConfig, email.ToEmail, message)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	logger.Info("Email sent successfully to %s", email.ToEmail)
	return nil
}

// buildEmailMessage builds the email message
func (s *EmailService) buildEmailMessage(email *EmailQueueItem, smtpConfig *SMTPConfiguration) (string, error) {
	var buffer bytes.Buffer

	// Headers
	buffer.WriteString(fmt.Sprintf("From: %s <%s>\r\n", mailHeader(smtpConfig.FromName), smtpConfig.FromEmail))
	if email.ToName != "" {
		buffer.WriteString(fmt.Sprintf("To: %s <%s>\r\n", mailHeader(email.ToName), email.ToEmail))
	} else {
		buffer.WriteString(fmt.Sprintf("To: %s\r\n", email.ToEmail))
	}
	// Spam filters rate a mail without these two down.
	buffer.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))
	_, domain, _ := strings.Cut(smtpConfig.FromEmail, "@")
	if domain == "" {
		domain = "privycs.invalid"
	}
	buffer.WriteString(fmt.Sprintf("Message-ID: <%s@%s>\r\n", uuid.New().String(), domain))

	// CC and BCC
	if len(email.CCEmails) > 0 {
		buffer.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(email.CCEmails, ", ")))
	}

	if smtpConfig.ReplyToEmail != "" {
		buffer.WriteString(fmt.Sprintf("Reply-To: %s\r\n", smtpConfig.ReplyToEmail))
	}

	buffer.WriteString(fmt.Sprintf("Subject: %s\r\n", mailHeader(email.Subject)))
	buffer.WriteString("MIME-Version: 1.0\r\n")

	// Content
	switch {
	case email.HTMLContent != "" && email.TextContent != "":
		// When the HTML references the inline logo, wrap the alternative body in a
		// multipart/related so the logo travels as a cid: inline image; otherwise
		// emit a plain multipart/alternative.
		if logo, ok := loadInlineLogo(); ok && strings.Contains(email.HTMLContent, "cid:privycs-logo") {
			rel := fmt.Sprintf("rel_%s", uuid.New().String())
			buffer.WriteString(fmt.Sprintf("Content-Type: multipart/related; boundary=\"%s\"\r\n\r\n", rel))
			buffer.WriteString(fmt.Sprintf("--%s\r\n", rel))
			writeAltBody(&buffer, email.TextContent, email.HTMLContent)
			buffer.WriteString(fmt.Sprintf("--%s\r\n", rel))
			buffer.WriteString("Content-Type: image/png; name=\"privycs.png\"\r\n")
			buffer.WriteString("Content-Transfer-Encoding: base64\r\n")
			buffer.WriteString("Content-ID: <privycs-logo>\r\n")
			buffer.WriteString("Content-Disposition: inline; filename=\"privycs.png\"\r\n\r\n")
			buffer.WriteString(logo)
			buffer.WriteString(fmt.Sprintf("--%s--\r\n", rel))
		} else {
			writeAltBody(&buffer, email.TextContent, email.HTMLContent)
		}

	case email.HTMLContent != "":
		// HTML only
		writeMailText(&buffer, "html", email.HTMLContent)

	default:
		// Text only
		writeMailText(&buffer, "plain", email.TextContent)
	}

	return buffer.String(), nil
}

// mailHeader encodes a text for a header of an e-mail, which only holds ASCII.
func mailHeader(text string) string {
	return mime.QEncoding.Encode("utf-8", text)
}

// writeMailText writes a part of an e-mail with its headers. The encoding
// keeps letters beyond ASCII and long lines intact on every mail server.
func writeMailText(buf *bytes.Buffer, kind, text string) {
	fmt.Fprintf(buf, "Content-Type: text/%s; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n", kind)
	// Writing to a bytes.Buffer cannot fail.
	w := quotedprintable.NewWriter(buf)
	_, _ = w.Write([]byte(text))
	_ = w.Close()
}

// writeAltBody writes a complete multipart/alternative MIME entity (its own
// Content-Type header plus the plain-text and HTML parts) into buf, so it can be
// emitted standalone or nested inside a multipart/related.
func writeAltBody(buf *bytes.Buffer, text, html string) {
	b := fmt.Sprintf("alt_%s", uuid.New().String())
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", b))
	buf.WriteString(fmt.Sprintf("--%s\r\n", b))
	writeMailText(buf, "plain", text)
	buf.WriteString("\r\n\r\n")
	buf.WriteString(fmt.Sprintf("--%s\r\n", b))
	writeMailText(buf, "html", html)
	buf.WriteString("\r\n\r\n")
	buf.WriteString(fmt.Sprintf("--%s--\r\n", b))
}

// loadInlineLogo reads the Privycs logo PNG and returns it base64-encoded in
// 76-character MIME lines, or ("", false) when the file is unavailable.
func loadInlineLogo() (string, bool) {
	// #nosec G304 -- fixed asset path, not user input
	data, err := os.ReadFile("frontend/public/privycs.png")
	if err != nil {
		return "", false
	}
	enc := base64.StdEncoding.EncodeToString(data)
	var b strings.Builder
	for i := 0; i < len(enc); i += 76 {
		end := i + 76
		if end > len(enc) {
			end = len(enc)
		}
		b.WriteString(enc[i:end])
		b.WriteString("\r\n")
	}
	return b.String(), true
}

// dialSMTP connects to the mail server and signs in (IPv4 only to avoid
// blocklist issues). The caller closes the client.
func dialSMTP(config *SMTPConfiguration) (*smtp.Client, error) {
	// Build server address (IPv6 compatible)
	serverAddr := net.JoinHostPort(config.SMTPHost, fmt.Sprintf("%d", config.SMTPPort))

	// Create TLS config
	tlsConfig := &tls.Config{
		ServerName:         config.SMTPHost,
		InsecureSkipVerify: !config.VerifySSL, // #nosec G402 - User-configurable for internal SMTP servers
		MinVersion:         tls.VersionTLS12,  // SMTP servers may not support TLS 1.3 yet
		CipherSuites: []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		},
	}

	var client *smtp.Client
	var err error

	switch strings.ToUpper(config.SecurityType) {
	case "SSL":
		// Direct SSL connection with IPv4 only
		dialer := &net.Dialer{
			Timeout: time.Duration(config.ConnectionTimeout) * time.Second,
		}
		conn, err := tls.DialWithDialer(dialer, "tcp4", serverAddr, tlsConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to connect with SSL: %w", err)
		}

		client, err = smtp.NewClient(conn, config.SMTPHost)
		if err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("failed to create SMTP client: %w", err)
		}

	case "STARTTLS":
		// Plain connection then STARTTLS with IPv4 only
		dialer := &net.Dialer{
			Timeout: time.Duration(config.ConnectionTimeout) * time.Second,
		}
		conn, err := dialer.Dial("tcp4", serverAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to SMTP server: %w", err)
		}

		client, err = smtp.NewClient(conn, config.SMTPHost)
		if err != nil {
			if closeErr := conn.Close(); closeErr != nil {
				logger.Warning("Failed to close connection: %v", closeErr)
			}
			return nil, fmt.Errorf("failed to create SMTP client: %w", err)
		}

		if err = client.StartTLS(tlsConfig); err != nil {
			if closeErr := client.Close(); closeErr != nil {
				logger.Warning("Failed to close SMTP client: %v", closeErr)
			}
			return nil, fmt.Errorf("failed to start TLS: %w", err)
		}

	default:
		// Plain connection (no encryption) with IPv4 only
		dialer := &net.Dialer{
			Timeout: time.Duration(config.ConnectionTimeout) * time.Second,
		}
		conn, err := dialer.Dial("tcp4", serverAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to SMTP server: %w", err)
		}

		client, err = smtp.NewClient(conn, config.SMTPHost)
		if err != nil {
			if closeErr := conn.Close(); closeErr != nil {
				logger.Warning("Failed to close connection: %v", closeErr)
			}
			return nil, fmt.Errorf("failed to create SMTP client: %w", err)
		}
	}

	if config.Username != "" && config.Password != "" {
		auth := smtp.PlainAuth("", config.Username, config.Password, config.SMTPHost)
		if err = client.Auth(auth); err != nil {
			_ = client.Close()
			return nil, fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}
	return client, nil
}

// sendSMTPEmail sends an e-mail via SMTP.
func (s *EmailService) sendSMTPEmail(config *SMTPConfiguration, toEmail, message string) error {
	client, err := dialSMTP(config)
	if err != nil {
		return err
	}
	defer func() {
		_ = client.Close()
	}()

	// Set sender
	if err = client.Mail(config.FromEmail); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	// Set recipient
	if err = client.Rcpt(toEmail); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	// Send message
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}

	_, err = writer.Write([]byte(message))
	if err != nil {
		if closeErr := writer.Close(); closeErr != nil {
			logger.Warning("Failed to close writer: %v", closeErr)
		}
		return fmt.Errorf("failed to write message: %w", err)
	}

	err = writer.Close()
	if err != nil {
		return fmt.Errorf("failed to close message writer: %w", err)
	}

	return client.Quit()
}
