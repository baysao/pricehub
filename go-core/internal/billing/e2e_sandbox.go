//go:build e2e

// The sandbox E2E harness (spec: scripted flow against staging). Built only
// under `-tags e2e` so CI never depends on SePay. The live run needs the
// operator's SePay sandbox credentials (DEBT-009); the report lands wherever
// E2E_REPORT_PATH points (default: stdout).
package billing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

// RunSandboxE2E drives checkout -> QR -> webhook -> paid -> invoice against the
// configured environment and prints the report. Config comes from env:
// SEPAY_WEBHOOK_USERNAME/PASSWORD (webhook auth) — the database DSN comes from
// the caller's pool wiring.
func RunSandboxE2E(ctx context.Context, b *Billing, cfg SePayConfig, wsID, planCode string) error {
	in, qr, err := b.CheckoutQR(ctx, wsID, planCode)
	if err != nil {
		return fmt.Errorf("checkout: %w", err)
	}
	fmt.Println("E2E step 1 checkout:", in.OrderCode, in.AmountMinor, in.Currency)
	fmt.Printf("E2E step 2 QR: %s\n", mustJSON(qr))

	// The live leg: SePay's sandbox delivers the real webhook to the deployed
	// route (the operator's tunnel or host). The harness then verifies the
	// machine's end state by polling.
	var status string
	for i := 0; i < 60; i++ {
		got, err := b.GetIntent(ctx, in.ID)
		if err != nil {
			return err
		}
		status = got.Status
		if status == "paid" || status == "needs_reconciliation" || status == "expired" {
			break
		}
		time.Sleep(2 * time.Second)
	}
	fmt.Println("E2E step 3 webhook outcome:", status)

	number, err := b.CreateInvoiceForIntent(ctx, in.ID)
	if err != nil {
		return fmt.Errorf("invoice: %w", err)
	}
	fmt.Println("E2E step 4 invoice:", number)

	report := map[string]any{
		"intent_id": in.ID, "order_code": in.OrderCode,
		"amount_minor": in.AmountMinor, "status": status, "invoice": number,
	}
	out := mustJSONIndent(report)
	fmt.Println(out)
	if p := os.Getenv("E2E_REPORT_PATH"); p != "" {
		return os.WriteFile(p, []byte(out), 0o644)
	}
	_ = http.StatusOK
	return nil
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func mustJSONIndent(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

var _ = httptest.NewRecorder // keeps the http import for future handler probes
