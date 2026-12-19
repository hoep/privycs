package http

import (
	"context"
	"net/http"
)

type actorKey struct{}

// WithActor returns r carrying the authenticated user who makes the change.
// The gateway sets it from the session; handlers then record that user as
// updated_by instead of whatever the request body claims, so the audit trail
// names the person who was logged in.
func WithActor(r *http.Request, actor string) *http.Request {
	if actor == "" {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), actorKey{}, actor))
}

// actorOr returns the authenticated user from the request context, or
// fallback when none was set (direct use of the handlers, tests).
func actorOr(r *http.Request, fallback string) string {
	if actor, ok := r.Context().Value(actorKey{}).(string); ok && actor != "" {
		return actor
	}
	return fallback
}
