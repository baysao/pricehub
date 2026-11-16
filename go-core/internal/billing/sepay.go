package billing

// SePay integration (spec item 25): checkout QR builder + the webhook handler.
// The webhook is the only entitlement-granting entrypoint: it authenticates
// (Basic Auth), matches the order, matches the amount in integer minor units,
// then delegates every state change to the machines (single-writer: the CAS in
// machine.go is the only status-write path). Ack-then-process within SePay's
// 30 s window: the handler processes synchronously (single-tx) and acks after.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"

	"pricehub/core/internal/httpx"
)

type SePayConfig struct {
	Username string
	Password string
}

func (c SePayConfig) Configured() bool { return c.Username != "" && c.Password != "" }

// QRData is the dashboard's render payload (bank fields are operator config
// at deploy; the code + amount are the machine's truth).
type QRData struct {
	OrderCode   string `json:"order_code"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	Description string `json:"description"`
	Provider    string `json:"provider"`
}

// CheckoutQR creates the intent and moves it created->pending (P1), returning
// the QR render data. The provider reference (SePay order record) is stored in
// 03-04's sandbox E2E; the machine's P1 only marks the pending state.
func (b *Billing) CheckoutQR(ctx context.Context, wsID, planCode string) (Intent, QRData, error) {
	in, err := b.CreateIntentForWorkspace(ctx, wsID, planCode)
	if err != nil {
		return Intent{}, QRData{}, err
	}
	if err := b.MarkPending(ctx, in.ID); err != nil {
		return Intent{}, QRData{}, err
	}
	in.Status = "pending"
	qr := QRData{
		OrderCode:   in.OrderCode,
		AmountMinor: in.AmountMinor,
		Currency:    in.Currency,
		Description: in.OrderCode,
		Provider:    "sepay",
	}
	return in, qr, nil
}

type webhookPayload struct {
	OrderCode string `json:"order_code"`
	Amount    int64  `json:"amount"`
	Content   string `json:"content"`
	TransactionID string `json:"transaction_id"`
}

type webhookHandler struct {
	b   *Billing
	cfg SePayConfig
}

// MountWebhook registers POST /v1/webhooks/payments/sepay ONLY when the
// webhook credentials are configured; without them the route would accept
// unauthenticated events, so it simply does not exist.
func MountWebhook(mux *http.ServeMux, b *Billing, cfg SePayConfig) {
	if !cfg.Configured() {
		return
	}
	h := &webhookHandler{b: b, cfg: cfg}
	mux.HandleFunc("POST /v1/webhooks/payments/sepay", h.handle)
}

func (h *webhookHandler) authOK(r *http.Request) bool {
	user, pass, ok := r.BasicAuth()
	if !ok {
		return false
	}
	u := subtle.ConstantTimeCompare([]byte(user), []byte(h.cfg.Username))
	p := subtle.ConstantTimeCompare([]byte(pass), []byte(h.cfg.Password))
	return u == 1 && p == 1
}

func ack(w http.ResponseWriter, success bool) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]bool{"success": success})
}

// handle implements the SePay webhook: authenticate -> decode -> order match ->
// amount match -> machines. NEVER auto-activates on a mismatch (P4 instead).
func (h *webhookHandler) handle(w http.ResponseWriter, r *http.Request) {
	if !h.authOK(r) {
		httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
			"Webhook authentication failed.", nil)
		return
	}
	var p webhookPayload
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&p); err != nil || p.OrderCode == "" {
		ack(w, false)
		return
	}
	if err := h.process(r, p); err != nil {
		// SePay acks on delivery; a processing failure is retried by their
		// redelivery (the machine's CAS + unique constraints keep it idempotent).
		ack(w, false)
		return
	}
	ack(w, true)
}

func (h *webhookHandler) process(r *http.Request, p webhookPayload) error {
	ctx := r.Context()
	intent, err := h.b.IntentByOrderCode(ctx, p.OrderCode)
	if err != nil {
		// No order matches this transaction: reconcile intake, not an activation.
		return h.b.RecordUnmatchedTransaction(ctx, p.TransactionID, mustMarshal(p))
	}
	raw := mustMarshal(p)
	if p.Amount != intent.AmountMinor {
		// Wrong amount: needs_reconciliation, never auto-activate (P4).
		return h.b.MarkNeedsReconciliation(ctx, intent.ID, p.TransactionID, raw, false)
	}
	switch intent.Status {
	case "pending":
		_, err = h.b.RecordPaymentEventAndMarkPaid(ctx, intent.ID, p.TransactionID, raw, nil)
		return err
	case "paid":
		// P13 duplicate: RecordPaymentEventAndMarkPaid no-ops on the unique tx id.
		_, err = h.b.RecordPaymentEventAndMarkPaid(ctx, intent.ID, p.TransactionID, raw, nil)
		return err
	case "expired":
		// Late payment within the provider query window: P6.
		return h.b.MarkNeedsReconciliation(ctx, intent.ID, p.TransactionID, raw, true)
	default:
		return h.b.RecordUnmatchedTransaction(ctx, p.TransactionID, raw)
	}
}

func mustMarshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

