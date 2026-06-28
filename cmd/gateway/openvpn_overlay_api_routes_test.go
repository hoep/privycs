package main

// Tests for openvpn_overlay_api_routes.go -- pure route-table wiring. We
// register the OpenVPN-overlay routes onto a fresh mux.Router and assert
// that representative provider/exit/template paths resolve to a route for
// the expected HTTP method. No handler is invoked, so no DB/agent state is
// required; the AuthMiddleware is constructed against an empty Gateway.

import (
	"net/http"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterOpenVPNOverlayRoutes_WiresAllGroups(t *testing.T) {
	router := mux.NewRouter()
	g := &Gateway{}
	am := NewAuthMiddleware(g)

	RegisterOpenVPNOverlayRoutes(router, g, am)

	cases := []struct {
		name   string
		method string
		path   string
	}{
		{"list providers", http.MethodGet, "/api/v1/openvpn-overlay/providers"},
		{"create provider", http.MethodPost, "/api/v1/openvpn-overlay/providers"},
		{"get provider", http.MethodGet, "/api/v1/openvpn-overlay/providers/7"},
		{"toggle provider", http.MethodPost, "/api/v1/openvpn-overlay/providers/7/toggle"},
		{"exits history", http.MethodGet, "/api/v1/openvpn-overlay/exits/history"},
		{"multi-delete exits", http.MethodPost, "/api/v1/openvpn-overlay/exits/multi-delete"},
		{"get exit numeric", http.MethodGet, "/api/v1/openvpn-overlay/exits/42"},
		{"activate exit", http.MethodPost, "/api/v1/openvpn-overlay/exits/42/activate"},
		{"list exit-templates", http.MethodGet, "/api/v1/openvpn-overlay/exit-templates"},
		{"get exit-template", http.MethodGet, "/api/v1/openvpn-overlay/exit-templates/3"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req, err := http.NewRequest(c.method, c.path, nil)
			require.NoError(t, err)
			var match mux.RouteMatch
			assert.True(t, router.Match(req, &match),
				"expected a registered route for %s %s", c.method, c.path)
		})
	}
}

// An unregistered path must NOT match -- guards against an over-broad
// catch-all sneaking in.
func TestRegisterOpenVPNOverlayRoutes_UnknownPathNoMatch(t *testing.T) {
	router := mux.NewRouter()
	g := &Gateway{}
	RegisterOpenVPNOverlayRoutes(router, g, NewAuthMiddleware(g))

	req, err := http.NewRequest(http.MethodGet, "/api/v1/openvpn-overlay/not-a-thing", nil)
	require.NoError(t, err)
	var match mux.RouteMatch
	assert.False(t, router.Match(req, &match))
}
