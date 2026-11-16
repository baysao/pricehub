// Package sse serves GET /v1/stream (CONTRACT.md section 6): token-only
// authentication via the streamtoken registry, stream_open as the mandatory
// first event, quote events read from the RAM quote cache at the feed poll
// cadence, source_status/source_changed on route rotations, keep-alive comment
// frames, per-symbol coalescing and the one fixed slow-consumer behavior. No
// replay and no buffering: the cache is the only coalescing buffer, a
// reconnect reads the next fresh snapshot, and the stream runs on the request
// goroutine alone (no per-connection goroutines to leak).
package sse

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"pricehub/core/internal/entitlement"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/ingest"
	"pricehub/core/internal/marketdata"
	"pricehub/core/internal/quotes"
	"pricehub/core/internal/streamtoken"
)

// Shipped defaults (CONTRACT.md section 6). The interval constants are the
// contract values; tests shrink them through Config, production keeps these.
const (
	// ProtocolVersion is the stream_open protocol_version, fixed at "1".
	ProtocolVersion = "1"
	// MaxSymbols is the section 8 max-symbols guard, shared with REST.
	MaxSymbols = 20

	// DefaultPollInterval is the feed poll cadence placeholder until gate-04
	// ships per-feed config (rule: polling <= stale threshold, section 7).
	DefaultPollInterval = 5 * time.Second
	// DefaultKeepalive: ": keepalive" comment frames every 15s of silence.
	DefaultKeepalive = 15 * time.Second
	// DefaultIdleResend: tick-unchanged symbols re-sent at most once per 30s.
	DefaultIdleResend = 30 * time.Second
	// DefaultSaturation: sustained send-buffer saturation before the
	// slow_consumer error and close.
	DefaultSaturation = 60 * time.Second
	// DefaultWriteWait bounds one wire write; it caps how long a stalled
	// client may hold the stream loop and how long a saturation sample lasts.
	DefaultWriteWait = 5 * time.Second

	// collectorTimeout is the section 13 heartbeat-absence constant, mirroring
	// marketdata: no batch for 90s means the collector is disconnected.
	collectorTimeout = 90 * time.Second
)

// Gate-04 placeholders mirroring marketdata so the section 7 status object
// stays one object everywhere until per-feed config lands.
const (
	sessionCalendar  = "open"
	staleThresholdMS = 5000
)

// EntitlementChecker is the authorization decision behind the section 6
// guarantee that entitlement is checked at connect and per tick.
// *entitlement.Resolver satisfies it through the pgx pool.
type EntitlementChecker interface {
	Check(ctx context.Context, workspaceID, feedID string) (entitlement.Verdict, error)
}

// Deps carries the stream's collaborators.
type Deps struct {
	Registry    *streamtoken.Registry
	Cache       *quotes.QuoteCache
	Entitlement EntitlementChecker
	Hub         *ingest.Hub
	LastSeen    *marketdata.LastSeen

	// WrapWriter, when set, wraps the response writer before the stream's
	// response controller is built. Production leaves it nil. Tests use it to
	// simulate a saturated send buffer deterministically: real kernel buffers
	// on loopback absorb megabytes and then fail writes in
	// platform-dependent ways (on Windows the next conn write fails instantly
	// with a deadline error and net/http cancels the request context), so the
	// section 6 sustained-saturation behavior cannot be driven through a real
	// socket reliably. The wrapper keeps the real deadline mechanics: it
	// receives the handler's SetWriteDeadline calls and decides per write.
	WrapWriter func(http.ResponseWriter) http.ResponseWriter
}

// Config carries the injectable intervals; zero fields fall back to the
// shipped contract defaults above.
type Config struct {
	PollInterval time.Duration
	Keepalive    time.Duration
	IdleResend   time.Duration
	Saturation   time.Duration
	WriteWait    time.Duration
}

func (c Config) withDefaults() Config {
	if c.PollInterval <= 0 {
		c.PollInterval = DefaultPollInterval
	}
	if c.Keepalive <= 0 {
		c.Keepalive = DefaultKeepalive
	}
	if c.IdleResend <= 0 {
		c.IdleResend = DefaultIdleResend
	}
	if c.Saturation <= 0 {
		c.Saturation = DefaultSaturation
	}
	if c.WriteWait <= 0 {
		c.WriteWait = DefaultWriteWait
	}
	return c
}

// Mount registers GET /v1/stream on mux. The route carries its own token-only
// auth (the API-key plane never sees it) and re-checks entitlement per tick.
func Mount(mux *http.ServeMux, deps Deps, cfg Config) {
	h := &handler{deps: deps, cfg: cfg.withDefaults()}
	mux.Handle("GET /v1/stream", http.HandlerFunc(h.serve))
}

type handler struct {
	deps Deps
	cfg  Config
}

