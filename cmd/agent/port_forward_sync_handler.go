package main

import (
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// AGENT PORT-FORWARD SYNC HANDLER (inbound port-forwarding / ingress)
// ============================================================================
//
// Receives "port_forward_sync" messages from the Gateway and reconciles the
// RELAY-side (and, when this agent is the target, the target-side) kernel state
// for each published-service forward. It is the inbound counterpart to exits /
// shields: a service on a private host reachable from the internet through a
// Privycs agent with a public IP.
//
// The design is deliberately parallel to ip_rules_sync_handler.go
// (declarative, per-agent push, add-only reconcile). The critical difference
// that makes deletion SAFE here -- where it was catastrophic there -- is the
// per-forward comment tag "privycs-portfwd:<id>": every rule we place carries
// it, so a rule is unambiguously ours. We therefore never touch a foreign rule
// and can precisely tear down a forward that the operator disabled/removed.
//
// Reserved, collision-free namespaces (see docs/port_forwarding_plan.md §1):
//   nat    chain   PRIVYCS-PORTFWD
//   filter chain   PRIVYCS-PORTFWD-FWD
//   mangle chain   PRIVYCS-PORTFWD-MARK
//   comment tag    privycs-portfwd:<id>
//   ip rule prio   33000                       (above ip_rules window 1..32765)
//   routing table  60000 + forwardID   (name  pf-<id>)
//   connmark       0x40000000/0x40000000       (bit 30, disjoint from fwmarks)
//
// Reconcile safety (H6): ADD-ONLY with respect to FOREIGN rules -- we only ever
// read/modify rules carrying our comment tag or living in our own chains. A
// forward that is absent from the desired set AND previously owned by us (its
// tag is in the kernel) is torn down; nothing else is deleted.
// ============================================================================

const (
	portForwardNatChain    = "PRIVYCS-PORTFWD"
	portForwardFilterChain = "PRIVYCS-PORTFWD-FWD"
	portForwardMangleChain = "PRIVYCS-PORTFWD-MARK"

	// portForwardCommentPrefix tags every rule we place. Kept referenceable from
	// config_firewall_monitor.go so the drift monitor attributes tagged rules in
	// builtin chains to ownerPortForward (H4).
	portForwardCommentPrefix = "privycs-portfwd:"

	// portForwardIPRulePriority sits ABOVE the ip_rules_sync claimed window
	// (1..32765), so that reconciler never touches our policy rules (H8).
	portForwardIPRulePriority = 33000

	// portForwardTableBase + forwardID is the per-forward routing table used by
	// the target-side return path. 60000 clears every growing table band in use.
	portForwardTableBase = 60000

	// portForwardConnmark is the masked conntrack mark (bit 30) used to steer the
	// return path without clobbering any fwmark (H7). Always set/read masked.
	portForwardConnmark    = "0x40000000/0x40000000"
	portForwardConnmarkBit = "0x40000000"

	// portForwardRestoreComment tags the single shared OUTPUT restore-mark rule on
	// a target host (not per-forward -- one rule serves every target-side forward).
	portForwardRestoreComment = "privycs-portfwd:restore"
)

// portForwardSpec is the parsed form of one entry in the sync payload's
// "forwards" array. It mirrors the SHARED CONTRACT wire shape. RelayWGIP is an
// OPTIONAL, defensively-parsed extension used only by the target-side return
// route; it is not part of the mandatory contract and, when absent, the route
// is skipped rather than guessed.
type portForwardSpec struct {
	ID             int    `json:"id"`
	Protocol       string `json:"protocol"`
	ListenPort     int    `json:"listen_port"`
	ListenFamily   string `json:"listen_family"`
	SourceCIDR     string `json:"source_cidr"`
	DestIP         string `json:"dest_ip"`
	DestIPv6       string `json:"dest_ipv6,omitempty"`
	DestPort       int    `json:"dest_port"`
	WGInterface    string `json:"wg_interface"`
	PreserveSource bool   `json:"preserve_source"`
	Enabled        bool   `json:"enabled"`
	RelayWGIP      string `json:"relay_wg_ip,omitempty"`
}

// portForwardApplyReport records, forward by forward, what actually landed in
// the kernel. Mirrors bypassApplyReport's philosophy: success is claimed ONLY
// when every requested rule is verified present. applied/failed/skipped map
// straight onto the response contract.
type portForwardApplyReport struct {
	applied []int
	failed  []map[string]interface{}
	skipped []map[string]interface{}
	notes   []map[string]interface{} // applied, but something about it needs a look
}

func newPortForwardApplyReport() *portForwardApplyReport {
	return &portForwardApplyReport{
		applied: []int{},
		failed:  []map[string]interface{}{},
		skipped: []map[string]interface{}{},
		notes:   []map[string]interface{}{},
	}
}

// The mark* methods are idempotent per id and enforce precedence failed > applied >
// skipped. This matters because a single forward can now have two family legs (v4 and
// v6): if one leg applies and the other fails, the forward must be reported failed, not
// both; two applied legs must not list the id twice.
func (r *portForwardApplyReport) hasFailed(id int) bool {
	for _, f := range r.failed {
		if f["id"] == id {
			return true
		}
	}
	return false
}

func (r *portForwardApplyReport) hasApplied(id int) bool {
	for _, a := range r.applied {
		if a == id {
			return true
		}
	}
	return false
}

func (r *portForwardApplyReport) dropApplied(id int) {
	out := r.applied[:0]
	for _, a := range r.applied {
		if a != id {
			out = append(out, a)
		}
	}
	r.applied = out
}

func (r *portForwardApplyReport) dropSkipped(id int) {
	out := r.skipped[:0]
	for _, s := range r.skipped {
		if s["id"] != id {
			out = append(out, s)
		}
	}
	r.skipped = out
}

func (r *portForwardApplyReport) markApplied(id int) {
	if r.hasFailed(id) || r.hasApplied(id) {
		return
	}
	r.dropSkipped(id) // an applied leg outranks a prior skipped one
	r.applied = append(r.applied, id)
}

func (r *portForwardApplyReport) markFailed(id int, reason string) {
	r.dropApplied(id) // failed wins over any applied/skipped record
	r.dropSkipped(id)
	if r.hasFailed(id) {
		return
	}
	r.failed = append(r.failed, map[string]interface{}{"id": id, "reason": reason})
}

func (r *portForwardApplyReport) markSkipped(id int, reason string) {
	if r.hasFailed(id) || r.hasApplied(id) {
		return
	}
	for _, s := range r.skipped {
		if s["id"] == id {
			return
		}
	}
	r.skipped = append(r.skipped, map[string]interface{}{"id": id, "reason": reason})
}

// ----------------------------------------------------------------------------
// Message handler
// ----------------------------------------------------------------------------

// handlePortForwardSync is the WebSocket entry point, dispatched from
// websocket_agent_connection.go on "port_forward_sync" messages.
func (w *WebSocketAgent) handlePortForwardSync(msg GatewayMessage) {
	logger.Info("Received port-forward sync from Gateway")

	forwardsData, ok := msg.Data["forwards"].([]interface{})
	if !ok {
		// Gateway omits the field entirely when there are zero forwards. Treat
		// missing as empty so a cleared-out desired-set still tears down our
		// previously-owned rules.
		forwardsData = []interface{}{}
	}

	desired := make([]portForwardSpec, 0, len(forwardsData))
	for _, raw := range forwardsData {
		jsonBytes, err := json.Marshal(raw)
		if err != nil {
			logger.Warning("Failed to marshal port-forward entry: %v", err)
			continue
		}
		var fw portForwardSpec
		if err := json.Unmarshal(jsonBytes, &fw); err != nil {
			logger.Warning("Failed to unmarshal port-forward entry: %v", err)
			continue
		}
		// Only enabled=true rows ride the wire (contract), but filter defensively.
		if !fw.Enabled {
			continue
		}
		desired = append(desired, fw)
	}
	logger.Info("Parsed %d desired port forwards from Gateway", len(desired))

	pfRuntime.mu.Lock()
	defer pfRuntime.mu.Unlock()
	if revision, _ := msg.Data["revision"].(float64); revision != 0 {
		if int64(revision) < pfRuntime.revision {
			logger.Info("Ignoring a port-forward sync that a newer one has overtaken")
			return
		}
		pfRuntime.revision = int64(revision)
	}

	// Remove the forwards that are no longer wanted before the others are set.
	// Disabled ones are not sent, so they are removed as well.
	desiredIDs := make(map[int]bool, len(desired))
	for _, fw := range desired {
		desiredIDs[fw.ID] = true
	}
	changed := w.teardownAbsentPortForwards(desiredIDs)

	report := newPortForwardApplyReport()
	for _, fw := range desired {
		if w.applyPortForward(fw, report) {
			changed = true
		}
	}

	// Without this a reboot would bring back a forward that was just removed.
	if changed {
		w.persistIPTablesRules()
	}

	w.addPortForwardNotes(desired, report)
	pfRuntime.desired, pfRuntime.report = desired, report
	w.startPortForwardRecheck()

	logger.Info("Port-forward sync done -- applied=%d failed=%d skipped=%d",
		len(report.applied), len(report.failed), len(report.skipped))

	w.sendPortForwardSyncResponse(report)
}

func (w *WebSocketAgent) sendPortForwardSyncResponse(report *portForwardApplyReport) {
	response := GatewayMessage{
		Type:      "port_forward_sync",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"applied": report.applied,
			"failed":  report.failed,
			"skipped": report.skipped,
			"notes":   report.notes,
		},
	}
	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send port-forward sync response: %v", err)
	}
}

