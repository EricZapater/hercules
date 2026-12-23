package form

import (
	"sync"
	"time"
)

const (
	DefaultRateLimitMax        = 10
	DefaultRateLimitWindow     = time.Hour
	defaultRateLimitMaxEntries = 50000
	defaultRateLimitGCInterval = time.Minute
)

// IPRateLimiter controla el límit d'enviaments per finestra lliscant per (clau, IP) amb memòria acotada.
type IPRateLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	now    func() time.Time
	lastGC time.Time
	hits   map[string][]time.Time
}

func NewIPRateLimiter(maxHits int, window time.Duration) *IPRateLimiter {
	if maxHits <= 0 {
		maxHits = DefaultRateLimitMax
	}
	if window <= 0 {
		window = DefaultRateLimitWindow
	}
	return &IPRateLimiter{
		max:    maxHits,
		window: window,
		now:    time.Now,
		lastGC: time.Now(),
		hits:   make(map[string][]time.Time),
	}
}

func (l *IPRateLimiter) Allow(formID, ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	key := formID + "|" + ip
	now := l.now()
	cutoff := now.Add(-l.window)

	if len(l.hits) >= defaultRateLimitMaxEntries || (len(l.hits) > 5000 && now.Sub(l.lastGC) >= defaultRateLimitGCInterval) {
		for k, list := range l.hits {
			if len(list) == 0 || !list[len(list)-1].After(cutoff) {
				delete(l.hits, k)
			}
		}
		if len(l.hits) >= defaultRateLimitMaxEntries {
			l.hits = make(map[string][]time.Time)
		}
		l.lastGC = now
	}

	existing := l.hits[key]
	kept := existing[:0]
	for _, ts := range existing {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}

	if len(kept) >= l.max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}
