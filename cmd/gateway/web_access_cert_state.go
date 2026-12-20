package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Web Access domains get a Let's Encrypt wildcard lineage. The lineage files
// and its renewal configuration are root-only; the gateway reads and writes
// them with sudo through execCommand, like the rest of the certificate code.

// webAccessRootIOAllowed lets a test that stubs execCommand reach the root
// file helpers; without it they refuse under go test.
var webAccessRootIOAllowed = false

func webAccessRootIO() error {
	if testing.Testing() && !webAccessRootIOAllowed {
		return fmt.Errorf("root file access refused under go test")
	}
	return nil
}

// validateWebAccessBaseDomain checks a base domain before it is used in
// certbot arguments, nginx file names and nginx configuration, all as root.
func validateWebAccessBaseDomain(d string) error {
	if d == "" {
		return fmt.Errorf("base_domain is required")
	}
	if d != strings.ToLower(strings.TrimSpace(d)) || !isValidFQDN(d) {
		return fmt.Errorf("base_domain must be a lowercase DNS name such as example.com")
	}
	return nil
}

// rootReadFile reads a root-only file (stdout only: a sudo warning on
// stderr must not end up in the content).
func rootReadFile(path string) ([]byte, error) {
	if err := webAccessRootIO(); err != nil {
		return nil, err
	}
	// #nosec G204 -- path is <certbot dir>/<validated lineage>/<fixed name>
	out, err := execCommand("sudo", "cat", path).Output()
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return out, nil
}

func rootWriteFile(path string, data []byte) error {
	if err := webAccessRootIO(); err != nil {
		return err
	}
	// #nosec G204 -- path is <certbot dir>/renewal/<validated lineage>.conf
	cmd := execCommand("sudo", "tee", path)
	cmd.Stdin = strings.NewReader(string(data))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("write %s: %v: %s", path, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// certNotAfter returns the expiry of the first certificate in a PEM file.
func certNotAfter(pemData []byte) (time.Time, error) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return time.Time{}, fmt.Errorf("no PEM certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return time.Time{}, err
	}
	return cert.NotAfter, nil
}

var lineageNamePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`)

// lineageOf returns the certbot lineage of a certificate path, which must be
// <live dir>/<lineage>/<file>.
func lineageOf(certPath string) (string, error) {
	liveDir := filepath.Clean(getDefaultSSLConfig().Certbot.LiveDir)
	dir := filepath.Dir(filepath.Clean(certPath))
	name := filepath.Base(dir)
	if filepath.Dir(dir) != liveDir || !lineageNamePattern.MatchString(name) {
		return "", fmt.Errorf("certificate %s is not in a lineage under %s", certPath, liveDir)
	}
	return name, nil
}

func renewalConfPath(lineage string) string {
	return filepath.Join(getDefaultSSLConfig().Certbot.ConfigDir, "renewal", lineage+".conf")
}

// lineageAutoRenew reports whether certbot renews the lineage: it does unless
// [renewalparams] sets autorenew to false.
func lineageAutoRenew(lineage string) (bool, error) {
	data, err := rootReadFile(renewalConfPath(lineage))
	if err != nil {
		return false, err
	}
	return renewalAutoRenew(string(data)), nil
}

func renewalAutoRenew(conf string) bool {
	inParams := false
	for _, line := range strings.Split(conf, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") {
			inParams = t == "[renewalparams]"
			continue
		}
		if k, v, ok := strings.Cut(t, "="); ok && inParams && strings.TrimSpace(k) == "autorenew" {
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "false", "no", "off", "0":
				return false
			}
		}
	}
	return true
}

// withRenewalAutoRenew returns conf with autorenew set in [renewalparams];
// an "on" state removes the key (certbot's default is to renew).
func withRenewalAutoRenew(conf string, enabled bool) (string, error) {
	lines := strings.Split(conf, "\n")
	out := make([]string, 0, len(lines)+1)
	inParams, found := false, false
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") {
			inParams = t == "[renewalparams]"
			if inParams {
				found = true
				out = append(out, line)
				if !enabled {
					out = append(out, "autorenew = False")
				}
				continue
			}
		}
		if k, _, ok := strings.Cut(t, "="); ok && inParams && strings.TrimSpace(k) == "autorenew" {
			continue // replaced above
		}
		out = append(out, line)
	}
	if !found {
		return "", fmt.Errorf("renewal configuration has no [renewalparams] section")
	}
	return strings.Join(out, "\n"), nil
}

// setLineageAutoRenew switches certbot's renewal of a lineage on or off and
// checks the result by reading it back.
func setLineageAutoRenew(lineage string, enabled bool) error {
	path := renewalConfPath(lineage)
	data, err := rootReadFile(path)
	if err != nil {
		return err
	}
	updated, err := withRenewalAutoRenew(string(data), enabled)
	if err != nil {
		return err
	}
	if updated != string(data) {
		if err := rootWriteFile(path, []byte(updated)); err != nil {
			return err
		}
	}
	got, err := lineageAutoRenew(lineage)
	if err != nil {
		return err
	}
	if got != enabled {
		return fmt.Errorf("renewal configuration of %s did not take the change", lineage)
	}
	return nil
}
