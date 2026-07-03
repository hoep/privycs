package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ----------------------------------------------------------------------------
// update.go
// ----------------------------------------------------------------------------
//
// cmdUpdate calls os.Exit(1) on essentially every reachable branch when run
// outside a real root/enrolled environment (it exits immediately once
// os.Geteuid() != 0), which would terminate the whole test binary. Per the
// test-writing rules this is excluded; only httpGet (which performs a plain
// HTTP GET against a local httptest server, no external network access) is
// exercised here.

func TestCN1UpdaHTTPGetSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	resp, err := httpGet(srv.URL)
	if err != nil {
		t.Fatalf("httpGet: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(body) != "ok" {
		t.Errorf("body = %q, want ok", string(body))
	}
}

func TestCN1UpdaHTTPGetInvalidURL(t *testing.T) {
	_, err := httpGet("http://\x7f\x00invalid")
	if err == nil {
		t.Fatal("expected error for a malformed URL")
	}
}

func TestCN1UpdaHTTPGetConnectionRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close() // closed immediately: nothing listens on this address anymore

	_, err := httpGet(url)
	if err == nil {
		t.Fatal("expected error when connecting to a closed server")
	}
}
