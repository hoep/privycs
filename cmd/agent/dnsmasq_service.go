package main

import "sync"

// dnsmasqServiceMu serializes every `systemctl <verb> dnsmasq` of the agent.
//
// Several parts restart or reload dnsmasq on their own (blocklist, allowlist,
// custom records, service records, domain routing ipsets, base config, the
// DNS site settings, resolver block, FD limit). Within one DNS sync they can
// run at the same moment, and a `systemctl restart` that arrives while a start
// is still in progress aborts it: on agent-privycs-us (2026-12-18) three
// concurrent restarts all failed with "a fatal signal was delivered to the
// control process" and dnsmasq stayed down for about a minute.
var dnsmasqServiceMu sync.Mutex

// dnsmasqService runs `systemctl <verb> dnsmasq` (verb: restart, reload) one
// at a time and returns its combined output.
func dnsmasqService(verb string) ([]byte, error) {
	dnsmasqServiceMu.Lock()
	defer dnsmasqServiceMu.Unlock()
	return execCommand("systemctl", verb, "dnsmasq").CombinedOutput() // #nosec G204 -- verb is a constant at every call site
}
