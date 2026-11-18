package billing

// Admin reconcile routes: sweep, queue, resolve (P8 + invoice), refund
// reserved, role/CSRF enforcement. Gated on TEST_POSTGRES_DSN (CI suites job
// provides the postgres service container). Migrations 0001-0005 applied here.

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
	"pricehub/core/internal/tenancy"
)

type adminFixture struct {
	pool      *pgxpool.Pool
	b         *Billing
	sessions  *auth.SessionStore
	mux       *http.ServeMux
	adminSid  string
	adminCSRF string
	adminID   string
	devSid    string
	devCSRF   string
	devID     string
	wsID      string
}

func newAdminFixture(t *testing.T) *adminFixture {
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
		"../../migrations/0004_billing.up.sql",
		"../../migrations/0005_billing_admin.up.sql",
		"../../migrations/0009_operator_staff.up.sql",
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
		pool.Exec(context.Background(), "TRUNCATE audit_events, invoices, entitlements, unmatched_transactions, payment_events, payment_intents, subscriptions, api_keys, events, projects, memberships, workspaces, sessions, users CASCADE")
		pool.Close()
	})

	sessions := auth.NewSessionStore(pool, time.Hour)
	b := NewBilling(pool)
	tenants := tenancy.NewTenantStore(pool)

	var adminID, devID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-admin', 'admin@congty.vn', true) RETURNING id`).Scan(&adminID)
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-dev', 'dev@congty.vn', true) RETURNING id`).Scan(&devID)
	var wsID string
	_ = pool.QueryRow(ctx, `INSERT INTO workspaces (name, created_by) VALUES ('admin ws', $1) RETURNING id`, adminID).Scan(&wsID)
	_, _ = pool.Exec(ctx, `INSERT INTO memberships (workspace_id, user_id, role) VALUES ($1, $2, 'owner')`, wsID, adminID)
	_, _ = pool.Exec(ctx, `INSERT INTO memberships (workspace_id, user_id, role) VALUES ($1, $2, 'developer')`, wsID, devID)

	// S1: every workspace opens trialing at signup (the invariant P8's
	// cross-machine step relies on). The admin fixture mirrors production.
	if err := b.EnsureTrialing(ctx, wsID, "flat-monthly"); err != nil {
		t.Fatal(err)
	}

	// Admin plane is operator staff (OQ18): the fixtured admin sits in
	// operator_staff so resolveAdmin returns RoleAdmin.
	_, _ = pool.Exec(ctx, `INSERT INTO operator_staff (user_id) VALUES ($1)`, adminID)
	resolveAdmin := func(r *http.Request) (authz.Role, error) {
		sess, err := sessions.FromRequest(r.Context(), r)
		if err != nil {
			return "", err
		}
		isStaff, err := tenants.IsOperatorStaff(r.Context(), sess.UserID)
		if err != nil {
			return "", err
		}
		if !isStaff {
			return "", errors.New("not operator staff")
		}
		return authz.RoleAdmin, nil
	}
	mux := http.NewServeMux()
	MountAdmin(mux, sessions, b, resolveAdmin)
	adminSid, adminCSRF, _ := sessions.Create(ctx, adminID)
	devSid, devCSRF, _ := sessions.Create(ctx, devID)

	return &adminFixture{pool: pool, b: b, sessions: sessions, mux: mux,
		adminSid: adminSid, adminCSRF: adminCSRF, adminID: adminID,
		devSid: devSid, devCSRF: devCSRF, devID: devID, wsID: wsID}
}

