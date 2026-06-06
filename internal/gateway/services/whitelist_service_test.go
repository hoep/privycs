package services

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

type fakeWhitelistStore struct {
	created     *repository.WhitelistEntry
	createErr   error
	updated     *repository.WhitelistEntry
	updateErr   error
	deletedID   int64
	deleteAgent string
	deleteErr   error
	listResult  []repository.WhitelistEntry
	listErr     error
}

func (f *fakeWhitelistStore) GetAllEntries(_ context.Context, _ string) ([]repository.WhitelistEntry, error) {
	return f.listResult, f.listErr
}

func (f *fakeWhitelistStore) CreateEntry(_ context.Context, e *repository.WhitelistEntry) error {
	f.created = e
	return f.createErr
}

func (f *fakeWhitelistStore) UpdateEntry(_ context.Context, e *repository.WhitelistEntry) error {
	f.updated = e
	return f.updateErr
}

func (f *fakeWhitelistStore) DeleteEntryByID(_ context.Context, id int64, agentID string) error {
	f.deletedID = id
	f.deleteAgent = agentID
	return f.deleteErr
}

func TestWhitelistService_CreateEntry_BareIP(t *testing.T) {
	store := &fakeWhitelistStore{}
	svc := NewWhitelistService(store)

	entry, isCIDR, err := svc.CreateEntry(context.Background(), "agent-1", "alice", "1.2.3.4", "blocked false positive")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isCIDR {
		t.Error("a bare IP must not be reported as CIDR")
	}
	if store.created == nil {
		t.Fatal("entry was not persisted")
	}
	if store.created.WhitelistType != "ip" {
		t.Errorf("WhitelistType = %q, want ip", store.created.WhitelistType)
	}
	if store.created.AgentID != "agent-1" || *store.created.CreatedBy != "alice" || *store.created.Reason != "blocked false positive" {
		t.Errorf("entry fields not built from inputs: %+v", store.created)
	}
	if !store.created.IsActive {
		t.Error("new entry should be active")
	}
	if entry != store.created {
		t.Error("returned entry should be the persisted one")
	}
}

func TestWhitelistService_CreateEntry_CIDR(t *testing.T) {
	store := &fakeWhitelistStore{}
	svc := NewWhitelistService(store)

	_, isCIDR, err := svc.CreateEntry(context.Background(), "a", "u", "10.0.0.0/24", "r")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isCIDR {
		t.Error("expected CIDR to be reported")
	}
	if store.created.WhitelistType != "cidr" {
		t.Errorf("WhitelistType = %q, want cidr", store.created.WhitelistType)
	}
}

func TestWhitelistService_CreateEntry_InvalidInput(t *testing.T) {
	store := &fakeWhitelistStore{}
	svc := NewWhitelistService(store)

	_, _, err := svc.CreateEntry(context.Background(), "a", "u", "not-an-ip", "r")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %v", err)
	}
	if ve.Msg != "Invalid IP/CIDR" {
		t.Errorf("Msg = %q, want Invalid IP/CIDR", ve.Msg)
	}
	if ve.Unwrap() == nil {
		t.Error("ValidationError should wrap the parser error so the handler can surface it")
	}
	if store.created != nil {
		t.Error("must not persist on invalid input")
	}
}

func TestWhitelistService_CreateEntry_StoreError(t *testing.T) {
	store := &fakeWhitelistStore{createErr: errors.New("db down")}
	svc := NewWhitelistService(store)

	_, _, err := svc.CreateEntry(context.Background(), "a", "u", "1.2.3.4", "r")
	if err == nil || err.Error() != "db down" {
		t.Fatalf("expected store error to propagate, got %v", err)
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		t.Error("a store error must not be a ValidationError")
	}
}

func TestWhitelistService_UpdateEntry(t *testing.T) {
	store := &fakeWhitelistStore{}
	svc := NewWhitelistService(store)

	entry, err := svc.UpdateEntry(context.Background(), 7, "agent-1", "10.0.0.0/24", "r")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.updated == nil || store.updated.ID != 7 || store.updated.WhitelistType != "cidr" {
		t.Errorf("updated entry wrong: %+v", store.updated)
	}
	if store.updated.UpdatedAt == nil {
		t.Error("UpdatedAt should be stamped on update")
	}
	if entry != store.updated {
		t.Error("returned entry should be the persisted one")
	}
}

func TestWhitelistService_UpdateEntry_InvalidInput(t *testing.T) {
	store := &fakeWhitelistStore{}
	svc := NewWhitelistService(store)

	_, err := svc.UpdateEntry(context.Background(), 1, "a", "bad", "r")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %v", err)
	}
	if store.updated != nil {
		t.Error("must not persist on invalid input")
	}
}

func TestWhitelistService_DeleteEntry(t *testing.T) {
	store := &fakeWhitelistStore{}
	svc := NewWhitelistService(store)

	if err := svc.DeleteEntry(context.Background(), 5, "agent-9"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.deletedID != 5 || store.deleteAgent != "agent-9" {
		t.Errorf("delete args = (%d, %q), want (5, agent-9)", store.deletedID, store.deleteAgent)
	}
}

func TestWhitelistService_GetEntries(t *testing.T) {
	store := &fakeWhitelistStore{listResult: []repository.WhitelistEntry{{ID: 1}, {ID: 2}}}
	svc := NewWhitelistService(store)

	got, err := svc.GetEntries(context.Background(), "a")
	if err != nil || len(got) != 2 {
		t.Fatalf("GetEntries = %v, %v", got, err)
	}
}
