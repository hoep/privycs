package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// ============================================================================
// WIREGUARD INTERFACES IN THE EXIT NAMESPACES (ns-checker subprocess)
// ============================================================================
//
// The WireGuard monitor needs this list on every round. Asking with
// "ip netns exec <ns> wg show interfaces" starts several programs per namespace,
// which adds up to dozens per second on a site with a hundred exits. The helper
// process enters the namespaces itself and asks the kernel.
//
// Protocol (stdin -> stdout of the root ns-checker subprocess):
//
//	WGIFACES
//	-> WGIFACE <namespace> <interface>       (one line each)
//	-> WGIFACES_DONE    or    WGIFACES_FAIL

const (
	netnsDir = "/var/run/netns"
	// nsInterfacesTimeout bounds one query, so that a stuck helper cannot stop
	// the monitoring. A normal answer takes milliseconds.
	nsInterfacesTimeout = 5 * time.Second
)

// nsInterfacesChecker is a process of its own: the shared one works through its
// queue one by one, and a connection check can take seconds.
var (
	nsInterfacesChecker = &NSCheckerClient{}
	nsInterfacesBusy    atomic.Bool
)

// namespaceWGInterfaces returns the WireGuard and AmneziaWG interfaces in all
// network namespaces as "<namespace>:<interface>".
func namespaceWGInterfaces() ([]string, error) {
	return withinTime(&nsInterfacesBusy, nsInterfacesTimeout, nsInterfacesChecker.wgInterfaces)
}

// withinTime runs query and gives up after timeout. A query that is still
// running keeps busy set, so that no further one queues up behind it.
func withinTime(busy *atomic.Bool, timeout time.Duration, query func() ([]string, error)) ([]string, error) {
	if !busy.CompareAndSwap(false, true) {
		return nil, fmt.Errorf("the previous query is still running")
	}
	type result struct {
		names []string
		err   error
	}
	ch := make(chan result, 1)
	go func() {
		defer busy.Store(false)
		names, err := query()
		ch <- result{names, err}
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case r := <-ch:
		return r.names, r.err
	case <-timer.C:
		return nil, fmt.Errorf("no answer within %v", timeout)
	}
}

func (c *NSCheckerClient) wgInterfaces() ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.running {
		c.mu.Unlock()
		err := c.start()
		c.mu.Lock()
		if err != nil {
			return nil, err
		}
		if !c.running {
			return nil, fmt.Errorf("ns-checker not running")
		}
	}
	_, err := fmt.Fprintln(c.stdin, "WGIFACES")
	if err == nil {
		var names []string
		if names, err = readWGInterfaces(c.stdout); err == nil {
			return names, nil
		}
	}
	c.stopLocked() // the next query starts a new process
	return nil, err
}

// readWGInterfaces reads one answer. Without its last line the list is not
// complete and counts as an error.
func readWGInterfaces(scanner *bufio.Scanner) ([]string, error) {
	names := []string{}
	for scanner.Scan() {
		f := strings.Fields(scanner.Text())
		switch {
		case len(f) == 3 && f[0] == "WGIFACE":
			names = append(names, f[1]+":"+f[2])
		case len(f) == 1 && f[0] == "WGIFACES_DONE":
			return names, nil
		default:
			return nil, fmt.Errorf("unexpected answer from ns-checker: %q", scanner.Text())
		}
	}
	return nil, fmt.Errorf("ns-checker ended before its answer was complete")
}

// nsHandleWGInterfaces serves one WGIFACES command in the subprocess.
func nsHandleWGInterfaces(out io.Writer) {
	type answer struct {
		lines []string
		err   error
	}
	ch := make(chan answer, 1)
	go func() {
		runtime.LockOSThread()
		orig, err := os.Open("/proc/self/task/" + fmt.Sprint(syscall.Gettid()) + "/ns/net")
		if err != nil {
			runtime.UnlockOSThread()
			ch <- answer{nil, err}
			return
		}
		defer func() { _ = orig.Close() }()
		lines, err := listNamespaceWGInterfaces()
		if nsSetns(int(orig.Fd())) == nil {
			runtime.UnlockOSThread()
		} // else: leave the thread locked so Go discards it on exit
		ch <- answer{lines, err}
	}()
	a := <-ch
	if a.err != nil {
		_, _ = fmt.Fprintln(out, "WGIFACES_FAIL")
		return
	}
	for _, line := range a.lines {
		_, _ = fmt.Fprintln(out, line)
	}
	_, _ = fmt.Fprintln(out, "WGIFACES_DONE")
}

// listNamespaceWGInterfaces moves the calling thread from namespace to
// namespace. One that cannot be entered (being created or removed) is skipped,
// as it was with "ip netns exec".
func listNamespaceWGInterfaces() ([]string, error) {
	entries, err := os.ReadDir(netnsDir)
	if os.IsNotExist(err) {
		return nil, nil // no namespace was ever created
	}
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, e := range entries {
		if !nsHTTPNamespaceRe.MatchString(e.Name()) {
			continue
		}
		// #nosec G304 -- entry of the namespace directory, name checked above
		target, err := os.Open(netnsDir + "/" + e.Name())
		if err != nil {
			continue
		}
		err = nsSetns(int(target.Fd()))
		_ = target.Close()
		if err != nil {
			continue
		}
		names, err := wgInterfacesHere()
		if err != nil {
			continue
		}
		for _, name := range names {
			lines = append(lines, "WGIFACE "+e.Name()+" "+name)
		}
	}
	return lines, nil
}

// wgInterfacesHere lists the WireGuard and AmneziaWG interfaces in the network
// namespace of the calling thread.
func wgInterfacesHere() ([]string, error) {
	rib, err := syscall.NetlinkRIB(unix.RTM_GETLINK, unix.AF_UNSPEC)
	if err != nil {
		return nil, err
	}
	return wgInterfacesFromLinks(rib)
}

func wgInterfacesFromLinks(rib []byte) ([]string, error) {
	msgs, err := syscall.ParseNetlinkMessage(rib)
	if err != nil {
		return nil, err
	}
	var names []string
	for i := range msgs {
		if msgs[i].Header.Type != unix.RTM_NEWLINK {
			continue
		}
		attrs, err := syscall.ParseNetlinkRouteAttr(&msgs[i])
		if err != nil {
			return nil, err
		}
		var name, kind string
		for _, a := range attrs {
			switch a.Attr.Type &^ unix.NLA_F_NESTED {
			case unix.IFLA_IFNAME:
				name = unix.ByteSliceToString(a.Value)
			case unix.IFLA_LINKINFO:
				kind = linkKind(a.Value)
			}
		}
		if name != "" && (kind == "wireguard" || kind == "amneziawg") {
			names = append(names, name)
		}
	}
	return names, nil
}

// linkKind reads IFLA_INFO_KIND out of the attributes nested in IFLA_LINKINFO.
func linkKind(info []byte) string {
	for len(info) >= unix.SizeofNlAttr {
		size := int(binary.NativeEndian.Uint16(info))
		if size < unix.SizeofNlAttr || size > len(info) {
			return ""
		}
		if binary.NativeEndian.Uint16(info[2:])&^uint16(unix.NLA_F_NESTED) == unix.IFLA_INFO_KIND {
			return unix.ByteSliceToString(info[unix.SizeofNlAttr:size])
		}
		next := (size + unix.NLA_ALIGNTO - 1) &^ (unix.NLA_ALIGNTO - 1)
		if next > len(info) {
			return ""
		}
		info = info[next:]
	}
	return ""
}
