package ingest

// Integration tests for the ingest gateway, gated on TEST_POSTGRES_DSN (same
// pattern as internal/tenancy). Migration 0006 is bootstrapped here and the two
// route tables (test-owned) are truncated between tests; nothing else in the
// shared database is touched. No t.Parallel: shared DB.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/quotes"
)

const testSecret = "ingest-test-secret"

func ingestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; integration tests skip")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	sql, err := os.ReadFile("../../migrations/0006_routes.up.sql")
	if err != nil {
		t.Fatalf("read 0006_routes.up.sql: %v", err)
	}
	if _, err := pool.Exec(ctx, string(sql)); err != nil && !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("apply 0006_routes.up.sql: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), "TRUNCATE route_states, route_change_events")
		pool.Close()
	})
	return pool
}

// seedFeed is the operator pre-registration placeholder: a direct insert into
// route_states so the ingest endpoint accepts the feed.
func seedFeed(t *testing.T, pool *pgxpool.Pool, feedID, instanceID string, generation int) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO route_states (feed_id, source_instance_id, generation, active_since)
		 VALUES ($1, $2, $3, now())
		 ON CONFLICT (feed_id) DO UPDATE SET source_instance_id = EXCLUDED.source_instance_id,
		   generation = EXCLUDED.generation, active_since = now()`,
		feedID, instanceID, generation)
	if err != nil {
		t.Fatalf("seed feed %s: %v", feedID, err)
	}
}

func ingestFixture(t *testing.T) (*pgxpool.Pool, *quotes.QuoteCache, *httptest.Server) {
	t.Helper()
	pool := ingestPool(t)
	cache := quotes.New(30*time.Second, 5*time.Second)
	tracker := &RouteTracker{Pool: pool}
	mux := http.NewServeMux()
	Mount(mux, cache, tracker, testSecret, NewHub())
	return pool, cache, httptest.NewServer(mux)
}

// postBatch sends one batch and decodes the envelope; non-JSON bodies fail the test.
func postBatch(t *testing.T, srv *httptest.Server, secret, body string) (*http.Response, map[string]any) {
	t.Helper()
	req, err := http.NewRequest("POST", srv.URL+"/ingest/v1/batch", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if secret != "" {
		req.Header.Set("X-Ingest-Secret", secret)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("body not JSON envelope: %s", raw)
	}
	return resp, env
}

func batchBody(v int, feedID, instanceID, batchID, quotesJSON string) string {
	return fmt.Sprintf(`{"v":%d,"feed_id":%q,"source_instance_id":%q,"generation":1,"observed_at":"2026-01-15T10:30:00.000Z","batch_id":%q,"quotes":[%s]}`,
		v, feedID, instanceID, batchID, quotesJSON)
}

func firstErrorCode(t *testing.T, env map[string]any) string {
	t.Helper()
	errs, ok := env["errors"].([]any)
	if !ok || len(errs) == 0 {
		t.Fatalf("no errors in envelope: %v", env)
	}
	e0, _ := errs[0].(map[string]any)
	code, _ := e0["code"].(string)
	return code
}

func dataMap(t *testing.T, env map[string]any) map[string]any {
	t.Helper()
	data, ok := env["data"].(map[string]any)
	if !ok {
		t.Fatalf("data is not an object: %v", env)
	}
	return data
}

func routeRow(t *testing.T, pool *pgxpool.Pool, feedID string) (string, int) {
	t.Helper()
	var instance string
	var gen int
	if err := pool.QueryRow(context.Background(),
		`SELECT source_instance_id, generation FROM route_states WHERE feed_id = $1`, feedID).
		Scan(&instance, &gen); err != nil {
		t.Fatalf("route_states row for %s: %v", feedID, err)
	}
	return instance, gen
}

func eventRows(t *testing.T, pool *pgxpool.Pool, feedID string) []map[string]any {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT from_instance, to_instance, from_generation, to_generation, reason_code
		 FROM route_change_events WHERE feed_id = $1 ORDER BY id`, feedID)
	if err != nil {
		t.Fatalf("events: %v", err)
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var from, to, reason string
		var fg, tg int
		if err := rows.Scan(&from, &to, &fg, &tg, &reason); err != nil {
			t.Fatal(err)
		}
		out = append(out, map[string]any{
			"from_instance": from, "to_instance": to,
			"from_generation": fg, "to_generation": tg, "reason_code": reason,
		})
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Case 1: missing and wrong secret both 401 unauthenticated.
func TestIngestAuth(t *testing.T) {
	pool, _, srv := ingestFixture(t)
	defer srv.Close()
	seedFeed(t, pool, "feed_auth_a", "inst_1", 1)

	for _, secret := range []string{"", "wrong-secret"} {
		resp, env := postBatch(t, srv, secret,
			batchBody(1, "feed_auth_a", "inst_1", "b1", `{"symbol":"XAUUSD","source_symbol":"XAUUSDm","bid":"1.00","ask":"1.01"}`))
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("secret %q: want 401, got %d body=%v", secret, resp.StatusCode, env)
		}
		if code := firstErrorCode(t, env); code != "unauthenticated" {
			t.Errorf("secret %q: want unauthenticated, got %q", secret, code)
		}
		if env["data"] != nil {
			t.Errorf("secret %q: error envelope data must be null", secret)
		}
	}
}

