package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// domainRoutingTableStart is where the routing tables of domain routing rules
// begin. The tables of WireGuard and IPSec clients are numbered 100 and 300 plus
// a database id that only ever grows, so every lower number is taken one day.
const domainRoutingTableStart = 2000000000

// domainRoutingCheckInterval is how often failed rules are tried again and the
// others are checked for their default route.
const domainRoutingCheckInterval = 15 * time.Second

// domainRoutingHostname is what may be written into the dnsmasq configuration.
var domainRoutingHostname = regexp.MustCompile(`^([a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?\.)*[a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?$`)

// domainRoutingTableNumber returns the routing table of a rule: the one its name
// already stands for, otherwise one in the range of its own.
func domainRoutingTableNumber(groupID int) int {
	name := fmt.Sprintf("domain_route_%d", groupID)
	if out, err := execCommand("cat", "/etc/iproute2/rt_tables").Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[1] == name {
				if number, err := strconv.Atoi(fields[0]); err == nil {
					return number
				}
			}
		}
	}
	return domainRoutingTableStart + groupID
}

// usableRoutingDomains drops entries that are no host names. The gateway checks
// them too; this is what keeps anything else out of the dnsmasq configuration.
func usableRoutingDomains(domains []string) []string {
	usable := make([]string, 0, len(domains))
	for _, domain := range domains {
		name := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(domain)), "*.")
		if name == "" {
			continue
		}
		if len(name) > 253 || !domainRoutingHostname.MatchString(name) || net.ParseIP(name) != nil {
			logger.Warning("Domain routing: %q is not a domain name and is ignored", domain)
			continue
		}
		usable = append(usable, name)
	}
	return usable
}

// dnsmasqDomainLines writes one directive for many domains. dnsmasq cuts off a
// line after 1024 characters, so a long list takes several lines.
func dnsmasqDomainLines(directive string, domains []string, value string) string {
	var out, line strings.Builder
	flush := func() {
		if line.Len() > 0 {
			fmt.Fprintf(&out, "%s=%s/%s\n", directive, line.String(), value)
			line.Reset()
		}
	}
	for _, domain := range domains {
		if line.Len()+len(domain) > 800 {
			flush()
		}
		line.WriteString("/" + domain)
	}
	flush()
	return out.String()
}

const (
	domainIPSetTimeout = 3600 // what dnsmasq gives an address, the default of the sets
	// learnedIPSetTimeout is shorter, so an address that was only restored can be
	// told from one that is in use.
	learnedIPSetTimeout = 3000
	// learnedIPReportInterval is how often an address in use is reported again.
	learnedIPReportInterval = 12 * time.Hour
)

// isIPSetEntryInUse reports whether an entry was put into its set by a DNS answer
// or a connection within the last minutes. fields are those of an "add" line of ipset save.
func isIPSetEntryInUse(fields []string) bool {
	for i, field := range fields {
		if field == "timeout" && i+1 < len(fields) {
			left, err := strconv.Atoi(fields[i+1])
			return err == nil && left > learnedIPSetTimeout
		}
	}
	return false
}

