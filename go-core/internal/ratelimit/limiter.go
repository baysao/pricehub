// Package ratelimit is the quota middleware: one counted path (Limiter.take),
// one period source (PeriodStart), limits read from plan_versions only.
package ratelimit

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/apikeys"
	"pricehub/core/internal/httpx"
)

// Plan is the validated rate-limit config of one subscription. GRAFT 4: a
// non-positive limit or window is rejected here, at construction, so a bad
// plan_versions row becomes an error (→ 500 internal) instead of traffic that
// is never throttled.
type Plan struct {
	Requests int
	Window   time.Duration
}

func NewPlan(requests, windowSeconds int) (Plan, error) {
	if requests <= 0 || windowSeconds <= 0 {
		return Plan{}, fmt.Errorf("ratelimit: plan limits must be positive (requests=%d window_seconds=%d)", requests, windowSeconds)
	}
	return Plan{Requests: requests, Window: time.Duration(windowSeconds) * time.Second}, nil
}

// PlanSource resolves a workspace's current plan limits. Nothing in this
// package hardcodes a cap: every number comes from plan_versions.
type PlanSource interface {
	PlanFor(ctx context.Context, workspaceID string) (Plan, error)
}

// UsageSink is the durable counter. *usage.Counter satisfies it structurally
// (Increment + Calls); ratelimit never imports usage, and usage never imports
// ratelimit.
type UsageSink interface {
	Increment(ctx context.Context, keyID string, periodStart time.Time) error
	Calls(ctx context.Context, keyID string, periodStart time.Time) (int64, error)
}

// PeriodStart is the ONE period source: the window containing at, UTC-truncated
// to the window. The same value feeds the in-memory bucket key, the
// X-RateLimit-Reset header and the durable period_start column, so they can
// never drift apart.
func PeriodStart(at time.Time, window time.Duration) time.Time {
	return at.UTC().Truncate(window)
}

// Decision is the outcome of one counted request.
type Decision struct {
	Limit     int
	Remaining int
	ResetAt   time.Time // window end = PeriodStart + window
	Allowed   bool
}

// state is one (key, window) bucket. admits = durable calls at window open
// plus every request this process has admitted in the window.
type state struct {
	seeded bool
	admits int
}

// Limiter counts requests against the key's current window.
type Limiter struct {
	mu     sync.Mutex
	bucket map[string]map[time.Time]*state

	plans PlanSource
	sink  UsageSink
	now   func() time.Time
}

func New(plans PlanSource, sink UsageSink) *Limiter {
	return &Limiter{
		bucket: make(map[string]map[time.Time]*state),
		plans:  plans,
		sink:   sink,
		now:    time.Now,
	}
}

// take counts one request. It is the only caller of UsageSink.Increment, so
// every request path increments exactly once (LEARNINGS L-012: one counted
// path). On window rollover it seeds admits from the durable count first: a
// restart cannot re-open a spent cap.
func (l *Limiter) take(ctx context.Context, keyID string, plan Plan) (Decision, error) {
	period := PeriodStart(l.now(), plan.Window)
	resetAt := period.Add(plan.Window)

	l.mu.Lock()
	buckets := l.bucket[keyID]
	if buckets == nil {
		buckets = make(map[time.Time]*state)
		l.bucket[keyID] = buckets
	}
	st := buckets[period]
	if st == nil {
		st = &state{}
		buckets[period] = st
	}
	seedNeeded := !st.seeded
	if seedNeeded {
		st.seeded = true // claim; the durable read happens outside the lock
	}
	l.mu.Unlock()

	if seedNeeded {
		calls, err := l.sink.Calls(ctx, keyID, period)
		if err != nil {
			l.mu.Lock()
			st.seeded = false // let the next request retry the seed
			l.mu.Unlock()
			return Decision{}, fmt.Errorf("ratelimit seed %s: %w", keyID, err)
		}
		l.mu.Lock()
		st.admits += int(calls) // additive: local increments that raced in are kept
		l.mu.Unlock()
	}

	l.mu.Lock()
	if st.admits >= plan.Requests {
		l.mu.Unlock()
		return Decision{Limit: plan.Requests, Remaining: 0, ResetAt: resetAt, Allowed: false}, nil
	}
	st.admits++
	remaining := plan.Requests - st.admits
	l.mu.Unlock()

	if err := l.sink.Increment(ctx, keyID, period); err != nil {
		return Decision{}, fmt.Errorf("ratelimit count %s: %w", keyID, err)
	}
	return Decision{Limit: plan.Requests, Remaining: remaining, ResetAt: resetAt, Allowed: true}, nil
}

// Middleware sits INSIDE entitlement (chain: apikeys → entitlement → this →
// handler), so a workspace that entitlement already rejected never reaches
// PlanFor. It stamps the three rate-limit headers on every market-data
// response, pass and 429 alike (CONTRACT.md section 5).
func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		workspaceID := apikeys.APIKeyFrom(req.Context()).WorkspaceID
		if workspaceID == "" {
			httpx.WriteCode(w, req, httpx.CodeUnauthenticated, nil)
			return
		}
		keyID := apikeys.APIKeyFrom(req.Context()).KeyID
		if keyID == "" {
			httpx.WriteCode(w, req, httpx.CodeUnauthenticated, nil)
			return
		}
		plan, err := l.plans.PlanFor(req.Context(), workspaceID)
		if err != nil {
			// Fail closed: no resolvable plan is 500 internal, never a free pass.
			httpx.WriteCode(w, req, httpx.CodeInternal, nil)
			return
		}
		decision, err := l.take(req.Context(), keyID, plan)
		if err != nil {
			httpx.WriteCode(w, req, httpx.CodeInternal, nil)
			return
		}
		setRateHeaders(w.Header(), decision)
		if !decision.Allowed {
			retry := int(math.Ceil(decision.ResetAt.Sub(l.now()).Seconds()))
			if retry < 1 {
				retry = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(retry))
			httpx.WriteCode(w, req, httpx.CodeRateLimited, nil)
			return
		}
		next.ServeHTTP(w, req)
	})
}

// setRateHeaders stamps the section-5 trio; called for pass and 429 alike.
func setRateHeaders(h http.Header, d Decision) {
	h.Set("X-RateLimit-Limit", strconv.Itoa(d.Limit))
	h.Set("X-RateLimit-Remaining", strconv.Itoa(d.Remaining))
	h.Set("X-RateLimit-Reset", strconv.FormatInt(d.ResetAt.Unix(), 10))
}

// planSQL reads the workspace's current limits from plan_versions, joined
// through its subscription. A workspace with no subscription row is an error
// (entitlement, which runs outer, is what handles that case).
const planSQL = `
	SELECT pv.rate_limit_requests, pv.rate_limit_window_seconds
	FROM subscriptions s
	JOIN plan_versions pv ON pv.id = s.plan_version_id
	WHERE s.workspace_id = $1`

type dbPlans struct {
	pool *pgxpool.Pool
}

func NewDBPlans(pool *pgxpool.Pool) PlanSource {
	return dbPlans{pool: pool}
}

func (d dbPlans) PlanFor(ctx context.Context, workspaceID string) (Plan, error) {
	var requests, windowSeconds int
	if err := d.pool.QueryRow(ctx, planSQL, workspaceID).Scan(&requests, &windowSeconds); err != nil {
		return Plan{}, fmt.Errorf("ratelimit plan for %s: %w", workspaceID, err)
	}
	return NewPlan(requests, windowSeconds)
}
