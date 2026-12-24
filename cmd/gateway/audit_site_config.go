package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// Auditing for the per-site configuration endpoints.
//
// The site pages change a site's firewall, sysctl, intervals, DNS enforcement,
// overlay settings and public endpoints, and they decommission or delete
// sites. None of these wrote an audit record: the module tables keep the last
// editor's address, but not who changed what before, nor any failed attempt.
// auditSiteChange wraps such a handler and records one configuration-change
// event per request: who, from where, which site, the state before (when the
// route has a reader for it), the requested change, and whether it succeeded.

// siteAuditBodyLimit bounds how much of a request body is copied into the
// audit record. A larger body is still passed on to the handler unchanged.
const siteAuditBodyLimit = 64 << 10

// siteAuditErrorLimit bounds how much of an error response is kept.
const siteAuditErrorLimit = 1024

// siteAuditWriter records the status code and the start of an error body.
type siteAuditWriter struct {
	http.ResponseWriter
	status  int
	errBody bytes.Buffer
}

// Unwrap lets http.ResponseController reach the connection.
func (w *siteAuditWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *siteAuditWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *siteAuditWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if w.status >= http.StatusBadRequest && w.errBody.Len() < siteAuditErrorLimit {
		n := siteAuditErrorLimit - w.errBody.Len()
		if n > len(b) {
			n = len(b)
		}
		w.errBody.Write(b[:n])
	}
	return w.ResponseWriter.Write(b)
}

// siteAuditOptions describe one audited route.
type siteAuditOptions struct {
	// action becomes the audit event_type, e.g. "site_intervals_updated".
	action string
	// before, when set, is a read handler for the same site whose JSON
	// answer is stored as the state before the change.
	before http.HandlerFunc
}

// auditSiteChange wraps a per-site mutation handler with an audit record.
func (g *Gateway) auditSiteChange(opts siteAuditOptions, next http.HandlerFunc) http.HandlerFunc {
	if g == nil {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next(w, r)
			return
		}
		vars := mux.Vars(r)
		agentID, module := vars["agent_id"], vars["module"]
		requested := readAuditBody(r)
		before := g.siteStateBefore(r, opts.before, agentID, module)

		rec := &siteAuditWriter{ResponseWriter: w}
		next(rec, r)

		g.recordSiteChange(r, opts.action, agentID, module, before, requested, rec)
	}
}

// readAuditBody copies up to siteAuditBodyLimit bytes of the request body for
// the audit record and puts the full body back for the handler.
func readAuditBody(r *http.Request) map[string]interface{} {
	if r.Body == nil {
		return nil
	}
	head, err := io.ReadAll(io.LimitReader(r.Body, siteAuditBodyLimit))
	r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(head), r.Body))
	if err != nil || len(head) == 0 {
		return nil
	}
	var body map[string]interface{}
	if json.Unmarshal(head, &body) != nil {
		return map[string]interface{}{"body_bytes": len(head)}
	}
	return redactAuditSecrets(body)
}

// siteStateBefore reads what the change is about to replace. A config module
// is read from agent_config_modules; another route uses its read handler.
// Nothing that fails here stops the change: the state is then left empty.
func (g *Gateway) siteStateBefore(r *http.Request, reader http.HandlerFunc, agentID, module string) map[string]interface{} {
	if module != "" {
		return g.siteModuleStateForAudit(r.Context(), agentID, module)
	}
	if reader == nil {
		return nil
	}
	get := httptest.NewRequest(http.MethodGet, r.URL.Path, nil).WithContext(r.Context())
	get = mux.SetURLVars(get, mux.Vars(r))
	out := httptest.NewRecorder()
	reader(out, get)
	if out.Code != http.StatusOK {
		return nil
	}
	var state map[string]interface{}
	if json.Unmarshal(out.Body.Bytes(), &state) != nil {
		return nil
	}
	return redactAuditSecrets(state)
}

// siteModuleStateForAudit returns the stored desired state and version of one
// config module, or nil when the module has none yet.
func (g *Gateway) siteModuleStateForAudit(ctx context.Context, agentID, module string) map[string]interface{} {
	if g.dbManager == nil {
		return nil
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return nil
	}
	var raw []byte
	var version int
	if err := db.QueryRowContext(ctx,
		`SELECT desired_state, module_version FROM agent_config_modules WHERE agent_id = $1 AND module_name = $2`,
		agentID, module).Scan(&raw, &version); err != nil {
		return nil
	}
	var state map[string]interface{}
	if json.Unmarshal(raw, &state) != nil {
		return nil
	}
	return map[string]interface{}{"module_version": version, "desired_state": redactAuditSecrets(state)}
}

// recordSiteChange writes the audit event. A failed write is logged; the
// change itself has already happened or failed and is not affected.
func (g *Gateway) recordSiteChange(r *http.Request, action, agentID, module string,
	before, requested map[string]interface{}, rec *siteAuditWriter) {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return
	}
	markAudited(r.Context())
	status := rec.status
	if status == 0 {
		status = http.StatusOK
	}
	success := status < http.StatusBadRequest
	severity := EventSeverityInfo
	if !success {
		severity = EventSeverityWarning
	}
	userID, username := auditActorFromRequest(r)
	event := NewAuditEvent(action, EventCategoryConfigChange, severity, userID, username, success).
		WithUserContext(extractClientIP(r), r.UserAgent()).
		WithAgent(agentID).
		WithResource("agent", agentID, module).
		WithStateBefore(before).
		WithStateAfter(requested).
		WithMetadata("http_status", status).
		WithTag("site_configuration")
	if !success {
		event.ErrorMessage = siteAuditErrorText(status, rec.errBody.Bytes())
	}
	ctx, cancel := context.WithTimeout(context.Background(), configAuditTimeout)
	defer cancel()
	if err := NewAuditLogger(g.dbManager.GetDB()).LogConfigurationChange(ctx, event); err != nil {
		logger.Error("audit: failed to record %s for site %s: %v", action, agentID, err)
	}
}

// siteAuditErrorText turns an error response into the audit error message:
// the "message" and "error" fields of a JSON body, else the body text.
func siteAuditErrorText(status int, body []byte) string {
	var parsed map[string]interface{}
	if json.Unmarshal(body, &parsed) == nil {
		msg, _ := parsed["message"].(string)
		detail, _ := parsed["error"].(string)
		switch {
		case msg != "" && detail != "" && detail != msg:
			return msg + ": " + detail
		case msg != "":
			return msg
		case detail != "":
			return detail
		}
	}
	if text := strings.TrimSpace(string(body)); text != "" {
		return text
	}
	return "HTTP " + strconv.Itoa(status)
}
