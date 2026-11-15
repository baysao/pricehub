package authz

// Integration tests for the DB-backed resolver + Mount route. Gated on
// TEST_POSTGRES_DSN (CI suites job provides the postgres service container).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/auth"
)

func testPoolAuthz(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; integration tests skip")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// FromSession resolves the role from users.legacy_role through the session.
func TestFromSession(t *testing.T) {
	pool := testPoolAuthz(t)
	ctx := context.Background()
	store := auth.NewSessionStore(pool, time.Hour)
	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (google_sub, email, email_verified, legacy_role) VALUES ('sub-authz', 'admin@congty.vn', true, 'admin') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	id, _, err := store.Create(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	resolve := FromSession(store, pool)

	req := httptest.NewRequest("GET", "/v1/admin/ping", nil)
	req.AddCookie(&http.Cookie{Name: "ph_session", Value: id})
	role, err := resolve(req)
	if err != nil || role != RoleAdmin {
		t.Errorf("resolve: %v %q", err, role)
	}

	// No cookie: the resolver errors, and RequireRole turns that into 401.
	req2 := httptest.NewRequest("GET", "/v1/admin/ping", nil)
	if _, err := resolve(req2); err == nil {
		t.Error("resolver must error without a session")
	}
}

// Mount's wiring-proof route requires actionAdmin and returns the role.
func TestMountAdminPing(t *testing.T) {
	pool := testPoolAuthz(t)
	ctx := context.Background()
	store := auth.NewSessionStore(pool, time.Hour)
	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (google_sub, email, email_verified, legacy_role) VALUES ('sub-mount', 'owner@congty.vn', true, 'owner') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	id, _, _ := store.Create(ctx, userID)

	mux := http.NewServeMux()
	Mount(mux, store, pool)

	req := httptest.NewRequest("GET", "/v1/admin/ping", nil)
	req.AddCookie(&http.Cookie{Name: "ph_session", Value: id})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner on /v1/admin/ping: want 200, got %d", rec.Code)
	}
	var body struct {
		Data struct {
			Pong bool   `json:"pong"`
			Role string `json:"role"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Data.Pong || body.Data.Role != "owner" {
		t.Errorf("body wrong: %+v", body.Data)
	}
}
