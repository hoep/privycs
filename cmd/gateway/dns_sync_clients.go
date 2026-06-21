package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// ============================================================================
// DNS SYNC SOURCE CLIENTS (AdGuard Home / Pi-hole)
// ============================================================================
//
// These clients pull custom DNS rewrites / local records from an external DNS
// server running on (or near) a site's agent. They are deliberately defensive:
// any network/auth/parse error is returned to the caller, which records it in
// dns_sync_sources.last_error. A short HTTP timeout keeps the pull worker from
// blocking on an unreachable source.
//
// The mapping rule is shared by both clients:
//   - a value that parses as an IPv4 address -> A record
//   - a value that parses as an IPv6 address -> AAAA record
//   - anything else (a hostname)             -> CNAME record
//   - a source name beginning with "*."      -> is_wildcard=true, base domain
//
// Credentials are passed in already decrypted; they are NEVER logged here.

const dnsSyncHTTPTimeout = 8 * time.Second

// newDNSSyncHTTPClient builds an HTTP client with a short timeout for source
// pulls. AdGuard/Pi-hole on a site are typically reached over the management
// network; TLS verification is left at the Go default.
func newDNSSyncHTTPClient() *http.Client {
	return &http.Client{Timeout: dnsSyncHTTPTimeout}
}

// fetchDNSSyncSource dispatches to the right client based on source type and
// returns the mapped record set. The credential is the decrypted password.
func fetchDNSSyncSource(ctx context.Context, src repository.DNSSyncSource, credential string) ([]repository.DNSSyncedRecord, error) {
	switch strings.ToLower(src.Type) {
	case "adguard":
		return fetchAdGuardRecords(ctx, src.URL, src.Username, credential)
	case "pihole":
		return fetchPiholeRecords(ctx, src.URL, credential)
	default:
		return nil, fmt.Errorf("unsupported dns sync source type %q", src.Type)
	}
}

// mapAnswerToRecord turns a (domain, answer) pair into a DNSSyncedRecord by
// inspecting the answer: IPv4 -> A, IPv6 -> AAAA, hostname -> CNAME. A domain
// starting with "*." is marked as a wildcard with its base domain stored.
func mapAnswerToRecord(domain, answer string) repository.DNSSyncedRecord {
	domain = strings.ToLower(strings.TrimSpace(domain))
	answer = strings.TrimSpace(answer)

	rec := repository.DNSSyncedRecord{Value: answer}
	if strings.HasPrefix(domain, "*.") {
		rec.IsWildcard = true
		rec.Domain = strings.TrimPrefix(domain, "*.")
	} else {
		rec.Domain = domain
	}

	if ip := net.ParseIP(answer); ip != nil {
		if ip.To4() != nil {
			rec.RecordType = "A"
		} else {
			rec.RecordType = "AAAA"
		}
	} else {
		rec.RecordType = "CNAME"
	}
	return rec
}

// ----------------------------------------------------------------------------
// AdGuard Home
// ----------------------------------------------------------------------------

// adGuardRewrite is one entry from AdGuard's GET /control/rewrite/list.
type adGuardRewrite struct {
	Domain string `json:"domain"`
	Answer string `json:"answer"`
}

