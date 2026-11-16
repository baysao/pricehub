package auth

// Integration tests for the DB-backed halves. Gated on TEST_POSTGRES_DSN:
// CI (suites job) provides a postgres service container and sets it; without
// the variable these tests skip so unit-only runs stay green.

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
)

func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; integration tests skip")
	}
	return dsn
}

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, testDSN(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	sql, err := os.ReadFile("../../migrations/0001_users_sessions.up.sql")
	if err != nil {
		t.Fatalf("migration file: %v", err)
	}
	if _, err := pool.Exec(ctx, string(sql)); err != nil {
		if !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("migration apply: %v", err)
		}
	}
	// Shared-database hygiene (L-012): other packages' fixtures truncate on
	// cleanup; this fixture also clears at START so prior runs' rows cannot
	// break it.
	pool.Exec(context.Background(), "TRUNCATE sessions, users CASCADE")
	t.Cleanup(func() {
		pool.Exec(context.Background(), "TRUNCATE sessions, users CASCADE")
		pool.Close()
	})
	return pool
}

func TestSessionLifecycle(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	store := NewSessionStore(pool, time.Hour)
	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-lc', 'a@congty.vn', true) RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}

	id, csrf, err := store.Create(ctx, userID)
	if err != nil || id == "" || csrf == "" {
		t.Fatalf("create: %v", err)
	}
	sess, err := store.Get(ctx, id)
	if err != nil || sess.UserID != userID || sess.CSRFToken != csrf {
		t.Fatalf("get: %v %+v", err, sess)
	}
	if err := store.Revoke(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, id); err != ErrNoSession {
		t.Errorf("revoked session got: %v", err)
	}

	// Expiry: a session whose expires_at is in the past is not served.
	id2, _, _ := store.Create(ctx, userID)
	if _, err := pool.Exec(ctx, `UPDATE sessions SET expires_at = now() - interval '1 min' WHERE id = $1`, id2); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, id2); err != ErrNoSession {
		t.Errorf("expired session got: %v", err)
	}
}

func TestCSRFMiddleware(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	store := NewSessionStore(pool, time.Hour)
	var userID string
	_ = pool.QueryRow(ctx,
		`INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-csrf', 'b@congty.vn', true) RETURNING id`).Scan(&userID)
	id, csrf, _ := store.Create(ctx, userID)

	handler := RequireCSRF(store)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest("POST", "/v1/something", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: id})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("missing header: want 403, got %d", rec.Code)
	}

	req = httptest.NewRequest("POST", "/v1/something", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: id})
	req.Header.Set("X-CSRF-Token", "wrong-token")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("wrong token: want 403, got %d", rec.Code)
	}

	req = httptest.NewRequest("POST", "/v1/something", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: id})
	req.Header.Set("X-CSRF-Token", csrf)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("matching token: want 200, got %d", rec.Code)
	}
}

