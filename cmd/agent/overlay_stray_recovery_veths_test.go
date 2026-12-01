package main

import (
	"os/exec"
	"strings"
	"testing"
)

// GUARANTEE: health recovery checks and rebuilds the REAL pair (v0-<id> on the
// host, v1-<id> in the namespace). With any other name the check never finds
// the live pair and a second pair is created next to it.
func TestRepairVethPair_UsesLivePairNames(t *testing.T) {
	var calls []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return repairTestNetnsList(name, args)
	})
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, 0)
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{PeerName: "AT-X", PeerID: 42, VethSubnet: "10.200.52.208/28"})

	want := []string{
		"ip netns list",
		"ip link show v0-42",
		"ip netns exec ns-AT-X ip link show v1-42",
		"ip link set v0-42 up",
		"ip netns exec ns-AT-X ip link set v1-42 up",
	}
	if strings.Join(calls, "|") != strings.Join(want, "|") {
		t.Fatalf("calls = %q, want %q", calls, want)
	}
}

// GUARANTEE: a rebuilt pair gets the subnet's own prefix length (no extra
// "/30" appended to an address that already carries a mask), link-local IPv6
// on both ends, and the NAT rule only when it is not already present.
func TestRepairVethPair_RecreateAddressesAndNAT(t *testing.T) {
	var calls []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		c := name + " " + strings.Join(args, " ")
		calls = append(calls, c)
		if strings.Contains(c, " link show ") || strings.Contains(c, "iptables -t nat -C") {
			return uc3WgHandlersFalse()
		}
		return repairTestNetnsList(name, args)
	})
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, 0)
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{PeerName: "AT-X", PeerID: 42, VethSubnet: "10.200.52.208/28"})

	joined := strings.Join(calls, "|")
	for _, want := range []string{
		"ip link add v0-42 type veth peer name v1-42",
		"ip link set v1-42 netns ns-AT-X",
		"ip addr add 10.200.52.209/28 dev v0-42",
		"ip netns exec ns-AT-X ip addr add 10.200.52.210/28 dev v1-42",
		"ip -6 addr add fe80::1/64 dev v0-42 scope link nodad",
		"ip netns exec ns-AT-X ip -6 addr add fe80::2/64 dev v1-42 scope link nodad",
		"ip netns exec ns-AT-X ip route add default via 10.200.52.209",
		"iptables -t nat -A POSTROUTING -s 10.200.52.210/28 -j MASQUERADE",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, calls)
		}
	}
	if strings.Contains(joined, "veth0-") || strings.Contains(joined, "veth1-") || strings.Contains(joined, "/28/30") {
		t.Errorf("wrong names or mask in %q", calls)
	}
}

// repairTestNetnsList answers "ip netns list" with the test namespace and
// succeeds for every other command.
func repairTestNetnsList(name string, args []string) *exec.Cmd {
	if name == "ip" && strings.Join(args, " ") == "netns list" {
		return exec.Command("printf", "%s", "ns-AT-X (id: 0)\n")
	}
	return uc3WgHandlersTrue()
}

// GUARANTEE: an existing NAT rule is not appended a second time, and a
// present host end is deleted before the pair is rebuilt.
func TestRepairVethPair_RemnantAndExistingNAT(t *testing.T) {
	var calls []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		c := name + " " + strings.Join(args, " ")
		calls = append(calls, c)
		if strings.Contains(c, "ip link show v1-42") {
			return uc3WgHandlersFalse()
		}
		return repairTestNetnsList(name, args)
	})
	r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, 0)
	r.repairVethPairIfNeeded(&OverlayNamespaceEntry{PeerName: "AT-X", PeerID: 42, VethSubnet: "10.200.52.208/28"})
	joined := strings.Join(calls, "|")
	if !strings.Contains(joined, "ip link delete v0-42|ip link add v0-42") {
		t.Errorf("remnant not deleted before rebuild: %q", calls)
	}
	if strings.Contains(joined, "iptables -t nat -A") {
		t.Errorf("NAT rule appended although present: %q", calls)
	}
}

