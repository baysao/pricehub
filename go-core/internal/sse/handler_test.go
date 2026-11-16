package sse

// SSE stream tests (CONTRACT.md section 6, AC-3..AC-9). Hermetic tests run a
// real httptest server with shortened injectable intervals (L-015: no sleeps
// except the slow-consumer reader's pacing, which is the behavior under
// test); DB-backed tests gate on TEST_POSTGRES_DSN for the real pgx
// entitlement resolver and the ingest route-change publish path. Event ORDER
// is asserted for AC-5: source_changed strictly precedes the new-route quote.
// Disconnect cleanup is proven: hub subscriber count and live-session count
// return to 0 after every close, across 100 connect/close cycles.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/entitlement"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/ingest"
	"pricehub/core/internal/marketdata"
	"pricehub/core/internal/quotes"
	"pricehub/core/internal/streamtoken"
	"pricehub/core/internal/tenancy"
)

const testWorkspace = "ws-stream-test"

// stubEntitlement is a hermetic per-tick checker for the timing tests.
type stubEntitlement struct {
	missing bool
	expired bool
	fault   error
}

func (s *stubEntitlement) Check(ctx context.Context, workspaceID, feedID string) (entitlement.Verdict, error) {
	switch {
	case s.fault != nil:
		return entitlement.Verdict{}, s.fault
	case s.missing:
		return entitlement.Verdict{Missing: true}, nil
	case s.expired:
		return entitlement.Verdict{Expired: true}, nil
	}
	return entitlement.Verdict{Serve: true}, nil
}

// streamEnv is one hermetic stream stack: a real HTTP server (so client
// backpressure and disconnects behave like production), fresh registry /
// cache / hub, stub entitlement, shortened intervals.
type streamEnv struct {
	srv      *httptest.Server
	reg      *streamtoken.Registry
	cache    *quotes.QuoteCache
	hub      *ingest.Hub
	lastSeen *marketdata.LastSeen
	ent      *stubEntitlement
	client   *http.Client
}

func newEnv(t *testing.T, cfg Config) *streamEnv {
	t.Helper()
	env := &streamEnv{
		reg:      streamtoken.New(),
		cache:    quotes.New(30*time.Second, 5*time.Second),
		hub:      ingest.NewHub(),
		lastSeen: marketdata.NewLastSeen(),
		ent:      &stubEntitlement{},
	}
	mux := http.NewServeMux()
	Mount(mux, Deps{
		Registry: env.reg, Cache: env.cache, Entitlement: env.ent,
		Hub: env.hub, LastSeen: env.lastSeen,
	}, cfg)
	env.srv = httptest.NewServer(mux)
	t.Cleanup(env.srv.Close)
	env.client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	return env
}

func (e *streamEnv) mint(t *testing.T) string {
	t.Helper()
	tok, _, err := e.reg.Mint(testWorkspace, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	return tok
}

// open opens GET /v1/stream and returns the raw response (SSE on 200).
func (e *streamEnv) open(t *testing.T, token, feedID, symbols string) *http.Response {
	t.Helper()
	u := e.srv.URL + "/v1/stream?token=" + token + "&feed_id=" + feedID + "&symbols=" + symbols
	resp, err := e.client.Get(u)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	return resp
}

func mkQuote(symbol, bid, ask string) quotes.Quote {
	var q quotes.Quote
	q.Symbol = symbol
	q.SourceSymbol = strings.ToLower(symbol)
	q.Bid = bid
	q.Ask = ask
	q.Timestamps.SourceTimeUTC = time.Now().UTC().Format(time.RFC3339Nano)
	return q
}

// sseEvent is one parsed server-sent event; comment frames carry the raw
// comment text in Name (e.g. ": keepalive").
type sseEvent struct {
	Name string
	Data string
}

const frameWatchdog = 5 * time.Second

// parseFrameLines assembles one SSE frame from lines; shared by both readers.
func parseFrameLines(line func() (string, error)) (sseEvent, error) {
	var ev sseEvent
	var data []string
	for {
		lineText, err := line()
		trimmed := strings.TrimRight(lineText, "\r\n")
		if err != nil {
			return sseEvent{}, err
		}
		switch {
		case trimmed == "":
			if ev.Name != "" || len(data) > 0 {
				ev.Data = strings.Join(data, "\n")
				return ev, nil
			}
		case strings.HasPrefix(trimmed, ":"):
			return sseEvent{Name: trimmed}, nil
		case strings.HasPrefix(trimmed, "event:"):
			ev.Name = strings.TrimSpace(strings.TrimPrefix(trimmed, "event:"))
		case strings.HasPrefix(trimmed, "data:"):
			data = append(data, strings.TrimSpace(strings.TrimPrefix(trimmed, "data:")))
		}
	}
}

// frameReader parses SSE frames off one stream body. next returns io-style
// errors (EOF after a server close) and only Fatals on the watchdog timeout,
// so a broken server fails fast instead of hanging the suite.
type frameReader struct {
	t    *testing.T
	rd   *bufio.Reader
	body io.ReadCloser
}

func newFrameReader(t *testing.T, resp *http.Response) *frameReader {
	return &frameReader{t: t, rd: bufio.NewReader(resp.Body), body: resp.Body}
}

func (fr *frameReader) next() (sseEvent, error) {
	type result struct {
		ev  sseEvent
		err error
	}
	ch := make(chan result, 1)
	go func() {
		ev, err := parseFrameLines(func() (string, error) { return fr.rd.ReadString('\n') })
		ch <- result{ev: ev, err: err}
	}()
	select {
	case r := <-ch:
		return r.ev, r.err
	case <-time.After(frameWatchdog):
		fr.t.Fatal("read event: watchdog timeout (server stopped sending)")
		return sseEvent{}, errors.New("unreachable")
	}
}

// mustNext reads one frame, failing the test on any read error.
func (fr *frameReader) mustNext() sseEvent {
	fr.t.Helper()
	ev, err := fr.next()
	if err != nil {
		fr.t.Fatalf("read event: %v", err)
	}
	return ev
}

// readOneFrame reads a single frame with its own timeout; safe to call from
// non-test goroutines (it never touches *testing.T).
func readOneFrame(body io.Reader, timeout time.Duration) (sseEvent, error) {
	type result struct {
		ev  sseEvent
		err error
	}
	ch := make(chan result, 1)
	go func() {
		rd := bufio.NewReader(body)
		ev, err := parseFrameLines(func() (string, error) { return rd.ReadString('\n') })
		ch <- result{ev: ev, err: err}
	}()
	select {
	case r := <-ch:
		return r.ev, r.err
	case <-time.After(timeout):
		return sseEvent{}, errors.New("frame timeout")
	}
}

func eventJSON(t *testing.T, ev sseEvent) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(ev.Data), &m); err != nil {
		t.Fatalf("event %q data is not JSON: %v (data=%s)", ev.Name, err, ev.Data)
	}
	return m
}

