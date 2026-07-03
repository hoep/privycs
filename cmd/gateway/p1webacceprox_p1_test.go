package main

// Coverage for cmd/gateway/web_access_proxy.go
// Prefix: P1WebAcceProx

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/testutil"
)

func TestP1WebAcceProxForwardedPortWithExplicitPort(t *testing.T) {
	r := &http.Request{Host: "example.com:8443"}
	if got := forwardedPort(r); got != "8443" {
		t.Errorf("expected 8443, got %q", got)
	}
}

func TestP1WebAcceProxForwardedPortDefaultsTo443(t *testing.T) {
	r := &http.Request{Host: "example.com"}
	if got := forwardedPort(r); got != "443" {
		t.Errorf("expected default 443, got %q", got)
	}
}

func TestP1WebAcceProxDecryptBasicAuthPasswordEmptyCiphertext(t *testing.T) {
	h := &WebAccessProxyHandler{}
	resource := &repository.WebAccessResource{}
	pw, err := h.decryptBasicAuthPassword(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pw != "" {
		t.Errorf("expected empty password, got %q", pw)
	}
}

func TestP1WebAcceProxDecryptBasicAuthPasswordNoGateway(t *testing.T) {
	h := &WebAccessProxyHandler{}
	resource := &repository.WebAccessResource{BasicAuthPasswordEncrypted: "some-ciphertext"}
	_, err := h.decryptBasicAuthPassword(resource)
	if err == nil {
		t.Fatal("expected error when gateway/agentKeyManager is unavailable")
	}
	if !strings.Contains(err.Error(), "field encryption unavailable") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestP1WebAcceProxDecryptBasicAuthPasswordNilGatewayField(t *testing.T) {
	h := &WebAccessProxyHandler{gateway: &Gateway{}}
	resource := &repository.WebAccessResource{BasicAuthPasswordEncrypted: "some-ciphertext"}
	_, err := h.decryptBasicAuthPassword(resource)
	if err == nil {
		t.Fatal("expected error when agentKeyManager is nil")
	}
}

func TestP1WebAcceProxIsRewritableContentType(t *testing.T) {
	cases := []struct {
		ct   string
		want bool
	}{
		{"text/html; charset=utf-8", true},
		{"text/css", true},
		{"application/javascript", true},
		{"text/javascript; charset=utf-8", true},
		{"application/json", false},
		{"image/png", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isRewritableContentType(c.ct); got != c.want {
			t.Errorf("isRewritableContentType(%q) = %v, want %v", c.ct, got, c.want)
		}
	}
}

func TestP1WebAcceProxRewriteResponseBody(t *testing.T) {
	body := "see http://backend.local:8080/path and http://backend.local:8080/other"
	resp := &http.Response{
		Body:   io.NopCloser(strings.NewReader(body)),
		Header: make(http.Header),
	}

	if err := rewriteResponseBody(resp, "backend.local", 8080, "http", "https", "proxy.example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read rewritten body: %v", err)
	}
	if bytes.Contains(out, []byte("backend.local:8080")) {
		t.Errorf("expected backend host to be rewritten, got: %s", out)
	}
	if !bytes.Contains(out, []byte("https://proxy.example.com/path")) {
		t.Errorf("expected proxy host in rewritten body, got: %s", out)
	}
	if resp.Header.Get("Content-Length") == "" {
		t.Error("expected Content-Length header to be set")
	}
}

func TestP1WebAcceProxIsUserAllowed(t *testing.T) {
	h := &WebAccessProxyHandler{}

	admin := &JWTClaims{Role: "admin", UserID: "admin-1"}
	if !h.isUserAllowed(admin, &repository.WebAccessResource{AllowedUserIDs: []string{"someone-else"}}) {
		t.Error("admin should always be allowed")
	}

	noACL := &JWTClaims{Role: "user", UserID: "u1"}
	if !h.isUserAllowed(noACL, &repository.WebAccessResource{}) {
		t.Error("user should be allowed when no ACL restrictions are configured")
	}

	allowedUser := &JWTClaims{Role: "user", UserID: "u1"}
	res := &repository.WebAccessResource{AllowedUserIDs: []string{"u1", "u2"}}
	if !h.isUserAllowed(allowedUser, res) {
		t.Error("user in AllowedUserIDs should be allowed")
	}

	deniedUser := &JWTClaims{Role: "user", UserID: "u3"}
	if h.isUserAllowed(deniedUser, res) {
		t.Error("user not in AllowedUserIDs should be denied")
	}
}

func TestP1WebAcceProxIsWebAccessHost(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(".*").WillReturnError(io.ErrUnexpectedEOF)

	repo := repository.NewWebAccessRepository(db)
	h := &WebAccessProxyHandler{repo: repo}

	if h.IsWebAccessHost("unknown.example.com") {
		t.Error("expected false for a host not present in an empty cache")
	}
	if h.IsWebAccessHost("unknown.example.com:8443") {
		t.Error("expected false for a host (with port stripped) not present in cache")
	}
}
