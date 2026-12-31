package main

import (
	"fmt"
	"sync"
)

// bypassUpdateLocks holds one lock per client.
var bypassUpdateLocks sync.Map

// lockBypassUpdate serializes sending a client's bypass networks, from reading
// the list to the answer of the site. The site replaces its rules with the
// list it receives: without the lock an older list could arrive last and put
// back a network that was just removed. Usage: defer lockBypassUpdate(t, id)()
func lockBypassUpdate(clientType ClientType, clientID int) func() {
	l, _ := bypassUpdateLocks.LoadOrStore(fmt.Sprintf("%s/%d", clientType, clientID), &sync.Mutex{})
	mu := l.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
