package main

import (
	"os/exec"
	"strings"
	"sync"
	"testing"
)

func TestInternetChainRules_PrivateRangesReturn(t *testing.T) {
	v4 := internetChainRules(false, []string{"2001:db8:1::/64"})
	joined := ""
	for _, r := range v4 {
		joined += strings.Join(r, " ") + "\n"
	}
	for _, want := range []string{"-d 10.0.0.0/8 -j RETURN", "-d 172.16.0.0/12 -j RETURN",
		"-d 192.168.0.0/16 -j RETURN", "-d 100.64.0.0/10 -j RETURN", "-d 169.254.0.0/16 -j RETURN"} {
		if !strings.Contains(joined, want) {
			t.Errorf("IPv4 chain misses %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "2001:db8") {
		t.Error("IPv6 prefix in the IPv4 chain")
	}
	if last := strings.Join(v4[len(v4)-1], " "); last != "-A PRIVYCS-INET -j ACCEPT" {
		t.Errorf("last rule = %q, want the ACCEPT", last)
	}

	v6 := internetChainRules(true, []string{"2001:db8:1::/64"})
	joined6 := ""
	for _, r := range v6 {
		joined6 += strings.Join(r, " ") + "\n"
	}
	for _, want := range []string{"-d fc00::/7 -j RETURN", "-d fe80::/10 -j RETURN", "-d 2001:db8:1::/64 -j RETURN"} {
		if !strings.Contains(joined6, want) {
			t.Errorf("IPv6 chain misses %q:\n%s", want, joined6)
		}
	}
	// The shared slice must not grow across calls.
	if n := len(internetChainRules(true, nil)); n != len(privateDestinations6)+1 {
		t.Errorf("IPv6 rules without extra = %d", n)
	}
}

func TestInternetChainMatches(t *testing.T) {
	rules := internetChainRules(false, nil)
	var b strings.Builder
	b.WriteString("-N PRIVYCS-INET\n")
	for _, r := range rules {
		b.WriteString(strings.Join(r, " ") + "\n")
	}
	if !internetChainMatches(b.String(), rules) {
		t.Error("identical chain not recognised")
	}
	if internetChainMatches("-N PRIVYCS-INET\n-A PRIVYCS-INET -j ACCEPT\n", rules) {
		t.Error("an old/short chain must be rebuilt")
	}
}

func TestUplinkOnLinkPrefixes6(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3NetAccessOut("2: eth0    inet6 2001:db8:1::5/64 scope global dynamic\n" +
			"2: eth0    inet6 2001:db8:1::6/64 scope global\n" +
			"2: eth0    inet6 fd00:1::1/64 scope global")
	})
	got := uplinkOnLinkPrefixes6("eth0")
	if strings.Join(got, ",") != "2001:db8:1::/64,fd00:1::/64" {
		t.Errorf("prefixes = %v", got)
	}
}

// Existing installations carry "-s subnet -o eth0 -j ACCEPT" ahead of the
// access chain. It must be removed and replaced by the jump to PRIVYCS-INET.
func TestEnsureInternetForward_ReplacesLegacyAccept(t *testing.T) {
	var mu sync.Mutex
	legacyPresent := true
	var calls []string
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		mu.Lock()
		defer mu.Unlock()
		line := name + " " + strings.Join(args, " ")
		calls = append(calls, line)
		target := args[len(args)-1]
		switch args[0] {
		case "-C":
			if target == "ACCEPT" && legacyPresent {
				return uc3NetAccessTrue()
			}
			return uc3NetAccessFalse()
		case "-D":
			legacyPresent = false
		}
		return uc3NetAccessTrue()
	})
	ensureInternetForward("iptables", "10.8.0.0/24", "eth0")

	all := strings.Join(calls, "\n")
	if !strings.Contains(all, "iptables -D FORWARD -s 10.8.0.0/24 -o eth0 -j ACCEPT") {
		t.Errorf("legacy ACCEPT not removed:\n%s", all)
	}
	if !strings.Contains(all, "iptables -I FORWARD 1 -s 10.8.0.0/24 -o eth0 -j PRIVYCS-INET") {
		t.Errorf("jump to PRIVYCS-INET not inserted:\n%s", all)
	}
	if strings.Contains(all, "-I FORWARD 1 -s 10.8.0.0/24 -o eth0 -j ACCEPT") {
		t.Errorf("plain ACCEPT must never be inserted again:\n%s", all)
	}
}

// A mock whose -C always succeeds must not loop forever.
func TestEnsureInternetForward_BoundedRemoval(t *testing.T) {
	n := 0
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if args[0] == "-D" {
			n++
		}
		return uc3NetAccessTrue()
	})
	ensureInternetForward("iptables", "10.8.0.0/24", "eth0")
	if n == 0 || n > 8 {
		t.Errorf("removals = %d, want 1..8", n)
	}
}
