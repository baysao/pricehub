package tenancy

// Route-level integration tests. Gated on TEST_POSTGRES_DSN (CI suites job
// provides the postgres service container). Migrations 0001+0002 applied here.

import (
	"context"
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
	"pricehub/core/internal/authz"
)

func tenancyPool(t *testing.T) *pgxpool.Pool {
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
	for _, f := range []string{"../../migrations/0001_users_sessions.up.sql", "../../migrations/0002_tenancy.up.sql"} {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil && !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), "TRUNCATE projects, memberships, workspaces, sessions, users CASCADE")
		pool.Close()
	})
	return pool
}

func tenancyFixture(t *testing.T) (*pgxpool.Pool, *auth.SessionStore, *TenantStore, string, string) {
	t.Helper()
	pool := tenancyPool(t)
	sessions := auth.NewSessionStore(pool, time.Hour)
	store := NewTenantStore(pool)
	ctx := context.Background()
	var ownerID, memberID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-owner', 'owner@congty.vn', true) RETURNING id`).Scan(&ownerID)
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-member', 'dev@congty.vn', true) RETURNING id`).Scan(&memberID)
	ws, _, _, err := store.ProvisionSignup(ctx, ownerID, "owner@congty.vn")
	if err != nil || ws.Role != authz.RoleOwner {
		t.Fatalf("provision: %v ws=%+v", err, ws)
	}
	sid, csrf, err := sessions.Create(ctx, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	return pool, sessions, store, sid, csrf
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

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("body not JSON: %s", rec.Body.String())
	}
	return m
}

