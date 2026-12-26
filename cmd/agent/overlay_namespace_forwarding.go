package main

import (
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// enableNamespaceForwarding lets an exit's namespace pass on the traffic of
// devices. A new namespace takes the IPv4 setting from the first namespace of the
// kernel, not from this server: in a container that is the host, where forwarding
// may be off. The exit then looked healthy (its check starts inside the
// namespace) while no device got through.
func enableNamespaceForwarding(namespace string) {
	out, err := execCommand("ip", "netns", "exec", namespace, "sysctl", "-w", "net.ipv4.ip_forward=1").CombinedOutput() // #nosec G204 -- validated name
	if err != nil {
		logger.Warning("Forwarding not enabled in %s, devices cannot use this exit: %v (%s)", namespace, err, strings.TrimSpace(string(out)))
	}
}
