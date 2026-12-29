package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// The firewall rules of the OpenVPN NAT scripts.
//
// OpenVPN runs the up script as root, but the down script after it dropped its
// privileges to "nobody", so the down script never removed anything. The up
// script appended its rules with "-A" at every start: one more copy per start,
// saved and restored across reboots. One site carried 1286 copies of three
// rules, which every forwarded packet that matched none of them had to pass.
// So the up script adds a rule only once, and the agent, which is root when it
// needs to be, removes them.

const openVPNScriptsDir = "/etc/openvpn/scripts"

var (
	// The FORWARD rules cover every tun device and are shared by all servers.
	openVPNForwardRule = regexp.MustCompile(`^-A FORWARD (-i tun\+ -o \S+|-i \S+ -o tun\+ -m state --state RELATED,ESTABLISHED) -j ACCEPT$`)
	natScriptNetwork   = regexp.MustCompile(`(?m)-A POSTROUTING -s (\S+) -o \S+ -j MASQUERADE`)
)

func natScriptPaths(interfaceName string) (up, down string) {
	return filepath.Join(openVPNScriptsDir, interfaceName+"-nat-up.sh"),
		filepath.Join(openVPNScriptsDir, interfaceName+"-nat-down.sh")
}

// natNetworkOfScript returns the network an up script opens, "" without one.
func natNetworkOfScript(interfaceName string) string {
	up, _ := natScriptPaths(interfaceName)
	script, err := readFileWithSudo(up)
	if err != nil {
		return ""
	}
	if m := natScriptNetwork.FindStringSubmatch(string(script)); m != nil {
		return m[1]
	}
	return ""
}

func isNATRuleOf(network string) func(string) bool {
	return func(rule string) bool {
		return strings.HasPrefix(rule, "-A POSTROUTING -s "+network+" -o ") && strings.HasSuffix(rule, " -j MASQUERADE")
	}
}

// trimRules deletes the rules of table that match, except for keep copies of
// each, in one transaction. "-D" lines with --noflush leave every other rule
// alone, also those that are added at the same moment.
func trimRules(tool, table string, match func(string) bool, keep int) error {
	output, err := execCommand(tool+"-save", "-t", table).Output() // #nosec G204 -- iptables or ip6tables
	if err != nil {
		return fmt.Errorf("%s-save -t %s: %w", tool, table, err)
	}
	seen := map[string]int{}
	var deletions []string
	for _, rule := range strings.Split(string(output), "\n") {
		if !match(rule) {
			continue
		}
		if seen[rule]++; seen[rule] > keep {
			deletions = append(deletions, "-D"+strings.TrimPrefix(rule, "-A"))
		}
	}
	if len(deletions) == 0 {
		return nil
	}
	cmd := execCommand(tool+"-restore", "--noflush") // #nosec G204 -- iptables or ip6tables
	cmd.Stdin = strings.NewReader("*" + table + "\n" + strings.Join(deletions, "\n") + "\nCOMMIT\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s-restore: %w - %s", tool, err, strings.TrimSpace(string(out)))
	}
	logger.Info("OpenVPN: removed %d surplus rules from the %s table (%s)", len(deletions), table, tool)
	return nil
}

func trimOpenVPNForwardRules(keep int) {
	for _, tool := range []string{"iptables", "ip6tables"} {
		if err := trimRules(tool, "filter", openVPNForwardRule.MatchString, keep); err != nil {
			logger.Warning("OpenVPN: forwarding rules not cleaned up: %v", err)
		}
	}
}

// removeNATRules removes what the up script of a deleted interface added, and
// the scripts. The shared forwarding rules go with the last server.
func removeNATRules(interfaceName string) {
	network := natNetworkOfScript(interfaceName)
	if network == "" {
		return
	}
	if err := trimRules("iptables", "nat", isNATRuleOf(network), 0); err != nil {
		logger.Warning("OpenVPN: NAT rule of %s not removed: %v", interfaceName, err)
	}
	up, down := natScriptPaths(interfaceName)
	if err := removeFilesWithSudo(up, down); err != nil {
		logger.Warning("OpenVPN: NAT scripts of %s not removed: %v", interfaceName, err)
	}
	if len(interfacesWithNATScripts()) == 0 {
		trimOpenVPNForwardRules(0)
	}
}

// interfacesWithNATScripts lists the servers on this site that use them.
func interfacesWithNATScripts() []string {
	output, err := execCommand("find", openVPNServerConfigDir, "-maxdepth", "1", "-name", "*.conf").Output()
	if err != nil {
		logger.Warning("OpenVPN: servers not listed: %v", err)
		return []string{""} // unknown: treat the shared rules as in use
	}
	var names []string
	for _, path := range strings.Fields(string(output)) {
		name := strings.TrimSuffix(filepath.Base(path), ".conf")
		up, _ := natScriptPaths(name)
		if conf, err := readFileWithSudo(path); err != nil || strings.Contains(string(conf), "up "+up) {
			names = append(names, name)
		}
	}
	return names
}

// onlyOnceScript makes an up script add its rules only when they are missing.
func onlyOnceScript(script string) string {
	return addRuleLine.ReplaceAllString(script, "${1} -C ${2} 2>/dev/null || ${1} -A ${2}")
}

var addRuleLine = regexp.MustCompile(`(?m)^((?:iptables|ip6tables)(?: -t nat)?) -A (.+)$`)

// repairOpenVPNNATRules brings a site up to date that was set up by an earlier
// agent: one copy of each rule, and scripts that do not add another one.
func repairOpenVPNNATRules() {
	if testing.Testing() {
		return
	}
	repairOpenVPNNATRulesOnHost()
}

func repairOpenVPNNATRulesOnHost() {
	names := interfacesWithNATScripts()
	if len(names) == 0 {
		return
	}
	trimOpenVPNForwardRules(1)
	for _, name := range names {
		network := natNetworkOfScript(name)
		if network == "" {
			continue
		}
		if err := trimRules("iptables", "nat", isNATRuleOf(network), 1); err != nil {
			logger.Warning("OpenVPN: NAT rules of %s not cleaned up: %v", name, err)
		}
		up, _ := natScriptPaths(name)
		script, err := readFileWithSudo(up)
		if err != nil {
			continue
		}
		if fixed := onlyOnceScript(string(script)); fixed != string(script) {
			if err := writeFileWithSudo(up, []byte(fixed), 0755); err != nil {
				logger.Warning("OpenVPN: NAT script of %s not updated: %v", name, err)
			}
		}
	}
}
