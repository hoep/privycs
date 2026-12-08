package providercatalog

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testAccount = "1234567890123456"

func fakeMullvadAPI(t *testing.T, devices string, fail map[string]int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if code, ok := fail[r.URL.Path]; ok {
			w.WriteHeader(code)
			_, _ = w.Write([]byte(`{"code":"INVALID_ACCOUNT"}`))
			return
		}
		switch r.URL.Path {
		case "/auth/v1/token":
			body, _ := io.ReadAll(r.Body)
			var req map[string]string
			_ = json.Unmarshal(body, &req)
			if r.Method != http.MethodPost || req["account_number"] != testAccount {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"TOKEN","expiry":"2026-12-08T12:00:00Z"}`))
		case "/accounts/v1/accounts/me":
			if r.Header.Get("Authorization") != "Bearer TOKEN" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"id":"x","expiry":"2028-05-01T10:00:00+00:00"}`))
		case "/accounts/v1/devices":
			if r.Header.Get("Authorization") != "Bearer TOKEN" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(devices))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestMullvadReadAccount(t *testing.T) {
	srv := fakeMullvadAPI(t, `[
	 {"id":"d1","name":"fine alpaca","pubkey":"PUB1","ipv4_address":"10.64.1.2/32","ipv6_address":"fc00::1/128","created":"2026-12-07T10:00:00Z"},
	 {"id":"d2","name":"no key","pubkey":""}]`, nil)
	m := NewMullvadCatalog()
	m.APIBase = srv.URL
	var _ AccountReader = m
	info, err := m.ReadAccount(context.Background(), testAccount)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Expiry.Equal(time.Date(2028, 5, 1, 10, 0, 0, 0, time.UTC)) || len(info.Devices) != 1 {
		t.Fatalf("info %+v", info)
	}
	if d := info.Devices[0]; d.Name != "fine alpaca" || d.PublicKey != "PUB1" || d.IPv4 != "10.64.1.2/32" || d.IPv6 != "fc00::1/128" {
		t.Errorf("device %+v", d)
	}
	if m.MaxDevicesPerAccount() != 5 {
		t.Error("max devices")
	}
}

func TestMullvadReadAccountErrors(t *testing.T) {
	m := NewMullvadCatalog()
	if _, err := m.ReadAccount(context.Background(), "12345"); err == nil {
		t.Error("invalid number must fail before any request")
	}
	for path, code := range map[string]int{"/auth/v1/token": 400, "/accounts/v1/accounts/me": 401, "/accounts/v1/devices": 503} {
		srv := fakeMullvadAPI(t, `[]`, map[string]int{path: code})
		m.APIBase = srv.URL
		_, err := m.ReadAccount(context.Background(), testAccount)
		if err == nil || !strings.Contains(err.Error(), path) || strings.Contains(err.Error(), testAccount) || strings.Contains(err.Error(), "TOKEN") {
			t.Errorf("%s: err %v (must name the path, never the number or token)", path, err)
		}
	}
	srv := fakeMullvadAPI(t, `{not json`, nil)
	m.APIBase = srv.URL
	if _, err := m.ReadAccount(context.Background(), testAccount); err == nil || !strings.Contains(err.Error(), "unexpected answer") {
		t.Errorf("broken devices answer: %v", err)
	}
	tokenless := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) }))
	defer tokenless.Close()
	m.APIBase = tokenless.URL
	if _, err := m.ReadAccount(context.Background(), testAccount); err == nil || !strings.Contains(err.Error(), "no token") {
		t.Errorf("tokenless: %v", err)
	}
	m.APIBase = "http://127.0.0.1:1"
	if _, err := m.ReadAccount(context.Background(), testAccount); err == nil || !strings.Contains(err.Error(), "unreachable") {
		t.Errorf("unreachable: %v", err)
	}
	m.APIBase = "http://[::1]:bad"
	if _, err := m.ReadAccount(context.Background(), testAccount); err == nil {
		t.Error("bad base must fail")
	}
}

func TestMullvadAPIBaseDefault(t *testing.T) {
	// With no APIBase the public base is used; the request is cancelled at once
	// so nothing reaches the network.
	m := NewMullvadCatalog()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.ReadAccount(ctx, testAccount); err == nil {
		t.Error("cancelled context must fail")
	}
}

func TestValidAccountNumber(t *testing.T) {
	m := NewMullvadCatalog()
	if !m.ValidAccountNumber(testAccount) || m.ValidAccountNumber("123456789012345a") || m.ValidAccountNumber("") {
		t.Error("ValidAccountNumber")
	}
}

func TestTunnelAddressHelpers(t *testing.T) {
	dev := AccountDevice{IPv4: "10.64.1.2/32", IPv6: "fc00::1/128"}
	if !SameTunnelAddress("10.64.1.2/32,fc00::9/128", dev) || !SameTunnelAddress(" 10.64.1.2 ", dev) {
		t.Error("same v4 must match regardless of prefix and v6")
	}
	if SameTunnelAddress("10.64.1.3/32", dev) || SameTunnelAddress("", dev) || SameTunnelAddress("10.64.1.2/32", AccountDevice{}) {
		t.Error("different / empty must not match")
	}
	if DeviceAddress(dev) != "10.64.1.2/32,fc00::1/128" || DeviceAddress(AccountDevice{IPv4: "10.1.1.1/32"}) != "10.1.1.1/32" {
		t.Error("DeviceAddress")
	}
}

func TestEndpointNameAndErrorCode(t *testing.T) {
	if endpointName("https://api.mullvad.net/auth/v1/token") != "/auth/v1/token" || endpointName("host") != "host" {
		t.Error("endpointName")
	}
	if apiErrorCode([]byte(`{"code":"X"}`)) != " (X)" || apiErrorCode([]byte(`nope`)) != "" {
		t.Error("apiErrorCode")
	}
}
