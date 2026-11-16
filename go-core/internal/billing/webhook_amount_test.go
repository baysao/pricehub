package billing

// DEBT-008 / SEC-020 regression test: the webhook boundary must reject a paid
// transition whose event amount does not match the stored intent amount. A
// wrong-amount webhook lands in needs_reconciliation and NEVER grants
// entitlements.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func webhookReq(mux *http.ServeMux, user, pass, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/v1/webhooks/payments/sepay", strings.NewReader(body))
	req.SetBasicAuth(user, pass)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// The boundary test: exact amount -> paid + entitlements; one VND less ->
// needs_reconciliation with ZERO live entitlements.
func TestWebhookAmountMatchBoundary(t *testing.T) {
	pool, b, _, wsID := billingFixture(t)
	ctx := context.Background()
	mux := http.NewServeMux()
	MountWebhook(mux, b, SePayConfig{Username: "mch", Password: "sec"})

	in, qr, err := b.CheckoutQR(ctx, wsID, "flat-monthly")
	if err != nil {
		t.Fatal(err)
	}

	// One VND less than the stored amount: acked, but needs_reconciliation.
	wrong := map[string]any{
		"order_code": qr.OrderCode, "amount": in.AmountMinor - 1,
		"transaction_id": "ptx-wrong", "content": qr.Description,
	}
	wb, _ := json.Marshal(wrong)
	rec := webhookReq(mux, "mch", "sec", string(wb))
	if rec.Code != http.StatusOK {
		t.Fatalf("mismatch ack: want 200, got %d", rec.Code)
	}
	if s := intentStatus(t, pool, in.ID); s != "needs_reconciliation" {
		t.Fatalf("amount mismatch must land needs_reconciliation, got %q", s)
	}
	var live int
	_ = pool.QueryRow(ctx,
		`SELECT count(*) FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NULL`, wsID).Scan(&live)
	if live != 0 {
		t.Errorf("entitlements granted on amount mismatch: %d", live)
	}

	// Exact amount on a FRESH intent: paid + entitlements.
	in2, qr2, err := b.CheckoutQR(ctx, wsID, "flat-monthly")
	if err != nil {
		t.Fatal(err)
	}
	right := map[string]any{
		"order_code": qr2.OrderCode, "amount": in2.AmountMinor,
		"transaction_id": "ptx-right", "content": qr2.Description,
	}
	wb2, _ := json.Marshal(right)
	rec = webhookReq(mux, "mch", "sec", string(wb2))
	if rec.Code != http.StatusOK {
		t.Fatalf("exact ack: want 200, got %d", rec.Code)
	}
	if s := intentStatus(t, pool, in2.ID); s != "paid" {
		t.Fatalf("exact amount: want paid, got %q", s)
	}
	_ = pool.QueryRow(ctx,
		`SELECT count(*) FROM entitlements WHERE workspace_id = $1 AND revoked_at IS NULL`, wsID).Scan(&live)
	if live == 0 {
		t.Error("exact amount must grant entitlements")
	}
}
