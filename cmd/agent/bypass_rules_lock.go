package main

import "sync"

// bypassRulesLocks holds one lock per client IP.
var bypassRulesLocks sync.Map

// lockBypassRules serializes updates of a client's bypass rules. An update
// removes all rules of the client and adds the new list; two at the same time
// would leave a mix of both lists. Usage: defer lockBypassRules(ip)()
func lockBypassRules(clientIP string) func() {
	l, _ := bypassRulesLocks.LoadOrStore(clientIP, &sync.Mutex{})
	mu := l.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
