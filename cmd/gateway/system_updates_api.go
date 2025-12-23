package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// SystemUpdatesAPIHandler handles system updates for the local gateway server
type SystemUpdatesAPIHandler struct {
	gateway *Gateway
}

// NewSystemUpdatesAPIHandler creates a new system updates handler
func NewSystemUpdatesAPIHandler(gateway *Gateway) *SystemUpdatesAPIHandler {
	return &SystemUpdatesAPIHandler{gateway: gateway}
}

// Package represents an upgradable package
type Package struct {
	Name           string `json:"name"`
	CurrentVersion string `json:"currentVersion"`
	NewVersion     string `json:"newVersion"`
	Arch           string `json:"arch"`
	Source         string `json:"source,omitempty"`
}

// UpdateCheckResponse represents the response for update check
type UpdateCheckResponse struct {
	Packages []Package `json:"packages"`
	OSInfo   string    `json:"os_info"`
	Count    int       `json:"count"`
}

// HandleCheckUpdates checks for available system updates (local execution)
func (h *SystemUpdatesAPIHandler) HandleCheckUpdates(w http.ResponseWriter, r *http.Request) {
	log.Println("[SystemUpdates] Checking for updates on gateway server")

	// Get OS info
	osInfo := getOSInfo()

	// Update package lists
	updateCmd := exec.Command("apt-get", "update")
	updateCmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	if err := updateCmd.Run(); err != nil {
		log.Printf("[SystemUpdates] Warning: apt-get update failed: %v", err)
	}

	// Get upgradable packages
	packages, err := getUpgradablePackages()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to check updates: %v", err), http.StatusInternalServerError)
		return
	}

	response := UpdateCheckResponse{
		Packages: packages,
		OSInfo:   osInfo,
		Count:    len(packages),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HandleUpgrade performs system upgrade with streaming output (local execution)
func (h *SystemUpdatesAPIHandler) HandleUpgrade(w http.ResponseWriter, r *http.Request) {
	log.Println("[SystemUpdates] Starting system upgrade on gateway server")

	// Set headers for streaming
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// Send initial message
	sendStreamLine(w, flusher, "info", "Preparing system upgrade...")

	// Run apt-get upgrade with real-time output
	cmd := exec.Command("apt-get", "upgrade", "-y")
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		sendStreamLine(w, flusher, "error", fmt.Sprintf("Failed to create stdout pipe: %v", err))
		sendStreamComplete(w, flusher, false, err.Error())
		return
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		sendStreamLine(w, flusher, "error", fmt.Sprintf("Failed to create stderr pipe: %v", err))
		sendStreamComplete(w, flusher, false, err.Error())
		return
	}

	if err := cmd.Start(); err != nil {
		sendStreamLine(w, flusher, "error", fmt.Sprintf("Failed to start upgrade: %v", err))
		sendStreamComplete(w, flusher, false, err.Error())
		return
	}

	// Stream stdout
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			lineType := classifyOutputLine(line)
			sendStreamLine(w, flusher, lineType, line)
		}
	}()

	// Stream stderr
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			sendStreamLine(w, flusher, "warning", line)
		}
	}()

	// Wait for completion
	if err := cmd.Wait(); err != nil {
		sendStreamLine(w, flusher, "error", fmt.Sprintf("Upgrade failed: %v", err))
		sendStreamComplete(w, flusher, false, err.Error())
		return
	}

	sendStreamLine(w, flusher, "success", "System upgrade completed successfully!")
	sendStreamComplete(w, flusher, true, "")
}

// Helper functions

func sendStreamLine(w http.ResponseWriter, flusher http.Flusher, lineType, text string) {
	data := map[string]interface{}{
		"line":      text,
		"type":      lineType,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	json.NewEncoder(w).Encode(data)
	flusher.Flush()
}

func sendStreamComplete(w http.ResponseWriter, flusher http.Flusher, success bool, errorMsg string) {
	data := map[string]interface{}{
		"complete":  true,
		"success":   success,
		"error":     errorMsg,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	json.NewEncoder(w).Encode(data)
	flusher.Flush()
}

func classifyOutputLine(line string) string {
	lowerLine := strings.ToLower(line)
	if strings.Contains(lowerLine, "error") || strings.Contains(lowerLine, "failed") {
		return "error"
	}
	if strings.Contains(lowerLine, "warning") || strings.Contains(lowerLine, "warn") {
		return "warning"
	}
	if strings.Contains(lowerLine, "done") || strings.Contains(lowerLine, "complete") ||
		strings.Contains(lowerLine, "unpacking") || strings.Contains(lowerLine, "setting up") {
		return "success"
	}
	return "info"
}

func getOSInfo() string {
	// Try to read from /etc/os-release
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Unknown"
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			value := strings.TrimPrefix(line, "PRETTY_NAME=")
			value = strings.Trim(value, "\"")
			return value
		}
	}

	return "Linux"
}

func getUpgradablePackages() ([]Package, error) {
	cmd := exec.Command("apt", "list", "--upgradable")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list upgradable packages: %w", err)
	}

	var packages []Package
	lines := strings.Split(string(output), "\n")

	// Pattern: package/source version arch [upgradable from: old_version]
	pattern := regexp.MustCompile(`^([^/]+)/([^\s]+)\s+([^\s]+)\s+([^\s]+)\s+\[upgradable from:\s+([^\]]+)\]`)

	for _, line := range lines {
		if strings.HasPrefix(line, "Listing...") || line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 6 {
			packages = append(packages, Package{
				Name:           matches[1],
				Source:         matches[2],
				NewVersion:     matches[3],
				Arch:           matches[4],
				CurrentVersion: matches[5],
			})
		}
	}

	return packages, nil
}

// RegisterSystemUpdatesRoutes registers routes for local system updates
func (h *SystemUpdatesAPIHandler) RegisterSystemUpdatesRoutes(router interface{}, authMiddleware *AuthMiddleware) {
	// Type assert to mux.Router
	muxRouter, ok := router.(interface {
		HandleFunc(path string, f func(http.ResponseWriter, *http.Request)) interface{ Methods(methods ...string) interface{} }
	})
	if !ok {
		log.Println("[SystemUpdates] Warning: Could not register routes - invalid router type")
		return
	}

	muxRouter.HandleFunc("/api/v1/system/updates/check",
		authMiddleware.RequireAdmin(h.HandleCheckUpdates)).Methods("POST", "OPTIONS")

	muxRouter.HandleFunc("/api/v1/system/updates/upgrade",
		authMiddleware.RequireAdmin(h.HandleUpgrade)).Methods("POST", "OPTIONS")

	log.Println("[SystemUpdates] Routes registered: /api/v1/system/updates/check, /api/v1/system/updates/upgrade")
}
