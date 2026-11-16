// Package marketdata serves the feed-scoped Market Data reads: quotes/latest
// (partial success, §4) and the feed status object (§7). Quotes serve ONLY
// from the RAM QuoteCache; unknown feed = 404 not_found (no existence leak);
// resolver faults = 500 internal (L-011). Also owns the market-data side of
// /v1/usage enrichment (the apikeys.UsageEnricher adapter) and the collector
// last-seen tracker fed by the ingest BatchHook.
package marketdata

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/apikeys"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/quotes"
	"pricehub/core/internal/ratelimit"
	"pricehub/core/internal/usage"
)

// Gate-04 placeholders (§7/§16): real per-feed config lands in 04-04.
const (
	collectorTimeout = 90 * time.Second // §13 heartbeat-absence constant
	staleThresholdMS = 5000
	sessionCalendar  = "open"
)

// LastSeen records the collector's most recent batch arrival per feed. It is
// the ingest BatchHook target; the status endpoint reads it for §7 "collector".
type LastSeen struct {
	mu   sync.RWMutex
	last map[string]time.Time
	now  func() time.Time // injectable for deterministic tests (L-015)
}

// NewLastSeen returns the tracker.
func NewLastSeen() *LastSeen {
	return &LastSeen{last: make(map[string]time.Time), now: time.Now}
}

// Record is the ingest.BatchHook signature: one writer per feed, cheap.
func (ls *LastSeen) Record(feedID string, at time.Time) {
	ls.mu.Lock()
	ls.last[feedID] = at
	ls.mu.Unlock()
}

func (ls *LastSeen) seen(feedID string) (time.Time, bool) {
	ls.mu.RLock()
	at, ok := ls.last[feedID]
	ls.mu.RUnlock()
	return at, ok
}

// Seen exposes the last batch arrival for other market-data surfaces (the SSE
// stream's section 7 collector field reads the same single source of truth).
func (ls *LastSeen) Seen(feedID string) (time.Time, bool) {
	return ls.seen(feedID)
}

// handler carries the stores. pool is read-only over control-plane tables.
type handler struct {
	pool    *pgxpool.Pool
	cache   *quotes.QuoteCache
	last    *LastSeen
	counter *usage.Counter
	plans   ratelimit.PlanSource
}

// Mount registers quotes/latest + feed status on mux and returns the handler
// as the apikeys.UsageEnricher (adapter: usage imports apikeys, so apikeys
// cannot import usage — the interface is declared there, implemented here).
func Mount(mux *http.ServeMux, pool *pgxpool.Pool, cache *quotes.QuoteCache, last *LastSeen) *handler {
	h := &handler{pool: pool, cache: cache, last: last, counter: usage.NewCounter(pool), plans: ratelimit.NewDBPlans(pool)}
	mux.HandleFunc("GET /v1/quotes/latest", h.quotesLatest)
	mux.HandleFunc("GET /v1/feeds/{feedID}/status", h.status)
	return h
}

// maxSymbols is the §8 max-symbols guard.
const maxSymbols = 20

// quotesLatest serves GET /v1/quotes/latest?feed_id=...&symbols=A,B.
func (h *handler) quotesLatest(w http.ResponseWriter, r *http.Request) {
	feedID := r.URL.Query().Get("feed_id")
	if feedID == "" {
		httpx.WriteCode(w, r, httpx.CodeInvalidParam, map[string]any{"field": "feed_id"})
		return
	}
	// Existence check is structural (§4): unknown feed_id rejects the whole
	// request 404 not_found, cross-tenant or not (no existence leak).
	if _, _, _, err := h.routeState(r.Context(), feedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteCode(w, r, httpx.CodeNotFound, map[string]any{"feed_id": feedID})
			return
		}
		httpx.WriteCode(w, r, httpx.CodeInternal, nil)
		return
	}

	raw := r.URL.Query().Get("symbols")
	if strings.TrimSpace(raw) == "" {
		httpx.WriteCode(w, r, httpx.CodeInvalidParam, map[string]any{"field": "symbols"})
		return
	}
	symbols := strings.Split(raw, ",")
	if len(symbols) > maxSymbols {
		httpx.WriteCode(w, r, httpx.CodeValidation, map[string]any{"field": "symbols", "cap": maxSymbols})
		return
	}
	for _, s := range symbols {
		if strings.TrimSpace(s) == "" {
			httpx.WriteCode(w, r, httpx.CodeInvalidParam, map[string]any{"field": "symbols"})
			return
		}
	}

	// Partial success (§4): serve what the cache has, one error per unserved
	// symbol, always HTTP 200. Each served entry is the §14 wire shape: the
	// identity/status envelope wraps the nested quote object, with per-entry
	// collector status from LastSeen (§14 status.{collector,quote}).
	collector := "disconnected"
	if at, ok := h.last.seen(feedID); ok && h.last.now().Sub(at) <= collectorTimeout {
		collector = "connected"
	}
	data := []map[string]any{}
	errs := []httpx.Error{}
	for _, sym := range symbols {
		sym = strings.TrimSpace(sym)
		q, st := h.cache.Get(feedID, sym)
		if st == quotes.StatusUnavailable {
			errs = append(errs, httpx.Error{
				Code:    httpx.CodeSymbolNotFound,
				Message: "Symbol not found for this feed.",
				Details: map[string]any{"symbol": sym},
			})
			continue
		}
		data = append(data, wrapQuote(q, st, collector, providerID(feedID), feedID))
	}
	httpx.WriteEnvelope(w, r, data, errs)
}

