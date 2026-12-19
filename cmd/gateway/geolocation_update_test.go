package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// realMMDB returns a GeoLite2 database file to use as a fixture, or skips.
func realMMDB(t *testing.T, name string) []byte {
	t.Helper()
	for _, dir := range []string{"../../data/geolocation", "/opt/privycs/data/geolocation"} {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
			return b
		}
	}
	t.Skipf("no %s fixture on this host", name)
	return nil
}

func tarGz(t *testing.T, member string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: member, Mode: 0o644, Size: int64(len(content)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(content)
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

// withGeoDir points the geolocation paths at a temp dir.
func withGeoDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	prev := []string{geolocationDir, geolocationDBPath, asnDBPath, versionFile, asnVersionFile}
	geolocationDir = dir
	geolocationDBPath = filepath.Join(dir, "GeoLite2-City.mmdb")
	asnDBPath = filepath.Join(dir, "GeoLite2-ASN.mmdb")
	versionFile = filepath.Join(dir, ".version")
	asnVersionFile = filepath.Join(dir, ".version-asn")
	t.Cleanup(func() {
		geolocationDir, geolocationDBPath, asnDBPath, versionFile, asnVersionFile = prev[0], prev[1], prev[2], prev[3], prev[4]
	})
	return dir
}

// maxmindServer serves both editions as MaxMind does: tar.gz plus a
// "<sha256>  <archive>" checksum file, behind basic auth.
func maxmindServer(t *testing.T, city, asn []byte, tamper bool) *httptest.Server {
	t.Helper()
	archives := map[string][]byte{
		"GeoLite2-City": tarGz(t, "GeoLite2-City_20261216/GeoLite2-City.mmdb", city),
		"GeoLite2-ASN":  tarGz(t, "GeoLite2-ASN_20261216/GeoLite2-ASN.mmdb", asn),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "123456" || p != "license-key-abcdef" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
		data, ok := archives[parts[0]]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		name := parts[0] + "_20261216.tar.gz"
		if r.URL.Query().Get("suffix") == "tar.gz.sha256" {
			sum := sha256.Sum256(data)
			if tamper {
				sum[0] ^= 0xff
			}
			fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(sum[:]), name)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	prev := maxmindDownloadBase
	maxmindDownloadBase = srv.URL
	t.Cleanup(func() { maxmindDownloadBase = prev })
	return srv
}

var testGeoCreds = geoCredentials{AccountID: "123456", LicenseKey: "license-key-abcdef"}

func TestInstallLatestGeoDatabases_MaxMind(t *testing.T) {
	if testing.Short() {
		t.Skip("packs and unpacks the 65 MB City database; skipped in -short")
	}
	city := realMMDB(t, "GeoLite2-City.mmdb")
	asn := realMMDB(t, "GeoLite2-ASN.mmdb")
	withGeoDir(t)
	maxmindServer(t, city, asn, false)

	version, source, err := installLatestGeoDatabases(context.Background(), testGeoCreds)
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if source != geoSourceMaxMind || version != "2026.12.16" {
		t.Fatalf("version %q source %q", version, source)
	}
	if installedGeoVersion() != "2026.12.16" {
		t.Fatal("version file not written")
	}
	if got, _, _ := latestGeoVersion(context.Background(), testGeoCreds); got != "2026.12.16" {
		t.Fatalf("latest version %q", got)
	}
}

// A tampered download is refused and the installed database stays.
func TestInstallLatestGeoDatabases_ChecksumMismatchKeepsInstalled(t *testing.T) {
	dir := withGeoDir(t)
	if err := os.WriteFile(filepath.Join(dir, "GeoLite2-City.mmdb"), []byte("installed"), 0o644); err != nil {
		t.Fatal(err)
	}
	maxmindServer(t, []byte("city"), []byte("asn"), true)
	if _, _, err := installLatestGeoDatabases(context.Background(), testGeoCreds); err == nil || !strings.Contains(err.Error(), "SHA256") {
		t.Fatalf("got %v, want a checksum error", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "GeoLite2-City.mmdb")); string(b) != "installed" {
		t.Fatal("installed database replaced despite the checksum mismatch")
	}
}

// A download that is not a valid database never replaces the installed one.
func TestInstallLatestGeoDatabases_InvalidDatabaseKeepsInstalled(t *testing.T) {
	dir := withGeoDir(t)
	_ = os.WriteFile(filepath.Join(dir, "GeoLite2-City.mmdb"), []byte("installed"), 0o644)
	maxmindServer(t, []byte("not a database"), []byte("not a database"), false)
	if _, _, err := installLatestGeoDatabases(context.Background(), testGeoCreds); err == nil {
		t.Fatal("invalid database accepted")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "GeoLite2-City.mmdb")); string(b) != "installed" {
		t.Fatal("installed database replaced by an invalid download")
	}
}

func TestGeoDownload_WrongCredentialsAndSizeLimit(t *testing.T) {
	maxmindServer(t, []byte("c"), []byte("a"), false)
	bad := geoCredentials{AccountID: "1", LicenseKey: "wrong"}
	if _, _, err := maxmindChecksum(context.Background(), "GeoLite2-City", bad); err == nil || !strings.Contains(err.Error(), "rejected") {
		t.Fatalf("got %v, want rejected credentials", err)
	}
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.CopyN(w, zeroReader{}, maxGeoDownloadBytes+10)
	}))
	defer big.Close()
	if err := geoDownload(context.Background(), big.URL, nil, io.Discard); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("got %v, want size limit", err)
	}
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

// Without MaxMind credentials the mirror stays the source.
func TestInstallLatestGeoDatabases_MirrorFallback(t *testing.T) {
	city := realMMDB(t, "GeoLite2-City.mmdb")
	asn := realMMDB(t, "GeoLite2-ASN.mmdb")
	withGeoDir(t)
	var base string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/release":
			fmt.Fprintf(w, `{"tag_name":"2026.12.18","assets":[{"name":"GeoLite2-City.mmdb","browser_download_url":"%s/city"},{"name":"GeoLite2-ASN.mmdb","browser_download_url":"%s/asn"}]}`, base, base)
		case "/city":
			_, _ = w.Write(city)
		case "/asn":
			_, _ = w.Write(asn)
		}
	}))
	defer srv.Close()
	base = srv.URL
	prev := geoMirrorReleaseURL
	geoMirrorReleaseURL = srv.URL + "/release"
	defer func() { geoMirrorReleaseURL = prev }()

	version, source, err := installLatestGeoDatabases(context.Background(), geoCredentials{})
	if err != nil || source != geoSourceMirror || version != "2026.12.18" {
		t.Fatalf("got %q %q %v", version, source, err)
	}
}

func TestGeoUpdateDue(t *testing.T) {
	now := time.Now()
	if !geoUpdateDue(time.Time{}, false, now) {
		t.Error("missing database must be due")
	}
	if geoUpdateDue(now.Add(-6*24*time.Hour), true, now) {
		t.Error("six days old is not due")
	}
	if !geoUpdateDue(now.Add(-8*24*time.Hour), true, now) {
		t.Error("eight days old is due")
	}
	if geoAutoUpdateEnabled {
		t.Error("automatic update must be off under go test")
	}
}

func TestMaxmindVersion(t *testing.T) {
	if v := maxmindVersion("GeoLite2-City_20261216.tar.gz"); v != "2026.12.16" {
		t.Fatalf("got %q", v)
	}
	if v := maxmindVersion("odd.tar.gz"); v != "" {
		t.Fatalf("got %q", v)
	}
}
