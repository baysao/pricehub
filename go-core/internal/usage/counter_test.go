package usage

// Durable-counter tests against the test Postgres (gated on
// TEST_POSTGRES_DSN). Migrations 0001-0007 applied here; every test starts
// from a truncated data set so package order never matters (L-012).

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/apikeys"
	"pricehub/core/internal/tenancy"
)

func fixture(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; needs the test Postgres (kiri ph-test-pg)")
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

// resetData truncates every public table except the plan catalog (the 0004
// seed rows), so each test sees the same starting state regardless of which
// package ran before it.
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

// provisionWorkspace creates an owner, workspace and project (one signup).
func provisionWorkspace(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tag string) (workspaceID, projectID string) {
	t.Helper()
	tag = strings.ReplaceAll(tag, "/", "-")
	var userID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (google_sub, email, email_verified) VALUES ($1, $2, true) RETURNING id`,
		"sub-"+tag, tag+"@congty.vn").Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	ws, pr, created, err := tenancy.NewTenantStore(pool).ProvisionSignup(ctx, userID, tag+"@congty.vn")
	if err != nil || !created {
		t.Fatalf("provision: created=%v err=%v", created, err)
	}
	return ws.ID, pr.ID
}

// createKey mints an API key in an existing project/workspace. rec.ID is the
// api_keys row id, i.e. usage_counters.api_key_id.
func createKey(t *testing.T, ctx context.Context, pool *pgxpool.Pool, projectID, workspaceID, label string) (string, apikeys.KeyRecord) {
	t.Helper()
	full, rec, err := apikeys.NewKeyStore(pool).Create(ctx, projectID, workspaceID, label)
	if err != nil {
		t.Fatalf("create key: %v", err)
	}
	return full, rec
}

func TestCounterUpsertDurabilityAndPeriods(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	wsID, projID := provisionWorkspace(t, ctx, pool, "usage-upsert")
	_, rec := createKey(t, ctx, pool, projID, wsID, "counted")
	keyID := rec.ID
	c := NewCounter(pool)
	period := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)

	// No row yet: a read of an untouched period costs nothing.
	if n, err := c.Calls(ctx, keyID, period); err != nil || n != 0 {
		t.Fatalf("Calls before increment: n=%d err=%v (want 0, nil)", n, err)
	}
	for i := 0; i < 3; i++ {
		if err := c.Increment(ctx, keyID, period); err != nil {
			t.Fatalf("Increment %d: %v", i+1, err)
		}
	}
	if n, err := c.Calls(ctx, keyID, period); err != nil || n != 3 {
		t.Fatalf("Calls after 3 increments: n=%d err=%v (want 3, nil)", n, err)
	}

	// Upsert proof: three increments, one row.
	var rows, calls int64
	if err := pool.QueryRow(ctx,
		`SELECT count(*), COALESCE(sum(calls), 0) FROM usage_counters WHERE api_key_id = $1`,
		keyID).Scan(&rows, &calls); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 || calls != 3 {
		t.Fatalf("upsert: rows=%d calls=%d (want 1 row, 3 calls)", rows, calls)
	}

	// Durability: a second pool (fresh connections) reads the same count.
	pool2, err := pgxpool.New(ctx, os.Getenv("TEST_POSTGRES_DSN"))
	if err != nil {
		t.Fatalf("second pool: %v", err)
	}
	defer pool2.Close()
	if n, err := NewCounter(pool2).Calls(ctx, keyID, period); err != nil || n != 3 {
		t.Fatalf("fresh-pool Calls: n=%d err=%v (want 3, nil)", n, err)
	}

	// A second period is a second row; the first period is untouched.
	period2 := period.Add(time.Hour)
	if err := c.Increment(ctx, keyID, period2); err != nil {
		t.Fatalf("Increment period2: %v", err)
	}
	if n, err := c.Calls(ctx, keyID, period2); err != nil || n != 1 {
		t.Fatalf("Calls period2: n=%d err=%v (want 1, nil)", n, err)
	}
	if n, err := c.Calls(ctx, keyID, period); err != nil || n != 3 {
		t.Fatalf("period1 changed by period2 write: n=%d err=%v (want 3)", n, err)
	}
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM usage_counters WHERE api_key_id = $1`, keyID).Scan(&rows); err != nil {
		t.Fatalf("count rows after period2: %v", err)
	}
	if rows != 2 {
		t.Fatalf("want 2 rows (one per period), got %d", rows)
	}

	// An api key id that never existed cannot be counted (FK, not silent success).
	if err := c.Increment(ctx, "00000000-0000-4000-8000-000000000000", period); err == nil {
		t.Fatal("Increment with unknown api_key_id: want FK error, got nil")
	} else {
		t.Logf("unknown-key increment rejected: %v", err)
	}
}

