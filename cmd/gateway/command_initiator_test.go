package main

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestCommandInitiatorID_UsesUserIDNotEmail(t *testing.T) {
	r := httptest.NewRequest("DELETE", "/api/v1/peers/1", nil)
	ctx := context.WithValue(r.Context(), ctxKeyUserID, "user-123")
	ctx = context.WithValue(ctx, ctxKeyUserEmail, "anna@example.com")
	if got := commandInitiatorID(r.WithContext(ctx)); got != "user-123" {
		t.Fatalf("commandInitiatorID = %q, want the user id %q (initiated_by_user_id references users.id)", got, "user-123")
	}
}

func TestCommandInitiatorID_FallsBackToSystemUser(t *testing.T) {
	r := httptest.NewRequest("DELETE", "/api/v1/peers/1", nil)
	if got := commandInitiatorID(r); got != "system" {
		t.Fatalf("commandInitiatorID without user = %q, want %q", got, "system")
	}
	ctx := context.WithValue(r.Context(), ctxKeyUserID, "")
	if got := commandInitiatorID(r.WithContext(ctx)); got != "system" {
		t.Fatalf("commandInitiatorID with empty id = %q, want %q", got, "system")
	}
}
