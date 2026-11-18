// Route processing (CONTRACT.md section 7 status schema): route_states holds
// which collector instance serves each feed at which monotonic generation;
// route_change_events appends one row per rotation. All generation arithmetic
// lives here and nowhere else; generation NEVER decreases.
package ingest

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/sqlcompat"
)

// ErrUnknownFeed: the feed is not pre-registered in route_states. The server
// maps it to 400 invalid_parameter.
var ErrUnknownFeed = errors.New("ingest: unknown feed")

// RouteTracker owns route-state transitions inside single transactions.
type RouteTracker struct {
	Pool *pgxpool.Pool
}

// Ingest records a batch arrival from instanceID for feedID and returns the
// authoritative generation. Same instance: the row is untouched and the current
// generation returns with changed=false. New instance: the row rotates
// (generation+1, active_since=now) and a route_change_events row appends with
// reason 'primary_up' when this feed has no prior events, else 'failover'.
func (t *RouteTracker) Ingest(ctx context.Context, feedID, instanceID string) (generation int, changed bool, err error) {
	tx, err := t.Pool.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var currentGen int
	var currentInstance string
	err = tx.QueryRow(ctx,
		`SELECT generation, source_instance_id FROM route_states WHERE feed_id = $1`+sqlcompat.ForUpdate,
		feedID).Scan(&currentGen, &currentInstance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = ErrUnknownFeed
		}
		return 0, false, err
	}

	if currentInstance == instanceID {
		err = tx.Commit(ctx)
		return currentGen, false, err
	}

	newGen := currentGen + 1
	reason := "failover"
	var n int
	if err = tx.QueryRow(ctx,
		`SELECT count(*) FROM route_change_events WHERE feed_id = $1`,
		feedID).Scan(&n); err != nil {
		return 0, false, err
	}
	if n == 0 {
		reason = "primary_up"
	}

	if _, err = tx.Exec(ctx,
		`UPDATE route_states SET source_instance_id = $1, generation = $2, active_since = now() WHERE feed_id = $3`,
		instanceID, newGen, feedID); err != nil {
		return 0, false, err
	}
	if _, err = tx.Exec(ctx,
		`INSERT INTO route_change_events (feed_id, from_instance, to_instance, from_generation, to_generation, reason_code)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		feedID, currentInstance, instanceID, currentGen, newGen, reason); err != nil {
		return 0, false, err
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, false, err
	}
	return newGen, true, nil
}