func TestCurrentPeriodZeroFillAndScoping(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	wsA, projA := provisionWorkspace(t, ctx, pool, "cp-ws-a")
	_, countedRec := createKey(t, ctx, pool, projA, wsA, "counted")
	_, silentRec := createKey(t, ctx, pool, projA, wsA, "silent")
	wsB, projB := provisionWorkspace(t, ctx, pool, "cp-ws-b")
	_, otherRec := createKey(t, ctx, pool, projB, wsB, "other")

	c := NewCounter(pool)
	period := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		if err := c.Increment(ctx, countedRec.ID, period); err != nil {
			t.Fatalf("Increment counted: %v", err)
		}
	}
	if err := c.Increment(ctx, otherRec.ID, period); err != nil {
		t.Fatalf("Increment other-ws key: %v", err)
	}

	byLabel := func(rows []Row) map[string]int64 {
		m := make(map[string]int64, len(rows))
		for _, r := range rows {
			m[r.Label] = r.Calls
		}
		return m
	}

	rows, err := c.CurrentPeriod(ctx, wsA, period)
	if err != nil {
		t.Fatalf("CurrentPeriod wsA: %v", err)
	}
	got := byLabel(rows)
	if len(rows) != 2 || got["counted"] != 3 || got["silent"] != 0 {
		t.Fatalf("wsA rows: %+v (want 2 rows: counted=3, silent=0)", rows)
	}
	for _, r := range rows {
		if r.APIKeyID == otherRec.ID {
			t.Fatalf("workspace scoping leak: key %s from wsB in wsA read", r.APIKeyID)
		}
	}

	// A revoked key drops out of the read.
	if _, err := pool.Exec(ctx, `UPDATE api_keys SET revoked_at = now() WHERE id = $1`, silentRec.ID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	rows, err = c.CurrentPeriod(ctx, wsA, period)
	if err != nil {
		t.Fatalf("CurrentPeriod after revoke: %v", err)
	}
	got = byLabel(rows)
	if len(rows) != 1 || got["counted"] != 3 {
		t.Fatalf("after revoke: %+v (want only counted=3)", rows)
	}

	// wsB reads its own key only.
	rowsB, err := c.CurrentPeriod(ctx, wsB, period)
	if err != nil {
		t.Fatalf("CurrentPeriod wsB: %v", err)
	}
	if len(rowsB) != 1 || rowsB[0].APIKeyID != otherRec.ID || rowsB[0].Calls != 1 {
		t.Fatalf("wsB rows: %+v (want only other=1)", rowsB)
	}
}

func TestCounterFaultsFailClosed(t *testing.T) {
	pool := fixture(t)
	ctx := context.Background()
	wsID, projID := provisionWorkspace(t, ctx, pool, "usage-fault")
	_, rec := createKey(t, ctx, pool, projID, wsID, "faulted")
	c := NewCounter(pool)
	period := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	if err := c.Increment(ctx, rec.ID, period); err != nil {
		t.Fatalf("setup Increment: %v", err)
	}

	// Real fault (L-011): the table disappears under us.
	if _, err := pool.Exec(ctx, `ALTER TABLE usage_counters RENAME TO usage_counters_fault`); err != nil {
		t.Fatalf("rename: %v", err)
	}
	restore := func() {
		_, _ = pool.Exec(context.Background(), `ALTER TABLE usage_counters_fault RENAME TO usage_counters`)
	}
	t.Cleanup(restore)

	if err := c.Increment(ctx, rec.ID, period); err == nil {
		t.Fatal("Increment under fault: want error, got nil")
	} else {
		t.Logf("L-011 usage fault: Increment error = %v", err)
	}

	n, err := c.Calls(ctx, rec.ID, period)
	if err == nil {
		t.Fatalf("Calls under fault: want error, got nil (n=%d) — a fault must never read as 0", n)
	}
	t.Logf("L-011 usage fault: Calls error = %v (n=%d)", err, n)

	if _, err := c.CurrentPeriod(ctx, wsID, period); err == nil {
		t.Fatal("CurrentPeriod under fault: want error, got nil")
	} else {
		t.Logf("L-011 usage fault: CurrentPeriod error = %v", err)
	}

	// Recovery: same calls succeed once the table is back.
	restore()
	if err := c.Increment(ctx, rec.ID, period); err != nil {
		t.Fatalf("Increment after restore: %v", err)
	}
	if n, err := c.Calls(ctx, rec.ID, period); err != nil || n != 2 {
		t.Fatalf("Calls after restore: n=%d err=%v (want 2, nil)", n, err)
	}
}