// ----------------------------------------------------------------------------
// Per-forward apply
// ----------------------------------------------------------------------------

// applyPortForward reconciles one forward and records the outcome in report.
// Returns true when it made (or verified) kernel changes worth persisting.
//
// Role determination is a pure function of the payload (see plan §0/§4b NOTE):
//   - preserve_source=false (Phase 1): only the RELAY acts; the target needs
//     nothing. We always apply the relay-side set.
//   - preserve_source=true  (Phase 2): relay and target are distinct nodes.
//     dest_ip local  => this agent is the TARGET  => target-side return path.
//     dest_ip remote => this agent is the RELAY   => relay-side (no MASQUERADE).
func (w *WebSocketAgent) applyPortForward(fw portForwardSpec, report *portForwardApplyReport) bool {
	if err := validatePortForwardSpec(fw); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("invalid forward: %v", err))
		return false
	}

	// Publishing the SSH port would lock the admins out of the host.
	if name, ssh := pfLocalListener(fw.Protocol, fw.ListenPort); ssh {
		w.removePortForwardRulesByID(fw.ID)
		report.markFailed(fw.ID, fmt.Sprintf("port %d is the SSH port of this host (%s)", fw.ListenPort, name))
		return false
	}

	// Replace-by-exact-selector: drop any prior tagged version of this id (ALL
	// families) before re-adding, so a drifted forward (changed dest/port/family) is
	// rewritten cleanly. Only our own tagged rules are touched.
	before := w.pfPublished(fw.ID)
	w.removePortForwardRulesByID(fw.ID)
	defer func() { w.pfEndConnections(before, w.pfPublished(fw.ID)) }()

	// Family legs. dest_ip carries the primary target (any family) and the optional
	// dest_ipv6 adds the IPv6 leg of a dual-stack service. listen_family can leave
	// one of them out.
	legs := []string{fw.DestIP}
	if fw.DestIPv6 != "" && !isIPv6(fw.DestIP) {
		legs = append(legs, fw.DestIPv6)
	}

	failed := false
	for _, dest := range legs {
		leg := fw
		leg.DestIP = dest
		var ok bool
		if leg.PreserveSource && leg.RelayWGIP != "" && isLocalIP(dest) {
			// TARGET role: return-path only, no DNAT/MASQUERADE here.
			ok = w.applyPortForwardTargetSide(leg, report)
		} else {
			// RELAY role. Without the address of a relay in the payload this site
			// is the relay itself, also when the target is one of its own addresses.
			ok = w.applyPortForwardRelaySide(leg, report)
		}
		if !ok {
			failed = true
		}
	}
	return !failed
}

