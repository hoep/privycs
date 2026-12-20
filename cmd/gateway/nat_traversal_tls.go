package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TURN over TLS takes its certificate from the gateway's Let's Encrypt
// lineages, the same ones the SSL page manages. /etc/letsencrypt/live is
// root-only; the gateway runs as privycs with sudo, like the HTTPS and IPSec
// certificate pipelines.

// turnTLSCertLoader loads the certificate for a hostname. Tests replace it.
var turnTLSCertLoader = loadLetsEncryptCertificate

// turnTLSCertRefresh is how long a loaded certificate is used before it is
// read again, so a renewal is picked up without a restart.
const turnTLSCertRefresh = 12 * time.Hour

// loadLetsEncryptCertificate returns the certificate of the lineage named
// after hostname or, failing that, of a parent lineage whose certificate
// covers hostname (a wildcard).
func loadLetsEncryptCertificate(hostname string) (*tls.Certificate, error) {
	if testing.Testing() {
		return nil, fmt.Errorf("reading Let's Encrypt keys is refused under go test")
	}
	liveDir := getDefaultSSLConfig().Certbot.LiveDir
	var tried []string
	for name := hostname; strings.Contains(name, "."); {
		cert, err := loadLineage(filepath.Join(liveDir, name), hostname)
		if err == nil {
			return cert, nil
		}
		tried = append(tried, name+": "+err.Error())
		idx := strings.IndexByte(name, '.')
		name = name[idx+1:]
		if !strings.Contains(name, ".") {
			break // never a TLD-only lineage
		}
	}
	return nil, fmt.Errorf("no certificate for %s (%s)", hostname, strings.Join(tried, "; "))
}

func loadLineage(dir, hostname string) (*tls.Certificate, error) {
	chain, err := sudoReadStdout(filepath.Join(dir, "fullchain.pem"))
	if err != nil {
		return nil, err
	}
	key, err := sudoReadStdout(filepath.Join(dir, "privkey.pem"))
	if err != nil {
		return nil, err
	}
	return certificateForHost(chain, key, hostname)
}

// certificateForHost parses a PEM pair and checks that it is valid for
// hostname now.
func certificateForHost(chainPEM, keyPEM []byte, hostname string) (*tls.Certificate, error) {
	cert, err := tls.X509KeyPair(chainPEM, keyPEM)
	if err != nil {
		return nil, err
	}
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		return nil, err
	}
	if err := leaf.VerifyHostname(hostname); err != nil {
		return nil, err
	}
	if now := time.Now(); now.After(leaf.NotAfter) || now.Before(leaf.NotBefore) {
		return nil, fmt.Errorf("certificate not valid now (until %s)", leaf.NotAfter.Format(time.DateOnly))
	}
	cert.Leaf = leaf
	return &cert, nil
}

// sudoReadStdout reads a root-only file. Only stdout is used: a sudo warning
// on stderr must not end up in key material.
func sudoReadStdout(path string) ([]byte, error) {
	// #nosec G204 -- path is <certbot live dir>/<lineage>/<fixed file name>
	out, err := exec.Command("sudo", "cat", path).Output()
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	return out, nil
}

// turnTLSCertCache serves the certificate to the TLS listener and reloads it
// every turnTLSCertRefresh. A failed reload keeps the previous certificate.
type turnTLSCertCache struct {
	hostname string
	mu       sync.Mutex
	cert     *tls.Certificate
	loadedAt time.Time
}

func newTURNTLSCertCache(hostname string) (*turnTLSCertCache, error) {
	cert, err := turnTLSCertLoader(hostname)
	if err != nil {
		return nil, err
	}
	return &turnTLSCertCache{hostname: hostname, cert: cert, loadedAt: time.Now()}, nil
}

func (c *turnTLSCertCache) getCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.loadedAt) > turnTLSCertRefresh {
		if cert, err := turnTLSCertLoader(c.hostname); err == nil {
			c.cert = cert
		}
		c.loadedAt = time.Now()
	}
	return c.cert, nil
}
