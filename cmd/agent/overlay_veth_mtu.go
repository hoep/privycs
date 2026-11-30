package main

import "github.com/hoep/privycs/pkg/logger"

// overlayVethMTU is the MTU of the veth pair between the host and a WireGuard
// exit namespace. It equals the shielded client MTU (1280).
//
// With a larger veth MTU, a reply from the internet that is too big for the
// client tunnel crosses the veth and is rejected by the HOST. The host sends
// the ICMP "fragmentation needed" from its main routing table, out of the
// public interface and with the host address, so the remote sender never
// receives it and path MTU discovery stalls for that connection. At 1280 the
// namespace rejects the packet itself and the ICMP leaves through the exit's
// provider tunnel with the correct NAT.
const overlayVethMTU = "1280"

// applyOverlayVethMTU sets overlayVethMTU on both ends of an exit's veth pair.
// It is called on creation and on every (re)start of an existing pair, so pairs
// created by older agents converge without being rebuilt. Changing the MTU of a
// live link does not interrupt traffic. Failures are logged, never fatal: a
// wrong MTU degrades PMTU discovery but does not break the exit.
func applyOverlayVethMTU(namespace, vethHost, vethNs string) {
	// #nosec G204 -- veth names are derived from validated integer peer IDs
	if out, err := execCommand("ip", "link", "set", vethHost, "mtu", overlayVethMTU).CombinedOutput(); err != nil {
		logger.Warning("Failed to set MTU %s on %s: %v, output: %s", overlayVethMTU, vethHost, err, string(out))
	}
	// #nosec G204 -- namespace has a fixed prefix plus a validated peer name
	if out, err := execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", vethNs, "mtu", overlayVethMTU).CombinedOutput(); err != nil {
		logger.Warning("Failed to set MTU %s on %s in %s: %v, output: %s", overlayVethMTU, vethNs, namespace, err, string(out))
	}
}
