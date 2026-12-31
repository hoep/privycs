package main

import (
	"bufio"
	"encoding/binary"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestReadWGInterfaces(t *testing.T) {
	read := func(s string) ([]string, error) {
		return readWGInterfaces(bufio.NewScanner(strings.NewReader(s)))
	}
	got, err := read("WGIFACE ns-a wgA\nWGIFACE ns-b awgB\nWGIFACES_DONE\n")
	if want := []string{"ns-a:wgA", "ns-b:awgB"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v", got, err)
	}
	if got, err := read("WGIFACES_DONE\n"); err != nil || len(got) != 0 {
		t.Errorf("no interfaces: got %v, %v", got, err)
	}
	// A cut or failed answer must not pass as a complete list.
	for _, s := range []string{"", "WGIFACE ns-a wgA\n", "WGIFACES_FAIL\n", "FAIL unknown_command:WGIFACES\n"} {
		if got, err := read(s); err == nil {
			t.Errorf("%q accepted as %v", s, got)
		}
	}
}

func TestWithinTime(t *testing.T) {
	var busy atomic.Bool
	release := make(chan struct{})
	slow := func() ([]string, error) { <-release; return nil, nil }
	fast := func() ([]string, error) { return []string{"ns-a:wgA"}, nil }

	if _, err := withinTime(&busy, 20*time.Millisecond, slow); err == nil {
		t.Error("a stuck query returned without an error")
	}
	if _, err := withinTime(&busy, time.Second, fast); err == nil {
		t.Error("a second query was started behind the stuck one")
	}
	close(release)
	for i := 0; busy.Load() && i < 200; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if got, err := withinTime(&busy, 5*time.Second, fast); err != nil || len(got) != 1 {
		t.Errorf("after the stuck query ended: %v, %v", got, err)
	}
}

// nlAttr encodes one netlink attribute.
func nlAttr(typ uint16, value []byte) []byte {
	b := binary.NativeEndian.AppendUint16(nil, uint16(unix.SizeofNlAttr+len(value)))
	b = binary.NativeEndian.AppendUint16(b, typ)
	b = append(b, value...)
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

func nlLink(name, kind string) []byte {
	body := make([]byte, unix.SizeofIfInfomsg)
	body = append(body, nlAttr(unix.IFLA_IFNAME, append([]byte(name), 0))...)
	if kind != "" {
		info := append(nlAttr(unix.IFLA_INFO_DATA, []byte{1, 2, 3}), nlAttr(unix.IFLA_INFO_KIND, append([]byte(kind), 0))...)
		body = append(body, nlAttr(unix.IFLA_LINKINFO|unix.NLA_F_NESTED, info)...)
	}
	b := binary.NativeEndian.AppendUint32(nil, uint32(unix.SizeofNlMsghdr+len(body)))
	b = binary.NativeEndian.AppendUint16(b, unix.RTM_NEWLINK)
	b = append(b, make([]byte, unix.SizeofNlMsghdr-6)...)
	return append(b, body...)
}

func TestWGInterfacesFromLinks(t *testing.T) {
	var rib []byte
	for _, l := range [][2]string{{"lo", ""}, {"wgExit1", "wireguard"}, {"veth0", "veth"}, {"tun0", "tun"}, {"awgExit2", "amneziawg"}} {
		rib = append(rib, nlLink(l[0], l[1])...)
	}
	got, err := wgInterfacesFromLinks(rib)
	if want := []string{"wgExit1", "awgExit2"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
	for _, bad := range [][]byte{{1}, {0, 0, 0, 0}, {255, 255, 1, 0}} {
		if k := linkKind(bad); k != "" {
			t.Errorf("linkKind(%v) = %q", bad, k)
		}
	}
	if _, err := wgInterfacesHere(); err != nil {
		t.Errorf("asking the kernel: %v", err)
	}
}
