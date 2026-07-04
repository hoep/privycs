package main

// Additional coverage for cmd/gateway/tools_api_cloud_ips.go.
//
// gw1cloudips_covtest_test.go already covers the two fully static/curated
// handlers (Akamai, Apple) end-to-end and deliberately skips the
// network-fetching handlers to avoid real outbound calls.
//
// Here we exercise the network-fetching handlers (AWS, AWS-by-service,
// Google, Cloudflare, Zoom, GitHub, Netflix, Fastly) HERMETICALLY by
// swapping http.DefaultTransport for an in-process stub RoundTripper. Since
// none of these handlers set a custom http.Client.Transport, the zero-value
// http.Client uses http.DefaultTransport, so intercepting it here means no
// DNS lookup or socket is ever opened -- the RoundTripper returns a canned
// *http.Response (or error) directly. This lets us cover both the success
// (parse/dedupe) branches and the transport-error / decode-error branches
// without touching the network.
//
// All identifiers are prefixed `Gwcov` to avoid collisions with other test
// files in this package.

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// muxSetVarsGwcov attaches mux route variables to a request, mirroring how
// the real router populates them before dispatching to the handler.
func muxSetVarsGwcov(r *http.Request, vars map[string]string) *http.Request {
	return mux.SetURLVars(r, vars)
}

// gwcovStubTransport is a minimal http.RoundTripper stub driven by a
// caller-supplied function so each test can decide how to answer requests
// for whichever host(s) the handler under test dials.
type gwcovStubTransport struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (s *gwcovStubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return s.fn(req)
}

// gwcovInstallTransport swaps http.DefaultTransport for the given stub and
// restores the original automatically at test cleanup.
func gwcovInstallTransport(t *testing.T, fn func(req *http.Request) (*http.Response, error)) {
	t.Helper()
	old := http.DefaultTransport
	http.DefaultTransport = &gwcovStubTransport{fn: fn}
	t.Cleanup(func() { http.DefaultTransport = old })
}

func gwcovResp(code int, body string) *http.Response {
	return &http.Response{
		StatusCode: code,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func gwcovDecode(t *testing.T, rec *httptest.ResponseRecorder) CloudIPRangeResponse {
	t.Helper()
	var body CloudIPRangeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response JSON: %v (raw: %q)", err, rec.Body.String())
	}
	return body
}

// ---------------------------------------------------------------------
// AWS (HandleAWSIPRanges)
// ---------------------------------------------------------------------

func TestGwcov_AWSIPRanges_TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("simulated dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/aws", nil)
	rec := httptest.NewRecorder()
	g.HandleAWSIPRanges(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
	body := gwcovDecode(t, rec)
	if body.Success {
		t.Fatalf("expected success=false")
	}
	if body.Provider != "aws" {
		t.Fatalf("expected provider=aws, got %q", body.Provider)
	}
	if body.Error == "" {
		t.Fatalf("expected non-empty error message")
	}
}

func TestGwcov_AWSIPRanges_DecodeError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, "not valid json"), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/aws", nil)
	rec := httptest.NewRecorder()
	g.HandleAWSIPRanges(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	body := gwcovDecode(t, rec)
	if body.Success {
		t.Fatalf("expected success=false")
	}
}

func TestGwcov_AWSIPRanges_Success(t *testing.T) {
	sample := `{
		"syncToken": "1",
		"createDate": "2024-01-01",
		"prefixes": [
			{"ip_prefix": "3.5.140.0/22", "region": "ap-northeast-2", "service": "AMAZON"},
			{"ip_prefix": "3.5.140.0/22", "region": "ap-northeast-2", "service": "AMAZON"}
		],
		"ipv6_prefixes": [
			{"ipv6_prefix": "2600:1f01::/40", "region": "us-west-2", "service": "EC2"}
		]
	}`
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, sample), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/aws", nil)
	rec := httptest.NewRecorder()
	g.HandleAWSIPRanges(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected application/json content type, got %q", ct)
	}
	body := gwcovDecode(t, rec)
	if !body.Success {
		t.Fatalf("expected success=true")
	}
	// duplicate ipv4 prefix must be deduped
	if len(body.IPv4CIDRs) != 1 {
		t.Fatalf("expected deduped ipv4 count 1, got %d", len(body.IPv4CIDRs))
	}
	if len(body.IPv6CIDRs) != 1 {
		t.Fatalf("expected ipv6 count 1, got %d", len(body.IPv6CIDRs))
	}
	if body.Count != 2 {
		t.Fatalf("expected count 2, got %d", body.Count)
	}
}