// Case 2: v outside the N-1 window 400; v=current-1 accepted.
func TestIngestVersionWindow(t *testing.T) {
	pool, _, srv := ingestFixture(t)
	defer srv.Close()
	seedFeed(t, pool, "feed_ver_a", "inst_1", 1)

	resp, env := postBatch(t, srv, testSecret,
		batchBody(2, "feed_ver_a", "inst_1", "b2", `{"symbol":"XAUUSD","source_symbol":"XAUUSDm","bid":"1.00","ask":"1.01"}`))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("v=2: want 400, got %d", resp.StatusCode)
	}
	if code := firstErrorCode(t, env); code != "invalid_parameter" {
		t.Errorf("v=2: want invalid_parameter, got %q", code)
	}

	resp, env = postBatch(t, srv, testSecret,
		batchBody(0, "feed_ver_a", "inst_1", "b3", `{"symbol":"XAUUSD","source_symbol":"XAUUSDm","bid":"1.00","ask":"1.01"}`))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("v=0: want 200, got %d body=%v", resp.StatusCode, env)
	}
	if got := len(dataMap(t, env)["accepted"].([]any)); got != 1 {
		t.Errorf("v=0: want 1 accepted, got %d", got)
	}
}

// Case 3: an unregistered feed is invalid_parameter (pre-registration placeholder).
func TestIngestUnknownFeed(t *testing.T) {
	_, _, srv := ingestFixture(t)
	defer srv.Close()

	resp, env := postBatch(t, srv, testSecret,
		batchBody(1, "feed_unregistered", "inst_1", "b4", `{"symbol":"XAUUSD","source_symbol":"XAUUSDm","bid":"1.00","ask":"1.01"}`))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown feed: want 400, got %d body=%v", resp.StatusCode, env)
	}
	if code := firstErrorCode(t, env); code != "invalid_parameter" {
		t.Errorf("unknown feed: want invalid_parameter, got %q", code)
	}
}

