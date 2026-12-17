package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestNormalizeIPSecDuration(t *testing.T) {
	cases := []struct {
		in      string
		want    string // "" with wantNil
		wantNil bool
		wantErr bool
	}{
		{in: "45s", want: "45"},
		{in: "45", want: "45"},
		{in: "30m", want: "1800"},
		{in: "4h", want: "14400"},
		{in: "1d", want: "86400"},
		{in: " 4H ", want: "14400"},
		{in: "", wantNil: true},
		{in: "  ", wantNil: true},
		{in: "fast", wantErr: true},
		{in: "-5s", wantErr: true},
		{in: "4w", wantErr: true},
	}
	for _, tc := range cases {
		v := tc.in
		p := &v
		err := normalizeIPSecDuration("dpd_delay", &p)
		switch {
		case tc.wantErr:
			if err == nil || !strings.Contains(err.Error(), "dpd_delay") {
				t.Errorf("%q: want an error naming the field, got %v", tc.in, err)
			}
		case tc.wantNil:
			if err != nil || p != nil {
				t.Errorf("%q: want nil, got %v, %v", tc.in, p, err)
			}
		default:
			if err != nil || p == nil || *p != tc.want {
				t.Errorf("%q: want %q, got %v, %v", tc.in, tc.want, p, err)
			}
		}
	}
	var unset *string
	if err := normalizeIPSecDuration("dpd_delay", &unset); err != nil || unset != nil {
		t.Errorf("nil stays nil, got %v, %v", unset, err)
	}
}

// Seen on the demo: "45s" was sent to the site, then the database write
// failed (integer column) and the console reported an error for a change the
// site had already applied. An invalid timer is now refused before anything
// is sent or stored (no DB expectation: any query would fail the mock).
func TestUpdateIPSecInterface_InvalidTimerRefusedFirst(t *testing.T) {
	gw, _ := gwWithMockDB(t)
	r := mux.SetURLVars(httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/interfaces/9",
		strings.NewReader(`{"dpd_delay":"fast"}`)), map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	gw.HandleUpdateIPSecInterface(w, r)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "dpd_delay") {
		t.Fatalf("want 400 naming dpd_delay, got %d %s", w.Code, w.Body.String())
	}
}