// serve validates, then runs the stream loop. Pre-open failures are section 2
// error envelopes; everything after the first byte is SSE frames.
func (h *handler) serve(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	token := q.Get("token")
	// Token-only auth (section 6): an absent or non-token credential — an API
	// key is never a stream credential — is unauthenticated, while an
	// st_-prefixed but unknown/spent/expired token is invalid_parameter.
	if !strings.HasPrefix(token, "st_") {
		httpx.WriteCode(w, r, httpx.CodeUnauthenticated, nil)
		return
	}
	feedID := q.Get("feed_id")
	if feedID == "" {
		httpx.WriteCode(w, r, httpx.CodeInvalidParam, map[string]any{"field": "feed_id"})
		return
	}
	rawSymbols := q.Get("symbols")
	if strings.TrimSpace(rawSymbols) == "" {
		httpx.WriteCode(w, r, httpx.CodeInvalidParam, map[string]any{"field": "symbols"})
		return
	}
	symbols := strings.Split(rawSymbols, ",")
	if len(symbols) > MaxSymbols {
		httpx.WriteCode(w, r, httpx.CodeValidation, map[string]any{"field": "symbols", "cap": MaxSymbols})
		return
	}
	for i := range symbols {
		symbols[i] = strings.TrimSpace(symbols[i])
		if symbols[i] == "" {
			httpx.WriteCode(w, r, httpx.CodeInvalidParam, map[string]any{"field": "symbols"})
			return
		}
	}

	// Parameter validation precedes the burn: a 400 must not spend a token.
	workspaceID, err := h.deps.Registry.Consume(token)
	if err != nil {
		httpx.WriteCode(w, r, httpx.CodeInvalidParam, map[string]any{"reason": err.Error()})
		return
	}

	// Entitlement at connect (section 6), fail-closed on resolver faults
	// (L-011): the stream never half-opens on a fault.
	verdict, err := h.deps.Entitlement.Check(r.Context(), workspaceID, feedID)
	if err != nil {
		httpx.WriteCode(w, r, httpx.CodeInternal, nil)
		return
	}
	switch {
	case verdict.Missing:
		httpx.WriteCode(w, r, httpx.CodeEntitlementMissing, map[string]any{"feed_id": feedID})
		return
	case verdict.Expired:
		httpx.WriteCode(w, r, httpx.CodeEntitlementExpired, map[string]any{"feed_id": feedID})
		return
	}

	// Session cap (section 6): the burn already happened, so an over-cap
	// connect costs the caller their fresh token — the registry documents that
	// ordering. Release registers only on the success path, pairing Admit.
	if err := h.deps.Registry.Admit(workspaceID); err != nil {
		httpx.WriteCode(w, r, httpx.CodeForbidden, nil)
		return
	}
	defer h.deps.Registry.Release(workspaceID)

	// Stream registration ends with the request lifecycle in every path below.
	var hubCh <-chan ingest.RouteChange
	var unsubscribe func()
	if h.deps.Hub != nil {
		hubCh, unsubscribe = h.deps.Hub.Subscribe()
		defer unsubscribe()
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	if h.deps.WrapWriter != nil {
		w = h.deps.WrapWriter(w)
	}
	rc := http.NewResponseController(w)

	poll := time.NewTicker(h.cfg.PollInterval)
	defer poll.Stop()
	ka := time.NewTicker(h.cfg.Keepalive)
	defer ka.Stop()

	s := &stream{
		h:          h,
		w:          w,
		rc:         rc,
		r:          r,
		wsID:       workspaceID,
		feedID:     feedID,
		symbols:    symbols,
		lastSent:   make(map[string]string, len(symbols)),
		lastSentAt: make(map[string]time.Time, len(symbols)),
		ka:         ka,
	}
	if !s.send("stream_open", map[string]any{
		"protocol_version": ProtocolVersion,
		"feed_id":          feedID,
		"symbols":          symbols,
	}) {
		return
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case <-poll.C:
			if !s.tick() {
				return
			}
		case ev := <-hubCh:
			if !s.routeChange(ev) {
				return
			}
		case <-ka.C:
			if !s.keepalive() {
				return
			}
		}
	}
}

// stream holds one connection's emission state. It runs entirely on the
// request goroutine: writes go straight to the wire (bounded by WriteWait),
// the quote cache is the coalescing buffer, and there is no per-connection
// queue or goroutine to leak.
type stream struct {
	h          *handler
	w          http.ResponseWriter
	rc         *http.ResponseController
	r          *http.Request
	wsID       string
	feedID     string
	symbols    []string
	currentGen int
	haveGen    bool
	lastSent   map[string]string    // symbol -> last-sent content fingerprint
	lastSentAt map[string]time.Time // symbol -> last send, drives the idle resend cap
	lastWrite  time.Time
	saturated  time.Time    // zero when not saturated; else the window start
	ka         *time.Ticker // reset on every write so silence gaps stay <= Keepalive
}