// Case 4: malformed JSON and unknown fields are invalid_parameter.
func TestIngestMalformedBody(t *testing.T) {
	pool, _, srv := ingestFixture(t)
	defer srv.Close()
	_ = pool

	req, _ := http.NewRequest("POST", srv.URL+"/ingest/v1/batch", strings.NewReader("{not json"))
	req.Header.Set("X-Ingest-Secret", testSecret)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed: want 400, got %d body=%s", resp.StatusCode, raw)
	}
	var env map[string]any
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("not an envelope: %s", raw)
	}
	if code := firstErrorCode(t, env); code != "invalid_parameter" {
		t.Errorf("malformed: want invalid_parameter, got %q", code)
	}

	// Unknown field: DisallowUnknownFields rejects it.
	resp, env = postBatch(t, srv, testSecret,
		`{"v":1,"feed_id":"x","source_instance_id":"y","bogus_field":1,"quotes":[]}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown field: want 400, got %d", resp.StatusCode)
	}
	if code := firstErrorCode(t, env); code != "invalid_parameter" {
		t.Errorf("unknown field: want invalid_parameter, got %q", code)
	}
}

// Case 5: valid batch — batch_id echoed, both quotes cached at generation 1,
// route_states row untouched (same instance), envelope meta present.
func TestIngestValidBatch(t *testing.T) {
	pool, cache, srv := ingestFixture(t)
	defer srv.Close()
	seedFeed(t, pool, "feed_ok_a", "inst_1", 1)

	body := batchBody(1, "feed_ok_a", "inst_1", "batch_ok_5",
		`{"symbol":"XAUUSD","source_symbol":"XAUUSDm","bid":"3021.120","ask":"3021.340"},`+
			`{"symbol":"XAGUSD","source_symbol":"XAGUSDm","bid":"38.500","ask":"38.620","broker_ts":"2026-01-15T10:30:00.125Z"}`)
	resp, env := postBatch(t, srv, testSecret, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("valid batch: want 200, got %d body=%v", resp.StatusCode, env)
	}
	data := dataMap(t, env)
	if data["batch_id"] != "batch_ok_5" {
		t.Errorf("batch_id: want batch_ok_5 echoed, got %v", data["batch_id"])
	}
	accepted, _ := data["accepted"].([]any)
	if len(accepted) != 2 || accepted[0] != "XAUUSD" || accepted[1] != "XAGUSD" {
		t.Errorf("accepted wrong: %v", accepted)
	}
	if rejected, ok := data["rejected"].([]any); !ok || len(rejected) != 0 {
		t.Errorf("rejected must be empty: %v", data["rejected"])
	}
	meta, _ := env["meta"].(map[string]any)
	if meta == nil || meta["request_id"] == "" {
		t.Errorf("meta.request_id missing: %v", env["meta"])
	}
	if errs, ok := env["errors"].([]any); !ok || len(errs) != 0 {
		t.Errorf("errors must be empty on success: %v", env["errors"])
	}

	q, status := cache.Get("feed_ok_a", "XAUUSD")
	if status != quotes.StatusAvailable {
		t.Errorf("cache status: want available, got %d", status)
	}
	if q.Bid != "3021.120" || q.Route.SourceInstanceID != "inst_1" || q.Route.Generation != 1 {
		t.Errorf("cached quote wrong: %+v", q)
	}
	q2, _ := cache.Get("feed_ok_a", "XAGUSD")
	if q2.Timestamps.SourceTimeUTC != "2026-01-15T10:30:00.125Z" {
		t.Errorf("source_time_utc from broker_ts: %q", q2.Timestamps.SourceTimeUTC)
	}
	if q2.Timestamps.ReceivedAt == "" {
		t.Error("received_at must be stamped by the server")
	}

	instance, gen := routeRow(t, pool, "feed_ok_a")
	if instance != "inst_1" || gen != 1 {
		t.Errorf("route_states changed on same instance: %s %d", instance, gen)
	}
}

// Case 6: rotations — first new instance appends primary_up, second failover.
func TestIngestRotation(t *testing.T) {
	pool, cache, srv := ingestFixture(t)
	defer srv.Close()
	seedFeed(t, pool, "feed_rot_a", "inst_1", 1)
	ok := `{"symbol":"XAUUSD","source_symbol":"XAUUSDm","bid":"1.00","ask":"1.01"}`

	if resp, env := postBatch(t, srv, testSecret, batchBody(1, "feed_rot_a", "inst_2", "r1", ok)); resp.StatusCode != http.StatusOK {
		t.Fatalf("first rotation: want 200, got %d body=%v", resp.StatusCode, env)
	}
	instance, gen := routeRow(t, pool, "feed_rot_a")
	if instance != "inst_2" || gen != 2 {
		t.Fatalf("after first rotation: want inst_2 gen 2, got %s %d", instance, gen)
	}
	events := eventRows(t, pool, "feed_rot_a")
	if len(events) != 1 {
		t.Fatalf("want 1 event, got %d: %v", len(events), events)
	}
	e := events[0]
	if e["from_instance"] != "inst_1" || e["to_instance"] != "inst_2" ||
		e["from_generation"] != 1 || e["to_generation"] != 2 || e["reason_code"] != "primary_up" {
		t.Errorf("first rotation event wrong: %v", e)
	}

	if resp, env := postBatch(t, srv, testSecret, batchBody(1, "feed_rot_a", "inst_3", "r2", ok)); resp.StatusCode != http.StatusOK {
		t.Fatalf("second rotation: want 200, got %d body=%v", resp.StatusCode, env)
	}
	instance, gen = routeRow(t, pool, "feed_rot_a")
	if instance != "inst_3" || gen != 3 {
		t.Fatalf("after second rotation: want inst_3 gen 3, got %s %d", instance, gen)
	}
	events = eventRows(t, pool, "feed_rot_a")
	if len(events) != 2 {
		t.Fatalf("want 2 events, got %d", len(events))
	}
	if events[1]["reason_code"] != "failover" || events[1]["to_instance"] != "inst_3" ||
		events[1]["to_generation"] != 3 {
		t.Errorf("second rotation event wrong: %v", events[1])
	}

	q, _ := cache.Get("feed_rot_a", "XAUUSD")
	if q.Route.Generation != 3 || q.Route.SourceInstanceID != "inst_3" {
		t.Errorf("cache route after rotation: %+v", q.Route)
	}
}

// Case 7: partial success — good quote accepted, bad decimals rejected with
// reasons, batch_id echoed, route still updated (the instance is live).
func TestIngestPartialSuccess(t *testing.T) {
	pool, cache, srv := ingestFixture(t)
	defer srv.Close()
	seedFeed(t, pool, "feed_par_a", "inst_1", 1)

	body := batchBody(1, "feed_par_a", "inst_1", "batch_par_7",
		`{"symbol":"XAUUSD","source_symbol":"XAUUSDm","bid":"3021.120","ask":"3021.340"},`+
			`{"symbol":"BADABC","source_symbol":"XAUUSDm","bid":"abc","ask":"1.01"},`+
			`{"symbol":"BADZERO","source_symbol":"XAUUSDm","bid":"0","ask":"1.01"},`+
			`{"symbol":"","source_symbol":"XAUUSDm","bid":"1.00","ask":"1.01"}`)
	resp, env := postBatch(t, srv, testSecret, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("partial success: want 200, got %d body=%v", resp.StatusCode, env)
	}
	data := dataMap(t, env)
	if data["batch_id"] != "batch_par_7" {
		t.Errorf("batch_id echo: %v", data["batch_id"])
	}
	accepted, _ := data["accepted"].([]any)
	if len(accepted) != 1 || accepted[0] != "XAUUSD" {
		t.Errorf("accepted: want [XAUUSD], got %v", accepted)
	}
	rejectedRaw, _ := data["rejected"].([]any)
	if len(rejectedRaw) != 3 {
		t.Fatalf("rejected: want 3 entries, got %d: %v", len(rejectedRaw), rejectedRaw)
	}
	want := map[string]string{
		"BADABC":  "invalid bid decimal",
		"BADZERO": "bid must be positive",
		"":        "empty symbol",
	}
	for _, r := range rejectedRaw {
		m, _ := r.(map[string]any)
		sym, _ := m["symbol"].(string)
		reason, _ := m["reason"].(string)
		if want[sym] != reason {
			t.Errorf("rejected %q: want reason %q, got %q", sym, want[sym], reason)
		}
	}
	if _, status := cache.Get("feed_par_a", "BADABC"); status != quotes.StatusUnavailable {
		t.Error("rejected quote must not enter the cache")
	}
	if _, status := cache.Get("feed_par_a", "XAUUSD"); status != quotes.StatusAvailable {
		t.Error("accepted quote must be cached")
	}
	if instance, gen := routeRow(t, pool, "feed_par_a"); instance != "inst_1" || gen != 1 {
		t.Errorf("route must stay at inst_1 gen 1 after all-rejected-free batch: %s %d", instance, gen)
	}
}

// Case 8: re-posting from the rotated-away instance bumps again (monotonic,
// an instance id is never re-adopted).
func TestIngestMonotonicReturn(t *testing.T) {
	pool, _, srv := ingestFixture(t)
	defer srv.Close()
	seedFeed(t, pool, "feed_mono_a", "inst_1", 1)
	ok := `{"symbol":"XAUUSD","source_symbol":"XAUUSDm","bid":"1.00","ask":"1.01"}`

	if resp, env := postBatch(t, srv, testSecret, batchBody(1, "feed_mono_a", "inst_2", "m1", ok)); resp.StatusCode != http.StatusOK {
		t.Fatalf("rotation: want 200, got %d body=%v", resp.StatusCode, env)
	}
	if resp, env := postBatch(t, srv, testSecret, batchBody(1, "feed_mono_a", "inst_1", "m2", ok)); resp.StatusCode != http.StatusOK {
		t.Fatalf("return of rotated-away instance: want 200, got %d body=%v", resp.StatusCode, env)
	}
	instance, gen := routeRow(t, pool, "feed_mono_a")
	if instance != "inst_1" || gen != 3 {
		t.Fatalf("monotonic return: want inst_1 gen 3, got %s %d", instance, gen)
	}
	events := eventRows(t, pool, "feed_mono_a")
	if len(events) != 2 {
		t.Fatalf("want 2 events, got %d", len(events))
	}
	e := events[1]
	if e["from_instance"] != "inst_2" || e["to_instance"] != "inst_1" ||
		e["from_generation"] != 2 || e["to_generation"] != 3 || e["reason_code"] != "failover" {
		t.Errorf("return event wrong: %v", e)
	}
}
