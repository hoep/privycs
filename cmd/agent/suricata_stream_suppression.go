package main

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// Suricata stream-engine anomaly suppression.
//
// On a forwarding/NAT gateway, Suricata monitoring the WAN interface sees
// asymmetric / NAT'd TCP flows it cannot fully track (it observes one direction,
// or starts mid-flow). Its built-in stream engine then fires "SYN resend with
// different seq", "invalid ack" etc. (SID 2210000-2210099) by the tens of
// thousands per day. These are tracking artefacts of monitoring transit traffic,
// NOT threats — but they drown the security-event feed and bloat the database.
//
// We suppress that whole SID block via Suricata's threshold.config. The
// threshold-file directive is commented out in the stock suricata.yaml, so we
// also activate it (which requires a restart, since suricata.yaml is read only
// at startup); subsequent threshold.config changes are picked up by a
// rule reload.

const (
	suricataThresholdConfigPath = "/etc/suricata/threshold.config"
	streamSuppressBegin         = "# >>> privycs stream-event suppression >>>"
	streamSuppressEnd           = "# <<< privycs stream-event suppression <<<"

	streamSuppressSIDLow  = 2210000
	streamSuppressSIDHigh = 2210099
)

// noiseSuppressSIDs are individual signatures suppressed alongside the stream
// block, for the same reason: they fire per packet and carry no threat signal.
//
//	2100366  GPL ICMP PING *NIX (classtype misc-activity). One continuous ping
//	         produced 84,339 alerts in 24h on one agent -- one per packet, all in
//	         a single flow -- 72% of all alerts, plus 82 auto-bans for a ping.
var noiseSuppressSIDs = []int{2100366}

// ensureSuricataStreamEventSuppression is idempotent and safe to call on every
// agent start. It activates threshold.config (restarting Suricata once if it had
// to change suricata.yaml) and writes the managed suppress block.
func ensureSuricataStreamEventSuppression() {
	if !isSuricataInstalled() {
		return
	}

	changedBlock := writeStreamSuppressBlock()
	activatedFile := activateThresholdFile()

	switch {
	case activatedFile:
		// The threshold-file directive lives in suricata.yaml (read only at
		// startup) — a restart is required before threshold.config is loaded.
		if out, err := execCommand("systemctl", "restart", "suricata").CombinedOutput(); err != nil {
			logger.Warning("Failed to restart Suricata for stream-event suppression: %v (%s)",
				err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Suricata restarted to activate stream-event suppression")
		}
	case changedBlock:
		// threshold-file already active → a reload loads rules + thresholds.
		if err := reloadSuricataService(); err != nil {
			logger.Warning("Suricata not reloaded for updated stream-event suppression: %v", err)
		} else {
			logger.Info("Reloaded Suricata for updated stream-event suppression")
		}
	}
}

// activateThresholdFile uncomments the threshold-file directive in suricata.yaml
// if necessary. Returns true only if it changed the file (restart needed).
func activateThresholdFile() bool {
	data, err := readFileWithSudo(suricataConfigPath)
	if err != nil {
		return false
	}
	yaml := string(data)

	const commented = "# threshold-file: /etc/suricata/threshold.config"
	const active = "threshold-file: /etc/suricata/threshold.config"

	// Already active (uncommented anywhere)?
	for _, line := range strings.Split(yaml, "\n") {
		if strings.TrimSpace(line) == active {
			return false
		}
	}
	if !strings.Contains(yaml, commented) {
		// Not present in the expected stock form — do not guess, leave it alone.
		return false
	}

	yaml = strings.Replace(yaml, commented, active, 1)
	if err := writeFileWithSudo(suricataConfigPath, []byte(yaml), 0644); err != nil {
		logger.Warning("Failed to activate threshold-file in suricata.yaml: %v", err)
		return false
	}
	logger.Info("Activated threshold-file in suricata.yaml")
	return true
}

// writeStreamSuppressBlock writes the managed suppress block into
// threshold.config, preserving any content outside the markers. Returns true if
// the file changed.
func writeStreamSuppressBlock() bool {
	var block strings.Builder
	block.WriteString(streamSuppressBegin + "\n")
	block.WriteString("# Stream-engine anomaly events are noise on a forwarding/NAT gateway\n")
	block.WriteString("# (asymmetric TCP flows Suricata cannot track). Not threats.\n")
	for sid := streamSuppressSIDLow; sid <= streamSuppressSIDHigh; sid++ {
		fmt.Fprintf(&block, "suppress gen_id 1, sig_id %d\n", sid)
	}
	block.WriteString("# Per-packet informational signatures (see noiseSuppressSIDs).\n")
	for _, sid := range noiseSuppressSIDs {
		fmt.Fprintf(&block, "suppress gen_id 1, sig_id %d\n", sid)
	}
	block.WriteString(streamSuppressEnd + "\n")

	existing, _ := readFileWithSudo(suricataThresholdConfigPath)
	cleaned := stripBetweenMarkers(string(existing), streamSuppressBegin, streamSuppressEnd)

	desired := strings.TrimRight(cleaned, "\n")
	if desired != "" {
		desired += "\n\n"
	}
	desired += block.String()

	if string(existing) == desired {
		return false
	}
	if err := writeFileWithSudo(suricataThresholdConfigPath, []byte(desired), 0644); err != nil {
		logger.Warning("Failed to write Suricata threshold.config: %v", err)
		return false
	}
	logger.Info("Wrote Suricata stream-event suppression (SID %d-%d, plus %v) to %s",
		streamSuppressSIDLow, streamSuppressSIDHigh, noiseSuppressSIDs, suricataThresholdConfigPath)
	return true
}

// stripBetweenMarkers removes a previously-written managed block (inclusive of
// both markers). Returns the input unchanged if the markers are absent.
func stripBetweenMarkers(s, begin, end string) string {
	bi := strings.Index(s, begin)
	if bi < 0 {
		return s
	}
	ei := strings.Index(s, end)
	if ei < 0 || ei < bi {
		return s[:bi]
	}
	return s[:bi] + s[ei+len(end):]
}
