package main

import (
	"fmt"
	"sync"

	"github.com/go-webauthn/webauthn/webauthn"
)

// loginSessionsMu guards loginSessions: the login endpoints are public and
// run concurrently, and unguarded map writes crash the process.
var loginSessionsMu sync.Mutex

// storeLoginSession stores a login session in memory
func (ps *PasskeyService) storeLoginSession(sessionID string, session *webauthn.SessionData) error {
	loginSessionsMu.Lock()
	defer loginSessionsMu.Unlock()
	loginSessions[sessionID] = session
	return nil
}

// getLoginSession retrieves a login session from memory
func (ps *PasskeyService) getLoginSession(sessionID string) (*webauthn.SessionData, error) {
	loginSessionsMu.Lock()
	defer loginSessionsMu.Unlock()
	session, exists := loginSessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found")
	}
	return session, nil
}

// takeLoginSession removes a login session and returns it, so one challenge
// can be answered only once.
func (ps *PasskeyService) takeLoginSession(sessionID string) (*webauthn.SessionData, error) {
	loginSessionsMu.Lock()
	defer loginSessionsMu.Unlock()
	session, exists := loginSessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found")
	}
	delete(loginSessions, sessionID)
	return session, nil
}

// deleteLoginSession removes a login session from memory
func (ps *PasskeyService) deleteLoginSession(sessionID string) {
	loginSessionsMu.Lock()
	defer loginSessionsMu.Unlock()
	delete(loginSessions, sessionID)
}
