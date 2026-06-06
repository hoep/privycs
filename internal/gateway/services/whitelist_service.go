package services

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/security"
)

// WhitelistStore is the subset of *repository.WhitelistRepository that
// WhitelistService needs (consumer-defined interface -> unit-testable with a fake).
type WhitelistStore interface {
	GetAllEntries(ctx context.Context, agentID string) ([]repository.WhitelistEntry, error)
	CreateEntry(ctx context.Context, entry *repository.WhitelistEntry) error
	UpdateEntry(ctx context.Context, entry *repository.WhitelistEntry) error
	DeleteEntryByID(ctx context.Context, id int64, agentID string) error
}

// WhitelistService orchestrates CrowdSec whitelist-entry operations: CIDR/IP
// validation, whitelist-type derivation and entry construction that previously
// lived inline in the HTTP handlers. The post-write side effects (frontend
// broadcast + agent sync command) stay in the handler -- they are coupled to the
// gateway's WebSocket hub.
type WhitelistService struct {
	store WhitelistStore
}

// NewWhitelistService constructs the service from a store
// (*repository.WhitelistRepository satisfies WhitelistStore).
func NewWhitelistService(store WhitelistStore) *WhitelistService {
	return &WhitelistService{store: store}
}

// GetEntries returns all whitelist entries for an agent.
func (s *WhitelistService) GetEntries(ctx context.Context, agentID string) ([]repository.WhitelistEntry, error) {
	return s.store.GetAllEntries(ctx, agentID)
}

// CreateEntry validates the IP/CIDR, derives the whitelist type, builds the
// entry (active, stamped, attributed to createdBy) and persists it. It returns
// the stored entry and whether the input was a CIDR range (vs a bare IP). A bad
// IP/CIDR yields a *ValidationError wrapping the parser error.
func (s *WhitelistService) CreateEntry(ctx context.Context, agentID, createdBy, cidr, reason string) (*repository.WhitelistEntry, bool, error) {
	isIP, isCIDR, err := security.ValidateIPOrCIDR(cidr)
	if err != nil {
		return nil, false, &ValidationError{Msg: "Invalid IP/CIDR", Err: err}
	}

	whitelistType := "cidr"
	if isIP {
		whitelistType = "ip"
	}

	entry := &repository.WhitelistEntry{
		AgentID:       agentID,
		IPAddress:     cidr,
		CIDRNotation:  cidr,
		WhitelistType: whitelistType,
		Reason:        &reason,
		CreatedBy:     &createdBy,
		CreatedAt:     time.Now(),
		IsActive:      true,
	}

	if err := s.store.CreateEntry(ctx, entry); err != nil {
		return nil, false, err
	}
	return entry, isCIDR, nil
}

// UpdateEntry validates the IP/CIDR, rebuilds the entry for the given id and
// persists it, returning the stored entry. A bad IP/CIDR yields a
// *ValidationError wrapping the parser error.
func (s *WhitelistService) UpdateEntry(ctx context.Context, entryID int64, agentID, cidr, reason string) (*repository.WhitelistEntry, error) {
	isIP, _, err := security.ValidateIPOrCIDR(cidr)
	if err != nil {
		return nil, &ValidationError{Msg: "Invalid IP/CIDR", Err: err}
	}

	whitelistType := "cidr"
	if isIP {
		whitelistType = "ip"
	}

	updatedAt := time.Now()
	entry := &repository.WhitelistEntry{
		ID:            entryID,
		AgentID:       agentID,
		IPAddress:     cidr,
		CIDRNotation:  cidr,
		WhitelistType: whitelistType,
		Reason:        &reason,
		UpdatedAt:     &updatedAt,
		IsActive:      true,
	}

	if err := s.store.UpdateEntry(ctx, entry); err != nil {
		return nil, err
	}
	return entry, nil
}

// DeleteEntry removes a whitelist entry by id for an agent.
func (s *WhitelistService) DeleteEntry(ctx context.Context, entryID int64, agentID string) error {
	return s.store.DeleteEntryByID(ctx, entryID, agentID)
}
