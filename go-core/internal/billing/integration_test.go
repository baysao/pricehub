package billing

// Machine-level integration tests: every exercised edge driven through the CAS
// transition function, invalid transitions rejected, entitlement side-effects
// verified. Gated on TEST_POSTGRES_DSN (CI suites job provides postgres).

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

func billingFixture(t *testing.T) (*pgxpool.Pool, *Billing, string, string) {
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

	var ownerID, wsID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-bill', 'bill@congty.vn', true) RETURNING id`).Scan(&ownerID)
	_ = pool.QueryRow(ctx, `INSERT INTO workspaces (name, created_by) VALUES ('bill ws', $1) RETURNING id`, ownerID).Scan(&wsID)
	b := NewBilling(pool)
	if err := b.EnsureTrialing(ctx, wsID, "flat-monthly"); err != nil {
		t.Fatalf("EnsureTrialing: %v", err)
	}
	return pool, b, ownerID, wsID
}

func newIntent(t *testing.T, b *Billing, wsID string) Intent {
	t.Helper()
	in, err := b.CreateIntentForWorkspace(context.Background(), wsID, "flat-monthly")
	if err != nil {
		t.Fatal(err)
	}
	return in
}

func intentStatus(t *testing.T, pool *pgxpool.Pool, id string) string {
	t.Helper()
	var s string
	if err := pool.QueryRow(context.Background(),
		`SELECT status FROM payment_intents WHERE id = $1`, id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSeedAndCreateIntent(t *testing.T) {
	pool, b, _, wsID := billingFixture(t)
	ctx := context.Background()

	// Seed exactly once even across re-apply.
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM plan_versions pv JOIN plans p ON p.id = pv.plan_id WHERE p.code = 'flat-monthly' AND pv.version = 1`).Scan(&n)
	if n != 1 {
		t.Fatalf("seed rows: %d", n)
	}

	in := newIntent(t, b, wsID)
	if in.AmountMinor != 750000 || in.Currency != "VND" || in.Status != "created" {
		t.Errorf("intent fields wrong: %+v", in)
	}
	if !strings.HasPrefix(in.OrderCode, "PH1-") {
		t.Errorf("order_code missing env prefix: %q", in.OrderCode)
	}

	// Amount+currency locked: a second intent carries the same locked values.
	in2 := newIntent(t, b, wsID)
	if in2.AmountMinor != in.AmountMinor || in2.Currency != in.Currency {
		t.Error("plan version values drifted between intents")
	}
	if in.OrderCode == in2.OrderCode {
		t.Error("order codes must be unique per intent")
	}
}

func TestPaymentMachineEdges(t *testing.T) {
	pool, b, adminID, wsID := billingFixture(t)
	ctx := context.Background()

	t.Run("P1->P2 paid with side-effects", func(t *testing.T) {
		in := newIntent(t, b, wsID)
		if err := b.MarkPending(ctx, in.ID); err != nil {
			t.Fatal(err)
		}
		if s := intentStatus(t, pool, in.ID); s != "pending" {
			t.Fatalf("P1: %q", s)
		}
		applied, err := b.RecordPaymentEventAndMarkPaid(ctx, in.ID, "ptx-001", []byte(`{"raw":1}`), true, nil)
		if err != nil || !applied {
			t.Fatalf("P2: applied=%v err=%v", applied, err)
		}
		if s := intentStatus(t, pool, in.ID); s != "paid" {
			t.Fatalf("P2: %q", s)
		}

		// Side-effect: all-feeds sentinel entitlement granted.
		var feed string
		_ = pool.QueryRow(ctx,
			`SELECT feed_id FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NULL`, wsID).Scan(&feed)
		if feed != "*" {
			t.Errorf("entitlement sentinel: %q", feed)
		}

		// Side-effect: audit row on the system path.
		var audits int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE action = 'payment_paid' AND target = $1`, in.ID).Scan(&audits)
		if audits != 1 {
			t.Errorf("audit rows: %d", audits)
		}

		// Cross-machine: subscription S2 trialing->active, period extended.
		sub, _ := b.SubscriptionFor(ctx, wsID)
		if sub.Status != "active" {
			t.Errorf("subscription: %q", sub.Status)
		}
		if sub.PeriodEnd.Before(time.Now().Add(20 * 24 * time.Hour)) {
			t.Errorf("period not extended: %v", sub.PeriodEnd)
		}
	})

	t.Run("P13 duplicate webhook idempotent", func(t *testing.T) {
		in := newIntent(t, b, wsID)
		_ = b.MarkPending(ctx, in.ID)
		applied, err := b.RecordPaymentEventAndMarkPaid(ctx, in.ID, "ptx-dup", []byte(`{}`), true, nil)
		if err != nil || !applied {
			t.Fatalf("first: applied=%v err=%v", applied, err)
		}
		applied, err = b.RecordPaymentEventAndMarkPaid(ctx, in.ID, "ptx-dup", []byte(`{}`), true, nil)
		if err != nil || applied {
			t.Fatalf("duplicate: applied=%v err=%v (must be no-op)", applied, err)
		}
		if s := intentStatus(t, pool, in.ID); s != "paid" {
			t.Errorf("state after duplicate: %q", s)
		}
		var n int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM payment_events WHERE provider_transaction_id = 'ptx-dup'`).Scan(&n)
		if n != 1 {
			t.Errorf("duplicate event rows: %d", n)
		}
	})

	t.Run("P3 expiry + P6 late payment", func(t *testing.T) {
		in := newIntent(t, b, wsID)
		_ = b.MarkPending(ctx, in.ID)
		if err := b.ExpirePending(ctx, in.ID); err != nil {
			t.Fatal(err)
		}
		if s := intentStatus(t, pool, in.ID); s != "expired" {
			t.Fatalf("P3: %q", s)
		}
		if err := b.MarkNeedsReconciliation(ctx, in.ID, "ptx-late", []byte(`{}`), true); err != nil {
			t.Fatal(err)
		}
		if s := intentStatus(t, pool, in.ID); s != "needs_reconciliation" {
			t.Errorf("P6: %q", s)
		}
	})

	t.Run("P4 mismatch from pending", func(t *testing.T) {
		in := newIntent(t, b, wsID)
		_ = b.MarkPending(ctx, in.ID)
		if err := b.MarkNeedsReconciliation(ctx, in.ID, "ptx-mismatch", []byte(`{}`), false); err != nil {
			t.Fatal(err)
		}
		if s := intentStatus(t, pool, in.ID); s != "needs_reconciliation" {
			t.Errorf("P4: %q", s)
		}
	})

	t.Run("P5 failed", func(t *testing.T) {
		in := newIntent(t, b, wsID)
		_ = b.MarkPending(ctx, in.ID)
		if err := b.MarkFailed(ctx, in.ID); err != nil {
			t.Fatal(err)
		}
		if s := intentStatus(t, pool, in.ID); s != "failed" {
			t.Errorf("P5: %q", s)
		}
	})

	t.Run("P7 cancel from created", func(t *testing.T) {
		in := newIntent(t, b, wsID)
		if err := b.Cancel(ctx, in.ID); err != nil {
			t.Fatal(err)
		}
		if s := intentStatus(t, pool, in.ID); s != "cancelled" {
			t.Errorf("P7: %q", s)
		}
	})

	t.Run("P8 admin resolve with mandatory audit + S8", func(t *testing.T) {
		// Dedicated workspace: the fixture's subscription is already active from
		// the earlier paid subtest; S8 (expired->active) needs a fresh trial.
		var userID2, wsID2 string
		_ = pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-p8', 'p8@congty.vn', true) RETURNING id`).Scan(&userID2)
		_ = pool.QueryRow(ctx, `INSERT INTO workspaces (name, created_by) VALUES ('p8 ws', $1) RETURNING id`, userID2).Scan(&wsID2)
		if err := b.EnsureTrialing(ctx, wsID2, "flat-monthly"); err != nil {
			t.Fatal(err)
		}
		in := newIntent(t, b, wsID2)
		_ = b.MarkPending(ctx, in.ID)
		if err := b.ExpirePending(ctx, in.ID); err != nil {
			t.Fatal(err)
		}
		if err := b.MarkNeedsReconciliation(ctx, in.ID, "ptx-admin", []byte(`{}`), true); err != nil {
			t.Fatal(err)
		}
		// Expire the trial first so S8 (expired->active) is the cross-machine edge.
		if err := b.TrialExpire(ctx, wsID2); err != nil {
			t.Fatal(err)
		}
		if err := b.AdminResolvePaid(ctx, in.ID, adminID); err != nil {
			t.Fatal(err)
		}
		if s := intentStatus(t, pool, in.ID); s != "paid" {
			t.Errorf("P8: %q", s)
		}
		var ok bool
		_ = pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit_events WHERE actor_user_id = $1 AND action = 'payment_paid' AND target = $2)`, adminID, in.ID).Scan(&ok)
		if !ok {
			t.Error("P8 audit row (actor recorded) missing")
		}
		sub, _ := b.SubscriptionFor(ctx, wsID2)
		if sub.Status != "active" {
			t.Errorf("S8: %q", sub.Status)
		}
	})

	t.Run("CAS conflict: P2 driven twice from pending", func(t *testing.T) {
		in := newIntent(t, b, wsID)
		_ = b.MarkPending(ctx, in.ID)
		applied, err := b.RecordPaymentEventAndMarkPaid(ctx, in.ID, "ptx-cas", []byte(`{}`), true, nil)
		if err != nil || !applied {
			t.Fatalf("first P2: applied=%v err=%v", applied, err)
		}
		// A second webhook with a DIFFERENT transaction id on the same (already paid)
		// intent: the CAS rejects the transition from 'pending'...
		if err := b.MarkNeedsReconciliation(ctx, in.ID, "ptx-cas-2", []byte(`{}`), false); err == nil {
			t.Error("invalid from-state transition accepted")
		}
	})

	t.Run("invalid transitions rejected", func(t *testing.T) {
		in := newIntent(t, b, wsID) // created
		if err := b.ExpirePending(ctx, in.ID); err == nil {
			t.Error("P3 from created must reject")
		}
		if err := b.MarkFailed(ctx, in.ID); err == nil {
			t.Error("P5 from created must reject")
		}
	})
}

func TestSubscriptionMachineEdges(t *testing.T) {
	pool, b, _, wsID := billingFixture(t)
	ctx := context.Background()

	// S1: trialing row exists from the fixture.
	sub, err := b.SubscriptionFor(ctx, wsID)
	if err != nil || sub.Status != "trialing" {
		t.Fatalf("S1: %q %v", sub.Status, err)
	}

	// S3: trial expiry revokes entitlements (zero-grace dark). The grant comes
	// from a direct entitlement INSERT: paying would move the subscription to
	// active, and S3's precondition is a trialing row with entitlements to revoke.
	if _, err := pool.Exec(ctx,
		`INSERT INTO entitlements (workspace_id, feed_id, capability, region)
		 VALUES ($1, '*', 'quotes', 'VN') ON CONFLICT DO NOTHING`, wsID); err != nil {
		t.Fatal(err)
	}
	if err := b.TrialExpire(ctx, wsID); err != nil {
		t.Fatal(err)
	}
	sub, _ = b.SubscriptionFor(ctx, wsID)
	if sub.Status != "expired" {
		t.Fatalf("S3: %q", sub.Status)
	}
	var revoked int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NOT NULL`, wsID).Scan(&revoked)
	if revoked == 0 {
		t.Error("S3 must revoke entitlements")
	}

	// S8: expired -> active on payment (entitlements re-granted).
	in := newIntent(t, b, wsID)
	_ = b.MarkPending(ctx, in.ID)
	applied, err := b.RecordPaymentEventAndMarkPaid(ctx, in.ID, "ptx-reactivate", []byte(`{}`), true, nil)
	if err != nil || !applied {
		t.Fatalf("reactivate: applied=%v err=%v", applied, err)
	}
	sub, _ = b.SubscriptionFor(ctx, wsID)
	if sub.Status != "active" {
		t.Fatalf("S8: %q", sub.Status)
	}
	var live int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NULL`, wsID).Scan(&live)
	if live == 0 {
		t.Error("S8 must re-grant entitlements")
	}

	// S5: period_end unpaid -> past_due; S7: window elapsed -> expired + dark.
	_ = b.PastDueOpen(ctx, wsID)
	sub, _ = b.SubscriptionFor(ctx, wsID)
	if sub.Status != "past_due" {
		t.Errorf("S5: %q", sub.Status)
	}
	if err := b.PastDueExpire(ctx, wsID); err != nil {
		t.Fatal(err)
	}
	sub, _ = b.SubscriptionFor(ctx, wsID)
	if sub.Status != "expired" {
		t.Errorf("S7: %q", sub.Status)
	}
}

func TestReservedEdgesPresent(t *testing.T) {
	// R2 in executable form: reserved rows exist in the machine tables with
	// Exercised=false, and the helper functions exist (compile-time presence
	// via the reserved edge list below is the check).
	pe, se := paymentEdges(), subscriptionEdges()
	reserved := map[string]bool{}
	for _, e := range pe {
		if !e.Exercised {
			reserved[e.ID] = true
		}
	}
	for _, e := range se {
		if !e.Exercised {
			reserved[e.ID] = true
		}
	}
	for _, id := range []string{"P9", "P10", "P11", "P12", "S9", "S10", "S11"} {
		if !reserved[id] {
			t.Errorf("reserved edge %s missing from the machine table", id)
		}
	}
	if len(pe) != 13 || len(se) != 11 {
		t.Errorf("edge counts drifted: payment %d subscription %d", len(pe), len(se))
	}
}

// Query-layer + guard-branch coverage: EventsForIntent, RecordUnmatched,
// GetIntent, Resolve-conflict paths, applySubscription's default branch, and
// the admin-resolve error branches.
func TestQueryLayerAndGuards(t *testing.T) {
	pool, b, adminID, wsID := billingFixture(t)
	ctx := context.Background()

	in := newIntent(t, b, wsID)
	_ = b.MarkPending(ctx, in.ID)
	applied, err := b.RecordPaymentEventAndMarkPaid(ctx, in.ID, "ptx-q1", []byte(`{"amt":750000}`), true, nil)
	if err != nil || !applied {
		t.Fatalf("paid: %v", err)
	}

	// EventsForIntent: the paid event is listed.
	events, err := b.EventsForIntent(ctx, in.ID)
	if err != nil || len(events) != 1 {
		t.Fatalf("events: %d %v", len(events), err)
	}
	if !events[0].SignatureOK || events[0].Result != "paid" {
		t.Errorf("event row wrong: %+v", events[0])
	}

	// GetIntent round trip.
	got, err := b.GetIntent(ctx, in.ID)
	if err != nil || got.OrderCode != in.OrderCode || got.Status != "paid" {
		t.Errorf("GetIntent: %+v %v", got, err)
	}
	if _, err := b.GetIntent(ctx, "00000000-0000-0000-0000-000000000000"); err == nil {
		t.Error("unknown intent must 404-style error")
	}

	// RecordUnmatchedTransaction: idempotent on provider_transaction_id.
	if err := b.RecordUnmatchedTransaction(ctx, "utx-001", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := b.RecordUnmatchedTransaction(ctx, "utx-001", []byte(`{}`)); err != nil {
		t.Errorf("unmatched re-ingest must no-op: %v", err)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM unmatched_transactions WHERE provider_transaction_id = 'utx-001'`).Scan(&n)
	if n != 1 {
		t.Errorf("unmatched rows: %d", n)
	}

	// applySubscriptionForPayment default branch: a workspace whose subscription
	// is in a reserved state (suspended) has no payment edge — the machine errors.
	var suspended string
	if err := pool.QueryRow(ctx, `UPDATE subscriptions SET status = 'suspended' WHERE workspace_id = $1 RETURNING status`, wsID).Scan(&suspended); err != nil {
		t.Fatal(err)
	}
	in2 := newIntent(t, b, wsID)
	_ = b.MarkPending(ctx, in2.ID)
	if _, err := b.RecordPaymentEventAndMarkPaid(ctx, in2.ID, "ptx-q2", []byte(`{}`), true, nil); err == nil {
		t.Error("payment against a suspended subscription must error (no edge)")
	}

	// AdminResolvePaid on an unknown intent: error surface (not a silent pass).
	if err := b.AdminResolvePaid(ctx, "00000000-0000-0000-0000-000000000000", adminID); err == nil {
		t.Error("unknown intent admin resolve must error")
	}

	// randCode entropy: order codes never repeat across many mints.
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		ni := newIntent(t, b, wsID)
		if seen[ni.OrderCode] {
			t.Fatalf("order_code collision at %d", i)
		}
		seen[ni.OrderCode] = true
	}
}

