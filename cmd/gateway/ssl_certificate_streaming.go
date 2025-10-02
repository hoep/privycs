package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"time"
)

// executeWithStreaming executes a command with real-time output streaming
func (h *SSLAPIHandler) executeWithStreaming(w http.ResponseWriter, cmd *exec.Cmd, domain string) {
	// Set up real-time output streaming
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Transfer-Encoding", "chunked")

	// Send progress messages immediately with proper flushing
	w.Write([]byte(`{"type":"progress","message":"Starting certificate generation..."}` + "\n"))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	w.Write([]byte(`{"type":"progress","message":"Validating domain ownership via DNS challenge..."}` + "\n"))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	// Execute the certbot command with real-time output streaming
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Failed to create stdout pipe: %s"}`+"\n", err.Error())))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Failed to create stderr pipe: %s"}`+"\n", err.Error())))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Failed to start certbot: %s"}`+"\n", err.Error())))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return
	}

	// Create channels for streaming output and collect all output
	outputChan := make(chan string, 100)
	var allOutput []string

	// Read stdout in goroutine
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			outputChan <- line
		}
	}()

	// Read stderr in goroutine
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			outputChan <- line
		}
	}()

	// Stream output in real-time and collect for analysis
	go func() {
		for line := range outputChan {
			allOutput = append(allOutput, line)
			// Send raw certbot output to frontend
			escapedLine := strings.ReplaceAll(line, `"`, `\"`)
			w.Write([]byte(fmt.Sprintf(`{"type":"output","message":"%s"}`+"\n", escapedLine)))
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
	}()

	// Wait for command to complete
	cmdErr := cmd.Wait()
	close(outputChan)

	// Small delay to let all output get processed
	time.Sleep(100 * time.Millisecond)

	// Analyze the full output to determine what actually happened
	fullOutput := strings.Join(allOutput, "\n")
	isRenewalNotDue := strings.Contains(fullOutput, "Certificate not yet due for renewal") ||
		strings.Contains(fullOutput, "no action taken")

	if cmdErr != nil {
		h.logDeployment(domain, "generation", "failed", "error", cmdErr.Error(), 100)

		w.Write([]byte(`{"type":"progress","message":"Certificate generation failed"}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Certificate generation failed: %s"}`+"\n",
			cmdErr.Error())))
	} else if isRenewalNotDue {
		// Certificate exists and is not due for renewal
		h.logDeployment(domain, "generation", "skipped", "info", "Certificate not yet due for renewal", 100)

		w.Write([]byte(`{"type":"progress","message":"Certificate not yet due for renewal"}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		w.Write([]byte(`{"type":"info","success":true,"message":"Certificate not yet due for renewal - no action taken"}` + "\n"))
	} else {
		// New certificate was generated
		h.logDeployment(domain, "generation", "completed", "success", "Certificate generated successfully", 100)
		h.logEvent(domain, "certificate_generated", "info", "New certificate generated", nil)

		w.Write([]byte(`{"type":"progress","message":"Certificate generated successfully!"}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		// Automatically configure Nginx after successful certificate generation
		w.Write([]byte(`{"type":"progress","message":"Configuring Nginx SSL termination..."}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		nginxConfigured := h.autoConfigureNginx(domain)
		if nginxConfigured {
			w.Write([]byte(`{"type":"progress","message":"Nginx configuration updated successfully!"}` + "\n"))
			h.logDeployment(domain, "nginx", "completed", "success", "Nginx configuration automated", 100)
		} else {
			w.Write([]byte(`{"type":"progress","message":"Warning: Nginx configuration failed, manual setup required"}` + "\n"))
			h.logDeployment(domain, "nginx", "failed", "warning", "Nginx configuration automation failed", 100)
		}

		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		w.Write([]byte(`{"type":"success","success":true,"message":"Certificate generated and SSL termination configured successfully"}` + "\n"))
	}

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}
