package main

import (
	"strings"
	"testing"
)

func TestSysctlAndLimitValidation(t *testing.T) {
	for _, k := range []string{"net.ipv4.ip_forward", "net.ipv4.conf.eth0.forwarding", "net/ipv4/ip_forward", "fs.file-max", "net.ipv6.conf.wg-site.disable_ipv6"} {
		if !validSysctlKey(k) {
			t.Errorf("key %q refused", k)
		}
	}
	for _, k := range []string{"", "a\nb", "a b", "../../etc/passwd", "a=b", "x;y", strings.Repeat("a", 300)} {
		if validSysctlKey(k) {
			t.Errorf("key %q accepted", k)
		}
	}
	for _, v := range []string{"1", "4096 87380 67108864", "1\t2", "bbr"} {
		if !validSysctlValue(v) {
			t.Errorf("value %q refused", v)
		}
	}
	for _, v := range []string{"", "1\nkernel.core_pattern = |/bin/sh", "1\r", "1\x00"} {
		if validSysctlValue(v) {
			t.Errorf("value %q accepted", v)
		}
	}
	for _, v := range []string{"1048576", "infinity"} {
		if !validLimitNOFILE(v) {
			t.Errorf("limit %q refused", v)
		}
	}
	for _, v := range []string{"1048576\nExecStartPre=/bin/sh -c id", "1e6", "-1", "", "1048576 "} {
		if validLimitNOFILE(v) {
			t.Errorf("limit %q accepted", v)
		}
	}
	if err := ensureServiceFDLimits("1\nExecStartPre=/bin/true"); err == nil {
		t.Error("ensureServiceFDLimits accepted a newline")
	}
}
