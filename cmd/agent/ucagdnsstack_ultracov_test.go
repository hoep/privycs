package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ucagdnsstack_ultracov_test.go — additional PURE-function coverage for
// cmd/agent/dns_stack_deploy.go.
//
// Scope rationale: almost every function in dns_stack_deploy.go shells out via
// the sudo-aware execCommand()/writeFileWithSudo()/mkdirWithSudo() helpers or
// hits systemd, curl, tar and privileged filesystem paths. Those helpers are
// NOT injectable (execCommand is a package-level wrapper around os/exec), so
// isDnsmasqPresent / isCoreDNSPresent / binaryOnPath / isSystemServiceActive /
// ensureDnsmasqInstalled / ensureCoreDNSInstalled / installCoreDNSServiceUnit /
// startCoreDNSService / deployDNSStack all have real system side effects and
// are deliberately SKIPPED here.
//
// The only side-effect-free surface is coreDNSArch() (a pure switch on
// runtime.GOARCH) plus the pinned package constants that form the CoreDNS
// release-download and install contract. Those are covered below.

// ---------------------------------------------------------------------------
// coreDNSArch — pure switch on runtime.GOARCH, no I/O.
// ---------------------------------------------------------------------------

func TestUcAgDnsStackCoreDNSArch(t *testing.T) {
	arch, err := coreDNSArch()

	switch runtime.GOARCH {
	case "amd64", "arm64":
		if err != nil {
			t.Fatalf("coreDNSArch() on supported arch %q returned error: %v", runtime.GOARCH, err)
		}
		if arch != runtime.GOARCH {
			t.Fatalf("coreDNSArch() = %q, want %q (must echo runtime.GOARCH for supported arches)", arch, runtime.GOARCH)
		}
	default:
		// Unsupported architecture: must error and return an empty token so the
		// caller never builds a bogus release URL.
		if err == nil {
			t.Fatalf("coreDNSArch() on unsupported arch %q expected error, got arch=%q", runtime.GOARCH, arch)
		}
		if arch != "" {
			t.Fatalf("coreDNSArch() on unsupported arch %q must return empty token, got %q", runtime.GOARCH, arch)
		}
		if !strings.Contains(err.Error(), runtime.GOARCH) {
			t.Errorf("coreDNSArch() error should name the offending arch %q, got: %v", runtime.GOARCH, err)
		}
	}
}

// coreDNSArch must only ever yield the exact tokens used in the official
// CoreDNS release asset name coredns_X.Y.Z_linux_<arch>.tgz.
func TestUcAgDnsStackCoreDNSArchTokenIsReleaseAssetToken(t *testing.T) {
	arch, err := coreDNSArch()
	if err != nil {
		t.Skipf("architecture %q unsupported for CoreDNS install; nothing to assert", runtime.GOARCH)
	}

	validTokens := map[string]bool{"amd64": true, "arm64": true}
	if !validTokens[arch] {
		t.Fatalf("coreDNSArch() returned %q which is not a valid CoreDNS release token", arch)
	}

	// Reconstruct the asset/URL exactly as downloadAndInstallCoreDNSBinary does
	// and assert the naming contract stays intact (pure string composition).
	tarballName := fmt.Sprintf("coredns_%s_linux_%s.tgz", coreDNSVersion, arch)
	url := fmt.Sprintf("https://github.com/coredns/coredns/releases/download/v%s/%s", coreDNSVersion, tarballName)

	if !strings.HasSuffix(tarballName, "_linux_"+arch+".tgz") {
		t.Errorf("tarball name %q lost its _linux_<arch>.tgz suffix", tarballName)
	}
	if !strings.Contains(tarballName, "coredns_"+coreDNSVersion+"_") {
		t.Errorf("tarball name %q does not embed the pinned version %q", tarballName, coreDNSVersion)
	}
	if !strings.Contains(url, "/releases/download/v"+coreDNSVersion+"/"+tarballName) {
		t.Errorf("release URL %q does not point at the pinned version tag and asset", url)
	}
}

// ---------------------------------------------------------------------------
// Pinned constants — install-contract invariants.
// ---------------------------------------------------------------------------

func TestUcAgDnsStackPinnedVersion(t *testing.T) {
	if coreDNSVersion == "" {
		t.Fatal("coreDNSVersion must be a non-empty pinned version")
	}
	parts := strings.Split(coreDNSVersion, ".")
	if len(parts) != 3 {
		t.Fatalf("coreDNSVersion %q must be a three-part semantic version (major.minor.patch)", coreDNSVersion)
	}
	for _, p := range parts {
		if p == "" {
			t.Fatalf("coreDNSVersion %q has an empty version component", coreDNSVersion)
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				t.Fatalf("coreDNSVersion %q must contain only numeric components, got %q", coreDNSVersion, p)
			}
		}
	}
	// The version must never carry a leading 'v'; the URL builder adds it.
	if strings.HasPrefix(coreDNSVersion, "v") {
		t.Errorf("coreDNSVersion %q must not include a leading 'v' (the URL builder prefixes it)", coreDNSVersion)
	}
}

func TestUcAgDnsStackInstallPathsAreAbsolute(t *testing.T) {
	paths := map[string]string{
		"coreDNSBinaryPath":      coreDNSBinaryPath,
		"coreDNSCorefilePath":    coreDNSCorefilePath,
		"coreDNSServiceUnitPath": coreDNSServiceUnitPath,
	}
	for name, p := range paths {
		if p == "" {
			t.Errorf("%s must not be empty", name)
			continue
		}
		if !filepath.IsAbs(p) {
			t.Errorf("%s = %q must be an absolute path", name, p)
		}
	}
}

func TestUcAgDnsStackPathConventions(t *testing.T) {
	// The systemd unit must live under the standard systemd unit directory and
	// carry a .service suffix so daemon-reload picks it up.
	if !strings.HasPrefix(coreDNSServiceUnitPath, "/etc/systemd/system/") {
		t.Errorf("coreDNSServiceUnitPath %q should live under /etc/systemd/system/", coreDNSServiceUnitPath)
	}
	if !strings.HasSuffix(coreDNSServiceUnitPath, ".service") {
		t.Errorf("coreDNSServiceUnitPath %q must end in .service", coreDNSServiceUnitPath)
	}

	// The Corefile the unit runs against must be named "Corefile".
	if filepath.Base(coreDNSCorefilePath) != "Corefile" {
		t.Errorf("coreDNSCorefilePath basename = %q, want %q", filepath.Base(coreDNSCorefilePath), "Corefile")
	}

	// The installed binary must be named "coredns" so PATH-based detection
	// (binaryOnPath("coredns")) can find it too.
	if filepath.Base(coreDNSBinaryPath) != "coredns" {
		t.Errorf("coreDNSBinaryPath basename = %q, want %q", filepath.Base(coreDNSBinaryPath), "coredns")
	}
}
