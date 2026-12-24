package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/lib/pq"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IPSec Connection Template Types
// ============================================================================

// IPSecConnectionTemplate represents a reusable IPSec connection configuration
type IPSecConnectionTemplate struct {
	ID            int    `json:"id"`
	TemplateName  string `json:"template_name"`
	InterfaceID   *int   `json:"interface_id,omitempty"`
	InterfaceName string `json:"interface_name,omitempty"`
	Description   string `json:"description,omitempty"`
	TemplateType  string `json:"template_type"`

	// Traffic Selectors
	LocalTS  []string `json:"local_ts"`
	RemoteTS []string `json:"remote_ts"`

	// Authentication
	AuthMethod string `json:"auth_method"`

	// IKE Phase 1
	IKEVersion   int      `json:"ike_version"`
	IKEProposals []string `json:"ike_proposals"`
	IKELifetime  string   `json:"ike_lifetime"`

	// ESP/Child SA
	ESPProposals  []string `json:"esp_proposals"`
	ChildLifetime string   `json:"child_lifetime"`

	// DPD Settings
	DPDDelay   string `json:"dpd_delay"`
	DPDTimeout string `json:"dpd_timeout"`
	DPDAction  string `json:"dpd_action"`

	// Connection Behavior
	StartAction string `json:"start_action"`
	CloseAction string `json:"close_action"`
	Mode        string `json:"mode"`

	// Key Exchange
	RekeyTime  string `json:"rekey_time"`
	ReauthTime string `json:"reauth_time"`

	// Fragmentation
	Fragmentation string `json:"fragmentation"`

	// Bypass Networks (for overlay_clients interfaces)
	BypassNetworks []string `json:"bypass_networks"`

	// Server Networks (push_routes from interface-level) and Peer Networks
	PushRoutes   []string `json:"push_routes"`
	PeerNetworks []string `json:"peer_networks"`

	// Audit
	CreatedBy string     `json:"created_by,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// CreateIPSecTemplateRequest is the API request for creating a template
type CreateIPSecTemplateRequest struct {
	TemplateName   string   `json:"template_name" validate:"required,min=1,max=100"`
	InterfaceID    *int     `json:"interface_id,omitempty"`
	Description    string   `json:"description,omitempty"`
	TemplateType   string   `json:"template_type,omitempty"`
	LocalTS        []string `json:"local_ts,omitempty"`
	RemoteTS       []string `json:"remote_ts,omitempty"`
	AuthMethod     string   `json:"auth_method,omitempty"`
	IKEVersion     int      `json:"ike_version,omitempty"`
	IKEProposals   []string `json:"ike_proposals,omitempty"`
	IKELifetime    string   `json:"ike_lifetime,omitempty"`
	ESPProposals   []string `json:"esp_proposals,omitempty"`
	ChildLifetime  string   `json:"child_lifetime,omitempty"`
	DPDDelay       string   `json:"dpd_delay,omitempty"`
	DPDTimeout     string   `json:"dpd_timeout,omitempty"`
	DPDAction      string   `json:"dpd_action,omitempty"`
	StartAction    string   `json:"start_action,omitempty"`
	CloseAction    string   `json:"close_action,omitempty"`
	Mode           string   `json:"mode,omitempty"`
	RekeyTime      string   `json:"rekey_time,omitempty"`
	ReauthTime     string   `json:"reauth_time,omitempty"`
	Fragmentation  string   `json:"fragmentation,omitempty"`
	BypassNetworks []string `json:"bypass_networks,omitempty"`
	PushRoutes     []string `json:"push_routes,omitempty"`
	PeerNetworks   []string `json:"peer_networks,omitempty"`
}

// UpdateIPSecTemplateRequest is the API request for updating a template
type UpdateIPSecTemplateRequest struct {
	TemplateName   *string  `json:"template_name,omitempty"`
	InterfaceID    *int     `json:"interface_id,omitempty"`
	Description    *string  `json:"description,omitempty"`
	TemplateType   *string  `json:"template_type,omitempty"`
	LocalTS        []string `json:"local_ts,omitempty"`
	RemoteTS       []string `json:"remote_ts,omitempty"`
	AuthMethod     *string  `json:"auth_method,omitempty"`
	IKEVersion     *int     `json:"ike_version,omitempty"`
	IKEProposals   []string `json:"ike_proposals,omitempty"`
	IKELifetime    *string  `json:"ike_lifetime,omitempty"`
	ESPProposals   []string `json:"esp_proposals,omitempty"`
	ChildLifetime  *string  `json:"child_lifetime,omitempty"`
	DPDDelay       *string  `json:"dpd_delay,omitempty"`
	DPDTimeout     *string  `json:"dpd_timeout,omitempty"`
	DPDAction      *string  `json:"dpd_action,omitempty"`
	StartAction    *string  `json:"start_action,omitempty"`
	CloseAction    *string  `json:"close_action,omitempty"`
	Mode           *string  `json:"mode,omitempty"`
	RekeyTime      *string  `json:"rekey_time,omitempty"`
	ReauthTime     *string  `json:"reauth_time,omitempty"`
	Fragmentation  *string  `json:"fragmentation,omitempty"`
	BypassNetworks []string `json:"bypass_networks,omitempty"`
	PushRoutes     []string `json:"push_routes,omitempty"`
	PeerNetworks   []string `json:"peer_networks,omitempty"`
}

// ============================================================================
// API Handlers
// ============================================================================

// HandleListIPSecTemplates returns all IPSec connection templates
// GET /api/v1/ipsec/templates
func (g *Gateway) HandleListIPSecTemplates(w http.ResponseWriter, r *http.Request) {
	db := g.dbManager.GetDB()

	query := `
		SELECT
			t.id, t.template_name, t.interface_id, t.description, t.template_type,
			t.local_ts, t.remote_ts,
			t.auth_method, t.ike_version, t.ike_proposals, t.ike_lifetime,
			t.esp_proposals, t.child_lifetime,
			t.dpd_delay, t.dpd_timeout, t.dpd_action,
			t.start_action, t.close_action, t.mode,
			t.rekey_time, t.reauth_time, t.fragmentation,
			t.bypass_networks, t.push_routes, t.peer_networks,
			t.created_by, t.created_at, t.updated_at,
			COALESCE(i.interface_name, '') as interface_name
		FROM ipsec_connection_templates t
		LEFT JOIN ipsec_interfaces i ON t.interface_id = i.id
		ORDER BY t.created_at DESC
	`

	rows, err := db.QueryContext(r.Context(), query)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch templates", nil)
		return
	}
	defer rows.Close()

	templates := []IPSecConnectionTemplate{}
	for rows.Next() {
		var t IPSecConnectionTemplate
		var interfaceID sql.NullInt64
		var description, createdBy sql.NullString
		var createdAt, updatedAt sql.NullTime

		err := rows.Scan(
			&t.ID, &t.TemplateName, &interfaceID, &description, &t.TemplateType,
			pq.Array(&t.LocalTS), pq.Array(&t.RemoteTS),
			&t.AuthMethod, &t.IKEVersion, pq.Array(&t.IKEProposals), &t.IKELifetime,
			pq.Array(&t.ESPProposals), &t.ChildLifetime,
			&t.DPDDelay, &t.DPDTimeout, &t.DPDAction,
			&t.StartAction, &t.CloseAction, &t.Mode,
			&t.RekeyTime, &t.ReauthTime, &t.Fragmentation,
			pq.Array(&t.BypassNetworks), pq.Array(&t.PushRoutes), pq.Array(&t.PeerNetworks),
			&createdBy, &createdAt, &updatedAt,
			&t.InterfaceName,
		)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to scan template", nil)
			return
		}

		if interfaceID.Valid {
			id := int(interfaceID.Int64)
			t.InterfaceID = &id
		}
		if description.Valid {
			t.Description = description.String
		}
		if createdBy.Valid {
			t.CreatedBy = createdBy.String
		}
		if createdAt.Valid {
			t.CreatedAt = &createdAt.Time
		}
		if updatedAt.Valid {
			t.UpdatedAt = &updatedAt.Time
		}

		// Ensure arrays are not nil
		if t.LocalTS == nil {
			t.LocalTS = []string{}
		}
		if t.RemoteTS == nil {
			t.RemoteTS = []string{}
		}
		if t.IKEProposals == nil {
			t.IKEProposals = []string{}
		}
		if t.ESPProposals == nil {
			t.ESPProposals = []string{}
		}
		if t.BypassNetworks == nil {
			t.BypassNetworks = []string{}
		}
		if t.PushRoutes == nil {
			t.PushRoutes = []string{}
		}
		if t.PeerNetworks == nil {
			t.PeerNetworks = []string{}
		}

		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch templates", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"templates": templates,
		"count":     len(templates),
	})
}

// HandleGetIPSecTemplate returns a single template by ID
// GET /api/v1/ipsec/templates/{id}
func (g *Gateway) HandleGetIPSecTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	db := g.dbManager.GetDB()

	query := `
		SELECT
			t.id, t.template_name, t.interface_id, t.description, t.template_type,
			t.local_ts, t.remote_ts,
			t.auth_method, t.ike_version, t.ike_proposals, t.ike_lifetime,
			t.esp_proposals, t.child_lifetime,
			t.dpd_delay, t.dpd_timeout, t.dpd_action,
			t.start_action, t.close_action, t.mode,
			t.rekey_time, t.reauth_time, t.fragmentation,
			t.bypass_networks, t.push_routes, t.peer_networks,
			t.created_by, t.created_at, t.updated_at,
			COALESCE(i.interface_name, '') as interface_name
		FROM ipsec_connection_templates t
		LEFT JOIN ipsec_interfaces i ON t.interface_id = i.id
		WHERE t.id = $1
	`

	var t IPSecConnectionTemplate
	var interfaceID sql.NullInt64
	var description, createdBy sql.NullString
	var createdAt, updatedAt sql.NullTime

	err = db.QueryRowContext(r.Context(), query, id).Scan(
		&t.ID, &t.TemplateName, &interfaceID, &description, &t.TemplateType,
		pq.Array(&t.LocalTS), pq.Array(&t.RemoteTS),
		&t.AuthMethod, &t.IKEVersion, pq.Array(&t.IKEProposals), &t.IKELifetime,
		pq.Array(&t.ESPProposals), &t.ChildLifetime,
		&t.DPDDelay, &t.DPDTimeout, &t.DPDAction,
		&t.StartAction, &t.CloseAction, &t.Mode,
		&t.RekeyTime, &t.ReauthTime, &t.Fragmentation,
		pq.Array(&t.BypassNetworks), pq.Array(&t.PushRoutes), pq.Array(&t.PeerNetworks),
		&createdBy, &createdAt, &updatedAt,
		&t.InterfaceName,
	)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Template not found", nil)
		return
	}
	if err != nil {
		logger.Error("IPSec template %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch template", nil)
		return
	}

	if interfaceID.Valid {
		id := int(interfaceID.Int64)
		t.InterfaceID = &id
	}
	if description.Valid {
		t.Description = description.String
	}
	if createdBy.Valid {
		t.CreatedBy = createdBy.String
	}
	if createdAt.Valid {
		t.CreatedAt = &createdAt.Time
	}
	if updatedAt.Valid {
		t.UpdatedAt = &updatedAt.Time
	}

	// Ensure arrays are not nil
	if t.LocalTS == nil {
		t.LocalTS = []string{}
	}
	if t.RemoteTS == nil {
		t.RemoteTS = []string{}
	}
	if t.IKEProposals == nil {
		t.IKEProposals = []string{}
	}
	if t.ESPProposals == nil {
		t.ESPProposals = []string{}
	}
	if t.BypassNetworks == nil {
		t.BypassNetworks = []string{}
	}
	if t.PushRoutes == nil {
		t.PushRoutes = []string{}
	}
	if t.PeerNetworks == nil {
		t.PeerNetworks = []string{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(t)
}

// HandleCreateIPSecTemplate creates a new IPSec connection template
// POST /api/v1/ipsec/templates
func (g *Gateway) HandleCreateIPSecTemplate(w http.ResponseWriter, r *http.Request) {
	var req CreateIPSecTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate required fields
	if ve := services.ValidateIPSecTemplateCreate(req.TemplateName); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	// Set defaults (canonical IPSec template policy values live in services).
	defaults := services.ApplyIPSecTemplateDefaults(services.IPSecTemplateFields{
		TemplateType:   req.TemplateType,
		AuthMethod:     req.AuthMethod,
		IKEVersion:     req.IKEVersion,
		IKEProposals:   req.IKEProposals,
		IKELifetime:    req.IKELifetime,
		ESPProposals:   req.ESPProposals,
		ChildLifetime:  req.ChildLifetime,
		DPDDelay:       req.DPDDelay,
		DPDTimeout:     req.DPDTimeout,
		DPDAction:      req.DPDAction,
		StartAction:    req.StartAction,
		CloseAction:    req.CloseAction,
		Mode:           req.Mode,
		RekeyTime:      req.RekeyTime,
		ReauthTime:     req.ReauthTime,
		Fragmentation:  req.Fragmentation,
		LocalTS:        req.LocalTS,
		RemoteTS:       req.RemoteTS,
		BypassNetworks: req.BypassNetworks,
	})
	req.TemplateType = defaults.TemplateType
	req.AuthMethod = defaults.AuthMethod
	req.IKEVersion = defaults.IKEVersion
	req.IKEProposals = defaults.IKEProposals
	req.IKELifetime = defaults.IKELifetime
	req.ESPProposals = defaults.ESPProposals
	req.ChildLifetime = defaults.ChildLifetime
	req.DPDDelay = defaults.DPDDelay
	req.DPDTimeout = defaults.DPDTimeout
	req.DPDAction = defaults.DPDAction
	req.StartAction = defaults.StartAction
	req.CloseAction = defaults.CloseAction
	req.Mode = defaults.Mode
	req.RekeyTime = defaults.RekeyTime
	req.ReauthTime = defaults.ReauthTime
	req.Fragmentation = defaults.Fragmentation
	req.LocalTS = defaults.LocalTS
	req.RemoteTS = defaults.RemoteTS
	req.BypassNetworks = defaults.BypassNetworks

	// Get user from context
	createdBy := "user"
	if userID := r.Context().Value(ctxKeyUserID); userID != nil {
		createdBy = userID.(string)
	}

	db := g.dbManager.GetDB()

	query := `
		INSERT INTO ipsec_connection_templates (
			template_name, interface_id, description, template_type,
			local_ts, remote_ts,
			auth_method, ike_version, ike_proposals, ike_lifetime,
			esp_proposals, child_lifetime,
			dpd_delay, dpd_timeout, dpd_action,
			start_action, close_action, mode,
			rekey_time, reauth_time, fragmentation,
			bypass_networks, push_routes, peer_networks,
			created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25)
		RETURNING id, created_at, updated_at
	`

	var id int
	var createdAt, updatedAt time.Time
	err := db.QueryRowContext(r.Context(), query,
		strings.TrimSpace(req.TemplateName),
		req.InterfaceID,
		req.Description,
		req.TemplateType,
		pq.Array(req.LocalTS),
		pq.Array(req.RemoteTS),
		req.AuthMethod,
		req.IKEVersion,
		pq.Array(req.IKEProposals),
		req.IKELifetime,
		pq.Array(req.ESPProposals),
		req.ChildLifetime,
		req.DPDDelay,
		req.DPDTimeout,
		req.DPDAction,
		req.StartAction,
		req.CloseAction,
		req.Mode,
		req.RekeyTime,
		req.ReauthTime,
		req.Fragmentation,
		pq.Array(req.BypassNetworks),
		pq.Array(req.PushRoutes),
		pq.Array(req.PeerNetworks),
		createdBy,
	).Scan(&id, &createdAt, &updatedAt)

	if err != nil {
		if strings.Contains(err.Error(), "unique_ipsec_template_name") ||
			strings.Contains(err.Error(), "unique_ipsec_template_per_interface") {
			respondWithError(w, http.StatusConflict, "Template name already exists", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to create template", err)
		return
	}

	// Build response
	template := IPSecConnectionTemplate{
		ID:             id,
		TemplateName:   strings.TrimSpace(req.TemplateName),
		InterfaceID:    req.InterfaceID,
		Description:    req.Description,
		TemplateType:   req.TemplateType,
		LocalTS:        req.LocalTS,
		RemoteTS:       req.RemoteTS,
		AuthMethod:     req.AuthMethod,
		IKEVersion:     req.IKEVersion,
		IKEProposals:   req.IKEProposals,
		IKELifetime:    req.IKELifetime,
		ESPProposals:   req.ESPProposals,
		ChildLifetime:  req.ChildLifetime,
		DPDDelay:       req.DPDDelay,
		DPDTimeout:     req.DPDTimeout,
		DPDAction:      req.DPDAction,
		StartAction:    req.StartAction,
		CloseAction:    req.CloseAction,
		Mode:           req.Mode,
		RekeyTime:      req.RekeyTime,
		ReauthTime:     req.ReauthTime,
		Fragmentation:  req.Fragmentation,
		BypassNetworks: req.BypassNetworks,
		PushRoutes:     req.PushRoutes,
		PeerNetworks:   req.PeerNetworks,
		CreatedBy:      createdBy,
		CreatedAt:      &createdAt,
		UpdatedAt:      &updatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"message":  "Template created successfully",
		"template": template,
	})
}

// HandleUpdateIPSecTemplate updates an existing template
// PUT /api/v1/ipsec/templates/{id}
func (g *Gateway) HandleUpdateIPSecTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	var req UpdateIPSecTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Check if template exists and is not a system template
	var createdBy sql.NullString
	err = db.QueryRowContext(r.Context(), "SELECT created_by FROM ipsec_connection_templates WHERE id = $1", id).Scan(&createdBy)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Template not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch template", nil)
		return
	}

	// Prevent modification of system templates
	if createdBy.Valid && createdBy.String == "system" {
		respondWithError(w, http.StatusForbidden, "Cannot modify system templates", nil)
		return
	}

	// Build dynamic update query
	setClauses := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.TemplateName != nil {
		setClauses = append(setClauses, "template_name = $"+strconv.Itoa(argIndex))
		args = append(args, strings.TrimSpace(*req.TemplateName))
		argIndex++
	}
	if req.InterfaceID != nil {
		setClauses = append(setClauses, "interface_id = $"+strconv.Itoa(argIndex))
		args = append(args, *req.InterfaceID)
		argIndex++
	}
	if req.Description != nil {
		setClauses = append(setClauses, "description = $"+strconv.Itoa(argIndex))
		args = append(args, *req.Description)
		argIndex++
	}
	if req.TemplateType != nil {
		setClauses = append(setClauses, "template_type = $"+strconv.Itoa(argIndex))
		args = append(args, *req.TemplateType)
		argIndex++
	}
	if req.LocalTS != nil {
		setClauses = append(setClauses, "local_ts = $"+strconv.Itoa(argIndex))
		args = append(args, pq.Array(req.LocalTS))
		argIndex++
	}
	if req.RemoteTS != nil {
		setClauses = append(setClauses, "remote_ts = $"+strconv.Itoa(argIndex))
		args = append(args, pq.Array(req.RemoteTS))
		argIndex++
	}
	if req.AuthMethod != nil {
		setClauses = append(setClauses, "auth_method = $"+strconv.Itoa(argIndex))
		args = append(args, *req.AuthMethod)
		argIndex++
	}
	if req.IKEVersion != nil {
		setClauses = append(setClauses, "ike_version = $"+strconv.Itoa(argIndex))
		args = append(args, *req.IKEVersion)
		argIndex++
	}
	if req.IKEProposals != nil {
		setClauses = append(setClauses, "ike_proposals = $"+strconv.Itoa(argIndex))
		args = append(args, pq.Array(req.IKEProposals))
		argIndex++
	}
	if req.IKELifetime != nil {
		setClauses = append(setClauses, "ike_lifetime = $"+strconv.Itoa(argIndex))
		args = append(args, *req.IKELifetime)
		argIndex++
	}
	if req.ESPProposals != nil {
		setClauses = append(setClauses, "esp_proposals = $"+strconv.Itoa(argIndex))
		args = append(args, pq.Array(req.ESPProposals))
		argIndex++
	}
	if req.ChildLifetime != nil {
		setClauses = append(setClauses, "child_lifetime = $"+strconv.Itoa(argIndex))
		args = append(args, *req.ChildLifetime)
		argIndex++
	}
	if req.DPDDelay != nil {
		setClauses = append(setClauses, "dpd_delay = $"+strconv.Itoa(argIndex))
		args = append(args, *req.DPDDelay)
		argIndex++
	}
	if req.DPDTimeout != nil {
		setClauses = append(setClauses, "dpd_timeout = $"+strconv.Itoa(argIndex))
		args = append(args, *req.DPDTimeout)
		argIndex++
	}
	if req.DPDAction != nil {
		setClauses = append(setClauses, "dpd_action = $"+strconv.Itoa(argIndex))
		args = append(args, *req.DPDAction)
		argIndex++
	}
	if req.StartAction != nil {
		setClauses = append(setClauses, "start_action = $"+strconv.Itoa(argIndex))
		args = append(args, *req.StartAction)
		argIndex++
	}
	if req.CloseAction != nil {
		setClauses = append(setClauses, "close_action = $"+strconv.Itoa(argIndex))
		args = append(args, *req.CloseAction)
		argIndex++
	}
	if req.Mode != nil {
		setClauses = append(setClauses, "mode = $"+strconv.Itoa(argIndex))
		args = append(args, *req.Mode)
		argIndex++
	}
	if req.RekeyTime != nil {
		setClauses = append(setClauses, "rekey_time = $"+strconv.Itoa(argIndex))
		args = append(args, *req.RekeyTime)
		argIndex++
	}
	if req.ReauthTime != nil {
		setClauses = append(setClauses, "reauth_time = $"+strconv.Itoa(argIndex))
		args = append(args, *req.ReauthTime)
		argIndex++
	}
	if req.Fragmentation != nil {
		setClauses = append(setClauses, "fragmentation = $"+strconv.Itoa(argIndex))
		args = append(args, *req.Fragmentation)
		argIndex++
	}
	if req.BypassNetworks != nil {
		setClauses = append(setClauses, "bypass_networks = $"+strconv.Itoa(argIndex))
		args = append(args, pq.Array(req.BypassNetworks))
		argIndex++
	}
	if req.PushRoutes != nil {
		setClauses = append(setClauses, "push_routes = $"+strconv.Itoa(argIndex))
		args = append(args, pq.Array(req.PushRoutes))
		argIndex++
	}
	if req.PeerNetworks != nil {
		setClauses = append(setClauses, "peer_networks = $"+strconv.Itoa(argIndex))
		args = append(args, pq.Array(req.PeerNetworks))
		argIndex++
	}

	if len(setClauses) == 0 {
		respondWithError(w, http.StatusBadRequest, "No fields to update", nil)
		return
	}

	// Add ID to args
	args = append(args, id)

	query := "UPDATE ipsec_connection_templates SET " + strings.Join(setClauses, ", ") +
		" WHERE id = $" + strconv.Itoa(argIndex) + " RETURNING updated_at"

	var updatedAt time.Time
	err = db.QueryRowContext(r.Context(), query, args...).Scan(&updatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "unique_ipsec_template_name") ||
			strings.Contains(err.Error(), "unique_ipsec_template_per_interface") {
			respondWithError(w, http.StatusConflict, "Template name already exists", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to update template", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"message":    "Template updated successfully",
		"updated_at": updatedAt,
	})
}

// HandleDeleteIPSecTemplate deletes a template
// DELETE /api/v1/ipsec/templates/{id}
func (g *Gateway) HandleDeleteIPSecTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Delete the template
	result, err := db.ExecContext(r.Context(), "DELETE FROM ipsec_connection_templates WHERE id = $1", id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete template", nil)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Template not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Template deleted successfully",
	})
}

// HandleListIPSecTemplatesByInterface returns templates for a specific interface
// GET /api/v1/ipsec/interfaces/{id}/templates
func (g *Gateway) HandleListIPSecTemplatesByInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Also include templates without interface_id (global templates)
	query := `
		SELECT
			t.id, t.template_name, t.interface_id, t.description, t.template_type,
			t.local_ts, t.remote_ts,
			t.auth_method, t.ike_version, t.ike_proposals, t.ike_lifetime,
			t.esp_proposals, t.child_lifetime,
			t.dpd_delay, t.dpd_timeout, t.dpd_action,
			t.start_action, t.close_action, t.mode,
			t.rekey_time, t.reauth_time, t.fragmentation,
			t.bypass_networks, t.push_routes, t.peer_networks,
			t.created_by, t.created_at, t.updated_at,
			COALESCE(i.interface_name, '') as interface_name
		FROM ipsec_connection_templates t
		LEFT JOIN ipsec_interfaces i ON t.interface_id = i.id
		WHERE t.interface_id = $1 OR t.interface_id IS NULL
		ORDER BY t.created_at DESC
	`

	rows, err := db.QueryContext(r.Context(), query, interfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch templates", nil)
		return
	}
	defer rows.Close()

	templates := []IPSecConnectionTemplate{}
	for rows.Next() {
		var t IPSecConnectionTemplate
		var ifaceID sql.NullInt64
		var description, createdBy sql.NullString
		var createdAt, updatedAt sql.NullTime

		err := rows.Scan(
			&t.ID, &t.TemplateName, &ifaceID, &description, &t.TemplateType,
			pq.Array(&t.LocalTS), pq.Array(&t.RemoteTS),
			&t.AuthMethod, &t.IKEVersion, pq.Array(&t.IKEProposals), &t.IKELifetime,
			pq.Array(&t.ESPProposals), &t.ChildLifetime,
			&t.DPDDelay, &t.DPDTimeout, &t.DPDAction,
			&t.StartAction, &t.CloseAction, &t.Mode,
			&t.RekeyTime, &t.ReauthTime, &t.Fragmentation,
			pq.Array(&t.BypassNetworks), pq.Array(&t.PushRoutes), pq.Array(&t.PeerNetworks),
			&createdBy, &createdAt, &updatedAt,
			&t.InterfaceName,
		)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to scan template", nil)
			return
		}

		if ifaceID.Valid {
			id := int(ifaceID.Int64)
			t.InterfaceID = &id
		}
		if description.Valid {
			t.Description = description.String
		}
		if createdBy.Valid {
			t.CreatedBy = createdBy.String
		}
		if createdAt.Valid {
			t.CreatedAt = &createdAt.Time
		}
		if updatedAt.Valid {
			t.UpdatedAt = &updatedAt.Time
		}

		// Ensure arrays are not nil
		if t.LocalTS == nil {
			t.LocalTS = []string{}
		}
		if t.RemoteTS == nil {
			t.RemoteTS = []string{}
		}
		if t.IKEProposals == nil {
			t.IKEProposals = []string{}
		}
		if t.ESPProposals == nil {
			t.ESPProposals = []string{}
		}
		if t.BypassNetworks == nil {
			t.BypassNetworks = []string{}
		}
		if t.PushRoutes == nil {
			t.PushRoutes = []string{}
		}
		if t.PeerNetworks == nil {
			t.PeerNetworks = []string{}
		}

		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch templates", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"templates": templates,
		"count":     len(templates),
	})
}
