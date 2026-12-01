package main

import (
	"regexp"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// strayRecoveryVethPattern matches the host end of the veth pairs that older
// agents created by mistake during health recovery: the repair looked for
// "veth0-<id>" / "veth1-<id>" instead of the real "v0-<id>" / "v1-<id>",
// never found them, and added a second pair under the wrong names. Those
// pairs never received an IPv4 address and carry no traffic. Names such as
// "veth0-p<id>" belong to other code and do not match.
var strayRecoveryVethPattern = regexp.MustCompile(`^veth0-[0-9]+$`)

// removeStrayRecoveryVethPairs deletes those leftover pairs. Deleting the host
// end removes the namespace end as well. A pair that has an IPv4 address is
// left alone, because then something else is using it. Returns the number of
// pairs removed.
func removeStrayRecoveryVethPairs() int {
	out, err := execCommand("ip", "-o", "link", "show", "type", "veth").Output()
	if err != nil {
		logger.Debug("Stray veth sweep: cannot list veth links: %v", err)
		return 0
	}

	removed := 0
	for _, line := range strings.Split(string(out), "\n") {
		// Format: "261: veth0-35059@if260: <BROADCAST,...> ..."
		fields := strings.SplitN(line, ": ", 3)
		if len(fields) < 2 {
			continue
		}
		name := strings.SplitN(fields[1], "@", 2)[0]
		if !strayRecoveryVethPattern.MatchString(name) {
			continue
		}
		// #nosec G204 -- name matched ^veth0-[0-9]+$
		addrs, err := execCommand("ip", "-4", "-o", "addr", "show", "dev", name).Output()
		if err != nil || strings.TrimSpace(string(addrs)) != "" {
			logger.Warning("Stray veth sweep: keeping %s (has an IPv4 address or cannot be read)", name)
			continue
		}
		// #nosec G204 -- name matched ^veth0-[0-9]+$
		if out, err := execCommand("ip", "link", "delete", name).CombinedOutput(); err != nil {
			logger.Warning("Stray veth sweep: failed to delete %s: %v, output: %s", name, err, string(out))
			continue
		}
		removed++
	}
	if removed > 0 {
		logger.Info("Stray veth sweep: removed %d leftover recovery veth pairs", removed)
	}
	return removed
}
