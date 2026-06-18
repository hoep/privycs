package main

import (
	"net/http"
	"os"
	"runtime"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// handleAgentBinaryDownload serves the compiled agent binary for remote installation.
// Called by the enrollment install script on fresh servers and by the agent
// self-update. The URL pattern /downloads/privycs-agent-{arch} carries the requested
// GOARCH; we serve the matching cross-built binary (falling back to the gateway's
// co-located agent when only its own arch is available).
func (g *Gateway) handleAgentBinaryDownload(w http.ResponseWriter, r *http.Request) {
	arch := normalizeGoArch(mux.Vars(r)["arch"])
	if arch == "" {
		arch = normalizeGoArch(runtime.GOARCH)
	}

	agentPath := g.agentBinaryPathForArch(arch)
	if agentPath == "" {
		logger.Error("Failed to resolve agent binary path for arch %s", arch)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	info, err := os.Stat(agentPath)
	if err != nil {
		logger.Error("Agent binary not found at %s (arch %s): %v", agentPath, arch, err)
		respondWithError(w, http.StatusNotFound, "Agent binary not available for "+arch+". Build with: make publish-server-multiarch", nil)
		return
	}

	// Add SHA256 checksum header over the SAME file we serve (old agents ignore it).
	if checksum, _, checksumErr := g.getAgentBinaryChecksum(arch); checksumErr == nil {
		w.Header().Set("X-Checksum-SHA256", checksum)
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=privycs-agent")
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))

	http.ServeFile(w, r, agentPath)
}
