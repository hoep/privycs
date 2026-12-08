package providercatalog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Provider accounts: a READ-ONLY view of the devices registered on a provider
// account. Each device is a WireGuard key with the tunnel address the provider
// assigned to it. Nothing is ever created, changed or deleted at the provider.

// AccountDevice is one device (WireGuard key) of a provider account.
type AccountDevice struct {
	Name      string
	PublicKey string
	IPv4      string // assigned tunnel address incl. prefix, e.g. 10.64.1.2/32
	IPv6      string
	Created   time.Time
}

// AccountInfo is what an account read returns.
type AccountInfo struct {
	Expiry  time.Time
	Devices []AccountDevice
}

// AccountReader is implemented by catalogs whose provider lets an account
// owner list the account's devices.
type AccountReader interface {
	// ReadAccount logs in with the account number and lists the devices.
	ReadAccount(ctx context.Context, accountNumber string) (AccountInfo, error)
	// MaxDevicesPerAccount is the provider's device limit (0 = unknown).
	MaxDevicesPerAccount() int
	// ValidAccountNumber reports whether s has the provider's account format.
	ValidAccountNumber(s string) bool
}

// MullvadAPIBase is Mullvad's account API.
const MullvadAPIBase = "https://api.mullvad.net"

// mullvadMaxDevices: a Mullvad account holds at most 5 devices.
const mullvadMaxDevices = 5

// maxAccountBytes caps an account API answer.
const maxAccountBytes = 1 << 20

// MaxDevicesPerAccount implements AccountReader.
func (m *MullvadCatalog) MaxDevicesPerAccount() int { return mullvadMaxDevices }

// ValidAccountNumber implements AccountReader: Mullvad numbers have 16 digits.
func (m *MullvadCatalog) ValidAccountNumber(s string) bool {
	if len(s) != 16 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ReadAccount implements AccountReader: POST /auth/v1/token, then
// GET /accounts/v1/accounts/me and GET /accounts/v1/devices. The token is
// used for these two reads only and not kept.
func (m *MullvadCatalog) ReadAccount(ctx context.Context, accountNumber string) (AccountInfo, error) {
	if !m.ValidAccountNumber(accountNumber) {
		return AccountInfo{}, fmt.Errorf("mullvad account: invalid account number")
	}
	base := m.APIBase
	if base == "" {
		base = MullvadAPIBase
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	payload, _ := json.Marshal(map[string]string{"account_number": accountNumber})
	if err := m.apiCall(ctx, http.MethodPost, base+"/auth/v1/token", "", payload, &tok); err != nil {
		return AccountInfo{}, err
	}
	if tok.AccessToken == "" {
		return AccountInfo{}, fmt.Errorf("mullvad account: no token in answer")
	}
	var me struct {
		Expiry time.Time `json:"expiry"`
	}
	if err := m.apiCall(ctx, http.MethodGet, base+"/accounts/v1/accounts/me", tok.AccessToken, nil, &me); err != nil {
		return AccountInfo{}, err
	}
	var devs []struct {
		Name    string    `json:"name"`
		PubKey  string    `json:"pubkey"`
		IPv4    string    `json:"ipv4_address"`
		IPv6    string    `json:"ipv6_address"`
		Created time.Time `json:"created"`
	}
	if err := m.apiCall(ctx, http.MethodGet, base+"/accounts/v1/devices", tok.AccessToken, nil, &devs); err != nil {
		return AccountInfo{}, err
	}
	info := AccountInfo{Expiry: me.Expiry}
	for _, d := range devs {
		if d.PubKey == "" {
			continue
		}
		info.Devices = append(info.Devices, AccountDevice{Name: d.Name, PublicKey: d.PubKey,
			IPv4: d.IPv4, IPv6: d.IPv6, Created: d.Created})
	}
	return info, nil
}

// apiCall performs one JSON request. Error texts never contain the request
// body (the account number) or the token.
func (m *MullvadCatalog) apiCall(ctx context.Context, method, url, token string, body []byte, out interface{}) error {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return fmt.Errorf("mullvad account: bad request")
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := m.Client.Do(req)
	if err != nil {
		return fmt.Errorf("mullvad account: %s unreachable", endpointName(url))
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAccountBytes))
	if err != nil {
		return fmt.Errorf("mullvad account: reading %s failed", endpointName(url))
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("mullvad account: %s answered HTTP %d%s", endpointName(url), resp.StatusCode, apiErrorCode(data))
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("mullvad account: unexpected answer from %s", endpointName(url))
	}
	return nil
}

// endpointName is the path of a URL, for error texts.
func endpointName(url string) string {
	if i := strings.Index(url, "://"); i >= 0 {
		url = url[i+3:]
	}
	if i := strings.Index(url, "/"); i >= 0 {
		return url[i:]
	}
	return url
}

// apiErrorCode extracts Mullvad's machine-readable error code, if any.
func apiErrorCode(data []byte) string {
	var e struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(data, &e) == nil && e.Code != "" && len(e.Code) <= 64 {
		return " (" + e.Code + ")"
	}
	return ""
}

// SameTunnelAddress reports whether an exit's stored tunnel address
// (wireguard_peers.wg_interface_ip, "v4/32,v6/128") carries the device's
// assigned IPv4 address. Prefix lengths and IPv6 are not compared.
func SameTunnelAddress(stored string, dev AccountDevice) bool {
	first := strings.TrimSpace(strings.Split(stored, ",")[0])
	return hostPart(first) != "" && hostPart(first) == hostPart(dev.IPv4)
}

// DeviceAddress is the tunnel address to store for an exit using dev's key.
func DeviceAddress(dev AccountDevice) string {
	var parts []string
	for _, a := range []string{dev.IPv4, dev.IPv6} {
		if a = strings.TrimSpace(a); a != "" {
			parts = append(parts, a)
		}
	}
	return strings.Join(parts, ",")
}

func hostPart(addr string) string {
	if i := strings.Index(addr, "/"); i >= 0 {
		addr = addr[:i]
	}
	return strings.TrimSpace(addr)
}
