package main

import (
	"context"
	"testing"
)

// initiated_by_user_id has a foreign key to users.id: the e-mail must never
// be used, even when it is in the context.
func TestCommandInitiatorIDFromContext_UsesUserIDNotEmail(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxKeyUserEmail, "op@example.test")
	if got := commandInitiatorIDFromContext(ctx); got != "system" {
		t.Fatalf("without a user id the initiator must be system, got %q", got)
	}
	ctx = context.WithValue(ctx, ctxKeyUserID, "1f6e0da7-0000-4000-8000-000000000000")
	if got := commandInitiatorIDFromContext(ctx); got != "1f6e0da7-0000-4000-8000-000000000000" {
		t.Fatalf("initiator must be the users.id, got %q", got)
	}
}
