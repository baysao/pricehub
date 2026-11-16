// Package usage owns the durable call counter (migration 0007): one row per
// API key per period, incremented by exactly one writer (ratelimit.Limiter).
package usage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Counter reads and writes the durable counter. The unexported now seam lets
// tests pin the clock (LEARNINGS L-015: tests never sleep).
type Counter struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewCounter(pool *pgxpool.Pool) *Counter {
	return &Counter{pool: pool, now: time.Now}
}

// Increment bumps the durable count for one api key in one period. It is the
// only writer of usage_counters (upsert; the UNIQUE(api_key_id, period_start)
// key makes concurrent increments additive, never lost).
func (c *Counter) Increment(ctx context.Context, keyID string, periodStart time.Time) error {
	_, err := c.pool.Exec(ctx, `
		INSERT INTO usage_counters (api_key_id, period_start, calls)
		VALUES ($1, $2, 1)
		ON CONFLICT (api_key_id, period_start)
		DO UPDATE SET calls = usage_counters.calls + 1`, keyID, periodStart.UTC())
	if err != nil {
		return fmt.Errorf("usage_counters increment: %w", err)
	}
	return nil
}

// Calls returns the durable count for one api key in one period; 0 when no row
// exists yet (a period nobody has been billed against costs nothing to read).
func (c *Counter) Calls(ctx context.Context, keyID string, periodStart time.Time) (int64, error) {
	var calls int64
	err := c.pool.QueryRow(ctx, `
		SELECT calls FROM usage_counters
		WHERE api_key_id = $1 AND period_start = $2`, keyID, periodStart.UTC()).Scan(&calls)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("usage_counters read: %w", err)
	}
	return calls, nil
}

// Row is one API key's durable count in the period being read.
type Row struct {
	APIKeyID string `json:"api_key_id"`
	Label    string    `json:"label"`
	Calls    int64     `json:"calls"`
}

// CurrentPeriod returns every non-revoked key of the workspace with its
// durable count in periodStart, zero-filled (a key that was never called
// still appears, with calls 0). Period arithmetic belongs to the caller
// (ratelimit.PeriodStart): this package deliberately owns no window math.
func (c *Counter) CurrentPeriod(ctx context.Context, workspaceID string, periodStart time.Time) ([]Row, error) {
	rows, err := c.pool.Query(ctx, `
		SELECT k.id, COALESCE(k.label, ''), COALESCE(uc.calls, 0)
		FROM api_keys k
		LEFT JOIN usage_counters uc
		       ON uc.api_key_id = k.id AND uc.period_start = $2
		WHERE k.workspace_id = $1 AND k.revoked_at IS NULL
		ORDER BY k.created_at, k.id`, workspaceID, periodStart.UTC())
	if err != nil {
		return nil, fmt.Errorf("usage_counters current period: %w", err)
	}
	defer rows.Close()

	out := []Row{}
	for rows.Next() {
		var row Row
		if err := rows.Scan(&row.APIKeyID, &row.Label, &row.Calls); err != nil {
			return nil, fmt.Errorf("usage_counters scan: %w", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("usage_counters rows: %w", err)
	}
	return out, nil
}
