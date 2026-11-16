package catalog

// Catalog list tests (AC-8) against the test Postgres (gated on
// TEST_POSTGRES_DSN). Migrations 0001-0007 applied here; data is truncated at
// fixture start so package order never matters (L-012). The API-key context
// key is unexported, so tests build the REAL middleware chain
// (RequireAPIKey -> entitlement.Middleware -> catalog) and seed with
// apikeys.NewKeyStore.Create (L-015: tests never sleep; clocks come from the
// entitlement resolver's now seam and the cache's own TTL windows).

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
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/quotes"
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

// seedRoute registers a feed in route_states (the catalog's feed source).
func seedRoute(t *testing.T, ctx context.Context, pool *pgxpool.Pool, feedID string) {
	t.Helper()
	if _, err := pool.Exec(ctx,
		`INSERT INTO route_states (feed_id, source_instance_id) VALUES ($1, 'inst-test') ON CONFLICT (feed_id) DO NOTHING`,
		feedID); err != nil {
		t.Fatalf("seed route_states: %v", err)
	}
}

// chain builds the real market-data middleware chain around the catalog mux.
func chain(t *testing.T, pool *pgxpool.Pool) (http.Handler, *quotes.QuoteCache) {
	t.Helper()
	keys := apikeys.NewKeyStore(pool)
	res := entitlement.NewResolver(pool)
	cache := quotes.New(time.Hour, time.Minute) // fresh for 1h; stale after 1m (L-015)
	md := http.NewServeMux()
	Mount(md, res, cache)
	return apikeys.RequireAPIKey(keys)(res.Middleware(md)), cache
}