func envCode(t *testing.T, body []byte) string {
	t.Helper()
	var parsed struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("decode envelope: %v (body=%s)", err, body)
	}
	if len(parsed.Errors) == 0 {
		t.Fatalf("no errors array in body: %s", body)
	}
	return parsed.Errors[0].Code
}

func waitFor(t *testing.T, what string, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("%s: condition not met within %s", what, timeout)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// tail returns the last n bytes of s for diagnostics.
func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// --- pre-open envelopes (no stream opens): synchronous recorder calls. ---

func newPreOpen(t *testing.T) (http.Handler, *streamtoken.Registry, *stubEntitlement) {
	t.Helper()
	reg := streamtoken.New()
	ent := &stubEntitlement{}
	mux := http.NewServeMux()
	Mount(mux, Deps{
		Registry:    reg,
		Cache:       quotes.New(30*time.Second, 5*time.Second),
		Entitlement: ent,
		Hub:         ingest.NewHub(),
		LastSeen:    marketdata.NewLastSeen(),
	}, Config{})
	return mux, reg, ent
}

func recGet(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestStreamPreOpenEnvelopes covers the section 6 pre-stream error mapping:
// token-only auth (an API key is never a stream credential), unknown-token
// mapping, and the section 8 validation envelope before any stream opens.
func TestStreamPreOpenEnvelopes(t *testing.T) {
	many := strings.TrimSuffix(strings.Repeat("S,", 21), ",")
	cases := []struct {
		name       string
		token      string
		feed       string
		symbols    string
		mint       bool
		wantStatus int
		wantCode   string
	}{
		{"missing token", "", "fx", "A", false, http.StatusUnauthorized, httpx.CodeUnauthenticated},
		{"api key is not a stream credential", "ph_live_0123456789abcdef", "fx", "A", false, http.StatusUnauthorized, httpx.CodeUnauthenticated},
		{"unknown token", "st_unknown123456", "fx", "A", false, http.StatusBadRequest, httpx.CodeInvalidParam},
		{"missing feed", "", "", "A", true, http.StatusBadRequest, httpx.CodeInvalidParam},
		{"missing symbols", "", "fx", "", true, http.StatusBadRequest, httpx.CodeInvalidParam},
		{"empty symbol member", "", "fx", "A,,B", true, http.StatusBadRequest, httpx.CodeInvalidParam},
		{"21 symbols", "", "fx", many, true, http.StatusBadRequest, httpx.CodeValidation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, reg, _ := newPreOpen(t)
			token := tc.token
			if tc.mint {
				var err error
				token, _, err = reg.Mint(testWorkspace, time.Minute)
				if err != nil {
					t.Fatalf("mint: %v", err)
				}
			}
			rec := recGet(t, h, "/v1/stream?token="+token+"&feed_id="+tc.feed+"&symbols="+tc.symbols)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body=%s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if got := envCode(t, rec.Body.Bytes()); got != tc.wantCode {
				t.Fatalf("code = %q, want %q", got, tc.wantCode)
			}
		})
	}
}

// TestStreamValidationDoesNotBurnToken proves the 21-symbol validation fires
// BEFORE the single-use burn (AC-9): the same token still opens a stream.
func TestStreamValidationDoesNotBurnToken(t *testing.T) {
	env := newEnv(t, Config{PollInterval: 10 * time.Millisecond, Keepalive: 40 * time.Millisecond})
	env.cache.Set("fx", "src_A", 1, []quotes.Quote{mkQuote("EURUSD", "100", "101")})

	tok := env.mint(t)
	many := strings.TrimSuffix(strings.Repeat("S,", 21), ",")
	reject := env.open(t, tok, "fx", many)
	rejectBody, _ := io.ReadAll(reject.Body)
	reject.Body.Close()
	if reject.StatusCode != http.StatusBadRequest || envCode(t, rejectBody) != httpx.CodeValidation {
		t.Fatalf("21 symbols = %d (body=%s)", reject.StatusCode, rejectBody)
	}

	// Same, unspent token opens the stream: validation never consumed it.
	resp := env.open(t, tok, "fx", "EURUSD")
	defer resp.Body.Close()
	fr := newFrameReader(t, resp)
	if ev := fr.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("reuse after validation = %q, want stream_open (token must not burn on 400)", ev.Name)
	}
}

