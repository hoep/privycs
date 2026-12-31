package main

import "sync"

// interfaceConfLocks holds one lock per interface name.
var interfaceConfLocks sync.Map

// lockInterfaceConf serializes changes to an interface's config file. Commands
// run at the same time, and each reads the file, changes it and writes it
// back: without the lock one change is lost, or a half-written file is read
// and written back. Usage: defer lockInterfaceConf(name)()
func lockInterfaceConf(interfaceName string) func() {
	l, _ := interfaceConfLocks.LoadOrStore(interfaceName, &sync.Mutex{})
	mu := l.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
