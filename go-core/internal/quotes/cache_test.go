package quotes

import (
	"testing"
	"time"
)

func newTestCache(ttl, stale time.Duration, now time.Time) (*QuoteCache, *time.Time) {
	c := New(ttl, stale)
	current := now
	c.now = func() time.Time { return current }
	return c, &current
}

func sampleQuote(symbol string) Quote {
	var q Quote
	q.Symbol = symbol
	q.SourceSymbol = "XAUUSDm"
	q.Bid = "3021.120"
	q.Ask = "3021.340"
	q.Timestamps.SourceTimeUTC = "2026-01-15T10:30:00.125Z"
	return q
}

func TestSetGetRoundtrip(t *testing.T) {
	base := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	c, _ := newTestCache(30*time.Second, 5*time.Second, base)

	c.Set("feed_a", "src_1", 4, []Quote{sampleQuote("XAUUSD")})
	got, status := c.Get("feed_a", "XAUUSD")
	if status != StatusAvailable {
		t.Fatalf("status: want available, got %d", status)
	}
	if got.Symbol != "XAUUSD" || got.Bid != "3021.120" || got.Ask != "3021.340" {
		t.Errorf("quote fields wrong: %+v", got)
	}
	if got.Route.SourceInstanceID != "src_1" || got.Route.Generation != 4 {
		t.Errorf("route wrong: %+v", got.Route)
	}
	if got.CaptureMode != CaptureMode {
		t.Errorf("capture mode: want %q, got %q", CaptureMode, got.CaptureMode)
	}
	if got.Timestamps.ObservedAt == "" || got.Timestamps.ReceivedAt == "" {
		t.Errorf("timestamps not stamped: %+v", got.Timestamps)
	}
	if got.AgeMs.Observation != 0 || got.AgeMs.SourceTime < 0 {
		t.Errorf("age wrong: %+v", got.AgeMs)
	}
	if got.QualityFlags == nil {
		t.Error("quality flags must be non-nil empty array")
	}
}

func TestEmptyCacheMiss(t *testing.T) {
	c, _ := newTestCache(30*time.Second, 5*time.Second, time.Now())
	q, status := c.Get("feed_a", "XAUUSD")
	if status != StatusUnavailable {
		t.Errorf("empty cache: want unavailable, got %d", status)
	}
	if q.Symbol != "" || q.Bid != "" {
		t.Errorf("miss must return zero quote, got %+v", q)
	}
}

func TestStaleVsAvailableVsUnavailable(t *testing.T) {
	base := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	c, now := newTestCache(30*time.Second, 5*time.Second, base)

	c.Set("feed_a", "src_1", 1, []Quote{sampleQuote("XAUUSD")})

	*now = base.Add(3 * time.Second)
	if _, status := c.Get("feed_a", "XAUUSD"); status != StatusAvailable {
		t.Errorf("3s age: want available, got %d", status)
	}

	// Older than stale (5s) but within TTL (30s).
	*now = base.Add(10 * time.Second)
	q, status := c.Get("feed_a", "XAUUSD")
	if status != StatusStale {
		t.Errorf("10s age: want stale, got %d", status)
	}
	if q.Symbol == "" {
		t.Error("stale read must still return the snapshot")
	}
	if q.AgeMs.Observation != 10000 {
		t.Errorf("stale read age_ms.observation: want 10000, got %d", q.AgeMs.Observation)
	}

	// Older than TTL: unavailable with a zero quote.
	*now = base.Add(45 * time.Second)
	q, status = c.Get("feed_a", "XAUUSD")
	if status != StatusUnavailable {
		t.Errorf("45s age: want unavailable, got %d", status)
	}
	if q.Symbol != "" || q.Bid != "" {
		t.Errorf("expired read must return zero quote, got %+v", q)
	}
}

func TestSetNewInstanceGeneration(t *testing.T) {
	base := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	c, _ := newTestCache(30*time.Second, 5*time.Second, base)

	c.Set("feed_a", "src_1", 1, []Quote{sampleQuote("XAUUSD")})
	c.Set("feed_a", "src_2", 2, []Quote{sampleQuote("XAUUSD")})
	got, status := c.Get("feed_a", "XAUUSD")
	if status != StatusAvailable {
		t.Fatalf("status: want available, got %d", status)
	}
	if got.Route.SourceInstanceID != "src_2" || got.Route.Generation != 2 {
		t.Errorf("route not rotated: %+v", got.Route)
	}

	// A different feed is unaffected.
	if _, status := c.Get("feed_b", "XAUUSD"); status != StatusUnavailable {
		t.Errorf("other feed: want unavailable, got %d", status)
	}
}

func TestTTLExpiryUnavailable(t *testing.T) {
	base := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	c, now := newTestCache(30*time.Second, 5*time.Second, base)

	c.Set("feed_a", "src_1", 1, []Quote{sampleQuote("XAUUSD")})
	*now = base.Add(31 * time.Second)
	q, status := c.Get("feed_a", "XAUUSD")
	if status != StatusUnavailable || q.Symbol != "" {
		t.Errorf("after TTL: want unavailable zero quote, got %d %+v", status, q)
	}

	// Re-set after expiry serves the fresh snapshot.
	*now = base.Add(40 * time.Second)
	c.Set("feed_a", "src_1", 1, []Quote{sampleQuote("XAUUSD")})
	if _, status := c.Get("feed_a", "XAUUSD"); status != StatusAvailable {
		t.Errorf("re-set after expiry: want available, got %d", status)
	}
}

func TestAgeMsSourceTime(t *testing.T) {
	base := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	c, now := newTestCache(30*time.Second, 5*time.Second, base)

	q := sampleQuote("XAUUSD")
	q.Timestamps.SourceTimeUTC = "2026-01-15T10:29:55.000Z" // 5s before the observation
	c.Set("feed_a", "src_1", 1, []Quote{q})

	*now = base.Add(1 * time.Second)
	got, _ := c.Get("feed_a", "XAUUSD")
	if got.AgeMs.SourceTime != 6000 {
		t.Errorf("age_ms.source_time: want 6000, got %d", got.AgeMs.SourceTime)
	}
	if got.AgeMs.Observation != 1000 {
		t.Errorf("age_ms.observation: want 1000, got %d", got.AgeMs.Observation)
	}
}

// Symbols enumerates the cached symbols for a feed (the catalog surface reads
// this in 04-02); covered here with the real cache.
func TestSymbols(t *testing.T) {
	c := New(30*time.Second, 5000*time.Millisecond)
	if syms := c.Symbols("feed_x"); len(syms) != 0 {
		t.Errorf("empty cache symbols: %v", syms)
	}
	c.Set("feed_x", "inst-1", 1, []Quote{{Symbol: "XAUUSD", Bid: "1", Ask: "2"}})
	c.Set("feed_x", "inst-1", 1, []Quote{{Symbol: "XAUUSD", Bid: "1", Ask: "2"}, {Symbol: "BTCUSD", Bid: "3", Ask: "4"}})
	syms := c.Symbols("feed_x")
	if len(syms) != 2 {
		t.Errorf("symbols: %v", syms)
	}
}