// applyPortForwardRelaySide installs the DNAT + FORWARD-accept rules and, for
// Phase 1, the MASQUERADE return; for Phase 2 the CONNMARK ingress mark.
func (w *WebSocketAgent) applyPortForwardRelaySide(fw portForwardSpec, report *portForwardApplyReport) bool {
	v6 := isIPv6(fw.DestIP)

	// listen_family / dest_ip family sanity: a forward whose listen family does
	// not include dest_ip's family would require NAT64, which is out of scope
	// (H11). Report it as skipped rather than writing a broken rule.
	if !listenFamilyIncludes(fw.ListenFamily, v6) {
		report.markSkipped(fw.ID, fmt.Sprintf(
			"it is published on IP%s only, but the target %s is an IPv%s address",
			fw.ListenFamily, fw.DestIP, familyDigit(v6)))
		return true
	}
	sources, allowed := pfSourcesFor(fw.SourceCIDR, v6)
	if !allowed {
		report.markFailed(fw.ID, fmt.Sprintf(
			"the source allowlist has no IPv%s entry, so nobody could reach the target %s", familyDigit(v6), fw.DestIP))
		return false
	}

	ipt := pfIptablesBin(v6)
	tag := portForwardTag(fw.ID)

	// 3a. DNAT -- own chain in nat (never flushed). Ensure chain + APPENDED jump
	// from PREROUTING (H3: do NOT -I 1; the DNS DNAT holds position 1).
	if err := w.pfEnsureChain(ipt, "nat", portForwardNatChain); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("ensure nat chain: %v", err))
		return false
	}
	if err := w.pfEnsureJumpAppend(ipt, "nat", "PREROUTING", portForwardNatChain); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("ensure nat PREROUTING jump: %v", err))
		return false
	}

	// Only what is addressed to this host itself: without "--dst-type LOCAL" the
	// rule also took connections that merely pass through to the same port elsewhere.
	for _, source := range sources {
		dnatArgs := []string{"-t", "nat", "-A", portForwardNatChain}
		if wan := w.detectWANInterface(v6); wan != "" {
			dnatArgs = append(dnatArgs, "-i", wan)
		}
		dnatArgs = append(dnatArgs, "-p", fw.Protocol, "--dport", strconv.Itoa(fw.ListenPort),
			"-m", "addrtype", "--dst-type", "LOCAL")
		if source != "" {
			dnatArgs = append(dnatArgs, "-s", source)
		}
		dnatArgs = append(dnatArgs, "-m", "comment", "--comment", tag,
			"-j", "DNAT", "--to-destination", pfHostPort(fw.DestIP, fw.DestPort, v6))
		if err := w.pfEnsureRule(ipt, dnatArgs); err != nil {
			report.markFailed(fw.ID, fmt.Sprintf("DNAT: %v", err))
			return false
		}
	}

	// The connections this forward made, and no others: whoever reaches the target
	// directly, such as a VPN client, stays subject to the network access rules.
	published := []string{"-m", "conntrack", "--ctstate", "DNAT", "--ctorigdstport", strconv.Itoa(fw.ListenPort)}

	// 3b. FORWARD accept -- own filter chain, jump placed BEFORE PRIVYCS-ACCESS
	// (H2: its default DROP would otherwise shadow the forwarded flow).
	if err := w.pfEnsureChain(ipt, "filter", portForwardFilterChain); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("ensure filter chain: %v", err))
		return false
	}
	// SECURITY (H10 real fix): a PUBLIC forward (no source_cidr) is reachable by the
	// whole internet, and DNAT'd flows traverse PREROUTING->FORWARD, never INPUT -- so
	// the agent's INPUT-based CrowdSec blocklist does NOT protect the exposed service.
	// Enforce the same CrowdSec blacklist on the forwarded path, scoped to this service
	// and placed ABOVE the accept, per family. A source_cidr forward is already
	// allowlisted at the DNAT stage (-s), so it needs no blocklist rule here.
	if fw.SourceCIDR == "" {
		w.pfEnsureCrowdSecDrop(ipt, v6, fw, tag)
	}
	fwdArgs := []string{"-t", "filter", "-A", portForwardFilterChain,
		"-p", fw.Protocol, "-d", fw.DestIP, "--dport", strconv.Itoa(fw.DestPort)}
	fwdArgs = append(fwdArgs, published...)
	fwdArgs = append(fwdArgs, "-m", "comment", "--comment", tag, "-j", "ACCEPT")
	if err := w.pfEnsureRule(ipt, fwdArgs); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("FORWARD accept: %v", err))
		return false
	}
	retArgs := []string{"-t", "filter", "-A", portForwardFilterChain,
		"-p", fw.Protocol, "-s", fw.DestIP, "--sport", strconv.Itoa(fw.DestPort),
		"-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED",
		"-m", "comment", "--comment", tag, "-j", "ACCEPT"}
	if err := w.pfEnsureRule(ipt, retArgs); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("FORWARD return accept: %v", err))
		return false
	}
	if err := w.pfEnsureForwardJumpBeforeAccess(ipt); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("ensure FORWARD jump order: %v", err))
		return false
	}

	if fw.PreserveSource {
		// 4a. Phase 2 relay: no MASQUERADE (client IP preserved). Mark the NEW
		// connection with the connmark so intermediate/target return routing can
		// key on it. Masked set-xmark never clobbers a foreign fwmark (H7).
		if err := w.pfEnsureChain(ipt, "mangle", portForwardMangleChain); err != nil {
			report.markFailed(fw.ID, fmt.Sprintf("ensure mangle chain: %v", err))
			return false
		}
		if err := w.pfEnsureJumpAppend(ipt, "mangle", "PREROUTING", portForwardMangleChain); err != nil {
			report.markFailed(fw.ID, fmt.Sprintf("ensure mangle PREROUTING jump: %v", err))
			return false
		}
		markArgs := []string{"-t", "mangle", "-A", portForwardMangleChain}
		if wan := w.detectWANInterface(v6); wan != "" {
			markArgs = append(markArgs, "-i", wan)
		}
		markArgs = append(markArgs, "-p", fw.Protocol, "--dport", strconv.Itoa(fw.ListenPort),
			"-m", "addrtype", "--dst-type", "LOCAL",
			"-m", "conntrack", "--ctstate", "NEW",
			"-m", "comment", "--comment", tag,
			"-j", "CONNMARK", "--set-xmark", portForwardConnmark)
		if err := w.pfEnsureRule(ipt, markArgs); err != nil {
			report.markFailed(fw.ID, fmt.Sprintf("relay CONNMARK: %v", err))
			return false
		}
	} else {
		// 3c. Phase 1 return via MASQUERADE (loses client IP, but the return path
		// is trivial). Placed in the builtin nat POSTROUTING, tagged so it is
		// still unambiguously ours.
		masqArgs := []string{"-t", "nat", "-A", "POSTROUTING",
			"-o", fw.WGInterface, "-p", fw.Protocol,
			"-d", fw.DestIP, "--dport", strconv.Itoa(fw.DestPort)}
		masqArgs = append(masqArgs, published...)
		masqArgs = append(masqArgs, "-m", "comment", "--comment", tag, "-j", "MASQUERADE")
		if err := w.pfEnsureRule(ipt, masqArgs); err != nil {
			report.markFailed(fw.ID, fmt.Sprintf("MASQUERADE: %v", err))
			return false
		}
	}

	report.markApplied(fw.ID)
	return true
}

