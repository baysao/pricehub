package ratelimit

// Quota tests (AC-5, AC-7 plan-resolution half) against the test Postgres
// (gated on TEST_POSTGRES_DSN). Migrations 0001-0007 applied here; data is
// truncated at fixture start (L-012). The clock seam is injected so tests
// never sleep (L-015) and Retry-After stays deterministic.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/apikeys"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/tenancy"
)

// fakeSink stands in for the durable counter: it records increments per
// (key, period) and reports them back as the durable count. No import of
// package usage here (L-012: ratelimit never imports usage).
type fakeSink struct {
	mu         sync.Mutex
	counts     map[string]int64
	increments int
	seedErr    error
	incErr     error
}

var _ UsageSink = (*fakeSink)(nil)

func newFakeSink() *fakeSink {
	return &fakeSink{counts: make(map[string]int64)}
}

func sinkKey(keyID string, period time.Time) string {
	return keyID + "|" + strconv.FormatInt(period.Unix(), 10)
}

func (f *fakeSink) Increment(_ context.Context, keyID string, periodStart time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.incErr != nil {
		return f.incErr
	}
	f.counts[sinkKey(keyID, periodStart)]++
	f.increments++
	return nil
}

func (f *fakeSink) Calls(_ context.Context, keyID string, periodStart time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seedErr != nil {
		return 0, f.seedErr
	}
	return f.counts[sinkKey(keyID, periodStart)], nil
}

type fakePlans struct {
	plans map[string]Plan
}

func (f *fakePlans) PlanFor(_ context.Context, workspaceID string) (Plan, error) {
	if p, ok := f.plans[workspaceID]; ok {
		return p, nil
	}
	return Plan{}, errors.New("ratelimit: no plan for " + workspaceID)
}

func fixture(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; needs the test Postgres (kiri ph-test-pg)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	for _, f := range []string{
		"../../migrations/0001_users_sessions.up.sql",
		"../../migrations/0002_tenancy.up.sql",
		"../../migrations/0003_api_keys_events.up.sql",
		"../../migrations/0004_billing.up.sql",
		"../../migrations/0005_billing_admin.up.sql",
		"../../migrations/0006_routes.up.sql",
		"../../migrations/0007_usage_counters.up.sql",
	} {
		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil && !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
	resetData(t, ctx, pool)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		resetData(t, ctx, pool)
		pool.Close()
	})
	return pool
}