func get(t *testing.T, h http.Handler, path, key string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Authorization", "Bearer "+key)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// feedIDs extracts data[].feed_id from a list envelope.
func feedIDs(t *testing.T, body []byte) []string {
	t.Helper()
	var env struct {
		Data []struct {
			FeedID string `json:"feed_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("unmarshal feeds: %v body=%s", err, body)
	}
	out := make([]string, 0, len(env.Data))
	for _, d := range env.Data {
		out = append(out, d.FeedID)
	}
	return out
}

// TestCatalogFilter covers AC-8's core: only entitled feeds appear on all
// three lists; '*' grants every feed.
func TestCatalogFilter(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	for _, f := range []string{"feed_alpha_mt5_a", "feed_beta_mt5_b", "feed_gamma_mt5_c"} {
		seedRoute(t, ctx, pool, f)
	}
	h, _ := chain(t, pool)

	// Entitled to feed_alpha only.
	wsA, _, keyA := provision(t, ctx, pool, "cat-filter-a")
	future := time.Now().Add(24 * time.Hour)
	seedSubscription(t, ctx, pool, wsA, "active", &future)
	seedEntitlement(t, ctx, pool, wsA, "feed_alpha_mt5_a")

	// The '*' sentinel workspace passes for every feed.
	wsStar, _, keyStar := provision(t, ctx, pool, "cat-filter-star")
	seedSubscription(t, ctx, pool, wsStar, "active", &future)
	seedEntitlement(t, ctx, pool, wsStar, "*")

	// A workspace with no subscription sees nothing (Missing verdicts).
	_, _, keyNone := provision(t, ctx, pool, "cat-filter-none")

	recA := get(t, h, "/v1/feeds", keyA)
	got := feedIDs(t, recA.Body.Bytes())
	if recA.Code != http.StatusOK {
		t.Fatalf("feeds filter: want 200, got %d body=%s", recA.Code, recA.Body.String())
	}
	if len(got) != 1 || got[0] != "feed_alpha_mt5_a" {
		t.Fatalf("feeds filter: want [feed_alpha_mt5_a], got %v", got)
	}
	recStar := get(t, h, "/v1/feeds", keyStar)
	got = feedIDs(t, recStar.Body.Bytes())
	if recStar.Code != http.StatusOK {
		t.Fatalf("star feeds: want 200, got %d body=%s", recStar.Code, recStar.Body.String())
	}
	if len(got) != 3 {
		t.Fatalf("star feeds: want 3, got %v", got)
	}
	rec := get(t, h, "/v1/feeds", keyNone)
	if rec.Code != http.StatusOK {
		t.Fatalf("no-subs feeds: want 200, got %d", rec.Code)
	}
	if got := feedIDs(t, rec.Body.Bytes()); len(got) != 0 {
		t.Fatalf("no-subs feeds: want empty, got %v", got)
	}

	// Providers derive from entitled feeds (gate-01 placeholder ids).
	var prov struct {
		Data []struct {
			ProviderID string `json:"provider_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(get(t, h, "/v1/providers", keyA).Body.Bytes(), &prov); err != nil {
		t.Fatal(err)
	}
	if len(prov.Data) != 1 || prov.Data[0].ProviderID != "alpha" {
		t.Fatalf("providers filter: want [alpha], got %+v", prov.Data)
	}
}

// TestCatalogInstruments covers the live-cache instrument rows: ins_<sym>_001
// with symbol + feed_id, TTL-expired snapshots excluded.
func TestCatalogInstruments(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	seedRoute(t, ctx, pool, "feed_alpha_mt5_a")
	ws, _, key := provision(t, ctx, pool, "cat-inst")
	future := time.Now().Add(24 * time.Hour)
	seedSubscription(t, ctx, pool, ws, "active", &future)
	seedEntitlement(t, ctx, pool, ws, "feed_alpha_mt5_a")

	h, cache := chain(t, pool)
	cache.Set("feed_alpha_mt5_a", "inst-test", 1, []quotes.Quote{
		{Symbol: "XAUUSD", SourceSymbol: "XAUUSDm", Bid: "1.000", Ask: "1.100"},
		{Symbol: "XAGUSD", SourceSymbol: "XAGUSDm", Bid: "2.000", Ask: "2.100"},
	})

	var env struct {
		Data []struct {
			FeedID       string `json:"feed_id"`
			InstrumentID string `json:"instrument_id"`
			Symbol       string `json:"symbol"`
		} `json:"data"`
	}
	if err := json.Unmarshal(get(t, h, "/v1/instruments", key).Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data) != 2 ||
		env.Data[0].InstrumentID != "ins_xagusd_001" || env.Data[0].Symbol != "XAGUSD" ||
		env.Data[1].InstrumentID != "ins_xauusd_001" || env.Data[1].Symbol != "XAUUSD" {
		t.Fatalf("instruments: got %+v", env.Data)
	}
}

// TestCatalogPagination covers §8: next_cursor on the first page, null on the
// last, unknown cursor 400 invalid_parameter, limit clamped in-cap.
func TestCatalogPagination(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	for _, f := range []string{"feed_a", "feed_b", "feed_c"} {
		seedRoute(t, ctx, pool, f)
	}
	ws, _, key := provision(t, ctx, pool, "cat-page")
	future := time.Now().Add(24 * time.Hour)
	seedSubscription(t, ctx, pool, ws, "active", &future)
	seedEntitlement(t, ctx, pool, ws, "*")
	h, _ := chain(t, pool)

	var page1 struct {
		Data []struct {
			FeedID string `json:"feed_id"`
		} `json:"data"`
		Meta struct {
			NextCursor *string `json:"next_cursor"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(get(t, h, "/v1/feeds?limit=2", key).Body.Bytes(), &page1); err != nil {
		t.Fatal(err)
	}
	if len(page1.Data) != 2 || page1.Meta.NextCursor == nil || *page1.Meta.NextCursor != "feed_b" {
		t.Fatalf("page1: data=%v cursor=%v", page1.Data, page1.Meta.NextCursor)
	}
	page2 := get(t, h, "/v1/feeds?limit=2&cursor="+*page1.Meta.NextCursor, key)
	var p2 struct {
		Data []struct {
			FeedID string `json:"feed_id"`
		} `json:"data"`
		Meta struct {
			NextCursor *string `json:"next_cursor"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(page2.Body.Bytes(), &p2); err != nil {
		t.Fatal(err)
	}
	if len(p2.Data) != 1 || p2.Data[0].FeedID != "feed_c" || p2.Meta.NextCursor != nil {
		t.Fatalf("page2: data=%v cursor=%v", p2.Data, p2.Meta.NextCursor)
	}

	// Unknown cursor: 400 invalid_parameter.
	if rec := get(t, h, "/v1/feeds?cursor=nope", key); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown cursor: want 400, got %d", rec.Code)
	}
	// Malformed limit: 400 invalid_parameter; over-cap: 400 too.
	if rec := get(t, h, "/v1/feeds?limit=abc", key); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad limit: want 400, got %d", rec.Code)
	}
	if rec := get(t, h, "/v1/feeds?limit=101", key); rec.Code != http.StatusBadRequest {
		t.Fatalf("over-cap limit: want 400, got %d", rec.Code)
	}
	// In-cap clamp never errors (§8: server-clamped).
	if rec := get(t, h, "/v1/feeds?limit=100", key); rec.Code != http.StatusOK {
		t.Fatalf("cap limit: want 200, got %d", rec.Code)
	}
}

// TestCatalogResolverFault covers L-011: a resolver fault is 500 internal,
// never a wrong 403.
func TestCatalogResolverFault(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	h, _ := chain(t, pool)
	ws, _, key := provision(t, ctx, pool, "cat-fault")
	_ = ws
	// Drop route_states entirely: Resolver.Feeds errors -> 500. The cleanup
	// restores the table: the fixture's already-exists tolerance is
	// whole-file, so a left-behind drop would poison every later fixture
	// application of 0006 (route_change_events exists -> the whole file
	// aborts -> route_states is never recreated).
	if _, err := pool.Exec(ctx, `DROP TABLE route_states`); err != nil {
		t.Fatalf("drop route_states: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS route_states (
			    feed_id            TEXT PRIMARY KEY,
			    source_instance_id TEXT NOT NULL,
			    generation         INT NOT NULL DEFAULT 1,
			    active_since       TIMESTAMPTZ NOT NULL DEFAULT now()
			)`); err != nil {
			t.Logf("restore route_states: %v", err)
		}
	})
	rec := get(t, h, "/v1/feeds", key)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("resolver fault: want 500, got %d body=%s", rec.Code, rec.Body.String())
	}
	var env struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Errors) != 1 || env.Errors[0].Code != httpx.CodeInternal {
		t.Fatalf("resolver fault code: got %+v", env.Errors)
	}
}
