package api

import (
	"crypto/sha256"
	"sync"
	"time"
)

const (
	maxAttempts   = 10
	attemptWindow = 15 * time.Minute
)

type attempts struct {
	count int
	until time.Time
}

// Riboja nesėkmingus slaptažodžio spėjimus.
// ponytail: laikoma atmintyje - perkrovus išsivalo ir netinka keliems serverio
// egzemplioriams; jei jų prireiks, perkelti į DB.
type limiter struct {
	mu   sync.Mutex
	seen map[[32]byte]attempts
}

func newLimiter() *limiter {
	return &limiter{seen: map[[32]byte]attempts{}}
}

func limiterKey(username, ip string) [32]byte {
	return sha256.Sum256([]byte(username + "\x00" + ip))
}

// Bandymas įskaitomas prieš tikrinant slaptažodį, kad lygiagrečios užklausos
// neapeitų ribos. Grąžina, kiek laukti (0 - bandyti galima).
func (l *limiter) take(key [32]byte, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.seen) > 1000 {
		for k, a := range l.seen {
			if !now.Before(a.until) {
				delete(l.seen, k)
			}
		}
	}
	a := l.seen[key]
	if !now.Before(a.until) {
		a = attempts{until: now.Add(attemptWindow)}
	}
	if a.count >= maxAttempts {
		return a.until.Sub(now)
	}
	a.count++
	l.seen[key] = a
	return 0
}

func (l *limiter) reset(key [32]byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.seen, key)
}
