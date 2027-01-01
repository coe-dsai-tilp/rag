package rag

import (
	"sync"
	"time"
)

// Limiter is a simple per-address fixed-window counter.
// Shared/edge limiting should sit in front when running multiple replicas.
type Limiter struct {
	max int
	win time.Duration

	mu     sync.Mutex
	counts map[string]window
	lastGC time.Time
}

type window struct {
	n     int
	until time.Time
}

// NewLimiter returns a Limiter allowing max requests per minute per key.
// A max <= 0 disables limiting.
func NewLimiter(max int) *Limiter {
	return &Limiter{
		max:    max,
		win:    time.Minute,
		counts: map[string]window{},
		lastGC: time.Now(),
	}
}

// Allow reports whether key may proceed and returns Retry-After seconds when denied.
func (l *Limiter) Allow(key string) (bool, int) {
	if l == nil || l.max <= 0 {
		return true, 0
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastGC) > l.win {
		for k, w := range l.counts {
			if !now.Before(w.until) {
				delete(l.counts, k)
			}
		}
		l.lastGC = now
	}
	w, ok := l.counts[key]
	if !ok || !now.Before(w.until) {
		l.counts[key] = window{n: 1, until: now.Add(l.win)}
		return true, 0
	}
	if w.n >= l.max {
		retry := int(time.Until(w.until).Seconds()) + 1
		if retry < 1 {
			retry = 1
		}
		return false, retry
	}
	w.n++
	l.counts[key] = w
	return true, 0
}
