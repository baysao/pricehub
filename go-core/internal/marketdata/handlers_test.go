package marketdata

// Market Data handler tests: quotes/latest (AC-2/AC-3), status (AC-6), and
// the /v1/usage enrichment adapter (AC-7 surface) against the test Postgres
// (gated on TEST_POSTGRES_DSN). Migrations 0001-0007 applied; truncated at
// fixture start (L-012). The API-key context key is unexported, so tests
// build the REAL middleware chain (RequireAPIKey -> entitlement.Middleware ->
// ratelimit.Middleware -> marketdata) and seed via apikeys.NewKeyStore.Create
// (L-015: tests never sleep; clocks are the cache's TTL windows and
// LastSeen.now).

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
	"pricehub/core/internal/entitlement"
	"pricehub/core/internal/quotes"
	"pricehub/core/internal/ratelimit"
	"pricehub/core/internal/tenancy"
	"pricehub/core/internal/usage"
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

// seedPlan seeds a test plan with the given rate cap + window and attaches
// the workspace to it (AC-5's cap=5 route used by the usage rate_limit echo).
func seedPlan(t *testing.T, ctx context.Context, pool *pgxpool.Pool, workspaceID string, requests, windowSeconds int) {
	t.Helper()
	var planID, versionID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO plans (code) VALUES ($1) RETURNING id`,
		"test-plan-"+workspaceID[:8]).Scan(&planID); err != nil {
		t.Fatalf("seed plan: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO plan_versions (plan_id, version, amount_minor, currency, rate_limit_requests, rate_limit_window_seconds)
		VALUES ($1, 1, 1000000, 'VND', $2, $3) RETURNING id`, planID, requests, windowSeconds).Scan(&versionID); err != nil {
		t.Fatalf("seed plan version: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO subscriptions (workspace_id, plan_id, plan_version_id, status, current_period_end)
		VALUES ($1, $2, $3, 'active', $4)`,
		workspaceID, planID, versionID, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatalf("seed subscription: %v", err)
	}
}

func seedEntitlement(t *testing.T, ctx context.Context, pool *pgxpool.Pool, workspaceID, feedID string) {
	t.Helper()
	if _, err := pool.Exec(ctx,
		`INSERT INTO entitlements (workspace_id, feed_id) VALUES ($1, $2)`, workspaceID, feedID); err != nil {
		t.Fatalf("seed entitlement: %v", err)
	}
}

func seedRoute(t *testing.T, ctx context.Context, pool *pgxpool.Pool, feedID string) {
	t.Helper()
	if _, err := pool.Exec(ctx,
		`INSERT INTO route_states (feed_id, source_instance_id) VALUES ($1, 'inst-test') ON CONFLICT (feed_id) DO NOTHING`,
		feedID); err != nil {
		t.Fatalf("seed route_states: %v", err)
	}
}

// chain builds the real market-data middleware chain and returns the parts
// tests need to drive state (cache, lastSeen, enricher).
func chain(t *testing.T, pool *pgxpool.Pool) (http.Handler, *quotes.QuoteCache, *LastSeen) {
	t.Helper()
	keys := apikeys.NewKeyStore(pool)
	res := entitlement.NewResolver(pool)
	rate := ratelimit.New(ratelimit.NewDBPlans(pool), usage.NewCounter(pool))
	cache := quotes.New(time.Hour, time.Minute) // fresh <1m, stale 1m..1h, dead >1h (L-015)
	last := NewLastSeen()
	md := http.NewServeMux()
	Mount(md, pool, cache, last)
	h := apikeys.RequireAPIKey(keys)(res.Middleware(rate.Middleware(md)))
	return h, cache, last
}

func get(t *testing.T, h http.Handler, path, key string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Authorization", "Bearer "+key)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code >= 300 {
		t.Logf("GET %s -> %d body=%s", path, rec.Code, rec.Body.String())
	}
	return rec
}

// errCodes pulls every section-3 code out of a failure envelope, in order.
func errCodes(t *testing.T, body []byte) []string {
	t.Helper()
	var env struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("unmarshal envelope: %v body=%s", err, body)
	}
	out := make([]string, 0, len(env.Errors))
	for _, e := range env.Errors {
		out = append(out, e.Code)
	}
	return out
}

// TestQuotesLatest covers AC-2 verbatim: partial success, §14 quote shape,
// one symbol_not_found error for the unknown symbol, HTTP 200.
func TestQuotesLatest(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	seedRoute(t, ctx, pool, "feed_exness_mt5_a")
	ws, _, key := provision(t, ctx, pool, "md-latest")
	seedPlan(t, ctx, pool, ws, 6000, 3600)
	seedEntitlement(t, ctx, pool, ws, "feed_exness_mt5_a")

	h, cache, _ := chain(t, pool)
	cache.Set("feed_exness_mt5_a", "src_opaque_7f21", 4, []quotes.Quote{
		{Symbol: "XAUUSD", SourceSymbol: "XAUUSDm", Bid: "3021.120", Ask: "3021.340", Mid: "3021.230", Spread: "0.220"},
	})

	rec := get(t, h, "/v1/quotes/latest?feed_id=feed_exness_mt5_a&symbols=XAUUSD,VNMUSD", key)
	if rec.Code != http.StatusOK {
		t.Fatalf("latest: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var env struct {
		Data []struct {
			ProviderID     string `json:"provider_id"`
			FeedID         string `json:"feed_id"`
			InstrumentID   string `json:"instrument_id"`
			Symbol         string `json:"symbol"`
			SourceSymbol   string `json:"source_symbol"`
			AssetClass     string `json:"asset_class"`
			InstrumentType string `json:"instrument_type"`
			Quote          struct {
				Bid    string  `json:"bid"`
				Ask    string  `json:"ask"`
				Last   *string `json:"last"`
				Mid    string  `json:"mid"`
				Spread string  `json:"spread"`
			} `json:"quote"`
			Timestamps struct {
				SourceTimeUTC string `json:"source_time_utc"`
				ObservedAt    string `json:"observed_at"`
				ReceivedAt    string `json:"received_at"`
			} `json:"timestamps"`
			AgeMs struct {
				Observation int64 `json:"observation"`
				SourceTime  int64 `json:"source_time"`
			} `json:"age_ms"`
			Status struct {
				Collector string `json:"collector"`
				Quote     string `json:"quote"`
			} `json:"status"`
			CaptureMode string `json:"capture_mode"`
			Route       struct {
				SourceInstanceID string `json:"source_instance_id"`
				Generation       int    `json:"generation"`
			} `json:"route"`
			QualityFlags []string `json:"quality_flags"`
		} `json:"data"`
		Errors []struct {
			Code    string         `json:"code"`
			Details map[string]any `json:"details"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v body=%s", err, rec.Body.String())
	}
	if len(env.Data) != 1 {
		t.Fatalf("want 1 served entry, got %d body=%s", len(env.Data), rec.Body.String())
	}
	q := env.Data[0]
	// §14 shape, verbatim fields (AC-2).
	if q.Symbol != "XAUUSD" || q.SourceSymbol != "XAUUSDm" ||
		q.Quote.Bid != "3021.120" || q.Quote.Ask != "3021.340" || q.Quote.Mid != "3021.230" || q.Quote.Spread != "0.220" {
		t.Fatalf("quote fields: %+v", q)
	}
	if q.Timestamps.ObservedAt == "" || q.Timestamps.ReceivedAt == "" {
		t.Fatalf("timestamps missing: %+v", q.Timestamps)
	}
	// §14 wrapper: identity, per-entry status (collector never recorded ->
	// disconnected), and last=null (collector supplied no last price).
	if q.ProviderID != "exness" || q.FeedID != "feed_exness_mt5_a" ||
		q.InstrumentID != "ins_xauusd_001" || q.AssetClass != "unknown" || q.InstrumentType != "unknown" {
		t.Fatalf("identity fields: %+v", q)
	}
	if q.Status.Collector != "disconnected" || q.Status.Quote != "available" {
		t.Fatalf("entry status: %+v", q.Status)
	}
	if q.Quote.Last != nil {
		t.Fatalf("last must be null, got %q", *q.Quote.Last)
	}
	if q.CaptureMode != "mt5_polling" || q.Route.SourceInstanceID != "src_opaque_7f21" || q.Route.Generation != 4 {
		t.Fatalf("route/capture: %+v", q)
	}
	if q.QualityFlags == nil || len(q.QualityFlags) != 0 {
		t.Fatalf("quality_flags: %+v", q.QualityFlags)
	}
	// Exactly one error: symbol_not_found with details.symbol (AC-2).
	if len(env.Errors) != 1 || env.Errors[0].Code != "symbol_not_found" {
		t.Fatalf("errors: %+v", env.Errors)
	}
	if env.Errors[0].Details["symbol"] != "VNMUSD" {
		t.Fatalf("error details: %+v", env.Errors[0].Details)
	}
}

