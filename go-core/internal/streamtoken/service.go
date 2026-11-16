// Package streamtoken mints and validates short-lived single-use SSE stream
// tokens (CONTRACT.md section 6): POST /v1/stream-token (session-authenticated)
// returns a token; GET /v1/stream consumes it once. The registry is in-process
// RAM by design: tokens die with the process, which bounds their blast radius
// and matches the quote cache's "no persistence" storage invariant. Fixed
// defaults from section 6: TTL 300s, single-use, max 5 concurrent sessions
// per workspace.
package streamtoken

import (
	"crypto/rand"
	"errors"
	"sync"
	"time"
)

// Defaults fixed by CONTRACT.md section 6.
const (
	DefaultTTL         = 300 * time.Second
	DefaultMaxSessions = 5
	tokenPrefix        = "st_"
)

var (
	// ErrSpent means the token was already consumed (invalid_parameter per 6).
	ErrSpent = errors.New("stream token already used")
	// ErrExpired means the token's TTL elapsed (invalid_parameter per 6).
	ErrExpired = errors.New("stream token expired")
	// ErrOverCap means the workspace already runs max sessions (forbidden per 6).
	ErrOverCap = errors.New("workspace stream session cap reached")
)

// Registry maps tokens to their mint-time facts and counts live sessions per
// workspace. Consume burns a token exactly once; sessions are counted by the
// SSE handler calling Admit/Release around the stream lifetime.
type Registry struct {
	mu      sync.Mutex
	tokens  map[string]entry
	maxTTL  time.Duration
	maxSess int
	now     func() time.Time // injectable for deterministic tests (L-015)

	live map[string]int // workspaceID -> live SSE sessions
}

type entry struct {
	workspaceID string
	expiresAt   time.Time
	spent       bool
}

// New returns a Registry with the section 6 defaults. TTL may not exceed
// maxTTL at mint time; the cap is enforced at Admit.
func New() *Registry {
	return &Registry{
		tokens:  make(map[string]entry),
		maxTTL:  DefaultTTL,
		maxSess: DefaultMaxSessions,
		now:     time.Now,
		live:    make(map[string]int),
	}
}

// alphabet is lowercase alphanumeric with '_' excluded: Resolve splits
// "st_<token>_<keyid>" on the first '_', so the token body must never
// contain one (decision 04-03 D-013).
const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomString(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error()) // unreachable in practice
	}
	out := make([]byte, n)
	for i, v := range b {
		out[i] = alphabet[int(v)%len(alphabet)]
	}
	return string(out)
}

// Mint issues a fresh single-use token bound to the workspace. Returns the
// token, its expiry, and the TTL actually granted.
func (r *Registry) Mint(workspaceID string, ttl time.Duration) (token string, expiresAt time.Time, err error) {
	if ttl <= 0 || ttl > r.maxTTL {
		ttl = r.maxTTL
	}
	tok := tokenPrefix + randomString(32)
	now := r.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tokens[tok] = entry{workspaceID: workspaceID, expiresAt: now.Add(ttl)}
	// Expired entries are swept lazily on mint; spent entries linger one
	// mint cycle so the negative control (reuse) is deterministic.
	for k, e := range r.tokens {
		if now.After(e.expiresAt) {
			delete(r.tokens, k)
		}
	}
	return tok, now.Add(ttl), nil
}

// Consume validates and burns a token atomically: exactly one caller may
// take a token's workspace binding.
func (r *Registry) Consume(token string) (workspaceID string, err error) {
	now := r.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.tokens[token]
	if !ok {
		return "", ErrExpired // unknown == expired from the client's view
	}
	if e.spent {
		return "", ErrSpent
	}
	if now.After(e.expiresAt) {
		delete(r.tokens, token)
		return "", ErrExpired
	}
	e.spent = true
	r.tokens[token] = e
	return e.workspaceID, nil
}

// Admit registers a live SSE session for the workspace, enforcing the
// per-workspace cap. It must be called after Consume and before the first
// event; Release in the stream's deferred cleanup pairs it.
func (r *Registry) Admit(workspaceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.live[workspaceID] >= r.maxSess {
		return ErrOverCap
	}
	r.live[workspaceID]++
	return nil
}

// Release decrements the workspace's live-session count. Safe to call even
// if Admit failed (idempotent downward correction).
func (r *Registry) Release(workspaceID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n := r.live[workspaceID]; n > 0 {
		r.live[workspaceID] = n - 1
	}
}

// LiveSessions exposes the count for tests only.
func (r *Registry) LiveSessions(workspaceID string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.live[workspaceID]
}
