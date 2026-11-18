package billing

// The transition machines: CONTRACT.md section 9 as executable rows. Every
// status write in the system goes through transitionCAS inside one
// transaction; side-effects run inside the same transaction, before commit.
// Reserved edges (OQ9 refunds, OQ18 admin suspensions) are implemented and
// unreachable from HTTP routes until their ruling ships.

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Edge mirrors one CONTRACT.md table row.
type Edge struct {
	ID        string // P1..P13 / S1..S11
	From      string
	Event     string
	To        string
	Exercised bool // false = reserved (reachable in code, no HTTP caller by design)
}

var ErrReservedEdge = errors.New("reserved edge: feature not shipped")

func paymentEdges() []Edge {
	return []Edge{
		{ID: "P1", From: "created", Event: "checkout_session_created", To: "pending", Exercised: true},
		{ID: "P2", From: "pending", Event: "webhook_verified", To: "paid", Exercised: true},
		{ID: "P3", From: "pending", Event: "expiry", To: "expired", Exercised: true},
		{ID: "P4", From: "pending", Event: "webhook_mismatch", To: "needs_reconciliation", Exercised: true},
		{ID: "P5", From: "pending", Event: "provider_error", To: "failed", Exercised: true},
		{ID: "P6", From: "expired", Event: "late_payment_observed", To: "needs_reconciliation", Exercised: true},
		{ID: "P7", From: "created", Event: "cancel_route", To: "cancelled", Exercised: true},
		{ID: "P8", From: "needs_reconciliation", Event: "admin_resolve_paid", To: "paid", Exercised: true},
		{ID: "P9", From: "needs_reconciliation", Event: "admin_resolve_refund", To: "refund_pending", Exercised: false},
		{ID: "P10", From: "needs_reconciliation", Event: "admin_resolve_void", To: "refunded", Exercised: false},
		{ID: "P11", From: "paid", Event: "refund_requested", To: "refund_pending", Exercised: false},
		{ID: "P12", From: "refund_pending", Event: "refund_executed", To: "refunded", Exercised: false},
		{ID: "P13", From: "pending", Event: "duplicate_webhook", To: "pending", Exercised: true},
	}
}

func subscriptionEdges() []Edge {
	return []Edge{
		{ID: "S1", From: "", Event: "signup", To: "trialing", Exercised: true},
		{ID: "S2", From: "trialing", Event: "payment_paid", To: "active", Exercised: true},
		{ID: "S3", From: "trialing", Event: "trial_end", To: "expired", Exercised: true},
		{ID: "S4", From: "active", Event: "renewal_paid", To: "active", Exercised: true},
		{ID: "S5", From: "active", Event: "period_end_unpaid", To: "past_due", Exercised: true},
		{ID: "S6", From: "past_due", Event: "payment_paid", To: "active", Exercised: true},
		{ID: "S7", From: "past_due", Event: "window_elapsed", To: "expired", Exercised: true},
		{ID: "S8", From: "expired", Event: "payment_paid", To: "active", Exercised: true},
		{ID: "S9", From: "active", Event: "owner_cancels", To: "cancelled", Exercised: false},
		{ID: "S10", From: "active", Event: "admin_suspends", To: "suspended", Exercised: false},
		{ID: "S11", From: "suspended", Event: "admin_restores", To: "active", Exercised: false},
	}
}

func findEdge(edges []Edge, id string) (Edge, error) {
	for _, e := range edges {
		if e.ID == id {
			return e, nil
		}
	}
	return Edge{}, fmt.Errorf("unknown edge %s", id)
}

// transitionCAS moves the row only if it still sits in the edge's from-state.
// Zero affected rows = another writer moved it first (single-writer choke point).
func transitionCAS(ctx context.Context, tx pgx.Tx, table, id string, e Edge) error {
	q := fmt.Sprintf(`UPDATE %s SET status = $2, updated_at = now() WHERE id = $1 AND status = $3`, table)
	tag, err := tx.Exec(ctx, q, id, e.To, e.From)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTransitionConflict
	}
	return nil
}

func writeAudit(ctx context.Context, tx pgx.Tx, actorUserID *string, action, target string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO audit_events (actor_user_id, action, target) VALUES ($1, $2, $3)`,
		actorUserID, action, target)
	return err
}

// grantAllFeeds writes the workspace-level sentinel entitlement (D-004: checked
// at request time by the Phase 4 middleware).
func grantAllFeeds(ctx context.Context, tx pgx.Tx, wsID string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO entitlements (workspace_id, feed_id, capability, region)
		VALUES ($1, '*', 'quotes', 'VN')
		ON CONFLICT (workspace_id, feed_id, capability, region) DO UPDATE
		SET granted_at = now(), revoked_at = NULL`, wsID)
	return err
}

func revokeEntitlements(ctx context.Context, tx pgx.Tx, wsID string) error {
	_, err := tx.Exec(ctx,
		`UPDATE entitlements SET revoked_at = now() WHERE workspace_id = $1 AND revoked_at IS NULL`, wsID)
	return err
}

