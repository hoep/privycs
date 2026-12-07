package providercatalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// MullvadRelayListURL is Mullvad's public WireGuard server list. It needs no
// account; nothing about the installation is sent.
const MullvadRelayListURL = "https://api.mullvad.net/www/relays/wireguard/"

// mullvadMaxConnectionsPerKey: observed 2026-12-07 -- a device key used on more
// than 16 servers at once is rejected in waves, at most 16 stay stable.
const mullvadMaxConnectionsPerKey = 16

// maxCatalogBytes caps the downloaded list (the real one is ~400 KB).
const maxCatalogBytes = 10 << 20

// MullvadCatalog fetches Mullvad's public WireGuard server list.
type MullvadCatalog struct {
	URL    string
	Client *http.Client
}

func init() { register(NewMullvadCatalog()) }

// NewMullvadCatalog returns the catalog with the public URL and a 30s timeout.
func NewMullvadCatalog() *MullvadCatalog {
	return &MullvadCatalog{URL: MullvadRelayListURL, Client: &http.Client{Timeout: 30 * time.Second}}
}

// Name implements Catalog.
func (m *MullvadCatalog) Name() string { return "mullvad" }

// DefaultMaxConnectionsPerKey implements Catalog.
func (m *MullvadCatalog) DefaultMaxConnectionsPerKey() int { return mullvadMaxConnectionsPerKey }

type mullvadRelay struct {
	Hostname    string `json:"hostname"`
	CountryCode string `json:"country_code"`
	CityCode    string `json:"city_code"`
	Active      bool   `json:"active"`
	IPv4AddrIn  string `json:"ipv4_addr_in"`
	PubKey      string `json:"pubkey"`
	Type        string `json:"type"`
}

// Fetch implements Catalog.
func (m *MullvadCatalog) Fetch(ctx context.Context) ([]Relay, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := m.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mullvad catalog: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mullvad catalog: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogBytes+1))
	if err != nil {
		return nil, fmt.Errorf("mullvad catalog: %w", err)
	}
	if len(body) > maxCatalogBytes {
		return nil, fmt.Errorf("mullvad catalog: response larger than %d bytes", maxCatalogBytes)
	}
	return parseMullvadRelays(body)
}

func parseMullvadRelays(body []byte) ([]Relay, error) {
	var raw []mullvadRelay
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("mullvad catalog: %w", err)
	}
	relays := make([]Relay, 0, len(raw))
	for _, r := range raw {
		if r.PubKey == "" || (r.Type != "" && r.Type != "wireguard") {
			continue
		}
		relays = append(relays, Relay{
			Hostname:  r.Hostname,
			PublicKey: r.PubKey,
			IPv4:      r.IPv4AddrIn,
			Country:   strings.ToLower(r.CountryCode),
			City:      strings.ToLower(r.CityCode),
			Active:    r.Active,
		})
	}
	if len(relays) == 0 {
		// An empty list would mark every exit "server gone": refuse it.
		return nil, fmt.Errorf("mullvad catalog: no WireGuard servers in response")
	}
	return relays, nil
}
