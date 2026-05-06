package main

import (
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// assertOverlayDefaultsAligned reads the v4 and v6 default routes from
// `tableNum` and logs a CRITICAL warning if they don't point to the same
// outgoing device.
//
// The invariant: every overlay routing table (overlay_client_<id> for WG/
// IPSec/cross-protocol) MUST have its v4 and v6 default routes pointing
// to the same exit namespace veth. If they diverge, the client's IPv4
// traffic leaves through one namespace's WG tunnel and IPv6 through
// another — the client sees two different public IPs/ASs and apps that
// bind v4↔v6 sessions (Cloudflare bot fight, banking, captcha) break
// silently. Observed in production 2026-05-06.
//
// This function does NOT attempt repair — it's a tripwire. The setup
// functions are responsible for keeping the invariant; this just makes
// drift visible the moment it happens, instead of waiting for a user
// report. No-op (no log) when both defaults are aligned.
func (w *WebSocketAgent) assertOverlayDefaultsAligned(tableNum int) {
	table := strconv.Itoa(tableNum)

	v4Out := readDefaultDev("ip", "route", "show", "default", "table", table)
	v6Out := readDefaultDev("ip", "-6", "route", "show", "default", "table", table)

	// Both empty: no defaults installed yet (e.g., during teardown). Not a drift.
	if v4Out == "" && v6Out == "" {
		return
	}

	// One side missing: drift. The setup functions install both unconditionally
	// since 2026-05-06; a missing side means a previous setup didn't complete
	// or a removal half-finished.
	if v4Out == "" || v6Out == "" {
		logger.Warning("OVERLAY-INVARIANT-DRIFT: table %s has v4=%q v6=%q (one side missing) — client may leak v6 to ISP or v4 to wrong exit",
			table, v4Out, v6Out)
		return
	}

	if v4Out != v6Out {
		logger.Warning("OVERLAY-INVARIANT-DRIFT: table %s v4 default → %s but v6 default → %s — client traffic split across exits, asymmetric public IPs (apps that pin v4↔v6 will break)",
			table, v4Out, v6Out)
	}
}

// readDefaultDev runs an `ip route show default table N` (or `ip -6 ...`)
// and returns the outgoing device name from the first matching line, or
// empty string if no default exists or the command fails.
//
// Output line format examples:
//
//	default via 10.200.5.146 dev v0-32904
//	default via fe80::... dev v0-32904 metric 1024 pref medium
//	default dev AT-VIE-MV-101 scope link
//
// We extract the token after "dev". This is the ground-truth identity
// of which exit namespace this table routes to.
func readDefaultDev(args ...string) string {
	out, err := execCommand(args[0], args[1:]...).Output() // #nosec G204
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