// tick runs one poll cycle: entitlement first (per-tick, section 6), then one
// quote event per subscribed symbol straight from the cache. Reading the
// latest snapshot per tick IS the per-symbol coalescing: intermediates are
// dropped by construction and nothing is queued.
func (s *stream) tick() bool {
	verdict, err := s.h.deps.Entitlement.Check(s.r.Context(), s.wsID, s.feedID)
	if err != nil {
		// Fail closed: a resolver fault ends the stream with an internal
		// error event, never a wrong serve. The send's return value is the
		// write outcome, not the stream decision - the stream always closes.
		s.send("error", errorEnvelope(httpx.CodeInternal, "Entitlement check failed.", s.r))
		return false
	}
	switch {
	case verdict.Expired:
		s.send("error", errorEnvelope(httpx.CodeEntitlementExpired, "Entitlement expired; stream closing.", s.r))
		return false
	case verdict.Missing:
		s.send("error", errorEnvelope(httpx.CodeForbidden, "Entitlement revoked or missing; stream closing.", s.r))
		return false
	}

	now := time.Now()
	for _, sym := range s.symbols {
		q, st := s.h.deps.Cache.Get(s.feedID, sym)
		if st == quotes.StatusUnavailable {
			continue
		}
		fp := quoteFingerprint(q)
		if fp == s.lastSent[sym] && now.Sub(s.lastSentAt[sym]) < s.h.cfg.IdleResend {
			continue // idle symbol: re-sent at most once per IdleResend
		}
		if !s.quote(q) {
			return false
		}
		s.lastSent[sym] = fp
		s.lastSentAt[sym] = now
	}
	return true
}

// quote emits one quote event; on a route-generation jump it emits
// source_changed FIRST (section 6 ordering), even when the hub notification
// has not been drained yet — the banner can never lose to the new-route quote.
func (s *stream) quote(q quotes.Quote) bool {
	if s.haveGen && q.Route.Generation > s.currentGen {
		if !s.send("source_changed", map[string]int{
			"from_generation": s.currentGen,
			"to_generation":   q.Route.Generation,
		}) {
			return false
		}
	}
	s.currentGen = q.Route.Generation
	s.haveGen = true
	return s.send("quote", q)
}

// routeChange handles one hub rotation: source_changed with the tracker's
// authoritative from/to generations, then the refreshed section 7 status
// object. Both precede the next tick's quotes because the loop is single-
// threaded. A rotation already announced by the quote-side generation jump
// only refreshes the status object.
func (s *stream) routeChange(ev ingest.RouteChange) bool {
	if !s.haveGen || ev.ToGeneration > s.currentGen {
		if !s.send("source_changed", map[string]int{
			"from_generation": ev.FromGeneration,
			"to_generation":   ev.ToGeneration,
		}) {
			return false
		}
		s.currentGen = ev.ToGeneration
		s.haveGen = true
	}
	return s.send("source_status", s.statusObject(ev))
}

// statusObject builds the section 7 status object for a rotation; collector
// freshness reads the same LastSeen the REST status endpoint uses.
func (s *stream) statusObject(ev ingest.RouteChange) map[string]any {
	collector := "disconnected"
	if at, ok := s.h.deps.LastSeen.Seen(ev.FeedID); ok && time.Since(at) <= collectorTimeout {
		collector = "connected"
	}
	return map[string]any{
		"collector":          collector,
		"quote":              s.quoteStatus(),
		"route_generation":   ev.ToGeneration,
		"route_active_since": ev.At.UTC().Format(time.RFC3339Nano),
		"source_instance_id": ev.SourceInstanceID,
		"session_calendar":   sessionCalendar,
		"stale_threshold_ms": staleThresholdMS,
	}
}

// quoteStatus classifies the feed's quote freshness from the cache (section 7
// vocabulary), mirroring the REST status endpoint.
func (s *stream) quoteStatus() string {
	worst := quotes.StatusUnavailable
	for _, ref := range s.h.deps.Cache.Symbols(s.feedID) {
		_, st := s.h.deps.Cache.Get(s.feedID, ref.Symbol)
		if st == quotes.StatusAvailable {
			return "available"
		}
		if st == quotes.StatusStale {
			worst = quotes.StatusStale
		}
	}
	if worst == quotes.StatusStale {
		return "stale"
	}
	return "unavailable"
}

// keepalive writes a comment frame when the stream has been silent for the
// keepalive interval (section 6).
func (s *stream) keepalive() bool {
	if time.Since(s.lastWrite) < s.h.cfg.Keepalive {
		return true
	}
	return s.write([]byte(": keepalive\n\n"))
}

