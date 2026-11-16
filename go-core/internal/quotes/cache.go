// Package quotes owns the RAM quote cache: the ONLY market-data holding area
// (CONTRACT.md section 7, storage invariant). Quotes live in memory with a TTL
// and a stale threshold; an empty cache on restart is correct behavior. The
// Quote struct is defined here once and reused by every market-data endpoint.
package quotes

import (
	"sort"
	"sync"
	"time"
)

// Quote is the CONTRACT.md section 7 quote object minus envelope fields
// (provider/feed/instrument ids, status object, meta). bid/ask/last/mid/spread
// are decimal strings, never floats. age_ms is computed at read time.
type Quote struct {
	Symbol       string `json:"symbol"`
	SourceSymbol string `json:"source_symbol"`
	Bid          string `json:"bid"`
	Ask          string `json:"ask"`
	Last         string `json:"last,omitempty"`
	Mid          string `json:"mid,omitempty"`
	Spread       string `json:"spread,omitempty"`
	Timestamps   struct {
		SourceTimeUTC string `json:"source_time_utc"`
		ObservedAt    string `json:"observed_at"`
		ReceivedAt    string `json:"received_at"`
	} `json:"timestamps"`
	AgeMs struct {
		Observation int64 `json:"observation"`
		SourceTime  int64 `json:"source_time"`
	} `json:"age_ms"`
	CaptureMode string `json:"capture_mode"`
	Route       struct {
		SourceInstanceID string `json:"source_instance_id"`
		Generation       int    `json:"generation"`
	} `json:"route"`
	QualityFlags []string `json:"quality_flags"`
}

// Status is the quote freshness (CONTRACT.md section 7 "quote" field values).
type Status int

const (
	StatusAvailable Status = iota
	StatusStale
	StatusUnavailable
)

// CaptureMode is fixed here: the collector polls MT5 over HTTPS.
const CaptureMode = "mt5_polling"

// entry is the internal snapshot: quote fields plus the read-time age inputs.
type entry struct {
	quote      Quote
	observedAt time.Time
	receivedAt time.Time
	instanceID string
	generation int
}

// QuoteCache stores per-feed per-symbol snapshots in RAM. Safe for concurrent
// use; a single RWMutex guards the whole map (2-symbol batches, low traffic).
type QuoteCache struct {
	mu      sync.RWMutex
	entries map[string]map[string]entry // feed -> symbol -> snapshot
	ttl     time.Duration
	stale   time.Duration
	now     func() time.Time // injectable for deterministic tests
}

// New returns a cache with the given TTL and stale threshold. There is no
// persistence: a fresh process starts empty.
func New(ttl, stale time.Duration) *QuoteCache {
	return &QuoteCache{
		entries: make(map[string]map[string]entry),
		ttl:     ttl,
		stale:   stale,
		now:     time.Now,
	}
}

// Set replaces the snapshot for every symbol in the batch under the serving
// route (instance + generation).
func (c *QuoteCache) Set(feed, instanceID string, generation int, quotes []Quote) {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	feedMap := c.entries[feed]
	if feedMap == nil {
		feedMap = make(map[string]entry)
		c.entries[feed] = feedMap
	}
	for i := range quotes {
		q := quotes[i]
		q.Timestamps.ObservedAt = now.UTC().Format(time.RFC3339Nano)
		q.Timestamps.ReceivedAt = now.UTC().Format(time.RFC3339Nano)
		q.CaptureMode = CaptureMode
		q.Route.SourceInstanceID = instanceID
		q.Route.Generation = generation
		q.QualityFlags = []string{}
		feedMap[q.Symbol] = entry{
			quote:      q,
			observedAt: now,
			receivedAt: now,
			instanceID: instanceID,
			generation: generation,
		}
	}
}

// SymbolRef names one cached instrument (no prices): the catalog lists these.
type SymbolRef struct {
	Symbol       string
	SourceSymbol string
}

// Symbols returns the feed's symbols that still have a servable (within TTL)
// snapshot, sorted by symbol. Read-only: it never changes cache semantics.
func (c *QuoteCache) Symbols(feed string) []SymbolRef {
	now := c.now()
	c.mu.RLock()
	out := make([]SymbolRef, 0, len(c.entries[feed]))
	for sym, e := range c.entries[feed] {
		if now.Sub(e.observedAt) > c.ttl {
			continue
		}
		out = append(out, SymbolRef{Symbol: sym, SourceSymbol: e.quote.SourceSymbol})
	}
	c.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

// Get returns the latest snapshot for one symbol plus its freshness. age_ms is
// computed at read time from the snapshot's observed/received instants.
func (c *QuoteCache) Get(feed, symbol string) (Quote, Status) {
	c.mu.RLock()
	e, ok := c.entries[feed][symbol]
	c.mu.RUnlock()
	if !ok {
		return Quote{}, StatusUnavailable
	}
	now := c.now()
	age := now.Sub(e.observedAt)
	if age > c.ttl {
		return Quote{}, StatusUnavailable
	}
	q := e.quote
	q.Timestamps.ObservedAt = e.observedAt.UTC().Format(time.RFC3339Nano)
	q.Timestamps.ReceivedAt = e.receivedAt.UTC().Format(time.RFC3339Nano)
	q.CaptureMode = CaptureMode
	q.Route.SourceInstanceID = e.instanceID
	q.Route.Generation = e.generation
	q.QualityFlags = []string{}
	q.AgeMs.Observation = age.Milliseconds()
	if e.quote.Timestamps.SourceTimeUTC != "" {
		if st, err := time.Parse(time.RFC3339Nano, e.quote.Timestamps.SourceTimeUTC); err == nil {
			q.AgeMs.SourceTime = now.Sub(st).Milliseconds()
			if q.AgeMs.SourceTime < 0 {
				q.AgeMs.SourceTime = 0
			}
		}
	}
	status := StatusAvailable
	if age > c.stale {
		status = StatusStale
	}
	return q, status
}
