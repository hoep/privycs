package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func stubNSHTTPGet(t *testing.T, fn func(ns, addr, host, path string, timeout time.Duration) nsHTTPResult) {
	t.Helper()
	orig := nsHTTPGetFunc
	t.Cleanup(func() { nsHTTPGetFunc = orig })
	nsHTTPGetFunc = fn
}

func runHTTPBatch(header string, lines ...string) string {
	sc := bufio.NewScanner(strings.NewReader(strings.Join(lines, "\n") + "\n"))
	var out bytes.Buffer
	nsHandleHTTPBatch(sc, strings.Fields(header), &out)
	return out.String()
}

func TestNSHandleHTTPBatch(t *testing.T) {
	stubNSHTTPGet(t, func(ns, addr, host, path string, _ time.Duration) nsHTTPResult {
		switch ns {
		case "ns-OK":
			if addr != "1.2.3.4:443" || host != "am.i.example.net" || path != "/json" {
				t.Errorf("args %s %s %s", addr, host, path)
			}
			return nsHTTPResult{Status: 200, Body: []byte(`{"a":1}`)}
		case "ns-EMPTY":
			return nsHTTPResult{}
		default:
			return nsHTTPResult{Err: "connect failed"}
		}
	})
	got := runHTTPBatch("HTTPBATCH 4 1.2.3.4:443 am.i.example.net /json 5000", "ns-OK", "ns-DOWN", "ns-EMPTY", "bad;ns")
	want := "HTTPRESULT ns-OK 200 " + base64.StdEncoding.EncodeToString([]byte(`{"a":1}`)) + "\n" +
		"HTTPRESULT ns-DOWN FAIL connect_failed\n" +
		"HTTPRESULT ns-EMPTY FAIL no_response\n" +
		"HTTPRESULT bad;ns FAIL invalid_namespace\n" +
		"BATCH_DONE\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestNSHandleHTTPBatch_InvalidHeader(t *testing.T) {
	stubNSHTTPGet(t, func(string, string, string, string, time.Duration) nsHTTPResult {
		t.Error("no fetch on invalid args")
		return nsHTTPResult{}
	})
	// Bad host: lines are consumed and each reported as invalid.
	if got := runHTTPBatch("HTTPBATCH 2 1.2.3.4:443 bad_host! /json 5000", "ns-A", "ns-B"); got !=
		"HTTPRESULT ns-A FAIL invalid_args\nHTTPRESULT ns-B FAIL invalid_args\nBATCH_DONE\n" {
		t.Errorf("bad host: %q", got)
	}
	for _, h := range []string{
		"HTTPBATCH 1 host:443 h.net /json 5000",   // addr not an IP
		"HTTPBATCH 1 1.2.3.4:0 h.net /json 5000",  // bad port
		"HTTPBATCH 1 1.2.3.4:443 h.net json 5000", // path without slash
		"HTTPBATCH 1 1.2.3.4:443 h.net /json 0",   // bad timeout
		"HTTPBATCH 1 1.2.3.4:443 h.net /json x",   // timeout not a number
	} {
		if got := runHTTPBatch(h, "ns-A"); got != "HTTPRESULT ns-A FAIL invalid_args\nBATCH_DONE\n" {
			t.Errorf("%s: %q", h, got)
		}
	}
	if got := runHTTPBatch("HTTPBATCH 0 1.2.3.4:443 h.net /json 5000"); got != "BATCH_DONE\n" {
		t.Errorf("zero count: %q", got)
	}
	if got := runHTTPBatch("HTTPBATCH 1 1.2.3.4:443"); got != "BATCH_DONE\n" {
		t.Errorf("short header: %q", got)
	}
}

func TestSafeToken(t *testing.T) {
	if safeToken("") != "-" || safeToken("a b\tc") != "a_b_c" || len(safeToken(strings.Repeat("x", 100))) != 80 {
		t.Error("safeToken")
	}
}

func TestNSHTTPExchange(t *testing.T) {
	client, server := net.Pipe()
	defer func() { _ = client.Close() }()
	go func() {
		defer func() { _ = server.Close() }()
		req, _ := bufio.NewReader(server).ReadString('\n')
		if req != "GET /json HTTP/1.1\r\n" {
			t.Errorf("request line %q", req)
		}
		_, _ = io.WriteString(server, "HTTP/1.1 200 OK\r\nContent-Length: 7\r\n\r\n{\"a\":1}")
	}()
	r := nsHTTPExchange(client, "h.net", "/json")
	if r.Err != "" || r.Status != 200 || string(r.Body) != `{"a":1}` {
		t.Errorf("result %+v", r)
	}
}

