package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// iptables-restore hands all rules to the kernel in one message. In a container
// the size of that message is limited (net.core.wmem_max of its host), and a
// site with many clients exceeds it: "sendmsg() failed: Message too long". The
// rules are then loaded in parts.

// restorePartRules is how many rules one part has. The usual limit takes several
// times as many.
const restorePartRules = 200

// errRestoreTooLong: the rules do not fit into one message.
var errRestoreTooLong = errors.New("too many rules for one message")

// runRestore applies lines to the filter table in one step. Rules of chains that
// the lines do not name stay.
func runRestore(restoreCmd string, lines []string) error {
	cmd := execCommand(restoreCmd, "--noflush")
	cmd.Stdin = strings.NewReader("*filter\n" + strings.Join(lines, "\n") + "\nCOMMIT\n")
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	if strings.Contains(string(out), "Message too long") {
		return fmt.Errorf("%s: %w", restoreCmd, errRestoreTooLong)
	}
	return fmt.Errorf("%s failed: %w (%s)", restoreCmd, err, strings.TrimSpace(string(out)))
}

// applyAccessRulesInParts replaces the content of the PRIVYCS-ACCESS chain by
// jumps to chains that hold the rules, PRIVYCS-ACCESS-A1, -A2 and so on. They are
// filled while nothing refers to them; the jumps then change in one step, so the
// old rules apply until the new ones are complete. The next time the names with
// the other letter are used.
func applyAccessRulesInParts(iptablesCmd string, ruleLines []string) error {
	// A missing chain is created below; there are no old parts then.
	current, _ := execCommand(iptablesCmd, "-S", privycsAccessChain).Output()
	old := accessPartChains(string(current))
	letter := "A"
	if len(old) > 0 && strings.HasPrefix(old[0], privycsAccessChain+"-A") {
		letter = "B"
	}

	main := []string{":" + privycsAccessChain + " - [0:0]"}
	for start := 0; start < len(ruleLines); start += restorePartRules {
		chain := fmt.Sprintf("%s-%s%d", privycsAccessChain, letter, len(main))
		part := []string{":" + chain + " - [0:0]"}
		for _, line := range ruleLines[start:min(start+restorePartRules, len(ruleLines))] {
			part = append(part, "-A "+chain+strings.TrimPrefix(line, "-A "+privycsAccessChain))
		}
		if err := runRestore(iptablesCmd+"-restore", part); err != nil {
			return err
		}
		main = append(main, "-A "+privycsAccessChain+" -j "+chain)
	}
	if err := runRestore(iptablesCmd+"-restore", main); err != nil {
		return err
	}
	removeAccessParts(iptablesCmd, old)
	return nil
}

// accessPartChains returns the parts that the PRIVYCS-ACCESS chain jumps to,
// given the output of "iptables -S PRIVYCS-ACCESS".
func accessPartChains(rules string) []string {
	var chains []string
	for _, line := range strings.Split(rules, "\n") {
		chain, isPart := strings.CutPrefix(strings.TrimSpace(line), "-A "+privycsAccessChain+" -j ")
		if isPart && isAccessPart(chain) {
			chains = append(chains, chain)
		}
	}
	return chains
}

func isAccessPart(chain string) bool {
	return strings.HasPrefix(chain, privycsAccessChain+"-")
}

// removeAccessParts deletes parts nothing refers to any more. One that stays is
// harmless: no packet reaches it, and it is emptied when its name is used again.
func removeAccessParts(iptablesCmd string, chains []string) {
	for _, chain := range chains {
		for _, option := range []string{"-F", "-X"} {
			if out, err := execCommand(iptablesCmd, option, chain).CombinedOutput(); err != nil {
				logger.Debug("%s %s %s: %v (%s)", iptablesCmd, option, chain, err, strings.TrimSpace(string(out)))
			}
		}
	}
}

// restoreMergedInParts applies the input of mergeFilterTables in parts: first the
// chains of the agent, then in one step the built-in chains that lead to them. If
// a part fails, the chains are emptied again, as a chain with rules counts as set
// up at the next try.
func restoreMergedInParts(restoreCmd, input string) error {
	var chains, own, builtin []string
	for _, line := range strings.Split(input, "\n") {
		fields := strings.Fields(line)
		switch {
		case strings.HasPrefix(line, ":"):
			chains = append(chains, line)
		case len(fields) < 2:
		case strings.HasPrefix(fields[1], firewallOwnChain):
			own = append(own, line)
		default:
			builtin = append(builtin, line)
		}
	}
	apply := func() error {
		if err := runRestore(restoreCmd, chains); err != nil {
			return err
		}
		for start := 0; start < len(own); start += restorePartRules {
			if err := runRestore(restoreCmd, own[start:min(start+restorePartRules, len(own))]); err != nil {
				return err
			}
		}
		return runRestore(restoreCmd, builtin)
	}
	err := apply()
	if err != nil {
		if undo := runRestore(restoreCmd, chains); undo != nil {
			logger.Warning("Firewall chains not emptied after a failed restore: %v", undo)
		}
	}
	return err
}
