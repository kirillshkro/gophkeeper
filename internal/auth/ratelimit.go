package auth

import (
	"sync"
	"time"
)

// defaultMaxAttempts is the number of failed Verify attempts that may be made
// per login within the rate-limit window before the login is blocked.
const defaultMaxAttempts = 5

// defaultRateLimitWindow is the sliding window in which failed attempts are
// counted.
const defaultRateLimitWindow = 15 * time.Minute

// rateLimiter counts failed login attempts per login and blocks the login
// once the limit is reached within the window.
//
// It is safe for concurrent use.
type rateLimiter struct {
	mu          sync.Mutex
	maxAttempts int
	window      time.Duration
	now         func() time.Time
	entries     map[string]*entry
}

// entry holds the timestamps of the failed attempts of one login.
type entry struct {
	attempts []time.Time
}

// newRateLimiter returns a rate limiter with the given limits and clock.
func newRateLimiter(maxAttempts int, window time.Duration, now func() time.Time) *rateLimiter {
	return &rateLimiter{
		maxAttempts: maxAttempts,
		window:      window,
		now:         now,
		entries:     make(map[string]*entry),
	}
}

// check reports whether the login is blocked: it returns ErrTooManyAttempts
// when the number of failed attempts within the window already reached the
// limit, otherwise nil.
func (l *rateLimiter) check(login string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[login]
	if !ok {
		return nil
	}
	e.prune(l.now(), l.window)
	if len(e.attempts) == 0 {
		delete(l.entries, login)
		return nil
	}
	if len(e.attempts) >= l.maxAttempts {
		return ErrTooManyAttempts
	}
	return nil
}

// recordFailure records a failed attempt for the login.
func (l *rateLimiter) recordFailure(login string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[login]
	if !ok {
		e = &entry{}
		l.entries[login] = e
	}
	e.attempts = append(e.attempts, l.now())
}

// reset clears the failed-attempt counter for the login.
func (l *rateLimiter) reset(login string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, login)
}

// prune keeps only the attempts within the window ending at now.
func (e *entry) prune(now time.Time, window time.Duration) {
	cutoff := now.Add(-window)
	kept := e.attempts[:0]
	for _, a := range e.attempts {
		if a.After(cutoff) {
			kept = append(kept, a)
		}
	}
	e.attempts = kept
}
