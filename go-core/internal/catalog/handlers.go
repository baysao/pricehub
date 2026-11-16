// Package catalog serves the §8 entitlement-filtered, cursor-paginated lists:
// providers, feeds, instruments. Feeds come from route_states (entitlement
// Resolver.Feeds), verdicts from entitlement (filter mode via the request's
// views map, fresh Check fallback), instruments from the live QuoteCache
// (Symbols), so the catalog lists exactly what can be served. No prices here.
package catalog

import (
	"net/http"
	"sort"
	"strings"

	"pricehub/core/internal/apikeys"
	"pricehub/core/internal/entitlement"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/quotes"
)

// instrumentID is the §14 convention: ins_<lowercase symbol>_001.
func instrumentID(symbol string) string {
	return "ins_" + strings.ToLower(symbol) + "_001"
}

// providerOf derives the gate-01 provider id from the feed id:
// feed_<provider>_<...> -> <provider>; a non-conforming feed id stays whole.
func providerOf(feedID string) string {
	rest, ok := strings.CutPrefix(feedID, "feed_")
	if !ok {
		return feedID
	}
	if p, _, found := strings.Cut(rest, "_"); found && p != "" {
		return p
	}
	return rest
}

// row is one list entry; the omitempty fields let one struct serve all three
// lists (feeds: feed_id; providers: provider_id; instruments: all four).
type row struct {
	FeedID       string `json:"feed_id,omitempty"`
	ProviderID   string `json:"provider_id,omitempty"`
	InstrumentID string `json:"instrument_id,omitempty"`
	Symbol       string `json:"symbol,omitempty"`
}

// handler carries the stores. res doubles as feed source and verdict source.
type handler struct {
	res   *entitlement.Resolver
	cache *quotes.QuoteCache
}

// Mount registers the three §8 catalog reads under /v1. The market-data
// middleware chain (apikeys -> entitlement -> ratelimit) wraps these in main.
func Mount(mux *http.ServeMux, res *entitlement.Resolver, cache *quotes.QuoteCache) {
	h := &handler{res: res, cache: cache}
	mux.HandleFunc("GET /v1/providers", h.providers)
	mux.HandleFunc("GET /v1/feeds", h.feeds)
	mux.HandleFunc("GET /v1/instruments", h.instruments)
}

func (h *handler) providers(w http.ResponseWriter, r *http.Request) {
	rows, ok := h.visible(w, r)
	if !ok {
		return
	}
	seen := map[string]bool{}
	out := []row{}
	for _, it := range rows {
		p := providerOf(it.FeedID)
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, row{ProviderID: p})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ProviderID < out[j].ProviderID })
	h.serve(w, r, out, 100, func(ro row) string { return ro.ProviderID })
}

func (h *handler) feeds(w http.ResponseWriter, r *http.Request) {
	rows, ok := h.visible(w, r)
	if !ok {
		return
	}
	out := make([]row, 0, len(rows))
	for _, it := range rows {
		out = append(out, row{FeedID: it.FeedID})
	}
	h.serve(w, r, out, 100, func(ro row) string { return ro.FeedID })
}

func (h *handler) instruments(w http.ResponseWriter, r *http.Request) {
	rows, ok := h.visible(w, r)
	if !ok {
		return
	}
	out := []row{}
	for _, feed := range rows {
		for _, sym := range h.cache.Symbols(feed.FeedID) {
			out = append(out, row{
				FeedID:       feed.FeedID,
				InstrumentID: instrumentID(sym.Symbol),
				Symbol:       sym.Symbol,
			})
		}
	}
	// Deterministic order (cursor pagination requires it; map iteration is not).
	sort.Slice(out, func(i, j int) bool {
		if out[i].FeedID != out[j].FeedID {
			return out[i].FeedID < out[j].FeedID
		}
		return out[i].InstrumentID < out[j].InstrumentID
	})
	// Cursor is feed+instrument: one symbol can exist under several feeds.
	h.serve(w, r, out, 500, func(ro row) string { return ro.FeedID + "/" + ro.InstrumentID })
}

// visible returns every feed the workspace may see (verdict.Serve), in
// Resolver.Feeds order. Any resolver fault is 500 internal (L-011).
func (h *handler) visible(w http.ResponseWriter, r *http.Request) ([]row, bool) {
	kc := apikeys.APIKeyFrom(r.Context())
	feeds, err := h.res.Feeds(r.Context())
	if err != nil {
		httpx.WriteCode(w, r, httpx.CodeInternal, nil)
		return nil, false
	}
	out := make([]row, 0, len(feeds))
	for _, feedID := range feeds {
		v, err := h.res.ViewFrom(r.Context(), kc.WorkspaceID, feedID)
		if err != nil {
			httpx.WriteCode(w, r, httpx.CodeInternal, nil)
			return nil, false
		}
		if v.Serve {
			out = append(out, row{FeedID: feedID})
		}
	}
	return out, true
}

// serve writes one filtered, paginated page. full is the complete ordered
// list; cursor = last row's key (opaque to the client, compared verbatim).
func (h *handler) serve(w http.ResponseWriter, r *http.Request, full []row, cap int, keyOf func(row) string) {
	cursor, limit, ok := httpx.PageRequest(w, r, 50, cap)
	if !ok {
		return
	}
	start := 0
	if cursor != "" {
		start = -1
		for i, row := range full {
			if keyOf(row) == cursor {
				start = i + 1
				break
			}
		}
		if start < 0 {
			httpx.WriteCode(w, r, httpx.CodeInvalidParam, nil)
			return
		}
	}
	end := min(start+limit, len(full))
	page := full[start:end]
	var next *string
	if end < len(full) {
		s := keyOf(page[len(page)-1])
		next = &s
	}
	httpx.WriteJSONPage(w, r, http.StatusOK, page, next)
}