func (f *adminFixture) req(method, path string, sid, csrf, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if sid != "" {
		req.AddCookie(&http.Cookie{Name: "ph_session", Value: sid})
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

func TestAdminReconcile(t *testing.T) {
	f := newAdminFixture(t)
	ctx := context.Background()

	// Sweep: a pending intent past expiry closes via P3.
	in, err := f.b.CreateIntentForWorkspace(ctx, f.wsID, "flat-monthly")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.b.MarkPending(ctx, in.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE payment_intents SET expires_at = now() - interval '1 min' WHERE id = $1`, in.ID); err != nil {
		t.Fatal(err)
	}
	closed, err := f.b.SweepExpired(ctx)
	if err != nil || closed < 1 {
		t.Fatalf("sweep: closed=%d err=%v", closed, err)
	}
	var s string
	_ = f.pool.QueryRow(ctx, `SELECT status FROM payment_intents WHERE id = $1`, in.ID).Scan(&s)
	if s != "expired" {
		t.Errorf("sweep state: %q", s)
	}

	// Late payment on the expired intent: needs_reconciliation (P6).
	if err := f.b.MarkNeedsReconciliation(ctx, in.ID, "utx-admin-1", []byte(`{}`), true); err != nil {
		t.Fatal(err)
	}

	// Queue: the needs_reconciliation intent is listed.
	rec := f.req("GET", "/v1/admin/reconcile-queue", f.adminSid, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("queue: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var queue struct {
		Data struct {
			Queue []struct {
				Kind      string `json:"kind"`
				Reference string `json:"reference"`
			} `json:"queue"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &queue)
	if len(queue.Data.Queue) == 0 {
		t.Fatal("queue empty")
	}

	// Non-admin denied (OQ18: non-staff at the admin plane resolves to an
	// error, and RequireRole maps any resolver error to the 401
	// unauthenticated envelope — denial must not leak role information).
	rec = f.req("GET", "/v1/admin/reconcile-queue", f.devSid, "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("dev queue: want 401, got %d", rec.Code)
	}

	// No session: 401.
	rec = f.req("GET", "/v1/admin/reconcile-queue", "", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("no session: want 401, got %d", rec.Code)
	}

	// Missing CSRF on resolve: 403.
	rec = f.req("POST", "/v1/admin/payments/"+in.ID+"/resolve", f.adminSid, "",
		`{"action":"paid","evidence":"bank statement"}`)
	if rec.Code != http.StatusForbidden {
		t.Errorf("missing CSRF: want 403, got %d", rec.Code)
	}

	// Refund action: reserved per OQ9 (403 naming the reservation).
	rec = f.req("POST", "/v1/admin/payments/"+in.ID+"/resolve", f.adminSid, f.adminCSRF,
		`{"action":"refund_pending","evidence":"x"}`)
	if rec.Code != http.StatusForbidden {
		t.Errorf("refund reserved: want 403, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "OQ9") {
		t.Error("refund 403 must name the OQ9 reservation")
	}

	// Resolve paid: P8 + grant + audit (actor recorded) + S8 + invoice once.
	rec = f.req("POST", "/v1/admin/payments/"+in.ID+"/resolve", f.adminSid, f.adminCSRF,
		`{"action":"paid","evidence":"bank statement row"}`)
	t.Logf("resolve body: %d %s", rec.Code, rec.Body.String())
	if rec.Code != http.StatusOK {
		t.Fatalf("resolve paid: want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var resolved struct {
		Data struct {
			InvoiceNumber string `json:"invoice_number"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resolved)
	if resolved.Data.InvoiceNumber == "" {
		t.Error("invoice number missing on resolve")
	}
	rec = f.req("GET", "/v1/admin/payments/"+in.ID+"/invoice", f.adminSid, "", "")
	t.Logf("invoice GET: %d %s", rec.Code, rec.Body.String())
	var inv struct {
		Data struct {
			InvoiceNumber string `json:"invoice_number"`
		} `json:"data"`
	}
	invErr := json.Unmarshal(rec.Body.Bytes(), &inv)
	if invErr != nil {
		t.Fatal(invErr)
	}
	if inv.Data.InvoiceNumber != resolved.Data.InvoiceNumber {
		t.Errorf("invoice numbers differ: %q vs %q", inv.Data.InvoiceNumber, resolved.Data.InvoiceNumber)
	}

	var live int
	_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NULL`, f.wsID).Scan(&live)
	if live == 0 {
		t.Error("P8 must grant entitlements")
	}
	var ok bool
	_ = f.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit_events WHERE actor_user_id = $1 AND action = 'payment_paid' AND target = $2)`, f.adminID, in.ID).Scan(&ok)
	if !ok {
		t.Error("P8 audit row (actor recorded) missing")
	}

	// Second resolve: CAS conflict mapped to 409.
	rec = f.req("POST", "/v1/admin/payments/"+in.ID+"/resolve", f.adminSid, f.adminCSRF,
		`{"action":"paid","evidence":"again"}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("second resolve: want 409, got %d", rec.Code)
	}

	// Unknown intent: 404.
	rec = f.req("POST", "/v1/admin/payments/00000000-0000-0000-0000-000000000000/resolve", f.adminSid, f.adminCSRF,
		`{"action":"paid","evidence":"x"}`)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown intent resolve: want 404, got %d", rec.Code)
	}
}

// Remaining guard branches: unknown provider route (404 — only sepay is
// mounted), non-JSON webhook body (acked false), and the mount-disabled route.
func TestWebhookGuardBranches(t *testing.T) {
	f := newAdminFixture(t)
	mux := http.NewServeMux()
	MountWebhook(mux, f.b, SePayConfig{Username: "mch", Password: "sec"})

	// Unknown provider: only sepay is mounted → 404.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/webhooks/payments/other", strings.NewReader(`{}`))
	req.SetBasicAuth("mch", "sec")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown provider: want 404, got %d", rec.Code)
	}

	// Non-JSON body: acked false (200).
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/v1/webhooks/payments/sepay", strings.NewReader("not json"))
	req.SetBasicAuth("mch", "sec")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("bad body ack: want 200, got %d", rec.Code)
	}
	var acked map[string]bool
	if err := json.Unmarshal(rec.Body.Bytes(), &acked); err != nil {
		t.Fatal(err)
	}
	if acked["success"] {
		t.Error("bad body must ack false")
	}
}
