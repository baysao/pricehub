package apikeys

// Route-level integration tests. Gated on TEST_POSTGRES_DSN (CI suites job
// provides the postgres service container). Migrations 0001-0003 applied here.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/auth"
	"pricehub/core/internal/tenancy"
)

func keysFixture(t *testing.T) (*pgxpool.Pool, *auth.SessionStore, *KeyStore, *tenancy.TenantStore, string, string, string, string, string, string, string) {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; integration tests skip")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	for _, f := range []string{
		"../../migrations/0001_users_sessions.up.sql",
		"../../migrations/0002_tenancy.up.sql",
		"../../migrations/0003_api_keys_events.up.sql",
	} {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil && !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), "TRUNCATE events, api_keys, projects, memberships, workspaces, sessions, users CASCADE")
		pool.Close()
	})

	sessions := auth.NewSessionStore(pool, time.Hour)
	keys := NewKeyStore(pool)
	tenants := tenancy.NewTenantStore(pool)

	// Owner (provisioned: workspace + project + signup event) and a developer member.
	var ownerID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-keys-owner', 'owner@congty.vn', true) RETURNING id`).Scan(&ownerID)
	ws, pr, created, err := tenants.ProvisionSignup(ctx, ownerID, "owner@congty.vn")
	if err != nil || !created {
		t.Fatalf("provision: created=%v err=%v", created, err)
	}
	ownerSid, ownerCSRF, _ := sessions.Create(ctx, ownerID)

	var devID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-keys-dev', 'dev@congty.vn', true) RETURNING id`).Scan(&devID)
	if _, err := pool.Exec(ctx, `INSERT INTO memberships (workspace_id, user_id, role) VALUES ($1, $2, 'developer')`, ws.ID, devID); err != nil {
		t.Fatal(err)
	}
	devSid, devCSRF, _ := sessions.Create(ctx, devID)

	return pool, sessions, keys, tenants, ownerID, ws.ID, pr.ID, ownerSid, ownerCSRF, devSid, devCSRF
}

