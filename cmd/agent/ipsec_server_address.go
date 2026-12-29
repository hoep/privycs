package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// The address of an IPSec server inside its own address pool.
//
// IPSec has no network device, so nothing carried the server address that the
// console asks for: nobody answered on it, and strongSwan handed it to a
// device (with x.x.x.1 to the first one). The address is now taken out of the
// pool and set on the loopback device. The config file of the interface names
// it, so it comes and goes with that file: deleted, parked or changed.

// ipsecServerAddrLabel marks these addresses on the loopback device, to tell
// them from addresses an administrator put there.
const ipsecServerAddrLabel = "lo:privycs"

var ipsecServerAddrLine = regexp.MustCompile(`(?m)^\s*# server address: (\S+)$`)

// poolWithoutServer returns the part of an IPv4 pool that devices may use, as
// the range strongSwan accepts, and the server address. A server address that
// is not a usable address of the pool is ignored and the pool stays as it is.
func poolWithoutServer(pool, server string) (addrs, serverAddr string) {
	_, network, err := net.ParseCIDR(strings.TrimSpace(pool))
	ip := net.ParseIP(strings.TrimSpace(server)).To4()
	if err != nil || ip == nil || network.IP.To4() == nil {
		return pool, ""
	}
	ones, _ := network.Mask.Size()
	if ones > 29 {
		return pool, ""
	}
	base := binary.BigEndian.Uint32(network.IP.To4())
	first, last := base+1, base+1<<(32-ones)-2
	own := binary.BigEndian.Uint32(ip)
	if own < first || own > last {
		return pool, ""
	}
	// strongSwan takes one range: the larger side of the server address.
	if own-first > last-own {
		last = own - 1
	} else {
		first = own + 1
	}
	text := func(n uint32) string {
		b := make(net.IP, 4)
		binary.BigEndian.PutUint32(b, n)
		return b.String()
	}
	return text(first) + "-" + text(last), ip.String()
}

// syncIPSecServerAddresses sets the server addresses of the loaded interfaces
// and removes those of interfaces that are gone, stopped or changed.
func syncIPSecServerAddresses() {
	if testing.Testing() {
		return
	}
	syncIPSecServerAddressesOnHost()
}

func syncIPSecServerAddressesOnHost() {
	wanted, err := wantedIPSecServerAddresses()
	if err != nil {
		logger.Warning("IPSec: server addresses not updated: %v", err)
		return
	}
	output, err := execCommand("ip", "-4", "-o", "addr", "show").Output()
	if err != nil {
		logger.Warning("IPSec: server addresses not updated: %v", err)
		return
	}
	present := map[string]bool{}
	for _, line := range strings.Split(string(output), "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		addr, _, _ := strings.Cut(f[3], "/")
		if strings.Contains(line, ipsecServerAddrLabel) && !wanted[addr] {
			changeIPSecServerAddress("del", addr)
			continue
		}
		present[addr] = true
	}
	for addr := range wanted {
		if !present[addr] {
			changeIPSecServerAddress("add", addr)
		}
	}
}

func changeIPSecServerAddress(verb, addr string) {
	args := []string{"addr", verb, addr + "/32", "dev", "lo"}
	if verb == "add" {
		args = append(args, "label", ipsecServerAddrLabel)
	}
	if out, err := execCommand("ip", args...).CombinedOutput(); err != nil { // #nosec G204 -- addr is a parsed IPv4 address
		logger.Warning("IPSec: ip addr %s %s: %v - %s", verb, addr, err, strings.TrimSpace(string(out)))
		return
	}
	logger.Info("IPSec: server address %s: %s", addr, verb)
}

func wantedIPSecServerAddresses() (map[string]bool, error) {
	output, err := execCommand("find", SwanctlConfigDir, "-maxdepth", "1", "-name", "*"+ipsecConfSuffix).Output()
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", SwanctlConfigDir, err)
	}
	wanted := map[string]bool{}
	for _, path := range strings.Fields(string(output)) {
		conf, err := readFileWithSudo(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", filepath.Base(path), err)
		}
		for _, m := range ipsecServerAddrLine.FindAllStringSubmatch(string(conf), -1) {
			if ip := net.ParseIP(m[1]).To4(); ip != nil {
				wanted[ip.String()] = true
			}
		}
	}
	return wanted, nil
}
