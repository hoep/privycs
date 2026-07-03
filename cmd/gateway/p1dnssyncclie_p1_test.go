package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

func TestP1DnsSyncClieNewDNSSyncHTTPClient(t *testing.T) {
	client := newDNSSyncHTTPClient()
	if client == nil {
		t.Fatal("expected non-nil http client")
	}
	if client.Timeout != dnsSyncHTTPTimeout {
		t.Errorf("expected timeout %v, got %v", dnsSyncHTTPTimeout, client.Timeout)
	}
}

func TestP1DnsSyncClieFetchDNSSyncSourceUnsupportedType(t *testing.T) {
	src := repository.DNSSyncSource{Type: "unknown-dns-server", URL: "http://example.invalid"}
	_, err := fetchDNSSyncSource(context.Background(), src, "cred")
	if err == nil {
		t.Fatal("expected error for unsupported source type")
	}
}

func TestP1DnsSyncClieFetchDNSSyncSourceDispatchesAdGuard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/control/rewrite/list") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"domain":"foo.local","answer":"10.0.0.1"}]`))
	}))
	defer srv.Close()

	src := repository.DNSSyncSource{Type: "AdGuard", URL: srv.URL, Username: "admin"}
	records, err := fetchDNSSyncSource(context.Background(), src, "secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 1 || records[0].RecordType != "A" {
		t.Errorf("unexpected records: %+v", records)
	}
}

func TestP1DnsSyncClieFetchAdGuardRecordsSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`[
			{"domain":"host.local","answer":"192.168.1.10"},
			{"domain":"*.wild.local","answer":"host.example.com"},
			{"domain":"","answer":"skip-me"},
			{"domain":"v6.local","answer":"::1"}
		]`))
	}))
	defer srv.Close()

	records, err := fetchAdGuardRecords(context.Background(), srv.URL, "admin", "secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("expected 3 records (blank domain skipped), got %d: %+v", len(records), records)
	}
}

func TestP1DnsSyncClieFetchAdGuardRecordsAuthFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	_, err := fetchAdGuardRecords(context.Background(), srv.URL, "admin", "wrong")
	if err == nil {
		t.Fatal("expected authentication error")
	}
}

func TestP1DnsSyncClieFetchAdGuardRecordsBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := fetchAdGuardRecords(context.Background(), srv.URL, "", "")
	if err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

func TestP1DnsSyncClieFetchAdGuardRecordsBadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	_, err := fetchAdGuardRecords(context.Background(), srv.URL, "", "")
	if err == nil {
		t.Fatal("expected decode error")
	}
}

func TestP1DnsSyncClieFetchAdGuardRecordsUnreachable(t *testing.T) {
	_, err := fetchAdGuardRecords(context.Background(), "http://127.0.0.1:1", "", "")
	if err == nil {
		t.Fatal("expected request failure for unreachable host")
	}
}

func TestP1DnsSyncClieFetchPiholeRecordsSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/api/auth"):
			_, _ = w.Write([]byte(`{"session":{"valid":true,"sid":"sid-123"}}`))
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/api/config/dns"):
			_, _ = w.Write([]byte(`{"config":{"dns":{"hosts":["10.0.0.5 my.host"],"cnameRecords":["alias.local,target.local,300"]}}}`))
		case r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/api/auth"):
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	records, err := fetchPiholeRecords(context.Background(), srv.URL, "app-password")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d: %+v", len(records), records)
	}
}

func TestP1DnsSyncClieFetchPiholeRecordsAuthFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	_, err := fetchPiholeRecords(context.Background(), srv.URL, "wrong")
	if err == nil {
		t.Fatal("expected auth error")
	}
}

func TestP1DnsSyncCliePiholeAuthenticateSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"session":{"valid":true,"sid":"the-sid"}}`))
	}))
	defer srv.Close()

	sid, err := piholeAuthenticate(context.Background(), newDNSSyncHTTPClient(), srv.URL, "pw")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sid != "the-sid" {
		t.Errorf("expected sid 'the-sid', got %q", sid)
	}
}

func TestP1DnsSyncCliePiholeAuthenticateMissingSID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"session":{"valid":false}}`))
	}))
	defer srv.Close()

	_, err := piholeAuthenticate(context.Background(), newDNSSyncHTTPClient(), srv.URL, "pw")
	if err == nil {
		t.Fatal("expected error for missing session id")
	}
}

func TestP1DnsSyncCliePiholeAuthenticateForbidden(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	_, err := piholeAuthenticate(context.Background(), newDNSSyncHTTPClient(), srv.URL, "pw")
	if err == nil {
		t.Fatal("expected forbidden error")
	}
}

func TestP1DnsSyncCliePiholeAuthenticateBadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	_, err := piholeAuthenticate(context.Background(), newDNSSyncHTTPClient(), srv.URL, "pw")
	if err == nil {
		t.Fatal("expected decode error")
	}
}

func TestP1DnsSyncCliePiholeFetchDNSConfigNested(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"config":{"dns":{"hosts":["10.0.0.1 a.local"],"cnameRecords":[]}}}`))
	}))
	defer srv.Close()

	cfg, err := piholeFetchDNSConfig(context.Background(), newDNSSyncHTTPClient(), srv.URL, "sid")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Hosts) != 1 {
		t.Errorf("expected 1 host entry, got %d", len(cfg.Hosts))
	}
}

func TestP1DnsSyncCliePiholeFetchDNSConfigFlatFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"dns":{"hosts":["10.0.0.2 b.local"],"cnameRecords":["c,d"]}}`))
	}))
	defer srv.Close()

	cfg, err := piholeFetchDNSConfig(context.Background(), newDNSSyncHTTPClient(), srv.URL, "sid")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Hosts) != 1 || len(cfg.CNAMERecords) != 1 {
		t.Errorf("unexpected flat fallback result: %+v", cfg)
	}
}

func TestP1DnsSyncCliePiholeFetchDNSConfigEmptyUnrecognized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"unrelated":"shape"}`))
	}))
	defer srv.Close()

	cfg, err := piholeFetchDNSConfig(context.Background(), newDNSSyncHTTPClient(), srv.URL, "sid")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Hosts) != 0 || len(cfg.CNAMERecords) != 0 {
		t.Errorf("expected empty config, got %+v", cfg)
	}
}

func TestP1DnsSyncCliePiholeFetchDNSConfigBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := piholeFetchDNSConfig(context.Background(), newDNSSyncHTTPClient(), srv.URL, "sid")
	if err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

func TestP1DnsSyncCliePiholeLogout(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Header.Get("X-FTL-SID") != "sid-1" {
			t.Errorf("expected sid header, got %q", r.Header.Get("X-FTL-SID"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	piholeLogout(context.Background(), newDNSSyncHTTPClient(), srv.URL, "sid-1")
	if !called {
		t.Error("expected logout request to reach server")
	}
}

func TestP1DnsSyncCliePiholeLogoutEmptySID(t *testing.T) {
	// Should be a no-op and not panic when sid is empty.
	piholeLogout(context.Background(), newDNSSyncHTTPClient(), "http://127.0.0.1:1", "")
}
