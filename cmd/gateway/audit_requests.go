package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gorilla/mux"

	"github.com/hoep/privycs/pkg/logger"
)

// Auditing of every change made by a signed-in user.
//
// Most handlers never wrote an audit record, so "who made this person an
// admin" or "who deleted this interface" could not be answered. auditChanges
// runs for every route and records each POST, PUT, PATCH and DELETE of a user
// whose handler did not write a more specific record itself.

// auditedRequest travels in the request context. The authentication, which
// runs further inside, stores the user; a handler that writes its own record
// marks the request as done.
type auditedRequest struct {
	claims *JWTClaims
	done   bool
}

type auditedRequestKey struct{}

func auditedRequestFrom(ctx context.Context) *auditedRequest {
	a, _ := ctx.Value(auditedRequestKey{}).(*auditedRequest)
	return a
}

// markAudited says that this request has its own audit record.
func markAudited(ctx context.Context) {
	if a := auditedRequestFrom(ctx); a != nil {
		a.done = true
	}
}

// auditBeforeTimeout bounds how long a change waits for the state it replaces.
const auditBeforeTimeout = 2 * time.Second

// auditSkipLast are last path segments of requests that change nothing, or
// only something about the caller's own sign-in, which auth_audit_log records.
var auditSkipLast = map[string]bool{
	"test": true, "preview": true, "validate": true, "lookup": true, "batch-lookup": true,
	"check": true, "check-update": true, "check-now": true, "health": true, "health-check": true,
	"select": true, "select-exit": true, "select-endpoint": true, "select-provider": true,
	"classify": true, "keypair": true, "generate-keypair": true, "generate-psk": true,
	"generate-password": true, "validate-password": true, "begin": true, "sync-status": true,
	"handshake": true, "login": true, "logout": true, "refresh": true, "change-password": true,
	"commands": true,
}

// auditSkipPrefix are the caller's own preferences and sign-in methods.
var auditSkipPrefix = []string{
	"/api/v1/user/settings", "/api/v1/user/avatar", "/api/v1/user/mfa/", "/api/v1/self/password",
	"/api/v1/user/notifications/email", "/api/v1/user/notifications/pushover",
	"/api/v1/user/notifications/telegram", "/api/v1/user/notifications/webhook",
}

// auditedRoute reports whether a request to this route is a change to record.
func auditedRoute(method, template string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return false
	}
	if auditSkipLast[template[strings.LastIndex(template, "/")+1:]] {
		return false
	}
	for _, prefix := range auditSkipPrefix {
		if strings.HasPrefix(template, prefix) {
			return false
		}
	}
	return true
}

var (
	// auditVerb matches a last segment that names what is done.
	auditVerb = regexp.MustCompile(`^(start|stop|restart|enable|disable|activate|deactivate|regenerate|generate|` +
		`sync|install|deploy|redeploy|download|reload|rename|revoke|rotate|restore|run|execute|rollback|` +
		`mount|unmount|retry|cancel|trigger|repair|import|copy|apply|backfill|aggregate|vacuum|autovacuum|` +
		`reindex|analyze|repack|disconnect|terminate|initiate|link|unlink|approve|reset|fix|bulk|multi|toggle|` +
		`change|remove|snapshot|delete|re|retention|detect|finish|create|migr\w+|setup|update|upgrade|cleanup)(-|$)`)
	// auditSingle are settings that exist once and are saved with POST.
	auditSingle = map[string]bool{
		"config": true, "settings": true, "configure": true, "log-config": true, "routing-policy": true,
		"database": true, "network": true, "system": true, "security": true, "image": true,
		"scheduled": true, "autosync": true, "mtu": true, "preshared-key": true, "tcp-tunnels": true,
	}
)

// auditActionName builds the event name from the route:
// DELETE /api/v1/vpn/interfaces/{protocol}/{id} -> vpn_interfaces_deleted,
// POST   /api/v1/interfaces/{id}/restart        -> interfaces_restart.
func auditActionName(method, template string) string {
	var words []string
	for _, segment := range strings.Split(template, "/") {
		switch {
		case segment == "", segment == "api", segment == "v1", segment == "admin", strings.HasPrefix(segment, "{"):
		default:
			words = append(words, segment)
		}
	}
	if len(words) == 0 {
		return "changed"
	}
	last := words[len(words)-1]
	name := strings.ReplaceAll(strings.Join(words, "_"), "-", "_")
	switch {
	case method == http.MethodDelete:
		name += "_deleted"
	case method == http.MethodPost && auditVerb.MatchString(last):
	case method == http.MethodPost && !auditSingle[last]:
		name += "_created"
	default:
		name += "_updated"
	}
	return auditText(name, 100)
}

