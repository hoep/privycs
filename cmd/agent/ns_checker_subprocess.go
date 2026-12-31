package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const (
	cloneNewnet  = 0x40000000 // CLONE_NEWNET
	nsMaxWorkers = 30         // max concurrent namespace checks
)

// runNSCheckerSubprocess is the entry point when agent is started with --ns-checker.
// It reads CHECK/BATCH commands from stdin and writes results to stdout.
// Uses setns() syscall to perform TCP dials inside network namespaces.
// Safe because this runs as a separate process with its own Go scheduler.
func runNSCheckerSubprocess() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 256*1024), 256*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "PING":
			fmt.Println("PONG")

		case "CHECK":
			if len(fields) != 4 {
				fmt.Println("FAIL invalid_args")
				continue
			}
			ns := fields[1]
			addr := fields[2]
			timeoutMs, err := strconv.Atoi(fields[3])
			if err != nil {
				fmt.Println("FAIL invalid_timeout")
				continue
			}
			ok, latency := nsCheckNamespace(ns, addr, time.Duration(timeoutMs)*time.Millisecond)
			if ok {
				fmt.Printf("OK %.1f\n", latency)
			} else {
				fmt.Println("FAIL unreachable")
			}

		case "BATCH":
			if len(fields) != 2 {
				fmt.Println("FAIL invalid_batch_count")
				continue
			}
			count, err := strconv.Atoi(fields[1])
			if err != nil || count <= 0 || count > 500 {
				fmt.Println("FAIL invalid_batch_count")
				continue
			}
			nsHandleBatch(scanner, count)

		case "HTTPBATCH":
			nsHandleHTTPBatch(scanner, fields, os.Stdout)

		case "WGIFACES":
			nsHandleWGInterfaces(os.Stdout)

		default:
			fmt.Printf("FAIL unknown_command:%s\n", fields[0])
		}
	}
}

// nsHandleBatch reads count namespace check requests, runs them in parallel, outputs results.
func nsHandleBatch(scanner *bufio.Scanner, count int) {
	type request struct {
		namespace string
		address   string
		timeout   time.Duration
	}

	requests := make([]request, 0, count)
	for i := 0; i < count; i++ {
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		timeoutMs, err := strconv.Atoi(fields[2])
		if err != nil {
			continue
		}
		requests = append(requests, request{
			namespace: fields[0],
			address:   fields[1],
			timeout:   time.Duration(timeoutMs) * time.Millisecond,
		})
	}

	type result struct {
		namespace string
		ok        bool
		latency   float64
	}

	results := make([]result, len(requests))
	var wg sync.WaitGroup
	sem := make(chan struct{}, nsMaxWorkers)

	for i, req := range requests {
		wg.Add(1)
		go func(idx int, r request) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ok, lat := nsCheckNamespace(r.namespace, r.address, r.timeout)
			results[idx] = result{r.namespace, ok, lat}
		}(i, req)
	}

	wg.Wait()

	for _, r := range results {
		if r.ok {
			fmt.Printf("RESULT %s %.1f\n", r.namespace, r.latency)
		} else {
			fmt.Printf("RESULT %s FAIL\n", r.namespace)
		}
	}
	fmt.Println("BATCH_DONE")
}

// nsCheckNamespace performs a TCP connect inside a network namespace via setns().
func nsCheckNamespace(namespace, address string, timeout time.Duration) (bool, float64) {
	type result struct {
		ok      bool
		latency float64
	}

	ch := make(chan result, 1)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		origNS, err := os.Open("/proc/self/ns/net")
		if err != nil {
			ch <- result{false, 0}
			return
		}
		defer origNS.Close()

		nsPath := fmt.Sprintf("/var/run/netns/%s", namespace)
		// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
		targetNS, err := os.Open(nsPath)
		if err != nil {
			ch <- result{false, 0}
			return
		}
		defer targetNS.Close()

		if err := nsSetns(int(targetNS.Fd())); err != nil {
			ch <- result{false, 0}
			return
		}
		defer func() {
			_ = nsSetns(int(origNS.Fd()))
		}()

		if !namespaceHasTunnel(namespace, deviceExists) {
			ch <- result{false, 0}
			return
		}

		start := time.Now()
		conn, err := net.DialTimeout("tcp", address, timeout)
		elapsed := float64(time.Since(start).Milliseconds())

		if err != nil {
			ch <- result{false, elapsed}
			return
		}
		_ = conn.Close()
		ch <- result{true, elapsed}
	}()

	select {
	case r := <-ch:
		return r.ok, r.latency
	case <-time.After(timeout + 2*time.Second):
		return false, 0
	}
}

// namespaceHasTunnel reports whether the namespace of an exit has its tunnel
// device: tun0 with OpenVPN, a device named like the exit with WireGuard. Without
// it traffic leaves through the veth pair and the connection of the host. The
// address can be reached then, but not through the VPN.
func namespaceHasTunnel(namespace string, exists func(device string) bool) bool {
	name, isExit := strings.CutPrefix(namespace, namespacePrefix)
	return !isExit || exists(name) || exists("tun0")
}

// deviceExists looks in the network namespace of the calling thread.
func deviceExists(name string) bool {
	_, err := net.InterfaceByName(name)
	return err == nil
}

func nsSetns(fd int) error {
	// unix.SYS_SETNS is the architecture-correct syscall number (308 on amd64,
	// 268 on arm64, ...), so the same binary works across architectures.
	_, _, errno := syscall.RawSyscall(unix.SYS_SETNS, uintptr(fd), uintptr(cloneNewnet), 0)
	if errno != 0 {
		return fmt.Errorf("setns: %v", errno)
	}
	return nil
}
