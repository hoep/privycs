package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/oschwald/geoip2-golang"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// GeoLite2 sources. With a MaxMind account ID and license key the
// databases come from MaxMind with a published SHA256; without one they come
// from the community mirror, as before. Variables so tests can point them at
// a local server.
var (
	maxmindDownloadBase = "https://download.maxmind.com/geoip/databases"
	geoMirrorReleaseURL = githubAPIURL
	geoHTTPClient       = &http.Client{Timeout: 5 * time.Minute}
)

// maxGeoDownloadBytes bounds one download; GeoLite2-City is about 70 MB.
const maxGeoDownloadBytes = 256 << 20

const (
	geoSourceMaxMind = "maxmind"
	geoSourceMirror  = "mirror"
)

// geoCredentials are the MaxMind credentials; LicenseKey is decrypted.
type geoCredentials struct {
	AccountID  string
	LicenseKey string
}

func (c geoCredentials) usable() bool { return c.AccountID != "" && c.LicenseKey != "" }

// loadGeoCredentials reads the stored MaxMind credentials. Before the
// migration adds the columns the query fails; that counts as "none".
func loadGeoCredentials(ctx context.Context, db *sql.DB) geoCredentials {
	if db == nil {
		return geoCredentials{}
	}
	var account string
	var key EncryptedString
	if err := repository.NewServerSettingsSQL(db).GetGeoMaxMindCredentialsRow(ctx).Scan(&account, &key); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			logger.Debug("geolocation: MaxMind credentials unavailable: %v", err)
		}
		return geoCredentials{}
	}
	return geoCredentials{AccountID: account, LicenseKey: key.String()}
}

// geoDownload fetches url (with optional basic auth) into w, at most
// maxGeoDownloadBytes.
func geoDownload(ctx context.Context, url string, creds *geoCredentials, w io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if creds != nil {
		req.SetBasicAuth(creds.AccountID, creds.LicenseKey)
	}
	resp, err := geoHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("MaxMind rejected the account ID or license key")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %d", resp.StatusCode)
	}
	n, err := io.Copy(w, io.LimitReader(resp.Body, maxGeoDownloadBytes+1))
	if err != nil {
		return fmt.Errorf("download interrupted: %w", err)
	}
	if n > maxGeoDownloadBytes {
		return fmt.Errorf("download exceeds %d MB", maxGeoDownloadBytes>>20)
	}
	return nil
}

var maxmindArchiveDate = regexp.MustCompile(`_(\d{4})(\d{2})(\d{2})\.tar\.gz`)

// maxmindChecksum returns the published SHA256 and the archive name of an
// edition, e.g. "<hex>  GeoLite2-City_20261216.tar.gz".
func maxmindChecksum(ctx context.Context, edition string, creds geoCredentials) (sum, archive string, err error) {
	var buf strings.Builder
	url := fmt.Sprintf("%s/%s/download?suffix=tar.gz.sha256", maxmindDownloadBase, edition)
	if err := geoDownload(ctx, url, &creds, &buf); err != nil {
		return "", "", err
	}
	fields := strings.Fields(buf.String())
	if len(fields) < 2 || len(fields[0]) != 64 {
		return "", "", fmt.Errorf("unexpected checksum file for %s", edition)
	}
	return strings.ToLower(fields[0]), fields[1], nil
}

// maxmindVersion turns an archive name into the version format the mirror
// uses (2026.12.16), so version comparisons stay valid across sources.
func maxmindVersion(archive string) string {
	m := maxmindArchiveDate.FindStringSubmatch(archive)
	if m == nil {
		return ""
	}
	return m[1] + "." + m[2] + "." + m[3]
}

// fetchMaxMindEdition downloads an edition, verifies its SHA256 and writes
// the contained .mmdb to dest.
func fetchMaxMindEdition(ctx context.Context, edition string, creds geoCredentials, dest string) (string, error) {
	sum, archive, err := maxmindChecksum(ctx, edition, creds)
	if err != nil {
		return "", err
	}
	tmpArchive, err := os.CreateTemp(geolocationDir, edition+"-*.tar.gz")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(tmpArchive.Name()) }()
	h := sha256.New()
	url := fmt.Sprintf("%s/%s/download?suffix=tar.gz", maxmindDownloadBase, edition)
	if err := geoDownload(ctx, url, &creds, io.MultiWriter(tmpArchive, h)); err != nil {
		_ = tmpArchive.Close()
		return "", err
	}
	if err := tmpArchive.Close(); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return "", fmt.Errorf("%s: SHA256 mismatch (got %s, published %s)", edition, got, sum)
	}
	if err := extractMMDB(tmpArchive.Name(), edition+".mmdb", dest); err != nil {
		return "", err
	}
	return maxmindVersion(archive), nil
}