// GUARANTEE: without a running namespace or without a Gateway subnet nothing
// is deleted or created.
func TestRepairVethPair_NoNamespaceOrNoSubnet(t *testing.T) {
	for _, tc := range []struct {
		name, netns, subnet string
	}{
		{"namespace missing", "ns-OTHER (id: 1)\n", "10.200.52.208/28"},
		{"no gateway subnet", "ns-AT-X (id: 0)\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
				c := name + " " + strings.Join(args, " ")
				calls = append(calls, c)
				switch {
				case c == "ip netns list":
					return exec.Command("printf", "%s", tc.netns)
				case strings.Contains(c, " link show "):
					return uc3WgHandlersFalse()
				}
				return uc3WgHandlersTrue()
			})
			r := NewOverlayHealthRecovery(NewOverlayState("a"), nil, 0)
			r.repairVethPairIfNeeded(&OverlayNamespaceEntry{PeerName: "AT-X", PeerID: 42, VethSubnet: tc.subnet})
			joined := strings.Join(calls, "|")
			if strings.Contains(joined, "link delete") || strings.Contains(joined, "link add") {
				t.Fatalf("pair touched: %q", calls)
			}
		})
	}
}

// GUARANTEE: the startup sweep deletes only address-less "veth0-<digits>"
// links and leaves the real pairs, "veth0-p<id>" and anything with an IPv4
// address untouched.
func TestRemoveStrayRecoveryVethPairs(t *testing.T) {
	links := "180: v0-35059@if181: <UP> mtu 1280\n" +
		"261: veth0-35059@if260: <UP> mtu 1500\n" +
		"262: veth0-p77@if263: <UP> mtu 1500\n" +
		"264: veth0-43093@if265: <UP> mtu 1500\n"
	var deleted []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		c := name + " " + strings.Join(args, " ")
		switch {
		case strings.HasPrefix(c, "ip -o link show type veth"):
			return exec.Command("printf", "%s", links)
		case c == "ip -4 -o addr show dev veth0-43093":
			return exec.Command("printf", "%s", "264: veth0-43093 inet 10.9.9.1/30\n")
		case strings.HasPrefix(c, "ip -4 -o addr show"):
			return uc3WgHandlersTrue()
		case strings.HasPrefix(c, "ip link delete "):
			deleted = append(deleted, args[len(args)-1])
			return uc3WgHandlersTrue()
		}
		t.Fatalf("unexpected command %q", c)
		return nil
	})

	if n := removeStrayRecoveryVethPairs(); n != 1 {
		t.Fatalf("removed = %d, want 1", n)
	}
	if strings.Join(deleted, ",") != "veth0-35059" {
		t.Fatalf("deleted = %q", deleted)
	}
}

// GUARANTEE: a failing link listing is not fatal and deletes nothing.
func TestRemoveStrayRecoveryVethPairs_ListFails(t *testing.T) {
	uc3WgHandlersSwapExec(t, func(string, ...string) *exec.Cmd { return uc3WgHandlersFalse() })
	if n := removeStrayRecoveryVethPairs(); n != 0 {
		t.Fatalf("removed = %d, want 0", n)
	}
}

// GUARANTEE: the namespace status reports the veth pair under its real names.
func TestGetNamespaceStatus_VethByPeerID(t *testing.T) {
	var calls []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return exec.Command("printf", "%s", "ns-AT-X (id: 0)\n")
	})
	st := GetNamespaceStatus("AT-X", 42)
	joined := strings.Join(calls, "|")
	if !strings.Contains(joined, "ip link show v0-42") || !strings.Contains(joined, "ip link show v1-42") {
		t.Fatalf("calls = %q", calls)
	}
	if st["veth_host_up"] != true || st["veth_ns_up"] != true {
		t.Fatalf("status = %+v", st)
	}
}