// send marshals and writes one event frame. ok=false ends the stream.
func (s *stream) send(event string, data any) bool {
	buf, err := json.Marshal(data)
	if err != nil {
		// An unserializable event is a programming error; end the stream
		// rather than emit a corrupt frame.
		return false
	}
	var b strings.Builder
	b.WriteString("event: ")
	b.WriteString(event)
	b.WriteString("\ndata: ")
	b.Write(buf)
	b.WriteString("\n\n")
	return s.write([]byte(b.String()))
}

// write pushes one frame through the saturation bookkeeping (section 6
// slow-consumer behavior):
//
//   - the write deadline bounds each frame; a frame whose write consumed the
//     whole window (blocked until it completed) or that failed with a deadline
//     error means the send buffer stayed saturated for that whole window;
//   - the sustained-saturation window starts at the first such write and
//     elapses only through consecutive saturated writes - any fast successful
//     write resets it;
//   - once the window elapses, the slow_consumer error event is attempted
//     (best effort: the buffer is saturated, delivery is not guaranteed) and
//     the stream closes;
//   - a deadline-hit write may deliver only part of its frame; a client that
//     slow is reconnecting anyway (no replay), so the server keeps attempting
//     until the window elapses instead of closing early.
//
// The deadline is re-armed before the chunk-terminator flush: a flush failure
// is invisible to the handler but cancels the request context server-side,
// which would end the stream without its error event.
func (s *stream) write(frame []byte) bool {
	_ = s.rc.SetWriteDeadline(time.Now().Add(s.h.cfg.WriteWait))
	start := time.Now()
	_, err := s.w.Write(frame)
	slow := time.Since(start) >= s.h.cfg.WriteWait
	_ = s.rc.SetWriteDeadline(time.Now().Add(s.h.cfg.WriteWait))
	_ = s.rc.Flush()
	now := time.Now()
	if err == nil && !slow {
		s.saturated = time.Time{}
		s.lastWrite = now
		s.ka.Reset(s.h.cfg.Keepalive)
		return true
	}
	if err != nil && !errors.Is(err, os.ErrDeadlineExceeded) {
		// Broken pipe or connection reset: the client is gone; nothing to send.
		return false
	}
	// Saturation sample: the buffer stayed full for the whole window.
	if s.saturated.IsZero() {
		s.saturated = start
	}
	if now.Sub(s.saturated) >= s.h.cfg.Saturation {
		s.closeSlow()
		return false
	}
	// The sustained-saturation window is still open: keep the stream alive and
	// keep attempting writes.
	return true
}

// closeSlow attempts the section 6 slow_consumer error event with a fresh
// deadline and ends the stream. The frame may still not land on a fully
// stalled client; reconnect (no replay) is the client's recovery. The
// deadline is re-armed afterwards so the server's own response terminator can
// flush and the connection closes cleanly.
func (s *stream) closeSlow() {
	_ = s.rc.SetWriteDeadline(time.Now().Add(s.h.cfg.WriteWait))
	_, _ = s.w.Write(errorFrame(httpx.CodeSlowConsumer, "Stream closed: consumer too slow.", s.r))
	_ = s.rc.Flush()
	_ = s.rc.SetWriteDeadline(time.Now().Add(s.h.cfg.WriteWait))
}

// errorEnvelope builds the section 6 envelope-shaped error event payload.
func errorEnvelope(code, message string, r *http.Request) httpx.Envelope {
	return httpx.Envelope{
		Data:   nil,
		Errors: []httpx.Error{{Code: code, Message: message}},
		Meta:   httpx.Meta{GeneratedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000Z07:00"), RequestID: httpx.RequestIDFrom(r.Context())},
	}
}

// errorFrame renders an error event as raw SSE bytes for the close paths.
// The leading blank line terminates any torn frame ahead of it (the
// slow-consumer close follows deadline-torn writes), so the error event always
// starts a clean block; blank lines are no-ops to SSE parsers elsewhere.
func errorFrame(code, message string, r *http.Request) []byte {
	buf, err := json.Marshal(errorEnvelope(code, message, r))
	if err != nil {
		return []byte("\nevent: error\ndata: {}\n\n")
	}
	return []byte("\nevent: error\ndata: " + string(buf) + "\n\n")
}

// quoteFingerprint identifies the quote CONTENT, not the read time: identical
// fingerprints mean the tick is unchanged and the symbol goes idle. Decimal
// strings are compared as strings — never parsed as floats.
func quoteFingerprint(q quotes.Quote) string {
	return q.Bid + "|" + q.Ask + "|" + q.Last + "|" + q.Mid + "|" + q.Spread + "|" +
		q.Route.SourceInstanceID + "|" + strconv.Itoa(q.Route.Generation)
}
