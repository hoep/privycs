package main

// What is saved in /etc/iptables for the next boot.
//
// The host restores the file, and then every WireGuard interface runs its PostUp
// commands, which add their rules once more. Saving the live rules as they are
// gave each of these rules one more copy per reboot.

import (
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// wireguardConfigDirs hold the configurations of wg-quick and awg-quick.
var wireguardConfigDirs = []string{"/etc/wireguard", "/etc/amnezia/amneziawg"}

// firewallRepeatable are rules that count packets or time: two of them are not
// the same as one.
var firewallRepeatable = regexp.MustCompile(`-m (limit|hashlimit|recent|statistic|quota|connlimit|connbytes)\b`)

// firewallFinalTarget: a packet that meets such a rule goes no further in the
// chain, so a second copy of the rule is never reached.
var firewallFinalTarget = regexp.MustCompile(` -j (ACCEPT|DROP|REJECT|RETURN|MASQUERADE|SNAT|DNAT)\b`)

// withoutRepeatedRules drops rules from the output of iptables-save that an
// earlier rule of the same chain makes superfluous, and those in hooks.
func withoutRepeatedRules(saved string, hooks map[string]bool) string {
	var out strings.Builder
	table := ""
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimRight(saved, "\n"), "\n") {
		if strings.HasPrefix(line, "*") {
			table = line[1:]
			clear(seen)
		}
		if strings.HasPrefix(line, "-A ") {
			if hooks[table+" "+line] {
				continue
			}
			if firewallFinalTarget.MatchString(line) && !firewallRepeatable.MatchString(line) {
				if seen[line] {
					continue
				}
				seen[line] = true
			}
		}
		out.WriteString(line + "\n")
	}
	return out.String()
}

// uniqueRules returns the rules without repetitions. Only for chains whose rules
// all accept, drop or return.
func uniqueRules(lines []string) []string {
	seen := make(map[string]bool, len(lines))
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if !seen[line] {
			seen[line] = true
			out = append(out, line)
		}
	}
	return out
}

// firewallRestoredBeforeNetwork reports whether the host restores the rules before
// any interface comes up. Otherwise the restore would wipe what PostUp added.
func firewallRestoredBeforeNetwork() bool {
	unit, err := os.ReadFile(iptablesRestoreUnit) // #nosec G304 -- fixed path
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(unit), "\n") {
		if strings.HasPrefix(line, "Before=") && strings.Contains(line, "network-pre.target") {
			return true
		}
	}
	return false
}

// interfaceHookRules returns the rules ("table -A CHAIN ...", as iptables-save
// writes them) that the PostUp commands of the interfaces that are up add with
// command. A rule written in another way than iptables-save does is not found; it
// is then saved once.
func interfaceHookRules(command string) map[string]bool {
	rules := map[string]bool{}
	if !firewallRestoredBeforeNetwork() {
		return rules
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return rules
	}
	for _, iface := range interfaces {
		for _, dir := range wireguardConfigDirs {
			path := filepath.Join(dir, iface.Name+".conf")
			if _, err := os.Stat(path); os.IsNotExist(err) {
				continue
			}
			config, err := readFileWithSudo(path)
			if err != nil {
				continue
			}
			for _, rule := range postUpRules(string(config), iface.Name, command) {
				rules[rule] = true
			}
		}
	}
	return rules
}

func postUpRules(config, iface, command string) []string {
	var rules []string
	for _, line := range strings.Split(config, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(key), "PostUp") {
			continue
		}
		for _, hook := range strings.Split(strings.ReplaceAll(value, "%i", iface), ";") {
			fields := strings.Fields(hook)
			if len(fields) > 0 && fields[0] == "sudo" {
				fields = fields[1:]
			}
			if len(fields) == 0 || fields[0] != command {
				continue
			}
			fields = fields[1:]
			table := "filter"
			if len(fields) > 2 && fields[0] == "-t" {
				table, fields = fields[1], fields[2:]
			}
			if len(fields) < 3 || fields[0] != "-A" && fields[0] != "-I" {
				continue
			}
			chain, rule := fields[1], fields[2:]
			if fields[0] == "-I" && !strings.HasPrefix(rule[0], "-") { // the position
				rule = rule[1:]
			}
			rules = append(rules, table+" -A "+chain+" "+strings.Join(rule, " "))
		}
	}
	return rules
}
