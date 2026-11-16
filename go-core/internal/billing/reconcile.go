// Reconcile backstop: the expiry sweep (P3 batch) and the admin queue intake
// (needs_reconciliation intents oldest-first + unmatched transactions). The
// sweep CALLS the machine (ExpirePending) — it never writes statuses directly.
package billing

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type QueueItem struct {
	Kind        string    `json:"kind"` // "intent" | "unmatched"
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	Reference   string    `json:"reference"` // order_code or provider_transaction_id
	AmountMinor int64     `json:"amount_minor"`
	AgedAt      time.Time `json:"aged_at"`
}

// SweepExpired applies P3 to every pending intent past its expiry and returns
// the count closed. The reconcile cron (05 wiring) calls this on its cadence.
func (b *Billing) SweepExpired(ctx context.Context) (int, error) {
	rows, err := b.pool.Query(ctx,
		`SELECT id FROM payment_intents WHERE status = 'pending' AND expires_at < now()`)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	closed := 0
	for _, id := range ids {
		if err := b.ExpirePending(ctx, id); err != nil {
			return closed, err
		}
		closed++
	}
	return closed, nil
}

// ListReconcileQueue returns the reconcile intake: needs_reconciliation intents
// oldest-first, then unmatched transactions, each with its age.
func (b *Billing) ListReconcileQueue(ctx context.Context) ([]QueueItem, error) {
	items := []QueueItem{}
	rows, err := b.pool.Query(ctx, `
		SELECT pi.id, pi.workspace_id, pi.order_code, pi.amount_minor, pi.updated_at
		FROM payment_intents pi
		WHERE pi.status = 'needs_reconciliation'
		ORDER BY pi.updated_at ASC`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var it QueueItem
		it.Kind = "intent"
		if err := rows.Scan(&it.ID, &it.WorkspaceID, &it.Reference, &it.AmountMinor, &it.AgedAt); err != nil {
			rows.Close()
			return nil, err
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = b.pool.Query(ctx, `
		SELECT id, '', provider_transaction_id, 0, received_at
		FROM unmatched_transactions
		WHERE disposition IS NULL
		ORDER BY received_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var it QueueItem
		it.Kind = "unmatched"
		if err := rows.Scan(&it.ID, &it.WorkspaceID, &it.Reference, &it.AmountMinor, &it.AgedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// CreateInvoiceForIntent issues the invoice for a paid intent, idempotent via
// the UNIQUE(payment_intent_id) constraint: a re-issue returns the same number.
func (b *Billing) CreateInvoiceForIntent(ctx context.Context, intentID string) (string, error) {
	var wsID string
	var status string
	err := b.pool.QueryRow(ctx,
		`SELECT workspace_id, status FROM payment_intents WHERE id = $1`, intentID).Scan(&wsID, &status)
	if err != nil {
		return "", err
	}
	if status != "paid" {
		return "", errors.New("invoices issue only for paid intents")
	}
	var number string
	err = b.pool.QueryRow(ctx, `
		INSERT INTO invoices (workspace_id, payment_intent_id, buyer_name)
		VALUES ($1, $2, '')
		ON CONFLICT (payment_intent_id) DO NOTHING
		RETURNING number`, wsID, intentID).Scan(&number)
	if err == pgx.ErrNoRows {
		return b.InvoiceForIntent(ctx, intentID)
	}
	return number, err
}

// InvoiceForIntent reads the existing invoice number for a paid intent.
func (b *Billing) InvoiceForIntent(ctx context.Context, intentID string) (string, error) {
	var number string
	err := b.pool.QueryRow(ctx,
		`SELECT number FROM invoices WHERE payment_intent_id = $1`, intentID).Scan(&number)
	return number, err
}
