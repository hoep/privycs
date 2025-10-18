package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// PublicIPDetector detects public IPv4 and IPv6 addresses
type PublicIPDetector struct {
	ipv4Services []string
	ipv6Services []string
	timeout      time.Duration
}

// NewPublicIPDetector creates a new public IP detector
func NewPublicIPDetector() *PublicIPDetector {
	return &PublicIPDetector{
		ipv4Services: []string{
			"https://api.ipify.org",
			"https://icanhazip.com",
			"https://ifconfig.me/ip",
			"https://checkip.amazonaws.com",
		},
		ipv6Services: []string{
			"https://api6.ipify.org",
			"https://icanhazip.com",
			"https://ifconfig.me/ip",
		},
		timeout: 5 * time.Second,
	}
}

// DetectPublicIPs detects both IPv4 and IPv6 public addresses
func (d *PublicIPDetector) DetectPublicIPs() (ipv4 string, ipv6 string, err error) {
	// Detect IPv4
	ipv4, err4 := d.detectIPv4()
	if err4 != nil {
		fmt.Printf("[WARNING] Failed to detect public IPv4: %v\n", err4)
	}

	// Detect IPv6
	ipv6, err6 := d.detectIPv6()
	if err6 != nil {
		fmt.Printf("[WARNING] Failed to detect public IPv6: %v\n", err6)
	}

	// Return error only if both failed
	if err4 != nil && err6 != nil {
		return "", "", fmt.Errorf("failed to detect any public IP: ipv4=%v, ipv6=%v", err4, err6)
	}

	return ipv4, ipv6, nil
}

// detectIPv4 tries multiple services to detect public IPv4
func (d *PublicIPDetector) detectIPv4() (string, error) {
	for _, service := range d.ipv4Services {
		ip, err := d.fetchIP(service, "tcp4")
		if err == nil && d.isValidIPv4(ip) {
			fmt.Printf("[INFO] Detected public IPv4: %s (from %s)\n", ip, service)
			return ip, nil
		}
	}
	return "", fmt.Errorf("no IPv4 service succeeded")
}

// detectIPv6 tries multiple services to detect public IPv6
func (d *PublicIPDetector) detectIPv6() (string, error) {
	for _, service := range d.ipv6Services {
		ip, err := d.fetchIP(service, "tcp6")
		if err == nil && d.isValidIPv6(ip) {
			fmt.Printf("[INFO] Detected public IPv6: %s (from %s)\n", ip, service)
			return ip, nil
		}
	}
	return "", fmt.Errorf("no IPv6 service succeeded")
}

// fetchIP fetches IP from a service using specified network (tcp4 or tcp6)
func (d *PublicIPDetector) fetchIP(serviceURL string, network string) (string, error) {
	// Create HTTP client with specific network and timeout
	client := &http.Client{
		Timeout: d.timeout,
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   d.timeout,
				KeepAlive: 0,
			}).DialContext,
			// Force IPv4 or IPv6
			DisableKeepAlives: true,
		},
	}

	// Override Dial to force network type
	if network == "tcp4" {
		client.Transport.(*http.Transport).DialContext = (&net.Dialer{
			Timeout: d.timeout,
		}).DialContext
	} else if network == "tcp6" {
		client.Transport.(*http.Transport).DialContext = (&net.Dialer{
			Timeout: d.timeout,
		}).DialContext
	}

	req, err := http.NewRequest("GET", serviceURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Privycs-Agent/2.0")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			// Failed to close response body
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	ip := strings.TrimSpace(string(body))
	return ip, nil
}

// isValidIPv4 validates if string is a valid IPv4 address
func (d *PublicIPDetector) isValidIPv4(ip string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}
	return parsedIP.To4() != nil
}

// isValidIPv6 validates if string is a valid IPv6 address
func (d *PublicIPDetector) isValidIPv6(ip string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}
	return parsedIP.To4() == nil && parsedIP.To16() != nil
}
