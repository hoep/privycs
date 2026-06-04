package services

import (
	"strings"
	"testing"
)

// Characterization for the extracted Windows EAP profile generator. Asserts the
// template renders without error and that the flat inputs + proposal-derived
// transform values are substituted into the output (the integration with
// ParseProposalForWindows + WrapBase64 that the generator depends on).
func TestGenerateWindowsEAPProfile(t *testing.T) {
	out, err := GenerateWindowsEAPProfile(
		"MyVPN", "vpn.example.com", "Q0FDRVJUQkFTRTY0REFUQQ==",
		"aes256gcm16-sha384-ecp384", // IKE -> GCMAES256 / SHA384 / ECP384
		"aes256cbc-sha256-modp2048", // ESP -> SHA256128 / AES256 / PFS2048
		[]string{"10.0.0.1", "10.0.0.2"}, []string{"corp.local"})
	if err != nil {
		t.Fatalf("GenerateWindowsEAPProfile: %v", err)
	}
	s := string(out)
	for _, want := range []string{
		"MyVPN", "vpn.example.com",
		"SHA256128", // ESP AuthTransform (non-GCM cbc + sha256)
		"AES256",    // ESP CipherTransform
		"PFS2048",   // ESP PfsGroup (modp2048)
		"GCMAES256", // IKE EncryptionMethod
		"SHA384",    // IKE IntegrityCheck
		"ECP384",    // IKE DHGroup
		"10.0.0.1", "10.0.0.2", "corp.local",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("expected output to contain %q", want)
		}
	}
}

// Empty proposals fall back to the documented defaults.
func TestGenerateWindowsEAPProfile_DefaultProposals(t *testing.T) {
	out, err := GenerateWindowsEAPProfile("V", "h", "Q0E=", "", "", nil, nil)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(string(out), "ECP384") {
		t.Errorf("default proposals should yield ECP384")
	}
}
