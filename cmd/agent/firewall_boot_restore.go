package main

// What a site blocks is back before the gateway answers.
//
// The rules of the firewall and the ipsets live in kernel memory only. After a
// reboot a site used to forward and accept everything until it had reached the
// gateway and received its rules again; with the gateway out of reach it stayed
// that way. The agent therefore keeps a copy of the filter tables and puts its
// own rules back at the first start after a boot. The gateway sends the current
// rules as soon as the site is connected.
//
// Rules of others (Docker, ufw, fail2ban, PostUp of an interface, the admin)
// are not restored: whoever made them brings them back, or wanted them gone.
// Hosts that restore the firewall themselves are left alone.

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

const (
	firewallCopyInterval = 5 * time.Minute
	// firewallCopySetsAge is how old the copy of the sets may get while the
	// rules stay the same. The sets count down, so they always differ.
	firewallCopySetsAge = time.Hour
	firewallOwnChain    = "PRIVYCS"
)

var (
	firewallCopyDir = "/etc/privycs/firewall"
	// firewallRestoredMark is gone after a boot. The clock would not do: hosts
	// without a battery start with a time in the past.
	firewallRestoredMark = "/run/privycs-firewall-restored"
	// firewallCopyEnabled keeps tests away from the firewall of the host.
	firewallCopyEnabled = !testing.Testing()
	// hostFirewallRestoreUnits restore /etc/iptables, which the agent fills as
	// well, see persistIPTablesRules.
	hostFirewallRestoreUnits = []string{
		iptablesRestoreUnit,
		"/etc/systemd/system/multi-user.target.wants/netfilter-persistent.service",
	}
)

// firewallFamilies are the two filter tables: command prefix and file name.
var firewallFamilies = []struct{ command, file string }{
	{"iptables", "filter.v4"},
	{"ip6tables", "filter.v6"},
}

const firewallSetsFile = "ipsets"

func hostRestoresFirewall() bool {
	for _, unit := range hostFirewallRestoreUnits {
		if _, err := os.Stat(unit); err == nil {
			return true
		}
	}
	return false
}

// restoreFirewallAfterBoot puts the agent's rules back if this is the first start
// since the host booted. Only then: a restart of the agent must not bring back
// what the gateway has removed since.
func restoreFirewallAfterBoot() {
	if !firewallCopyEnabled || hostRestoresFirewall() {
		return
	}
	if _, err := os.Stat(firewallRestoredMark); err == nil {
		return
	}
	failed := false
	for _, family := range firewallFamilies {
		path := filepath.Join(firewallCopyDir, family.file)
		saved, err := os.ReadFile(path) // #nosec G304 -- fixed path
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			logger.Warning("Firewall copy %s: %v", path, err)
			failed = true
			continue
		}
		count, err := restoreFilterTable(family.command, string(saved))
		if err != nil {
			logger.Error("Firewall rules of the last run not restored (%s): %v", family.command, err)
			failed = true
			continue
		}
		logger.Info("Firewall: %d rules of the last run restored after the boot (%s)", count, family.command)
	}
	if failed {
		return
	}
	if out, err := execCommand("touch", firewallRestoredMark).CombinedOutput(); err != nil {
		logger.Warning("touch %s: %v (%s)", firewallRestoredMark, err, strings.TrimSpace(string(out)))
	}
}

func restoreFilterTable(command, saved string) (int, error) {
	live, err := execCommand(command+"-save", "-t", "filter").Output()
	if err != nil {
		return 0, fmt.Errorf("%s-save: %w", command, err)
	}
	input, sets, count := mergeFilterTables(saved, string(live))
	if count == 0 {
		return 0, nil
	}
	restoreIPSets(sets)
	cmd := execCommand(command+"-restore", "--noflush", "-w", "5")
	cmd.Stdin = strings.NewReader(input)
	if out, err := cmd.CombinedOutput(); err != nil {
		if strings.Contains(string(out), "Message too long") {
			return count, restoreMergedInParts(command+"-restore", input)
		}
		return 0, fmt.Errorf("%s-restore: %w (%s)", command, err, strings.TrimSpace(string(out)))
	}
	return count, nil
}

