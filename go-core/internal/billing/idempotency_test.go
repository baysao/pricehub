package billing

// Idempotency suite: duplicate webhook delivery, replay with a tampered
// payload, out-of-order reversal after a direct paid transition, wrong-amount
// mismatch, late payment after expiry, and the webhook-vs-cron race. DSN
// gating, migrations 0001-0005 and TRUNCATE cleanup come from newAdminFixture
// (admin_test.go); this file only mounts a fresh webhook mux per subtest.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestIdempotencySuite(t *testing.T) {
	f := newAdminFixture(t)
	ctx := context.Background()

	// Each subtest swaps in a fresh webhook mux; wh always posts to the
	// currently mounted one.
	var webhookMux *http.ServeMux
	wh := func(body map[string]any) *httptest.ResponseRecorder {
		t.Helper()
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/v1/webhooks/payments/sepay", strings.NewReader(string(payload)))
		req.SetBasicAuth("mch", "sec")
		rec := httptest.NewRecorder()
		webhookMux.ServeHTTP(rec, req)
		return rec
	}
	mountWebhook := func() {
		t.Helper()
		webhookMux = http.NewServeMux()
		MountWebhook(webhookMux, f.b, SePayConfig{Username: "mch", Password: "sec"})
	}

	t.Run("duplicate", func(t *testing.T) {
		mountWebhook()
		in, qr, err := f.b.CheckoutQR(ctx, f.wsID, "flat-monthly")
		if err != nil {
			t.Fatal(err)
		}
		if qr.OrderCode == "" || qr.AmountMinor != in.AmountMinor {
			t.Fatalf("QR payload: %+v", qr)
		}
		body := map[string]any{
			"order_code": qr.OrderCode, "amount": qr.AmountMinor,
			"content": qr.Description, "transaction_id": "idem-dup",
		}
		rec1 := wh(body)
		rec2 := wh(body)
		if rec1.Code != http.StatusOK || rec2.Code != http.StatusOK {
			t.Fatalf("duplicate acks: %d then %d", rec1.Code, rec2.Code)
		}
		var events int
		_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM payment_events WHERE provider_transaction_id = $1`, "idem-dup").Scan(&events)
		if events != 1 {
			t.Errorf("payment_events for one tx id: want 1, got %d", events)
		}
		var status string
		_ = f.pool.QueryRow(ctx, `SELECT status FROM payment_intents WHERE order_code = $1`, qr.OrderCode).Scan(&status)
		if status != "paid" {
			t.Errorf("intent after duplicate: want paid, got %q", status)
		}
		var live int
		_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NULL`, f.wsID).Scan(&live)
		if live != 1 {
			t.Errorf("live entitlements: want exactly 1, got %d", live)
		}
	})

	t.Run("replay", func(t *testing.T) {
		mountWebhook()
		in, qr, err := f.b.CheckoutQR(ctx, f.wsID, "flat-monthly")
		if err != nil {
			t.Fatal(err)
		}
		body := map[string]any{
			"order_code": qr.OrderCode, "amount": qr.AmountMinor,
			"content": qr.Description, "transaction_id": "idem-replay",
		}
		if rec := wh(body); rec.Code != http.StatusOK {
			t.Fatalf("first delivery: want 200, got %d", rec.Code)
		}
		// Same tx id, tampered content: the unique provider_transaction_id
		// makes this a P13 no-op, so the tampered payload must not re-apply.
		tampered := map[string]any{
			"order_code": qr.OrderCode, "amount": qr.AmountMinor,
			"content": "tampered", "transaction_id": "idem-replay",
		}
		if rec := wh(tampered); rec.Code != http.StatusOK {
			t.Fatalf("replay delivery: want 200, got %d", rec.Code)
		}
		var events int
		_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM payment_events WHERE provider_transaction_id = $1`, "idem-replay").Scan(&events)
		if events != 1 {
			t.Errorf("payment_events after replay: want 1, got %d", events)
		}
		var status string
		_ = f.pool.QueryRow(ctx, `SELECT status FROM payment_intents WHERE id = $1`, in.ID).Scan(&status)
		if status != "paid" {
			t.Errorf("intent after replay: want paid, got %q", status)
		}
	})

	t.Run("out-of-order reversal", func(t *testing.T) {
		mountWebhook()
		in, err := f.b.CreateIntentForWorkspace(ctx, f.wsID, "flat-monthly")
		if err != nil {
			t.Fatal(err)
		}
		if err := f.b.MarkPending(ctx, in.ID); err != nil {
			t.Fatal(err)
		}
		applied, err := f.b.RecordPaymentEventAndMarkPaid(ctx, in.ID, "idem-rev-pay", []byte("{}"), true, nil)
		if err != nil || !applied {
			t.Fatalf("direct pay: applied=%v err=%v", applied, err)
		}
		// Reversal-shaped body, different tx id, same amount. There is no
		// paid->paid edge, so the CAS must roll the event insert back and the
		// intent must stay paid.
		reversal := map[string]any{
			"order_code": in.OrderCode, "amount": in.AmountMinor,
			"content": in.OrderCode, "transaction_id": "idem-reverse",
		}
		if rec := wh(reversal); rec.Code != http.StatusOK {
			t.Fatalf("reversal delivery: want 200, got %d", rec.Code)
		}
		var status string
		_ = f.pool.QueryRow(ctx, `SELECT status FROM payment_intents WHERE id = $1`, in.ID).Scan(&status)
		if status != "paid" {
			t.Errorf("intent after reversal: want paid, got %q", status)
		}
	})

	t.Run("wrong amount", func(t *testing.T) {
		mountWebhook()
		// Earlier subtests granted the sentinel entitlement; revoke it so the
		// zero-live assert below sees only this webhook's effect.
		if _, err := f.pool.Exec(ctx, `UPDATE entitlements SET revoked_at = now() WHERE workspace_id = $1 AND revoked_at IS NULL`, f.wsID); err != nil {
			t.Fatal(err)
		}
		in, qr, err := f.b.CheckoutQR(ctx, f.wsID, "flat-monthly")
		if err != nil {
			t.Fatal(err)
		}
		body := map[string]any{
			"order_code": qr.OrderCode, "amount": qr.AmountMinor - 1,
			"content": qr.Description, "transaction_id": "idem-wrong",
		}
		if rec := wh(body); rec.Code != http.StatusOK {
			t.Fatalf("mismatch ack: want 200, got %d", rec.Code)
		}
		var status string
		_ = f.pool.QueryRow(ctx, `SELECT status FROM payment_intents WHERE id = $1`, in.ID).Scan(&status)
		if status != "needs_reconciliation" {
			t.Errorf("wrong amount state: want needs_reconciliation, got %q", status)
		}
		var live int
		_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NULL`, f.wsID).Scan(&live)
		if live != 0 {
			t.Errorf("live entitlements after mismatch: want 0, got %d", live)
		}
	})

	t.Run("expired-but-paid", func(t *testing.T) {
		mountWebhook()
		in, err := f.b.CreateIntentForWorkspace(ctx, f.wsID, "flat-monthly")
		if err != nil {
			t.Fatal(err)
		}
		if err := f.b.MarkPending(ctx, in.ID); err != nil {
			t.Fatal(err)
		}
		if err := f.b.ExpirePending(ctx, in.ID); err != nil {
			t.Fatal(err)
		}
		late := map[string]any{
			"order_code": in.OrderCode, "amount": in.AmountMinor,
			"content": in.OrderCode, "transaction_id": "idem-late",
		}
		if rec := wh(late); rec.Code != http.StatusOK {
			t.Fatalf("late payment ack: want 200, got %d", rec.Code)
		}
		var status string
		_ = f.pool.QueryRow(ctx, `SELECT status FROM payment_intents WHERE id = $1`, in.ID).Scan(&status)
		if status != "needs_reconciliation" {
			t.Errorf("late payment state: want needs_reconciliation (P6), got %q", status)
		}
	})

	t.Run("webhook-vs-cron race", func(t *testing.T) {
		for i := 0; i < 20; i++ {
			in, _, err := f.b.CheckoutQR(ctx, f.wsID, "flat-monthly")
			if err != nil {
				t.Fatal(err)
			}
			// CheckoutQR already applied P1; a second MarkPending would
			// CAS-conflict. The race loser returns ErrTransitionConflict and
			// the status assert below is the oracle.
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				_, _ = f.b.RecordPaymentEventAndMarkPaid(ctx, in.ID, "race-"+strconv.Itoa(i), []byte("{}"), true, nil)
			}()
			go func() {
				defer wg.Done()
				_ = f.b.ExpirePending(ctx, in.ID)
			}()
			wg.Wait()
			var status string
			_ = f.pool.QueryRow(ctx, `SELECT status FROM payment_intents WHERE id = $1`, in.ID).Scan(&status)
			if status != "paid" && status != "expired" {
				t.Fatalf("race iteration %d: status %q outside paid/expired", i, status)
			}
			if status == "paid" {
				var live int
				_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NULL`, f.wsID).Scan(&live)
				if live < 1 {
					t.Errorf("race iteration %d paid with no live entitlement", i)
				}
			}
			if _, err := f.pool.Exec(ctx, `UPDATE subscriptions SET status = 'trialing', current_period_end = now() + interval '7 days' WHERE workspace_id = $1`, f.wsID); err != nil {
				t.Fatal(err)
			}
		}
	})
}
