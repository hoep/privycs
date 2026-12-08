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
	"fmt"
	"math"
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
	// Location of the server's city, when the provider publishes it.
	HasLocation bool
	Latitude    float64
	Longitude   float64
	CityName    string
	// Weight is the provider's own preference (higher = preferred); 0 = unknown.
	Weight int
	// Notices are the provider's current status messages for this server
	// (maintenance, degraded, ...).
	Notices []string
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
	// Replacement is an active server for a gone or inactive one: in the same
	// city when possible, otherwise the nearest city with a free server.
	Replacement string
	// ReplacementCity and ReplacementDistanceKm describe a replacement in
	// another city (empty / 0 when it is in the exit's own city).
	ReplacementCity       string
	ReplacementDistanceKm int
	// Notices are the provider's status messages for the exit's server.
	Notices []string
}

// Note returns the human-readable detail stored with a finding.
func (f Finding) Note() string {
	var parts []string
	switch f.Status {
	case StatusServerGone, StatusServerInactive:
		switch {
		case f.Replacement == "":
			parts = append(parts, "no active server in the same city or nearby")
		case f.ReplacementCity != "":
			parts = append(parts, fmt.Sprintf("no active server in the same city; nearest: %s (%s, %d km)",
				f.Replacement, f.ReplacementCity, f.ReplacementDistanceKm))
		default:
			parts = append(parts, "suggested replacement: "+f.Replacement)
		}
	}
	if len(f.Notices) > 0 {
		parts = append(parts, "provider notice: "+strings.Join(f.Notices, "; "))
	}
	return strings.Join(parts, " | ")
}

// Evaluate matches each exit to the catalog by server public key. For a gone or
// inactive server it suggests an active server that no exit in exits already
// uses: in the same city (highest provider weight first), otherwise in the
// nearest city that has one. Suggestions are not repeated within one call.
func Evaluate(exits []Exit, relays []Relay) []Finding {
	byKey := make(map[string]Relay, len(relays))
	byCity := map[string][]Relay{}
	cityLoc := map[string]Relay{} // any relay of a city, for its coordinates
	var active []Relay
	for _, r := range relays {
		byKey[r.PublicKey] = r
		key := r.Country + "-" + r.City
		if r.HasLocation {
			cityLoc[key] = r
		}
		if r.Active {
			byCity[key] = append(byCity[key], r)
			active = append(active, r)
		}
	}
	for k := range byCity {
		sortByPreference(byCity[k])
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
		if known {
			f.Notices = r.Notices
		}
		if f.Status == StatusServerGone || f.Status == StatusServerInactive {
			country, city := locationOf(e, r, known)
			if cand, ok := firstUnused(byCity[country+"-"+city], used); ok {
				f.Replacement = cand.Hostname
				used[cand.PublicKey] = true
			} else if origin, ok := cityLoc[country+"-"+city]; ok {
				if cand, km, ok := nearestUnused(origin, active, used); ok {
					f.Replacement, f.ReplacementCity, f.ReplacementDistanceKm = cand.Hostname, cityLabel(cand), km
					used[cand.PublicKey] = true
				}
			}
		}
		findings = append(findings, f)
	}
	return findings
}

// sortByPreference orders servers by provider weight (desc), then hostname.
func sortByPreference(rs []Relay) {
	sort.Slice(rs, func(i, j int) bool {
		if rs[i].Weight != rs[j].Weight {
			return rs[i].Weight > rs[j].Weight
		}
		return rs[i].Hostname < rs[j].Hostname
	})
}

func firstUnused(rs []Relay, used map[string]bool) (Relay, bool) {
	for _, r := range rs {
		if !used[r.PublicKey] {
			return r, true
		}
	}
	return Relay{}, false
}

// nearestUnused returns the unused active server closest to origin's city
// (ties: provider weight, then hostname) and the distance in km.
func nearestUnused(origin Relay, active []Relay, used map[string]bool) (Relay, int, bool) {
	var best Relay
	bestKm := math.MaxFloat64
	found := false
	for _, r := range active {
		if used[r.PublicKey] || !r.HasLocation || (r.Country == origin.Country && r.City == origin.City) {
			continue
		}
		km := distanceKm(origin.Latitude, origin.Longitude, r.Latitude, r.Longitude)
		better := km < bestKm-0.5 ||
			(math.Abs(km-bestKm) <= 0.5 && (r.Weight > best.Weight || (r.Weight == best.Weight && r.Hostname < best.Hostname)))
		if !found || better {
			best, bestKm, found = r, km, true
		}
	}
	return best, int(math.Round(bestKm)), found
}

// distanceKm is the great-circle distance between two coordinates.
func distanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0
	rad := math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusKm * math.Asin(math.Min(1, math.Sqrt(a)))
}

func cityLabel(r Relay) string {
	if r.CityName != "" {
		return r.CityName
	}
	return strings.ToUpper(r.Country) + "-" + strings.ToUpper(r.City)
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
