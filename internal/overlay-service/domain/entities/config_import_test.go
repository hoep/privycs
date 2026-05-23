package entities

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewConfigImport(t *testing.T) {
	t.Parallel()
	by := "alice"
	tests := []struct {
		name       string
		ifaceID    int
		importType ImportType
		content    string
		importedBy *string
		wantErr    string
	}{
		{"happy peer_only", 1, ImportPeerOnly, "config", &by, ""},
		{"happy full_interface", 1, ImportFullInterface, "config", nil, ""},
		{"happy overlay_provider w/o iface", 0, ImportOverlayProvider, "config", nil, ""},
		{"invalid iface for non-overlay", 0, ImportPeerOnly, "config", nil, "interface_id"},
		{"invalid type", 1, ImportType("zzz"), "config", nil, "invalid import_type"},
		{"empty content", 1, ImportPeerOnly, "", nil, "config_content"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ci, err := NewConfigImport(tc.ifaceID, tc.importType, tc.content, tc.importedBy)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				if ci.ImportStatus != ImportPending {
					t.Errorf("new import should start as pending, got %q", ci.ImportStatus)
				}
				if ci.ID == uuid.Nil {
					t.Error("new import should have a UUID")
				}
				if ci.ParsedData == nil || ci.Warnings == nil {
					t.Error("ParsedData and Warnings should be initialised")
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestConfigImport_Validate(t *testing.T) {
	t.Parallel()
	pid := uuid.New()
	pname := "Mullvad"
	tests := map[string]struct {
		ci      *ConfigImport
		wantErr string
	}{
		"happy pending peer_only": {
			ci:      &ConfigImport{InterfaceID: 1, ImportType: ImportPeerOnly, ImportStatus: ImportPending, ConfigContent: "c"},
			wantErr: "",
		},
		"happy overlay_provider w/o iface": {
			ci:      &ConfigImport{InterfaceID: 0, ImportType: ImportOverlayProvider, ImportStatus: ImportPending, ConfigContent: "c"},
			wantErr: "",
		},
		"non-overlay needs iface": {
			ci:      &ConfigImport{InterfaceID: 0, ImportType: ImportPeerOnly, ImportStatus: ImportPending, ConfigContent: "c"},
			wantErr: "interface_id",
		},
		"bad type": {
			ci:      &ConfigImport{InterfaceID: 1, ImportType: ImportType("nope"), ImportStatus: ImportPending, ConfigContent: "c"},
			wantErr: "invalid import_type",
		},
		"bad status": {
			ci:      &ConfigImport{InterfaceID: 1, ImportType: ImportPeerOnly, ImportStatus: ImportStatus("nope"), ConfigContent: "c"},
			wantErr: "invalid import_status",
		},
		"empty content": {
			ci:      &ConfigImport{InterfaceID: 1, ImportType: ImportPeerOnly, ImportStatus: ImportPending},
			wantErr: "config_content",
		},
		"success overlay_provider needs name+id": {
			ci:      &ConfigImport{InterfaceID: 0, ImportType: ImportOverlayProvider, ImportStatus: ImportSuccess, ConfigContent: "c"},
			wantErr: "provider_name",
		},
		"success overlay_provider missing id": {
			ci: &ConfigImport{InterfaceID: 0, ImportType: ImportOverlayProvider, ImportStatus: ImportSuccess,
				ConfigContent: "c", ProviderName: &pname},
			wantErr: "created_provider_id",
		},
		"success overlay_provider full": {
			ci: &ConfigImport{InterfaceID: 0, ImportType: ImportOverlayProvider, ImportStatus: ImportSuccess,
				ConfigContent: "c", ProviderName: &pname, CreatedProviderID: &pid},
			wantErr: "",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := tc.ci.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestConfigImport_StatusTransitions(t *testing.T) {
	t.Parallel()
	ci := &ConfigImport{ImportStatus: ImportPending, Warnings: []string{}}
	ci.MarkAsSuccess()
	if ci.ImportStatus != ImportSuccess {
		t.Error("MarkAsSuccess should set ImportSuccess")
	}
	ci.MarkAsFailed("bad config")
	if ci.ImportStatus != ImportFailed {
		t.Error("MarkAsFailed should set ImportFailed")
	}
	if ci.ErrorMessage == nil || *ci.ErrorMessage != "bad config" {
		t.Error("ErrorMessage should be set")
	}
	ci.MarkAsPartial()
	if ci.ImportStatus != ImportPartial {
		t.Error("MarkAsPartial should set ImportPartial")
	}
}

func TestConfigImport_AddWarningAndSetters(t *testing.T) {
	t.Parallel()
	ci := &ConfigImport{}
	ci.AddWarning("first")
	ci.AddWarning("second")
	if len(ci.Warnings) != 2 {
		t.Errorf("warnings = %v, want 2", ci.Warnings)
	}
	if !ci.HasWarnings() {
		t.Error("HasWarnings should be true")
	}

	ci.SetParsedData(map[string]interface{}{"k": "v"})
	if ci.ParsedData["k"] != "v" {
		t.Error("SetParsedData should store key/value")
	}

	pid := uuid.New()
	ci.SetProviderInfo("Mullvad", "AT", pid)
	if ci.ProviderName == nil || *ci.ProviderName != "Mullvad" {
		t.Errorf("ProviderName mismatch: %+v", ci.ProviderName)
	}
	if ci.CountryCode == nil || *ci.CountryCode != "AT" {
		t.Errorf("CountryCode mismatch: %+v", ci.CountryCode)
	}
	if ci.CreatedProviderID == nil || *ci.CreatedProviderID != pid {
		t.Errorf("CreatedProviderID mismatch")
	}
}

func TestConfigImport_IsSuccessful(t *testing.T) {
	t.Parallel()
	tests := map[ImportStatus]bool{
		ImportSuccess: true,
		ImportPartial: true,
		ImportFailed:  false,
		ImportPending: false,
	}
	for s, want := range tests {
		ci := &ConfigImport{ImportStatus: s}
		if got := ci.IsSuccessful(); got != want {
			t.Errorf("IsSuccessful(%q) = %v, want %v", s, got, want)
		}
	}
}
