package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/netip"
	"strings"
	"time"
)

// wgPeerTunnel is the part of a WireGuard peer that also exists on its site.
type wgPeerTunnel struct {
	peerID, interfaceID int
	peerName, namespace string
	interfaceName       string
	interfaceAddress    string
	role                string
	agentID             string
	obfuscated          bool
	publicKey           string
	presharedKeyEnc     string
	allowedIPs          []string
	peerNetworks        string
	serverNetworks      string
	keepalive           int
	endpoint            string
	wgInterfaceIP       string
	userID              sql.NullString
	inConfig            bool
	expiresAt           sql.NullTime
	ownerDisabled       bool // its user is deactivated
}

func loadWGPeerTunnel(ctx context.Context, db *sql.DB, peerID int) (wgPeerTunnel, error) {
	t := wgPeerTunnel{peerID: peerID}
	var allowed string
	err := db.QueryRowContext(ctx, `
		SELECT p.interface_id, COALESCE(p.peer_name, ''), COALESCE(p.network_namespace, ''), i.interface_name, COALESCE(i.address, ''), COALESCE(i.interface_role, ''),
		       COALESCE(i.agent_id, ''), COALESCE(i.obfuscation_enabled, false), p.public_key,
		       COALESCE(p.preshared_key_encrypted, ''), COALESCE(p.allowed_ips, ''), COALESCE(p.peer_networks, ''),
		       COALESCE(p.server_networks, ''), COALESCE(p.persistent_keepalive, 0), COALESCE(p.endpoint, ''),
		       COALESCE(p.wg_interface_ip, ''), p.user_id, COALESCE(p.in_config_file, false), p.expires_at,
		       EXISTS (SELECT 1 FROM users o WHERE o.id = p.user_id AND o.id <> 'system' AND o.is_active = false)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1`, peerID).Scan(
		&t.interfaceID, &t.peerName, &t.namespace, &t.interfaceName, &t.interfaceAddress, &t.role, &t.agentID, &t.obfuscated, &t.publicKey,
		&t.presharedKeyEnc, &allowed, &t.peerNetworks, &t.serverNetworks, &t.keepalive, &t.endpoint,
		&t.wgInterfaceIP, &t.userID, &t.inConfig, &t.expiresAt, &t.ownerDisabled)
	t.allowedIPs = splitCommaList(allowed)
	return t, err
}

func (t wgPeerTunnel) isExit() bool { return t.role == "overlay_providers" }

