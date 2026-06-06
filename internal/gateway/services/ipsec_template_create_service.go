package services

import "strings"

// IPSec template create validation + defaulting extracted from cmd/gateway's
// HandleCreateIPSecTemplate. Pure; the DB write and created-by attribution stay
// in the handler.

// ValidateIPSecTemplateCreate enforces the single required field template_name,
// trimming surrounding whitespace before the emptiness check (matching the
// original strings.TrimSpace guard). It does NOT modify the name -- only
// validates. Returns a *ValidationError (handler maps -> 400) or nil.
func ValidateIPSecTemplateCreate(templateName string) *ValidationError {
	if strings.TrimSpace(templateName) == "" {
		return &ValidationError{Msg: "template_name is required"}
	}
	return nil
}

// IPSecTemplateFields is a flat DTO mirroring exactly the request fields that
// receive a default in HandleCreateIPSecTemplate. It exists so the defaulting
// can live in this package without importing the cmd/gateway request type
// (import-cycle rule). Non-defaulted request fields (Description, InterfaceID,
// PushRoutes, PeerNetworks, TemplateName) are intentionally absent.
type IPSecTemplateFields struct {
	TemplateType   string
	AuthMethod     string
	IKEVersion     int
	IKEProposals   []string
	IKELifetime    string
	ESPProposals   []string
	ChildLifetime  string
	DPDDelay       string
	DPDTimeout     string
	DPDAction      string
	StartAction    string
	CloseAction    string
	Mode           string
	RekeyTime      string
	ReauthTime     string
	Fragmentation  string
	LocalTS        []string
	RemoteTS       []string
	BypassNetworks []string
}

// ApplyIPSecTemplateDefaults fills the canonical IPSec template defaults for any
// field left at its zero value, returning the defaulted set. The values are
// byte-identical to the original inline defaults. Each field defaults
// independently (no cross-field logic). Empty string proposals/TS slices use
// len()==0 (covering both nil and empty); the three traffic-selector / bypass
// slices use an explicit nil check so a caller-supplied empty slice is replaced
// with a fresh empty slice exactly as the original did.
func ApplyIPSecTemplateDefaults(f IPSecTemplateFields) IPSecTemplateFields {
	if f.TemplateType == "" {
		f.TemplateType = "custom"
	}
	if f.AuthMethod == "" {
		f.AuthMethod = "psk"
	}
	if f.IKEVersion == 0 {
		f.IKEVersion = 2
	}
	if len(f.IKEProposals) == 0 {
		f.IKEProposals = []string{"aes256-sha256-modp2048"}
	}
	if f.IKELifetime == "" {
		f.IKELifetime = "4h"
	}
	if len(f.ESPProposals) == 0 {
		f.ESPProposals = []string{"aes256-sha256"}
	}
	if f.ChildLifetime == "" {
		f.ChildLifetime = "1h"
	}
	if f.DPDDelay == "" {
		f.DPDDelay = "30s"
	}
	if f.DPDTimeout == "" {
		f.DPDTimeout = "120s"
	}
	if f.DPDAction == "" {
		f.DPDAction = "restart"
	}
	if f.StartAction == "" {
		f.StartAction = "none"
	}
	if f.CloseAction == "" {
		f.CloseAction = "none"
	}
	if f.Mode == "" {
		f.Mode = "tunnel"
	}
	if f.RekeyTime == "" {
		f.RekeyTime = "3h"
	}
	if f.ReauthTime == "" {
		f.ReauthTime = "0s"
	}
	if f.Fragmentation == "" {
		f.Fragmentation = "yes"
	}
	if f.LocalTS == nil {
		f.LocalTS = []string{}
	}
	if f.RemoteTS == nil {
		f.RemoteTS = []string{}
	}
	if f.BypassNetworks == nil {
		f.BypassNetworks = []string{}
	}
	return f
}