// applyPortForwardTargetSide installs the Phase 2 return path on the service
// host: mark inbound NEW conns from the relay wg iface, restore the mark on
// locally-generated replies, and route marked replies back to the relay via a
// dedicated policy rule + table. The default route into that table needs the
// relay's WG IP; when it is absent from the payload we do NOT guess it -- the
// route is skipped with a clear reason (plan §4b / task guardrail).
func (w *WebSocketAgent) applyPortForwardTargetSide(fw portForwardSpec, report *portForwardApplyReport) bool {
	v6 := isIPv6(fw.DestIP)
	ipt := pfIptablesBin(v6)
	tag := portForwardTag(fw.ID)

	// 4b-i. Mark inbound NEW connections arriving on the relay wg iface.
	inArgs := []string{"-t", "mangle", "-A", "PREROUTING",
		"-i", fw.WGInterface, "-m", "conntrack", "--ctstate", "NEW",
		"-m", "comment", "--comment", tag,
		"-j", "CONNMARK", "--set-xmark", portForwardConnmark}
	if err := w.pfEnsureRule(ipt, inArgs); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("target ingress CONNMARK: %v", err))
		return false
	}

	// 4b-ii. Restore the connmark onto locally-generated reply packets. This is a
	// single SHARED rule (one restore serves every target-side forward); tagged
	// with a shared comment so per-id teardown never removes it.
	restoreArgs := []string{"-t", "mangle", "-A", "OUTPUT",
		"-m", "comment", "--comment", portForwardRestoreComment,
		"-j", "CONNMARK", "--restore-mark",
		"--nfmask", portForwardConnmarkBit, "--ctmask", portForwardConnmarkBit}
	if err := w.pfEnsureRule(ipt, restoreArgs); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("target OUTPUT restore-mark: %v", err))
		return false
	}

	// 4b-iii. Policy rule: marked replies use the per-forward table (prio 33000,
	// above the ip_rules window). Register the table name in rt_tables (H5).
	table := portForwardTableBase + fw.ID
	tableName := fmt.Sprintf("pf-%d", fw.ID)
	w.ensureRoutingTableDefined(table, tableName)
	if err := w.pfEnsureIPRule(v6, table); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("target ip rule: %v", err))
		return false
	}

	// 4b-iv. Default route into the per-forward table, back to the relay. Needs
	// the relay WG IP; if it is not supplied we refuse to guess a gateway.
	if fw.RelayWGIP == "" {
		report.markSkipped(fw.ID, "target-side default route skipped: relay WG IP not present in sync payload (no guess-routes)")
		return true
	}
	if _, _, err := security.ValidateIPOrCIDR(fw.RelayWGIP); err != nil {
		report.markSkipped(fw.ID, fmt.Sprintf("target-side default route skipped: invalid relay_wg_ip %q: %v", fw.RelayWGIP, err))
		return true
	}
	if err := w.pfEnsureDefaultRoute(v6, fw.RelayWGIP, fw.WGInterface, table); err != nil {
		report.markFailed(fw.ID, fmt.Sprintf("target default route: %v", err))
		return false
	}

	report.markApplied(fw.ID)
	return true
}