// restoreIPSets loads the named sets from the copy. A set that exists already
// has been filled by its owner.
func restoreIPSets(names map[string]bool) {
	if len(names) == 0 {
		return
	}
	existing, err := execCommand("ipset", "list", "-n").Output()
	if err != nil {
		logger.Warning("ipset list: %v", err)
		return
	}
	for _, name := range strings.Fields(string(existing)) {
		delete(names, name)
	}
	saved, err := os.ReadFile(filepath.Join(firewallCopyDir, firewallSetsFile)) // #nosec G304 -- fixed path
	if err != nil {
		logger.Warning("Copy of the ipsets: %v", err)
		return
	}
	var input strings.Builder
	for _, line := range strings.Split(string(saved), "\n") {
		if fields := strings.Fields(line); len(fields) > 1 && names[fields[1]] {
			input.WriteString(line + "\n")
		}
	}
	if input.Len() == 0 {
		return
	}
	cmd := execCommand("ipset", "restore", "-exist")
	cmd.Stdin = strings.NewReader(input.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		logger.Warning("ipset restore: %v (%s)", err, strings.TrimSpace(string(out)))
	}
}

// filterTable is the content of "iptables-save -t filter".
type filterTable struct {
	chains []string            // in the order of the file
	rules  map[string][]string // by chain, whole lines
}

func parseFilterTable(text string) filterTable {
	t := filterTable{rules: map[string][]string{}}
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		switch {
		case len(fields) == 0:
		case strings.HasPrefix(line, ":"):
			t.chains = append(t.chains, strings.TrimPrefix(fields[0], ":"))
		case fields[0] == "-A" && len(fields) > 1:
			t.rules[fields[1]] = append(t.rules[fields[1]], strings.TrimSpace(line))
		}
	}
	return t
}

// isOwnFilterRule reports whether the agent made a rule in a built-in chain that
// blocks, or lets pass what the next one blocks.
func isOwnFilterRule(line string) bool {
	fields := strings.Fields(line)
	for i, field := range fields[:len(fields)-1] {
		value := strings.Trim(fields[i+1], `"`)
		switch field {
		case "-j", "-g":
			if strings.HasPrefix(value, firewallOwnChain) {
				return true
			}
		case "--match-set":
			if isOwnFirewallSet(value) {
				return true
			}
		case "--comment":
			if strings.HasPrefix(strings.ToLower(value), "privycs") {
				return true
			}
		case "--dport": // the DNS server is not open to everybody
			if fields[1] == "INPUT" && (value == "53" || value == "5353") {
				return true
			}
		}
	}
	return false
}

func isOwnFirewallSet(name string) bool {
	return strings.HasPrefix(name, firewallOwnChain) || name == "crowdsec-blacklists" || name == "crowdsec6-blacklists"
}

// mergeFilterTables returns the input for "iptables-restore --noflush" that adds
// the agent's rules of the saved table to the live one, the sets they use and how
// many there are. Every live rule stays. The order is that of the saved table, as
// a rule that blocks is worth nothing behind one that accepts; live rules it does
// not have come last. The input is applied in one step.
func mergeFilterTables(savedText, liveText string) (string, map[string]bool, int) {
	saved, live := parseFilterTable(savedText), parseFilterTable(liveText)
	var chains, rules strings.Builder
	sets := map[string]bool{}
	restored := 0
	restore := func(line string) {
		fields := strings.Fields(line)
		for i, field := range fields[:len(fields)-1] {
			if field == "--match-set" {
				sets[fields[i+1]] = true
			}
		}
		rules.WriteString(line + "\n")
		restored++
	}

	for _, chain := range saved.chains {
		if strings.HasPrefix(chain, firewallOwnChain) {
			if len(live.rules[chain]) == 0 { // else it was set up since the boot
				fmt.Fprintf(&chains, ":%s - [0:0]\n", chain)
				for _, line := range saved.rules[chain] {
					restore(line)
				}
			}
			continue
		}
		if chain != "INPUT" && chain != "FORWARD" && chain != "OUTPUT" {
			continue
		}
		left := map[string]int{}
		for _, line := range live.rules[chain] {
			left[line]++
		}
		seen := map[string]bool{}
		missing := false
		for _, line := range saved.rules[chain] {
			missing = missing || left[line] == 0 && isOwnFilterRule(line)
		}
		if !missing {
			continue
		}
		fmt.Fprintf(&rules, "-F %s\n", chain)
		for _, line := range saved.rules[chain] {
			if seen[line] {
				continue
			}
			seen[line] = true
			if left[line] == 0 {
				if isOwnFilterRule(line) {
					restore(line)
				}
				continue
			}
			for ; left[line] > 0; left[line]-- {
				rules.WriteString(line + "\n")
			}
		}
		for _, line := range live.rules[chain] {
			if left[line] > 0 {
				left[line]--
				rules.WriteString(line + "\n")
			}
		}
	}
	return "*filter\n" + chains.String() + rules.String() + "COMMIT\n", sets, restored
}

