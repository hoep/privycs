package main

import (
	"context"
	"net/http"
)

// commandInitiatorID returns the user id to record as initiated_by_user_id of a
// tracked command. That column is NOT NULL with a foreign key to users.id, so it
// must be a real user id -- never the e-mail address. Requests without an
// authenticated user fall back to the built-in "system" user, as the interface
// control handlers do.
func commandInitiatorID(r *http.Request) string {
	return commandInitiatorIDFromContext(r.Context())
}

// commandInitiatorIDFromContext is commandInitiatorID for code that only has
// the request context.
func commandInitiatorIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(ctxKeyUserID).(string); ok && id != "" {
		return id
	}
	return "system"
}
