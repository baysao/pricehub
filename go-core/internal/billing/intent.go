// Thin query layer over the intent/event rows (the machines own all writes).
package billing

import (
	"context"
	"time"
)

// PaymentEventRow is one recorded provider event.
type PaymentEventRow struct {
	ID              string
	PaymentIntentID *string
	ProviderTxID    *string
	SignatureOK     bool
	Result          string
	CreatedAt       time.Time
}

// EventsForIntent lists the provider events recorded for an intent.
func (b *Billing) EventsForIntent(ctx context.Context, intentID string) ([]PaymentEventRow, error) {
	rows, err := b.pool.Query(ctx, `
		SELECT id, payment_intent_id, provider_transaction_id, signature_ok, result, created_at
		FROM payment_events WHERE payment_intent_id = $1 ORDER BY created_at`, intentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PaymentEventRow
	for rows.Next() {
		var e PaymentEventRow
		if err := rows.Scan(&e.ID, &e.PaymentIntentID, &e.ProviderTxID, &e.SignatureOK, &e.Result, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// RecordUnmatchedTransaction ingests a provider transaction that matched no
// order (the reconcile intake; 03-03 dispositions it).
func (b *Billing) RecordUnmatchedTransaction(ctx context.Context, providerTxID string, rawPayload []byte) error {
	_, err := b.pool.Exec(ctx, `
		INSERT INTO unmatched_transactions (provider_transaction_id, raw_payload)
		VALUES ($1, $2)
		ON CONFLICT (provider_transaction_id) DO NOTHING`, providerTxID, rawPayload)
	return err
}