// wrapQuote lifts a cache Quote into the CONTRACT.md section 14 wire entry:
// identity + status envelope around the nested quote object. last is null
// when the collector supplied none. asset_class/instrument_type stay gate-01
// placeholders until the instrument catalog carries real classes.
func wrapQuote(q quotes.Quote, st quotes.Status, collector, provider, feedID string) map[string]any {
	var last any
	if q.Last != "" {
		last = q.Last
	}
	return map[string]any{
		"provider_id":     provider,
		"feed_id":         feedID,
		"instrument_id":   "ins_" + strings.ToLower(q.Symbol) + "_001",
		"symbol":          q.Symbol,
		"source_symbol":   q.SourceSymbol,
		"asset_class":     "unknown",
		"instrument_type": "unknown",
		"quote": map[string]any{
			"bid":    q.Bid,
			"ask":    q.Ask,
			"last":   last,
			"mid":    q.Mid,
			"spread": q.Spread,
		},
		"timestamps":    q.Timestamps,
		"age_ms":        q.AgeMs,
		"status":        map[string]any{"collector": collector, "quote": quoteString(st)},
		"capture_mode":  q.CaptureMode,
		"route":         q.Route,
		"quality_flags": q.QualityFlags,
	}
}

// providerID derives the gate-01 provider id from the feed id (§14):
// feed_<provider>_<...> -> <provider>; a non-conforming feed id stays whole.
// Mirrors the catalog's unexported providerOf.
func providerID(feedID string) string {
	rest, ok := strings.CutPrefix(feedID, "feed_")
	if !ok {
		return feedID
	}
	if p, _, found := strings.Cut(rest, "_"); found && p != "" {
		return p
	}
	return rest
}

// status serves GET /v1/feeds/{feedID}/status (§7 object).
func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	feedID := r.PathValue("feedID")
	generation, activeSince, instanceID, err := h.routeState(r.Context(), feedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteCode(w, r, httpx.CodeNotFound, map[string]any{"feed_id": feedID})
			return
		}
		httpx.WriteCode(w, r, httpx.CodeInternal, nil)
		return
	}

	// Quote freshness (§7): available if any cached symbol is servable-fresh,
	// else stale if any listed symbol is past the stale threshold, else
	// unavailable (empty feed or everything past TTL).
	quoteStatus := quotes.StatusUnavailable
	for _, s := range h.cache.Symbols(feedID) {
		_, st := h.cache.Get(feedID, s.Symbol)
		if st == quotes.StatusAvailable {
			quoteStatus = quotes.StatusAvailable
			break
		}
		if st == quotes.StatusStale {
			quoteStatus = quotes.StatusStale
		}
	}

	collector := "disconnected"
	if at, ok := h.last.seen(feedID); ok && h.last.now().Sub(at) <= collectorTimeout {
		collector = "connected"
	}

	httpx.WriteJSON(w, r, http.StatusOK, map[string]any{
		"feed_id": feedID,
		"status": map[string]any{
			"collector":          collector,
			"quote":              quoteString(quoteStatus),
			"route_generation":   generation,
			"route_active_since": activeSince.UTC().Format(time.RFC3339Nano),
			"source_instance_id": instanceID,
			"session_calendar":   sessionCalendar,
			"stale_threshold_ms": staleThresholdMS,
		},
	})
}

// quoteString maps the cache status to the §7 "quote" vocabulary.
func quoteString(st quotes.Status) string {
	switch st {
	case quotes.StatusAvailable:
		return "available"
	case quotes.StatusStale:
		return "stale"
	default:
		return "unavailable"
	}
}

// routeState reads the feed's current route_states row.
func (h *handler) routeState(ctx context.Context, feedID string) (generation int, activeSince time.Time, instanceID string, err error) {
	err = h.pool.QueryRow(ctx,
		`SELECT generation, active_since, source_instance_id FROM route_states WHERE feed_id = $1`,
		feedID).Scan(&generation, &activeSince, &instanceID)
	return generation, activeSince, instanceID, err
}

// EnrichUsage implements apikeys.UsageEnricher: fills the §14 counters from
// the durable usage table and the workspace's plan window.
func (h *handler) EnrichUsage(ctx context.Context, kc apikeys.APIKeyContext, data map[string]any) error {
	plan, err := h.plans.PlanFor(ctx, kc.WorkspaceID)
	if err != nil {
		return fmt.Errorf("usage plan for %s: %w", kc.WorkspaceID, err)
	}
	period := ratelimit.PeriodStart(time.Now(), plan.Window)
	rows, err := h.counter.CurrentPeriod(ctx, kc.WorkspaceID, period)
	if err != nil {
		return fmt.Errorf("usage counters: %w", err)
	}
	data["period_start"] = period.UTC().Format(time.RFC3339)
	counters := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		counters = append(counters, map[string]any{
			"api_key_id": row.APIKeyID,
			"label":      row.Label,
			"calls":      row.Calls,
			"rate_limit": map[string]any{
				"limit":  plan.Requests,
				"window": strconv.Itoa(int(plan.Window.Seconds())) + "s",
			},
		})
	}
	data["counters"] = counters
	return nil
}
