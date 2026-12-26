package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Setting up an exit turns on forwarding inside its namespace, and its NAT rule
// does not depend on the name of the server's network interface.
func TestExitSetupEnablesForwardingInNamespace(t *testing.T) {
	for name, setup := range map[string]func() error{
		"wireguard": func() error {
			return Uc4OvlNsAgent().setupVethRoutingByID("ns-X", 7, 0, "10.200.1.0/30", "203.0.113.9:51820")
		},
		"openvpn": func() error {
			return Uc4OvlNsAgent().setupOvpnVethRoutingByID("ns-X", 7, "10.201.1.0/30", "203.0.113.9:1194")
		},
	} {
		t.Run(name, func(t *testing.T) {
			var ran []string
			Uc4OvlNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
				ran = append(ran, name+" "+strings.Join(args, " "))
				if strings.Contains(ran[len(ran)-1], " -C ") {
					return exec.Command("false")
				}
				return exec.Command("true")
			})
			if err := setup(); err != nil {
				t.Fatal(err)
			}
			all := strings.Join(ran, "\n")
			if !strings.Contains(all, "ip netns exec ns-X sysctl -w net.ipv4.ip_forward=1") {
				t.Errorf("no forwarding in the namespace:\n%s", all)
			}
			if !strings.Contains(all, "-A POSTROUTING") || strings.Contains(all, "-o eth0") {
				t.Errorf("NAT rule:\n%s", all)
			}
		})
	}
}
