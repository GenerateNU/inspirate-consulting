package resetpassword

import (
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type EmailLimiter struct {
	mu        sync.Mutex
	limiters  map[string]*rate.Limiter
	limit     rate.Limit
	burst     int
	lastSweep time.Time
}

func NewEmailLimiter(limit rate.Limit, burst int) *EmailLimiter {
	return &EmailLimiter{
		limiters:  make(map[string]*rate.Limiter),
		limit:     limit,
		burst:     burst,
		lastSweep: time.Now(),
	}
}

func (l *EmailLimiter) Allow(email string) bool {
	key := strings.ToLower(email)

	l.mu.Lock()
	defer l.mu.Unlock()

	l.sweep()

	limiter, ok := l.limiters[key]
	if !ok {
		limiter = rate.NewLimiter(l.limit, l.burst)
		l.limiters[key] = limiter
	}
	return limiter.Allow()
}

func (l *EmailLimiter) sweep() {
	if time.Since(l.lastSweep) < time.Hour {
		return
	}
	for key, limiter := range l.limiters {
		if limiter.Tokens() >= float64(l.burst) {
			delete(l.limiters, key)
		}
	}
	l.lastSweep = time.Now()
}
