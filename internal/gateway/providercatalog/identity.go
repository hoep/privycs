package providercatalog

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Exit identity: which server does an exit's traffic really leave from?
//
// A provider may run a "where do I come from" service. The agent fetches it
// THROUGH an exit's tunnel; the answer names the egress server, its country and
// whether the egress address is on a blocklist. A healthy handshake does not
// prove any of that: an exit can work but leave via another server or carry an
// address that sites refuse.

// Identity statuses (stored in wireguard_peers.catalog_status).
const (
	StatusIdentityMismatch = "identity_mismatch" // traffic leaves via another server / not the provider
	StatusExitIPListed     = "exit_ip_listed"    // egress address is on a blocklist
)

// Identity is the parsed answer of a provider's identity service.
type Identity struct {
	ProviderExit   bool   // the egress address belongs to the provider
	ServerHostname string // provider server the traffic leaves from
	IP             string
	Country        string
	City           string
	Blacklisted    bool
	Lists          []string // names of the blocklists that list the address
}

// IdentityChecker is implemented by catalogs whose provider runs an identity
// service. Catalogs without one simply do not implement it.
type IdentityChecker interface {
	IdentityCheckURL() string
	ParseIdentity(body []byte) (Identity, error)
}

// CheckIdentity compares an exit's identity answer with the server the exit is
// configured for. It returns StatusOK and an empty note when all is well.
func CheckIdentity(expectedHostname string, id Identity) (status, note string) {
	switch {
	case !id.ProviderExit:
		return StatusIdentityMismatch, fmt.Sprintf("traffic does not leave via a provider server (egress %s, %s)", orDash(id.IP), orDash(id.Country))
	case expectedHostname != "" && !strings.EqualFold(id.ServerHostname, expectedHostname):
		return StatusIdentityMismatch, fmt.Sprintf("traffic leaves via %s instead of %s", orDash(id.ServerHostname), expectedHostname)
	case id.Blacklisted:
		lists := ""
		if len(id.Lists) > 0 {
			lists = " (" + strings.Join(id.Lists, ", ") + ")"
		}
		return StatusExitIPListed, fmt.Sprintf("egress address %s is on a blocklist%s", orDash(id.IP), lists)
	}
	return StatusOK, ""
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// MullvadIdentityURL is Mullvad's connection check. It needs no account.
const MullvadIdentityURL = "https://am.i.mullvad.net/json"

// IdentityCheckURL implements IdentityChecker.
func (m *MullvadCatalog) IdentityCheckURL() string { return MullvadIdentityURL }

// ParseIdentity implements IdentityChecker for am.i.mullvad.net/json.
func (m *MullvadCatalog) ParseIdentity(body []byte) (Identity, error) {
	var raw struct {
		IP          string `json:"ip"`
		Country     string `json:"country"`
		City        string `json:"city"`
		ExitIP      bool   `json:"mullvad_exit_ip"`
		Hostname    string `json:"mullvad_exit_ip_hostname"`
		Blacklisted struct {
			Blacklisted bool `json:"blacklisted"`
			Results     []struct {
				Name        string `json:"name"`
				Blacklisted bool   `json:"blacklisted"`
			} `json:"results"`
		} `json:"blacklisted"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return Identity{}, fmt.Errorf("mullvad identity: %w", err)
	}
	if raw.IP == "" {
		return Identity{}, fmt.Errorf("mullvad identity: no address in answer")
	}
	id := Identity{ProviderExit: raw.ExitIP, ServerHostname: raw.Hostname, IP: raw.IP,
		Country: raw.Country, City: raw.City, Blacklisted: raw.Blacklisted.Blacklisted}
	for _, r := range raw.Blacklisted.Results {
		if r.Blacklisted && r.Name != "" {
			id.Lists = append(id.Lists, r.Name)
		}
	}
	return id, nil
}