// extractMMDB copies the member named name (in any directory) of a tar.gz
// archive to dest.
func extractMMDB(archive, name, dest string) error {
	f, err := os.Open(archive) // #nosec G304 -- archive is a temp file this process created
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("not a gzip archive: %w", err)
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s not found in archive", name)
		}
		if err != nil {
			return fmt.Errorf("archive unreadable: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg || !strings.HasSuffix(hdr.Name, "/"+name) && hdr.Name != name {
			continue
		}
		out, err := os.Create(dest) // #nosec G304 -- dest is a fixed path under geolocationDir
		if err != nil {
			return err
		}
		n, cerr := io.Copy(out, io.LimitReader(tr, maxGeoDownloadBytes+1))
		if err := out.Close(); cerr == nil {
			cerr = err
		}
		if cerr != nil {
			return cerr
		}
		if n > maxGeoDownloadBytes {
			return fmt.Errorf("%s exceeds %d MB", name, maxGeoDownloadBytes>>20)
		}
		return nil
	}
}

// validateMMDB opens a downloaded database and checks its type before it
// replaces the installed one; a broken download used to replace a working
// database and fail every lookup.
func validateMMDB(path, wantType string) error {
	db, err := geoip2.Open(path)
	if err != nil {
		return fmt.Errorf("downloaded database unreadable: %w", err)
	}
	defer func() { _ = db.Close() }()
	if t := db.Metadata().DatabaseType; !strings.Contains(t, wantType) {
		return fmt.Errorf("downloaded database is %q, want %s", t, wantType)
	}
	return nil
}

// geoMirrorLatest returns the newest mirror release and its asset URLs.
func geoMirrorLatest(ctx context.Context) (version, cityURL, asnURL string, err error) {
	var buf strings.Builder
	if err := geoDownload(ctx, geoMirrorReleaseURL, nil, &buf); err != nil {
		return "", "", "", err
	}
	var release GitHubRelease
	if err := json.Unmarshal([]byte(buf.String()), &release); err != nil {
		return "", "", "", fmt.Errorf("unexpected release data: %w", err)
	}
	for _, a := range release.Assets {
		switch {
		case strings.Contains(a.Name, "GeoLite2-City.mmdb"):
			cityURL = a.BrowserDownloadURL
		case strings.Contains(a.Name, "GeoLite2-ASN.mmdb"):
			asnURL = a.BrowserDownloadURL
		}
	}
	if cityURL == "" || asnURL == "" {
		return "", "", "", fmt.Errorf("GeoLite2 City or ASN missing in the latest mirror release")
	}
	return release.TagName, cityURL, asnURL, nil
}

// latestGeoVersion is the newest available version and its source.
func latestGeoVersion(ctx context.Context, creds geoCredentials) (version, source string, err error) {
	if creds.usable() {
		_, archive, err := maxmindChecksum(ctx, "GeoLite2-City", creds)
		if err != nil {
			return "", geoSourceMaxMind, err
		}
		return maxmindVersion(archive), geoSourceMaxMind, nil
	}
	v, _, _, err := geoMirrorLatest(ctx)
	return v, geoSourceMirror, err
}

func installedGeoVersion() string {
	data, err := geoReadFile(versionFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// installLatestGeoDatabases downloads City and ASN from the configured
// source, validates both and only then replaces the installed files.
func installLatestGeoDatabases(ctx context.Context, creds geoCredentials) (version, source string, err error) {
	if err := ensureGeolocationDirectory(); err != nil {
		return "", "", err
	}
	tmpCity, tmpASN := geolocationDBPath+".tmp", asnDBPath+".tmp"
	defer func() { _ = os.Remove(tmpCity); _ = os.Remove(tmpASN) }()

	if creds.usable() {
		source = geoSourceMaxMind
		if version, err = fetchMaxMindEdition(ctx, "GeoLite2-City", creds, tmpCity); err != nil {
			return "", source, err
		}
		if _, err = fetchMaxMindEdition(ctx, "GeoLite2-ASN", creds, tmpASN); err != nil {
			return "", source, err
		}
	} else {
		source = geoSourceMirror
		var cityURL, asnURL string
		if version, cityURL, asnURL, err = geoMirrorLatest(ctx); err != nil {
			return "", source, err
		}
		for _, d := range []struct{ url, dest string }{{cityURL, tmpCity}, {asnURL, tmpASN}} {
			if err = downloadToFile(ctx, d.url, d.dest); err != nil {
				return "", source, err
			}
		}
	}

	if err := validateMMDB(tmpCity, "City"); err != nil {
		return "", source, err
	}
	if err := validateMMDB(tmpASN, "ASN"); err != nil {
		return "", source, err
	}
	if err := os.Rename(tmpCity, geolocationDBPath); err != nil {
		return "", source, fmt.Errorf("install City database: %w", err)
	}
	if err := os.Rename(tmpASN, asnDBPath); err != nil {
		return "", source, fmt.Errorf("install ASN database: %w", err)
	}
	if version == "" {
		version = time.Now().Format("2006.01.02")
	}
	for _, f := range []string{versionFile, asnVersionFile} {
		if err := os.WriteFile(f, []byte(version), 0o600); err != nil {
			logger.Warning("geolocation: cannot save version file %s: %v", f, err)
		}
	}
	return version, source, nil
}

func downloadToFile(ctx context.Context, url, dest string) error {
	out, err := os.Create(dest) // #nosec G304 -- dest is a fixed path under geolocationDir
	if err != nil {
		return err
	}
	if err := geoDownload(ctx, url, nil, out); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
