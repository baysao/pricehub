package streamtoken

// Streamtoken tests: AC-1 mint (session + CSRF + workspace resolution) and
// AC-2 single-use burn, against the test Postgres (gated on
// TEST_POSTGRES_DSN). Mirrors the marketdata fixture pattern (L-012
// sequential per-package). L-005: spent-token reuse is the inverted
// negative control. L-015: no sleeps; the registry clock is injected.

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

	"pricehub/core/internal/auth"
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

// provisionUser inserts a user and provisions their default workspace,
// returning the workspace id and email (the marketdata provision pattern
// minus API-key creation, which the stream plane does not use).
func provisionUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tag string) (workspaceID, userID string) {
	t.Helper()
	tag = strings.ReplaceAll(tag, "/", "-")
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (google_sub, email, email_verified) VALUES ($1, $2, true) RETURNING id`,
		"sub-"+tag, tag+"@congty.vn").Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	ws, _, _, err := tenancy.NewTenantStore(pool).ProvisionSignup(ctx, userID, tag+"@congty.vn")
	if err != nil {
		t.Fatalf("provision signup: %v", err)
	}
	return ws.ID, userID
}

// login mints a real session row and returns the ph_session cookie; the
// caller reads the CSRF token from the store (one row per test user).
func login(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) *http.Cookie {
	t.Helper()
	sessions := auth.NewSessionStore(pool, time.Hour)
	id, _, err := sessions.Create(ctx, userID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	return &http.Cookie{Name: "ph_session", Value: id}
}

func postMint(t *testing.T, h http.Handler, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", "/v1/stream-token", nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func errCode(t *testing.T, body []byte) string {
	t.Helper()
	var env struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("decode error envelope: %v (body=%s)", err, body)
	}
	if len(env.Errors) == 0 {
		t.Fatalf("no errors array in body: %s", body)
	}
	return env.Errors[0].Code
}

// dataField pulls one field out of the data envelope.
func dataField(t *testing.T, body []byte, field string) string {
	t.Helper()
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("decode data envelope: %v (body=%s)", err, body)
	}
	v, _ := env.Data[field].(string)
	if v == "" {
		t.Fatalf("data.%s empty or missing: %s", field, body)
	}
	return v
}

// mintHandler builds the real mount with a fresh registry.
func mintHandler(pool *pgxpool.Pool) http.Handler {
	reg := New()
	mux := http.NewServeMux()
	Mount(mux, tenancy.NewTenantStore(pool), auth.NewSessionStore(pool, time.Hour), reg, DefaultTTL)
	return mux
}

func TestMintRequiresSessionAndCSRF(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	wsID, userID := provisionUser(t, ctx, pool, "mint-noauth")
	h := mintHandler(pool)

	// No cookie at all -> unauthenticated envelope.
	rec := postMint(t, h, nil, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no-cookie mint = %d, want 401 (body=%s)", rec.Code, rec.Body.String())
	}
	if got := errCode(t, rec.Body.Bytes()); got != httpx.CodeUnauthenticated {
		t.Fatalf("no-cookie code = %q, want unauthenticated", got)
	}

	// Session cookie but no CSRF header -> 403 forbidden.
	cookie := login(t, ctx, pool, userID)
	rec = postMint(t, h, cookie, "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("no-CSRF mint = %d, want 403 (body=%s)", rec.Code, rec.Body.String())
	}
	if got := errCode(t, rec.Body.Bytes()); got != httpx.CodeForbidden {
		t.Fatalf("no-CSRF code = %q, want forbidden", got)
	}
	_ = wsID
}

func TestMintHappyPath(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	_, userID := provisionUser(t, ctx, pool, "mint-ok")
	h := mintHandler(pool)
	cookie := login(t, ctx, pool, userID)

	// Read the CSRF token straight from the store (the missing-cookie and
	// missing-header branches are covered by TestMintRequiresSessionAndCSRF).
	var csrf string
	if err := pool.QueryRow(ctx, `SELECT csrf_token FROM sessions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID).Scan(&csrf); err != nil {
		t.Fatalf("read csrf: %v", err)
	}

	rec := postMint(t, h, cookie, csrf)
	if rec.Code != http.StatusOK {
		t.Fatalf("mint = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	tok := dataField(t, rec.Body.Bytes(), "token")
	if !strings.HasPrefix(tok, "st_") {
		t.Fatalf("token = %q, want st_ prefix", tok)
	}
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.Data["single_use"] != true {
		t.Fatalf("single_use = %v, want true", env.Data["single_use"])
	}
	if got := int(env.Data["expires_in"].(float64)); got != 300 {
		t.Fatalf("expires_in = %d, want 300", got)
	}
	if got := int(env.Data["max_sessions"].(float64)); got != 5 {
		t.Fatalf("max_sessions = %d, want 5", got)
	}
}

func TestConsumeBurnsTokenOnce(t *testing.T) {
	reg := New()
	tok, _, err := reg.Mint("ws-1", time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	ws, err := reg.Consume(tok)
	if err != nil || ws != "ws-1" {
		t.Fatalf("first consume = (%q, %v), want ws-1, nil", ws, err)
	}
	// L-005 negative control: the SECOND consume must fail with ErrSpent.
	if _, err := reg.Consume(tok); err != ErrSpent {
		t.Fatalf("second consume err = %v, want ErrSpent", err)
	}
	// Over-cap: fill the workspace's live sessions (L-005 inverted control).
	for i := 0; i < DefaultMaxSessions; i++ {
		if err := reg.Admit("ws-1"); err != nil {
			t.Fatalf("admit %d: %v", i, err)
		}
	}
	if err := reg.Admit("ws-1"); err != ErrOverCap {
		t.Fatalf("admit over cap err = %v, want ErrOverCap", err)
	}
	reg.Release("ws-1")
	if got := reg.LiveSessions("ws-1"); got != DefaultMaxSessions-1 {
		t.Fatalf("live after release = %d, want %d", got, DefaultMaxSessions-1)
	}
}

func TestConsumeExpired(t *testing.T) {
	reg := New()
	tok, _, err := reg.Mint("ws-1", time.Nanosecond)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	// Force expiry deterministically (no sleep, L-015): a nanosecond TTL plus
	// the registry's now-based check means the next Consume is already late
	// only if now advanced; to stay deterministic, burn-then-check via a
	// second mint whose expiry we move backwards directly.
	tok2, _, err := reg.Mint("ws-2", time.Minute)
	if err != nil {
		t.Fatalf("mint2: %v", err)
	}
	reg.mu.Lock()
	e := reg.tokens[tok2]
	e.expiresAt = reg.now().Add(-time.Second)
	reg.tokens[tok2] = e
	reg.mu.Unlock()
	if _, err := reg.Consume(tok2); err != ErrExpired {
		t.Fatalf("expired consume err = %v, want ErrExpired", err)
	}
	_ = tok
}
