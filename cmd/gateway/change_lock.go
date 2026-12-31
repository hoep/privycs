package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
)

// changeLocks holds one lock per changed object.
var changeLocks sync.Map

// lockChange serializes changes to one object (kind and id) from reading it to
// saving it. A change goes to the site and to the database; two at the same
// time could leave one value on the site and the other in the database, or
// save a complete row built from values the other one just replaced.
// Usage: defer lockChange("openvpn-client", id)()
func lockChange(kind string, id interface{}) func() {
	l, _ := changeLocks.LoadOrStore(fmt.Sprintf("%s/%v", kind, id), &sync.Mutex{})
	mu := l.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// systemUpgradePath streams its output for up to 30 minutes and has to notice
// that nobody is reading any more (HandleUpgrade).
const systemUpgradePath = "/api/v1/system/updates/upgrade"

// FinishChangesMiddleware lets a change run to its end when the browser leaves
// the page. The request's context ends then, and a change already made on the
// site was not saved any more.
func FinishChangesMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if r.URL.Path != systemUpgradePath {
				r = r.WithContext(context.WithoutCancel(r.Context()))
			}
		}
		next.ServeHTTP(w, r)
	})
}