// auditText cuts a text to the size of its column.
func auditText(s string, limit int) string {
	if r := []rune(s); len(r) > limit {
		return string(r[:limit])
	}
	return s
}

// auditChanges records the changes of signed-in users. It must be the last
// middleware, so that a request refused before it is not recorded as a change.
func (g *Gateway) auditChanges(router http.Handler) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			template := ""
			if route := mux.CurrentRoute(r); route != nil {
				template, _ = route.GetPathTemplate()
			}
			if !auditedRoute(r.Method, template) {
				next.ServeHTTP(w, r)
				return
			}
			audited := &auditedRequest{}
			r = r.WithContext(context.WithValue(r.Context(), auditedRequestKey{}, audited))
			requested := readAuditBody(r)
			before := auditStateBefore(router, r, template)

			rec := &auditResponse{siteAuditWriter: siteAuditWriter{ResponseWriter: w}}
			next.ServeHTTP(rec, r)
			if audited.claims == nil || audited.done {
				return
			}
			g.recordRequestChange(r.WithContext(withAuthenticatedUser(r.Context(), audited.claims)),
				auditActionName(r.Method, template), before, requested, rec)
		})
	}
}

// auditResponse also keeps the start of a successful answer: older handlers
// report a failure with status 200 and "success": false.
type auditResponse struct {
	siteAuditWriter
	head bytes.Buffer
}

func (w *auditResponse) Write(b []byte) (int, error) {
	if room := siteAuditErrorLimit - w.head.Len(); room >= len(b) {
		w.head.Write(b)
	} else {
		w.head.Write(b[:room])
	}
	return w.siteAuditWriter.Write(b)
}

// Flush keeps answers working that are streamed line by line.
func (w *auditResponse) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

var auditReportsFailure = regexp.MustCompile(`"success"\s*:\s*false`)

// outcome returns the status and, for a failure, its reason.
func (w *auditResponse) outcome() (status int, ok bool, reason string) {
	status = w.status
	if status == 0 {
		status = http.StatusOK
	}
	if status >= http.StatusBadRequest || auditReportsFailure.Match(w.head.Bytes()) {
		return status, false, siteAuditErrorText(status, w.head.Bytes())
	}
	return status, true, ""
}

// auditStateBefore reads the entry a request changes or deletes, through the
// read route of the same address and with the rights of the caller. It never
// stops the change: without an answer in time the state stays unknown.
func auditStateBefore(router http.Handler, r *http.Request, template string) map[string]interface{} {
	if router == nil || r.Method == http.MethodPost || !strings.HasSuffix(template, "}") {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), auditedRequestKey{}, (*auditedRequest)(nil)), auditBeforeTimeout)
	defer cancel()
	get := httptest.NewRequest(http.MethodGet, r.URL.Path, nil).WithContext(ctx)
	get.Header = r.Header.Clone()
	get.Header.Del("Content-Length")
	get.RemoteAddr = r.RemoteAddr
	get.Host = r.Host

	answer := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				logger.Error("audit: reading %s before a change: %v", r.URL.Path, p)
				answer <- nil
			}
		}()
		out := httptest.NewRecorder()
		router.ServeHTTP(out, get)
		answer <- out
	}()
	select {
	case out := <-answer:
		if out == nil || out.Code != http.StatusOK {
			return nil
		}
		return auditEntity(out.Body.Bytes())
	case <-ctx.Done():
		return nil
	}
}

// auditEntity takes the entry out of an answer like {"success":true,"peer":{...}}.
func auditEntity(body []byte) map[string]interface{} {
	var state map[string]interface{}
	if json.Unmarshal(body, &state) != nil {
		return nil
	}
	delete(state, "success")
	if len(state) == 1 {
		for _, inner := range state {
			if entry, ok := inner.(map[string]interface{}); ok {
				state = entry
			}
		}
	}
	return redactAuditRequest(state)
}

// auditStateLimit bounds a stored state; of a larger one only plain values stay.
const auditStateLimit = 32 << 10

// auditTextLimit bounds one stored text, such as an imported configuration.
const auditTextLimit = 500