func splitCommaList(s string) []string {
	var out []string
	for _, v := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' }) {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// isWGHostEntry reports whether an AllowedIPs entry is a single address (the
// peer's own tunnel address) rather than a network behind the peer.
func isWGHostEntry(entry string) bool {
	_, bits, ok := strings.Cut(entry, "/")
	return !ok || bits == "32" || bits == "128" && strings.Contains(entry, ":")
}

func parseWGPrefix(s string) (netip.Prefix, error) {
	if !strings.Contains(s, "/") {
		a, err := netip.ParseAddr(s)
		if err != nil {
			return netip.Prefix{}, err
		}
		return netip.PrefixFrom(a, a.BitLen()), nil
	}
	return netip.ParsePrefix(s)
}

// wgInterfaceNetworks returns the interface's addresses with their networks.
func wgInterfaceNetworks(address string) []netip.Prefix {
	var out []netip.Prefix
	for _, a := range splitCommaList(address) {
		if p, err := parseWGPrefix(a); err == nil {
			out = append(out, p)
		}
	}
	return out
}

func wgNetworksContain(nets []netip.Prefix, a netip.Addr) bool {
	for _, n := range nets {
		if n.Masked().Contains(a) {
			return true
		}
	}
	return false
}

// normalizeWGPeerHosts checks a peer's own tunnel addresses: each must be one
// address, on a client interface inside the interface's network, and not the
// interface's own address. A peer on a routing interface is a router and may
// bring an address of its own.
func normalizeWGPeerHosts(hosts []string, interfaceAddress, role string) ([]string, error) {
	nets := wgInterfaceNetworks(interfaceAddress)
	out := make([]string, 0, len(hosts))
	for _, h := range hosts {
		p, err := parseWGPrefix(strings.TrimSpace(h))
		if err != nil {
			return nil, fmt.Errorf("%q is not a valid address", h)
		}
		if !p.IsSingleIP() {
			return nil, fmt.Errorf("%s is a network; enter the peer's own address, for example %s/%d", h, p.Addr(), p.Addr().BitLen())
		}
		family := false
		for _, n := range nets {
			if n.Addr() == p.Addr() {
				return nil, fmt.Errorf("%s is the interface's own address", p.Addr())
			}
			family = family || n.Addr().Is4() == p.Addr().Is4()
		}
		if family && !wgNetworksContain(nets, p.Addr()) && role != "routing" {
			return nil, fmt.Errorf("%s is not in the interface's network (%s)", p.Addr(), interfaceAddress)
		}
		out = append(out, p.String())
	}
	return out, nil
}

// normalizeWGPeerNetworks checks the networks behind a peer.
func normalizeWGPeerNetworks(networks, interfaceAddress string) ([]string, error) {
	var out []string
	for _, s := range splitCommaList(networks) {
		p, err := parseWGPrefix(s)
		if err != nil {
			return nil, fmt.Errorf("networks behind the peer: %q is not a valid network", s)
		}
		p = p.Masked()
		if p.Bits() == 0 {
			return nil, fmt.Errorf("networks behind the peer: %s would send all traffic of the site to this peer", p)
		}
		for _, n := range wgInterfaceNetworks(interfaceAddress) {
			if n.Masked().Overlaps(p) {
				return nil, fmt.Errorf("networks behind the peer: %s overlaps the interface's own network", p)
			}
		}
		out = append(out, p.String())
	}
	return out, nil
}

// wgAllowedIPOwner returns the name of another peer on the interface that
// already has one of the entries. WireGuard gives an address to one peer only
// and takes it away from the previous one without a word.
func wgAllowedIPOwner(ctx context.Context, db *sql.DB, interfaceID, exceptPeerID int, entries []string) (entry, owner string, err error) {
	wanted := map[string]bool{}
	for _, e := range entries {
		if p, perr := parseWGPrefix(e); perr == nil {
			wanted[p.Masked().String()] = true
		}
	}
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(NULLIF(peer_name, ''), 'peer ' || id), COALESCE(allowed_ips, '')
		FROM wireguard_peers WHERE interface_id = $1 AND id <> $2`, interfaceID, exceptPeerID)
	err = readRows(rows, err, func() error {
		var name, allowed string
		if err := rows.Scan(&name, &allowed); err != nil {
			return err
		}
		for _, e := range splitCommaList(allowed) {
			if p, perr := parseWGPrefix(e); perr == nil && owner == "" && wanted[p.Masked().String()] {
				entry, owner = p.String(), name
			}
		}
		return nil
	})
	return entry, owner, err
}

// wgPeerInputError is a problem with what the operator entered.
type wgPeerInputError struct{ error }

func checkWGPeerEntriesFree(ctx context.Context, db *sql.DB, interfaceID, exceptPeerID int, entries []string) error {
	entry, owner, err := wgAllowedIPOwner(ctx, db, interfaceID, exceptPeerID, entries)
	if err != nil {
		return err
	}
	if owner != "" {
		return wgPeerInputError{fmt.Errorf("%s is already used by %s", entry, owner)}
	}
	return nil
}

// planWGPeerAllowedIPs works out a peer's AllowedIPs after an edit. addresses
// are the entries sent by the console (empty: keep the stored addresses),
// networks the networks behind the peer (nil: keep). Only what changed is
// checked, so an older entry never blocks an unrelated edit.
func planWGPeerAllowedIPs(ctx context.Context, db *sql.DB, cur wgPeerTunnel, addresses []string, networks *string) (allowed []string, peerNetworks string, err error) {
	oldNetworks := splitCommaList(cur.peerNetworks)
	behind := commonWGEntries(cur.allowedIPs, oldNetworks)
	hosts, extra := splitWGEntries(withoutWGEntries(cur.allowedIPs, oldNetworks))

	sentHosts, sentNets := splitWGEntries(withoutWGEntries(addresses, oldNetworks))
	if len(sentHosts) > 0 && !sameWGEntries(sentHosts, hosts) {
		if hosts, err = normalizeWGPeerHosts(sentHosts, cur.interfaceAddress, cur.role); err != nil {
			return nil, "", wgPeerInputError{err}
		}
		if err = checkWGPeerEntriesFree(ctx, db, cur.interfaceID, cur.peerID, hosts); err != nil {
			return nil, "", err
		}
	}

	peerNetworks = cur.peerNetworks
	if networks != nil {
		wanted, werr := normalizeWGPeerNetworks(*networks, cur.interfaceAddress)
		if werr != nil {
			werr = wgPeerInputError{werr}
		} else if len(wanted) > 0 {
			werr = checkWGPeerEntriesFree(ctx, db, cur.interfaceID, cur.peerID, wanted)
		}
		if werr == nil {
			behind, peerNetworks = wanted, strings.Join(wanted, ", ")
		} else if !sameWGEntries(splitCommaList(*networks), oldNetworks) {
			return nil, "", werr
		}
	}

	allowed = append(allowed, hosts...)
	for _, more := range [][]string{extra, sentNets, behind} {
		allowed = append(allowed, withoutWGEntries(more, allowed)...)
	}
	return allowed, peerNetworks, nil
}

// commonWGEntries returns the entries of a that are also in b.
func commonWGEntries(a, b []string) []string {
	return withoutWGEntries(a, withoutWGEntries(a, b))
}

func splitWGEntries(entries []string) (hosts, nets []string) {
	for _, e := range entries {
		if e = strings.TrimSpace(e); e == "" {
			continue
		}
		if isWGHostEntry(e) {
			hosts = append(hosts, e)
		} else {
			nets = append(nets, e)
		}
	}
	return hosts, nets
}

// wgEntryKey makes different spellings of the same entry comparable.
func wgEntryKey(e string) string {
	if p, err := parseWGPrefix(strings.TrimSpace(e)); err == nil {
		return p.Masked().String()
	}
	return strings.TrimSpace(e)
}

func withoutWGEntries(entries, remove []string) []string {
	drop := map[string]bool{}
	for _, e := range remove {
		drop[wgEntryKey(e)] = true
	}
	var out []string
	for _, e := range entries {
		if !drop[wgEntryKey(e)] {
			out = append(out, e)
		}
	}
	return out
}

func sameWGEntries(a, b []string) bool {
	return len(withoutWGEntries(a, b)) == 0 && len(withoutWGEntries(b, a)) == 0
}

// planWGPeerUpdate returns the peer as it is to be after an edit. An exit keeps
// its addresses: they come from the provider's config.
func planWGPeerUpdate(ctx context.Context, db *sql.DB, cur wgPeerTunnel, addresses []string, networks *string, keepalive *int, endpoint *string) (wgPeerTunnel, error) {
	next := cur
	if keepalive != nil {
		next.keepalive = *keepalive
	}
	if endpoint != nil {
		next.endpoint = strings.TrimSpace(*endpoint)
	}
	if cur.isExit() {
		if networks != nil {
			next.peerNetworks = *networks
		}
		return next, nil
	}
	allowed, peerNetworks, err := planWGPeerAllowedIPs(ctx, db, cur, addresses, networks)
	if err != nil {
		return next, err
	}
	next.peerNetworks = peerNetworks
	if !sameWGEntries(allowed, cur.allowedIPs) {
		next.allowedIPs = allowed
		if hosts, _ := splitWGEntries(allowed); cur.wgInterfaceIP != "" && len(hosts) > 0 {
			next.wgInterfaceIP = hosts[0]
		}
	}
	return next, nil
}

// changeWGPeerOnSite brings a changed client or router peer to its site and
// reports whether the site was asked. A peer whose access has ended (expired, user
// deactivated) stays off the interface until its access is valid again.
func (g *Gateway) changeWGPeerOnSite(cur, next wgPeerTunnel) (bool, error) {
	if cur.isExit() || len(next.allowedIPs) == 0 {
		return false, nil
	}
	changed := next.keepalive != cur.keepalive || next.endpoint != cur.endpoint || !sameWGEntries(next.allowedIPs, cur.allowedIPs)
	if !cur.inConfig {
		if next.ownerDisabled || next.expiresAt.Valid && next.expiresAt.Time.Before(time.Now()) {
			return false, nil
		}
		changed = changed || next.expiresAt != cur.expiresAt
	}
	if !changed {
		return false, nil
	}
	var endpoint *string
	if next.endpoint != cur.endpoint {
		endpoint = &next.endpoint
	}
	return true, g.applyWGPeerToSite(cur, next.allowedIPs, next.keepalive, endpoint)
}

// wgPeerSiteTimeout is how long a peer change waits for the site.
const wgPeerSiteTimeout = 20 * time.Second

// applyWGPeerToSite puts changed peer settings on the site. The site edits the
// peer's existing section, so its preshared key stays as it is. A peer that is
// not on the interface (it expired, or the site refused it when it was
// created) is added again with all its settings.
func (g *Gateway) applyWGPeerToSite(t wgPeerTunnel, allowed []string, keepalive int, endpoint *string) error {
	if t.inConfig {
		args := map[string]interface{}{
			"interface":            t.interfaceName,
			"public_key":           t.publicKey,
			"allowed_ips":          allowed,
			"persistent_keepalive": keepalive,
			"obfuscation_enabled":  t.obfuscated,
		}
		if endpoint != nil {
			args["endpoint"] = *endpoint
		}
		_, err := g.SendCommandAndWait(t.agentID, "update_wireguard_peer", args, wgPeerSiteTimeout)
		return err
	}

	args := map[string]interface{}{
		"interface_name":       t.interfaceName,
		"public_key":           t.publicKey,
		"wg_interface_ip":      strings.Join(allowed, ","),
		"allowed_ips":          allowed,
		"persistent_keepalive": keepalive,
		"obfuscation_enabled":  t.obfuscated,
	}
	if t.presharedKeyEnc != "" {
		psk, err := g.agentKeyManager.decryptSecretStrict(t.agentID, t.presharedKeyEnc)
		if err != nil {
			return fmt.Errorf("the peer's preshared key cannot be read: %w", err)
		}
		args["preshared_key"] = psk
	}
	if endpoint != nil && *endpoint != "" {
		args["endpoint"] = *endpoint
	} else if endpoint == nil && t.role == "routing" && t.endpoint != "" {
		args["endpoint"] = t.endpoint
	}
	_, err := g.SendCommandAndWait(t.agentID, "peer.add", args, wgPeerSiteTimeout)
	return err
}