// keepFirewallCopy updates the copy as long as the agent runs. Not at once: right
// after a start the gateway has not sent everything yet.
func keepFirewallCopy(ctx context.Context) {
	if !firewallCopyEnabled {
		return
	}
	ticker := time.NewTicker(firewallCopyInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			saveFirewallCopy()
		}
	}
}

func saveFirewallCopy() {
	if hostRestoresFirewall() {
		return
	}
	// While the host shuts down the interfaces take their rules with them.
	if state, _ := execCommand("systemctl", "is-system-running").Output(); strings.TrimSpace(string(state)) == "stopping" {
		return
	}
	changed := false
	for _, family := range firewallFamilies {
		out, err := execCommand(family.command+"-save", "-t", "filter").Output()
		if err != nil {
			logger.Debug("%s-save: %v", family.command, err)
			continue
		}
		// The gateway has not sent its rules yet and those of the last run could
		// not be restored: the copy is all there is.
		if !hasOwnChain(string(out)) {
			have, err := os.ReadFile(filepath.Join(firewallCopyDir, family.file)) // #nosec G304 -- fixed path
			if err == nil && hasOwnChain(string(have)) {
				continue
			}
		}
		wrote, err := writeFirewallCopy(family.file, withoutCounters(out))
		if err != nil {
			logger.Warning("Copy of the firewall rules: %v", err)
			return
		}
		changed = changed || wrote
	}
	info, err := os.Stat(filepath.Join(firewallCopyDir, firewallSetsFile))
	if !changed && err == nil && time.Since(info.ModTime()) < firewallCopySetsAge {
		return
	}
	out, err := execCommand("ipset", "save").Output()
	if err != nil {
		logger.Debug("ipset save: %v", err) // a host without ipset has no rules with sets
		return
	}
	var own bytes.Buffer
	for _, line := range strings.Split(string(out), "\n") {
		if fields := strings.Fields(line); len(fields) > 1 && isOwnFirewallSet(fields[1]) {
			own.WriteString(line + "\n")
		}
	}
	if _, err := writeFirewallCopy(firewallSetsFile, own.String()); err != nil {
		logger.Warning("Copy of the ipsets: %v", err)
	}
}

func hasOwnChain(saved string) bool {
	return strings.Contains(saved, "\n:"+firewallOwnChain)
}

// withoutCounters drops what changes with every packet.
func withoutCounters(saved []byte) string {
	var out strings.Builder
	for _, line := range strings.Split(string(saved), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, ":") {
			line, _, _ = strings.Cut(line, " [")
			line += " [0:0]"
		}
		out.WriteString(line + "\n")
	}
	return strings.TrimRight(out.String(), "\n") + "\n"
}

// writeFirewallCopy replaces a file of the copy if its content changed.
func writeFirewallCopy(name, content string) (bool, error) {
	path := filepath.Join(firewallCopyDir, name)
	have, err := os.ReadFile(path) // #nosec G304 -- fixed path
	if err == nil && string(have) == content {
		return false, nil
	}
	// For the user of the agent only: the rules name clients and networks.
	if out, err := execCommand("install", "-d", "-m", "0700", "-o", strconv.Itoa(os.Getuid()), firewallCopyDir).CombinedOutput(); err != nil {
		return false, fmt.Errorf("directory %s: %w (%s)", firewallCopyDir, err, strings.TrimSpace(string(out)))
	}
	if err := writeFileAsRoot(path+".tmp", content); err != nil {
		return false, err
	}
	if out, err := execCommand("mv", "-f", path+".tmp", path).CombinedOutput(); err != nil {
		return false, fmt.Errorf("mv %s: %w (%s)", path, err, strings.TrimSpace(string(out)))
	}
	return true, nil
}
