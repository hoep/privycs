package main

import (
	"sync/atomic"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

type countingOutput struct{ n atomic.Int32 }

func (c *countingOutput) Write(logger.StructuredLog) error { c.n.Add(1); return nil }
func (c *countingOutput) Close() error                     { return nil }
func (c *countingOutput) Name() string                     { return "websocket" }

// Remote logging could be switched off but never on again: only "off" was
// handled. Off/on/on must end with exactly one remote output.
func TestSetRemoteLoggingToggles(t *testing.T) {
	prev := logger.GetGlobalLogger()
	t.Cleanup(func() { logger.SetGlobalLogger(prev) })

	remote := &countingOutput{}
	sl := logger.NewStructuredLogger(logger.LoggerConfig{Component: "agent", Level: logger.INFO, Outputs: []logger.LogOutput{remote}})
	logger.SetGlobalLogger(sl)
	w := &WebSocketAgent{remoteLogOutput: remote}

	w.setRemoteLogging(false)
	before := remote.n.Load()
	sl.Info("while off")
	if remote.n.Load() != before {
		t.Fatal("remote output still receives logs after disable")
	}

	w.setRemoteLogging(true)
	w.setRemoteLogging(true)
	before = remote.n.Load()
	sl.Info("while on")
	if got := remote.n.Load() - before; got != 1 {
		t.Fatalf("remote output received %d writes for one log, want 1 (re-enable twice must not duplicate)", got)
	}
}
