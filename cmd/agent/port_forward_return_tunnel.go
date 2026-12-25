package main

import (
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// PRESERVE SOURCE IP: THE WAY BACK
// ============================================================================
//
// A published service whose target is at another site and that keeps the address
// of the visitor needs two things the site-to-site tunnel does not give:
//
//   - WireGuard drops a packet whose source is not in the allowed IPs of the
//     peer, and a visitor can have any address. Allowing any address there would
//     move the default route of the site.
//   - The target has to answer through the site the visitor came in at, not
//     through its own internet connection.
//
// So both sites get a GRE tunnel inside the site-to-site tunnel. Its outer
// addresses are those of the site-to-site tunnel, which are allowed. The site
// that publishes sends the visitors' packets into it; the site of the target
// marks the connections that came out of it and returns their answers into it.

const (
	pfTunnelDevicePrefix = "pfgre"
	pfTunnelTagPrefix    = portForwardCommentPrefix + "tunnel-"
	// pfTunnelInnerAddress is on both ends. The kernel drops everything that
	// arrives on an interface without an address when it checks the way back.
	pfTunnelInnerAddress = "169.254.244.1/32"
	// pfTunnelRulePriority comes before the rules for DNS and VPN clients.
	pfTunnelRulePriority = 90
	// pfTunnelAnswerPriority comes after the main table: these rules are only
	// for answers that have no other route.
	pfTunnelAnswerPriority = 33001
	// pfTunnelRulesVersion is part of the tag. A new number replaces the rules
	// of an older version.
	pfTunnelRulesVersion = 2
	// A connection carries the number of its tunnel in these bits of the mark.
	pfTunnelMarkMask = 0x7f000000
	pfTunnelMarkBase = 0x40000000
	pfTunnelMarkStep = 0x01000000
	pfTunnelMaxSlots = 62
)

// portForwardTunnel is the way between two sites. ID is the database id of the
// site-to-site interface on this side.
type portForwardTunnel struct {
	ID        int    `json:"id"`
	Interface string `json:"interface"`
	Local     string `json:"local"`
	Remote    string `json:"remote"`
}

func (t portForwardTunnel) device() string { return pfTunnelDevicePrefix + strconv.Itoa(t.ID) }
func (t portForwardTunnel) table() int     { return portForwardTableBase + t.ID }

func (t portForwardTunnel) validate() error {
	if t.ID <= 0 || t.ID > 9999999 {
		return fmt.Errorf("invalid tunnel id %d", t.ID)
	}
	if err := validateShellIdentifier(t.Interface); err != nil {
		return fmt.Errorf("invalid interface: %w", err)
	}
	for _, ip := range []string{t.Local, t.Remote} {
		if parsed := net.ParseIP(ip); parsed == nil || parsed.To4() == nil {
			return fmt.Errorf("the site-to-site tunnel needs an IPv4 address on both sides, got %q", ip)
		}
	}
	return nil
}

// portForwardReturn is a target at this site that another site publishes.
type portForwardReturn struct {
	ID       int               `json:"id"`
	Protocol string            `json:"protocol"`
	DestIP   string            `json:"dest_ip"`
	DestPort int               `json:"dest_port"`
	Tunnel   portForwardTunnel `json:"tunnel"`
}

func parsePortForwardReturns(raw interface{}) []portForwardReturn {
	data, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var returns []portForwardReturn
	if err := json.Unmarshal(data, &returns); err != nil {
		logger.Warning("Failed to read the return paths of port forwards: %v", err)
		return nil
	}
	return returns
}

// tunnelFor returns the tunnel to the site of a target, if there is one.
func (fw portForwardSpec) tunnelFor(dest string) (portForwardTunnel, bool) {
	if !fw.PreserveSource {
		return portForwardTunnel{}, false
	}
	tunnel, ok := fw.Tunnels[dest]
	return tunnel, ok
}

// applyPortForwardTunnels sets up the tunnels that the forwards need, and takes
// down those nobody needs any more. It returns why a tunnel could not be set up,
// by its id. The rules of the single forwards are not touched.
func (w *WebSocketAgent) applyPortForwardTunnels(desired []portForwardSpec, returns []portForwardReturn) map[int]error {
	tunnels := map[int]portForwardTunnel{}
	answering := map[int]bool{} // this site has the target
	for _, fw := range desired {
		if fw.PreserveSource {
			for _, tunnel := range fw.Tunnels {
				tunnels[tunnel.ID] = tunnel
			}
		}
	}
	for _, ret := range returns {
		tunnels[ret.Tunnel.ID] = ret.Tunnel
		answering[ret.Tunnel.ID] = true
	}

	failed := map[int]error{}
	ids := make([]int, 0, len(tunnels))
	for id := range tunnels {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	tags := map[string]bool{}
	rules := map[string]bool{}
	answers := map[string]bool{}
	slot := 0
	for _, id := range ids {
		tunnel := tunnels[id]
		if err := tunnel.validate(); err != nil {
			failed[id] = err
			continue
		}
		mark, ownSlot := "", 0
		if answering[id] {
			slot++
			if slot > pfTunnelMaxSlots {
				failed[id] = fmt.Errorf("more than %d sites publish services of this site", pfTunnelMaxSlots)
				continue
			}
			ownSlot = slot
			mark = fmt.Sprintf("0x%x/0x%x", pfTunnelMarkBase+slot*pfTunnelMarkStep, pfTunnelMarkMask)
			rules[fmt.Sprintf("from all fwmark %s lookup %d", mark, tunnel.table())] = true
		}
		// The tag says everything the rules depend on, so changed rules are found.
		tag := fmt.Sprintf("%s%d-%d-%s-%s-%s-v%d", pfTunnelTagPrefix, id, ownSlot, tunnel.Interface, tunnel.Local, tunnel.Remote, pfTunnelRulesVersion)
		tags[tag] = true
		if err := w.pfEnsureTunnel(tunnel); err != nil {
			failed[id] = err
			continue
		}
		if err := w.pfEnsureTunnelRules(tunnel, mark, tag); err != nil {
			failed[id] = err
		}
	}
	for _, fw := range desired {
		for _, dest := range fw.legs() {
			if tunnel, ok := fw.tunnelFor(dest); ok {
				if wan := w.detectWANInterface(isIPv6(dest)); wan != "" {
					rules[pfTunnelRouteRule(fw, dest, wan, tunnel)] = true
				}
			}
		}
	}

	for _, ret := range returns {
		if failed[ret.Tunnel.ID] == nil && validatePortForwardReturn(ret) == nil && isIPv6(ret.DestIP) && isLocalIP(ret.DestIP) {
			answers[pfTunnelAnswerRule(ret)] = true
		}
	}

	w.pfRemoveOtherTunnelRules(tags)
	w.pfReconcileTunnelIPRules(pfTunnelRulePriority, rules, failed)
	w.pfReconcileTunnelIPRules(pfTunnelAnswerPriority, answers, failed)
	w.pfRemoveOtherTunnels(tunnels)
	return failed
}

// pfTunnelRouteRule sends what visitors send to a target into the tunnel to its
// site. It is written the way "ip rule show" prints it.
func pfTunnelRouteRule(fw portForwardSpec, dest, wan string, tunnel portForwardTunnel) string {
	return fmt.Sprintf("from all to %s iif %s ipproto %s dport %d lookup %d",
		dest, wan, fw.Protocol, fw.DestPort, tunnel.table())
}

// pfTunnelAnswerRule gives the answers of a service on this host a route. A site
// without IPv6 internet has none to the visitor, and the kernel then drops the
// answer before the mark of the connection can lead it into the tunnel.
func pfTunnelAnswerRule(ret portForwardReturn) string {
	return fmt.Sprintf("from %s ipproto %s sport %d lookup %d", ret.DestIP, ret.Protocol, ret.DestPort, ret.Tunnel.table())
}

func (w *WebSocketAgent) pfEnsureTunnel(tunnel portForwardTunnel) error {
	dev := tunnel.device()
	run := func(name string, args ...string) error {
		out, err := execCommand(name, args...).CombinedOutput() // #nosec G204 -- device name from a number, addresses validated
		if err != nil && !strings.Contains(string(out), "File exists") {
			return fmt.Errorf("%s %s: %w (%s)", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	out, err := execCommand("ip", "-d", "link", "show", "dev", dev).CombinedOutput() // #nosec G204
	shown := " " + strings.Join(strings.Fields(string(out)), " ") + " "
	if err == nil && !(strings.Contains(shown, " remote "+tunnel.Remote+" ") && strings.Contains(shown, " local "+tunnel.Local+" ")) {
		if err := run("ip", "link", "del", dev); err != nil {
			return err
		}
		err = fmt.Errorf("replaced")
	}
	if err != nil {
		if err := run("ip", "link", "add", dev, "type", "gre", "local", tunnel.Local, "remote", tunnel.Remote, "key", "1", "ttl", "64"); err != nil {
			return err
		}
	}
	table := strconv.Itoa(tunnel.table())
	for _, step := range [][]string{
		{"ip", "addr", "replace", pfTunnelInnerAddress, "dev", dev, "scope", "link"},
		{"ip", "link", "set", dev, "up"},
		{"sysctl", "-q", "-w", "net.ipv4.conf." + dev + ".rp_filter=2"}, // visitors are reached through the internet connection
		{"ip", "route", "replace", "default", "dev", dev, "table", table},
	} {
		if err := run(step[0], step[1:]...); err != nil {
			return err
		}
	}
	// A host without IPv6 has no use for this one.
	if err := run("ip", "-6", "route", "replace", "default", "dev", dev, "table", table); err != nil {
		logger.Debug("No IPv6 in tunnel %s: %v", dev, err)
	}
	return nil
}

// pfEnsureTunnelRules lets the tunnel through the firewall. mark is empty at the
// site that publishes; the site of the target uses it to find the way back.
func (w *WebSocketAgent) pfEnsureTunnelRules(tunnel portForwardTunnel, mark, tag string) error {
	dev := tunnel.device()
	comment := []string{"-m", "comment", "--comment", tag}
	type rule struct {
		table, chain string
		first        bool
		spec         []string
	}
	if err := w.pfEnsureRuleAt("iptables", "filter", "INPUT", true, append([]string{
		"-i", tunnel.Interface, "-s", tunnel.Remote, "-d", tunnel.Local, "-p", "gre"}, append(comment, "-j", "ACCEPT")...)); err != nil {
		return err
	}
	mss := []string{"-p", "tcp", "-m", "tcp", "--tcp-flags", "SYN,RST", "SYN"}
	rules := []rule{
		{"mangle", "FORWARD", false, append(append([]string{"-o", dev}, mss...), append(comment, "-j", "TCPMSS", "--clamp-mss-to-pmtu")...)},
		{"mangle", "FORWARD", false, append(append([]string{"-i", dev}, mss...), append(comment, "-j", "TCPMSS", "--clamp-mss-to-pmtu")...)},
	}
	if mark != "" {
		mask := fmt.Sprintf("0x%x", pfTunnelMarkMask)
		// Only what goes back to the visitor. A message to the target, like
		// "packet too big", belongs to the same connection.
		restore := append(append([]string{"-m", "conntrack", "--ctdir", "REPLY", "-m", "connmark", "--mark", mark}, comment...),
			"-j", "CONNMARK", "--restore-mark", "--nfmask", mask, "--ctmask", mask)
		rules = append(rules,
			rule{"mangle", "PREROUTING", false, append(append([]string{"-i", dev}, comment...), "-j", "CONNMARK", "--set-xmark", mark)},
			rule{"mangle", "PREROUTING", false, append([]string{"!", "-i", dev}, restore...)},
			rule{"mangle", "OUTPUT", false, restore},
			// A masquerade rule for the LAN would hide the visitor after all.
			rule{"nat", "POSTROUTING", true, append(append([]string{"-m", "connmark", "--mark", mark}, comment...), "-j", "ACCEPT")},
		)
	}
	for _, r := range rules {
		if err := w.pfEnsureRuleAt("iptables", r.table, r.chain, r.first, r.spec); err != nil {
			return err
		}
		if err := w.pfEnsureRuleAt("ip6tables", r.table, r.chain, r.first, r.spec); err != nil {
			logger.Debug("No IPv6 rule for tunnel %s: %v", dev, err)
		}
	}
	return nil
}

// pfEnsureRuleAt adds a rule at the end or the start of a chain if it is absent.
func (w *WebSocketAgent) pfEnsureRuleAt(bin, table, chain string, first bool, spec []string) error {
	add := []string{"-t", table, "-A", chain}
	if first {
		if execCommand(bin, append([]string{"-t", table, "-C", chain}, spec...)...).Run() == nil { // #nosec G204 -- validated by the caller
			return nil
		}
		insert := append([]string{"-t", table, "-I", chain, "1"}, spec...)
		if out, err := execCommand(bin, insert...).CombinedOutput(); err != nil { // #nosec G204
			return fmt.Errorf("%s %s: %w (%s)", bin, strings.Join(insert, " "), err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	return w.pfEnsureRule(bin, append(add, spec...))
}

// pfTunnelChains are the chains that hold rules of a tunnel.
var pfTunnelChains = [][2]string{
	{"filter", "INPUT"}, {"mangle", "FORWARD"}, {"mangle", "PREROUTING"}, {"mangle", "OUTPUT"}, {"nat", "POSTROUTING"},
}

func (w *WebSocketAgent) pfRemoveOtherTunnelRules(keep map[string]bool) {
	for _, bin := range []string{"iptables", "ip6tables"} {
		for _, at := range pfTunnelChains {
			for _, line := range w.pfListChain(bin, at[0], at[1]) {
				start := strings.Index(line, pfTunnelTagPrefix)
				if start < 0 {
					continue
				}
				tag := strings.Trim(strings.Fields(line[start:])[0], `"`)
				if keep[tag] {
					continue
				}
				if args := pfSpecToDelete(at[0], line); args != nil {
					w.pfRunIgnoreMissing(bin, args)
				}
			}
		}
	}
}

// pfReconcileTunnelIPRules brings our routing rules in line with the wanted ones.
// Ours are those of the priority that lead to a table of ours.
func (w *WebSocketAgent) pfReconcileTunnelIPRules(at int, wanted map[string]bool, failed map[int]error) {
	priority := strconv.Itoa(at)
	for _, family := range []string{"-4", "-6"} {
		present := map[string]bool{}
		out, err := execCommand("ip", family, "rule", "show", "priority", priority).Output() // #nosec G204
		if err != nil {
			logger.Debug("ip %s rule show: %v", family, err)
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			// Shown when the interface of the rule is gone; not part of the rule.
			line = strings.ReplaceAll(line, " [detached]", "")
			_, rule, ok := strings.Cut(line, ":")
			fields := strings.Fields(rule)
			if !ok || pfTunnelIDOfRule(fields) == 0 {
				continue
			}
			rule = strings.Join(fields, " ")
			if wanted[rule] && !present[rule] {
				present[rule] = true
				continue
			}
			w.pfRunIgnoreMissing("ip", append([]string{family, "rule", "del", "priority", priority}, fields...))
		}
		for rule := range wanted {
			fields := strings.Fields(rule)
			address := fields[1] // "from <address>" or "from all to <address>"
			if fields[2] == "to" {
				address = fields[3]
			}
			if present[rule] || (address != "all" && isIPv6(address) != (family == "-6")) {
				continue
			}
			add := append([]string{family, "rule", "add", "priority", priority}, fields...)
			out, err := execCommand("ip", add...).CombinedOutput() // #nosec G204 -- built from validated values
			if err == nil || strings.Contains(string(out), "File exists") {
				continue
			}
			if family == "-6" && address == "all" {
				logger.Debug("No IPv6 rule: %s", strings.TrimSpace(string(out)))
				continue
			}
			failed[pfTunnelIDOfRule(fields)] = fmt.Errorf("ip %s: %w (%s)", strings.Join(add, " "), err, strings.TrimSpace(string(out)))
		}
	}
}

// pfTunnelIDOfRule returns the tunnel whose table a routing rule leads to, or 0.
func pfTunnelIDOfRule(fields []string) int {
	for i, field := range fields {
		if field == "lookup" && i+1 < len(fields) {
			if table, err := strconv.Atoi(fields[i+1]); err == nil && table > portForwardTableBase {
				return table - portForwardTableBase
			}
		}
	}
	return 0
}

func (w *WebSocketAgent) pfRemoveOtherTunnels(keep map[int]portForwardTunnel) {
	out, err := execCommand("ip", "-o", "link", "show", "type", "gre").Output()
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		dev, _, _ := strings.Cut(strings.TrimSuffix(fields[1], ":"), "@")
		id, err := strconv.Atoi(strings.TrimPrefix(dev, pfTunnelDevicePrefix))
		if !strings.HasPrefix(dev, pfTunnelDevicePrefix) || err != nil {
			continue
		}
		if _, wanted := keep[id]; !wanted {
			w.pfRunIgnoreMissing("ip", []string{"link", "del", dev}) // its routes go with it
		}
	}
}

// applyPortForwardReturn lets the visitors of a service that another site
// publishes reach their target at this site.
func (w *WebSocketAgent) applyPortForwardReturn(ret portForwardReturn, tunnels map[int]error, report *portForwardApplyReport) {
	if err := validatePortForwardReturn(ret); err != nil {
		report.markFailed(ret.ID, err.Error())
		return
	}
	if err := tunnels[ret.Tunnel.ID]; err != nil {
		report.markFailed(ret.ID, "tunnel to the publishing site: "+err.Error())
		return
	}
	dev := ret.Tunnel.device()
	ipt := pfIptablesBin(isIPv6(ret.DestIP))
	tag := []string{"-m", "comment", "--comment", portForwardTag(ret.ID)}
	in := append([]string{"-i", dev, "-d", ret.DestIP, "-p", ret.Protocol, "--dport", strconv.Itoa(ret.DestPort)}, append(tag, "-j", "ACCEPT")...)

	if isLocalIP(ret.DestIP) {
		if err := w.pfEnsureRuleAt(ipt, "filter", "INPUT", true, in); err != nil {
			report.markFailed(ret.ID, err.Error())
			return
		}
		report.markApplied(ret.ID)
		return
	}
	back := append([]string{"-o", dev, "-s", ret.DestIP, "-p", ret.Protocol, "--sport", strconv.Itoa(ret.DestPort),
		"-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED"}, append(tag, "-j", "ACCEPT")...)
	err := w.pfEnsureChain(ipt, "filter", portForwardFilterChain)
	for _, spec := range [][]string{in, back} {
		if err == nil {
			err = w.pfEnsureRule(ipt, append([]string{"-t", "filter", "-A", portForwardFilterChain}, spec...))
		}
	}
	if err == nil {
		err = w.pfEnsureForwardJumpBeforeAccess(ipt)
	}
	if err != nil {
		report.markFailed(ret.ID, err.Error())
		return
	}
	report.markApplied(ret.ID)
}

func validatePortForwardReturn(ret portForwardReturn) error {
	return validatePortForwardSpec(portForwardSpec{
		ID: ret.ID, Protocol: ret.Protocol, ListenPort: ret.DestPort, ListenFamily: "both",
		DestIP: ret.DestIP, DestPort: ret.DestPort, WGInterface: ret.Tunnel.Interface, Enabled: true,
	})
}