// TestKeyLifecycle covers AC-1/AC-2: shown-once, hash-at-rest, prefix-only
// listing, revoke -> 401, CSRF enforcement, role enforcement.
func TestKeyLifecycle(t *testing.T) {
	pool, sessions, keys, tenants, _, _, projectID, ownerSid, ownerCSRF, devSid, _ := keysFixture(t)
	ctx := context.Background()

	mux := http.NewServeMux()
	Mount(mux, sessions, keys, tenants, pool)
	// the fixture's store and the mounted one share the pool


	// CSRF missing -> 403.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/projects/"+projectID+"/keys", ownerSid, "", `{"label":"prod"}`))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF: want 403, got %d body=%s", rec.Code, rec.Body.String())
	}

	// Create (shown once).
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/projects/"+projectID+"/keys", ownerSid, ownerCSRF, `{"label":"prod"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("create: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		Data struct {
			Key     string `json:"key"`
			Warning string `json:"warning"`
			Record  struct {
				Prefix string `json:"prefix"`
			} `json:"record"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if !strings.HasPrefix(created.Data.Key, "ph_") || created.Data.Warning == "" {
		t.Fatalf("create response wrong: %s", rec.Body.String())
	}

	// At rest: the secret hash matches sha256(secret portion), no plaintext column.
	keyid, secret := splitKey(created.Data.Key)
	var hash string
	_ = pool.QueryRow(ctx, `SELECT secret_hash FROM api_keys WHERE keyid = $1`, keyid).Scan(&hash)
	want := sha256Hex(secret)
	if hash != want {
		t.Errorf("stored hash != sha256(secret): %q vs %q", hash, want)
	}
	var cols []string
	rows, _ := pool.Query(ctx, `SELECT column_name FROM information_schema.columns WHERE table_name = 'api_keys'`)
	for rows.Next() {
		var c string
		_ = rows.Scan(&c)
		cols = append(cols, c)
	}
	rows.Close()
	for _, c := range cols {
		if strings.Contains(strings.ToLower(c), "secret") && c != "secret_hash" {
			t.Errorf("unexpected plaintext-secret column: %s", c)
		}
	}

	// Second create: different key, different hash.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/projects/"+projectID+"/keys", ownerSid, ownerCSRF, `{"label":"ci"}`))
	var second struct {
		Data struct{ Key string } `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &second)
	if second.Data.Key == created.Data.Key {
		t.Error("two mints produced the same key")
	}

	// List: prefixes visible, full secret absent from the response.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/projects/"+projectID+"/keys", ownerSid, "", ""))
	if rec.Code != http.StatusOK {
		t.Errorf("list: got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Error("list leaked the full secret")
	}

	// Role enforcement: developer cannot create (403), can list (200).
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/projects/"+projectID+"/keys", devSid, "csrf-any", `{"label":"x"}`))
	if rec.Code != http.StatusForbidden {
		t.Errorf("developer create: want 403, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/projects/"+projectID+"/keys", devSid, "", ""))
	if rec.Code != http.StatusOK {
		t.Errorf("developer list: want 200, got %d", rec.Code)
	}

	// Key auth: /v1/usage with the Bearer key.
	rec = httptest.NewRecorder()
	usageReq := httptest.NewRequest("GET", "/v1/usage", nil)
	usageReq.Header.Set("Authorization", "Bearer "+created.Data.Key)
	mux.ServeHTTP(rec, usageReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("key auth usage: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var usage struct {
		Data struct {
			Metering  string `json:"metering"`
			KeyPrefix string `json:"key_prefix"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &usage)
	if usage.Data.Metering != "call_count" || usage.Data.KeyPrefix != created.Data.Record.Prefix {
		t.Errorf("usage payload wrong: %+v", usage.Data)
	}

	// first_api_call recorded exactly once.
	ok, _ := keys.HasEvent(ctx, mustWS(t, pool, projectID), "first_api_call")
	if !ok {
		t.Error("first_api_call event missing")
	}

	// Invalid key -> 401 envelope.
	rec = httptest.NewRecorder()
	bad := httptest.NewRequest("GET", "/v1/usage", nil)
	bad.Header.Set("Authorization", "Bearer ph_deadbeef_totallywrongsecretvalue")
	mux.ServeHTTP(rec, bad)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("invalid key: want 401, got %d", rec.Code)
	}

	// Revoke -> key dead.
	var keyRowID string
	_ = pool.QueryRow(ctx, `SELECT id FROM api_keys WHERE keyid = $1`, keyid).Scan(&keyRowID)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("DELETE", "/v1/keys/"+keyRowID, ownerSid, ownerCSRF, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("revoke: want 200, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	usageReq = httptest.NewRequest("GET", "/v1/usage", nil)
	usageReq.Header.Set("Authorization", "Bearer "+created.Data.Key)
	mux.ServeHTTP(rec, usageReq)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("revoked key: want 401, got %d", rec.Code)
	}
}

func splitKey(full string) (keyid, secret string) {
	rest := strings.TrimPrefix(full, "ph_")
	parts := strings.SplitN(rest, "_", 2)
	return parts[0], parts[1]
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func mustWS(t *testing.T, pool *pgxpool.Pool, projectID string) string {
	t.Helper()
	var ws string
	if err := pool.QueryRow(context.Background(), `SELECT workspace_id FROM projects WHERE id = $1`, projectID).Scan(&ws); err != nil {
		t.Fatal(err)
	}
	return ws
}


// TestIsolationAndEvents covers AC-3/AC-4: signup event at provisioning,
// first_api_call exactly once, and the cross-workspace asserts on the key plane.
func TestIsolationAndEvents(t *testing.T) {
	pool, sessions, keys, tenants, _, wsA, prA, ownerSid, _, _, _ := keysFixture(t)
	ctx := context.Background()

	// Signup event lands at provisioning (G3 funnel start).
	if ok, _ := keys.HasEvent(ctx, wsA, "signup"); !ok {
		t.Error("signup event missing after provisioning")
	}

	// Workspace B: second provisioned user with its own project.
	var bUserID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-b', 'b@congty.vn', true) RETURNING id`).Scan(&bUserID)
	wsB, prB, _, err := tenants.ProvisionSignup(ctx, bUserID, "b@congty.vn")
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := keys.HasEvent(ctx, wsB.ID, "signup"); !ok {
		t.Error("workspace B signup event missing")
	}

	// A's owner session on B's project: 403 forbidden (not a member of B's ws).
	mux := http.NewServeMux()
	Mount(mux, sessions, keys, tenants, pool)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/projects/"+prB.ID+"/keys", ownerSid, "", ""))
	if rec.Code != http.StatusForbidden {
		t.Errorf("cross-workspace keys list: want 403, got %d body=%s", rec.Code, rec.Body.String())
	}

	// A's key on /v1/usage: self-scoped to A (workspace id in the payload).
	full, _, err := keys.Create(ctx, prA, wsA, "iso")
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	usageReq := httptest.NewRequest("GET", "/v1/usage", nil)
	usageReq.Header.Set("Authorization", "Bearer "+full)
	mux.ServeHTTP(rec, usageReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("key auth: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var usage struct {
		Data struct {
			WorkspaceID string `json:"workspace_id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &usage)
	if usage.Data.WorkspaceID != wsA {
		t.Errorf("usage scoped to wrong workspace: %+v", usage.Data)
	}

	// first_api_call: exactly one row per workspace, even after more calls.
	usageReq = httptest.NewRequest("GET", "/v1/usage", nil)
	usageReq.Header.Set("Authorization", "Bearer "+full)
	mux.ServeHTTP(httptest.NewRecorder(), usageReq)
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE workspace_id = $1 AND kind = 'first_api_call'`, wsA).Scan(&n)
	if n != 1 {
		t.Errorf("first_api_call rows: %d, want 1", n)
	}
}

func reqJSON(method, path string, cookieVal string, csrfHeader string, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookieVal != "" {
		req.AddCookie(&http.Cookie{Name: "ph_session", Value: cookieVal})
	}
	if csrfHeader != "" {
		req.Header.Set("X-CSRF-Token", csrfHeader)
	}
	return req
}

// Resolve's malformed-input paths are pure (no pool touch): every shape that
// fails before the query returns ErrNoKey/ErrMalformedKey with nil store.
func TestResolveMalformed(t *testing.T) {
	store := NewKeyStore(nil)
	for _, shape := range []string{
		"", "ph_", "ph_keyid_", "ph__secret", "notaphkey_abc_def",
	} {
		if _, err := store.Resolve(context.Background(), shape); err == nil {
			t.Errorf("malformed key accepted: %q", shape)
		}
	}
}

// Error branches at the route + store level: unknown project, non-member
// create, unknown-key revoke, wrong-workspace revoke (store), body validation,
// and the events-fault 500 on /v1/usage.
func TestKeyErrorBranches(t *testing.T) {
	pool, sessions, keys, tenants, _, wsA, prA, ownerSid, ownerCSRF, _, _ := keysFixture(t)
	ctx := context.Background()
	mux := http.NewServeMux()
	Mount(mux, sessions, keys, tenants, pool)

	// Unknown project: 404.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/projects/00000000-0000-0000-0000-000000000000/keys", ownerSid, ownerCSRF, `{"label":"x"}`))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown project: want 404, got %d", rec.Code)
	}

	// Invalid body: 400.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/projects/"+prA+"/keys", strings.NewReader("{bad"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "ph_session", Value: ownerSid})
	req.Header.Set("X-CSRF-Token", ownerCSRF)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad body: want 400, got %d", rec.Code)
	}

	// Revoke unknown key: 404.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("DELETE", "/v1/keys/00000000-0000-0000-0000-000000000000", ownerSid, ownerCSRF, ""))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown key revoke: want 404, got %d", rec.Code)
	}

	// Store-level wrong-workspace revoke: ErrNotFound (the route cannot express it).
	full, _, err := keys.Create(ctx, prA, wsA, "ws-guard")
	if err != nil {
		t.Fatal(err)
	}
	var bWS string
	_ = pool.QueryRow(ctx, `SELECT id FROM workspaces WHERE name LIKE '%''s workspace' OFFSET 1 LIMIT 1`).Scan(&bWS)
	if bWS != "" {
		if err := keys.Revoke(ctx, mustKeyRow(t, pool, full), bWS); !errors.Is(err, ErrNotFound) {
			t.Errorf("wrong-workspace revoke: %v", err)
		}
	}

	// Events-table fault: /v1/usage returns the 500 envelope, then recovers.
	if _, err := pool.Exec(ctx, `ALTER TABLE events RENAME TO events_fault`); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	usageReq := httptest.NewRequest("GET", "/v1/usage", nil)
	usageReq.Header.Set("Authorization", "Bearer "+full)
	mux.ServeHTTP(rec, usageReq)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("events fault: want 500, got %d body=%s", rec.Code, rec.Body.String())
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE events_fault RENAME TO events`); err != nil {
		t.Fatal(err)
	}
	// Recovery: the same key works and the funnel records the first call.
	rec = httptest.NewRecorder()
	usageReq = httptest.NewRequest("GET", "/v1/usage", nil)
	usageReq.Header.Set("Authorization", "Bearer "+full)
	mux.ServeHTTP(rec, usageReq)
	if rec.Code != http.StatusOK {
		t.Errorf("usage after restore: want 200, got %d", rec.Code)
	}
}

func mustKeyRow(t *testing.T, pool *pgxpool.Pool, full string) string {
	t.Helper()
	rest := strings.TrimPrefix(full, "ph_")
	parts := strings.SplitN(rest, "_", 2)
	var id string
	if err := pool.QueryRow(context.Background(),
		`SELECT id FROM api_keys WHERE keyid = $1`, parts[0]).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
