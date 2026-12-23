package main

import (
	"testing"
	"time"
)

func TestAgentConnTracker_WaitsForRunningHandlers(t *testing.T) {
	var tr agentConnTracker
	if left := tr.wait(time.Millisecond); left != 0 {
		t.Fatalf("idle tracker: %d left", left)
	}
	if !tr.enter() || !tr.enter() {
		t.Fatal("enter refused before shutdown")
	}
	tr.stopAccepting()
	if tr.enter() {
		t.Fatal("enter accepted during shutdown")
	}
	if left := tr.wait(10 * time.Millisecond); left != 2 {
		t.Fatalf("timeout must report the running handlers, got %d", left)
	}
	done := make(chan int, 1)
	go func() { done <- tr.wait(5 * time.Second) }()
	tr.leave()
	tr.leave()
	if left := <-done; left != 0 {
		t.Fatalf("after both left: %d", left)
	}
}

func TestShutdownHTTPServer_WithoutServerReturnsAtOnce(t *testing.T) {
	select {
	case err := <-(&Gateway{}).shutdownHTTPServer(time.Second):
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("no result")
	}
}
