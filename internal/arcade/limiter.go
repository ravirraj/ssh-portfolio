package arcade

import "sync"

const DefaultMaxActiveGames = 3

// Limiter bounds the number of simultaneous active arcade sessions across the SSH server.
type Limiter struct {
	mu     sync.Mutex
	max    int
	active int
}

// NewLimiter constructs an arcade admission limiter with the given cap.
func NewLimiter(maxActive int) *Limiter {
	if maxActive < 1 {
		maxActive = DefaultMaxActiveGames
	}
	return &Limiter{max: maxActive}
}

// Acquire reserves one active game slot and returns an idempotent release function.
func (l *Limiter) Acquire() (func(), bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.active >= l.max {
		return nil, false
	}
	l.active++
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			if l.active > 0 {
				l.active--
			}
			l.mu.Unlock()
		})
	}, true
}

// Active returns the current number of active arcade sessions.
func (l *Limiter) Active() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.active
}

// Max returns the configured maximum simultaneous active games.
func (l *Limiter) Max() int {
	return l.max
}

// SessionGuard tracks one SSH session's arcade slot so it can be released safely
// from either TUI exit or SSH session context cancellation.
type SessionGuard struct {
	limiter *Limiter
	mu      sync.Mutex
	release func()
}

// NewSessionGuard creates a guard bound to limiter (nil-safe).
func NewSessionGuard(limiter *Limiter) *SessionGuard {
	return &SessionGuard{limiter: limiter}
}

// Acquire reserves a slot if not already held.
func (g *SessionGuard) Acquire() bool {
	if g == nil || g.limiter == nil {
		return true
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.release != nil {
		return true
	}
	rel, ok := g.limiter.Acquire()
	if !ok {
		return false
	}
	g.release = rel
	return true
}

// Release frees the held slot idempotently.
func (g *SessionGuard) Release() {
	if g == nil {
		return
	}
	g.mu.Lock()
	rel := g.release
	g.release = nil
	g.mu.Unlock()
	if rel != nil {
		rel()
	}
}