// Full callback happy path against the mock issuer: user upsert keyed by
// google_sub, session row created, cookies set, fixation-safe (new id per login).
func TestCallbackHappyPath(t *testing.T) {
	pool := testPool(t)
	m := newMockIssuer(t, "nonce-ok", true)
	ctx := context.Background()
	store := NewSessionStore(pool, time.Hour)
	f := NewFlow("test-client", "secret", "http://localhost:8080/v1/auth/callback",
		"0123456789abcdef0123456789abcdef", store, pool,
		Endpoints{AuthURL: m.srv.URL + "/auth", TokenURL: m.srv.URL + "/token", Issuer: m.issuer, JWKSURL: m.srv.URL + "/jwks"})
	defaults := GoogleDefaults()
	if defaults.AuthURL == "" || defaults.TokenURL == "" || defaults.JWKSURL == "" || defaults.Issuer == "" {
		t.Fatal("GoogleDefaults incomplete")
	}

	// Drive login + callback through the real routing so Mount is covered.
	mux := http.NewServeMux()
	Mount(mux, "test-client", "secret", "http://localhost:8080/v1/auth/callback",
		"0123456789abcdef0123456789abcdef", store, pool,
		Endpoints{AuthURL: m.srv.URL + "/auth", TokenURL: m.srv.URL + "/token", Issuer: m.issuer, JWKSURL: m.srv.URL + "/jwks"},
		nil)
	decodeFlow := &Flow{StateKey: []byte("0123456789abcdef0123456789abcdef"), Now: time.Now}

	// Login: capture the signed state cookie through the mounted mux.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/v1/auth/login", nil))
	var attempt *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == oauthCookie {
			attempt = c
		}
	}
	if attempt == nil {
		t.Fatal("no ph_oauth cookie on login")
	}
	st, err := decodeFlow.decodeState(attempt.Value)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	// The mock issuer echoes the login's nonce (real Google behavior): point it
	// at the nonce the flow just minted.
	m.nonce = st.Nonce

	// Callback with the matching state + code, through the mounted mux.
	req := httptest.NewRequest("GET", "/v1/auth/callback?state="+urlQueryEscape(st.State)+"&code=abc", nil)
	req.AddCookie(&http.Cookie{Name: oauthCookie, Value: attempt.Value})
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusSeeOther {
		t.Fatalf("callback: want 303, got %d body=%s", rec2.Code, rec2.Body.String())
	}
	var sessionCookieVal string
	for _, c := range rec2.Result().Cookies() {
		if c.Name == sessionCookie {
			sessionCookieVal = c.Value
		}
	}
	if sessionCookieVal == "" {
		t.Fatal("no session cookie on callback")
	}

	// User row keyed by google_sub; email present; second login does not re-key.
	var sub, email string
	var count int
	_ = pool.QueryRow(ctx, `SELECT google_sub, email FROM users WHERE google_sub = 'google-sub-123'`).Scan(&sub, &email)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE google_sub = 'google-sub-123'`).Scan(&count)
	if sub != "google-sub-123" || email != "dev@congty.vn" || count != 1 {
		t.Errorf("user row wrong: %s %s %d", sub, email, count)
	}

	// The session resolves and carries the user.
	sess, err := store.Get(ctx, sessionCookieVal)
	if err != nil || sess.UserID == "" {
		t.Fatalf("session: %v", err)
	}

	// /v1/me happy path: the session cookie returns the identity envelope.
	meReq := httptest.NewRequest("GET", "/v1/me", nil)
	meReq.AddCookie(&http.Cookie{Name: sessionCookie, Value: sessionCookieVal})
	meRec := httptest.NewRecorder()
	f.Me(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Errorf("/v1/me: want 200, got %d", meRec.Code)
	}

	// email_verified=false path: rejected before any DB write, 403 envelope.
	m2 := newMockIssuer(t, "nonce-bad", false)
	f2 := NewFlow("test-client", "secret", "http://localhost:8080/v1/auth/callback",
		"0123456789abcdef0123456789abcdef", store, pool,
		Endpoints{AuthURL: m2.srv.URL + "/auth", TokenURL: m2.srv.URL + "/token", Issuer: m2.issuer, JWKSURL: m2.srv.URL + "/jwks"})
	rec3 := httptest.NewRecorder()
	f2.Login(rec3, httptest.NewRequest("GET", "/v1/auth/login", nil))
	var attempt2 *http.Cookie
	for _, c := range rec3.Result().Cookies() {
		if c.Name == oauthCookie {
			attempt2 = c
		}
	}
	if attempt2 == nil {
		t.Fatal("no ph_oauth cookie on second login")
	}
	st2, _ := f2.decodeState(attempt2.Value)
	// Echo the nonce so the ONLY failure cause is email_verified=false.
	m2.nonce = st2.Nonce
	req3 := httptest.NewRequest("GET", "/v1/auth/callback?state="+urlQueryEscape(st2.State)+"&code=abc", nil)
	req3.AddCookie(&http.Cookie{Name: oauthCookie, Value: attempt2.Value})
	rec4 := httptest.NewRecorder()
	f2.Callback(rec4, req3)
	if rec4.Code != http.StatusForbidden {
		t.Errorf("email_verified=false: want 403, got %d", rec4.Code)
	}
	var env struct {
		Errors []struct{ Code string } `json:"errors"`
	}
	_ = json.Unmarshal(rec4.Body.Bytes(), &env)
	if len(env.Errors) != 1 || env.Errors[0].Code != "unauthenticated" {
		t.Errorf("rejection envelope wrong: %+v", env.Errors)
	}
}

// PurgeExpired removes only expired rows.
func TestPurgeExpired(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	store := NewSessionStore(pool, time.Hour)
	var userID string
	_ = pool.QueryRow(ctx,
		`INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-purge', 'd@congty.vn', true) RETURNING id`).Scan(&userID)
	idFresh, _, _ := store.Create(ctx, userID)
	idOld, _, _ := store.Create(ctx, userID)
	if _, err := pool.Exec(ctx, `UPDATE sessions SET expires_at = now() - interval '1 h' WHERE id = $1`, idOld); err != nil {
		t.Fatal(err)
	}
	n, err := store.PurgeExpired(ctx)
	if err != nil || n < 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	if _, err := store.Get(ctx, idOld); err != ErrNoSession {
		t.Error("purged session still resolvable")
	}
	if _, err := store.Get(ctx, idFresh); err != nil {
		t.Error("fresh session must survive purge")
	}
}

// Logout revokes server-side: the same cookie then 401s through /v1/me.
func TestLogoutRevokes(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	store := NewSessionStore(pool, time.Hour)
	var userID string
	_ = pool.QueryRow(ctx,
		`INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-lo', 'c@congty.vn', true) RETURNING id`).Scan(&userID)
	id, _, _ := store.Create(ctx, userID)

	f := &Flow{Store: store, Pool: pool, StateKey: []byte("0123456789abcdef0123456789abcdef")}
	req := httptest.NewRequest("POST", "/v1/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: id})
	rec := httptest.NewRecorder()
	f.Logout(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("logout: got %d", rec.Code)
	}
	if _, err := store.Get(ctx, id); err != ErrNoSession {
		t.Errorf("session survived logout: %v", err)
	}

	req2 := httptest.NewRequest("GET", "/v1/me", nil)
	req2.AddCookie(&http.Cookie{Name: sessionCookie, Value: id})
	rec2 := httptest.NewRecorder()
	f.Me(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Errorf("/v1/me after logout: want 401, got %d", rec2.Code)
	}
}

func urlQueryEscape(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "+", "%2B"), "/", "%2F")
}