// ----------------------------------------------------------------------------
// Teardown (H6) -- only ever our own tagged rules / chains
// ----------------------------------------------------------------------------

// teardownAbsentPortForwards removes every rule we own whose forward id is NOT
// in desiredIDs. Ids are discovered by scanning our tagged rules, so we never
// enumerate or touch a foreign rule. Returns whether there was one.
func (w *WebSocketAgent) teardownAbsentPortForwards(desiredIDs map[int]bool) bool {
	removed := false
	for id := range w.discoverOwnedForwardIDs() {
		if desiredIDs[id] {
			continue
		}
		logger.Info("Port-forward %d absent from desired set -- tearing down owned rules", id)
		before := w.pfPublished(id)
		w.removePortForwardRulesByID(id)
		w.pfEndConnections(before, nil)
		removed = true
	}
	return removed
}

// discoverOwnedForwardIDs returns the set of forward ids currently present in
// the kernel under our comment tag, across both families and every location we
// write (custom chains + tagged builtin-chain rules).
func (w *WebSocketAgent) discoverOwnedForwardIDs() map[int]bool {
	ids := map[int]bool{}
	scan := []struct {
		bin, table, chain string
	}{
		{"iptables", "nat", portForwardNatChain},
		{"iptables", "filter", portForwardFilterChain},
		{"iptables", "mangle", portForwardMangleChain},
		{"iptables", "nat", "POSTROUTING"},
		{"iptables", "mangle", "PREROUTING"},
		{"ip6tables", "nat", portForwardNatChain},
		{"ip6tables", "filter", portForwardFilterChain},
		{"ip6tables", "mangle", portForwardMangleChain},
		{"ip6tables", "nat", "POSTROUTING"},
		{"ip6tables", "mangle", "PREROUTING"},
	}
	for _, s := range scan {
		for _, line := range w.pfListChain(s.bin, s.table, s.chain) {
			if id, ok := parsePortForwardTagID(line); ok {
				ids[id] = true
			}
		}
	}
	return ids
}

// removePortForwardRulesByID deletes every rule tagged privycs-portfwd:<id>
// from every location we manage, across both families, plus the target-side ip
// rule / route for that id. All deletes are best-effort and idempotent:
// "already gone" is treated as success (like removeBypassRulesForClient).
func (w *WebSocketAgent) removePortForwardRulesByID(id int) {
	locations := []struct {
		bin, table, chain string
	}{
		{"iptables", "nat", portForwardNatChain},
		{"iptables", "filter", portForwardFilterChain},
		{"iptables", "mangle", portForwardMangleChain},
		{"iptables", "nat", "POSTROUTING"},
		{"iptables", "mangle", "PREROUTING"},
		{"ip6tables", "nat", portForwardNatChain},
		{"ip6tables", "filter", portForwardFilterChain},
		{"ip6tables", "mangle", portForwardMangleChain},
		{"ip6tables", "nat", "POSTROUTING"},
		{"ip6tables", "mangle", "PREROUTING"},
	}
	for _, loc := range locations {
		for _, line := range w.pfListChain(loc.bin, loc.table, loc.chain) {
			lineID, ok := parsePortForwardTagID(line)
			if !ok || lineID != id {
				continue
			}
			// Convert an "-A <chain> ..." spec into a delete and run it.
			delArgs := pfSpecToDelete(loc.table, line)
			if delArgs == nil {
				continue
			}
			w.pfRunIgnoreMissing(loc.bin, delArgs)
		}
	}

	// Target-side policy rule + table for this id (both families, best-effort).
	table := portForwardTableBase + id
	w.pfRunIgnoreMissing("ip", []string{"rule", "del", "fwmark", portForwardConnmark,
		"priority", strconv.Itoa(portForwardIPRulePriority), "lookup", strconv.Itoa(table)})
	w.pfRunIgnoreMissing("ip", []string{"-6", "rule", "del", "fwmark", portForwardConnmark,
		"priority", strconv.Itoa(portForwardIPRulePriority), "lookup", strconv.Itoa(table)})
	w.pfRunIgnoreMissing("ip", []string{"route", "flush", "table", strconv.Itoa(table)})
	w.pfRunIgnoreMissing("ip", []string{"-6", "route", "flush", "table", strconv.Itoa(table)})
}

