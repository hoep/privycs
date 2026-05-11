package main

import (
	"strings"
	"sync"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// QDISC TUNING — fq_codel for veth + tunnel interfaces
// ============================================================================
//
// Privycs's overlay routing for shielded clients traverses multiple veth
// hops and tunnel interfaces. The default `noqueue` qdisc on veth provides
// no buffering or fair queueing, so under nested-tunnel traffic with
// non-trivial RTT to remote VPN exits the path produces tail-drops and
// retransmits that cap multi-stream throughput well below line rate.
//
// fq_codel adds AQM (Controlled Delay) plus per-flow fair scheduling.
// Applying it to:
//
//   - veth host side (v0-*)
//   - veth namespace side (v1-* in each exit namespace)
//   - shielded-client WG interfaces in main NS (wgShield*, ovnShield*)
//
// noticeably improves both single- and multi-stream throughput through
// shielded paths. The change is fully reversible at runtime via
// `tc qdisc del dev <iface> root` and is idempotent across re-apply via
// `tc qdisc replace`.

var fqCodelInitOnce sync.Once

// applyFqCodelQdisc replaces the root qdisc on the given interface with
// fq_codel. If namespace is non-empty the operation runs inside that
// network namespace. Idempotent: tc qdisc replace silently overwrites any
// existing qdisc.
func applyFqCodelQdisc(iface, namespace string) {
	if iface == "" {
		return
	}

	var cmd = []string{"tc", "qdisc", "replace", "dev", iface, "root", "fq_codel"}
	if namespace != "" {
		cmd = append([]string{"ip", "netns", "exec", namespace}, cmd...)
	}

	execCmd := execCommand(cmd[0], cmd[1:]...) // #nosec G204 -- fixed argv from internal constants + iface/namespace from controlled callers
	if out, err := execCmd.CombinedOutput(); err != nil {
		// Log at debug level: failures are common (tc missing on some hosts,
		// veth racing namespace move, etc.). Not having fq_codel is a
		// performance trade-off, not a correctness issue.
		logger.Debug("tc qdisc replace failed for %s (ns=%q): %v (%s)",
			iface, namespace, err, strings.TrimSpace(string(out)))
		return
	}
	logger.Debug("Applied fq_codel qdisc to %s (ns=%q)", iface, namespace)
}

// applyFqCodelToAllOverlayPaths is a one-shot startup pass that walks all
// existing overlay veth pairs and shielded WG interfaces and applies
// fq_codel to each. New veth pairs created by createVethPairByID get
// fq_codel applied during creation, so this pass is only needed once per
// agent process to upgrade veths that were created by older code paths.
//
// Guarded by sync.Once so it runs at most once per agent process lifetime.
// Safe to call from any goroutine that fires after the agent has reached
// steady state (e.g. first domain-routing sync).
func (w *WebSocketAgent) applyFqCodelToAllOverlayPaths() {
	fqCodelInitOnce.Do(func() {
		applied := 0

		// Host side veth interfaces (v0-*).
		hostLinks := execCommand("ip", "-br", "link", "show")
		if out, err := hostLinks.Output(); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				name := firstField(line)
				if name == "" {
					continue
				}
				// Strip @ifNN suffix that ip -br appends to veth interfaces.
				if idx := strings.IndexByte(name, '@'); idx > 0 {
					name = name[:idx]
				}
				if !strings.HasPrefix(name, "v0-") {
					continue
				}
				applyFqCodelQdisc(name, "")
				applied++
			}
		}

		// Per-namespace veth namespace side (v1-*).
		nsList := execCommand("ip", "netns", "list")
		if out, err := nsList.Output(); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				ns := firstField(line)
				if ns == "" {
					continue
				}
				inNs := execCommand("ip", "netns", "exec", ns, "ip", "-br", "link", "show")
				nsOut, nsErr := inNs.Output()
				if nsErr != nil {
					continue
				}
				for _, nl := range strings.Split(string(nsOut), "\n") {
					name := firstField(nl)
					if name == "" {
						continue
					}
					if idx := strings.IndexByte(name, '@'); idx > 0 {
						name = name[:idx]
					}
					if !strings.HasPrefix(name, "v1-") {
						continue
					}
					applyFqCodelQdisc(name, ns)
					applied++
				}
			}
		}

		// Shielded-client WG/OVPN server interfaces in main NS. Pattern: any
		// host-side interface whose name contains "Shield" (case-sensitive,
		// matches wgShield1, ovnShield1 and similar conventions).
		if out, err := hostLinks.Output(); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				name := firstField(line)
				if name == "" {
					continue
				}
				if idx := strings.IndexByte(name, '@'); idx > 0 {
					name = name[:idx]
				}
				if !strings.Contains(name, "Shield") {
					continue
				}
				applyFqCodelQdisc(name, "")
				applied++
			}
		}

		if applied > 0 {
			logger.Info("fq_codel qdisc applied to %d overlay interfaces (one-shot startup pass)", applied)
		}
	})
}

// firstField returns the first whitespace-delimited token of s, or "" if s
// is empty / starts with whitespace only.
func firstField(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' {
			for j := i; j < len(s); j++ {
				if s[j] == ' ' || s[j] == '\t' {
					return s[i:j]
				}
			}
			return s[i:]
		}
	}
	return ""
}