// ---------------------------------------------------------------------
// AWS by service (HandleAWSIPRangesByService)
// ---------------------------------------------------------------------

func TestGwcov_AWSIPRangesByService_FiltersByService(t *testing.T) {
	sample := `{
		"prefixes": [
			{"ip_prefix": "3.5.140.0/22", "service": "AMAZON"},
			{"ip_prefix": "13.32.0.0/15", "service": "CLOUDFRONT"}
		],
		"ipv6_prefixes": [
			{"ipv6_prefix": "2600:1f01::/40", "service": "EC2"}
		]
	}`
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, sample), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/aws/cloudfront", nil)
	req = muxSetVarsGwcov(req, map[string]string{"service": "cloudfront"})
	rec := httptest.NewRecorder()
	g.HandleAWSIPRangesByService(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := gwcovDecode(t, rec)
	if body.Service != "CLOUDFRONT" {
		t.Fatalf("expected service=CLOUDFRONT, got %q", body.Service)
	}
	if len(body.IPv4CIDRs) != 1 || body.IPv4CIDRs[0] != "13.32.0.0/15" {
		t.Fatalf("expected only the CLOUDFRONT prefix, got %v", body.IPv4CIDRs)
	}
	if len(body.IPv6CIDRs) != 0 {
		t.Fatalf("expected no ipv6 prefixes for CLOUDFRONT filter, got %v", body.IPv6CIDRs)
	}
}

func TestGwcov_AWSIPRangesByService_AllIncludesEverything(t *testing.T) {
	sample := `{
		"prefixes": [
			{"ip_prefix": "3.5.140.0/22", "service": "AMAZON"},
			{"ip_prefix": "13.32.0.0/15", "service": "CLOUDFRONT"}
		],
		"ipv6_prefixes": []
	}`
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, sample), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/aws/all", nil)
	req = muxSetVarsGwcov(req, map[string]string{"service": "all"})
	rec := httptest.NewRecorder()
	g.HandleAWSIPRangesByService(rec, req)

	body := gwcovDecode(t, rec)
	if len(body.IPv4CIDRs) != 2 {
		t.Fatalf("expected both prefixes with service=all, got %v", body.IPv4CIDRs)
	}
}

func TestGwcov_AWSIPRangesByService_TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("simulated dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/aws/ec2", nil)
	req = muxSetVarsGwcov(req, map[string]string{"service": "ec2"})
	rec := httptest.NewRecorder()
	g.HandleAWSIPRangesByService(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
}

