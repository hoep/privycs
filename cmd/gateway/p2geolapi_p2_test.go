package main

// Additional coverage for cmd/gateway/geolocation_api.go, targeting the pure
// helpers geoReadFile and getGeolocationStatus.
//
// SKIPPED: fetchLatestRelease, handleDeployGeolocation,
// handleCheckGeolocationUpdate, handleDownloadGeolocationUpdate -- all of
// these perform a real network call to api.github.com (fetchLatestRelease
// uses http.Get against a fixed const URL with no injection seam) and the
// deploy/download handlers additionally download and overwrite real files.
// This mirrors the rationale already documented in
// geolocation_api_characterization_test.go for the same file: exercising
// them here would perform non-deterministic, real network I/O in a shared
// test binary, which is unacceptable for a hermetic unit test.

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestP2GeolApiGeoReadFileReadsContent verifies geoReadFile returns the exact
// bytes of an existing file.
func TestP2GeolApiGeoReadFileReadsContent(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "version-file")
	want := "v2026.07.01"
	if err := os.WriteFile(p, []byte(want), 0600); err != nil {
		t.Fatalf("setup WriteFile: %v", err)
	}

	got, err := geoReadFile(p)
	if err != nil {
		t.Fatalf("geoReadFile returned error: %v", err)
	}
	if string(got) != want {
		t.Errorf("geoReadFile content = %q, want %q", string(got), want)
	}
}

// TestP2GeolApiGeoReadFileMissing verifies geoReadFile surfaces an error for
// a nonexistent path rather than panicking.
func TestP2GeolApiGeoReadFileMissing(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "does-not-exist")

	_, err := geoReadFile(p)
	if err == nil {
		t.Fatal("expected error for nonexistent file, got nil")
	}
}

// p2geolapiSwapGeolocationPaths temporarily repoints the package-level
// geolocation path variables at a scratch directory so getGeolocationStatus
// can be exercised deterministically (installed vs not-installed), and
// restores the originals on cleanup.
func p2geolapiSwapGeolocationPaths(t *testing.T, dir string) {
	t.Helper()
	origDB := geolocationDBPath
	origASN := asnDBPath
	origVer := versionFile
	origASNVer := asnVersionFile

	geolocationDBPath = filepath.Join(dir, "GeoLite2-City.mmdb")
	asnDBPath = filepath.Join(dir, "GeoLite2-ASN.mmdb")
	versionFile = filepath.Join(dir, ".version")
	asnVersionFile = filepath.Join(dir, ".version-asn")

	t.Cleanup(func() {
		geolocationDBPath = origDB
		asnDBPath = origASN
		versionFile = origVer
		asnVersionFile = origASNVer
	})
}

// TestP2GeolApiGetGeolocationStatusNotInstalled verifies that when neither
// database file exists, getGeolocationStatus reports both as not installed
// with zero-valued fields.
func TestP2GeolApiGetGeolocationStatusNotInstalled(t *testing.T) {
	dir := t.TempDir()
	p2geolapiSwapGeolocationPaths(t, dir)

	g := &Gateway{}
	status := g.getGeolocationStatus()

	if status.Installed {
		t.Error("expected Installed=false when city db file is absent")
	}
	if status.ASNInstalled {
		t.Error("expected ASNInstalled=false when asn db file is absent")
	}
	if status.FileSize != 0 || status.ASNFileSize != 0 {
		t.Errorf("expected zero file sizes, got city=%d asn=%d", status.FileSize, status.ASNFileSize)
	}
}

// TestP2GeolApiGetGeolocationStatusInstalled verifies that when both database
// files and their version files exist, getGeolocationStatus reports
// Installed=true with the correct version string and a positive file size.
func TestP2GeolApiGetGeolocationStatusInstalled(t *testing.T) {
	dir := t.TempDir()
	p2geolapiSwapGeolocationPaths(t, dir)

	cityContent := []byte("fake-city-mmdb-bytes")
	asnContent := []byte("fake-asn-mmdb-bytes-longer")

	if err := os.WriteFile(geolocationDBPath, cityContent, 0600); err != nil {
		t.Fatalf("write city db: %v", err)
	}
	if err := os.WriteFile(asnDBPath, asnContent, 0600); err != nil {
		t.Fatalf("write asn db: %v", err)
	}
	if err := os.WriteFile(versionFile, []byte("2026-07-01"), 0600); err != nil {
		t.Fatalf("write version file: %v", err)
	}
	if err := os.WriteFile(asnVersionFile, []byte("2026-06-15"), 0600); err != nil {
		t.Fatalf("write asn version file: %v", err)
	}

	g := &Gateway{}
	status := g.getGeolocationStatus()

	if !status.Installed {
		t.Fatal("expected Installed=true when city db file exists")
	}
	if status.Version != "2026-07-01" {
		t.Errorf("Version = %q, want %q", status.Version, "2026-07-01")
	}
	if status.FileSize != int64(len(cityContent)) {
		t.Errorf("FileSize = %d, want %d", status.FileSize, len(cityContent))
	}
	if _, err := time.Parse(time.RFC3339, status.LastUpdate); err != nil {
		t.Errorf("LastUpdate %q is not RFC3339: %v", status.LastUpdate, err)
	}

	if !status.ASNInstalled {
		t.Fatal("expected ASNInstalled=true when asn db file exists")
	}
	if status.ASNVersion != "2026-06-15" {
		t.Errorf("ASNVersion = %q, want %q", status.ASNVersion, "2026-06-15")
	}
	if status.ASNFileSize != int64(len(asnContent)) {
		t.Errorf("ASNFileSize = %d, want %d", status.ASNFileSize, len(asnContent))
	}
}
