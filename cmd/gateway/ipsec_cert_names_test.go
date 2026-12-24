package main

import (
	"fmt"
	"testing"
)

// A server certificate without names is refused by every client. Reissuing one
// takes the names from the certificate it replaces.
func TestIPSecCertificateNames(t *testing.T) {
	ca, key := connIPSecTestCA(t)
	issue := func(kind string, sans ...string) []string {
		t.Helper()
		cert, _, err := generateIPSecCertKeyPair(ca, key, &CreateIPSecCertificateRequest{
			CommonName: "vpn.example.org", CertificateType: kind, SubjectAltNames: sans, ValidityDays: 30}, 5)
		if err != nil {
			t.Fatal(err)
		}
		return certificateSANs(cert)
	}
	if got := issue("server"); fmt.Sprint(got) != "[vpn.example.org]" {
		t.Errorf("server without names: %v", got)
	}
	if got := issue("client"); len(got) != 0 {
		t.Errorf("client without names: %v", got)
	}
	if got := issue("server", "vpn.example.org", "admin@example.org", "192.0.2.4"); fmt.Sprint(got) != "[vpn.example.org admin@example.org 192.0.2.4]" {
		t.Errorf("names read back: %v", got)
	}
	if certificateSANs("no certificate") != nil {
		t.Error("names out of nothing")
	}
}
