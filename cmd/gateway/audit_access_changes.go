package main

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/hoep/privycs/pkg/logger"
)

// recordAccessChange writes a configuration-change audit event for a change
// to who may reach what: access grants, user groups and their members, LDAP
// settings. These were not audited, so nothing recorded who granted or
// removed access, or when. A failure to record never fails the request (the
// change is already stored); it is logged.
func recordAccessChange(db *sql.DB, r *http.Request, action, resourceType, resourceID, resourceName string, after map[string]interface{}) {
	if db == nil {
		return
	}
	markAudited(r.Context())
	userID, username := auditActorFromRequest(r)
	event := NewAuditEvent(action, EventCategoryConfigChange, EventSeverityInfo, userID, username, true).
		WithUserContext(extractClientIP(r), r.UserAgent()).
		WithResource(resourceType, resourceID, resourceName).
		WithTag("access")
	if after != nil {
		event = event.WithStateAfter(redactAuditSecrets(after))
	}
	ctx, cancel := context.WithTimeout(context.Background(), configAuditTimeout)
	defer cancel()
	if err := NewAuditLogger(db).LogConfigurationChange(ctx, event); err != nil {
		logger.Error("audit: failed to record %s %s: %v", action, resourceID, err)
	}
}