// redactAuditRequest prepares a state of any route for the audit record. Unlike
// a settings section its fields are not known, so every text field named like a
// key or an account is hidden, and so is every text that contains a key.
func redactAuditRequest(state map[string]interface{}) map[string]interface{} {
	if state == nil {
		return nil
	}
	out, _ := shortenAuditValue("", redactAuditSecrets(state)).(map[string]interface{})
	if raw, err := json.Marshal(out); err == nil && len(raw) <= auditStateLimit {
		return out
	}
	for name, value := range out {
		switch value.(type) {
		case map[string]interface{}, []interface{}:
			delete(out, name)
		}
	}
	return out
}

func shortenAuditValue(name string, value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(v))
		for key, item := range v {
			out[key] = shortenAuditValue(key, item)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(v))
		for i, item := range v {
			out[i] = shortenAuditValue(name, item)
		}
		return out
	case string:
		lower, content := strings.ToLower(name), strings.ToLower(v)
		private := strings.HasSuffix(lower, "key") || strings.HasSuffix(lower, "keys") ||
			strings.Contains(lower, "account") || strings.Contains(lower, "passphrase") || strings.Contains(lower, "preshared")
		if v != "" && private && !strings.Contains(lower, "public") ||
			strings.Contains(content, "private key") || strings.Contains(content, "privatekey") || strings.Contains(content, "presharedkey") {
			return auditRedactedValue
		}
		if len(v) > auditTextLimit {
			return auditText(v, auditTextLimit) + " ..."
		}
	}
	return value
}

// auditNameFields hold the name of an entry, in the order they are tried.
var auditNameFields = []string{
	"name", "interface_name", "peer_name", "client_name", "connection_name", "link_name", "group_name",
	"template_name", "display_name", "username", "email", "hostname", "domain", "domain_name",
	"cidr_notation", "network", "ip_address",
}

func auditResourceName(states ...map[string]interface{}) string {
	for _, state := range states {
		for _, field := range auditNameFields {
			if name, ok := state[field].(string); ok && name != "" {
				return name
			}
		}
	}
	return ""
}

// auditTarget returns the site and the entry a request is about. The last
// part of the address is the entry; the site may also be in the states.
func auditTarget(r *http.Request, states ...map[string]interface{}) (agentID, resourceID string) {
	vars := mux.Vars(r)
	names := make([]string, 0, len(vars))
	for name := range vars {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		switch name {
		case "agent_id", "agentId", "agent-id":
			agentID = vars[name]
		default:
			if resourceID == "" || strings.HasSuffix(r.URL.Path, "/"+vars[name]) {
				resourceID = vars[name]
			}
		}
	}
	for _, state := range states {
		if id, ok := state["agent_id"].(string); ok && agentID == "" {
			agentID = id
		}
	}
	return agentID, resourceID
}

// recordRequestChange writes the record. A failed write is only logged: the
// change itself has already happened or failed.
func (g *Gateway) recordRequestChange(r *http.Request, action string, before, requested map[string]interface{}, rec *auditResponse) {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return
	}
	status, ok, reason := rec.outcome()
	severity := EventSeverityInfo
	if !ok {
		severity = EventSeverityWarning
	}
	agentID, resourceID := auditTarget(r, requested, before)
	resource := action
	for _, suffix := range []string{"_created", "_updated", "_deleted"} {
		resource = strings.TrimSuffix(resource, suffix)
	}

	userID, username := auditActorFromRequest(r)
	event := NewAuditEvent(action, EventCategoryConfigChange, severity, userID, username, ok).
		WithUserContext(auditText(extractClientIP(r), 45), r.UserAgent()).
		WithAgent(auditText(agentID, 100)).
		WithResource(auditText(resource, 50), auditText(resourceID, 255), auditText(auditResourceName(before, requested), 255)).
		WithStateBefore(before).
		WithStateAfter(redactAuditRequest(requested)).
		WithMetadata("http_status", status).
		WithMetadata("request", r.Method+" "+r.URL.Path)
	event.ErrorMessage = reason

	ctx, cancel := context.WithTimeout(context.Background(), configAuditTimeout)
	defer cancel()
	if err := NewAuditLogger(g.dbManager.GetDB()).LogConfigurationChange(ctx, event); err != nil {
		logger.Error("audit: failed to record %s: %v", action, err)
	}
}
