// Package main implements a minimal DNS-over-HTTPS (RFC 8484) proxy.
// It accepts DoH requests via HTTP and forwards them as UDP DNS queries
// to a local resolver (dnsmasq). Designed to run behind nginx for TLS.
package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"time"
)

const (
	dnsMessageContentType = "application/dns-message"
	maxDNSMessageSize     = 65535
	dnsUDPTimeout         = 5 * time.Second
)

func main() {
	listenAddr := flag.String("listen", "127.0.0.1:8053", "HTTP listen address for DoH")
	upstream := flag.String("upstream", "127.0.0.1:53", "Upstream DNS resolver (UDP)")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/dns-query", func(w http.ResponseWriter, r *http.Request) {
		handleDNSQuery(w, r, *upstream)
	})
	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	log.Printf("DoH proxy listening on %s, forwarding to %s", *listenAddr, *upstream)
	srv := &http.Server{
		Addr:         *listenAddr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

func handleDNSQuery(w http.ResponseWriter, r *http.Request, upstream string) {
	var dnsQuery []byte
	var err error

	switch r.Method {
	case http.MethodPost:
		if ct := r.Header.Get("Content-Type"); ct != dnsMessageContentType {
			http.Error(w, "unsupported content type", http.StatusUnsupportedMediaType)
			return
		}
		dnsQuery, err = io.ReadAll(io.LimitReader(r.Body, maxDNSMessageSize))
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}

	case http.MethodGet:
		dnsParam := r.URL.Query().Get("dns")
		if dnsParam == "" {
			http.Error(w, "missing dns parameter", http.StatusBadRequest)
			return
		}
		dnsQuery, err = base64.RawURLEncoding.DecodeString(dnsParam)
		if err != nil {
			http.Error(w, "invalid base64url dns parameter", http.StatusBadRequest)
			return
		}

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if len(dnsQuery) < 12 {
		http.Error(w, "dns message too short", http.StatusBadRequest)
		return
	}

	// Forward query to upstream DNS resolver via UDP
	conn, err := net.DialTimeout("udp", upstream, dnsUDPTimeout)
	if err != nil {
		log.Printf("failed to connect to upstream %s: %v", upstream, err)
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
		return
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(dnsUDPTimeout))

	if _, err := conn.Write(dnsQuery); err != nil {
		log.Printf("failed to send query to upstream: %v", err)
		http.Error(w, "upstream write failed", http.StatusBadGateway)
		return
	}

	response := make([]byte, maxDNSMessageSize)
	n, err := conn.Read(response)
	if err != nil {
		log.Printf("failed to read upstream response: %v", err)
		http.Error(w, "upstream read failed", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", dnsMessageContentType)
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(response[:n])
}
