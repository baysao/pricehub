// Package entitlement answers the one question every market-data request asks
// first: may this workspace be served this feed? One pure decision (classify)
// backs both modes of Middleware, so the reject path and the catalog filter
// path can never disagree (GRAFT 1).
package entitlement

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/apikeys"
	"pricehub/core/internal/httpx"
)

const (
	// FeedAll is the workspace-wide grant sentinel (D-004): it passes every feed.
	FeedAll = "*"
	// Capability is the only capability checked on the quote lane.
	Capability = "quotes"
	// GracePeriod is how long a past_due subscription keeps serving after its
	// current_period_end (CONTRACT.md S5).
	GracePeriod = 72 * time.Hour
)

// Verdict is the decision for one workspace + feed.
type Verdict struct {
	Serve   bool
	Missing bool // no live entitlement row and no '*' row
	Expired bool // subscription window (or grace) elapsed
}

// View is the same decision under the name the catalog filter path uses.
type View = Verdict

// classify is the whole entitlement policy, pure: an entitlement row exists,
// and the subscription window says serve. GRAFT 1: the window anchor is
// subscriptions.current_period_end, never updated_at (an unrelated row update
// must never extend service).
//
//	trialing / active  serve while now <= current_period_end (nil = checked in, no window yet)
//	past_due           serve while now <= current_period_end + GracePeriod
//	suspended/cancelled/expired, or past every window → Expired
//	no subscription row (status "") → Missing
func classify(status string, periodEnd *time.Time, now time.Time) Verdict {
	switch status {
	case "":
		return Verdict{Missing: true}
	case "active", "trialing":
		if periodEnd != nil && now.After(*periodEnd) {
			return Verdict{Expired: true}
		}
		return Verdict{Serve: true}
	case "past_due":
		if periodEnd == nil || now.After(periodEnd.Add(GracePeriod)) {
			return Verdict{Expired: true}
		}
		return Verdict{Serve: true}
	default: // suspended, cancelled, expired: no grace.
		return Verdict{Expired: true}
	}
}

// decisionSQL is one round trip: does a live grant exist for this feed (the
// '*' row covers every feed), and what does the workspace's subscription say?
// subscriptions.workspace_id is UNIQUE, so the LEFT JOIN yields exactly one row.
const decisionSQL = `
	SELECT EXISTS (
	         SELECT 1 FROM entitlements e
	         WHERE e.workspace_id = $1
	           AND (e.feed_id = $2 OR e.feed_id = '*')
	           AND e.capability = 'quotes'
	           AND e.revoked_at IS NULL
	       ),
	       COALESCE(s.status, ''),
	       s.current_period_end
	FROM (SELECT $1::uuid AS workspace_id) w
	LEFT JOIN subscriptions s ON s.workspace_id = w.workspace_id`

// Resolver reads entitlement + subscription state. The unexported now seam
// lets tests pin the clock (LEARNINGS L-015: tests never sleep).
type Resolver struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewResolver(pool *pgxpool.Pool) *Resolver {
	return &Resolver{pool: pool, now: time.Now}
}

// Check runs the one decision for one workspace + feed.
func (r *Resolver) Check(ctx context.Context, workspaceID string, feedID string) (Verdict, error) {
	var granted bool
	var status string
	var periodEnd *time.Time
	if err := r.pool.QueryRow(ctx, decisionSQL, workspaceID, feedID).
		Scan(&granted, &status, &periodEnd); err != nil {
		// Fail closed: a resolver error is 500 internal, never a wrong 403.
		return Verdict{}, fmt.Errorf("entitlement resolve: %w", err)
	}
	if !granted {
		return Verdict{Missing: true}, nil
	}
	return classify(status, periodEnd, r.now()), nil
}

// View is Check under the catalog-side name.
func (r *Resolver) View(ctx context.Context, workspaceID string, feedID string) (View, error) {
	return r.Check(ctx, workspaceID, feedID)
}

