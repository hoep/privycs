package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/coreos/go-systemd/v22/daemon"
	"github.com/fsnotify/fsnotify"
	"github.com/hoep/privycs/pkg/security"
)

// CertWatcher monitors certificate files and triggers reloads
type CertWatcher struct {
	sslDir          string
	domain          string
	watchInterval   time.Duration
	watcher         *fsnotify.Watcher
	certHashes      map[string]string
	gatewayURL      string
	notificationURL string
	ctx             context.Context
	cancel          context.CancelFunc
}

// NewCertWatcher creates a new certificate watcher
func NewCertWatcher() *CertWatcher {
	ctx, cancel := context.WithCancel(context.Background())

	return &CertWatcher{
		sslDir:          getEnv("SSL_DIR", "/home/privycs/projects/privycs/ssl"),
		domain:          getEnv("PRIVYCS_DOMAIN", "privycs.com"),
		watchInterval:   getEnvDuration("WATCH_INTERVAL", 30*time.Second),
		certHashes:      make(map[string]string),
		gatewayURL:      getEnv("GATEWAY_RELOAD_URL", "http://localhost:8080/api/v1/admin/reload-certs"),
		notificationURL: getEnv("WEBHOOK_URL", ""),
		ctx:             ctx,
		cancel:          cancel,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value + "s"); err == nil {
			return duration
		}
	}
	return defaultValue
}

