package storage

// The storage-policy test (spec item 33): the automated gate behind the
// invariant "no market-data payloads (prices, bars, ticks) in durable stores;
// request, route, usage, and billing metadata are control-plane data and may
// be durable" (PLANNING.md Data Model Notes, precise wording). It enumerates
// the LIVE schema and asserts every table/column against the control-plane
// contract. A new table or column requires touching the allowlist here, which
// is the review hook the invariant needs.

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// controlPlaneTables is the allowlist: every durable table in the system.
var controlPlaneTables = map[string]bool{
	"users": true, "sessions": true,
	"workspaces": true, "memberships": true, "projects": true,
	"operator_staff": true, // OQ18 operator-staff roster; emails/user ids only, no payloads
	"api_keys": true, "events": true,
	"plans": true, "plan_versions": true, "subscriptions": true,
	"payment_intents": true, "payment_events": true,
	"unmatched_transactions": true, "entitlements": true,
	"invoices": true, "audit_events": true,
	"route_states": true, "route_change_events": true,
	"usage_counters": true,
	"schema_migrations": true,
}

// marketDataColumnTokens: a column whose (lowercased, underscore-stripped) name
// contains one of these tokens is presumed to carry a quote/bar/tick payload.
var marketDataColumnTokens = []string{
	"bid", "ask", "midprice", "lastprice", "bar", "tick", "candle",
	"openprice", "highprice", "lowprice", "closeprice", "quotejson", "payloadprice",
}

func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; the storage-policy test runs against the live schema")
	}
	return dsn
}

func TestStoragePolicy(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), testDSN(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. Table allowlist: every user table in the public schema is known
	// control-plane storage. A new table = an allowlist edit = the review hook.
	rows, err := pool.Query(ctx, `
		SELECT table_name FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE'`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, name := range tables {
		if !controlPlaneTables[name] {
			t.Errorf("table %q is not in the control-plane allowlist: add it here (with the reason it is control-plane) or remove its market-data payloads", name)
		}
	}

	// 2. Column denylist: no column anywhere carries a market-data payload shape.
	rows, err = pool.Query(ctx, `
		SELECT table_name, column_name, data_type FROM information_schema.columns
		WHERE table_schema = 'public' ORDER BY table_name, column_name`)
	if err != nil {
		t.Fatal(err)
	}
	audited := 0
	for rows.Next() {
		var table, column, dataType string
		if err := rows.Scan(&table, &column, &dataType); err != nil {
			t.Fatal(err)
		}
		audited++
		folded := strings.ReplaceAll(strings.ToLower(column), "_", "")
		for _, token := range marketDataColumnTokens {
			if strings.Contains(folded, token) {
				t.Errorf("column %s.%s looks like a market-data payload (%q match): market data never persists", table, column, token)
			}
		}
		if strings.Contains(dataType, "bytea") {
			t.Errorf("column %s.%s is bytea: binary blobs are not control-plane data", table, column)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	// The receipt: the audited counts prove the gate ran against a real schema.
	t.Logf("storage policy: %d tables allowed, %d columns audited, 0 payloads", len(tables), audited)
	if audited < 40 {
		t.Errorf("schema suspiciously small (%d columns audited): the gate may not be looking at the real database", audited)
	}
}