type failRW struct{ readErr bool }

func (f failRW) Write(p []byte) (int, error) {
	if f.readErr {
		return len(p), nil
	}
	return 0, io.ErrClosedPipe
}
func (f failRW) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestNSHTTPExchangeErrors(t *testing.T) {
	if r := nsHTTPExchange(failRW{}, "h", "/"); r.Err != "write_failed" {
		t.Errorf("write: %+v", r)
	}
	if r := nsHTTPExchange(failRW{readErr: true}, "h", "/"); r.Err != "bad_response" {
		t.Errorf("read: %+v", r)
	}
	client, server := net.Pipe()
	go func() {
		_, _ = bufio.NewReader(server).ReadString('\n')
		_, _ = io.WriteString(server, "HTTP/1.1 200 OK\r\nContent-Length: 50\r\n\r\nshort")
		_ = server.Close()
	}()
	if r := nsHTTPExchange(client, "h", "/"); r.Err != "read_failed" {
		t.Errorf("truncated body: %+v", r)
	}
}

func TestNSHTTPGet_NoNamespace(t *testing.T) {
	// A namespace that does not exist fails at the dial, without root.
	if r := nsHTTPGet("ns-privycs-test-does-not-exist", "127.0.0.1:1", "h.net", "/", 200*time.Millisecond); r.Err != "connect_failed" {
		t.Errorf("result %+v", r)
	}
}

func TestReadHTTPBatchResults(t *testing.T) {
	body := base64.StdEncoding.EncodeToString([]byte(`{"x":true}`))
	in := strings.Join([]string{
		"noise",
		"HTTPRESULT ns-A 200 " + body,
		"HTTPRESULT ns-B FAIL tls_failed",
		"HTTPRESULT ns-C FAIL",
		"HTTPRESULT ns-D abc x",
		"HTTPRESULT ns-E 200 !!notbase64",
		"HTTPRESULT ns-F 204",
		"BATCH_DONE",
		"HTTPRESULT ns-G 200 " + body,
	}, "\n")
	got := readHTTPBatchResults(bufio.NewScanner(strings.NewReader(in)))
	if string(got["ns-A"].Body) != `{"x":true}` || got["ns-A"].Status != 200 {
		t.Errorf("A %+v", got["ns-A"])
	}
	if got["ns-B"].Err != "tls_failed" || got["ns-C"].Err != "failed" || got["ns-D"].Err != "bad_status" ||
		got["ns-E"].Err != "bad_body" || got["ns-F"].Status != 204 {
		t.Errorf("results %+v", got)
	}
	if _, ok := got["ns-G"]; ok {
		t.Error("lines after BATCH_DONE must not be read")
	}
}

func TestNSCheckerClientHTTPBatch(t *testing.T) {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	c := &NSCheckerClient{stdin: inW, stdout: bufio.NewScanner(outR), running: true}
	go func() {
		sc := bufio.NewScanner(inR)
		sc.Scan()
		if sc.Text() != "HTTPBATCH 1 1.2.3.4:443 h.net /json 8000" {
			t.Errorf("header %q", sc.Text())
		}
		sc.Scan()
		_, _ = io.WriteString(outW, "HTTPRESULT "+sc.Text()+" FAIL connect_failed\nBATCH_DONE\n")
	}()
	got, err := c.HTTPBatch([]string{"ns-A"}, "1.2.3.4:443", "h.net", "/json", 8*time.Second)
	if err != nil || got["ns-A"].Err != "connect_failed" {
		t.Fatalf("got %+v err %v", got, err)
	}
	if got, err := c.HTTPBatch(nil, "", "", "", time.Second); err != nil || len(got) != 0 {
		t.Error("empty batch must be a no-op")
	}
	_ = inR.Close()
	if _, err := c.HTTPBatch([]string{"ns-A"}, "1.2.3.4:443", "h.net", "/json", time.Second); err == nil {
		t.Error("write error expected")
	}
}
