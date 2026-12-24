package main

import "sync"

// siteStates holds what each site last said about its items, such as domain
// routing rules or port forwards, by their id. It is kept in memory: every site
// reports again when it connects.
type siteStates[T any] struct {
	mu      sync.Mutex
	sites   map[string]map[int]T
	pushing map[string]*sync.Mutex
}

// pushLock returns the lock that lets one sync of a site at a time through.
func (s *siteStates[T]) pushLock(agentID string) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pushing == nil {
		s.pushing = map[string]*sync.Mutex{}
	}
	if s.pushing[agentID] == nil {
		s.pushing[agentID] = &sync.Mutex{}
	}
	return s.pushing[agentID]
}

func (s *siteStates[T]) set(agentID string, states map[int]T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sites == nil {
		s.sites = map[string]map[int]T{}
	}
	s.sites[agentID] = states
}

// get returns nil as long as the site has not answered.
func (s *siteStates[T]) get(agentID string, id int) *T {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state, ok := s.sites[agentID][id]; ok {
		return &state
	}
	return nil
}