// calculateFileHash calculates SHA256 hash of a file
func (cw *CertWatcher) calculateFileHash(filePath string) (string, error) {
	// Validate path to prevent directory traversal
	if err := security.ValidatePath(filePath); err != nil {
		return "", fmt.Errorf("path validation failed for '%s': %w", filePath, err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}

// initWatcher initializes the file system watcher
func (cw *CertWatcher) initWatcher() error {
	var err error
	cw.watcher, err = fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create file watcher: %v", err)
	}

	// Watch SSL directory
	err = cw.watcher.Add(cw.sslDir)
	if err != nil {
		return fmt.Errorf("failed to watch SSL directory %s: %v", cw.sslDir, err)
	}

	log.Printf("Watching SSL directory: %s", cw.sslDir)

	// Initialize certificate hashes
	certFiles := []string{
		filepath.Join(cw.sslDir, "privycs.crt"),
		filepath.Join(cw.sslDir, "privycs.key"),
		filepath.Join(cw.sslDir, "privycs-chain.crt"),
	}

	for _, certFile := range certFiles {
		if hash, err := cw.calculateFileHash(certFile); err == nil {
			cw.certHashes[certFile] = hash
			log.Printf("Initial hash for %s: %s", filepath.Base(certFile), hash[:16]+"...")
		}
	}

	return nil
}

// checkCertificateChanges checks if certificates have changed
func (cw *CertWatcher) checkCertificateChanges() bool {
	changed := false
	certFiles := []string{
		filepath.Join(cw.sslDir, "privycs.crt"),
		filepath.Join(cw.sslDir, "privycs.key"),
		filepath.Join(cw.sslDir, "privycs-chain.crt"),
	}

	for _, certFile := range certFiles {
		currentHash, err := cw.calculateFileHash(certFile)
		if err != nil {
			log.Printf("Warning: Could not calculate hash for %s: %v", certFile, err)
			continue
		}

		if previousHash, exists := cw.certHashes[certFile]; exists {
			if currentHash != previousHash {
				log.Printf("Certificate change detected: %s", filepath.Base(certFile))
				log.Printf("Old hash: %s", previousHash[:16]+"...")
				log.Printf("New hash: %s", currentHash[:16]+"...")
				cw.certHashes[certFile] = currentHash
				changed = true
			}
		} else {
			// New file detected
			log.Printf("New certificate file detected: %s", filepath.Base(certFile))
			cw.certHashes[certFile] = currentHash
			changed = true
		}
	}

	return changed
}

// triggerGatewayReload triggers certificate reload in Gateway
func (cw *CertWatcher) triggerGatewayReload() error {
	log.Printf("Triggering Gateway certificate reload...")

	// Implementation would use HTTP client to call Gateway reload endpoint
	// For now, we'll simulate this
	log.Printf("POST %s", cw.gatewayURL)

	// TODO: Implement actual HTTP call
	// resp, err := http.Post(cw.gatewayURL, "application/json", bytes.NewBuffer([]byte("{\"action\":\"reload_certificates\"}")))

	return nil
}

// sendNotification sends notification about certificate changes
func (cw *CertWatcher) sendNotification(message string) {
	if cw.notificationURL == "" {
		return
	}

	log.Printf("Sending notification: %s", message)
	// TODO: Implement webhook notification
}

// watchFileSystemEvents processes file system events
func (cw *CertWatcher) watchFileSystemEvents() {
	defer cw.watcher.Close()

	ticker := time.NewTicker(cw.watchInterval)
	defer ticker.Stop()

	log.Printf("Certificate watcher started (interval: %v)", cw.watchInterval)

	// Notify systemd that we're ready
	daemon.SdNotify(false, daemon.SdNotifyReady)

	for {
		select {
		case <-cw.ctx.Done():
			log.Println("Certificate watcher stopping...")
			return

		case event, ok := <-cw.watcher.Events:
			if !ok {
				log.Println("File watcher events channel closed")
				return
			}

			// Check if it's a certificate file
			if filepath.Ext(event.Name) == ".crt" || filepath.Ext(event.Name) == ".key" || filepath.Ext(event.Name) == ".pem" {
				log.Printf("File system event: %s %s", event.Op, event.Name)

				// Small delay to ensure file write is complete
				time.Sleep(1 * time.Second)

				if cw.checkCertificateChanges() {
					if err := cw.triggerGatewayReload(); err != nil {
						log.Printf("Failed to trigger Gateway reload: %v", err)
						cw.sendNotification(fmt.Sprintf("Gateway reload failed: %v", err))
					} else {
						log.Println("Gateway certificate reload triggered successfully")
						cw.sendNotification("Certificate reload completed successfully")
					}
				}
			}

		case err, ok := <-cw.watcher.Errors:
			if !ok {
				log.Println("File watcher errors channel closed")
				return
			}
			log.Printf("File watcher error: %v", err)

		case <-ticker.C:
			// Periodic check for certificate changes
			if cw.checkCertificateChanges() {
				log.Println("Periodic check detected certificate changes")
				if err := cw.triggerGatewayReload(); err != nil {
					log.Printf("Failed to trigger Gateway reload: %v", err)
				} else {
					log.Println("Gateway certificate reload triggered successfully")
				}
			}

			// Send keepalive to systemd
			daemon.SdNotify(false, daemon.SdNotifyWatchdog)
		}
	}
}

// Start starts the certificate watcher
func (cw *CertWatcher) Start() error {
	log.Printf("Starting certificate watcher for domain: %s", cw.domain)

	if err := cw.initWatcher(); err != nil {
		return err
	}

	go cw.watchFileSystemEvents()

	return nil
}

// Stop stops the certificate watcher
func (cw *CertWatcher) Stop() {
	log.Println("Stopping certificate watcher...")
	cw.cancel()
	if cw.watcher != nil {
		cw.watcher.Close()
	}
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Privycs Certificate Watcher starting...")

	watcher := NewCertWatcher()

	// Handle signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	if err := watcher.Start(); err != nil {
		log.Fatalf("Failed to start certificate watcher: %v", err)
	}

	// Wait for shutdown signal
	sig := <-sigChan
	log.Printf("Received signal: %v", sig)

	if sig == syscall.SIGHUP {
		log.Println("Reloading configuration...")
		// TODO: Implement configuration reload
		return
	}

	// Graceful shutdown
	watcher.Stop()
	log.Println("Certificate watcher stopped")
}
