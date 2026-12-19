package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// coreDNSTarballSHA256 holds the published sha256 of the pinned release
// tarballs (coredns_<coreDNSVersion>_linux_<arch>.tgz.sha256). A download whose
// digest differs is refused.
var coreDNSTarballSHA256 = map[string]string{
	"amd64": "9a09356438c6d9591cb80011a2a7a52f87fc3a113f6690e41f243f98b98faac9",
	"arm64": "bf26782d19b5340e3e6cb50f1ed6df72f58e4a30932c79d167f0f0a8b1e92e16",
}

// coreDNSLinkLocalBindVersion is the first CoreDNS release whose bind plugin
// binds an interface's IPv6 link-local addresses (with zone) when the
// interface is named; earlier releases skip them (PR #6547, CoreDNS 1.11.4).
const coreDNSLinkLocalBindVersion = "1.11.4"

// coreDNSUpgradeEnabled gates the binary replacement and service restart. Off
// under go test: a test must never swap the live CoreDNS binary.
var coreDNSUpgradeEnabled = !testing.Testing()

// coreDNSUpgradeRetry is how long a failed upgrade waits before the next try.
const coreDNSUpgradeRetry = 6 * time.Hour

var (
	coreDNSUpgradeMu          sync.Mutex
	coreDNSUpgradeLastAttempt time.Time
)

var coreDNSVersionRe = regexp.MustCompile(`CoreDNS-(\d+\.\d+\.\d+)`)

// installedCoreDNSVersion returns the version the binary at path reports, or
// "" when it cannot be run or read.
func installedCoreDNSVersion(path string) string {
	out, err := execCommand(path, "-version").CombinedOutput()
	if err != nil {
		return ""
	}
	if m := coreDNSVersionRe.FindStringSubmatch(string(out)); m != nil {
		return m[1]
	}
	return ""
}

// coreDNSVersionAtLeast reports whether version v is at least min (both
// "X.Y.Z"). An unreadable version counts as older.
func coreDNSVersionAtLeast(v, min string) bool {
	pv, ok1 := parseCoreDNSVersion(v)
	pm, ok2 := parseCoreDNSVersion(min)
	if !ok1 || !ok2 {
		return false
	}
	for i := 0; i < 3; i++ {
		if pv[i] != pm[i] {
			return pv[i] > pm[i]
		}
	}
	return true
}

func parseCoreDNSVersion(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimSpace(v), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// verifyFileSHA256 checks that the file at path has the expected hex digest.
func verifyFileSHA256(path, want string) error {
	f, err := os.Open(path) // #nosec G304 -- path is inside our own temp dir
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return fmt.Errorf("sha256 mismatch: got %s, want %s", got, want)
	}
	return nil
}

// ensureCoreDNSUpToDate replaces an installed CoreDNS older than
// coreDNSVersion with the pinned release: download, sha256 check, keep the old
// binary as <path>.prev, install, restart the service. If the service does not
// come back active, the previous binary is restored and restarted. Without an
// installed binary it does nothing (installing is ensureCoreDNSInstalled's
// job). A failed attempt is retried after coreDNSUpgradeRetry.
func ensureCoreDNSUpToDate() error {
	if !coreDNSUpgradeEnabled {
		return nil
	}
	coreDNSUpgradeMu.Lock()
	defer coreDNSUpgradeMu.Unlock()

	if _, err := os.Stat(coreDNSBinaryPath); err != nil {
		return nil
	}
	current := installedCoreDNSVersion(coreDNSBinaryPath)
	if coreDNSVersionAtLeast(current, coreDNSVersion) {
		return nil
	}
	if !coreDNSUpgradeLastAttempt.IsZero() && time.Since(coreDNSUpgradeLastAttempt) < coreDNSUpgradeRetry {
		return nil
	}
	coreDNSUpgradeLastAttempt = time.Now()

	arch, err := coreDNSArch()
	if err != nil {
		return err
	}
	logger.Info("CoreDNS %s is older than the pinned %s -- upgrading", current, coreDNSVersion)

	prev := coreDNSBinaryPath + ".prev"
	if out, err := execCommand("install", "-m", "0755", coreDNSBinaryPath, prev).CombinedOutput(); err != nil {
		return fmt.Errorf("keeping the current CoreDNS binary failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	if err := downloadAndInstallCoreDNSBinary(arch); err != nil {
		return err
	}
	if err := restartCoreDNSAndCheck(); err != nil {
		logger.Error("CoreDNS %s did not start (%v) -- restoring %s", coreDNSVersion, err, current)
		_ = execCommand("install", "-m", "0755", prev, coreDNSBinaryPath).Run()
		if rErr := restartCoreDNSAndCheck(); rErr != nil {
			return fmt.Errorf("upgrade failed (%v) and the previous CoreDNS did not come back: %w", err, rErr)
		}
		return fmt.Errorf("upgrade to %s failed, previous version restored: %w", coreDNSVersion, err)
	}
	logger.Info("CoreDNS upgraded %s -> %s", current, installedCoreDNSVersion(coreDNSBinaryPath))
	return nil
}

// restartCoreDNSAndCheck restarts the coredns unit and reports whether it is
// still active a few seconds later (a bad Corefile makes it exit at once).
func restartCoreDNSAndCheck() error {
	if out, err := execCommand("systemctl", "restart", "coredns").CombinedOutput(); err != nil {
		return fmt.Errorf("restart failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	time.Sleep(3 * time.Second)
	if err := execCommand("systemctl", "is-active", "--quiet", "coredns").Run(); err != nil {
		return fmt.Errorf("coredns not active after restart")
	}
	return nil
}

var (
	coreDNSVersionCacheMu  sync.Mutex
	coreDNSVersionCacheKey string
	coreDNSVersionCacheVal string
)

// reportedCoreDNSVersion is the CoreDNS version the agent reports to the
// gateway (registration, heartbeat, DNS stack deploy): the installed binary's
// "-version", or "" when none is installed. The value is cached per binary
// path and modification time, so a heartbeat only runs the binary again after
// an install or upgrade.
func reportedCoreDNSVersion() string {
	for _, p := range []string{coreDNSBinaryPath, "/usr/bin/coredns"} {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		key := p + "|" + info.ModTime().UTC().Format(time.RFC3339Nano)
		coreDNSVersionCacheMu.Lock()
		if key != coreDNSVersionCacheKey {
			coreDNSVersionCacheKey = key
			coreDNSVersionCacheVal = installedCoreDNSVersion(p)
		}
		v := coreDNSVersionCacheVal
		coreDNSVersionCacheMu.Unlock()
		return v
	}
	return ""
}
