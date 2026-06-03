package security

import (
	"sync"
	"time"
)

type bucket struct {
	Count      int
	ResetAt    time.Time
	BlockedTil time.Time
}

type Limiter struct {
	mu            sync.Mutex
	requests      int
	window        time.Duration
	lockoutAfter  int
	lockoutWindow time.Duration
	items         map[string]bucket
}

func NewLimiter(requests int, window time.Duration, lockoutAfter int, lockoutWindow time.Duration) *Limiter {
	return &Limiter{
		requests:      requests,
		window:        window,
		lockoutAfter:  lockoutAfter,
		lockoutWindow: lockoutWindow,
		items:         make(map[string]bucket),
	}
}

func (l *Limiter) Allow(key string, now time.Time) (allowed bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	it, ok := l.items[key]
	if !ok || now.After(it.ResetAt) {
		it = bucket{Count: 0, ResetAt: now.Add(l.window)}
	}

	if now.Before(it.BlockedTil) {
		l.items[key] = it
		return false, time.Until(it.BlockedTil)
	}

	if it.Count >= l.requests {
		it.Count++
		if it.Count >= l.lockoutAfter {
			it.BlockedTil = now.Add(l.lockoutWindow)
		}
		l.items[key] = it
		return false, time.Until(it.ResetAt)
	}

	it.Count++
	l.items[key] = it
	return true, 0
}