// fillDomainRoutingIpset puts addresses into the set of a rule. An address that
// is already there gets its full lifetime again. With replace, everything else
// leaves the set, in one step, so no address is missing in between.
//
// The addresses have to be given the lifetime learnedIPSetTimeout if they come
// from the gateway and not from the network, see isIPSetEntryInUse.
func fillDomainRoutingIpset(groupID int, ips []string, replace bool, timeout int) error {
	setName := fmt.Sprintf("dr-%d", groupID)
	target := setName
	var script bytes.Buffer
	if replace {
		target = setName + "-new"
		fmt.Fprintf(&script, "create %s hash:ip timeout 3600\nflush %s\n", target, target)
	}
	count := 0
	for _, ip := range ips {
		ip = strings.TrimSuffix(strings.TrimSpace(ip), "/32")
		if parsed := net.ParseIP(ip); parsed == nil || parsed.To4() == nil {
			continue
		}
		fmt.Fprintf(&script, "add %s %s timeout %d\n", target, ip, timeout)
		count++
	}
	if replace {
		fmt.Fprintf(&script, "swap %s %s\ndestroy %s\n", target, setName, target)
	} else if count == 0 {
		return nil
	}
	cmd := execCommand("ipset", "restore", "-exist")
	cmd.Stdin = &script
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ipset restore for %s: %v (%s)", setName, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// sharesFwmark returns the rule with a lower id that has the same packet mark.
// The mark holds the low byte of the id only.
func sharesFwmark(group DomainRoutingSyncGroupAgent, groups []DomainRoutingSyncGroupAgent) (int, bool) {
	for _, other := range groups {
		if other.ID < group.ID && other.ID&0xFF == group.ID&0xFF {
			return other.ID, true
		}
	}
	return 0, false
}

// applyDomainRoutingGroups applies the given rules and remembers the outcome.
func (w *WebSocketAgent) applyDomainRoutingGroups(groups []DomainRoutingSyncGroupAgent) {
	for _, group := range groups {
		var result map[string]interface{}
		if other, shared := sharesFwmark(group, drState.synced); shared {
			result = map[string]interface{}{
				"group_id": group.ID, "group_name": group.GroupName, "success": false,
				"error": fmt.Sprintf("uses the same packet mark as rule %d on this site; delete this rule and create it again", other),
			}
		} else {
			result = w.applyDomainRoutingGroup(group)
		}
		drState.results[group.ID] = result
	}
}

// reportDomainRoutingResults tells the gateway which rules are in place.
func (w *WebSocketAgent) reportDomainRoutingResults() {
	results := make([]map[string]interface{}, 0, len(drState.synced))
	failed := []string{}
	for _, group := range drState.synced {
		result := drState.results[group.ID]
		if result == nil {
			continue
		}
		results = append(results, result)
		if ok, _ := result["success"].(bool); !ok {
			failed = append(failed, fmt.Sprintf("%s: %v", group.GroupName, result["error"]))
		}
	}
	w.sendDomainRoutingAck(len(failed) == 0, strings.Join(failed, "; "), results)
}

// domainRoutingBlockMetric is the lowest priority a route can have.
const domainRoutingBlockMetric = "4294967295"

// ensureDomainRoutingBlock puts a route into the table of a rule that applies
// when there is none to the exit. In a table without a matching route the kernel
// goes on with the next rule, and the traffic would leave some other way. The
// route to an exit disappears together with its device, so this one is always there.
func ensureDomainRoutingBlock(table string) error {
	out, err := execCommand("ip", "route", "replace", "unreachable", "default",
		"metric", domainRoutingBlockMetric, "table", table).CombinedOutput()
	if err != nil {
		return fmt.Errorf("blocking route for table %s: %v (%s)", table, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// clearDomainRoutingTable removes all routes of a rule except the blocking one.
func clearDomainRoutingTable(table string) error {
	if err := ensureDomainRoutingBlock(table); err != nil {
		return err
	}
	_ = execCommand("ip", "route", "flush", "table", table, "type", "unicast").Run()
	return nil
}

// blockDomainRoutingTable holds back the traffic of a rule whose exit is not
// there. Networks of the site itself stay reachable.
func (w *WebSocketAgent) blockDomainRoutingTable(table string) error {
	if err := clearDomainRoutingTable(table); err != nil {
		return err
	}
	w.copyLocalRoutesToDomainRoutingTable(table, "")
	drState.mu.Lock()
	delete(drState.tableExitInfo, table)
	drState.mu.Unlock()
	return nil
}

// domainRoutingTableHasExit reports whether a table leads to an exit.
func domainRoutingTableHasExit(table string) bool {
	out, err := execCommand("ip", "route", "show", "table", table, "default").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "default") {
			return true
		}
	}
	return false
}

func domainRoutingBlockedError(err error) string {
	return err.Error() + "; the traffic of this rule is blocked"
}

// holdBackDomainRoutingTraffic sets up the rules while the exits are still
// starting. Domains are not resolved yet, the addresses learned earlier are known.
func (w *WebSocketAgent) holdBackDomainRoutingTraffic(raw interface{}) {
	encoded, err := json.Marshal(raw)
	if err != nil {
		return // reported by the sync itself
	}
	var groups []DomainRoutingSyncGroupAgent
	if json.Unmarshal(encoded, &groups) != nil {
		return
	}
	for _, group := range groups {
		if _, shared := sharesFwmark(group, groups); shared {
			continue
		}
		group.AutoResolveEnabled = false
		w.applyDomainRoutingGroup(group)
	}
}

// startDomainRoutingCheck keeps the rules in place: an exit that restarts takes
// the default route of the rule's table with it, and an exit that was down when
// the rule arrived has to be tried again.
func (w *WebSocketAgent) startDomainRoutingCheck() {
	if drState.stopCheckChan != nil {
		close(drState.stopCheckChan)
		drState.stopCheckChan = nil
	}
	if len(drState.synced) == 0 {
		return
	}
	stop := make(chan struct{})
	drState.stopCheckChan = stop
	go func() {
		ticker := time.NewTicker(domainRoutingCheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				if !drState.syncMu.TryLock() {
					continue // a sync is running and checks everything itself
				}
				select {
				case <-stop:
				default:
					w.checkDomainRoutingGroups()
				}
				drState.syncMu.Unlock()
			}
		}
	}()
}

// checkDomainRoutingGroups applies the rules again that are not in place, and
// reports to the gateway when that changed the state of any rule.
func (w *WebSocketAgent) checkDomainRoutingGroups() {
	changed := false
	for _, group := range drState.synced {
		before := drState.results[group.ID]
		wasOK, _ := before["success"].(bool)
		if wasOK {
			if domainRoutingTableHasExit(strconv.Itoa(domainRoutingTableNumber(group.ID))) {
				continue
			}
		} else if blocked, _ := before["blocked"].(bool); blocked {
			// Everything but the exit is in place; setting it all up again would
			// resolve every domain each time.
			_, _, err := w.resolveDomainRoutingExitGateway(group)
			if err != nil && domainRoutingBlockedError(err) == before["error"] {
				continue
			}
		}
		w.applyDomainRoutingGroups([]DomainRoutingSyncGroupAgent{group})
		after := drState.results[group.ID]
		isOK, _ := after["success"].(bool)
		if isOK != wasOK || fmt.Sprint(after["error"]) != fmt.Sprint(before["error"]) {
			changed = true
			logger.Info("Domain routing rule %d (%s): in place=%v %v", group.ID, group.GroupName, isOK, after["error"])
		}
	}
	if changed {
		w.reportDomainRoutingResults()
	}
}

// refillDomainRoutingIpset brings the set of a rule in line with its domains.
// Addresses of a domain that is no longer in the rule have to go, and only the
// gateway knows which are left then. After a start of the agent the set is kept
// if it was filled for the same domains; it can hold addresses the gateway has
// not heard of yet.
func (w *WebSocketAgent) refillDomainRoutingIpset(group DomainRoutingSyncGroupAgent, ips []string) error {
	setName := fmt.Sprintf("dr-%d", group.ID)
	domains := usableRoutingDomains(group.Domains)

	drState.mu.Lock()
	before, known := drState.ipsetDomains[setName]
	replace := known && !containsAll(domains, before) ||
		!known && (group.RulesKey == "" || filledIPSets()[setName] != group.RulesKey)
	// Until the set is filled nothing read from it may be reported.
	delete(drState.rulesKeys, setName)
	drState.mu.Unlock()

	if err := fillDomainRoutingIpset(group.ID, ips, replace, learnedIPSetTimeout); err != nil {
		return err
	}

	drState.mu.Lock()
	defer drState.mu.Unlock()
	if replace || drState.resolvedIPs[group.ID] == nil {
		drState.resolvedIPs[group.ID] = make(map[string]map[string]bool)
	}
	if replace || drState.ipsetBridgeIPs[setName] == nil {
		drState.ipsetBridgeIPs[setName] = make(map[string]bool)
	}
	drState.ipsetDomains[setName] = domains
	if replace || drState.rulesKeys[setName] != group.RulesKey {
		delete(drState.reported, setName) // the gateway forgot them with the old domains
	}
	drState.rulesKeys[setName] = group.RulesKey
	noteFilledIPSet(setName, group.RulesKey)
	return nil
}

// filledIPSetsFile tells the next start of the agent for which domains (RulesKey)
// each set was filled. It is gone after a reboot, and so are the sets.
var filledIPSetsFile = "/run/privycs-domain-routing.json"

func filledIPSets() map[string]string {
	filled := map[string]string{}
	if data, err := os.ReadFile(filledIPSetsFile); err == nil { // #nosec G304 -- fixed path
		if err := json.Unmarshal(data, &filled); err != nil {
			logger.Warning("%s: %v", filledIPSetsFile, err)
			return map[string]string{}
		}
	}
	return filled
}

func noteFilledIPSet(setName, rulesKey string) {
	filled := filledIPSets()
	if filled[setName] == rulesKey {
		return
	}
	filled[setName] = rulesKey
	data, err := json.Marshal(filled)
	if err == nil {
		err = writeFileAsRoot(filledIPSetsFile, string(data))
	}
	if err != nil {
		logger.Warning("The next start of the agent has to fill %s again: %v", setName, err)
	}
}

// containsAll reports whether every entry of part is in whole.
func containsAll(whole, part []string) bool {
	have := make(map[string]bool, len(whole))
	for _, v := range whole {
		have[v] = true
	}
	for _, v := range part {
		if !have[v] {
			return false
		}
	}
	return true
}

// removeDomainRoutingDNSRedirects takes back what ensureDNSInterceptionDNAT set
// up, once no rule on this site needs the queries any more. Clients then reach
// the DNS server they were configured with.
func (w *WebSocketAgent) removeDomainRoutingDNSRedirects() {
	remove := func(ipt, destination string, sources map[string]bool) {
		out, err := execCommand(ipt, "-t", "nat", "-S", "PREROUTING").Output()
		if err != nil {
			return
		}
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[0] != "-A" || !strings.Contains(line, "--dport 53 -j DNAT") ||
				fields[len(fields)-1] != destination ||
				strings.Contains(line, " -i ") || strings.Contains(line, " -d ") || strings.Contains(line, "--comment") {
				continue // another rule, such as a published service
			}
			source := ""
			for i, field := range fields {
				if field == "-s" && i+1 < len(fields) {
					source = fields[i+1]
				}
			}
			if sources != nil && !sources[source] || sources == nil && source != "" {
				continue
			}
			fields[0] = "-D"
			if err := execCommand(ipt, append([]string{"-t", "nat"}, fields...)...).Run(); err != nil {
				logger.Warning("Domain routing: DNS redirect %q could not be removed: %v", line, err)
				continue
			}
			logger.Info("Removed DNS redirect, no domain routing rule needs it: %s", line)
		}
	}
	if server := w.getLocalDNSTargetIP(); server != "" {
		sources := make(map[string]bool)
		for _, subnet := range w.detectVPNSubnets() {
			sources[subnet] = true
		}
		remove("iptables", server+":53", sources)
	}
	if server := w.detectDnsmasqIPv6(); server != "" {
		remove("ip6tables", "["+server+"]:53", nil)
	}
}