func TestStreamSpentTokenRejected(t *testing.T) {
	h, reg, _ := newPreOpen(t)
	tok, _, err := reg.Mint(testWorkspace, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	if _, err := reg.Consume(tok); err != nil {
		t.Fatalf("consume: %v", err)
	}
	// L-005 inverted control: the SECOND use must land in the 400 branch.
	rec := recGet(t, h, "/v1/stream?token="+tok+"&feed_id=fx&symbols=A")
	if rec.Code != http.StatusBadRequest || envCode(t, rec.Body.Bytes()) != httpx.CodeInvalidParam {
		t.Fatalf("spent token = %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestStreamOverCapForbidden(t *testing.T) {
	h, reg, _ := newPreOpen(t)
	for i := 0; i < 5; i++ {
		if err := reg.Admit(testWorkspace); err != nil {
			t.Fatalf("admit %d: %v", i, err)
		}
	}
	tok, _, err := reg.Mint(testWorkspace, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	rec := recGet(t, h, "/v1/stream?token="+tok+"&feed_id=fx&symbols=A")
	if rec.Code != http.StatusForbidden || envCode(t, rec.Body.Bytes()) != httpx.CodeForbidden {
		t.Fatalf("over-cap = %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestStreamEntitlementAtConnectStubbed(t *testing.T) {
	t.Run("resolver fault is 500 internal, stream never half-opens", func(t *testing.T) {
		h, reg, ent := newPreOpen(t)
		ent.fault = errors.New("db down")
		tok, _, _ := reg.Mint(testWorkspace, time.Minute)
		rec := recGet(t, h, "/v1/stream?token="+tok+"&feed_id=fx&symbols=A")
		if rec.Code != http.StatusInternalServerError || envCode(t, rec.Body.Bytes()) != httpx.CodeInternal {
			t.Fatalf("fault = %d (body=%s)", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("fault content-type = %q, want application/json (no half-open stream)", ct)
		}
		if strings.Contains(rec.Body.String(), "stream_open") {
			t.Fatal("fault response contains stream_open: stream half-opened")
		}
	})
	t.Run("missing entitlement", func(t *testing.T) {
		h, reg, ent := newPreOpen(t)
		ent.missing = true
		tok, _, _ := reg.Mint(testWorkspace, time.Minute)
		rec := recGet(t, h, "/v1/stream?token="+tok+"&feed_id=fx&symbols=A")
		if rec.Code != http.StatusForbidden || envCode(t, rec.Body.Bytes()) != httpx.CodeEntitlementMissing {
			t.Fatalf("missing = %d (body=%s)", rec.Code, rec.Body.String())
		}
	})
	t.Run("expired entitlement", func(t *testing.T) {
		h, reg, ent := newPreOpen(t)
		ent.expired = true
		tok, _, _ := reg.Mint(testWorkspace, time.Minute)
		rec := recGet(t, h, "/v1/stream?token="+tok+"&feed_id=fx&symbols=A")
		if rec.Code != http.StatusForbidden || envCode(t, rec.Body.Bytes()) != httpx.CodeEntitlementExpired {
			t.Fatalf("expired = %d (body=%s)", rec.Code, rec.Body.String())
		}
	})
}

// --- streaming behavior tests: real server + frame reader. ---

// TestStreamOpenAndQuoteShape covers AC-3 (first event stream_open with
// protocol_version "1") and AC-4 part 1 (quote events carry the section 7
// quote object, same schema as REST).
func TestStreamOpenAndQuoteShape(t *testing.T) {
	env := newEnv(t, Config{PollInterval: 10 * time.Millisecond, Keepalive: 40 * time.Millisecond})
	env.cache.Set("fx", "src_A", 1, []quotes.Quote{mkQuote("EURUSD", "1.1000", "1.1002")})

	resp := env.open(t, env.mint(t), "fx", "EURUSD")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("open = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content-type = %q, want text/event-stream", ct)
	}
	fr := newFrameReader(t, resp)

	open := fr.mustNext()
	if open.Name != "stream_open" {
		t.Fatalf("first event = %q, want stream_open", open.Name)
	}
	m := eventJSON(t, open)
	if m["protocol_version"] != ProtocolVersion {
		t.Fatalf("protocol_version = %v, want %q", m["protocol_version"], ProtocolVersion)
	}
	if m["feed_id"] != "fx" {
		t.Fatalf("feed_id = %v, want fx", m["feed_id"])
	}
	syms, ok := m["symbols"].([]any)
	if !ok || len(syms) != 1 || syms[0] != "EURUSD" {
		t.Fatalf("symbols = %v, want [EURUSD]", m["symbols"])
	}

	// The next non-comment frame is the quote for the cached tick.
	var q sseEvent
	for {
		ev := fr.mustNext()
		if strings.HasPrefix(ev.Name, ":") {
			continue
		}
		q = ev
		break
	}
	if q.Name != "quote" {
		t.Fatalf("post-open event = %q, want quote", q.Name)
	}
	qm := eventJSON(t, q)
	if qm["symbol"] != "EURUSD" {
		t.Fatalf("symbol = %v", qm["symbol"])
	}
	quote, ok := qm["bid"].(string)
	if !ok || quote != "1.1000" || qm["ask"] != "1.1002" {
		t.Fatalf("quote fields = %v, want bid 1.1000 / ask 1.1002", qm)
	}
	route, ok := qm["route"].(map[string]any)
	if !ok || route["generation"] != float64(1) || route["source_instance_id"] != "src_A" {
		t.Fatalf("route = %v, want gen 1 / src_A", qm["route"])
	}
	ts, ok := qm["timestamps"].(map[string]any)
	if !ok || ts["observed_at"] == "" {
		t.Fatalf("timestamps = %v, want observed_at set", qm["timestamps"])
	}
	if qm["capture_mode"] != "mt5_polling" {
		t.Fatalf("capture_mode = %v", qm["capture_mode"])
	}
	if flags, ok := qm["quality_flags"].([]any); !ok || len(flags) != 0 {
		t.Fatalf("quality_flags = %v, want []", qm["quality_flags"])
	}
	if _, ok := qm["age_ms"].(map[string]any); !ok {
		t.Fatalf("age_ms missing: %v", qm)
	}
}

// TestStreamIdleResendCap covers AC-4 part 2: a tick-unchanged symbol is
// re-sent at most once per the idle-resend interval.
func TestStreamIdleResendCap(t *testing.T) {
	env := newEnv(t, Config{PollInterval: 10 * time.Millisecond, Keepalive: 40 * time.Millisecond, IdleResend: 80 * time.Millisecond})
	env.cache.Set("fx", "src_A", 1, []quotes.Quote{mkQuote("EURUSD", "100", "101")})

	resp := env.open(t, env.mint(t), "fx", "EURUSD")
	defer resp.Body.Close()
	fr := newFrameReader(t, resp)
	if ev := fr.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("first event = %q", ev.Name)
	}

	// Collect quotes for a window slightly wider than three idle cycles:
	// expected ~4 sends (initial + one per 80ms), bounded above by the cap.
	deadline := time.Now().Add(300 * time.Millisecond)
	count := 0
	var bids []string
	for time.Now().Before(deadline) {
		ev, err := fr.next()
		if err != nil {
			t.Fatalf("stream closed early: %v", err)
		}
		if ev.Name != "quote" {
			continue
		}
		count++
		qm := eventJSON(t, ev)
		bids = append(bids, qm["bid"].(string))
	}
	if count < 2 {
		t.Fatalf("quote sends = %d, want >= 2 (idle resend must happen)", count)
	}
	// 300ms window at an 80ms resend cap: at most initial + 4 resends.
	if count > 6 {
		t.Fatalf("quote sends = %d, want <= 6 (idle resend cap violated)", count)
	}
	for _, b := range bids {
		if b != "100" {
			t.Fatalf("idle resend changed content: %v", bids)
		}
	}
}

// TestStreamKeepaliveSilence covers AC-6 part 1: ": keepalive" comment frames
// during silence, and nothing else.
func TestStreamKeepaliveSilence(t *testing.T) {
	env := newEnv(t, Config{PollInterval: 10 * time.Millisecond, Keepalive: 40 * time.Millisecond})

	resp := env.open(t, env.mint(t), "fx", "EURUSD")
	defer resp.Body.Close()
	fr := newFrameReader(t, resp)
	if ev := fr.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("first event = %q, want stream_open", ev.Name)
	}

	// Empty cache: every subsequent frame must be a keepalive comment.
	deadline := time.Now().Add(200 * time.Millisecond)
	keepalives := 0
	for time.Now().Before(deadline) {
		ev, err := fr.next()
		if err != nil {
			t.Fatalf("stream closed early: %v", err)
		}
		if !strings.HasPrefix(ev.Name, ":") || !strings.Contains(ev.Name, "keepalive") {
			t.Fatalf("silent stream produced %q, want \": keepalive\"", ev.Name)
		}
		keepalives++
	}
	if keepalives < 2 {
		t.Fatalf("keepalives = %d in 200ms at a 40ms interval, want >= 2", keepalives)
	}
}

// TestStreamNoReplayOnReconnect covers AC-6 part 2 (no replay; the reconnect
// reads the NEXT fresh snapshot) and the disconnect-cleanup pairing.
func TestStreamNoReplayOnReconnect(t *testing.T) {
	env := newEnv(t, Config{PollInterval: 10 * time.Millisecond, Keepalive: 40 * time.Millisecond})
	env.cache.Set("fx", "src_A", 1, []quotes.Quote{mkQuote("EURUSD", "100", "101")})

	respA := env.open(t, env.mint(t), "fx", "EURUSD")
	frA := newFrameReader(t, respA)
	if ev := frA.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("first event = %q", ev.Name)
	}
	qm := eventJSON(t, frA.mustNext())
	if qm["route"].(map[string]any)["generation"] != float64(1) {
		t.Fatalf("first stream quote = %v, want gen 1", qm)
	}
	respA.Body.Close()
	waitFor(t, "disconnect cleanup A", 2*time.Second, func() bool {
		return env.hub.Count() == 0 && env.reg.LiveSessions(testWorkspace) == 0
	})

	// New tick for the fresh snapshot; the reconnect must see gen 2 only.
	env.cache.Set("fx", "src_B", 2, []quotes.Quote{mkQuote("EURUSD", "200", "201")})
	respB := env.open(t, env.mint(t), "fx", "EURUSD")
	defer respB.Body.Close()
	frB := newFrameReader(t, respB)
	if ev := frB.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("reconnect first event = %q, want stream_open (no replay before open)", ev.Name)
	}
	var q sseEvent
	for {
		ev := frB.mustNext()
		if strings.HasPrefix(ev.Name, ":") {
			continue
		}
		q = ev
		break
	}
	qm = eventJSON(t, q)
	if qm["route"].(map[string]any)["generation"] != float64(2) {
		t.Fatalf("reconnect first quote = %v, want gen 2 fresh snapshot (no gen-1 replay)", qm)
	}
}

// TestStreamGenerationJumpBannerBeforeQuote covers AC-5's ordering guarantee
// on the quote-side path: when the cache jumps generations, source_changed is
// emitted strictly before the first new-route quote, and no quote mixes
// Bid/Ask across routes.
func TestStreamGenerationJumpBannerBeforeQuote(t *testing.T) {
	env := newEnv(t, Config{PollInterval: 10 * time.Millisecond, Keepalive: 40 * time.Millisecond})
	env.cache.Set("fx", "src_A", 1, []quotes.Quote{mkQuote("EURUSD", "100", "101")})

	resp := env.open(t, env.mint(t), "fx", "EURUSD")
	defer resp.Body.Close()
	fr := newFrameReader(t, resp)
	if ev := fr.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("first event = %q", ev.Name)
	}
	qm := eventJSON(t, fr.mustNext())
	if qm["route"].(map[string]any)["generation"] != float64(1) {
		t.Fatalf("baseline quote = %v, want gen 1", qm)
	}

	// Route rotation: the cache now serves the new route only (no hub publish,
	// so the quote-side generation jump drives the banner).
	env.cache.Set("fx", "src_B", 2, []quotes.Quote{mkQuote("EURUSD", "200", "201")})

	banner := fr.mustNext()
	if banner.Name != "source_changed" {
		t.Fatalf("post-change event = %q, want source_changed first", banner.Name)
	}
	bm := eventJSON(t, banner)
	if bm["from_generation"] != float64(1) || bm["to_generation"] != float64(2) {
		t.Fatalf("source_changed = %v, want {1,2}", bm)
	}
	qm = eventJSON(t, fr.mustNext())
	route := qm["route"].(map[string]any)
	if route["generation"] != float64(2) || route["source_instance_id"] != "src_B" {
		t.Fatalf("first post-change quote = %v, want gen 2 / src_B", qm)
	}
	if qm["bid"] != "200" || qm["ask"] != "201" {
		t.Fatalf("post-change quote mixed routes: %v", qm)
	}
}

// saturatingWriter simulates a send buffer that fills and wedges, so the
// section 6 slow-consumer behavior can be tested deterministically. Real
// kernel buffers cannot drive it: loopback absorbs megabytes and then fails
// writes in platform-dependent ways (on Windows the next conn write fails
// instantly with a deadline error and net/http cancels the request context).
// The wrapper keeps the real deadline mechanics: SetWriteDeadline calls from
// the handler's ResponseController are recorded and delegated, and a stalled
// write blocks until just past its deadline before failing with
// os.ErrDeadlineExceeded - the observable behavior of a full TCP buffer.
// Every attempted frame is recorded (including failed ones) so the test can
// assert the error event was emitted.
type saturatingWriter struct {
	mu       sync.Mutex
	real     http.ResponseWriter
	realRC   *http.ResponseController
	stall    bool
	written  []byte
	failed   int
	deadline time.Time
}

func (s *saturatingWriter) setStall(on bool) {
	s.mu.Lock()
	s.stall = on
	s.mu.Unlock()
}

func (s *saturatingWriter) snapshot() (written []byte, failed int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.written, s.failed
}

func (s *saturatingWriter) Header() http.Header    { return s.real.Header() }
func (s *saturatingWriter) WriteHeader(status int) { s.real.WriteHeader(status) }

func (s *saturatingWriter) SetWriteDeadline(t time.Time) error {
	s.mu.Lock()
	s.deadline = t
	s.mu.Unlock()
	return s.realRC.SetWriteDeadline(t)
}

func (s *saturatingWriter) Flush() { s.realRC.Flush() }

func (s *saturatingWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	s.written = append(s.written, p...)
	stalled := s.stall
	dl := s.deadline
	s.mu.Unlock()
	if stalled {
		wait := 30 * time.Millisecond
		if dl.After(time.Now()) {
			wait = time.Until(dl) + 10*time.Millisecond
		}
		time.Sleep(wait)
		s.mu.Lock()
		s.failed++
		s.mu.Unlock()
		return 0, os.ErrDeadlineExceeded
	}
	return s.real.Write(p)
}

// TestStreamSlowConsumerClose covers AC-7: once the send buffer stays
// saturated for the (shortened) sustained window, the server attempts the
// error slow_consumer event and closes the stream - not on the first
// saturated write, only after consecutive saturated writes span the window.
// The server never queues unbounded history: the cache is the only buffer,
// and the failed frames are dropped at the wrapper, not queued.
func TestStreamSlowConsumerClose(t *testing.T) {
	sw := &saturatingWriter{}
	envReg := streamtoken.New()
	cache := quotes.New(30*time.Second, 5*time.Second)
	hub := ingest.NewHub()
	mux := http.NewServeMux()
	Mount(mux, Deps{
		Registry: envReg, Cache: cache,
		Entitlement: &stubEntitlement{},
		Hub:         hub, LastSeen: marketdata.NewLastSeen(),
		WrapWriter: func(w http.ResponseWriter) http.ResponseWriter {
			sw.real = w
			sw.realRC = http.NewResponseController(w)
			return sw
		},
	}, Config{
		PollInterval: 10 * time.Millisecond,
		Keepalive:    40 * time.Millisecond,
		IdleResend:   30 * time.Second, // content changes every tick, so nothing is idle
		Saturation:   300 * time.Millisecond,
		WriteWait:    100 * time.Millisecond,
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	// Produce faster than any consumer drains; bids climb as integer strings
	// (no floats in the pipeline).
	stop := make(chan struct{})
	var churnWG sync.WaitGroup
	churnWG.Add(1)
	go func() {
		defer churnWG.Done()
		for i := 1; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			n := strconv.Itoa(i)
			cache.Set("fx", "src_A", 1, []quotes.Quote{mkQuote("EURUSD", n, n)})
			time.Sleep(3 * time.Millisecond)
		}
	}()
	defer close(stop)

	// The real conn must keep draining so the wrapper's successful writes
	// (pre-stall) never block on the kernel.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	tok, _, err := envReg.Mint(testWorkspace, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	resp, err := client.Get(srv.URL + "/v1/stream?token=" + tok + "&feed_id=fx&symbols=EURUSD")
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	go func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	// Stream opens cleanly before the buffer fills.
	waitFor(t, "stream_open through wrapper", 2*time.Second, func() bool {
		written, _ := sw.snapshot()
		return bytes.Contains(written, []byte("event: stream_open"))
	})

	// Wedge the buffer: every subsequent write is a saturated write.
	sw.setStall(true)
	waitFor(t, "slow_consumer close after the sustained window", 5*time.Second, func() bool {
		written, _ := sw.snapshot()
		return bytes.Contains(written, []byte(httpx.CodeSlowConsumer))
	})

	// The window was sustained: several consecutive saturated writes before
	// the close, never a first-failure close.
	_, failed := sw.snapshot()
	if failed < 3 {
		t.Fatalf("saturated writes = %d, want >= 3 (300ms window at a 100ms write wait)", failed)
	}

	// The error event is the envelope-shaped section 6 closure.
	written, _ := sw.snapshot()
	var lastData map[string]any
	for _, block := range strings.Split(string(written), "\n\n") {
		var name, dataLine string
		for _, line := range strings.Split(block, "\n") {
			if strings.HasPrefix(line, "event: ") {
				name = strings.TrimPrefix(line, "event: ")
			}
			if strings.HasPrefix(line, "data: ") {
				dataLine = strings.TrimPrefix(line, "data: ")
			}
		}
		if name != "error" || dataLine == "" {
			continue
		}
		var m map[string]any
		if json.Unmarshal([]byte(dataLine), &m) == nil {
			lastData = m
		}
	}
	if lastData == nil {
		t.Fatalf("no parseable error event in %d recorded bytes", len(written))
	}
	errs, ok := lastData["errors"].([]any)
	if !ok || len(errs) == 0 {
		t.Fatalf("error event is not envelope-shaped: %v", lastData)
	}
	code, ok := errs[0].(map[string]any)["code"].(string)
	if !ok || code != httpx.CodeSlowConsumer {
		t.Fatalf("error code = %v, want slow_consumer", errs[0])
	}

	waitFor(t, "slow-consumer cleanup", 2*time.Second, func() bool {
		return hub.Count() == 0 && envReg.LiveSessions(testWorkspace) == 0
	})
}

// TestStreamDisconnectCleanup100Cycles is the leak proof: after every
// connect/close cycle the hub subscriber count and the registry's live-session
// count return to 0, and the process holds no residual goroutines.
func TestStreamDisconnectCleanup100Cycles(t *testing.T) {
	env := newEnv(t, Config{PollInterval: 20 * time.Millisecond, Keepalive: 40 * time.Millisecond})
	baseline := runtime.NumGoroutine()

	for i := 0; i < 100; i++ {
		resp := env.open(t, env.mint(t), "fx", "A,B")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("cycle %d: open = %d", i, resp.StatusCode)
		}
		fr := newFrameReader(t, resp)
		if ev := fr.mustNext(); ev.Name != "stream_open" {
			t.Fatalf("cycle %d: first event = %q", i, ev.Name)
		}
		resp.Body.Close()
		// The plan's required assertion: subscriber count returns to 0.
		waitFor(t, fmt.Sprintf("cycle %d cleanup", i), time.Second, func() bool {
			return env.hub.Count() == 0 && env.reg.LiveSessions(testWorkspace) == 0
		})
	}

	deadline := time.Now().Add(3 * time.Second)
	for runtime.NumGoroutine() > baseline+2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if now := runtime.NumGoroutine(); now > baseline+2 {
		t.Fatalf("goroutine leak: baseline %d, after 100 cycles %d", baseline, now)
	}
}

// TestStreamSessionCapParallelRace fires 20 parallel connects with fresh
// tokens at the cap of 5: exactly 5 streams open (forbidden for the rest,
// section 6). Guards the registry's Admit atomicity under parallel connects.
func TestStreamSessionCapParallelRace(t *testing.T) {
	env := newEnv(t, Config{PollInterval: 20 * time.Millisecond, Keepalive: 40 * time.Millisecond})

	const n = 20
	var wg sync.WaitGroup
	type outcome struct {
		status  int
		opened  bool
		errText string
	}
	results := make(chan outcome, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tok, _, err := env.reg.Mint(testWorkspace, time.Minute)
			if err != nil {
				results <- outcome{errText: "mint: " + err.Error()}
				return
			}
			resp, err := env.client.Get(env.srv.URL + "/v1/stream?token=" + tok + "&feed_id=fx&symbols=A")
			if err != nil {
				results <- outcome{errText: "get: " + err.Error()}
				return
			}
			if resp.StatusCode != http.StatusOK {
				resp.Body.Close()
				results <- outcome{status: resp.StatusCode}
				return
			}
			ev, err := readOneFrame(resp.Body, 2*time.Second)
			resp.Body.Close()
			if err != nil {
				results <- outcome{status: resp.StatusCode, errText: "first frame: " + err.Error()}
				return
			}
			results <- outcome{status: resp.StatusCode, opened: ev.Name == "stream_open"}
		}()
	}
	wg.Wait()
	close(results)

	opened, forbidden, other := 0, 0, 0
	for r := range results {
		switch {
		case r.errText != "":
			t.Errorf("parallel connect failed: %s", r.errText)
		case r.status == http.StatusOK && r.opened:
			opened++
		case r.status == http.StatusForbidden:
			forbidden++
		default:
			other++
		}
	}
	if opened != 5 {
		t.Fatalf("opened streams = %d, want exactly 5 (session cap)", opened)
	}
	if forbidden != n-5 {
		t.Fatalf("forbidden connects = %d, want %d", forbidden, n-5)
	}
	if other != 0 {
		t.Fatalf("unexpected outcomes = %d", other)
	}
	waitFor(t, "session-cap cleanup", 2*time.Second, func() bool {
		return env.hub.Count() == 0 && env.reg.LiveSessions(testWorkspace) == 0
	})
}