// TestQuotesLatestStructural covers AC-3: unknown feed 404 not_found, blank
// symbol 400 invalid_parameter, 21 symbols 400 validation_failed.
func TestQuotesLatestStructural(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	seedRoute(t, ctx, pool, "feed_ok")
	ws, _, key := provision(t, ctx, pool, "md-struct")
	seedPlan(t, ctx, pool, ws, 6000, 3600)
	// '*' grant: the unknown-feed case must reach marketdata's own 404, not
	// die at entitlement's hard-deny lane (403 entitlement_missing).
	seedEntitlement(t, ctx, pool, ws, "*")
	h, _, _ := chain(t, pool)

	if rec := get(t, h, "/v1/quotes/latest?feed_id=feed_unknown&symbols=XAUUSD", key); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown feed: want 404, got %d body=%s", rec.Code, rec.Body.String())
	} else if codes := errCodes(t, rec.Body.Bytes()); len(codes) != 1 || codes[0] != "not_found" {
		t.Fatalf("unknown feed code: %v", codes)
	}
	if rec := get(t, h, "/v1/quotes/latest?feed_id=feed_ok&symbols=XAUUSD,,VNMUSD", key); rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed list: want 400, got %d", rec.Code)
	} else if codes := errCodes(t, rec.Body.Bytes()); len(codes) != 1 || codes[0] != "invalid_parameter" {
		t.Fatalf("malformed list code: %v", codes)
	}
	many := strings.Repeat("S,", 20) + "S" // 21 entries
	if rec := get(t, h, "/v1/quotes/latest?feed_id=feed_ok&symbols="+many, key); rec.Code != http.StatusBadRequest {
		t.Fatalf("21 symbols: want 400, got %d", rec.Code)
	} else if codes := errCodes(t, rec.Body.Bytes()); len(codes) != 1 || codes[0] != "validation_failed" {
		t.Fatalf("21 symbols code: %v", codes)
	}
	// §4: all-unknown symbols still 200 with data: [] and one error each.
	rec := get(t, h, "/v1/quotes/latest?feed_id=feed_ok&symbols=NOPE1,NOPE2", key)
	if rec.Code != http.StatusOK {
		t.Fatalf("all-unknown: want 200, got %d", rec.Code)
	}
	if codes := errCodes(t, rec.Body.Bytes()); len(codes) != 2 {
		t.Fatalf("all-unknown codes: %v", codes)
	}
}

