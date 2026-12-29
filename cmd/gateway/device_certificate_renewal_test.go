package main

import (
	"encoding/pem"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCertDaysWithinCA(t *testing.T) {
	ca, _ := testOpenVPNCA(t)
	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw}))
	now := ca.NotAfter.Add(-10*24*time.Hour - time.Minute)
	if got := certDaysWithinCA(now, now.AddDate(5, 0, 0), caPEM); got != 10 {
		t.Errorf("beyond the CA: %d days, want 10", got)
	}
	if got := certDaysWithinCA(now, now.Add(3*24*time.Hour), caPEM); got != 3 {
		t.Errorf("within the CA: %d days, want 3", got)
	}
	if got := certDaysWithinCA(now, now.AddDate(0, 0, 100), "not a certificate"); got != 100 {
		t.Errorf("unreadable CA: %d days, want 100", got)
	}
}

// A certificate that would not last longer is not issued: it would be due again
// at the next run.
func TestCertificateGainsTime(t *testing.T) {
	soon := time.Now().Add(10 * 24 * time.Hour)
	for days, want := range map[int]bool{10: false, 20: false, 30: false, 40: true, 1826: true} {
		if got := certificateGainsTime(soon, days); got != want {
			t.Errorf("%d days: %v, want %v", days, got, want)
		}
	}
}

func TestDeviceCertSettingsRange(t *testing.T) {
	for years, want := range map[int]bool{-1: false, 0: false, 1: true, 5: true, 10: true, 11: false} {
		if got := (deviceCertSettings{ValidityYears: years}).valid(); got != want {
			t.Errorf("%d years: %v", years, got)
		}
	}
}

func TestDeviceCertEvents(t *testing.T) {
	end := time.Date(2027, 1, 3, 9, 0, 0, 0, time.UTC)
	cert := deviceCert{protocol: "OpenVPN", name: "laptop", interfaceName: "ovn1", expiresAt: end}

	before := certificateRenewedEvent(cert, end.Add(-time.Hour))
	if before.Type != EventCertificateExpiringSoon || !strings.Contains(before.Message, "keeps working") || !strings.Contains(before.Message, "2027-01-03") {
		t.Errorf("before the expiry: %+v", before)
	}
	after := certificateRenewedEvent(cert, end.Add(time.Hour))
	if after.Type != EventCertificateExpired || strings.Contains(after.Message, "keeps working") {
		t.Errorf("after the expiry: %+v", after)
	}
	cert.server = true
	if server := certificateRenewedEvent(cert, end.Add(-time.Hour)); server.Severity != SeveritySuccess || !strings.Contains(server.Message, "need no change") {
		t.Errorf("server: %+v", server)
	}
	failed := certificateNotRenewedEvent(cert, errors.New("the site is offline"))
	if failed.Severity != SeverityCritical || !strings.HasSuffix(failed.Message, "the site is offline") {
		t.Errorf("not renewed: %+v", failed)
	}
}