func TestWebhookMatrix(t *testing.T) {
	pool, b, _, wsID := billingFixture(t)
	ctx := context.Background()
	mux := http.NewServeMux()
	MountWebhook(mux, b, SePayConfig{Username: "mch", Password: "sec"})

	// Bad auth: 401 envelope, no state touched.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/webhooks/payments/sepay", strings.NewReader(`{"order_code":"x"}`))
	req.SetBasicAuth("mch", "wrong")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad auth: want 401, got %d", rec.Code)
	}

	in, qr, err := b.CheckoutQR(ctx, wsID, "flat-monthly")
	if err != nil {
		t.Fatal(err)
	}

	// Unknown order: acked + unmatched row.
	body, _ := json.Marshal(map[string]any{"order_code": "PH1-UNKNOWN00", "amount": 750000, "transaction_id": "utx-w1"})
	rec = webhookReq(mux, "mch", "sec", string(body))
	if rec.Code != http.StatusOK {
		t.Errorf("unknown order ack: want 200, got %d", rec.Code)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM unmatched_transactions WHERE provider_transaction_id = 'utx-w1'`).Scan(&n)
	if n != 1 {
		t.Errorf("unmatched row: %d", n)
	}

	// Valid webhook: paid.
	body, _ = json.Marshal(map[string]any{"order_code": qr.OrderCode, "amount": in.AmountMinor, "transaction_id": "utx-w2"})
	rec = webhookReq(mux, "mch", "sec", string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("valid webhook: want 200, got %d", rec.Code)
	}
	if s := intentStatus(t, pool, in.ID); s != "paid" {
		t.Errorf("valid webhook state: %q", s)
	}

	// Duplicate: acked, still paid, one event.
	body, _ = json.Marshal(map[string]any{"order_code": qr.OrderCode, "amount": in.AmountMinor, "transaction_id": "utx-w2"})
	rec = webhookReq(mux, "mch", "sec", string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("duplicate ack: want 200, got %d", rec.Code)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM payment_events WHERE provider_transaction_id = 'utx-w2'`).Scan(&n)
	if n != 1 {
		t.Errorf("duplicate event rows: %d", n)
	}

	// CheckoutQR: P1 applied + QR fields present.
	in2, qr2, err := b.CheckoutQR(ctx, wsID, "flat-monthly")
	if err != nil {
		t.Fatal(err)
	}
	if s := intentStatus(t, pool, in2.ID); s != "pending" {
		t.Errorf("CheckoutQR state: %q", s)
	}
	if qr2.OrderCode == "" || qr2.AmountMinor != 750000 || qr2.Description != qr2.OrderCode {
		t.Errorf("QR payload wrong: %+v", qr2)
	}
}