func TestGwcov_AWSIPRangesByService_DecodeError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, "{not json"), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/aws/ec2", nil)
	req = muxSetVarsGwcov(req, map[string]string{"service": "ec2"})
	rec := httptest.NewRecorder()
	g.HandleAWSIPRangesByService(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------
// Google (HandleGoogleIPRanges)
// ---------------------------------------------------------------------

func TestGwcov_GoogleIPRanges_DefaultTypeAll(t *testing.T) {
	var requestedURL string
	sample := `{"prefixes": [{"ipv4Prefix": "8.8.8.0/24"}, {"ipv6Prefix": "2001:4860::/32"}]}`
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		requestedURL = req.URL.String()
		return gwcovResp(http.StatusOK, sample), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/google", nil)
	rec := httptest.NewRecorder()
	g.HandleGoogleIPRanges(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(requestedURL, "goog.json") {
		t.Fatalf("expected default type to hit goog.json, got %q", requestedURL)
	}
	body := gwcovDecode(t, rec)
	if body.Service != "all" {
		t.Fatalf("expected service=all, got %q", body.Service)
	}
	if len(body.IPv4CIDRs) != 1 || len(body.IPv6CIDRs) != 1 {
		t.Fatalf("unexpected cidr counts: v4=%v v6=%v", body.IPv4CIDRs, body.IPv6CIDRs)
	}
}

func TestGwcov_GoogleIPRanges_TypeCloud(t *testing.T) {
	var requestedURL string
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		requestedURL = req.URL.String()
		return gwcovResp(http.StatusOK, `{"prefixes": []}`), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/google?type=cloud", nil)
	rec := httptest.NewRecorder()
	g.HandleGoogleIPRanges(rec, req)

	if !strings.Contains(requestedURL, "cloud.json") {
		t.Fatalf("expected type=cloud to hit cloud.json, got %q", requestedURL)
	}
	body := gwcovDecode(t, rec)
	if body.Service != "cloud" {
		t.Fatalf("expected service=cloud, got %q", body.Service)
	}
}

func TestGwcov_GoogleIPRanges_TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("simulated dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/google", nil)
	rec := httptest.NewRecorder()
	g.HandleGoogleIPRanges(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
}

func TestGwcov_GoogleIPRanges_DecodeError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, "not json"), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/google", nil)
	rec := httptest.NewRecorder()
	g.HandleGoogleIPRanges(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------
// Cloudflare (HandleCloudflareIPRanges) - two sequential GETs (v4 then v6)
// ---------------------------------------------------------------------

func TestGwcov_CloudflareIPRanges_Success(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.String(), "ips-v4") {
			return gwcovResp(http.StatusOK, "173.245.48.0/20\n103.21.244.0/22\n"), nil
		}
		return gwcovResp(http.StatusOK, "2400:cb00::/32\n"), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/cloudflare", nil)
	rec := httptest.NewRecorder()
	g.HandleCloudflareIPRanges(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := gwcovDecode(t, rec)
	if len(body.IPv4CIDRs) != 2 {
		t.Fatalf("expected 2 ipv4 cidrs, got %v", body.IPv4CIDRs)
	}
	if len(body.IPv6CIDRs) != 1 {
		t.Fatalf("expected 1 ipv6 cidr, got %v", body.IPv6CIDRs)
	}
}

func TestGwcov_CloudflareIPRanges_V4TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("simulated v4 dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/cloudflare", nil)
	rec := httptest.NewRecorder()
	g.HandleCloudflareIPRanges(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
}

func TestGwcov_CloudflareIPRanges_V6TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.String(), "ips-v4") {
			return gwcovResp(http.StatusOK, "173.245.48.0/20\n"), nil
		}
		return nil, errors.New("simulated v6 dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/cloudflare", nil)
	rec := httptest.NewRecorder()
	g.HandleCloudflareIPRanges(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 for v6 failure, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------
// Zoom (HandleZoomIPRanges) - plaintext line parsing
// ---------------------------------------------------------------------

func TestGwcov_ZoomIPRanges_Success(t *testing.T) {
	text := "# comment line\n\n3.7.35.0/25\n2400:9800:200::/40\ninvalid-no-slash-or-colon\n"
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, text), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/zoom", nil)
	rec := httptest.NewRecorder()
	g.HandleZoomIPRanges(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := gwcovDecode(t, rec)
	if len(body.IPv4CIDRs) != 1 || body.IPv4CIDRs[0] != "3.7.35.0/25" {
		t.Fatalf("expected single ipv4 cidr, got %v", body.IPv4CIDRs)
	}
	if len(body.IPv6CIDRs) != 1 || body.IPv6CIDRs[0] != "2400:9800:200::/40" {
		t.Fatalf("expected single ipv6 cidr, got %v", body.IPv6CIDRs)
	}
}

func TestGwcov_ZoomIPRanges_TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("simulated dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/zoom", nil)
	rec := httptest.NewRecorder()
	g.HandleZoomIPRanges(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------
// GitHub (HandleGitHubIPRanges)
// ---------------------------------------------------------------------

func TestGwcov_GitHubIPRanges_Success(t *testing.T) {
	sample := `{
		"hooks": ["192.30.252.0/22"],
		"web": ["2606:50c0::/32"],
		"api": ["192.30.252.0/22"],
		"actions": ["4.175.114.0/24"]
	}`
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Accept") != "application/vnd.github.v3+json" {
			t.Errorf("expected github Accept header to be set, got %q", req.Header.Get("Accept"))
		}
		return gwcovResp(http.StatusOK, sample), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/github", nil)
	rec := httptest.NewRecorder()
	g.HandleGitHubIPRanges(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := gwcovDecode(t, rec)
	// hooks + api both contribute the same /22 -> deduped to 1
	if len(body.IPv4CIDRs) != 2 {
		t.Fatalf("expected 2 unique ipv4 cidrs (dedup + actions), got %v", body.IPv4CIDRs)
	}
	if len(body.IPv6CIDRs) != 1 {
		t.Fatalf("expected 1 ipv6 cidr, got %v", body.IPv6CIDRs)
	}
}

func TestGwcov_GitHubIPRanges_TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("simulated dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/github", nil)
	rec := httptest.NewRecorder()
	g.HandleGitHubIPRanges(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
}

func TestGwcov_GitHubIPRanges_DecodeError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, "not json"), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/github", nil)
	rec := httptest.NewRecorder()
	g.HandleGitHubIPRanges(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------
// Netflix (HandleNetflixIPRanges) - CSV geofeed parsing
// ---------------------------------------------------------------------

func TestGwcov_NetflixIPRanges_Success(t *testing.T) {
	csv := "# comment\n45.57.0.0/17,US,US-CA,,90210\n\n2a00:86c0::/31,GB,,,\nno-cidr-here,US,,,\n"
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, csv), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/netflix", nil)
	rec := httptest.NewRecorder()
	g.HandleNetflixIPRanges(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := gwcovDecode(t, rec)
	if len(body.IPv4CIDRs) != 1 || body.IPv4CIDRs[0] != "45.57.0.0/17" {
		t.Fatalf("expected single ipv4 cidr, got %v", body.IPv4CIDRs)
	}
	if len(body.IPv6CIDRs) != 1 || body.IPv6CIDRs[0] != "2a00:86c0::/31" {
		t.Fatalf("expected single ipv6 cidr, got %v", body.IPv6CIDRs)
	}
}

func TestGwcov_NetflixIPRanges_TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("simulated dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/netflix", nil)
	rec := httptest.NewRecorder()
	g.HandleNetflixIPRanges(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------
// Fastly (HandleFastlyIPRanges)
// ---------------------------------------------------------------------

func TestGwcov_FastlyIPRanges_Success(t *testing.T) {
	sample := `{"addresses": ["23.235.32.0/20"], "ipv6_addresses": ["2a04:4e40::/32"]}`
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, sample), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/fastly", nil)
	rec := httptest.NewRecorder()
	g.HandleFastlyIPRanges(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := gwcovDecode(t, rec)
	if len(body.IPv4CIDRs) != 1 || body.IPv4CIDRs[0] != "23.235.32.0/20" {
		t.Fatalf("expected single ipv4 cidr, got %v", body.IPv4CIDRs)
	}
	if len(body.IPv6CIDRs) != 1 || body.IPv6CIDRs[0] != "2a04:4e40::/32" {
		t.Fatalf("expected single ipv6 cidr, got %v", body.IPv6CIDRs)
	}
	if body.Count != 2 {
		t.Fatalf("expected count 2, got %d", body.Count)
	}
}

func TestGwcov_FastlyIPRanges_TransportError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("simulated dial failure")
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/fastly", nil)
	rec := httptest.NewRecorder()
	g.HandleFastlyIPRanges(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
}

func TestGwcov_FastlyIPRanges_DecodeError(t *testing.T) {
	gwcovInstallTransport(t, func(req *http.Request) (*http.Response, error) {
		return gwcovResp(http.StatusOK, "not json"), nil
	})

	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/fastly", nil)
	rec := httptest.NewRecorder()
	g.HandleFastlyIPRanges(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
