package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/hoep/privycs/pkg/logger"
)

// handleAgentBinaryDownload serves the compiled agent binary for remote installation.
// Called by the enrollment install script on fresh servers.
// The URL pattern /downloads/privycs-agent-{arch} matches what the script expects,
// but we serve the same amd64 binary regardless (cross-compilation can be added later).
func (g *Gateway) handleAgentBinaryDownload(w http.ResponseWriter, r *http.Request) {
	// Resolve agent binary path relative to the gateway executable
	execPath, err := os.Executable()
	if err != nil {
		logger.Error("Failed to determine executable path: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	binDir := filepath.Dir(execPath)
	agentPath := filepath.Join(binDir, "agent")

	// Check if binary exists
	info, err := os.Stat(agentPath)
	if err != nil {
		logger.Error("Agent binary not found at %s: %v", agentPath, err)
		respondWithError(w, http.StatusNotFound, "Agent binary not available. Compile with: make agent", nil)
		return
	}

	// Add SHA256 checksum header (backward-compatible -- old agents ignore it)
	checksum, _, checksumErr := g.getAgentBinaryChecksum()
	if checksumErr == nil {
		w.Header().Set("X-Checksum-SHA256", checksum)
	}

	// Serve the binary file
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=privycs-agent")
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))

	http.ServeFile(w, r, agentPath)
}
