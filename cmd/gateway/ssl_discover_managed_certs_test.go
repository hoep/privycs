package main

// Tests for discoverCertificateDomains -- which certificates the dashboard is
// told about.
//
// The list used to be "every directory under live/ with a cert.pem". That is
// not the same as "certificates this system renews". A retired lineage keeps
// its files by design: retire_orphan_ike_lineages moves only the renewal config
// to renewal-disabled/, so restoring it is a single mv if something turns out to
// need it. Those leftovers stop renewing, expire on schedule, and were then
// reported as expired certificates.
//
// On 2026-09-10 the dashboard showed three of them at -3d --
// "ipsMobile1.vpn1.example.com-ike-rsa" beside a healthy
// "ipsmobile1.vpn1.example.com-ike-rsa" with 56 days left, differing only
// in case -- and the operator reasonably concluded that renewal was broken. It
// was not: certbot renewed every lineage it still manages, on time.

import (
	"os/exec"
	"strings"
	"testing"
)

// sslDiscoverFakeCertbot answers "sudo ls" with the given lineage names and
// "sudo test -f" according to which files are declared present.
func sslDiscoverFakeCertbot(t *testing.T, lineages []string, present map[string]bool) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	execCommand = func(name string, arg ...string) *exec.Cmd {
		if name != "sudo" || len(arg) == 0 {
			return exec.Command("false")
		}
		switch arg[0] {
		case "ls":
			return exec.Command("printf", "%s", strings.Join(lineages, "\n"))
		case "test":
			// arg = ["test", "-f", path]
			if len(arg) == 3 && present[arg[2]] {
				return exec.Command("true")
			}
			return exec.Command("false")
		}
		return exec.Command("false")
	}
}

// The production situation, reproduced: five healthy lineages next to three
// retired ones whose certificates are still on disk.
func TestDiscoverCertificateDomains_SkipsRetiredLineages(t *testing.T) {
	const live = "/etc/letsencrypt/live"
	const renewal = "/etc/letsencrypt/renewal"

	managed := []string{
		"ipsmobile1.vpn1.example.com-ike-rsa",
		"ipsshield1.vpn1.example.com-ike-rsa",
		"privycs.com",
	}
	retired := []string{
		"ipsMobile1.vpn1.example.com-ike-rsa", // same host, old casing
		"ipsShield1.vpn1.example.com-ike-rsa",
		"vpn2.example.com-ike-rsa",
	}

	present := map[string]bool{}
	for _, n := range append(append([]string{}, managed...), retired...) {
		present[live+"/"+n+"/cert.pem"] = true // every lineage still has its files
	}
	for _, n := range managed {
		present[renewal+"/"+n+".conf"] = true // only the managed ones renew
	}

	sslDiscoverFakeCertbot(t, append(append([]string{}, managed...), retired...), present)

	got := (&SSLAPIHandler{}).discoverCertificateDomains()

	for _, want := range managed {
		if !sslDiscoverListHas(got, want) {
			t.Errorf("managed certificate %q is missing -- the dashboard would stop showing a live certificate", want)
		}
	}
	for _, unwanted := range retired {
		if sslDiscoverListHas(got, unwanted) {
			t.Errorf("retired lineage %q is reported -- it never renews and will show as expired, which is what made a working renewal look broken", unwanted)
		}
	}
	if len(got) != len(managed) {
		t.Errorf("got %d entries %v, want exactly the %d managed ones", len(got), got, len(managed))
	}
}

// A certificate whose files are gone must not be reported either, even if a
// renewal config lingers.
func TestDiscoverCertificateDomains_SkipsMissingCertFile(t *testing.T) {
	const renewal = "/etc/letsencrypt/renewal"
	present := map[string]bool{
		renewal + "/privycs.com.conf": true, // config there, cert.pem absent
	}
	sslDiscoverFakeCertbot(t, []string{"privycs.com"}, present)

	if got := (&SSLAPIHandler{}).discoverCertificateDomains(); len(got) != 0 {
		t.Errorf("got %v, want nothing -- there is no certificate to report", got)
	}
}

// Both conditions are required, and the renewal config is the one that was
// missing. This fails if someone reverts to "cert.pem is enough".
func TestDiscoverCertificateDomains_RequiresBothFiles(t *testing.T) {
	const live = "/etc/letsencrypt/live"
	const renewal = "/etc/letsencrypt/renewal"

	// cert present, renewal absent -> retired -> excluded
	sslDiscoverFakeCertbot(t, []string{"a.example.com"},
		map[string]bool{live + "/a.example.com/cert.pem": true})
	if got := (&SSLAPIHandler{}).discoverCertificateDomains(); len(got) != 0 {
		t.Errorf("got %v -- a lineage without a renewal config is not managed", got)
	}

	// both present -> reported
	sslDiscoverFakeCertbot(t, []string{"a.example.com"}, map[string]bool{
		live + "/a.example.com/cert.pem": true,
		renewal + "/a.example.com.conf":  true,
	})
	if got := (&SSLAPIHandler{}).discoverCertificateDomains(); len(got) != 1 {
		t.Errorf("got %v, want the managed certificate reported", got)
	}
}

// README and dotfiles stay excluded.
func TestDiscoverCertificateDomains_IgnoresNonLineageEntries(t *testing.T) {
	const live = "/etc/letsencrypt/live"
	const renewal = "/etc/letsencrypt/renewal"
	present := map[string]bool{
		live + "/README/cert.pem":        true,
		live + "/.keep/cert.pem":         true,
		live + "/a.example.com/cert.pem": true,
		renewal + "/README.conf":         true,
		renewal + "/.keep.conf":          true,
		renewal + "/a.example.com.conf":  true,
	}
	sslDiscoverFakeCertbot(t, []string{"README", ".keep", "a.example.com"}, present)

	got := (&SSLAPIHandler{}).discoverCertificateDomains()
	if len(got) != 1 || got[0] != "a.example.com" {
		t.Errorf("got %v, want only [a.example.com]", got)
	}
}

// sslDiscoverListHas reports whether the slice contains an exact entry. The
// package-level containsString is a substring test on two strings, which is a
// different question.
func sslDiscoverListHas(hay []string, needle string) bool {
	for _, s := range hay {
		if s == needle {
			return true
		}
	}
	return false
}
