package main

import (
	"context"
	"errors"
	"testing"
)

// cn1ProtFakeProtocol is a minimal VPNProtocol test double used only to
// exercise ProtocolManager.Connect/Disconnect without touching any real
// system commands.
type cn1ProtFakeProtocol struct {
	name       string
	available  bool
	upErr      error
	downErr    error
	upCalled   bool
	downCalled bool
}

func (f *cn1ProtFakeProtocol) Name() string { return f.name }

func (f *cn1ProtFakeProtocol) Up(ctx context.Context) error {
	f.upCalled = true
	return f.upErr
}

func (f *cn1ProtFakeProtocol) Down(ctx context.Context) error {
	f.downCalled = true
	return f.downErr
}

func (f *cn1ProtFakeProtocol) Status() ProtocolStatus { return ProtocolStatus{Protocol: f.name} }

func (f *cn1ProtFakeProtocol) IsAvailable() bool { return f.available }

func (f *cn1ProtFakeProtocol) Configure(cfg []byte) error { return nil }

// CN1ProtTestConnect_NoActiveProtocol verifies Connect returns a
// ProtocolError when nothing has been registered/activated.
func CN1ProtTestConnect_NoActiveProtocol(t *testing.T) {
	t.Parallel()
	pm := NewProtocolManager(NewLogger(false))
	err := pm.Connect(context.Background())
	if err == nil {
		t.Fatal("expected error when no active protocol is set")
	}
	var pe *ProtocolError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *ProtocolError, got %T", err)
	}
}

// CN1ProtTestConnect_Success verifies Connect delegates to the active
// protocol's Up method.
func CN1ProtTestConnect_Success(t *testing.T) {
	t.Parallel()
	pm := NewProtocolManager(NewLogger(false))
	fake := &cn1ProtFakeProtocol{name: "fake", available: true}
	pm.Register(fake)
	if err := pm.SetActive("fake"); err != nil {
		t.Fatalf("SetActive failed: %v", err)
	}
	if err := pm.Connect(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !fake.upCalled {
		t.Error("expected Up() to be called on the active protocol")
	}
}

// CN1ProtTestConnect_PropagatesError verifies errors from the active
// protocol's Up method are returned unchanged.
func CN1ProtTestConnect_PropagatesError(t *testing.T) {
	t.Parallel()
	pm := NewProtocolManager(NewLogger(false))
	wantErr := errors.New("boom")
	fake := &cn1ProtFakeProtocol{name: "fake", available: true, upErr: wantErr}
	pm.Register(fake)
	_ = pm.SetActive("fake")
	if err := pm.Connect(context.Background()); !errors.Is(err, wantErr) {
		t.Errorf("expected error to propagate, got %v", err)
	}
}

// CN1ProtTestDisconnect_NoActiveProtocol verifies Disconnect returns an
// error when nothing is active.
func CN1ProtTestDisconnect_NoActiveProtocol(t *testing.T) {
	t.Parallel()
	pm := NewProtocolManager(NewLogger(false))
	if err := pm.Disconnect(context.Background()); err == nil {
		t.Fatal("expected error when no active protocol is set")
	}
}

// CN1ProtTestDisconnect_Success verifies Disconnect delegates to the active
// protocol's Down method.
func CN1ProtTestDisconnect_Success(t *testing.T) {
	t.Parallel()
	pm := NewProtocolManager(NewLogger(false))
	fake := &cn1ProtFakeProtocol{name: "fake", available: true}
	pm.Register(fake)
	_ = pm.SetActive("fake")
	if err := pm.Disconnect(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !fake.downCalled {
		t.Error("expected Down() to be called on the active protocol")
	}
}
