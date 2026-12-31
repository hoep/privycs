package main

import "sync"

// wgPeerLocks holds one lock per WireGuard peer id.
var wgPeerLocks sync.Map

// lockWGPeer serializes changes to a peer from reading it to saving it. A
// change goes to the site first and is saved then; two at the same time could
// leave one value on the site and the other in the database. The returned
// function may be called more than once.
func lockWGPeer(peerID int) func() {
	l, _ := wgPeerLocks.LoadOrStore(peerID, &sync.Mutex{})
	mu := l.(*sync.Mutex)
	mu.Lock()
	return sync.OnceFunc(mu.Unlock)
}
