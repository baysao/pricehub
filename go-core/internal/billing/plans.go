// Package billing owns the money machines: plan catalog with immutable
// versions, the payment + subscription transition machines (CONTRACT.md
// section 9, CAS-guarded), entitlement side-effects, and the invoice skeleton.
// Every state write goes through the CAS transition in machine.go; there is no
// second status-write path.
package billing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTransitionConflict = errors.New("state moved concurrently (CAS conflict)")
	ErrUnknownPlan        = errors.New("unknown plan code")
	ErrNoSubscription     = errors.New("no subscription for workspace")
	ErrNotFound           = errors.New("not found")
)

// PlanVersion is an immutable price/configuration snapshot.
type PlanVersion struct {
	ID            string
	PlanID        string
	Version       int
	AmountMinor   int64
	Currency      string
	Cycle         string
	TrialDays     int
	FeedsScope    string
	RateLimit     int
	RateLimitWindow int
}

type Intent struct {
	ID          string
	WorkspaceID string
	PlanVersionID string
	AmountMinor int64
	Currency    string
	OrderCode   string
	Status      string
	ExpiresAt   time.Time
}

type Plans struct{ pool *pgxpool.Pool }

func NewPlans(pool *pgxpool.Pool) *Plans { return &Plans{pool: pool} }

// Current resolves the live version for a plan code.
func (p *Plans) Current(ctx context.Context, code string) (PlanVersion, error) {
	var v PlanVersion
	err := p.pool.QueryRow(ctx, `
		SELECT pv.id, p.id, pv.version, pv.amount_minor, pv.currency, pv.cycle,
		       pv.trial_days, pv.feeds_scope, pv.rate_limit_requests, pv.rate_limit_window_seconds
		FROM plans p JOIN plan_versions pv ON pv.id = p.current_version_id
		WHERE p.code = $1`, code).
		Scan(&v.ID, &v.PlanID, &v.Version, &v.AmountMinor, &v.Currency, &v.Cycle,
			&v.TrialDays, &v.FeedsScope, &v.RateLimit, &v.RateLimitWindow)
	if err == pgx.ErrNoRows {
		return PlanVersion{}, ErrUnknownPlan
	}
	return v, err
}

// orderPrefix is environment-pinned: sandbox and production codes can never
// collide or cross over (PLANNING.md order_code rule).
func orderPrefix() string {
	p := strings.TrimSpace(os.Getenv("BILLING_ORDER_PREFIX"))
	if p == "" {
		p = "PH1-"
	}
	return p
}

func randCode(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return strings.ToUpper(hex.EncodeToString(b))
}

// CreateIntentForWorkspace locks the current plan version's amount + currency
// into a new intent (status created, P1's precondition). Expiry: 30 minutes.
func (p *Plans) CreateIntentForWorkspace(ctx context.Context, workspaceID, code string) (Intent, error) {
	v, err := p.Current(ctx, code)
	if err != nil {
		return Intent{}, err
	}
	var in Intent
	err = p.pool.QueryRow(ctx, `
		INSERT INTO payment_intents (workspace_id, plan_version_id, amount_minor, currency,
		                             order_code, status, expires_at)
		VALUES ($1, $2, $3, $4, $5, 'created', now() + interval '30 minutes')
		RETURNING id, workspace_id, plan_version_id, amount_minor, currency, order_code, status, expires_at`,
		workspaceID, v.ID, v.AmountMinor, v.Currency, orderPrefix()+randCode(6)).
		Scan(&in.ID, &in.WorkspaceID, &in.PlanVersionID, &in.AmountMinor, &in.Currency,
			&in.OrderCode, &in.Status, &in.ExpiresAt)
	return in, err
}

// GetIntent returns the intent row.
func (p *Plans) GetIntent(ctx context.Context, id string) (Intent, error) {
	var in Intent
	err := p.pool.QueryRow(ctx, `
		SELECT id, workspace_id, plan_version_id, amount_minor, currency, order_code, status, expires_at
		FROM payment_intents WHERE id = $1`, id).
		Scan(&in.ID, &in.WorkspaceID, &in.PlanVersionID, &in.AmountMinor, &in.Currency,
			&in.OrderCode, &in.Status, &in.ExpiresAt)
	if err == pgx.ErrNoRows {
		return Intent{}, ErrNotFound
	}
	return in, err
}

// EnsureTrialing implements S1: a trialing subscription at signup (7 days per
// the plan version). Idempotent: re-login does nothing.
func (p *Plans) EnsureTrialing(ctx context.Context, workspaceID, code string) error {
	v, err := p.Current(ctx, code)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO subscriptions (workspace_id, plan_id, plan_version_id, status, current_period_end)
		VALUES ($1, $2, $3, 'trialing', now() + make_interval(days => $4::int))
		ON CONFLICT (workspace_id) DO NOTHING`,
		workspaceID, v.PlanID, v.ID, v.TrialDays)
	return err
}

// SubscriptionFor returns the workspace's subscription row (machine state).
func (p *Plans) SubscriptionFor(ctx context.Context, workspaceID string) (Subscription, error) {
	var s Subscription
	err := p.pool.QueryRow(ctx, `
		SELECT id, workspace_id, plan_id, plan_version_id, status,
		       COALESCE(current_period_end, '0001-01-01'::timestamptz)
		FROM subscriptions WHERE workspace_id = $1`, workspaceID).
		Scan(&s.ID, &s.WorkspaceID, &s.PlanID, &s.PlanVersionID, &s.Status, &s.PeriodEnd)
	if err == pgx.ErrNoRows {
		return Subscription{}, ErrNoSubscription
	}
	return s, err
}

// Subscription is the machine's state row.
type Subscription struct {
	ID          string
	WorkspaceID string
	PlanID      string
	PlanVersionID string
	Status      string
	PeriodEnd   time.Time
}

// IntentByOrderCode resolves an intent by its SePay order reference.
func (p *Plans) IntentByOrderCode(ctx context.Context, orderCode string) (Intent, error) {
	var in Intent
	err := p.pool.QueryRow(ctx, `
		SELECT id, workspace_id, plan_version_id, amount_minor, currency, order_code, status, expires_at
		FROM payment_intents WHERE order_code = $1`, orderCode).
		Scan(&in.ID, &in.WorkspaceID, &in.PlanVersionID, &in.AmountMinor, &in.Currency,
			&in.OrderCode, &in.Status, &in.ExpiresAt)
	if err == pgx.ErrNoRows {
		return Intent{}, ErrNotFound
	}
	return in, err
}

// IntentByOrderCode passthrough on Billing.
func (b *Billing) IntentByOrderCode(ctx context.Context, orderCode string) (Intent, error) {
	return (&Plans{pool: b.pool}).IntentByOrderCode(ctx, orderCode)
}
