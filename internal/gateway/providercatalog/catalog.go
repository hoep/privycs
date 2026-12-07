// Package providercatalog compares a VPN provider's public server list with the
// overlay exits that use that provider.
//
// A commercial provider (Mullvad, ...) moves servers to new addresses,
// deactivates them or removes them. An exit pinned to an old address then stops
// working although nothing changed on our side. A catalog fetches the
// provider's public server list; Evaluate matches every exit to a server by the
// server's WireGuard PUBLIC KEY (its stable identity, unlike names or addresses)
// and says what changed.
package providercatalog

import (
	"context"
	"net"
	"sort"
	"strings"
)

// Relay is one server of a provider's public server list.
type Relay struct {
	Hostname  string
	PublicKey string // WireGuard public key of the server
	IPv4      string // address clients connect to
	Country   string // ISO code, lower case
	City      string // provider city code, lower case
	Active    bool
}

// Catalog fetches a provider's current server list.
type Catalog interface {
	// Name is the value stored in wireguard_interfaces.provider_catalog.
	Name() string
	// DefaultMaxConnectionsPerKey is the provider's known limit of simultaneous
	// server connections per device key (0 = unknown).
	DefaultMaxConnectionsPerKey() int
	Fetch(ctx context.Context) ([]Relay, error)
}

// registry holds the known catalogs by name.
var registry = map[string]Catalog{}

func register(c Catalog) { registry[c.Name()] = c }

// Get returns the catalog for a provider_catalog value ("" or unknown -> nil).
func Get(name string) Catalog { return registry[strings.ToLower(strings.TrimSpace(name))] }

// Names lists the registered catalog names, sorted.
func Names() []string {
	out := make([]string, 0, len(registry))
	for n := range registry {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Status of an exit against the catalog.
const (
	StatusOK              = "ok"               // server active, address current
	StatusEndpointChanged = "endpoint_changed" // same server, new address
	StatusServerInactive  = "server_inactive"  // server listed but deactivated
	StatusServerGone      = "server_gone"      // server no longer listed
)

// Exit is the part of an overlay exit the evaluation needs.
type Exit struct {
	ID        int
	Name      string
	PublicKey string // server public key (wireguard_peers.public_key)
	Endpoint  string // host:port as stored
}

// Finding is the evaluation of one exit.
type Finding struct {
	Exit        Exit
	Status      string
	NewEndpoint string // StatusEndpointChanged: the corrected host:port
	Replacement string // StatusServerGone/Inactive: an active server in the same city, if any
}

// Evaluate matches each exit to the catalog by server public key. For a gone or
// inactive server it suggests an active server of the same city that no exit in
// exits already uses (suggestions are not repeated within one call).
func Evaluate(exits []Exit, relays []Relay) []Finding {
	byKey := make(map[string]Relay, len(relays))
	byCity := map[string][]Relay{}
	for _, r := range relays {
		byKey[r.PublicKey] = r
		if r.Active {
			byCity[r.Country+"-"+r.City] = append(byCity[r.Country+"-"+r.City], r)
		}
	}
	for k := range byCity {
		sort.Slice(byCity[k], func(i, j int) bool { return byCity[k][i].Hostname < byCity[k][j].Hostname })
	}
	used := map[string]bool{}
	for _, e := range exits {
		used[e.PublicKey] = true
	}

	findings := make([]Finding, 0, len(exits))
	for _, e := range exits {
		r, known := byKey[e.PublicKey]
		f := Finding{Exit: e}
		switch {
		case !known:
			f.Status = StatusServerGone
		case !r.Active:
			f.Status = StatusServerInactive
		case endpointHost(e.Endpoint) != r.IPv4:
			f.Status = StatusEndpointChanged
			f.NewEndpoint = net.JoinHostPort(r.IPv4, endpointPort(e.Endpoint))
		default:
			f.Status = StatusOK
		}
		if f.Status == StatusServerGone || f.Status == StatusServerInactive {
			country, city := locationOf(e, r, known)
			for _, cand := range byCity[country+"-"+city] {
				if !used[cand.PublicKey] {
					f.Replacement = cand.Hostname
					used[cand.PublicKey] = true
					break
				}
			}
		}
		findings = append(findings, f)
	}
	return findings
}

// locationOf returns the country and city of an exit: from the catalog when the
// server is still listed, otherwise from the exit name (CC-CITY-...).
func locationOf(e Exit, r Relay, known bool) (string, string) {
	if known {
		return r.Country, r.City
	}
	parts := strings.Split(strings.ToLower(e.Name), "-")
	if len(parts) >= 2 {
		return parts[0], parts[1]
	}
	return "", ""
}

func endpointHost(endpoint string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(endpoint))
	if err != nil {
		return strings.TrimSpace(endpoint)
	}
	return host
}

func endpointPort(endpoint string) string {
	_, port, err := net.SplitHostPort(strings.TrimSpace(endpoint))
	if err != nil || port == "" {
		return "51820"
	}
	return port
}