// ----------------------------------------------------------------------------
// iptables helpers (idempotent, sudo-wrapped)
// ----------------------------------------------------------------------------

// pfEnsureChain creates a custom chain if missing. `-N` on an existing chain is
// a harmless "already exists" error we ignore (mirrors dns_enforcement.go).
func (w *WebSocketAgent) pfEnsureChain(bin, table, chain string) error {
	_ = execCommand(bin, "-t", table, "-N", chain).Run() // #nosec G204 -- static chain names
	// Verify it now exists so a genuine failure (e.g. table unavailable) surfaces.
	if err := execCommand(bin, "-t", table, "-L", chain, "-n").Run(); err != nil { // #nosec G204
		return fmt.Errorf("chain %s/%s not present after create: %w", table, chain, err)
	}
	return nil
}

// pfEnsureJumpAppend APPENDS a jump into a builtin chain if absent (never -I 1,
// so it stays clear of position-1 owners like the DNS DNAT -- H3).
func (w *WebSocketAgent) pfEnsureJumpAppend(bin, table, parent, target string) error {
	if execCommand(bin, "-t", table, "-C", parent, "-j", target).Run() == nil { // #nosec G204
		return nil
	}
	out, err := execCommand(bin, "-t", table, "-A", parent, "-j", target).CombinedOutput() // #nosec G204
	if err != nil {
		return fmt.Errorf("append %s->%s jump: %w (%s)", parent, target, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// pfEnsureForwardJumpBeforeAccess guarantees our filter FORWARD jump runs BEFORE
// the PRIVYCS-ACCESS jump (whose default DROP would otherwise shadow forwarded
// packets -- H2). If our jump is missing, or sits below the ACCESS jump, we
// (re)insert it at position 1. Only our own jump rule is moved.
func (w *WebSocketAgent) pfEnsureForwardJumpBeforeAccess(bin string) error {
	ours := -1
	access := -1
	for i, line := range w.pfListChain(bin, "filter", "FORWARD") {
		if strings.Contains(line, "-j "+portForwardFilterChain) {
			ours = i
		}
		if strings.Contains(line, "-j "+privycsAccessChain) {
			access = i
		}
	}
	// Already present and above ACCESS (or ACCESS absent) -> nothing to do.
	if ours >= 0 && (access < 0 || ours < access) {
		return nil
	}
	if ours >= 0 {
		// Present but mis-ordered: drop our jump, then re-insert on top.
		_ = execCommand(bin, "-t", "filter", "-D", "FORWARD", "-j", portForwardFilterChain).Run() // #nosec G204
	}
	out, err := execCommand(bin, "-t", "filter", "-I", "FORWARD", "1", "-j", portForwardFilterChain).CombinedOutput() // #nosec G204
	if err != nil {
		return fmt.Errorf("insert FORWARD->%s jump: %w (%s)", portForwardFilterChain, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// pfEnsureRule appends an iptables rule if an identical one is not already
// present (-C before -A), then verifies presence with a second -C so success is
// only claimed when the rule is actually in the kernel.
func (w *WebSocketAgent) pfEnsureRule(bin string, addArgs []string) error {
	checkArgs := pfAddToCheck(addArgs)
	if execCommand(bin, checkArgs...).Run() == nil { // #nosec G204 -- args built from validated spec
		return nil
	}
	out, err := execCommand(bin, addArgs...).CombinedOutput() // #nosec G204
	if err != nil {
		return fmt.Errorf("%s %s: %w (%s)", bin, strings.Join(addArgs, " "), err, strings.TrimSpace(string(out)))
	}
	if execCommand(bin, checkArgs...).Run() != nil { // #nosec G204
		return fmt.Errorf("%s %s: rule not present after add", bin, strings.Join(addArgs, " "))
	}
	return nil
}

// pfIPSetExists reports whether the named ipset is present. CrowdSec's bouncer creates
// crowdsec-blacklists / crowdsec6-blacklists when it is active; we only reference them
// when they exist, since "-m set --match-set <missing>" errors out.
func (w *WebSocketAgent) pfIPSetExists(name string) bool {
	return execCommand("ipset", "list", name).Run() == nil // #nosec G204 -- fixed set name
}

// pfEnsureCrowdSecDrop enforces the CrowdSec blocklist on the forwarded path for a
// PUBLIC (no source_cidr) forward. DNAT'd traffic never hits the INPUT chain where the
// agent's CrowdSec DROP lives, so without this an exposed service would be reachable by
// blocklisted IPs. The DROP is scoped to this service (dest + dport) and matched on the
// external source, inserted at the TOP of PRIVYCS-PORTFWD-FWD so it precedes the accept
// regardless of apply order. Idempotent (-C before -I). Gated on the ipset existing: on
// a relay without CrowdSec the drop is skipped and a security warning is logged (the
// forward still works; a source_cidr allowlist is the alternative protection).
func (w *WebSocketAgent) pfEnsureCrowdSecDrop(ipt string, v6 bool, fw portForwardSpec, tag string) {
	ipset := "crowdsec-blacklists"
	if v6 {
		ipset = "crowdsec6-blacklists"
	}
	if !w.pfIPSetExists(ipset) && crowdsecBouncerSetupEnabled && isCrowdSecInstalled() && isCrowdSecIPSetMode() {
		// Right after a reboot this can run before the agent's CrowdSec
		// start-up created the set; the bouncer fills it once it exists.
		family := "inet"
		if v6 {
			family = "inet6"
		}
		ensureIPSet(ipset, family)
	}
	if !w.pfIPSetExists(ipset) {
		logger.Warning("[PortForward] PUBLIC forward %d (%s :%d -> %s:%d) has NO blocklist protection: ipset %s absent (CrowdSec not active on this relay). Add a source_cidr allowlist to restrict access.",
			fw.ID, fw.Protocol, fw.ListenPort, fw.DestIP, fw.DestPort, ipset)
		return
	}
	rule := []string{"-m", "set", "--match-set", ipset, "src",
		"-p", fw.Protocol, "-d", fw.DestIP, "--dport", strconv.Itoa(fw.DestPort),
		"-m", "comment", "--comment", tag, "-j", "DROP"}
	check := append([]string{"-t", "filter", "-C", portForwardFilterChain}, rule...)
	if execCommand(ipt, check...).Run() == nil { // #nosec G204 -- args built from validated spec
		return // already present
	}
	insert := append([]string{"-t", "filter", "-I", portForwardFilterChain, "1"}, rule...)
	if out, err := execCommand(ipt, insert...).CombinedOutput(); err != nil { // #nosec G204
		logger.Error("[PortForward] failed to add CrowdSec blocklist drop for forward %d: %v (%s)",
			fw.ID, err, strings.TrimSpace(string(out)))
	}
}

// pfEnsureIPRule adds the fwmark policy rule (prio 33000) if absent, and
// verifies it is present. Idempotent.
func (w *WebSocketAgent) pfEnsureIPRule(v6 bool, table int) error {
	base := []string{}
	if v6 {
		base = append(base, "-6")
	}
	add := append(append([]string{}, base...), "rule", "add", "fwmark", portForwardConnmark,
		"priority", strconv.Itoa(portForwardIPRulePriority), "lookup", strconv.Itoa(table))
	// `ip rule add` fails with "File exists" when identical -- treat as success.
	out, err := execCommand("ip", add...).CombinedOutput() // #nosec G204
	if err != nil && !strings.Contains(string(out), "File exists") {
		return fmt.Errorf("ip %s: %w (%s)", strings.Join(add, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// pfEnsureDefaultRoute installs the default route into the per-forward table
// back to the relay WG IP. `ip route replace` is inherently idempotent.
func (w *WebSocketAgent) pfEnsureDefaultRoute(v6 bool, relayWGIP, wgIface string, table int) error {
	if err := validateShellIdentifier(wgIface); err != nil {
		return fmt.Errorf("invalid wg_interface: %w", err)
	}
	args := []string{}
	if v6 {
		args = append(args, "-6")
	}
	args = append(args, "route", "replace", "default", "via", relayWGIP,
		"dev", wgIface, "table", strconv.Itoa(table))
	out, err := execCommand("ip", args...).CombinedOutput() // #nosec G204 -- ip validated, iface validated
	if err != nil {
		return fmt.Errorf("ip %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// pfRunIgnoreMissing runs a delete/flush command and swallows "not found"
// errors, matching removeBypassRulesForClient's tolerance of already-gone rules.
func (w *WebSocketAgent) pfRunIgnoreMissing(bin string, args []string) {
	out, err := execCommand(bin, args...).CombinedOutput() // #nosec G204 -- args built internally
	if err != nil {
		o := string(out)
		if strings.Contains(o, "No such") || strings.Contains(o, "does not exist") ||
			strings.Contains(o, "No chain") || strings.Contains(o, "Cannot find") {
			return
		}
		logger.Debug("port-forward cleanup: %s %s: %v (%s)", bin, strings.Join(args, " "), err, strings.TrimSpace(o))
	}
}

// pfListChain returns the `-S <chain>` rule-spec lines for one chain, or nil.
func (w *WebSocketAgent) pfListChain(bin, table, chain string) []string {
	out, err := execCommand(bin, "-t", table, "-S", chain).CombinedOutput() // #nosec G204 -- static chain names
	if err != nil {
		return nil
	}
	var lines []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

// ----------------------------------------------------------------------------
// Pure helpers
// ----------------------------------------------------------------------------

func portForwardTag(id int) string {
	return fmt.Sprintf("%s%d", portForwardCommentPrefix, id)
}

// parsePortForwardTagID extracts <id> from a rule-spec line carrying the
// per-forward comment tag. The shared restore tag ("privycs-portfwd:restore")
// yields ok=false, so it is never treated as a per-id rule.
func parsePortForwardTagID(line string) (int, bool) {
	idx := strings.Index(line, portForwardCommentPrefix)
	if idx < 0 {
		return 0, false
	}
	rest := line[idx+len(portForwardCommentPrefix):]
	// Trim at the first non-digit (the comment may be quoted / followed by tokens).
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	id, err := strconv.Atoi(rest[:end])
	if err != nil {
		return 0, false
	}
	return id, true
}

// pfAddToCheck turns an "-A"/append arg list into the equivalent "-C" check.
func pfAddToCheck(addArgs []string) []string {
	out := make([]string, len(addArgs))
	copy(out, addArgs)
	for i, a := range out {
		if a == "-A" {
			out[i] = "-C"
			break
		}
	}
	return out
}

// pfSpecToDelete converts an iptables-save "-S" spec line ("-A CHAIN ...") into
// argv for a delete ("-t <table> -D CHAIN ...").
func pfSpecToDelete(table, specLine string) []string {
	fields := strings.Fields(specLine)
	if len(fields) < 2 || fields[0] != "-A" {
		return nil
	}
	args := []string{"-t", table, "-D"}
	// Re-tokenise while preserving the quoted --comment argument, which -S emits
	// as a double-quoted token that Fields would split.
	return append(args, pfSplitSpecArgs(strings.Join(fields[1:], " "))...)
}

// pfSplitSpecArgs splits an iptables -S rule body into argv, honouring the
// double-quotes iptables-save puts around the comment string.
func pfSplitSpecArgs(body string) []string {
	var args []string
	var cur strings.Builder
	inQuote := false
	flush := func() {
		if cur.Len() > 0 {
			args = append(args, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case c == '"':
			inQuote = !inQuote
		case c == ' ' && !inQuote:
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return args
}

// pfIptablesBin picks the iptables binary for the address family.
func pfIptablesBin(v6 bool) string {
	if v6 {
		return "ip6tables"
	}
	return "iptables"
}

// pfHostPort renders a DNAT --to-destination target, bracketing IPv6 addresses.
func pfHostPort(ip string, port int, v6 bool) string {
	if v6 {
		return fmt.Sprintf("[%s]:%d", ip, port)
	}
	return fmt.Sprintf("%s:%d", ip, port)
}

// detectWANInterface returns the public egress interface from the default route,
// or "" when it cannot be determined (in which case the DNAT/mark rule simply
// omits the `-i` match and still functions, keyed on the destination port).
func (w *WebSocketAgent) detectWANInterface(v6 bool) string {
	args := []string{"route", "show", "default"}
	if v6 {
		args = []string{"-6", "route", "show", "default"}
	}
	out, err := execCommand("ip", args...).CombinedOutput() // #nosec G204 -- static args
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		for i, f := range fields {
			if f == "dev" && i+1 < len(fields) {
				return fields[i+1]
			}
		}
	}
	return ""
}

// isLocalIP reports whether ipStr is configured on one of this host's
// interfaces -- i.e. whether this agent is the TARGET for a forward.
func isLocalIP(ipStr string) bool {
	if idx := strings.Index(ipStr, "/"); idx != -1 {
		ipStr = ipStr[:idx]
	}
	target := net.ParseIP(ipStr)
	if target == nil {
		return false
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		var ip net.IP
		switch v := a.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip != nil && ip.Equal(target) {
			return true
		}
	}
	return false
}

// listenFamilyIncludes reports whether a listen_family value ("v4"/"v6"/"both")
// covers the given address family.
func listenFamilyIncludes(family string, v6 bool) bool {
	switch strings.ToLower(strings.TrimSpace(family)) {
	case "both", "":
		return true
	case "v6":
		return v6
	case "v4":
		return !v6
	}
	return false
}

// validatePortForwardSpec rejects any spec whose fields would end up in an argv
// unvalidated. Every value that reaches a command is checked here.
func validatePortForwardSpec(fw portForwardSpec) error {
	if fw.ID <= 0 {
		return fmt.Errorf("id must be positive")
	}
	if fw.Protocol != "tcp" && fw.Protocol != "udp" {
		return fmt.Errorf("protocol must be tcp or udp, got %q", fw.Protocol)
	}
	if err := security.ValidatePort(fw.ListenPort); err != nil {
		return fmt.Errorf("listen_port: %w", err)
	}
	if err := security.ValidatePort(fw.DestPort); err != nil {
		return fmt.Errorf("dest_port: %w", err)
	}
	if _, _, err := security.ValidateIPOrCIDR(fw.DestIP); err != nil {
		return fmt.Errorf("dest_ip: %w", err)
	}
	if fw.DestIPv6 != "" {
		if _, _, err := security.ValidateIPOrCIDR(fw.DestIPv6); err != nil {
			return fmt.Errorf("dest_ipv6: %w", err)
		}
		if !isIPv6(fw.DestIPv6) {
			return fmt.Errorf("dest_ipv6 must be an IPv6 address")
		}
		if isIPv6(fw.DestIP) {
			return fmt.Errorf("dest_ipv6 set together with an IPv6 dest_ip; for IPv6-only put the address in dest_ip")
		}
	}
	if fw.SourceCIDR != "" {
		for _, source := range strings.Split(fw.SourceCIDR, ",") {
			if _, _, err := security.ValidateIPOrCIDR(strings.TrimSpace(source)); err != nil {
				return fmt.Errorf("source_cidr: %w", err)
			}
		}
	}
	if err := validateShellIdentifier(fw.WGInterface); err != nil {
		return fmt.Errorf("wg_interface: %w", err)
	}
	return nil
}
