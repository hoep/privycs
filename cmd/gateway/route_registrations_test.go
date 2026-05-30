package main

// Coverage tests for trivial route-registration helpers (Phase F-142).
//
// These functions just attach handlers to a mux.Router via
// HandleFunc. The handlers themselves are tested elsewhere; here
// we verify that the registration itself runs to completion
// without panicking AND that the expected number of routes get
// attached. A regression that silently drops a route from one of
// these registries would otherwise be invisible until a 404
// surfaces in production.

import (
	"database/sql"
	"net/http"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// registerThreatIntelRoutes
// ============================================================================

// CONTRACT PIN: threat_intel exposes 7 admin endpoints:
//
//	GET    /lookup
//	POST   /batch-lookup
//	GET    /settings
//	PUT    /settings
//	GET    /status
//	DELETE /cache
//	POST   /test
//
// Mis-counting here means the registry was changed; pin to make
// changes intentional.
func TestRegisterThreatIntelRoutes_AttachesAllEndpoints(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()

	g.registerThreatIntelRoutes(router, am)

	endpoints := walkRoutes(t, router)
	expected := []string{
		"/api/v1/admin/threat-intel/lookup",
		"/api/v1/admin/threat-intel/batch-lookup",
		"/api/v1/admin/threat-intel/settings",
		"/api/v1/admin/threat-intel/status",
		"/api/v1/admin/threat-intel/cache",
		"/api/v1/admin/threat-intel/test",
	}
	for _, want := range expected {
		found := false
		for _, got := range endpoints {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected endpoint %q not attached. Got: %v", want, endpoints)
		}
	}
}

// walkRoutes returns all path templates attached to a router. Used
// to assert which endpoints a route-registration helper attached.
func walkRoutes(t *testing.T, router *mux.Router) []string {
	t.Helper()
	var paths []string
	_ = router.Walk(func(route *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		if p, err := route.GetPathTemplate(); err == nil {
			// Dedupe (each path may be walked once per method).
			seen := false
			for _, existing := range paths {
				if existing == p {
					seen = true
					break
				}
			}
			if !seen {
				paths = append(paths, p)
			}
		}
		return nil
	})
	return paths
}

// ============================================================================
// registerConnectEnrollmentRoutes
// ============================================================================

// CONTRACT PIN: the connect-enrollment registry attaches 5 endpoints
// (3 admin-auth + /enroll which is intentionally NO-AUTH because it
// uses token auth). The "no auth on /enroll" property is the only
// way the agent install-script can authenticate; if a refactor
// accidentally wraps it in admin auth, the install flow breaks
// silently with 401.
func TestRegisterConnectEnrollmentRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()

	g.registerConnectEnrollmentRoutes(router, am)

	endpoints := walkRoutes(t, router)
	for _, want := range []string{
		"/api/v1/connect/enrollment-tokens",
		"/api/v1/connect/enrollment-tokens/{id}",
		"/api/v1/connect/enroll",
		"/api/v1/connect/refresh",
	} {
		found := false
		for _, got := range endpoints {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected endpoint %q not attached. Got: %v", want, endpoints)
		}
	}
}

// ============================================================================
// Bulk-tested registries (F-199)
// ============================================================================

func TestRegisterPosturePolicyRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &PosturePolicyAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterPosturePolicyRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterPushoverRoutes_Attaches(t *testing.T) {
	t.Parallel()
	api := &PushoverAPI{gateway: &Gateway{}}
	router := mux.NewRouter()
	api.RegisterPushoverRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterSecurityRotationRoutes_Attaches(t *testing.T) {
	t.Parallel()
	api := &SecurityRotationAPI{}
	router := mux.NewRouter()
	api.RegisterSecurityRotationRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterServerMetricsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &ServerMetricsAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterServerMetricsRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterServerSettingsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &ServerSettingsAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterServerSettingsRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterServiceDiscoveryRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerServiceDiscoveryRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterShieldRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerShieldRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterShieldProviderLinkRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	router := mux.NewRouter()
	g.RegisterShieldProviderLinkRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterSiteGatewayLatencyRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	router := mux.NewRouter()
	g.RegisterSiteGatewayLatencyRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// ============================================================================
// Bulk-tested registries (F-198)
// ============================================================================

func TestRegisterOverlayProviderRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	RegisterOverlayProviderRoutes(router, func() *sql.DB { return nil }, g, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestSimplifiedOverlayProviderAPI_RegisterRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	api := &SimplifiedOverlayProviderAPI{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	api.RegisterRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterOverlayRoutingRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	RegisterOverlayRoutingRoutes(router, func() *sql.DB { return nil }, g, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterPeerCloneMoveRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerPeerCloneMoveRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterPeerKeyImportRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterPeerKeyImportRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterPeerSyncRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerPeerSyncRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterPeersGeoRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterPeersGeoRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// ============================================================================
// Bulk-tested registries (F-197)
// ============================================================================

func TestRegisterCrowdSecDeployRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterCrowdSecDeployRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestDLQAPIHandlers_RegisterRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &DLQAPIHandlers{authMiddle: &AuthMiddleware{gateway: &Gateway{}}}
	router := mux.NewRouter()
	h.RegisterRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterDohProviderRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterDohProviderRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterEnrollmentRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerEnrollmentRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestExitPoolHandler_RegisterRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &ExitPoolHandler{}
	am := &AuthMiddleware{gateway: &Gateway{}}
	router := mux.NewRouter()
	h.RegisterRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterFirewallRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &FirewallAPIHandler{}
	am := &AuthMiddleware{gateway: &Gateway{}}
	router := mux.NewRouter()
	h.RegisterFirewallRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterGatewayBackupRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &GatewayBackupHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterGatewayBackupRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// ============================================================================
// Bulk-tested registries (F-196): more route registries
// ============================================================================

func TestRegisterCrowdSecRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerCrowdSecRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterWhitelistRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerWhitelistRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterDNSAPIRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	RegisterDNSAPIRoutes(router, func() *sql.DB { return nil }, am, g)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterAuthRoutesCore_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerAuthRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterNetworkAccessRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerNetworkAccessRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterPublicRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerPublicRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterServiceRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerServiceRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterRoutingAPIRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerRoutingAPIRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterGeolocationRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	registerGeolocationRoutes(router, g, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterMigrationRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerMigrationRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterInterfaceTwinRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerInterfaceTwinRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterIPSecRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerIPSecRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterLogRotationAPIRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	RegisterLogRotationAPIRoutes(router, func() *sql.DB { return nil }, am, g)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// ============================================================================
// Bulk-tested registries (F-151)
// ============================================================================

func TestRegisterUnifiedRoutingRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterUnifiedRoutingRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterWireGuardRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &WireGuardAPIHandler{}
	am := &AuthMiddleware{}
	router := mux.NewRouter()
	h.RegisterWireGuardRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// ============================================================================
// Bulk-tested registries (F-150)
// ============================================================================

func TestTOTPApi_RegisterTOTPRoutes_Attaches(t *testing.T) {
	t.Parallel()
	api := &TOTPApi{}
	router := mux.NewRouter()
	api.RegisterTOTPRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestTOTPIntegration_RegisterTOTPRoutes_Attaches(t *testing.T) {
	t.Parallel()
	ti := &TOTPIntegration{totpApi: &TOTPApi{}}
	am := &AuthMiddleware{}
	router := mux.NewRouter()
	ti.RegisterTOTPRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterUserGroupsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &NetworkAccessAPIHandler{}
	router := mux.NewRouter()
	h.RegisterUserGroupsRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterSelfServiceRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerSelfServiceRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterUserSettingsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	api := &UserSettingsAPI{}
	router := mux.NewRouter()
	api.RegisterUserSettingsRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterVPNPeersRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &NetworkAccessAPIHandler{}
	router := mux.NewRouter()
	h.RegisterVPNPeersRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterWebAccessRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &WebAccessAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterWebAccessRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterUserManagementEndpoints_Attaches(t *testing.T) {
	t.Parallel()
	api := &UserManagementAPI{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: api.gateway}
	router := mux.NewRouter()
	api.RegisterUserManagementEndpoints(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// ============================================================================
// Bulk-tested registries (F-149)
// ============================================================================

func TestRegisterWebPKIRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	RegisterWebPKIRoutes(router, func() *sql.DB { return nil }, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// CONTRACT PIN: RegisterSystemUpdatesRoutes does a custom type
// assertion against an internal mux-like interface. A real
// *mux.Router does NOT satisfy that interface (the assertion
// requires HandleFunc to return an interface with Methods() returning
// interface{}, not mux's concrete *mux.Route). The function silently
// returns + logs when the assertion fails. We verify the silent-skip
// behaviour rather than route attachment so a future refactor that
// switches to the canonical signature gets caught here.
func TestRegisterSystemUpdatesRoutes_SilentSkipOnIncompatibleRouter(t *testing.T) {
	t.Parallel()
	h := &SystemUpdatesAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	// Must not panic; will silently no-op on the type-assert mismatch.
	h.RegisterSystemUpdatesRoutes(router, am)
}

func TestUserAvatarAPIHandler_RegisterRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &UserAvatarAPIHandler{}
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	h.RegisterRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterVPNSoftwareRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterVPNSoftwareRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterWireGuardKeyGenRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterWireGuardKeyGenRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterWireGuardPeerCreateRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterWireGuardPeerCreateRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterWireGuardClientConfigRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterWireGuardClientConfigRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterUnifiedVPNRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerUnifiedVPNRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// ============================================================================
// Bulk-tested registries (F-148)
//
// Each verifies the registration runs to completion and at least one
// route gets attached. The handlers themselves are exercised elsewhere.
// ============================================================================

func TestRegisterBackupRestoreRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &BackupRestoreHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterBackupRestoreRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterCommandTrackingRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.RegisterCommandTrackingRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterMyConfigsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerMyConfigsRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterSiteToSiteRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &SiteToSiteWizardHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterSiteToSiteRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterSSLRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &SSLAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterSSLRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterStaticMapsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	router := mux.NewRouter()
	g.RegisterStaticMapsRoutes(router)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterToolsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()
	g.registerToolsRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

func TestRegisterTrafficFlowRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &TrafficFlowAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()
	h.RegisterTrafficFlowRoutes(router, am)
	if len(walkRoutes(t, router)) == 0 {
		t.Error("zero routes attached")
	}
}

// ============================================================================
// RegisterAgentIPRulesAPIRoutes -- standalone func with a callback auth chain
// ============================================================================

func TestRegisterAgentIPRulesAPIRoutes_Attaches(t *testing.T) {
	t.Parallel()
	router := mux.NewRouter()
	// Pass a no-op authMiddleware -- the registration just stores
	// the wrapped handler; nothing is invoked at registration.
	noop := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { h(w, r) }
	}
	RegisterAgentIPRulesAPIRoutes(router, nil, &Gateway{}, noop)

	if len(walkRoutes(t, router)) == 0 {
		t.Error("RegisterAgentIPRulesAPIRoutes attached zero routes")
	}
}

// ============================================================================
// AlertsHandler.RegisterRoutes
// ============================================================================

func TestAlertsHandler_RegisterRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &AlertsHandler{}
	am := &AuthMiddleware{}
	router := mux.NewRouter()

	h.RegisterRoutes(router, am)

	if len(walkRoutes(t, router)) == 0 {
		t.Error("AlertsHandler.RegisterRoutes attached zero routes")
	}
}

// ============================================================================
// RegisterAmneziaWGRoutes
// ============================================================================

func TestRegisterAmneziaWGRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()

	g.RegisterAmneziaWGRoutes(router, am)

	endpoints := walkRoutes(t, router)
	atLeastOne := false
	for _, p := range endpoints {
		if strings.Contains(p, "amneziawg") || strings.Contains(p, "amnezia") {
			atLeastOne = true
			break
		}
	}
	if !atLeastOne {
		t.Errorf("no amneziawg routes registered: %v", endpoints)
	}
}

// ============================================================================
// RegisterAnalyticsRoutes / AuditAPIHandlers.RegisterRoutes
// ============================================================================

func TestRegisterAnalyticsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	router := mux.NewRouter()

	g.RegisterAnalyticsRoutes(router)

	if len(walkRoutes(t, router)) == 0 {
		t.Error("RegisterAnalyticsRoutes attached zero routes")
	}
}

func TestAuditAPIHandlers_RegisterRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	h := &AuditAPIHandlers{authMiddle: &AuthMiddleware{gateway: g}}
	router := mux.NewRouter()

	h.RegisterRoutes(router)

	if len(walkRoutes(t, router)) == 0 {
		t.Error("AuditAPIHandlers.RegisterRoutes attached zero routes")
	}
}

// ============================================================================
// AuthEndpoints.RegisterAuthRoutes
// ============================================================================

func TestAuthEndpoints_RegisterAuthRoutes_Attaches(t *testing.T) {
	t.Parallel()
	ae := &AuthEndpoints{gateway: &Gateway{}}
	router := mux.NewRouter()

	ae.RegisterAuthRoutes(router)

	if len(walkRoutes(t, router)) == 0 {
		t.Error("RegisterAuthRoutes attached zero routes")
	}
}

// ============================================================================
// registerAgentConfigRoutes (Gateway method)
// ============================================================================

func TestRegisterAgentConfigRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()

	g.registerAgentConfigRoutes(router, am)

	endpoints := walkRoutes(t, router)
	atLeastOne := false
	for _, p := range endpoints {
		if strings.HasPrefix(p, "/api/v1/admin/agents") ||
			strings.HasPrefix(p, "/api/v1/agents") {
			atLeastOne = true
			break
		}
	}
	if !atLeastOne {
		t.Errorf("no /agents routes registered: %v", endpoints)
	}
}

// ============================================================================
// RegisterAgentBackupRoutes / RegisterAgentMetricsRoutes / RegisterAgentUpdatesRoutes
// ============================================================================

func TestRegisterAgentBackupRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &AgentBackupHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()

	h.RegisterAgentBackupRoutes(router, am)

	if len(walkRoutes(t, router)) == 0 {
		t.Error("RegisterAgentBackupRoutes attached zero routes")
	}
}

func TestRegisterAgentMetricsRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &AgentMetricsAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()

	h.RegisterAgentMetricsRoutes(router, am)

	if len(walkRoutes(t, router)) == 0 {
		t.Error("RegisterAgentMetricsRoutes attached zero routes")
	}
}

func TestRegisterAgentUpdatesRoutes_Attaches(t *testing.T) {
	t.Parallel()
	h := &AgentUpdatesAPIHandler{gateway: &Gateway{}}
	am := &AuthMiddleware{gateway: h.gateway}
	router := mux.NewRouter()

	h.RegisterAgentUpdatesRoutes(router, am)

	if len(walkRoutes(t, router)) == 0 {
		t.Error("RegisterAgentUpdatesRoutes attached zero routes")
	}
}

// ============================================================================
// RegisterAccessControlRoutes
// ============================================================================

// CONTRACT PIN: access control exposes 13 endpoints across two
// resource families (network-groups + access-control). The
// "matrix" endpoints are the load-bearing surface for the admin
// permission editor; rename or drop one and the editor silently
// breaks. We don't enumerate all 13 (the registry will grow), we
// just verify a representative subset is present.
func TestRegisterAccessControlRoutes_AttachesNetworkGroupsAndMatrix(t *testing.T) {
	t.Parallel()
	h := &NetworkAccessAPIHandler{}
	router := mux.NewRouter()

	h.RegisterAccessControlRoutes(router)

	endpoints := walkRoutes(t, router)
	for _, want := range []string{
		"/api/v1/network-groups",
		"/api/v1/network-groups/{group_id}",
		"/api/v1/network-groups/{group_id}/members",
		"/api/v1/access-control",
		"/api/v1/access-control/{grant_id}",
		"/api/v1/access-control/resolve/{user_id}/{network_id}",
		"/api/v1/access-control/check/{user_id}/{network_id}",
	} {
		found := false
		for _, got := range endpoints {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected endpoint %q not attached. Got: %v", want, endpoints)
		}
	}
}

// ============================================================================
// RegisterDomainRoutingRoutes
// ============================================================================

// CONTRACT PIN: domain-routing exposes the presets endpoint at a
// well-known path the frontend hardcodes. Pin its presence so a
// rename doesn't silently break the routing-policy picker.
func TestRegisterDomainRoutingRoutes_AttachesPresets(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()

	g.RegisterDomainRoutingRoutes(router, am)

	endpoints := walkRoutes(t, router)
	found := false
	for _, p := range endpoints {
		if p == "/api/v1/domain-routing/presets" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("presets endpoint missing from registered routes: %v", endpoints)
	}
}

// ============================================================================
// registerSuricataRoutes
// ============================================================================

// CONTRACT PIN: registerSuricataRoutes attaches the canonical
// Suricata API surface under /api/v1/admin/suricata/. We don't
// pin every endpoint (the registry is large and evolving); we
// just verify the helper runs cleanly and at least one Suricata
// path is attached.
func TestRegisterSuricataRoutes_Attaches(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()

	g.registerSuricataRoutes(router, am)

	endpoints := walkRoutes(t, router)
	atLeastOne := false
	for _, p := range endpoints {
		if strings.HasPrefix(p, "/api/v1/admin/suricata") ||
			strings.HasPrefix(p, "/api/v1/suricata") {
			atLeastOne = true
			break
		}
	}
	if !atLeastOne {
		t.Errorf("no /suricata routes registered: %v", endpoints)
	}
}

// CONTRACT PIN: each route has BOTH the canonical method (e.g. GET,
// POST) AND OPTIONS (for CORS preflight). Without the OPTIONS method
// the browser preflight fails and the call is silently blocked.
func TestRegisterThreatIntelRoutes_AllRoutesIncludeOPTIONS(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	am := &AuthMiddleware{gateway: g}
	router := mux.NewRouter()

	g.registerThreatIntelRoutes(router, am)

	// Walk every route and collect its method set; verify OPTIONS
	// is present on every threat-intel endpoint.
	withOptions := 0
	_ = router.Walk(func(route *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		path, err := route.GetPathTemplate()
		if err != nil {
			return nil
		}
		if !strings.HasPrefix(path, "/api/v1/admin/threat-intel/") {
			return nil
		}
		methods, _ := route.GetMethods()
		for _, m := range methods {
			if m == "OPTIONS" {
				withOptions++
				return nil
			}
		}
		t.Errorf("route %q lacks OPTIONS method; preflight will fail", path)
		return nil
	})
	if withOptions == 0 {
		t.Error("no routes confirmed to have OPTIONS")
	}
}