// periodExtend moves current_period_end forward by the plan cycle: from the
// current period end when still in the future, otherwise from now.
func periodExtend(ctx context.Context, tx pgx.Tx, subID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE subscriptions SET current_period_end =
			GREATEST(now(), current_period_end) + interval '1 month'
		WHERE id = $1`, subID)
	return err
}

// Billing executes the machines. Construct with NewBilling.
type Billing struct{ pool *pgxpool.Pool }

func NewBilling(pool *pgxpool.Pool) *Billing { return &Billing{pool: pool} }

// ErrNotFound re-exported for callers (defined in plans.go).

// MarkPending applies P1: created -> pending (provider reference stored by the
// checkout flow in 03-02; the machine only moves the state).
func (b *Billing) MarkPending(ctx context.Context, intentID string) error {
	e, _ := findEdge(paymentEdges(), "P1")
	return b.withTx(ctx, func(tx pgx.Tx) error {
		return transitionCAS(ctx, tx, "payment_intents", intentID, e)
	})
}

// RecordPaymentEventAndMarkPaid applies P2 (or P13 for duplicates): insert the
// provider event (unique provider_transaction_id), CAS pending->paid, then the
// side-effects inside the same transaction: entitlement grant (all-feeds
// sentinel), audit row, receipt-pending marker (OQ13: email delivery is a
// no-op until a provider is chosen), and the subscription application
// (S2/S4/S6/S8 by current state). Returns applied=false for duplicates.
func (b *Billing) RecordPaymentEventAndMarkPaid(ctx context.Context, intentID, providerTxID string, rawPayload []byte, signatureOK bool, actorUserID *string) (bool, error) {
	e, _ := findEdge(paymentEdges(), "P2")
	applied := false
	err := b.withTx(ctx, func(tx pgx.Tx) error {
		var eventID string
		err := tx.QueryRow(ctx, `
			INSERT INTO payment_events (payment_intent_id, provider_transaction_id, raw_payload, signature_ok, processed_at, result)
			VALUES ($1, $2, $3, $4, now(), 'paid')
			ON CONFLICT (provider_transaction_id) DO NOTHING
			RETURNING id`, intentID, providerTxID, rawPayload, signatureOK).Scan(&eventID)
		if errors.Is(err, pgx.ErrNoRows) {
			// P13: duplicate webhook — idempotent no-op, state untouched.
			applied = false
			return nil
		}
		if err != nil {
			return err
		}
		applied = true
		if err := transitionCAS(ctx, tx, "payment_intents", intentID, e); err != nil {
			return err
		}
		var wsID string
		if err := tx.QueryRow(ctx,
			`SELECT workspace_id FROM payment_intents WHERE id = $1`, intentID).Scan(&wsID); err != nil {
			return err
		}
		if err := grantAllFeeds(ctx, tx, wsID); err != nil {
			return err
		}
		if err := writeAudit(ctx, tx, actorUserID, "payment_paid", intentID); err != nil {
			return err
		}
		// Receipt delivery is deferred to OQ13 (provider undecided): the paid
		// state + audit row are the durable record until an email module exists.
		return applySubscriptionForPayment(ctx, tx, wsID)
	})
	if err != nil {
		return false, err
	}
	return applied, nil
}

// applySubscriptionForPayment picks the subscription edge by current state:
// trialing->S2, active->S4, past_due->S6, expired->S8 (the cross-machine path).
func applySubscriptionForPayment(ctx context.Context, tx pgx.Tx, wsID string) error {
	var subID, status string
	err := tx.QueryRow(ctx,
		`SELECT id, status FROM subscriptions WHERE workspace_id = $1`, wsID).Scan(&subID, &status)
	if err == pgx.ErrNoRows {
		return ErrNoSubscription
	}
	if err != nil {
		return err
	}
	var edgeID string
	switch status {
	case "trialing":
		edgeID = "S2"
	case "active":
		edgeID = "S4"
	case "past_due":
		edgeID = "S6"
	case "expired":
		edgeID = "S8"
	default:
		return fmt.Errorf("no payment edge for subscription state %q", status)
	}
	e, _ := findEdge(subscriptionEdges(), edgeID)
	if err := transitionCAS(ctx, tx, "subscriptions", subID, e); err != nil {
		return err
	}
	return periodExtend(ctx, tx, subID)
}

// ExpirePending applies P3 (the reconcile cron's expiry sweep caller lands in 03-03).
func (b *Billing) ExpirePending(ctx context.Context, intentID string) error {
	e, _ := findEdge(paymentEdges(), "P3")
	return b.withTx(ctx, func(tx pgx.Tx) error {
		return transitionCAS(ctx, tx, "payment_intents", intentID, e)
	})
}

// MarkNeedsReconciliation applies P4 (from pending) or P6 (from expired) by
// current state, recording the triggering provider event.
func (b *Billing) MarkNeedsReconciliation(ctx context.Context, intentID, providerTxID string, rawPayload []byte, latePayment bool) error {
	var current string
	err := b.pool.QueryRow(ctx,
		`SELECT status FROM payment_intents WHERE id = $1`, intentID).Scan(&current)
	if err != nil {
		return err
	}
	var edgeID string
	if latePayment {
		edgeID = "P6"
	} else {
		edgeID = "P4"
	}
	e, _ := findEdge(paymentEdges(), edgeID)
	return b.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO payment_events (payment_intent_id, provider_transaction_id, raw_payload, signature_ok, processed_at, result)
			VALUES ($1, $2, $3, true, now(), 'needs_reconciliation')
			ON CONFLICT (provider_transaction_id) DO NOTHING`, intentID, providerTxID, rawPayload); err != nil {
			return err
		}
		if current != e.From {
			return ErrTransitionConflict
		}
		return transitionCAS(ctx, tx, "payment_intents", intentID, e)
	})
}