// vpnSubnetsOutsideTenNet returns the private VPN networks of this site the DNS
// firewall does not already accept.
func (w *WebSocketAgent) vpnSubnetsOutsideTenNet() []string {
	subnets := []string{}
	for _, subnet := range w.detectVPNSubnets() {
		ip, _, err := net.ParseCIDR(subnet)
		if err != nil || !ip.IsPrivate() || ip.To4() == nil || ip.To4()[0] == 10 {
			continue
		}
		subnets = append(subnets, subnet)
	}
	sort.Strings(subnets)
	return subnets
}

// testRouteThroughExit asks the kernel where a packet with the mark of the rule
// goes, and compares that with the exit in the rule's table. A traceroute from
// the site itself would not do: only forwarded packets get the mark.
func (w *WebSocketAgent) testRouteThroughExit(groupID, table int, targetIP string, isDomain bool) map[string]interface{} {
	result := map[string]interface{}{
		"name":   "route",
		"label":  fmt.Sprintf("Route to %s through the exit", targetIP),
		"passed": false,
	}
	expected := ""
	if out, err := execCommand("ip", "route", "show", "table", strconv.Itoa(table), "default").Output(); err == nil {
		expected = wordAfter(string(out), "dev")
	}
	if expected == "" {
		result["detail"] = "The routing table has no default route"
		return result
	}
	args := []string{"route", "get", targetIP}
	if isDomain {
		if err := execCommand("ipset", "test", fmt.Sprintf("dr-%d", groupID), targetIP).Run(); err != nil {
			result["detail"] = fmt.Sprintf("%s is not among the addresses of the rule", targetIP)
			return result
		}
		args = append(args, "mark", domainRoutingMarkHex(groupID))
	}
	out, err := execCommand("ip", args...).Output()
	if err != nil {
		result["detail"] = fmt.Sprintf("No route to %s", targetIP)
		return result
	}
	device := wordAfter(string(out), "dev")
	if device != expected {
		result["detail"] = fmt.Sprintf("Traffic leaves through %s, not through the exit (%s)", device, expected)
		return result
	}
	result["passed"] = true
	result["detail"] = fmt.Sprintf("Traffic leaves through the exit (%s)", device)
	return result
}

// wordAfter returns the word that follows the first occurrence of key.
func wordAfter(text, key string) string {
	fields := strings.Fields(text)
	for i, field := range fields {
		if field == key && i+1 < len(fields) {
			return fields[i+1]
		}
	}
	return ""
}
