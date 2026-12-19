package main

import (
	"net/http"

	"github.com/google/uuid"
)

// uuidAttributionUserID returns the logged-in user's id for a created_by /
// updated_by / added_by column of type uuid, or nil.
//
// users.id is varchar and most ids are not UUIDs (for example "admin");
// writing such an id into a uuid column fails the whole insert. These
// columns carry no foreign key, so a missing attribution is the safe
// outcome, as it was before the auth middleware stored the user id at all.
func uuidAttributionUserID(r *http.Request) *string {
	id, ok := r.Context().Value(ctxKeyUserID).(string)
	if !ok || id == "" {
		return nil
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil
	}
	return &id
}