// TestStatus covers AC-6: §7 object with collector/quote/route fields; stale
// and unavailable quote states; collector disconnected past 90s.
func TestStatus(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	seedRoute(t, ctx, pool, "feed_st")
	ws, _, key := provision(t, ctx, pool, "md-status")
	seedPlan(t, ctx, pool, ws, 6000, 3600)
	seedEntitlement(t, ctx, pool, ws, "feed_st")
	h, cache, last := chain(t, pool)

	// Batch 10s ago, fresh quote -> connected + available.
	last.Record("feed_st", time.Now().Add(-10*time.Second))
	cache.Set("feed_st", "inst-test", 1, []quotes.Quote{
		{Symbol: "XAUUSD", SourceSymbol: "XAUUSDm", Bid: "1.0", Ask: "1.1"},
	})
	type statusObj struct {
		Collector        string `json:"collector"`
		Quote            string `json:"quote"`
		RouteGeneration  int    `json:"route_generation"`
		RouteActiveSince string `json:"route_active_since"`
		SourceInstanceID string `json:"source_instance_id"`
		SessionCalendar  string `json:"session_calendar"`
		StaleThresholdMS int    `json:"stale_threshold_ms"`
	}
	var env struct {
		Data struct {
			FeedID string    `json:"feed_id"`
			Status statusObj `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(get(t, h, "/v1/feeds/feed_st/status", key).Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.FeedID != "feed_st" {
		t.Fatalf("feed_id: %q", env.Data.FeedID)
	}
	s := env.Data.Status
	if s.Collector != "connected" || s.Quote != "available" || s.RouteGeneration != 1 ||
		s.RouteActiveSince == "" || s.SourceInstanceID != "inst-test" ||
		s.SessionCalendar != "open" || s.StaleThresholdMS != 5000 {
		t.Fatalf("status: %+v", s)
	}

	// No batch for >90s -> collector disconnected (L-015: pinned via Record time).
	last.Record("feed_st", time.Now().Add(-91*time.Second))
	if err := json.Unmarshal(get(t, h, "/v1/feeds/feed_st/status", key).Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Status.Collector != "disconnected" {
		t.Fatalf("collector: want disconnected, got %+v", env.Data.Status)
	}
}

// TestStatusStaleUnavailable covers the stale + unavailable quote states with
// dedicated caches.
func TestStatusStaleUnavailable(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	seedRoute(t, ctx, pool, "feed_st2")
	ws, _, key := provision(t, ctx, pool, "md-stale")
	seedPlan(t, ctx, pool, ws, 6000, 3600)
	seedEntitlement(t, ctx, pool, ws, "feed_st2")
	// '*' grant: the unknown-feed case must reach marketdata's own 404, not
	// die at entitlement's hard-deny lane (403 entitlement_missing).
	seedEntitlement(t, ctx, pool, ws, "*")

	keys := apikeys.NewKeyStore(pool)
	res := entitlement.NewResolver(pool)
	rate := ratelimit.New(ratelimit.NewDBPlans(pool), usage.NewCounter(pool))

	// Stale: TTL 1h, stale threshold ~0 -> every read stale.
	last := NewLastSeen()
	last.Record("feed_st2", time.Now().Add(-10*time.Second))
	staleCache := quotes.New(time.Hour, 1*time.Nanosecond)
	staleCache.Set("feed_st2", "inst-test", 1, []quotes.Quote{
		{Symbol: "XAUUSD", SourceSymbol: "XAUUSDm", Bid: "1.0", Ask: "1.1"},
	})
	md := http.NewServeMux()
	Mount(md, pool, staleCache, last)
	h := apikeys.RequireAPIKey(keys)(res.Middleware(rate.Middleware(md)))
	var env struct {
		Data struct {
			Status struct {
				Quote string `json:"quote"`
			} `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(get(t, h, "/v1/feeds/feed_st2/status", key).Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Status.Quote != "stale" {
		t.Fatalf("stale: want stale, got %+v", env.Data.Status)
	}

	// Unavailable: empty cache (nothing within TTL).
	emptyCache := quotes.New(time.Hour, time.Minute)
	last2 := NewLastSeen()
	last2.Record("feed_st2", time.Now().Add(-10*time.Second))
	md2 := http.NewServeMux()
	Mount(md2, pool, emptyCache, last2)
	h2 := apikeys.RequireAPIKey(keys)(res.Middleware(rate.Middleware(md2)))
	if err := json.Unmarshal(get(t, h2, "/v1/feeds/feed_st2/status", key).Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Status.Quote != "unavailable" {
		t.Fatalf("unavailable: want unavailable, got %+v", env.Data.Status)
	}

	// Unknown feed: 404 not_found.
	if rec := get(t, h2, "/v1/feeds/feed_nope/status", key); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown feed status: want 404, got %d", rec.Code)
	}
}

// TestUsageEnrichment covers the AC-7 surface: EnrichUsage fills period_start,
// zero-filled per-key counters, and rate_limit {limit, window} in the §14
// shape; an enricher fault leaves the base payload untouched.
func TestUsageEnrichment(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	ws, _, key := provision(t, ctx, pool, "md-usage")
	seedPlan(t, ctx, pool, ws, 1234, 7200)
	h, _, _ := chain(t, pool)

	// Warm-up: one counted call on a real market-data path. All-unknown
	// symbols are still HTTP 200 (partial success), and ratelimit (inner to
	// entitlement) increments the usage counter for this key.
	seedRoute(t, ctx, pool, "feed_warm")
	seedEntitlement(t, ctx, pool, ws, "feed_warm")
	rec := get(t, h, "/v1/quotes/latest?feed_id=feed_warm&symbols=NOPE", key)
	if rec.Code != http.StatusOK {
		t.Fatalf("warm-up call: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	// The root-mux /v1/usage surface: wrap the enricher with RequireAPIKey.
	mux := http.NewServeMux()
	keys := apikeys.NewKeyStore(pool)
	enricher := Mount(http.NewServeMux(), pool, quotes.New(time.Hour, time.Minute), NewLastSeen())
	mux.Handle("GET /v1/usage", apikeys.RequireAPIKey(keys)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kc := apikeys.APIKeyFrom(r.Context())
		data := map[string]any{
			"metering":     "call_count",
			"counters":     []any{},
			"scope":        kc.Scope,
			"key_prefix":   kc.Prefix,
			"workspace_id": kc.WorkspaceID,
		}
		if err := enricher.EnrichUsage(r.Context(), kc, data); err != nil {
			t.Fatalf("enrich: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(data)
	})))

	rec2 := get(t, mux, "/v1/usage", key)
	if rec2.Code != http.StatusOK {
		t.Fatalf("usage: want 200, got %d body=%s", rec2.Code, rec2.Body.String())
	}
	var data struct {
		PeriodStart string `json:"period_start"`
		Metering    string `json:"metering"`
		Counters    []struct {
			APIKeyID  string `json:"api_key_id"`
			Label     string `json:"label"`
			Calls     int64  `json:"calls"`
			RateLimit struct {
				Limit  int    `json:"limit"`
				Window string `json:"window"`
			} `json:"rate_limit"`
		} `json:"counters"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &data); err != nil {
		t.Fatalf("unmarshal usage: %v body=%s", err, rec2.Body.String())
	}
	if data.PeriodStart == "" || data.Metering != "call_count" || len(data.Counters) != 1 {
		t.Fatalf("usage payload: %+v", data)
	}
	c := data.Counters[0]
	if c.Calls < 1 || c.RateLimit.Limit != 1234 || c.RateLimit.Window != "7200s" {
		t.Fatalf("counter row: %+v", c)
	}
}

// TestUsageEnrichmentFault covers the best-effort contract: an enricher error
// must leave the base payload intact (zeros), never fail the request.
func TestUsageEnrichmentFault(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	// No subscription seeded -> PlanFor errors -> enrichment fails.
	enricher := Mount(http.NewServeMux(), pool, quotes.New(time.Hour, time.Minute), NewLastSeen())
	data := map[string]any{
		"metering":     "call_count",
		"counters":     []any{},
		"scope":        "read",
		"key_prefix":   "ph_",
		"workspace_id": "ws-x",
	}
	err := enricher.EnrichUsage(ctx, apikeys.APIKeyContext{WorkspaceID: "00000000-0000-0000-0000-000000000000"}, data)
	if err == nil {
		t.Fatal("want enricher error without a subscription")
	}
	if data["counters"] != nil {
		if counters, ok := data["counters"].([]any); !ok || len(counters) != 0 {
			t.Fatalf("base payload must stay zero-filled: %+v", data["counters"])
		}
	}
}
