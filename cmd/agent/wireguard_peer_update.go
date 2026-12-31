package main

import (
	"fmt"
	"net"
	"net/netip"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// wireguardPeerValues are the settings of a peer that can change while the
// peer stays on the interface. A nil field is left as it is in the config.
type wireguardPeerValues struct {
	allowedIPs []string
	keepalive  *int
	endpoint   *string
}

// updateWireguardPeer changes the allowed addresses, keepalive and endpoint of
// a peer in its existing [Peer] section. Everything else in the section, the
// preshared key above all, stays untouched, and the other peers keep running.
func (w *WebSocketAgent) updateWireguardPeer(args map[string]interface{}) *CommandResult {
	ifaceName := getInterfaceNameFromArgs(args)
	pubKey, _ := args["public_key"].(string)
	obfuscated, _ := args["obfuscation_enabled"].(bool)
	fail := func(format string, a ...interface{}) *CommandResult {
		return &CommandResult{Success: false, Error: fmt.Sprintf(format, a...)}
	}

	if err := validatePeerPSKArgs(ifaceName, pubKey, ""); err != nil {
		return fail("%v", err)
	}
	values, err := parseWireguardPeerValues(args)
	if err != nil {
		return fail("%v", err)
	}

	variant := VariantFromObfuscationEnabled(obfuscated)
	path := variant.ConfigPath(ifaceName)
	defer lockInterfaceConf(ifaceName)()
	original, err := readConfigFile(path)
	if err != nil {
		return fail("failed to read config: %v", err)
	}
	updated, err := editPeerSectionInConf(original, pubKey, func(section []string) []string {
		return withPeerValues(section, values)
	})
	if err != nil {
		return fail("%v", err)
	}
	if err := applyPeerConfig(variant, ifaceName, path, original, updated); err != nil {
		return fail("%v", err)
	}
	logger.Info("Settings of peer %s... updated on %s", pubKey[:8], ifaceName)
	return &CommandResult{Success: true, Result: fmt.Sprintf("peer updated on %s", ifaceName)}
}

// applyPeerConfig writes a changed interface config, loads it into the running
// interface and routes the networks behind its peers. If one step fails, the
// original config is restored.
func applyPeerConfig(variant InterfaceVariant, ifaceName, path, original, updated string) error {
	if err := writeConfigFile(path, updated); err != nil {
		return fmt.Errorf("failed to write config: %v", err)
	}
	if err := syncVariantConfig(variant, ifaceName); err != nil {
		rollbackConfig(path, original)
		return fmt.Errorf("failed to sync config: %v", err)
	}
	if err := syncPeerRoutes(ifaceName, original, updated); err != nil {
		rollbackConfig(path, original)
		if syncErr := syncVariantConfig(variant, ifaceName); syncErr != nil {
			logger.Error("Failed to restore the running config of %s: %v", ifaceName, syncErr)
		}
		return err
	}
	return nil
}

func parseWireguardPeerValues(args map[string]interface{}) (wireguardPeerValues, error) {
	var v wireguardPeerValues
	if raw, ok := args["allowed_ips"].([]interface{}); ok {
		for _, item := range raw {
			s, _ := item.(string)
			p, err := netip.ParsePrefix(strings.TrimSpace(s))
			if err != nil {
				return v, fmt.Errorf("invalid allowed address %q", s)
			}
			v.allowedIPs = append(v.allowedIPs, p.String())
		}
		if len(v.allowedIPs) == 0 {
			return v, fmt.Errorf("allowed_ips cannot be empty")
		}
	}
	if raw, ok := args["persistent_keepalive"].(float64); ok {
		n := int(raw)
		if n < 0 || n > 65535 {
			return v, fmt.Errorf("invalid keepalive %d", n)
		}
		v.keepalive = &n
	}
	if raw, ok := args["endpoint"].(string); ok {
		raw = strings.TrimSpace(raw)
		if raw != "" {
			if host, port, err := net.SplitHostPort(raw); err != nil || host == "" || port == "" || strings.ContainsAny(raw, " \t\r\n#") {
				return v, fmt.Errorf("invalid endpoint %q", raw)
			}
		}
		v.endpoint = &raw
	}
	return v, nil
}

// withPeerValues replaces the given values in a [Peer] section.
func withPeerValues(section []string, v wireguardPeerValues) []string {
	replaced := map[string]bool{
		"allowedips":          v.allowedIPs != nil,
		"persistentkeepalive": v.keepalive != nil,
		"endpoint":            v.endpoint != nil,
	}
	out := make([]string, 0, len(section)+3)
	for _, line := range section {
		k, _ := confKeyValue(line)
		if replaced[k] {
			continue
		}
		out = append(out, line)
		if k != "publickey" {
			continue
		}
		if v.allowedIPs != nil {
			out = append(out, "AllowedIPs = "+strings.Join(v.allowedIPs, ", "))
		}
		if v.endpoint != nil && *v.endpoint != "" {
			out = append(out, "Endpoint = "+*v.endpoint)
		}
		if v.keepalive != nil && *v.keepalive > 0 {
			out = append(out, fmt.Sprintf("PersistentKeepalive = %d", *v.keepalive))
		}
	}
	return out
}

// peerRoutes returns the networks that need a kernel route to the interface:
// what wg-quick would route when it starts the interface. "wg syncconf" only
// changes the interface itself, so without these routes a network behind a
// peer became reachable only after the next restart. An interface with
// "Table = off" (or its own table) manages its routes itself.
func peerRoutes(conf string) []netip.Prefix {
	var own, routes []netip.Prefix
	seen := map[netip.Prefix]bool{}
	for _, line := range strings.Split(conf, "\n") {
		k, v := confKeyValue(line)
		switch k {
		case "table":
			if !strings.EqualFold(v, "auto") {
				return nil
			}
		case "address", "allowedips":
			for _, item := range strings.Split(v, ",") {
				p, err := netip.ParsePrefix(strings.TrimSpace(item))
				if err != nil {
					continue
				}
				if k == "address" {
					own = append(own, p.Masked())
				} else if p = p.Masked(); p.Bits() > 0 && !seen[p] {
					seen[p] = true
					routes = append(routes, p)
				}
			}
		}
	}
	out := routes[:0]
	for _, r := range routes {
		if !coveredByAny(r, own) {
			out = append(out, r)
		}
	}
	return out
}

func coveredByAny(p netip.Prefix, nets []netip.Prefix) bool {
	for _, n := range nets {
		if n.Bits() <= p.Bits() && n.Contains(p.Addr()) {
			return true
		}
	}
	return false
}

// syncPeerRoutes brings the kernel routes from the old config to the new one.
// A network that is already routed elsewhere on this host is an error: taking
// it over would cut the site off from that network.
func syncPeerRoutes(ifaceName, oldConf, newConf string) error {
	before, after := peerRoutes(oldConf), peerRoutes(newConf)
	var added []netip.Prefix
	for _, p := range missingIn(after, before) {
		if out, err := ipRoute(p, "show", "exact", p.String(), "dev", ifaceName); err == nil && out != "" {
			continue
		}
		if out, err := ipRoute(p, "add", p.String(), "dev", ifaceName); err != nil {
			for _, a := range added {
				_, _ = ipRoute(a, "del", a.String(), "dev", ifaceName)
			}
			if strings.Contains(out, "File exists") {
				return fmt.Errorf("network %s is already routed elsewhere on this site", p)
			}
			return fmt.Errorf("network %s could not be routed: %s", p, out)
		}
		added = append(added, p)
	}
	for _, p := range missingIn(before, after) {
		// Fails when the route is not there, which is what is wanted.
		_, _ = ipRoute(p, "del", p.String(), "dev", ifaceName)
	}
	return nil
}

// missingIn returns the entries of a that are not in b.
func missingIn(a, b []netip.Prefix) []netip.Prefix {
	have := map[netip.Prefix]bool{}
	for _, p := range b {
		have[p] = true
	}
	var out []netip.Prefix
	for _, p := range a {
		if !have[p] {
			out = append(out, p)
		}
	}
	return out
}

func ipRoute(p netip.Prefix, args ...string) (string, error) {
	family := "-4"
	if p.Addr().Is6() {
		family = "-6"
	}
	out, err := execCommand("ip", append([]string{family, "route"}, args...)...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