func TestProvisionSignupIdempotent(t *testing.T) {
	pool := tenancyPool(t)
	store := NewTenantStore(pool)
	ctx := context.Background()
	var userID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-p1', 'fresh@congty.vn', true) RETURNING id`).Scan(&userID)

	ws, pr, created, err := store.ProvisionSignup(ctx, userID, "fresh@congty.vn")
	if err != nil || !created {
		t.Fatalf("first provision: created=%v err=%v", created, err)
	}
	if ws.Name == "" || pr.Name != "default" || ws.Role != authz.RoleOwner {
		t.Fatalf("provisioned wrong: ws=%+v pr=%+v", ws, pr)
	}
	_, _, created2, _ := store.ProvisionSignup(ctx, userID, "fresh@congty.vn")
	if created2 {
		t.Error("re-login must not create a second workspace")
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM workspaces WHERE created_by = $1`, userID).Scan(&n)
	if n != 1 {
		t.Errorf("workspace count: %d", n)
	}
}

func TestMemberFlows(t *testing.T) {
	pool, sessions, store, ownerSid, ownerCSRF := tenancyFixture(t)
	ctx := context.Background()

	// Owner's workspace id from the fixture provisioning.
	var wsID string
	var ownerID string
	_ = pool.QueryRow(ctx, `SELECT id, created_by FROM workspaces LIMIT 1`).Scan(&wsID, &ownerID)
	var devID string
	_ = pool.QueryRow(ctx, `SELECT id FROM users WHERE google_sub = 'sub-member'`).Scan(&devID)

	mux := http.NewServeMux()
	Mount(mux, sessions, store)

	// Add member requires CSRF: missing header 403.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/workspaces/"+wsID+"/members", ownerSid, "",
		`{"email":"dev@congty.vn","role":"developer"}`))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF: want 403, got %d body=%s", rec.Code, rec.Body.String())
	}

	// Unknown email 404.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/workspaces/"+wsID+"/members", ownerSid, ownerCSRF,
		`{"email":"nobody@congty.vn","role":"developer"}`))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown email: want 404, got %d", rec.Code)
	}

	// Owner adds developer (happy).
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/workspaces/"+wsID+"/members", ownerSid, ownerCSRF,
		`{"email":"dev@congty.vn","role":"developer"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("add member: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	// Developer session: member list denied (403), projects readable (200).
	devSid, devCSRF, _ := sessions.Create(ctx, devID)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/workspaces/"+wsID+"/members", devSid, "", ""))
	if rec.Code != http.StatusForbidden {
		t.Errorf("developer lists members: want 403, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/workspaces/"+wsID+"/projects", devSid, "", ""))
	if rec.Code != http.StatusOK {
		t.Errorf("developer lists projects: want 200, got %d", rec.Code)
	}

	// Developer session cannot add members (403 before store).
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/workspaces/"+wsID+"/members", devSid, devCSRF,
		`{"email":"x@congty.vn","role":"viewer"}`))
	if rec.Code != http.StatusForbidden {
		t.Errorf("developer adds member: want 403, got %d", rec.Code)
	}

	// Last-owner protection: owner demotes self -> 409.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("PATCH", "/v1/workspaces/"+wsID+"/members/"+ownerID, ownerSid, ownerCSRF,
		`{"role":"developer"}`))
	if rec.Code != http.StatusConflict {
		t.Errorf("last-owner demotion: want 409, got %d", rec.Code)
	}

	// Add a second owner directly (store-level), then owner demotes self fine.
	if err := store.ChangeMemberRole(ctx, wsID, devID, "owner"); err != nil {
		t.Fatalf("grant owner: %v", err)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("PATCH", "/v1/workspaces/"+wsID+"/members/"+ownerID, ownerSid, ownerCSRF,
		`{"role":"viewer"}`))
	if rec.Code != http.StatusOK {
		t.Errorf("demote with second owner: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	// Role persisted.
	var role string
	_ = pool.QueryRow(ctx, `SELECT role FROM memberships WHERE workspace_id = $1 AND user_id = $2`, wsID, ownerID).Scan(&role)
	if role != "viewer" {
		t.Errorf("role not persisted: %q", role)
	}

	// Projects: the demoted owner is now a viewer, so the second owner (dev)
	// drives the create + duplicate-409 checks with their own session.
	devOwnerSid, devOwnerCSRF, _ := sessions.Create(ctx, devID)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/workspaces/"+wsID+"/projects", ownerSid, "", ""))
	if rec.Code != http.StatusOK {
		t.Errorf("viewer lists projects: want 200, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/workspaces/"+wsID+"/projects", ownerSid, ownerCSRF, `{"name":"alerts"}`))
	if rec.Code != http.StatusForbidden {
		t.Errorf("viewer creates project: want 403, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/workspaces/"+wsID+"/projects", devOwnerSid, devOwnerCSRF, `{"name":"alerts"}`))
	if rec.Code != http.StatusOK {
		t.Errorf("create project: want 200, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("POST", "/v1/workspaces/"+wsID+"/projects", devOwnerSid, devOwnerCSRF, `{"name":"alerts"}`))
	if rec.Code != http.StatusConflict {
		t.Errorf("duplicate project: want 409, got %d", rec.Code)
	}

	// Owner lists members: 200 (ListMembers).
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/workspaces/"+wsID+"/members", devOwnerSid, "", ""))
	if rec.Code != http.StatusOK {
		t.Errorf("owner lists members: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	// GET /v1/workspaces: the demoted owner still belongs (viewer role row).
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/workspaces", ownerSid, "", ""))
	if rec.Code != http.StatusOK {
		t.Errorf("list my workspaces: want 200, got %d", rec.Code)
	}
	var wsBody struct {
		Data struct {
			Workspaces []struct{ Role string } `json:"workspaces"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &wsBody)
	if len(wsBody.Data.Workspaces) != 1 || wsBody.Data.Workspaces[0].Role != "viewer" {
		t.Errorf("workspaces wrong: %+v", wsBody.Data)
	}

	// AnyAdminRole: the viewer resolves empty; the owner resolves owner.
	if role, err := store.AnyAdminRole(ctx, ownerID); err != nil || role != "" {
		t.Errorf("viewer AnyAdminRole: %q %v", role, err)
	}
	if role, err := store.AnyAdminRole(ctx, devID); err != nil || role != "owner" {
		t.Errorf("owner AnyAdminRole: %q %v", role, err)
	}

	// RemoveMember: devID is now the SOLE owner (ownerID was demoted to viewer),
	// so the guard correctly 409s; the sole owner re-promotes ownerID first,
	// then the removal succeeds with two owners present.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("DELETE", "/v1/workspaces/"+wsID+"/members/"+devID, devOwnerSid, devOwnerCSRF, ""))
	if rec.Code != http.StatusConflict {
		t.Errorf("remove sole owner: want 409, got %d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("PATCH", "/v1/workspaces/"+wsID+"/members/"+ownerID, devOwnerSid, devOwnerCSRF, `{"role":"owner"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("sole owner re-promotes first owner: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("DELETE", "/v1/workspaces/"+wsID+"/members/"+devID, devOwnerSid, devOwnerCSRF, ""))
	if rec.Code != http.StatusOK {
		t.Errorf("remove member: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqJSON("GET", "/v1/workspaces/"+wsID+"/projects", devOwnerSid, "", ""))
	if rec.Code != http.StatusForbidden {
		t.Errorf("removed member reads projects: want 403, got %d", rec.Code)
	}
}

// Error branches across the member/project surface: store-level guards that the
// route layer maps to envelopes, plus body-validation and email-local-part.
func TestTenancyErrorBranches(t *testing.T) {
	pool := tenancyPool(t)
	store := NewTenantStore(pool)
	ctx := context.Background()
	var ownerID, otherID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-eb1', 'eb1@congty.vn', true) RETURNING id`).Scan(&ownerID)
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-eb2', 'eb2@congty.vn', true) RETURNING id`).Scan(&otherID)
	ws, _, _, _ := store.ProvisionSignup(ctx, ownerID, "eb1@congty.vn")
	wsID := ws.ID

	// AddMember guards: owner role forbidden; invalid role forbidden.
	if _, err := store.AddMember(ctx, wsID, "eb2@congty.vn", "owner"); !errors.Is(err, ErrOwnerProtected) {
		t.Errorf("add owner role: %v", err)
	}
	if _, err := store.AddMember(ctx, wsID, "eb2@congty.vn", "superuser"); !errors.Is(err, ErrOwnerProtected) {
		t.Errorf("invalid role: %v", err)
	}
	if _, err := store.AddMember(ctx, wsID, "eb2@congty.vn", "developer"); err != nil {
		t.Fatalf("add developer: %v", err)
	}

	// ChangeMemberRole: invalid role; unknown member.
	if err := store.ChangeMemberRole(ctx, wsID, otherID, "superuser"); !errors.Is(err, ErrOwnerProtected) {
		t.Errorf("invalid role change: %v", err)
	}
	if err := store.ChangeMemberRole(ctx, wsID, "00000000-0000-0000-0000-000000000000", "viewer"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown member change: %v", err)
	}
	// RemoveMember: unknown member.
	if err := store.RemoveMember(ctx, wsID, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown member remove: %v", err)
	}

	// ProvisionSignup with an email lacking @: the local part is the whole string.
	var uid2 string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-eb3', 'bare', true) RETURNING id`).Scan(&uid2)
	ws2, _, created, err := store.ProvisionSignup(ctx, uid2, "bare")
	if err != nil || !created || !strings.Contains(ws2.Name, "bare") {
		t.Errorf("bare email provisioning: %v %+v", err, ws2)
	}

	// HTTP layer: invalid JSON body 400; unknown email 404 through the route.
	sessions := auth.NewSessionStore(pool, time.Hour)
	ownerSid, ownerCSRF, _ := sessions.Create(ctx, ownerID)
	mux := http.NewServeMux()
	Mount(mux, sessions, store)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/workspaces/"+wsID+"/members", strings.NewReader("{not json"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "ph_session", Value: ownerSid})
	req.Header.Set("X-CSRF-Token", ownerCSRF)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid body: want 400, got %d", rec.Code)
	}

	// Body-validation branches: project POST and member PATCH with bad JSON.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/v1/workspaces/"+wsID+"/projects", strings.NewReader("{bad"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "ph_session", Value: ownerSid})
	req.Header.Set("X-CSRF-Token", ownerCSRF)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("project bad body: want 400, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("PATCH", "/v1/workspaces/"+wsID+"/members/"+otherID, strings.NewReader("{bad"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "ph_session", Value: ownerSid})
	req.Header.Set("X-CSRF-Token", ownerCSRF)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("member bad body: want 400, got %d", rec.Code)
	}

	// Non-member caller on a write route: 403 without revealing the workspace.
	var stranger string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-stranger', 'stranger@congty.vn', true) RETURNING id`).Scan(&stranger)
	strangerSid, strangerCSRF, _ := sessions.Create(ctx, stranger)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/v1/workspaces/"+wsID+"/members", strings.NewReader(`{"email":"eb2@congty.vn","role":"viewer"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "ph_session", Value: strangerSid})
	req.Header.Set("X-CSRF-Token", strangerCSRF)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("stranger write: want 403, got %d", rec.Code)
	}
}

// Failure branches, covered with real faults: rename a table away, watch the
// route return the 500 envelope, put it back, confirm normal operation.
func TestTenancyFailureBranches(t *testing.T) {
	pool := tenancyPool(t)
	sessions := auth.NewSessionStore(pool, time.Hour)
	store := NewTenantStore(pool)
	ctx := context.Background()
	var ownerID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-fb1', 'fb1@congty.vn', true) RETURNING id`).Scan(&ownerID)
	ws, _, _, err := store.ProvisionSignup(ctx, ownerID, "fb1@congty.vn")
	if err != nil {
		t.Fatal(err)
	}
	sid, csrf, _ := sessions.Create(ctx, ownerID)
	mux := http.NewServeMux()
	Mount(mux, sessions, store)

	if _, err := pool.Exec(ctx, `ALTER TABLE memberships RENAME TO memberships_fault`); err != nil {
		t.Fatal(err)
	}
	faultReq := func(method, path string, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "ph_session", Value: sid})
		req.Header.Set("X-CSRF-Token", csrf)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	for _, c := range []struct {
		method, path, body string
	}{
		{"GET", "/v1/workspaces/" + ws.ID + "/members", ""},
		{"POST", "/v1/workspaces/" + ws.ID + "/members", `{"email":"fb2@congty.vn","role":"viewer"}`},
		{"PATCH", "/v1/workspaces/" + ws.ID + "/members/" + ownerID, `{"role":"admin"}`},
		{"DELETE", "/v1/workspaces/" + ws.ID + "/members/" + ownerID, ""},
	} {
		rec := faultReq(c.method, c.path, c.body)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s fault: want 500, got %d body=%s", c.method, rec.Code, rec.Body.String())
		}
		var env struct {
			Errors []struct{ Code string } `json:"errors"`
			Meta   struct {
				RequestID string `json:"request_id"`
			} `json:"meta"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if len(env.Errors) != 1 || env.Errors[0].Code != "internal" || env.Meta.RequestID == "" {
			t.Errorf("500 envelope wrong: %+v", env.Errors)
		}
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE memberships_fault RENAME TO memberships`); err != nil {
		t.Fatal(err)
	}

	// Projects-table fault: reads and writes 500 through the same envelope.
	if _, err := pool.Exec(ctx, `ALTER TABLE projects RENAME TO projects_fault`); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		method, path, body string
	}{
		{"GET", "/v1/workspaces/" + ws.ID + "/projects", ""},
		{"POST", "/v1/workspaces/" + ws.ID + "/projects", `{"name":"fault"}`},
	} {
		rec := faultReq(c.method, c.path, c.body)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("projects fault %s: want 500, got %d body=%s", c.method, rec.Code, rec.Body.String())
		}
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE projects_fault RENAME TO projects`); err != nil {
		t.Fatal(err)
	}

	// Provisioning failure branch: projects table gone -> error, then restored.
	if _, err := pool.Exec(ctx, `ALTER TABLE projects RENAME TO projects_fault`); err != nil {
		t.Fatal(err)
	}
	var uid string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-fb2', 'fb2@congty.vn', true) RETURNING id`).Scan(&uid)
	if _, _, _, err := store.ProvisionSignup(ctx, uid, "fb2@congty.vn"); err == nil {
		t.Error("provisioning must fail while projects is missing")
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE projects_fault RENAME TO projects`); err != nil {
		t.Fatal(err)
	}
	// After restore: the same user provisions cleanly (their first attempt rolled back).
	_, _, created, err := store.ProvisionSignup(ctx, uid, "fb2@congty.vn")
	if err != nil || !created {
		t.Errorf("provisioning after restore: created=%v err=%v", created, err)
	}
	_ = csrf
	_ = ctx
}
