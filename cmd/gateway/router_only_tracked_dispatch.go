package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// ============================================================================
// WAVE 5 -- ROUTER-ONLY DECLARATIVE PUSHES: SHARED PAYLOAD PROJECTIONS
// ============================================================================
//
// The payload builders below are the single definition of what a tracked push
// carries, and they are called from BOTH ends of the contract:
//
//	the DISPATCH site, to build the command payload from the rows it just wrote;
//	the DLQ FENCE, to re-derive the payload from the rows as they are NOW.
//
// That sharing is the whole reason these fences can be trusted. A fence that
// re-derived the payload with its own copy of the projection would drift from
// the dispatch site on the first schema change, and a drifted fence does not fail
// loudly -- it silently starts refusing every replay (or, worse, admitting stale
// ones). With one function there is nothing to drift.

const (
	// The three WAVE-5 pushes have no single user context to carry, and
	// Command.Validate requires a non-empty initiator on every tracked command
	// ("initiated_by_user_id is required"). Each is reached from BOTH operator
	// handlers and gateway-internal paths -- pushTCPTunnelsToAgent from the tunnel
	// CRUD handlers, PushDNSBlocklistConfigToAgent from the blocklist PUT and from
	// the DNS re-sync, syncServiceDNSToAgent from service CRUD and from the
	// agent-connect sync -- so there is no operator to attribute the reconcile to in
	// the general case.
	//
	// They are attributed to the seeded "system" identity (auth_seeder.go), which is
	// the convention already established for gateway-initiated tracked work; see
	// trackedPKIInitiatorUserID (ipsec_pki_api.go), whose helpers are called from
	// both operator handlers and background reconcilers for the same reason.
	trackedRouterPushInitiatorUserID   = "system"
	trackedRouterPushInitiatorUsername = "system"
)

// dnsBlocklistCommandPayload projects a dns_blocklist_config row into the exact
// payload the agent's dnsBlocklistConfigCommand reads.
//
// The keys are the agent's `blocklist_*` spelling, NOT the column names: this
// payload is nested under "config" on the wire and extractDNSBlocklistConfig
// looks for these five names. Renaming one here without renaming it there makes
// the agent see a push with no recognized fields and reject it.
func dnsBlocklistCommandPayload(cfg *DNSBlocklistConfig) CommandPayload {
	return CommandPayload{
		"config": map[string]interface{}{
			"blocklist_enabled":        cfg.Enabled,
			"blocklist_sources":        cfg.Sources,
			"blocklist_frequency":      cfg.UpdateFrequency,
			"blocklist_custom_sources": cfg.CustomSources,
			"blocklist_allowlist":      cfg.AllowlistDomains,
		},
	}
}

// tcpTunnelsCommandPayload projects an agent's TCP tunnels into the exact
// payload the agent's tcpTunnelsSyncCommand reads.
//
// It filters to ENABLED tunnels, mirroring pushTCPTunnelsToAgent: a disabled
// tunnel is one the operator asked to be torn down, and the agent's reconcile
// stops every tunnel absent from this list. Callers that pass rows straight from
// a `WHERE enabled = true` query are unaffected by the filter; it is repeated
// here so the projection is correct regardless of how the rows were fetched.
//
// The list is always non-nil so an empty tunnel set marshals as [] rather than
// null -- the agent gates on `tunnels` being a JSON array, and null is not one.
// An agent with every tunnel disabled is a legitimate desired state that must
// still reconcile (it tears the last tunnel down), so it has to survive the gate.
func tcpTunnelsCommandPayload(tunnels []TCPTunnel) CommandPayload {
	tunnelList := make([]map[string]interface{}, 0, len(tunnels))
	for _, t := range tunnels {
		if !t.Enabled {
			continue
		}
		tunnelList = append(tunnelList, map[string]interface{}{
			"tcp_port":       t.TCPPort,
			"wg_port":        t.WGPort,
			"interface_name": t.InterfaceName,
		})
	}
	return CommandPayload{"tunnels": tunnelList}
}

// serviceDNSCommandPayload projects the service-DNS view into the exact payload
// the agent's serviceDNSSyncCommand reads.
//
// Unlike the two above this has NO fence counterpart, and deliberately so -- see
// the dlqNeverRetryCommandTypes entry for service.dns.sync. It exists only to
// keep the dispatch site's payload construction in one named place.
func serviceDNSCommandPayload(
	entries []ServiceDNSEntry,
	domainSuffix string,
	domainSuffixes []string,
	globalRecords []InternalDNSRecord,
	nginxIP string,
) CommandPayload {
	return CommandPayload{
		"dns_entries":             entries,
		"domain_suffix":           domainSuffix,
		"domain_suffixes":         domainSuffixes,
		"global_internal_records": globalRecords,
		"nginx_ip":                nginxIP,
	}
}

// trackedPayloadsEquivalent reports whether a freshly derived payload and a
// payload recovered from a dead-letter entry describe the same desired state.
//
// It compares CANONICAL JSON rather than the Go values, because the two sides
// are never the same Go types even when they mean the same thing: the queued
// payload has been through the database and back, so its numbers are float64 and
// its structs are map[string]interface{}, while the freshly derived one still
// has int and the original struct. reflect.DeepEqual reports those unequal, which
// would make the fence refuse EVERY replay -- a fence that never holds is not a
// safe fence, it is a silently disabled one.
//
// json.Marshal fixes both halves at once: it sorts map keys, and it renders an
// integral float64 identically to the int it came from (8443 both ways, never
// "8443.0"). Slice order is preserved and is deterministic on both sides, since
// the projection is built from an ORDER BY.
func trackedPayloadsEquivalent(derived CommandPayload, queued map[string]interface{}) (bool, error) {
	derivedJSON, err := canonicalPayloadJSON(derived)
	if err != nil {
		return false, fmt.Errorf("failed to canonicalize derived payload: %w", err)
	}
	queuedJSON, err := canonicalPayloadJSON(queued)
	if err != nil {
		return false, fmt.Errorf("failed to canonicalize queued payload: %w", err)
	}
	return bytes.Equal(derivedJSON, queuedJSON), nil
}

// canonicalPayloadJSON round-trips a payload through JSON twice: once to render
// it, once to re-parse and re-render it.
//
// The second pass is what makes the two sides comparable. A single Marshal of the
// derived payload keeps its Go types (a []ServiceDNSEntry struct, an int), while
// the queued side is already generic maps and float64s. Re-parsing the derived
// JSON into interface{} collapses it to exactly the generic shape the queued side
// has, so a subsequent Marshal of both produces byte-identical output for equal
// values.
func canonicalPayloadJSON(payload map[string]interface{}) ([]byte, error) {
	first, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var generic interface{}
	if err := json.Unmarshal(first, &generic); err != nil {
		return nil, err
	}
	return json.Marshal(generic)
}
