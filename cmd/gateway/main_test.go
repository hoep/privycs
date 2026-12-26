package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain keeps the test suite off production paths.
//
// This is not hypothetical tidiness. On 2026-08-04 the pre-push gate ran
// `go test ./cmd/gateway/` on the production gateway host, and
// TestGw2Ssl_GenerateCertificate exercised the real createCloudflareConfig. That
// wrote "gw2-valid-token" over /etc/privycs/cloudflare.ini -- the file certbot
// reads on every certificate renewal -- because the gateway runs as the privycs
// user and that user owns /etc/privycs. Renewal would have failed at the next
// attempt with an authentication error pointing at Cloudflare rather than at a
// test.
//
// It only became reachable when the credentials path was consolidated onto one
// fixed location: before that it derived from privycsBasePath(), which in a test
// binary resolves next to the binary and was harmless by accident. Fixing the
// production defect turned a latent test side effect into a live one.
//
// The same class of bug has been seen here before, with the agent signing tests
// overwriting the real public-key file. Redirecting at the package level rather
// than per test is deliberate: a new test that touches this path is covered
// without its author having to know any of the above.
func TestMain(m *testing.M) {
	// Read at call time by cloudflareCredentialsPath(), so setting it here is
	// enough. PRIVYCS_CONFIG_DIR would NOT work: privycsConfigDir is a
	// package-level var initialised before TestMain runs.
	dir, err := os.MkdirTemp("", "privycs-gateway-test-*")
	if err != nil {
		panic("TestMain: cannot create temp dir: " + err.Error())
	}
	if err := os.Setenv("PRIVYCS_CLOUDFLARE_INI", filepath.Join(dir, "cloudflare.ini")); err != nil {
		panic("TestMain: cannot set PRIVYCS_CLOUDFLARE_INI: " + err.Error())
	}
	// The published agent files of a build host changed test results: the
	// version file there decides which version the sites are updated to.
	agentDownloadsDir = filepath.Join(dir, "downloads")

	code := m.Run()

	_ = os.RemoveAll(dir)
	os.Exit(code)
}