// --- DB-backed tests: real pgx entitlement resolver + the ingest publish path. ---

func dbFixture(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; needs the test Postgres")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	for _, f := range []string{
		"../../migrations/0001_users_sessions.up.sql",
		"../../migrations/0002_tenancy.up.sql",
		"../../migrations/0003_api_keys_events.up.sql",
		"../../migrations/0004_billing.up.sql",
		"../../migrations/0005_billing_admin.up.sql",
		"../../migrations/0006_routes.up.sql",
		"../../migrations/0007_usage_counters.up.sql",
	} {
		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil && !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
	resetData(t, ctx, pool)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		resetData(t, ctx, pool)
		pool.Close()
	})
	return pool
}

func resetData(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var list string
	err := pool.QueryRow(ctx, `
		SELECT string_agg(format('%I.%I', 'public', tablename), ',' ORDER BY tablename)
		FROM pg_tables
		WHERE schemaname = 'public'
		  AND tablename NOT IN ('plans', 'plan_versions')`).Scan(&list)
	if err != nil || list == "" {
		t.Fatalf("list tables: %v (list=%q)", err, list)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE TABLE "+list+" CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

func provisionWS(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tag string) (workspaceID, userID string) {
	t.Helper()
	tag = strings.ReplaceAll(tag, "/", "-")
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (google_sub, email, email_verified) VALUES ($1, $2, true) RETURNING id`,
		"sub-"+tag, tag+"@congty.vn").Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	ws, _, _, err := tenancy.NewTenantStore(pool).ProvisionSignup(ctx, userID, tag+"@congty.vn")
	if err != nil {
		t.Fatalf("provision signup: %v", err)
	}
	return ws.ID, userID
}

func seedSubscription(t *testing.T, ctx context.Context, pool *pgxpool.Pool, workspaceID, status string, periodEnd *time.Time) {
	t.Helper()
	tag, err := pool.Exec(ctx, `
		INSERT INTO subscriptions (workspace_id, plan_id, plan_version_id, status, current_period_end)
		SELECT $1, p.id, pv.id, $2, $3
		FROM plans p JOIN plan_versions pv ON pv.plan_id = p.id AND pv.version = 1
		WHERE p.code = 'flat-monthly'`, workspaceID, status, periodEnd)
	if err != nil {
		t.Fatalf("seed subscription: %v", err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("seed subscription: flat-monthly plan missing (rows=%d)", tag.RowsAffected())
	}
}

func seedEntitlement(t *testing.T, ctx context.Context, pool *pgxpool.Pool, workspaceID, feedID string) {
	t.Helper()
	if _, err := pool.Exec(ctx,
		`INSERT INTO entitlements (workspace_id, feed_id) VALUES ($1, $2)`, workspaceID, feedID); err != nil {
		t.Fatalf("seed entitlement: %v", err)
	}
}

// TestStreamEntitlementConnectDB exercises the connect-time check through the
// real pgx resolver: no grant -> entitlement_missing; elapsed window ->
// entitlement_expired; both as envelopes before any stream byte.
func TestStreamEntitlementConnectDB(t *testing.T) {
	pool := dbFixture(t)
	ctx := context.Background()
	ws, _ := provisionWS(t, ctx, pool, "sse-connect")
	reg := streamtoken.New()
	entRes := entitlement.NewResolver(pool)
	mux := http.NewServeMux()
	Mount(mux, Deps{
		Registry: reg, Cache: quotes.New(30*time.Second, 5*time.Second),
		Entitlement: entRes, Hub: ingest.NewHub(), LastSeen: marketdata.NewLastSeen(),
	}, Config{})

	tok, _, err := reg.Mint(ws, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}

	rec := recGet(t, mux, "/v1/stream?token="+tok+"&feed_id=feed_fx&symbols=A")
	if rec.Code != http.StatusForbidden || envCode(t, rec.Body.Bytes()) != httpx.CodeEntitlementMissing {
		t.Fatalf("no-grant connect = %d (body=%s)", rec.Code, rec.Body.String())
	}

	future := time.Now().Add(time.Hour)
	seedSubscription(t, ctx, pool, ws, "active", &future)
	seedEntitlement(t, ctx, pool, ws, "feed_fx")
	past := time.Now().Add(-time.Minute)
	if _, err := pool.Exec(ctx,
		`UPDATE subscriptions SET current_period_end = $2 WHERE workspace_id = $1`, ws, past); err != nil {
		t.Fatalf("expire subscription: %v", err)
	}
	tok2, _, err := reg.Mint(ws, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	rec = recGet(t, mux, "/v1/stream?token="+tok2+"&feed_id=feed_fx&symbols=A")
	if rec.Code != http.StatusForbidden || envCode(t, rec.Body.Bytes()) != httpx.CodeEntitlementExpired {
		t.Fatalf("expired connect = %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func postBatch(t *testing.T, srvURL, secret, body string) int {
	t.Helper()
	req, err := http.NewRequest("POST", srvURL+"/ingest/v1/batch", strings.NewReader(body))
	if err != nil {
		t.Fatalf("batch request: %v", err)
	}
	req.Header.Set("X-Ingest-Secret", secret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("post batch: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func batchBody(feed, instance, batchID, bid, ask string) string {
	return fmt.Sprintf(`{"v":1,"feed_id":%q,"source_instance_id":%q,"generation":1,
		"observed_at":"2026-01-01T00:00:00Z","batch_id":%q,
		"quotes":[{"symbol":"EURUSD","source_symbol":"eurusd","bid":%q,"ask":%q}]}`,
		feed, instance, batchID, bid, ask)
}

// TestStreamRouteChangeEndToEnd is the full AC-5 proof: a real ingest batch
// rotates the route, the publish hub notifies the stream, and source_changed
// (with the tracker's authoritative from/to) is strictly followed by quotes
// from the new route only.
func TestStreamRouteChangeEndToEnd(t *testing.T) {
	pool := dbFixture(t)
	ctx := context.Background()
	ws, _ := provisionWS(t, ctx, pool, "sse-failover")
	future := time.Now().Add(time.Hour)
	seedSubscription(t, ctx, pool, ws, "active", &future)
	seedEntitlement(t, ctx, pool, ws, "feed_fx")
	if _, err := pool.Exec(ctx,
		`INSERT INTO route_states (feed_id, source_instance_id, generation) VALUES ('feed_fx', 'src_A', 1)`); err != nil {
		t.Fatalf("seed route: %v", err)
	}

	reg := streamtoken.New()
	cache := quotes.New(30*time.Second, 5*time.Second)
	hub := ingest.NewHub()
	lastSeen := marketdata.NewLastSeen()
	mux := http.NewServeMux()
	Mount(mux, Deps{
		Registry: reg, Cache: cache,
		Entitlement: entitlement.NewResolver(pool),
		Hub:         hub, LastSeen: lastSeen,
	}, Config{PollInterval: 10 * time.Millisecond, Keepalive: 40 * time.Millisecond})
	tracker := &ingest.RouteTracker{Pool: pool}
	ingest.Mount(mux, cache, tracker, "test-secret", hub, lastSeen.Record)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	tok, _, err := reg.Mint(ws, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	u := srv.URL + "/v1/stream?token=" + tok + "&feed_id=feed_fx&symbols=EURUSD"
	resp, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Get(u)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	defer resp.Body.Close()
	fr := newFrameReader(t, resp)
	if ev := fr.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("first event = %q", ev.Name)
	}

	// Batch 1: same instance -> no rotation, quotes cached at generation 1.
	if got := postBatch(t, srv.URL, "test-secret", batchBody("feed_fx", "src_A", "b1", "100", "101")); got != http.StatusOK {
		t.Fatalf("batch 1 = %d, want 200", got)
	}
	var qm map[string]any
	for {
		ev := fr.mustNext()
		if strings.HasPrefix(ev.Name, ":") || ev.Name != "quote" {
			continue
		}
		qm = eventJSON(t, ev)
		break
	}
	if qm["route"].(map[string]any)["generation"] != float64(1) {
		t.Fatalf("baseline quote = %v, want gen 1", qm)
	}

	// Batch 2: new instance -> tracker rotates to gen 2, cache updated, hub
	// publishes the rotation. The stream must announce BEFORE the new quote.
	if got := postBatch(t, srv.URL, "test-secret", batchBody("feed_fx", "src_B", "b2", "200", "201")); got != http.StatusOK {
		t.Fatalf("batch 2 = %d, want 200", got)
	}

	var names []string
	var datas []map[string]any
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) && len(names) < 4 {
		ev, err := fr.next()
		if err != nil {
			t.Fatalf("stream closed early: %v", err)
		}
		if strings.HasPrefix(ev.Name, ":") {
			continue
		}
		names = append(names, ev.Name)
		datas = append(datas, eventJSON(t, ev))
	}

	// source_changed strictly precedes the first new-route quote.
	bannerIdx := -1
	firstGen2Quote := -1
	statusIdx := -1
	for i, name := range names {
		switch name {
		case "source_changed":
			if bannerIdx == -1 {
				bannerIdx = i
			}
		case "quote":
			if datas[i]["route"].(map[string]any)["generation"] == float64(2) && firstGen2Quote == -1 {
				firstGen2Quote = i
			}
		case "source_status":
			if statusIdx == -1 {
				statusIdx = i
			}
		}
	}
	if bannerIdx == -1 {
		t.Fatalf("no source_changed in %v", names)
	}
	if firstGen2Quote == -1 {
		t.Fatalf("no new-route quote in %v", names)
	}
	if bannerIdx > firstGen2Quote {
		t.Fatalf("source_changed at %d did not precede first gen-2 quote at %d (%v)", bannerIdx, firstGen2Quote, names)
	}
	bm := datas[bannerIdx]
	if bm["from_generation"] != float64(1) || bm["to_generation"] != float64(2) {
		t.Fatalf("source_changed = %v, want {1,2} (tracker-authoritative)", bm)
	}
	if statusIdx == -1 {
		t.Fatalf("no source_status in %v", names)
	}
	sm := datas[statusIdx]
	if sm["route_generation"] != float64(2) || sm["source_instance_id"] != "src_B" {
		t.Fatalf("source_status = %v, want gen 2 / src_B", sm)
	}
	if sm["collector"] != "connected" {
		t.Fatalf("source_status collector = %v, want connected (batch just arrived)", sm)
	}

	// No mixing: every post-banner quote serves only the new route's prices.
	for i, name := range names {
		if i <= bannerIdx || name != "quote" {
			continue
		}
		route := datas[i]["route"].(map[string]any)
		if route["generation"] != float64(2) || route["source_instance_id"] != "src_B" ||
			datas[i]["bid"] != "200" || datas[i]["ask"] != "201" {
			t.Fatalf("post-change quote mixed routes: %v", datas[i])
		}
	}
}

// TestStreamEntitlementRevokedMidStream covers AC-8: revoking the workspace's
// entitlement row mid-stream ends the stream with an envelope-shaped error
// event and a close, on the next per-tick entitlement check.
func TestStreamEntitlementRevokedMidStream(t *testing.T) {
	pool := dbFixture(t)
	ctx := context.Background()
	ws, _ := provisionWS(t, ctx, pool, "sse-revoke")
	future := time.Now().Add(time.Hour)
	seedSubscription(t, ctx, pool, ws, "active", &future)
	seedEntitlement(t, ctx, pool, ws, "feed_fx")

	reg := streamtoken.New()
	cache := quotes.New(30*time.Second, 5*time.Second)
	cache.Set("feed_fx", "src_A", 1, []quotes.Quote{mkQuote("EURUSD", "100", "101")})
	mux := http.NewServeMux()
	Mount(mux, Deps{
		Registry: reg, Cache: cache,
		Entitlement: entitlement.NewResolver(pool),
		Hub:         ingest.NewHub(), LastSeen: marketdata.NewLastSeen(),
	}, Config{PollInterval: 20 * time.Millisecond, Keepalive: 40 * time.Millisecond})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	tok, _, err := reg.Mint(ws, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	u := srv.URL + "/v1/stream?token=" + tok + "&feed_id=feed_fx&symbols=EURUSD"
	resp, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Get(u)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	defer resp.Body.Close()
	fr := newFrameReader(t, resp)
	if ev := fr.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("first event = %q", ev.Name)
	}
	qm := eventJSON(t, fr.mustNext())
	if qm["route"].(map[string]any)["generation"] != float64(1) {
		t.Fatalf("baseline quote = %v, want gen 1", qm)
	}

	// Revoke the grant: the next per-tick check must close the stream.
	if _, err := pool.Exec(ctx,
		`UPDATE entitlements SET revoked_at = now() WHERE workspace_id = $1`, ws); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	ev, err := fr.next()
	if err != nil {
		t.Fatalf("expected error event before close, got %v", err)
	}
	if ev.Name != "error" {
		t.Fatalf("post-revoke event = %q, want error", ev.Name)
	}
	em := eventJSON(t, ev)
	errs, ok := em["errors"].([]any)
	if !ok || len(errs) == 0 {
		t.Fatalf("error event is not envelope-shaped: %v", em)
	}
	code := errs[0].(map[string]any)["code"]
	if code != httpx.CodeForbidden {
		t.Fatalf("revoke error code = %v, want forbidden (revocation cause)", code)
	}
	// The server closes right after the error event.
	if _, err := fr.next(); err == nil {
		t.Fatal("stream stayed open after entitlement revocation")
	}
	waitFor(t, "revocation cleanup", 2*time.Second, func() bool {
		return reg.LiveSessions(ws) == 0
	})
}

// TestStreamSubscriptionExpiredMidStream covers AC-8's other cause: the
// subscription window elapsing mid-stream closes with entitlement_expired.
func TestStreamSubscriptionExpiredMidStream(t *testing.T) {
	pool := dbFixture(t)
	ctx := context.Background()
	ws, _ := provisionWS(t, ctx, pool, "sse-expire")
	future := time.Now().Add(time.Hour)
	seedSubscription(t, ctx, pool, ws, "active", &future)
	seedEntitlement(t, ctx, pool, ws, "feed_fx")

	reg := streamtoken.New()
	cache := quotes.New(30*time.Second, 5*time.Second)
	cache.Set("feed_fx", "src_A", 1, []quotes.Quote{mkQuote("EURUSD", "100", "101")})
	mux := http.NewServeMux()
	Mount(mux, Deps{
		Registry: reg, Cache: cache,
		Entitlement: entitlement.NewResolver(pool),
		Hub:         ingest.NewHub(), LastSeen: marketdata.NewLastSeen(),
	}, Config{PollInterval: 20 * time.Millisecond, Keepalive: 40 * time.Millisecond})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	tok, _, err := reg.Mint(ws, time.Minute)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	u := srv.URL + "/v1/stream?token=" + tok + "&feed_id=feed_fx&symbols=EURUSD"
	resp, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Get(u)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	defer resp.Body.Close()
	fr := newFrameReader(t, resp)
	if ev := fr.mustNext(); ev.Name != "stream_open" {
		t.Fatalf("first event = %q", ev.Name)
	}
	if _, err := fr.next(); err != nil {
		t.Fatalf("baseline quote read: %v", err)
	}

	past := time.Now().Add(-time.Minute)
	if _, err := pool.Exec(ctx,
		`UPDATE subscriptions SET current_period_end = $2 WHERE workspace_id = $1`, ws, past); err != nil {
		t.Fatalf("expire subscription: %v", err)
	}

	ev, err := fr.next()
	if err != nil {
		t.Fatalf("expected error event before close, got %v", err)
	}
	if ev.Name != "error" {
		t.Fatalf("post-expiry event = %q, want error", ev.Name)
	}
	em := eventJSON(t, ev)
	errs, ok := em["errors"].([]any)
	if !ok || len(errs) == 0 {
		t.Fatalf("error event is not envelope-shaped: %v", em)
	}
	code := errs[0].(map[string]any)["code"]
	if code != httpx.CodeEntitlementExpired {
		t.Fatalf("expiry error code = %v, want entitlement_expired", code)
	}
	if _, err := fr.next(); err == nil {
		t.Fatal("stream stayed open after subscription expiry")
	}
	waitFor(t, "expiry cleanup", 2*time.Second, func() bool {
		return reg.LiveSessions(ws) == 0
	})
}
