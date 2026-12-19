package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// systemUpgradeRunning allows one package upgrade at a time: a second
// apt-get would fail on the dpkg lock in the middle of the first one's output.
var systemUpgradeRunning sync.Mutex

// upgradeStream serialises the NDJSON lines of one upgrade onto the response.
// stdout and stderr are copied by separate goroutines, and a ResponseWriter
// is not safe for concurrent writes. After detach (timeout, client gone) the
// lines go only to the log while the upgrade runs on.
type upgradeStream struct {
	mu       sync.Mutex
	w        http.ResponseWriter
	flusher  http.Flusher
	detached bool
}

func (s *upgradeStream) line(lineType, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.detached {
		// Nobody follows the page any more: keep the output in the log.
		logger.Info("[SystemUpdates] %s: %s", lineType, text)
		return
	}
	sendStreamLine(s.w, s.flusher, lineType, text)
}

func (s *upgradeStream) complete(success bool, errorMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.detached {
		return
	}
	sendStreamComplete(s.w, s.flusher, success, errorMsg)
}

// pending tells the page the upgrade continues without it, then detaches.
func (s *upgradeStream) pending(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.detached {
		sendStreamPending(s.w, s.flusher, msg)
	}
	s.detached = true
}

// detach stops writing to the response; the handler is about to return.
func (s *upgradeStream) detach() {
	s.mu.Lock()
	s.detached = true
	s.mu.Unlock()
}

// streamLineWriter is the io.Writer for cmd.Stdout / cmd.Stderr. exec copies
// the process output into it and cmd.Wait waits for that copy to finish, so
// no output is lost; reading StdoutPipe while Wait runs (the old approach)
// is documented as incorrect and could drop the last lines.
type streamLineWriter struct {
	mu       sync.Mutex
	buf      bytes.Buffer
	stream   *upgradeStream
	classify func(string) string
}

func (lw *streamLineWriter) Write(p []byte) (int, error) {
	lw.mu.Lock()
	defer lw.mu.Unlock()
	lw.buf.Write(p)
	for {
		data := lw.buf.Bytes()
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		text := string(bytes.TrimRight(data[:i], "\r"))
		lw.buf.Next(i + 1)
		if text != "" {
			lw.stream.line(lw.classify(text), text)
		}
	}
	return len(p), nil
}

// flush emits a last line that had no trailing newline.
func (lw *streamLineWriter) flush() {
	lw.mu.Lock()
	defer lw.mu.Unlock()
	if text := string(bytes.TrimRight(lw.buf.Bytes(), "\r\n")); text != "" {
		lw.stream.line(lw.classify(text), text)
	}
	lw.buf.Reset()
}

func sendStreamPending(w http.ResponseWriter, flusher http.Flusher, msg string) {
	data := map[string]interface{}{
		"complete":  true,
		"pending":   true,
		"success":   false,
		"error":     msg,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	_ = json.NewEncoder(w).Encode(data)
	flusher.Flush()
}