func resetData(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var list string
	err := pool.QueryRow(ctx, `
		SELECT string_agg(format('%I.%I', 'public', tablename), ',' ORDER BY tablename)
		FROM pg_tables
		WHERE schemaname = 'public'
		  AND tablename NOT IN ('plans', 'plan_versions')`).Scan(&list)
	if err != nil || list == "" {
		t.Fatalf("list tables: %v (list=%q)", err, list)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE TABLE "+list+" CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

func provision(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tag string) (workspaceID, projectID, fullKey string) {
	t.Helper()
	tag = strings.ReplaceAll(tag, "/", "-")
	var userID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (google_sub, email, email_verified) VALUES ($1, $2, true) RETURNING id`,
		"sub-"+tag, tag+"@congty.vn").Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	ws, pr, created, err := tenancy.NewTenantStore(pool).ProvisionSignup(ctx, userID, tag+"@congty.vn")
	if err != nil || !created {
		t.Fatalf("provision: created=%v err=%v", created, err)
	}
	full, _, err := apikeys.NewKeyStore(pool).Create(ctx, pr.ID, ws.ID, "k-"+tag)
	if err != nil {
		t.Fatalf("create key: %v", err)
	}
	return ws.ID, pr.ID, full
}

// ensurePlanVersion creates (or re-asserts) a one-version plan with the given
// limits. The ON CONFLICT update also heals a row a fault test left at 0.
func ensurePlanVersion(t *testing.T, ctx context.Context, pool *pgxpool.Pool, code string, requests, windowSeconds int) (planID, pvID string) {
	t.Helper()
	if _, err := pool.Exec(ctx,
		`INSERT INTO plans (code) VALUES ($1) ON CONFLICT (code) DO NOTHING`, code); err != nil {
		t.Fatalf("ensure plan %s: %v", code, err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO plan_versions (plan_id, version, amount_minor, currency,
		                           rate_limit_requests, rate_limit_window_seconds)
		SELECT p.id, 1, 750000, 'VND', $2, $3
		FROM plans p WHERE p.code = $1
		ON CONFLICT (plan_id, version) DO UPDATE
		   SET rate_limit_requests = EXCLUDED.rate_limit_requests,
		       rate_limit_window_seconds = EXCLUDED.rate_limit_window_seconds`,
		code, requests, windowSeconds); err != nil {
		t.Fatalf("ensure plan version %s: %v", code, err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT p.id, pv.id FROM plans p JOIN plan_versions pv ON pv.plan_id = p.id
		WHERE p.code = $1 AND pv.version = 1`, code).Scan(&planID, &pvID); err != nil {
		t.Fatalf("select plan version %s: %v", code, err)
	}
	return planID, pvID
}

func seedSubscription(t *testing.T, ctx context.Context, pool *pgxpool.Pool, workspaceID, planID, pvID, status string, periodEnd *time.Time) {
	t.Helper()
	if _, err := pool.Exec(ctx, `
		INSERT INTO subscriptions (workspace_id, plan_id, plan_version_id, status, current_period_end)
		VALUES ($1, $2, $3, $4, $5)`, workspaceID, planID, pvID, status, periodEnd); err != nil {
		t.Fatalf("seed subscription: %v", err)
	}
}

// errCode pulls the single section-3 code out of a failure envelope.
func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var env struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v body=%s", err, rec.Body.String())
	}
	if len(env.Errors) != 1 {
		t.Fatalf("want exactly 1 error, got %d body=%s", len(env.Errors), rec.Body.String())
	}
	return env.Errors[0].Code
}

func TestPeriodStartIsTheOnePeriodSource(t *testing.T) {
	in := time.Date(2026, 3, 1, 10, 37, 23, 123456789, time.FixedZone("UTC+7", 7*3600))
	got := PeriodStart(in, time.Hour)
	want := time.Date(2026, 3, 1, 3, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("hour window: got %v, want %v", got, want)
	}
	if got.Location() != time.UTC {
		t.Fatalf("period must be UTC, got %v", got.Location())
	}
	if got := PeriodStart(in, 30*time.Minute); !got.Equal(time.Date(2026, 3, 1, 3, 30, 0, 0, time.UTC)) {
		t.Fatalf("30m window: got %v", got)
	}
	if got := PeriodStart(time.Date(2026, 3, 1, 15, 0, 0, 0, time.UTC), 24*time.Hour); !got.Equal(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("24h window: got %v", got)
	}
}

func TestNewPlanRejectsNonPositive(t *testing.T) {
	for _, tc := range []struct{ requests, window int }{
		{0, 3600}, {-5, 3600}, {5, 0}, {5, -60}, {0, 0},
	} {
		if _, err := NewPlan(tc.requests, tc.window); err == nil {
			t.Errorf("NewPlan(%d, %d): want error, got nil (never an unthrottled plan)", tc.requests, tc.window)
		}
	}
	p, err := NewPlan(5, 3600)
	if err != nil {
		t.Fatalf("NewPlan(5, 3600): %v", err)
	}
	if p.Requests != 5 || p.Window != time.Hour {
		t.Fatalf("NewPlan(5, 3600) = %+v (want Requests=5 Window=1h)", p)
	}
}

func TestTakeCountsOnceAndRollsOver(t *testing.T) {
	sink := newFakeSink()
	l := New(&fakePlans{}, sink)
	fixed := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	l.now = func() time.Time { return fixed }
	ctx := context.Background()
	plan := Plan{Requests: 5, Window: time.Hour}
	wantReset := time.Date(2026, 3, 1, 11, 0, 0, 0, time.UTC)

	for i := 0; i < 5; i++ {
		d, err := l.take(ctx, "key1", plan)
		if err != nil {
			t.Fatalf("take %d: %v", i+1, err)
		}
		if !d.Allowed || d.Limit != 5 || d.Remaining != 4-i || !d.ResetAt.Equal(wantReset) {
			t.Fatalf("take %d: %+v (want allowed, remaining=%d, reset=%v)", i+1, d, 4-i, wantReset)
		}
	}
	d, err := l.take(ctx, "key1", plan)
	if err != nil {
		t.Fatalf("6th take: %v", err)
	}
	if d.Allowed || d.Remaining != 0 {
		t.Fatalf("6th take: %+v (want denied, remaining 0)", d)
	}
	if sink.increments != 5 {
		t.Fatalf("increments=%d, want 5 (a denied request must not increment)", sink.increments)
	}
	if n := sink.counts[sinkKey("key1", wantReset.Add(-time.Hour))]; n != 5 {
		t.Fatalf("durable count for the window = %d, want 5", n)
	}

	// Rollover: one hour later is a fresh period (PeriodStart is the only
	// period arithmetic in the package).
	l.now = func() time.Time { return fixed.Add(time.Hour) }
	d, err = l.take(ctx, "key1", plan)
	if err != nil || !d.Allowed || d.Remaining != 4 {
		t.Fatalf("post-rollover take: d=%+v err=%v (want allowed, remaining 4)", d, err)
	}
}

func TestTakeSeedsFromDurableCount(t *testing.T) {
	fixed := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	period := PeriodStart(fixed, time.Hour)
	plan := Plan{Requests: 5, Window: time.Hour}
	ctx := context.Background()

	// A window already 4 calls deep (another process's durable count): the
	// next request is admitted and becomes the 5th, then the cap closes.
	sink := newFakeSink()
	sink.counts[sinkKey("key2", period)] = 4
	l := New(&fakePlans{}, sink)
	l.now = func() time.Time { return fixed }
	d, err := l.take(ctx, "key2", plan)
	if err != nil || !d.Allowed || d.Remaining != 0 {
		t.Fatalf("seeded take: d=%+v err=%v (want allowed, remaining 0)", d, err)
	}
	if d2, err := l.take(ctx, "key2", plan); err != nil || d2.Allowed {
		t.Fatalf("second take after seed: d=%+v err=%v (want denied)", d2, err)
	}
	if sink.increments != 1 {
		t.Fatalf("increments=%d, want 1 (only the admitted request counted)", sink.increments)
	}

	// A fully spent durable window (restart): nothing admitted, nothing counted.
	sink2 := newFakeSink()
	sink2.counts[sinkKey("key3", period)] = 5
	l2 := New(&fakePlans{}, sink2)
	l2.now = func() time.Time { return fixed }
	if d, err := l2.take(ctx, "key3", plan); err != nil || d.Allowed {
		t.Fatalf("spent window after restart: d=%+v err=%v (want denied)", d, err)
	}
	if sink2.increments != 0 {
		t.Fatalf("increments=%d, want 0 on a spent window", sink2.increments)
	}
}

func TestTakeSeedFaultFailsClosedAndRetries(t *testing.T) {
	sink := newFakeSink()
	sink.seedErr = errors.New("connection refused")
	l := New(&fakePlans{}, sink)
	fixed := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	l.now = func() time.Time { return fixed }

	if _, err := l.take(context.Background(), "key4", Plan{Requests: 5, Window: time.Hour}); err == nil {
		t.Fatal("take with seed fault: want error, got nil (never admit unseeded)")
	} else {
		t.Logf("L-011 ratelimit seed fault: take error = %v", err)
	}

	// The seed claim was released, so the same window works after recovery.
	sink.seedErr = nil
	d, err := l.take(context.Background(), "key4", Plan{Requests: 5, Window: time.Hour})
	if err != nil || !d.Allowed {
		t.Fatalf("take after seed recovery: d=%+v err=%v (want allowed)", d, err)
	}
}

func TestPlanForResolvesSubscriptionLimits(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	ws, _, _ := provision(t, ctx, pool, "rl-planfor")
	planID, pvID := ensurePlanVersion(t, ctx, pool, "ac5-planfor", 5, 3600)
	seedSubscription(t, ctx, pool, ws, planID, pvID, "active", nil)

	src := NewDBPlans(pool)
	p, err := src.PlanFor(ctx, ws)
	if err != nil {
		t.Fatalf("PlanFor: %v", err)
	}
	if p.Requests != 5 || p.Window != time.Hour {
		t.Fatalf("PlanFor = %+v (want Requests=5 Window=1h)", p)
	}
	t.Logf("AC-7 plan resolution: requests=%d window=%s", p.Requests, p.Window)

	// No subscription row -> error (the outer entitlement layer owns that case;
	// here it must never resolve to some default cap).
	wsNoSub, _, _ := provision(t, ctx, pool, "rl-planfor-nosub")
	if _, err := src.PlanFor(ctx, wsNoSub); err == nil {
		t.Fatal("PlanFor without subscription: want error, got nil")
	} else {
		t.Logf("PlanFor without subscription: %v", err)
	}

	// GRAFT 4: a non-positive row errors at construction, never a free pass.
	if _, err := pool.Exec(ctx,
		`UPDATE plan_versions SET rate_limit_requests = 0 WHERE id = $1`, pvID); err != nil {
		t.Fatalf("poison plan row: %v", err)
	}
	if _, err := src.PlanFor(ctx, ws); err == nil {
		t.Fatal("PlanFor(requests=0): want error, got nil")
	} else {
		t.Logf("GRAFT-4 PlanFor(requests=0): %v", err)
	}
	// Heal (self-healing seed; the ON CONFLICT update restores the limits).
	ensurePlanVersion(t, ctx, pool, "ac5-planfor", 5, 3600)
	if p, err := src.PlanFor(ctx, ws); err != nil || p.Requests != 5 {
		t.Fatalf("after heal: p=%+v err=%v (want 5)", p, err)
	}
}

func TestMiddlewareAC5(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	keys := apikeys.NewKeyStore(pool)
	ws, _, full := provision(t, ctx, pool, "rl-ac5")
	planID, pvID := ensurePlanVersion(t, ctx, pool, "ac5-limit", 5, 3600)
	seedSubscription(t, ctx, pool, ws, planID, pvID, "active", nil)

	sink := newFakeSink()
	l := New(NewDBPlans(pool), sink)
	fixed := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	l.now = func() time.Time { return fixed }

	marker := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"served": true})
	})
	h := apikeys.RequireAPIKey(keys)(l.Middleware(marker))
	call := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/quotes", nil)
		req.Header.Set("Authorization", "Bearer "+full)
		h.ServeHTTP(rec, req)
		return rec
	}

	wantReset := strconv.FormatInt(time.Date(2026, 3, 1, 11, 0, 0, 0, time.UTC).Unix(), 10)
	for i := 0; i < 5; i++ {
		rec := call()
		if rec.Code != http.StatusOK {
			t.Fatalf("call %d: status=%d body=%s", i+1, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("X-RateLimit-Limit"); got != "5" {
			t.Errorf("call %d: X-RateLimit-Limit = %q, want 5", i+1, got)
		}
		if got, want := rec.Header().Get("X-RateLimit-Remaining"), strconv.Itoa(4-i); got != want {
			t.Errorf("call %d: X-RateLimit-Remaining = %q, want %q", i+1, got, want)
		}
		if got := rec.Header().Get("X-RateLimit-Reset"); got != wantReset {
			t.Errorf("call %d: X-RateLimit-Reset = %q, want %q", i+1, got, wantReset)
		}
	}

	// 6th call: 429 rate_limited with Retry-After and the full header trio.
	rec := call()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("6th call: status=%d body=%s (want 429)", rec.Code, rec.Body.String())
	}
	if code := errCode(t, rec); code != httpx.CodeRateLimited {
		t.Fatalf("6th call: code=%s, want %s", code, httpx.CodeRateLimited)
	}
	if got := rec.Header().Get("Retry-After"); got != "1800" {
		t.Errorf("6th call: Retry-After = %q, want 1800 (11:00Z - 10:30Z)", got)
	}
	if got := rec.Header().Get("X-RateLimit-Limit"); got != "5" {
		t.Errorf("6th call: X-RateLimit-Limit = %q, want 5", got)
	}
	if got := rec.Header().Get("X-RateLimit-Remaining"); got != "0" {
		t.Errorf("6th call: X-RateLimit-Remaining = %q, want 0", got)
	}
	if got := rec.Header().Get("X-RateLimit-Reset"); got != wantReset {
		t.Errorf("6th call: X-RateLimit-Reset = %q, want %q", got, wantReset)
	}
	t.Logf("AC-5 429: status=%d code=%s Retry-After=%s Limit=%s Remaining=%s Reset=%s",
		rec.Code, errCode(t, rec), rec.Header().Get("Retry-After"),
		rec.Header().Get("X-RateLimit-Limit"), rec.Header().Get("X-RateLimit-Remaining"),
		rec.Header().Get("X-RateLimit-Reset"))

	// Restart: a fresh Limiter seeds from the durable count and the cap
	// stays closed; the durable count does not grow past the admits.
	l2 := New(NewDBPlans(pool), sink)
	l2.now = func() time.Time { return fixed }
	h2 := apikeys.RequireAPIKey(keys)(l2.Middleware(marker))
	rec2 := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/quotes", nil)
	req.Header.Set("Authorization", "Bearer "+full)
	h2.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("restart call: status=%d body=%s (want 429 from durable seed)", rec2.Code, rec2.Body.String())
	}
	if sink.increments != 5 {
		t.Fatalf("durable increments=%d after restart, want still 5", sink.increments)
	}
	t.Logf("AC-5 restart: status=%d code=%s durable increments=%d", rec2.Code, errCode(t, rec2), sink.increments)
}

func TestMiddlewarePlanFaultsFailClosed(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	keys := apikeys.NewKeyStore(pool)
	sink := newFakeSink()
	l := New(NewDBPlans(pool), sink)
	fixed := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	l.now = func() time.Time { return fixed }
	marker := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"served": true})
	})
	h := apikeys.RequireAPIKey(keys)(l.Middleware(marker))
	call := func(full string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/quotes", nil)
		req.Header.Set("Authorization", "Bearer "+full)
		h.ServeHTTP(rec, req)
		return rec
	}

	// No subscription row: PlanFor errors -> 500 internal. In the real chain
	// entitlement stops this first (outer); here it proves the limiter never
	// resolves a missing plan into a free pass (L-011).
	_, _, fullNoSub := provision(t, ctx, pool, "rl-fault-nosub")
	rec := call(fullNoSub)
	if rec.Code != http.StatusInternalServerError || errCode(t, rec) != httpx.CodeInternal {
		t.Fatalf("no subscription: status=%d code=%s body=%s (want 500 internal)",
			rec.Code, errCode(t, rec), rec.Body.String())
	}
	t.Logf("L-011 plan fault (no subscription): status=%d code=%s body=%s",
		rec.Code, errCode(t, rec), rec.Body.String())

	ws, _, full := provision(t, ctx, pool, "rl-fault-live")
	planID, pvID := ensurePlanVersion(t, ctx, pool, "ac5-faults", 5, 3600)
	seedSubscription(t, ctx, pool, ws, planID, pvID, "active", nil)

	// plan_versions vanishes -> 500 internal, never a 429 or a 200.
	if _, err := pool.Exec(ctx, `ALTER TABLE plan_versions RENAME TO plan_versions_fault`); err != nil {
		t.Fatalf("rename plan_versions: %v", err)
	}
	restore := func() {
		_, _ = pool.Exec(context.Background(), `ALTER TABLE plan_versions_fault RENAME TO plan_versions`)
	}
	t.Cleanup(restore)
	rec = call(full)
	if rec.Code != http.StatusInternalServerError || errCode(t, rec) != httpx.CodeInternal {
		t.Fatalf("plan_versions fault: status=%d code=%s body=%s (want 500 internal)",
			rec.Code, errCode(t, rec), rec.Body.String())
	}
	t.Logf("L-011 plan fault (plan_versions renamed): status=%d code=%s body=%s",
		rec.Code, errCode(t, rec), rec.Body.String())
	restore()
	if rec := call(full); rec.Code != http.StatusOK {
		t.Fatalf("after restore: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// GRAFT 4 end to end: requests=0 becomes 500, never unthrottled traffic.
	if _, err := pool.Exec(ctx,
		`UPDATE plan_versions SET rate_limit_requests = 0 WHERE id = $1`, pvID); err != nil {
		t.Fatalf("poison plan row: %v", err)
	}
	rec = call(full)
	if rec.Code != http.StatusInternalServerError || errCode(t, rec) != httpx.CodeInternal {
		t.Fatalf("requests=0: status=%d code=%s body=%s (want 500 internal)",
			rec.Code, errCode(t, rec), rec.Body.String())
	}
	t.Logf("GRAFT-4 middleware (requests=0): status=%d code=%s body=%s",
		rec.Code, errCode(t, rec), rec.Body.String())
	ensurePlanVersion(t, ctx, pool, "ac5-faults", 5, 3600)
	if rec := call(full); rec.Code != http.StatusOK {
		t.Fatalf("after heal: status=%d body=%s", rec.Code, rec.Body.String())
	}
}