// Allows reports whether the feed may be served (no verdict details needed).
func (r *Resolver) Allows(ctx context.Context, workspaceID string, feedID string) (bool, error) {
	v, err := r.Check(ctx, workspaceID, feedID)
	if err != nil {
		return false, err
	}
	return v.Serve, nil
}

// Feeds lists every feed the catalog knows (route_states).
func (r *Resolver) Feeds(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT feed_id FROM route_states ORDER BY feed_id`)
	if err != nil {
		return nil, fmt.Errorf("entitlement feeds: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var feedID string
		if err := rows.Scan(&feedID); err != nil {
			return nil, fmt.Errorf("entitlement feeds scan: %w", err)
		}
		out = append(out, feedID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("entitlement feeds rows: %w", err)
	}
	return out, nil
}

type ctxKey int

const viewsKey ctxKey = 0

// AllowedFrom returns the per-feed verdicts decided earlier in this request
// (catalog filter mode). ok is false when the request never passed it.
func AllowedFrom(ctx context.Context) (map[string]View, bool) {
	views, ok := ctx.Value(viewsKey).(map[string]View)
	return views, ok
}

// ViewFrom returns this feed's verdict: the one already decided for this
// request when present (filter mode), otherwise a fresh Check.
func (r *Resolver) ViewFrom(ctx context.Context, workspaceID string, feedID string) (View, error) {
	if views, ok := AllowedFrom(ctx); ok {
		if v, hit := views[feedID]; hit {
			return v, nil
		}
	}
	return r.Check(ctx, workspaceID, feedID)
}

// Middleware runs before the ratelimiter. Route shape picks the mode:
// a request that names a feed (/v1/feeds/{feed}/... or ?feed_id=) gets a
// hard deny; a catalog request gets a per-feed verdict map in its context so
// the catalog can filter without re-deciding. Entitlement is OUTER: a workspace
// with no subscription row is stopped here, before PlanFor is ever reached.
func (r *Resolver) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		workspaceID := apikeys.APIKeyFrom(req.Context()).WorkspaceID
		if workspaceID == "" {
			httpx.WriteCode(w, req, httpx.CodeUnauthenticated, nil)
			return
		}
		ctx := req.Context()

		if feedID, hasFeed := routeFeedID(req); hasFeed {
			view, err := r.Check(ctx, workspaceID, feedID)
			if err != nil {
				httpx.WriteCode(w, req, httpx.CodeInternal, nil)
				return
			}
			switch {
			case view.Missing:
				httpx.WriteCode(w, req, httpx.CodeEntitlementMissing, map[string]any{"feed_id": feedID})
				return
			case view.Expired:
				httpx.WriteCode(w, req, httpx.CodeEntitlementExpired, map[string]any{"feed_id": feedID})
				return
			}
			next.ServeHTTP(w, req)
			return
		}

		// Catalog lane: decide every feed once for this request.
		feeds, err := r.Feeds(ctx)
		if err != nil {
			httpx.WriteCode(w, req, httpx.CodeInternal, nil)
			return
		}
		views := make(map[string]View, len(feeds))
		for _, feedID := range feeds {
			view, err := r.Check(ctx, workspaceID, feedID)
			if err != nil {
				httpx.WriteCode(w, req, httpx.CodeInternal, nil)
				return
			}
			views[feedID] = view
		}
		next.ServeHTTP(w, req.WithContext(context.WithValue(ctx, viewsKey, views)))
	})
}

// routeFeedID returns the feed a request names: the path segment after
// /v1/feeds/, else the feed_id query parameter, else ok=false (catalog lane).
func routeFeedID(r *http.Request) (string, bool) {
	const prefix = "/v1/feeds/"
	if strings.HasPrefix(r.URL.Path, prefix) {
		rest := strings.TrimPrefix(r.URL.Path, prefix)
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			rest = rest[:i]
		}
		if rest != "" {
			return rest, true
		}
	}
	if feedID := r.URL.Query().Get("feed_id"); feedID != "" {
		return feedID, true
	}
	return "", false
}
