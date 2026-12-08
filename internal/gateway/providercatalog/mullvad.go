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

// MullvadRelayListURL is Mullvad's public server list as its apps use it: every
// server with its city, the city's coordinates and Mullvad's own weight. It
// needs no account; nothing about the installation is sent.
const MullvadRelayListURL = "https://api.mullvad.net/app/v1/relays"

// MullvadNoticeListURL is Mullvad's public website server list. Only its
// per-server status messages (maintenance, ...) are used; it is optional.
const MullvadNoticeListURL = "https://api.mullvad.net/www/relays/wireguard/"

// mullvadMaxConnectionsPerKey: observed 2026-12-07 -- a device key used on more
// than 16 servers at once is rejected in waves. The owner's hard limit is 15.
const mullvadMaxConnectionsPerKey = 15

// maxCatalogBytes caps a downloaded list (the real ones are well below 1 MB).
const maxCatalogBytes = 10 << 20

// MullvadCatalog fetches Mullvad's public WireGuard server list.
type MullvadCatalog struct {
	URL       string // server list (app format)
	NoticeURL string // status messages ("" = none)
	APIBase   string // account API ("" = MullvadAPIBase)
	Client    *http.Client
}

func init() { register(NewMullvadCatalog()) }

// NewMullvadCatalog returns the catalog with the public URLs and a 30s timeout.
func NewMullvadCatalog() *MullvadCatalog {
	return &MullvadCatalog{URL: MullvadRelayListURL, NoticeURL: MullvadNoticeListURL,
		Client: &http.Client{Timeout: 30 * time.Second}}
}

// Name implements Catalog.
func (m *MullvadCatalog) Name() string { return "mullvad" }

// DefaultMaxConnectionsPerKey implements Catalog.
func (m *MullvadCatalog) DefaultMaxConnectionsPerKey() int { return mullvadMaxConnectionsPerKey }

type mullvadAppList struct {
	Locations map[string]struct {
		City      string  `json:"city"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"locations"`
	Wireguard struct {
		Relays []struct {
			Hostname   string `json:"hostname"`
			Location   string `json:"location"` // "cc-city"
			Active     bool   `json:"active"`
			IPv4AddrIn string `json:"ipv4_addr_in"`
			PublicKey  string `json:"public_key"`
			Weight     int    `json:"weight"`
		} `json:"relays"`
	} `json:"wireguard"`
}

type mullvadNoticeRelay struct {
	Hostname       string            `json:"hostname"`
	StatusMessages []json.RawMessage `json:"status_messages"`
}

// Fetch implements Catalog. The status messages are best effort: when that list
// cannot be read the servers are returned without notices.
func (m *MullvadCatalog) Fetch(ctx context.Context) ([]Relay, error) {
	body, err := m.get(ctx, m.URL)
	if err != nil {
		return nil, err
	}
	relays, err := parseMullvadRelays(body)
	if err != nil {
		return nil, err
	}
	if m.NoticeURL != "" {
		if nb, err := m.get(ctx, m.NoticeURL); err == nil {
			applyMullvadNotices(relays, nb)
		}
	}
	return relays, nil
}

func (m *MullvadCatalog) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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
	return body, nil
}

func parseMullvadRelays(body []byte) ([]Relay, error) {
	var raw mullvadAppList
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("mullvad catalog: %w", err)
	}
	relays := make([]Relay, 0, len(raw.Wireguard.Relays))
	for _, r := range raw.Wireguard.Relays {
		if r.PublicKey == "" {
			continue
		}
		country, city, _ := strings.Cut(strings.ToLower(r.Location), "-")
		rel := Relay{
			Hostname:  r.Hostname,
			PublicKey: r.PublicKey,
			IPv4:      r.IPv4AddrIn,
			Country:   country,
			City:      city,
			Active:    r.Active,
			Weight:    r.Weight,
		}
		if loc, ok := raw.Locations[r.Location]; ok {
			rel.HasLocation, rel.Latitude, rel.Longitude, rel.CityName = true, loc.Latitude, loc.Longitude, loc.City
		}
		relays = append(relays, rel)
	}
	if len(relays) == 0 {
		// An empty list would mark every exit "server gone": refuse it.
		return nil, fmt.Errorf("mullvad catalog: no WireGuard servers in response")
	}
	return relays, nil
}

// applyMullvadNotices attaches the website list's status messages to the
// servers by hostname. A message is a string or an object with "message".
func applyMullvadNotices(relays []Relay, body []byte) {
	var raw []mullvadNoticeRelay
	if json.Unmarshal(body, &raw) != nil {
		return
	}
	notices := map[string][]string{}
	for _, r := range raw {
		for _, m := range r.StatusMessages {
			if text := noticeText(m); text != "" {
				notices[r.Hostname] = append(notices[r.Hostname], text)
			}
		}
	}
	for i := range relays {
		relays[i].Notices = notices[relays[i].Hostname]
	}
}

const maxNoticeLen = 300

func noticeText(m json.RawMessage) string {
	var text string
	if json.Unmarshal(m, &text) != nil {
		var obj struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(m, &obj) != nil {
			return ""
		}
		text = obj.Message
	}
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > maxNoticeLen {
		text = string(r[:maxNoticeLen])
	}
	return text
}