// MarkFailed applies P5.
func (b *Billing) MarkFailed(ctx context.Context, intentID string) error {
	e, _ := findEdge(paymentEdges(), "P5")
	return b.withTx(ctx, func(tx pgx.Tx) error {
		return transitionCAS(ctx, tx, "payment_intents", intentID, e)
	})
}

// Cancel applies P7 (owner-initiated cancel route, 03-02).
func (b *Billing) Cancel(ctx context.Context, intentID string) error {
	e, _ := findEdge(paymentEdges(), "P7")
	return b.withTx(ctx, func(tx pgx.Tx) error {
		return transitionCAS(ctx, tx, "payment_intents", intentID, e)
	})
}

// AdminResolvePaid applies P8: the audit row is MANDATORY (actor recorded).
func (b *Billing) AdminResolvePaid(ctx context.Context, intentID string, adminUserID string) error {
	e, _ := findEdge(paymentEdges(), "P8")
	return b.withTx(ctx, func(tx pgx.Tx) error {
		// Distinguish unknown intent (404 at the route) from a state race (409):
		// existence first, then the CAS.
		var wsID string
		err := tx.QueryRow(ctx,
			`SELECT workspace_id FROM payment_intents WHERE id = $1`, intentID).Scan(&wsID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := transitionCAS(ctx, tx, "payment_intents", intentID, e); err != nil {
			return err
		}
		if err := grantAllFeeds(ctx, tx, wsID); err != nil {
			return err
		}
		if err := writeAudit(ctx, tx, &adminUserID, "payment_paid", intentID); err != nil {
			return err
		}
		return applySubscriptionForPayment(ctx, tx, wsID)
	})
}

// TrialExpire applies S3 (cron caller in 03-03): zero-grace full dark.
func (b *Billing) TrialExpire(ctx context.Context, workspaceID string) error {
	sub, err := (&Plans{pool: b.pool}).SubscriptionFor(ctx, workspaceID)
	if err != nil {
		return err
	}
	e, _ := findEdge(subscriptionEdges(), "S3")
	return b.withTx(ctx, func(tx pgx.Tx) error {
		if err := transitionCAS(ctx, tx, "subscriptions", sub.ID, e); err != nil {
			return err
		}
		return revokeEntitlements(ctx, tx, workspaceID)
	})
}

// PastDueOpen applies S5; PastDueExpire applies S7 (revoke = dark).
func (b *Billing) PastDueOpen(ctx context.Context, workspaceID string) error {
	sub, err := (&Plans{pool: b.pool}).SubscriptionFor(ctx, workspaceID)
	if err != nil {
		return err
	}
	e, _ := findEdge(subscriptionEdges(), "S5")
	return b.withTx(ctx, func(tx pgx.Tx) error {
		return transitionCAS(ctx, tx, "subscriptions", sub.ID, e)
	})
}

func (b *Billing) PastDueExpire(ctx context.Context, workspaceID string) error {
	sub, err := (&Plans{pool: b.pool}).SubscriptionFor(ctx, workspaceID)
	if err != nil {
		return err
	}
	e, _ := findEdge(subscriptionEdges(), "S7")
	return b.withTx(ctx, func(tx pgx.Tx) error {
		if err := transitionCAS(ctx, tx, "subscriptions", sub.ID, e); err != nil {
			return err
		}
		return revokeEntitlements(ctx, tx, workspaceID)
	})
}

func (b *Billing) withTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// EnsureTrialing applies S1 at signup (passthrough to the catalog store).
func (b *Billing) EnsureTrialing(ctx context.Context, workspaceID, code string) error {
	return (&Plans{pool: b.pool}).EnsureTrialing(ctx, workspaceID, code)
}

// CreateIntentForWorkspace passthrough (the catalog store owns creation).
func (b *Billing) CreateIntentForWorkspace(ctx context.Context, workspaceID, code string) (Intent, error) {
	return (&Plans{pool: b.pool}).CreateIntentForWorkspace(ctx, workspaceID, code)
}

// SubscriptionFor passthrough (test + caller convenience).
func (b *Billing) SubscriptionFor(ctx context.Context, workspaceID string) (Subscription, error) {
	return (&Plans{pool: b.pool}).SubscriptionFor(ctx, workspaceID)
}

// GetIntent passthrough (query convenience).
func (b *Billing) GetIntent(ctx context.Context, id string) (Intent, error) {
	return (&Plans{pool: b.pool}).GetIntent(ctx, id)
}