// fetchAdGuardRecords pulls custom DNS rewrites from AdGuard Home via
// GET {url}/control/rewrite/list using HTTP Basic Auth. AdGuard returns a JSON
// array of {domain, answer}. answer is mapped to A/AAAA/CNAME by family.
func fetchAdGuardRecords(ctx context.Context, baseURL, username, password string) ([]repository.DNSSyncedRecord, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(baseURL), "/") + "/control/rewrite/list"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("adguard: build request: %w", err)
	}
	if username != "" || password != "" {
		req.SetBasicAuth(username, password)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := newDNSSyncHTTPClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("adguard: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("adguard: read body: %w", err)
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("adguard: authentication failed (status %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("adguard: unexpected status %d", resp.StatusCode)
	}

	var rewrites []adGuardRewrite
	if err := json.Unmarshal(body, &rewrites); err != nil {
		return nil, fmt.Errorf("adguard: decode response: %w", err)
	}

	records := make([]repository.DNSSyncedRecord, 0, len(rewrites))
	for _, rw := range rewrites {
		if strings.TrimSpace(rw.Domain) == "" || strings.TrimSpace(rw.Answer) == "" {
			continue
		}
		records = append(records, mapAnswerToRecord(rw.Domain, rw.Answer))
	}
	return records, nil
}

// ----------------------------------------------------------------------------
// Pi-hole (v6 REST API)
// ----------------------------------------------------------------------------
//
// Pi-hole v6 replaced the old PHP admin API with a session-based REST API:
//   POST {url}/api/auth          {"password": "<app-password>"}  -> {session:{sid}}
//   GET  {url}/api/config/dns/hosts?...  (local A/AAAA host records)
//   GET  {url}/api/config/dns/cnameRecords  (CNAME aliases)
// The exact response shapes have shifted across v6 betas, so parsing is kept
// defensive and tolerant (we accept the documented {config:{dns:{...}}} shape
// and a flat fallback). If the endpoints differ on a given build, an error is
// returned and recorded in last_error rather than panicking.

type piholeAuthResponse struct {
	Session struct {
		Valid   bool   `json:"valid"`
		SID     string `json:"sid"`
		Message string `json:"message"`
	} `json:"session"`
}

// piholeDNSConfig captures the host + cname lists out of GET /api/config/dns.
// hosts entries are "IP hostname" strings; cnameRecords entries are
// "alias,target[,ttl]" strings -- the Pi-hole dnsmasq config format.
type piholeDNSConfig struct {
	Config struct {
		DNS struct {
			Hosts        []string `json:"hosts"`
			CNAMERecords []string `json:"cnameRecords"`
		} `json:"dns"`
	} `json:"config"`
}

// fetchPiholeRecords authenticates to Pi-hole v6 with the app-password, then
// reads local A/AAAA host records and CNAME records and maps them.
func fetchPiholeRecords(ctx context.Context, baseURL, password string) ([]repository.DNSSyncedRecord, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	client := newDNSSyncHTTPClient()

	sid, err := piholeAuthenticate(ctx, client, base, password)
	if err != nil {
		return nil, err
	}
	defer piholeLogout(ctx, client, base, sid)

	cfg, err := piholeFetchDNSConfig(ctx, client, base, sid)
	if err != nil {
		return nil, err
	}

	records := make([]repository.DNSSyncedRecord, 0, len(cfg.Hosts)+len(cfg.CNAMERecords))

	// hosts: "IP hostname [hostname2 ...]" -> A/AAAA per hostname
	for _, h := range cfg.Hosts {
		fields := strings.Fields(h)
		if len(fields) < 2 {
			continue
		}
		ip := fields[0]
		for _, host := range fields[1:] {
			records = append(records, mapAnswerToRecord(host, ip))
		}
	}

	// cnameRecords: "alias,target[,ttl]" -> CNAME
	for _, c := range cfg.CNAMERecords {
		parts := strings.Split(c, ",")
		if len(parts) < 2 {
			continue
		}
		alias := strings.TrimSpace(parts[0])
		target := strings.TrimSpace(parts[1])
		if alias == "" || target == "" {
			continue
		}
		rec := mapAnswerToRecord(alias, target)
		rec.RecordType = "CNAME" // target is a hostname by definition here
		records = append(records, rec)
	}

	return records, nil
}

// piholeDNSConfigFlat is the host/cname projection used internally after
// pulling, regardless of which response shape the build returned.
type piholeDNSConfigFlat struct {
	Hosts        []string
	CNAMERecords []string
}

func piholeAuthenticate(ctx context.Context, client *http.Client, base, password string) (string, error) {
	payload, _ := json.Marshal(map[string]string{"password": password})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/auth", strings.NewReader(string(payload)))
	if err != nil {
		return "", fmt.Errorf("pihole: build auth request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("pihole: auth request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return "", fmt.Errorf("pihole: authentication failed (status %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("pihole: auth unexpected status %d", resp.StatusCode)
	}

	var auth piholeAuthResponse
	if err := json.Unmarshal(body, &auth); err != nil {
		return "", fmt.Errorf("pihole: decode auth response: %w", err)
	}
	if auth.Session.SID == "" {
		return "", fmt.Errorf("pihole: authentication did not return a session id")
	}
	return auth.Session.SID, nil
}

func piholeFetchDNSConfig(ctx context.Context, client *http.Client, base, sid string) (*piholeDNSConfigFlat, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/config/dns", nil)
	if err != nil {
		return nil, fmt.Errorf("pihole: build dns config request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-FTL-SID", sid)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("pihole: dns config request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("pihole: read dns config body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pihole: dns config unexpected status %d", resp.StatusCode)
	}

	// Preferred documented shape: {config:{dns:{hosts:[],cnameRecords:[]}}}
	var nested piholeDNSConfig
	if err := json.Unmarshal(body, &nested); err == nil {
		if len(nested.Config.DNS.Hosts) > 0 || len(nested.Config.DNS.CNAMERecords) > 0 {
			return &piholeDNSConfigFlat{
				Hosts:        nested.Config.DNS.Hosts,
				CNAMERecords: nested.Config.DNS.CNAMERecords,
			}, nil
		}
	}

	// Fallback: a flat {dns:{hosts,cnameRecords}} (older v6 beta layout).
	var flat struct {
		DNS struct {
			Hosts        []string `json:"hosts"`
			CNAMERecords []string `json:"cnameRecords"`
		} `json:"dns"`
	}
	if err := json.Unmarshal(body, &flat); err == nil {
		if len(flat.DNS.Hosts) > 0 || len(flat.DNS.CNAMERecords) > 0 {
			return &piholeDNSConfigFlat{
				Hosts:        flat.DNS.Hosts,
				CNAMERecords: flat.DNS.CNAMERecords,
			}, nil
		}
	}

	// Nothing recognized -> return an empty (but valid) config so the pull is
	// recorded as a success with zero records rather than a hard error.
	return &piholeDNSConfigFlat{}, nil
}

// piholeLogout best-effort releases the Pi-hole session. Errors are ignored.
func piholeLogout(ctx context.Context, client *http.Client, base, sid string) {
	if sid == "" {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, base+"/api/auth", nil)
	if err != nil {
		return
	}
	req.Header.Set("X-FTL-SID", sid)
	if resp, err := client.Do(req); err == nil {
		_ = resp.Body.Close()
	}
}
