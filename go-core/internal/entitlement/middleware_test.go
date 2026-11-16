package entitlement

// Entitlement decision + middleware tests (AC-4) against the test Postgres
// (gated on TEST_POSTGRES_DSN). Migrations 0001-0007 applied here; data is
// truncated at fixture start so package order never matters (L-012). Clock is
// injected (L-015: tests never sleep).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/apikeys"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/tenancy"
)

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

// seedSubscription attaches the workspace to the seeded flat-monthly plan.
func seedSubscription(t *testing.T, ctx context.Context, pool *pgxpool.Pool, workspaceID, status string, periodEnd *time.Time) {
	t.Helper()
	tag, err := pool.Exec(ctx, `
		INSERT INTO subscriptions (workspace_id, plan_id, plan_version_id, status, current_period_end)
		SELECT $1, p.id, pv.id, $2, $3
		FROM plans p JOIN plan_versions pv ON pv.plan_id = p.id AND pv.version = 1
		WHERE p.code = 'flat-monthly'`, workspaceID, status, periodEnd)
	if err != nil {
		t.Fatalf("seed subscription: %v", err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("seed subscription: flat-monthly plan missing (rows=%d)", tag.RowsAffected())
	}
}

func seedEntitlement(t *testing.T, ctx context.Context, pool *pgxpool.Pool, workspaceID, feedID string) {
	t.Helper()
	if _, err := pool.Exec(ctx,
		`INSERT INTO entitlements (workspace_id, feed_id) VALUES ($1, $2)`, workspaceID, feedID); err != nil {
		t.Fatalf("seed entitlement: %v", err)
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

func TestClassify(t *testing.T) {
	now := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { tt := now.Add(d); return &tt }

	cases := []struct {
		name   string
		status string
		end    *time.Time
		want   Verdict
	}{
		{"active inside window", "active", at(time.Hour), Verdict{Serve: true}},
		{"active at window edge", "active", at(0), Verdict{Serve: true}},
		{"active no window", "active", nil, Verdict{Serve: true}},
		{"active lapsed", "active", at(-time.Second), Verdict{Expired: true}},
		{"trialing inside", "trialing", at(time.Hour), Verdict{Serve: true}},
		{"trialing lapsed", "trialing", at(-time.Minute), Verdict{Expired: true}},
		{"past_due inside", "past_due", at(time.Hour), Verdict{Serve: true}},
		{"past_due in grace 71h", "past_due", at(-71 * time.Hour), Verdict{Serve: true}},
		{"past_due at grace edge 72h", "past_due", at(-72 * time.Hour), Verdict{Serve: true}},
		{"past_due past grace 73h", "past_due", at(-73 * time.Hour), Verdict{Expired: true}},
		{"past_due no window", "past_due", nil, Verdict{Expired: true}},
		{"suspended no grace", "suspended", at(time.Hour), Verdict{Expired: true}},
		{"cancelled no grace", "cancelled", at(time.Hour), Verdict{Expired: true}},
		{"expired no grace", "expired", at(time.Hour), Verdict{Expired: true}},
		{"no subscription row", "", nil, Verdict{Missing: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := classify(tc.status, tc.end, now); got != tc.want {
				t.Errorf("classify(%q, %v) = %+v, want %+v", tc.status, tc.end, got, tc.want)
			}
		})
	}
}

func TestResolverCheck(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	res := NewResolver(pool)
	res.now = func() time.Time { return now }

	// 1) No subscription row -> Missing.
	wsNoSub, _, _ := provision(t, ctx, pool, "ent-nosub")
	v, err := res.Check(ctx, wsNoSub, "feed_exness_mt5_a")
	if err != nil || v != (Verdict{Missing: true}) {
		t.Fatalf("no subscription: v=%+v err=%v (want Missing, nil)", v, err)
	}

	// 2) Live subscription, no grant -> Missing.
	future := now.Add(24 * time.Hour)
	wsNoGrant, _, _ := provision(t, ctx, pool, "ent-nogrant")
	seedSubscription(t, ctx, pool, wsNoGrant, "active", &future)
	v, err = res.Check(ctx, wsNoGrant, "feed_exness_mt5_a")
	if err != nil || v != (Verdict{Missing: true}) {
		t.Fatalf("live sub without grant: v=%+v err=%v (want Missing, nil)", v, err)
	}

	// 3) The '*' grant passes every feed.
	wsAll, _, _ := provision(t, ctx, pool, "ent-star")
	seedSubscription(t, ctx, pool, wsAll, "active", &future)
	seedEntitlement(t, ctx, pool, wsAll, "*")
	for _, feed := range []string{"feed_exness_mt5_a", "feed_icmarkets_rdma", "feed_totally_new"} {
		v, err = res.Check(ctx, wsAll, feed)
		if err != nil || v != (Verdict{Serve: true}) {
			t.Fatalf("'*' grant on %s: v=%+v err=%v (want Serve, nil)", feed, v, err)
		}
	}

	// 4) GRAFT 1: the window anchor is current_period_end. Lapse flips Serve
	// to Expired with the grant still live; restoring the window restores service.
	past := now.Add(-time.Hour)
	if _, err := pool.Exec(ctx,
		`UPDATE subscriptions SET current_period_end = $2 WHERE workspace_id = $1`, wsAll, past); err != nil {
		t.Fatalf("lapse: %v", err)
	}
	v, err = res.Check(ctx, wsAll, "feed_exness_mt5_a")
	if err != nil || v != (Verdict{Expired: true}) {
		t.Fatalf("lapsed window: v=%+v err=%v (want Expired, nil)", v, err)
	}
	if _, err := pool.Exec(ctx,
		`UPDATE subscriptions SET current_period_end = $2 WHERE workspace_id = $1`, wsAll, future); err != nil {
		t.Fatalf("restore window: %v", err)
	}
	v, err = res.Check(ctx, wsAll, "feed_exness_mt5_a")
	if err != nil || v != (Verdict{Serve: true}) {
		t.Fatalf("restored window: v=%+v err=%v (want Serve, nil)", v, err)
	}

	// 5) Revoked grant -> Missing even with a live window.
	if _, err := pool.Exec(ctx,
		`UPDATE entitlements SET revoked_at = now() WHERE workspace_id = $1 AND feed_id = '*'`, wsAll); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	v, err = res.Check(ctx, wsAll, "feed_exness_mt5_a")
	if err != nil || v != (Verdict{Missing: true}) {
		t.Fatalf("revoked grant: v=%+v err=%v (want Missing, nil)", v, err)
	}

	// Wrappers agree with Check.
	if allows, err := res.Allows(ctx, wsNoGrant, "feed_exness_mt5_a"); err != nil || allows {
		t.Fatalf("Allows without grant: allows=%v err=%v (want false, nil)", allows, err)
	}
	if v, err := res.View(ctx, wsNoGrant, "feed_exness_mt5_a"); err != nil || v != (Verdict{Missing: true}) {
		t.Fatalf("View without grant: v=%+v err=%v (want Missing)", v, err)
	}
	// ViewFrom with no map in context falls back to a fresh Check.
	if v, err := res.ViewFrom(ctx, wsNoGrant, "feed_exness_mt5_a"); err != nil || v != (Verdict{Missing: true}) {
		t.Fatalf("ViewFrom fallback: v=%+v err=%v (want Missing)", v, err)
	}
}

func TestResolverFaultFailsClosed(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	res := NewResolver(pool)
	res.now = func() time.Time { return now }

	ws, _, _ := provision(t, ctx, pool, "ent-fault")
	future := now.Add(time.Hour)
	seedSubscription(t, ctx, pool, ws, "active", &future)
	seedEntitlement(t, ctx, pool, ws, "*")
	if v, err := res.Check(ctx, ws, "feed_exness_mt5_a"); err != nil || !v.Serve {
		t.Fatalf("setup Check: v=%+v err=%v (want Serve, nil)", v, err)
	}

	// Real fault (L-011): entitlements disappears. A DB error must surface as
	// an error (caller writes 500 internal), never as a verdict.
	if _, err := pool.Exec(ctx, `ALTER TABLE entitlements RENAME TO entitlements_fault`); err != nil {
		t.Fatalf("rename entitlements: %v", err)
	}
	restoreEnt := func() {
		_, _ = pool.Exec(context.Background(), `ALTER TABLE entitlements_fault RENAME TO entitlements`)
	}
	t.Cleanup(restoreEnt)
	v, err := res.Check(ctx, ws, "feed_exness_mt5_a")
	if err == nil {
		t.Fatalf("Check with entitlements missing: want error, got verdict %+v (a fault must never become a verdict)", v)
	}
	if v != (Verdict{}) {
		t.Fatalf("Check fault verdict: got %+v, want zero value", v)
	}
	t.Logf("L-011 entitlement fault (entitlements renamed): Check error = %v", err)
	if _, err := pool.Exec(ctx, `ALTER TABLE entitlements_fault RENAME TO entitlements`); err != nil {
		t.Fatalf("restore entitlements: %v", err)
	}

	// Second fault: subscriptions disappears.
	if _, err := pool.Exec(ctx, `ALTER TABLE subscriptions RENAME TO subscriptions_fault`); err != nil {
		t.Fatalf("rename subscriptions: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `ALTER TABLE subscriptions_fault RENAME TO subscriptions`)
	})
	v, err = res.Check(ctx, ws, "feed_exness_mt5_a")
	if err == nil {
		t.Fatalf("Check with subscriptions missing: want error, got verdict %+v", v)
	}
	t.Logf("L-011 entitlement fault (subscriptions renamed): Check error = %v", err)
	if _, err := pool.Exec(ctx, `ALTER TABLE subscriptions_fault RENAME TO subscriptions`); err != nil {
		t.Fatalf("restore subscriptions: %v", err)
	}

	// Recovery.
	if v, err := res.Check(ctx, ws, "feed_exness_mt5_a"); err != nil || !v.Serve {
		t.Fatalf("recovery Check: v=%+v err=%v (want Serve, nil)", v, err)
	}
}

func TestMiddlewareChain(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	res := NewResolver(pool)
	res.now = func() time.Time { return now }
	keys := apikeys.NewKeyStore(pool)

	marker := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"served": true})
	})
	serve := func(fullKey, target string) *httptest.ResponseRecorder {
		h := apikeys.RequireAPIKey(keys)(res.Middleware(marker))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		if fullKey != "" {
			req.Header.Set("Authorization", "Bearer "+fullKey)
		}
		h.ServeHTTP(rec, req)
		return rec
	}

	// No credential -> 401 unauthenticated.
	rec := serve("", "/v1/feeds/feed_exness_mt5_a/status")
	if rec.Code != http.StatusUnauthorized || errCode(t, rec) != httpx.CodeUnauthenticated {
		t.Fatalf("no credential: status=%d code=%s body=%s", rec.Code, errCode(t, rec), rec.Body.String())
	}

	// Middleware guards its own context: no API-key value -> 401.
	rec = httptest.NewRecorder()
	res.Middleware(marker).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/feeds/feed_exness_mt5_a/status", nil))
	if rec.Code != http.StatusUnauthorized || errCode(t, rec) != httpx.CodeUnauthenticated {
		t.Fatalf("bare middleware: status=%d code=%s", rec.Code, errCode(t, rec))
	}

	// Live workspace with a '*' grant -> served.
	wsLive, _, fullLive := provision(t, ctx, pool, "ent-live")
	future := now.Add(24 * time.Hour)
	seedSubscription(t, ctx, pool, wsLive, "active", &future)
	seedEntitlement(t, ctx, pool, wsLive, "*")
	rec = serve(fullLive, "/v1/feeds/feed_exness_mt5_a/status")
	if rec.Code != http.StatusOK {
		t.Fatalf("live workspace: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// No subscription row -> 403 entitlement_missing (entitlement is OUTER:
	// PlanFor is never reached, so this can never become a 429 or a 200).
	_, _, fullNoSub := provision(t, ctx, pool, "ent-chain-nosub")
	rec = serve(fullNoSub, "/v1/feeds/feed_exness_mt5_a/status")
	if rec.Code != http.StatusForbidden || errCode(t, rec) != httpx.CodeEntitlementMissing {
		t.Fatalf("no subscription: status=%d code=%s body=%s", rec.Code, errCode(t, rec), rec.Body.String())
	}

	// Lapsed window with a live grant -> 403 entitlement_expired.
	wsLapsed, _, fullLapsed := provision(t, ctx, pool, "ent-chain-lapsed")
	past := now.Add(-time.Hour)
	seedSubscription(t, ctx, pool, wsLapsed, "active", &past)
	seedEntitlement(t, ctx, pool, wsLapsed, "*")
	rec = serve(fullLapsed, "/v1/feeds/feed_exness_mt5_a/status")
	if rec.Code != http.StatusForbidden || errCode(t, rec) != httpx.CodeEntitlementExpired {
		t.Fatalf("lapsed: status=%d code=%s body=%s", rec.Code, errCode(t, rec), rec.Body.String())
	}

	// ?feed_id= selects reject mode on a catalog path.
	wsRevoked, _, fullRevoked := provision(t, ctx, pool, "ent-chain-revoked")
	seedSubscription(t, ctx, pool, wsRevoked, "active", &future)
	seedEntitlement(t, ctx, pool, wsRevoked, "feed_icmarkets_rdma")
	if _, err := pool.Exec(ctx,
		`UPDATE entitlements SET revoked_at = now() WHERE workspace_id = $1 AND feed_id = 'feed_icmarkets_rdma'`, wsRevoked); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	rec = serve(fullRevoked, "/v1/quotes?feed_id=feed_icmarkets_rdma")
	if rec.Code != http.StatusForbidden || errCode(t, rec) != httpx.CodeEntitlementMissing {
		t.Fatalf("query-param reject mode: status=%d code=%s body=%s", rec.Code, errCode(t, rec), rec.Body.String())
	}
	// Without the parameter it is a catalog request: middleware builds the
	// verdict map and passes through. Enforcing the verdicts on that lane is
	// the catalog handler's job (Task 2), asserted here as the contract.
	rec = serve(fullRevoked, "/v1/quotes")
	if rec.Code != http.StatusOK {
		t.Fatalf("catalog lane passes through: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Real fault (L-011): entitlements gone -> 500 internal, never a 403.
	if _, err := pool.Exec(ctx, `ALTER TABLE entitlements RENAME TO entitlements_fault`); err != nil {
		t.Fatalf("rename entitlements: %v", err)
	}
	restore := func() {
		_, _ = pool.Exec(context.Background(), `ALTER TABLE entitlements_fault RENAME TO entitlements`)
	}
	t.Cleanup(restore)
	rec = serve(fullLive, "/v1/feeds/feed_exness_mt5_a/status")
	if rec.Code != http.StatusInternalServerError || errCode(t, rec) != httpx.CodeInternal {
		t.Fatalf("middleware fault: want 500 internal, got status=%d code=%s body=%s",
			rec.Code, errCode(t, rec), rec.Body.String())
	}
	t.Logf("L-011 middleware fault: status=%d code=%s body=%s", rec.Code, errCode(t, rec), rec.Body.String())
	restore()
	rec = serve(fullLive, "/v1/feeds/feed_exness_mt5_a/status")
	if rec.Code != http.StatusOK {
		t.Fatalf("after restore: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestFilterModeVerdictMap(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	res := NewResolver(pool)
	res.now = func() time.Time { return now }
	keys := apikeys.NewKeyStore(pool)

	for _, feed := range []string{"feed_a", "feed_b", "feed_c"} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO route_states (feed_id, source_instance_id) VALUES ($1, 'inst-test') ON CONFLICT (feed_id) DO NOTHING`,
			feed); err != nil {
			t.Fatalf("seed route_states: %v", err)
		}
	}

	ws, _, full := provision(t, ctx, pool, "ent-filter")
	future := now.Add(24 * time.Hour)
	seedSubscription(t, ctx, pool, ws, "active", &future)
	seedEntitlement(t, ctx, pool, ws, "feed_b") // one feed granted, not the '*'

	var captured map[string]View
	var capturedOK bool
	var viewB, viewA View
	var viewErr error
	marker := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured, capturedOK = AllowedFrom(r.Context())
		viewB, viewErr = res.ViewFrom(r.Context(), ws, "feed_b")
		viewA, _ = res.ViewFrom(r.Context(), ws, "feed_a")
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"served": true})
	})
	h := apikeys.RequireAPIKey(keys)(res.Middleware(marker))
	call := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/quotes", nil)
		req.Header.Set("Authorization", "Bearer "+full)
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := call()
	if rec.Code != http.StatusOK {
		t.Fatalf("catalog request: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !capturedOK {
		t.Fatal("AllowedFrom: no verdict map in the catalog request context")
	}
	if len(captured) != 3 {
		t.Fatalf("verdict map size: got %d, want 3 route feeds", len(captured))
	}
	if !captured["feed_b"].Serve {
		t.Errorf("granted feed_b: %+v, want Serve", captured["feed_b"])
	}
	for _, feed := range []string{"feed_a", "feed_c"} {
		if !captured[feed].Missing || captured[feed].Serve {
			t.Errorf("ungranted %s: %+v, want Missing", feed, captured[feed])
		}
	}
	if viewErr != nil || !viewB.Serve {
		t.Fatalf("ViewFrom(granted) via map: v=%+v err=%v", viewB, viewErr)
	}
	if !viewA.Missing {
		t.Fatalf("ViewFrom(ungranted) via map: v=%+v, want Missing", viewA)
	}

	// Lapsed window + '*' grant: every view is Expired (the same classify the
	// reject lane uses). Middleware passes through by design; rendering the
	// 403 from these verdicts is the catalog handler's job (Task 2).
	if _, err := pool.Exec(ctx,
		`UPDATE entitlements SET feed_id = '*' WHERE workspace_id = $1 AND feed_id = 'feed_b'`, ws); err != nil {
		t.Fatalf("widen grant: %v", err)
	}
	past := now.Add(-time.Hour)
	if _, err := pool.Exec(ctx,
		`UPDATE subscriptions SET current_period_end = $2 WHERE workspace_id = $1`, ws, past); err != nil {
		t.Fatalf("lapse: %v", err)
	}
	rec = call()
	if rec.Code != http.StatusOK {
		t.Fatalf("lapsed catalog request: status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, feed := range []string{"feed_a", "feed_b", "feed_c"} {
		if !captured[feed].Expired || captured[feed].Serve {
			t.Errorf("lapsed view %s: %+v, want Expired", feed, captured[feed])
		}
	}
	t.Logf("filter lane lapsed views: %+v", captured)

	// Real fault (L-011): route_states gone -> Feeds fails before any
	// classify -> 500 internal, never a filtered catalog.
	if _, err := pool.Exec(ctx, `ALTER TABLE route_states RENAME TO route_states_fault`); err != nil {
		t.Fatalf("rename route_states: %v", err)
	}
	restore := func() {
		_, _ = pool.Exec(context.Background(), `ALTER TABLE route_states_fault RENAME TO route_states`)
	}
	t.Cleanup(restore)
	rec = call()
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("Feeds fault: want 500, got status=%d body=%s", rec.Code, rec.Body.String())
	}
	t.Logf("L-011 filter fault: status=%d body=%s", rec.Code, rec.Body.String())
	restore()
	rec = call()
	if rec.Code != http.StatusOK {
		t.Fatalf("after restore: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRouteFeedID(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		wantID   string
		wantBool bool
	}{
		{"path names the feed", "/v1/feeds/feed_exness_mt5_a/status", "feed_exness_mt5_a", true},
		{"catalog path", "/v1/quotes", "", false},
		{"bare feeds prefix", "/v1/feeds/", "", false},
		{"query parameter", "/v1/quotes?feed_id=feed_b", "feed_b", true},
		{"path wins over query", "/v1/feeds/feed_p/status?feed_id=other", "feed_p", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := routeFeedID(httptest.NewRequest(http.MethodGet, tc.target, nil))
			if ok != tc.wantBool || got != tc.wantID {
				t.Errorf("routeFeedID(%q) = (%q, %v), want (%q, %v)", tc.target, got, ok, tc.wantID, tc.wantBool)
			}
		})
	}
}
