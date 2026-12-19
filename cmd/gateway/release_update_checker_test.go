package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/version"
)

func TestCompareVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.9.4.65", "0.9.4.66", -1},
		{"0.9.4.66", "0.9.4.65", 1},
		{"0.9.4.66", "0.9.4.66", 0},
		{"0.9.4", "0.9.4.0", 0},      // missing trailing segment == 0
		{"1.0.0.0", "0.9.9.9", 1},    // major dominates
		{"0.10.0.0", "0.9.0.0", 1},   // numeric, not lexicographic (10 > 9)
		{"0.9.0.0", "0.10.0.0", -1},  // mirror of the above
		{"0.9.4.100", "0.9.4.99", 1}, // build-ish segment numeric
	}
	for _, c := range cases {
		if got := compareVersion(c.a, c.b); got != c.want {
			t.Errorf("compareVersion(%q,%q)=%d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestBuildIsNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"3021", "3025", true},
		{"3025", "3021", false},
		{"3021", "3021", false},
		{"dev", "3025", false}, // non-numeric current never reads as outdated
		{"3021", "dev", false}, // non-numeric latest never reads as newer
		{"", "3025", false},
	}
	for _, c := range cases {
		if got := buildIsNewer(c.a, c.b); got != c.want {
			t.Errorf("buildIsNewer(%q,%q)=%v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// withTempManifest points agentDownloadsDir at a temp dir for the duration of fn,
// optionally writing a release.json with the given content (empty = no file).
func withTempManifest(t *testing.T, content string, fn func()) {
	t.Helper()
	origDir := agentDownloadsDir
	dir := t.TempDir()
	agentDownloadsDir = dir
	// Neutralize the HTTP fallback so a missing local manifest resolves to
	// "not available" instead of reaching the live vendor endpoint. An invalid
	// scheme makes http.Client.Get fail synchronously -- no network, no flake.
	origURL := releaseManifestURL
	releaseManifestURL = "://release-manifest-unreachable-in-tests"
	defer func() {
		agentDownloadsDir = origDir
		releaseManifestURL = origURL
	}()
	if content != "" {
		if err := os.WriteFile(filepath.Join(dir, "release.json"), []byte(content), 0o600); err != nil {
			t.Fatalf("write manifest: %v", err)
		}
	}
	fn()
}

func TestRunReleaseUpdateCheck(t *testing.T) {
	origVer, origBuild := version.Version, version.BuildNumber
	defer func() { version.Version, version.BuildNumber = origVer, origBuild }()
	version.Version = "0.9.4.65"
	version.BuildNumber = "3021"

	// 1) newer version in manifest -> available
	withTempManifest(t, `{"version":"0.9.4.66","build":"3025","released":"2026-06-30",
		"changes":[{"version":"0.9.4.66","date":"2026-06-30","notes":["fix: something"]}]}`, func() {
		runReleaseUpdateCheck()
		st := getReleaseUpdateState()
		if !st.Available {
			t.Fatalf("expected available=true for newer manifest")
		}
		if st.LatestVersion != "0.9.4.66" || len(st.Changes) != 1 {
			t.Fatalf("unexpected state: %+v", st)
		}
	})

	// 2) same version, newer build -> available
	withTempManifest(t, `{"version":"0.9.4.65","build":"3030","changes":[]}`, func() {
		runReleaseUpdateCheck()
		if !getReleaseUpdateState().Available {
			t.Fatalf("expected available=true for newer build")
		}
	})

	// 3) same version+build -> NOT available
	withTempManifest(t, `{"version":"0.9.4.65","build":"3021","changes":[]}`, func() {
		runReleaseUpdateCheck()
		if getReleaseUpdateState().Available {
			t.Fatalf("expected available=false for identical version/build")
		}
	})

	// 4) missing manifest -> not available, but CheckedAt updated
	withTempManifest(t, "", func() {
		runReleaseUpdateCheck()
		st := getReleaseUpdateState()
		if st.Available {
			t.Fatalf("expected available=false when manifest missing")
		}
		if st.CheckedAt.IsZero() {
			t.Fatalf("expected CheckedAt to be set even on missing manifest")
		}
	})
}

// localManifestModTime is zero without a local release.json and changes when
// the file is rewritten -- the trigger for the one-minute re-check.
func TestLocalManifestModTime(t *testing.T) {
	withTempManifest(t, "", func() {
		if !localManifestModTime().IsZero() {
			t.Fatal("expected zero time without a manifest")
		}
		p := filepath.Join(agentDownloadsDir, "release.json")
		if err := os.WriteFile(p, []byte(`{"version":"1.0.0.1"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		first := localManifestModTime()
		if first.IsZero() {
			t.Fatal("expected a mod time")
		}
		later := first.Add(2 * time.Second)
		if err := os.Chtimes(p, later, later); err != nil {
			t.Fatal(err)
		}
		if localManifestModTime().Equal(first) {
			t.Fatal("mod time did not change")
		}
	})
}
