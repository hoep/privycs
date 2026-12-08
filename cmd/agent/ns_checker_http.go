package main

import (
	"bufio"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ============================================================================
// HTTPS GET THROUGH AN EXIT NAMESPACE (ns-checker subprocess)
// ============================================================================
//
// Used by the exit identity check: a provider's "which server am I leaving
// from" service (Mullvad: am.i.mullvad.net/json) is fetched THROUGH each exit's
// tunnel, so the answer describes that exit's real egress.
//
// Protocol (stdin -> stdout of the root ns-checker subprocess):
//
//	HTTPBATCH <count> <ip:port> <host> <path> <timeoutMs>
//	<namespace>                              (count lines)
//	-> HTTPRESULT <namespace> <status> <base64 body>   or
//	   HTTPRESULT <namespace> FAIL <reason>
//	-> BATCH_DONE
//
// The caller resolves <host> OUTSIDE the namespaces (a namespace's resolver is
// the tunnel's); the TLS certificate is still verified against <host>.

// nsHTTPMaxBody caps a response body (the identity answers are < 2 KB).
const nsHTTPMaxBody = 16 << 10

// nsHTTPBatchMax bounds one batch (one agent has far fewer exits).
const nsHTTPBatchMax = 500

var (
	nsHTTPNamespaceRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	nsHTTPHostRe      = regexp.MustCompile(`^[A-Za-z0-9.-]{1,253}$`)
	nsHTTPPathRe      = regexp.MustCompile(`^/[A-Za-z0-9._~/?=&%-]{0,200}$`)
)

// nsHTTPResult is the outcome of one fetch.
type nsHTTPResult struct {
	Status int    // HTTP status, 0 on failure
	Body   []byte // capped at nsHTTPMaxBody
	Err    string // failure reason (no spaces)
}

// nsHTTPGetFunc performs the fetch; a seam so the batch handler is testable
// without namespaces or root.
var nsHTTPGetFunc = nsHTTPGet

// nsHandleHTTPBatch serves one HTTPBATCH command in the subprocess.
func nsHandleHTTPBatch(scanner *bufio.Scanner, fields []string, out io.Writer) {
	if len(fields) != 6 {
		_, _ = fmt.Fprintln(out, "BATCH_DONE")
		return
	}
	count, err := strconv.Atoi(fields[1])
	timeoutMs, err2 := strconv.Atoi(fields[5])
	addr, host, path := fields[2], fields[3], fields[4]
	valid := err == nil && err2 == nil && count > 0 && count <= nsHTTPBatchMax &&
		timeoutMs > 0 && timeoutMs <= 60000 && validHostPort(addr) &&
		nsHTTPHostRe.MatchString(host) && nsHTTPPathRe.MatchString(path)
	var namespaces []string
	if err == nil && count > 0 && count <= nsHTTPBatchMax {
		// Always consume the announced namespace lines, even when invalid.
		for i := 0; i < count && scanner.Scan(); i++ {
			namespaces = append(namespaces, strings.TrimSpace(scanner.Text()))
		}
	}
	if !valid {
		for _, ns := range namespaces {
			_, _ = fmt.Fprintf(out, "HTTPRESULT %s FAIL invalid_args\n", safeToken(ns))
		}
		_, _ = fmt.Fprintln(out, "BATCH_DONE")
		return
	}

	results := make([]nsHTTPResult, len(namespaces))
	var wg sync.WaitGroup
	sem := make(chan struct{}, nsMaxWorkers)
	for i, ns := range namespaces {
		if !nsHTTPNamespaceRe.MatchString(ns) {
			results[i] = nsHTTPResult{Err: "invalid_namespace"}
			continue
		}
		wg.Add(1)
		go func(idx int, ns string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[idx] = nsHTTPGetFunc(ns, addr, host, path, time.Duration(timeoutMs)*time.Millisecond)
		}(i, ns)
	}
	wg.Wait()
	for i, ns := range namespaces {
		r := results[i]
		if r.Err != "" || r.Status == 0 {
			reason := r.Err
			if reason == "" {
				reason = "no_response"
			}
			_, _ = fmt.Fprintf(out, "HTTPRESULT %s FAIL %s\n", safeToken(ns), safeToken(reason))
			continue
		}
		_, _ = fmt.Fprintf(out, "HTTPRESULT %s %d %s\n", ns, r.Status, base64.StdEncoding.EncodeToString(r.Body))
	}
	_, _ = fmt.Fprintln(out, "BATCH_DONE")
}

func validHostPort(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || net.ParseIP(host) == nil {
		return false
	}
	p, err := strconv.Atoi(port)
	return err == nil && p > 0 && p < 65536
}

// safeToken keeps a protocol token on one field.
func safeToken(s string) string {
	s = strings.Map(func(r rune) rune {
		if r <= ' ' || r == 0x7f {
			return '_'
		}
		return r
	}, s)
	if s == "" {
		return "-"
	}
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

// nsHTTPGet fetches https://host/path through the given namespace. Only the
// TCP socket is created inside the namespace (a socket keeps the namespace it
// was created in); TLS and HTTP then run on that socket.
func nsHTTPGet(namespace, addr, host, path string, timeout time.Duration) nsHTTPResult {
	conn, err := nsDialIn(namespace, addr, timeout)
	if err != nil {
		return nsHTTPResult{Err: "connect_failed"}
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	tc := tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if err := tc.Handshake(); err != nil {
		return nsHTTPResult{Err: "tls_failed"}
	}
	return nsHTTPExchange(tc, host, path)
}

// nsHTTPExchange sends a GET on an established connection and reads the reply.
func nsHTTPExchange(rw io.ReadWriter, host, path string) nsHTTPResult {
	req := "GET " + path + " HTTP/1.1\r\nHost: " + host +
		"\r\nUser-Agent: privycs-exit-check\r\nAccept: application/json\r\nConnection: close\r\n\r\n"
	if _, err := io.WriteString(rw, req); err != nil {
		return nsHTTPResult{Err: "write_failed"}
	}
	resp, err := http.ReadResponse(bufio.NewReader(rw), nil)
	if err != nil {
		return nsHTTPResult{Err: "bad_response"}
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, nsHTTPMaxBody))
	if err != nil {
		return nsHTTPResult{Err: "read_failed"}
	}
	return nsHTTPResult{Status: resp.StatusCode, Body: body}
}

// nsDialIn opens a TCP connection from inside a network namespace.
func nsDialIn(namespace, addr string, timeout time.Duration) (net.Conn, error) {
	type result struct {
		conn net.Conn
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		runtime.LockOSThread()
		origNS, err := os.Open("/proc/self/ns/net")
		if err != nil {
			runtime.UnlockOSThread()
			ch <- result{nil, err}
			return
		}
		defer func() { _ = origNS.Close() }()
		// #nosec G304 -- namespace name validated by nsHTTPNamespaceRe
		targetNS, err := os.Open("/var/run/netns/" + namespace)
		if err != nil {
			runtime.UnlockOSThread()
			ch <- result{nil, err}
			return
		}
		defer func() { _ = targetNS.Close() }()
		if err := nsSetns(int(targetNS.Fd())); err != nil {
			runtime.UnlockOSThread()
			ch <- result{nil, err}
			return
		}
		conn, err := net.DialTimeout("tcp", addr, timeout)
		if nsSetns(int(origNS.Fd())) == nil {
			runtime.UnlockOSThread()
		} // else: leave the thread locked so Go discards it on exit
		ch <- result{conn, err}
	}()
	select {
	case r := <-ch:
		return r.conn, r.err
	case <-time.After(timeout + 2*time.Second):
		return nil, errors.New("dial timeout")
	}
}

// ============================================================================
// CLIENT SIDE
// ============================================================================

// HTTPBatch fetches https://host/path through every namespace. addr is the
// already resolved ip:port of host. There is no exec fallback: without the
// root subprocess the check is skipped.
func (c *NSCheckerClient) HTTPBatch(namespaces []string, addr, host, path string, timeout time.Duration) (map[string]nsHTTPResult, error) {
	if len(namespaces) == 0 {
		return map[string]nsHTTPResult{}, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.running {
		c.mu.Unlock()
		err := c.start()
		c.mu.Lock()
		if err != nil || !c.running {
			return nil, fmt.Errorf("ns-checker not running")
		}
	}
	if _, err := fmt.Fprintf(c.stdin, "HTTPBATCH %d %s %s %s %d\n", len(namespaces), addr, host, path, timeout.Milliseconds()); err != nil {
		return nil, err
	}
	for _, ns := range namespaces {
		if _, err := fmt.Fprintln(c.stdin, ns); err != nil {
			return nil, err
		}
	}
	return readHTTPBatchResults(c.stdout), nil
}

// readHTTPBatchResults reads HTTPRESULT lines up to BATCH_DONE.
func readHTTPBatchResults(scanner *bufio.Scanner) map[string]nsHTTPResult {
	out := map[string]nsHTTPResult{}
	for scanner.Scan() {
		f := strings.Fields(scanner.Text())
		if len(f) == 1 && f[0] == "BATCH_DONE" {
			break
		}
		if len(f) < 3 || f[0] != "HTTPRESULT" {
			continue
		}
		if f[2] == "FAIL" {
			reason := "failed"
			if len(f) > 3 {
				reason = f[3]
			}
			out[f[1]] = nsHTTPResult{Err: reason}
			continue
		}
		status, err := strconv.Atoi(f[2])
		if err != nil {
			out[f[1]] = nsHTTPResult{Err: "bad_status"}
			continue
		}
		var body []byte
		if len(f) > 3 {
			if body, err = base64.StdEncoding.DecodeString(f[3]); err != nil {
				out[f[1]] = nsHTTPResult{Err: "bad_body"}
				continue
			}
		}
		out[f[1]] = nsHTTPResult{Status: status, Body: body}
	}
	return out
}
