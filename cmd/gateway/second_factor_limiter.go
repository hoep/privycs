package main

import (
	"sync"
	"time"
)

const (
	maxWrongCodes    = 10
	wrongCodesWindow = 15 * time.Minute
)

// secondFactorLimiter stops guessing of second-factor codes. The limit per
// address does not help against an attacker with many addresses, so the wrong
// codes are counted per user. Only somebody who knows the password gets here;
// a stranger cannot lock an account out this way.
type secondFactorLimiter struct {
	mu    sync.Mutex
	users map[string]wrongCodeCount
}

type wrongCodeCount struct {
	n     int
	until time.Time
}

func (l *secondFactorLimiter) blocked(userID string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	c := l.users[userID]
	return c.n >= maxWrongCodes && now.Before(c.until)
}

func (l *secondFactorLimiter) failed(userID string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.users == nil {
		l.users = map[string]wrongCodeCount{}
	}
	c := l.users[userID]
	if !now.Before(c.until) {
		c.n = 0
	}
	l.users[userID] = wrongCodeCount{n: c.n + 1, until: now.Add(wrongCodesWindow)}
}

func (l *secondFactorLimiter) clear(userID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.users, userID)
}
