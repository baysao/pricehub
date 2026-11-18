//go:build e2e

// DEBT-009 entry point: RunSandboxE2E is a library function with no test
// caller, so the documented `go test -tags e2e -run TestSandboxE2E` could not
// run. This test wires the pool + migrations and executes the harness. Skips
// unless TEST_POSTGRES_DSN is set; requires SEPAY_WEBHOOK_USERNAME/PASSWORD
// from the operator environment (SePay sandbox credentials).
package billing

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSandboxE2E(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; sandbox E2E skipped")
	}
	user, pass := os.Getenv("SEPAY_WEBHOOK_USERNAME"), os.Getenv("SEPAY_WEBHOOK_PASSWORD")
	if user == "" || pass == "" {
		t.Skip("SEPAY_WEBHOOK_USERNAME/PASSWORD not set; sandbox E2E skipped")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	// Apply all billing-relevant migrations (0001-0008; 0009 is operator_staff,
	// not needed for the payment flow). Tolerate "already exists" so the test
	// can run against a reused sandbox database.
	for _, f := range []string{
		"../../migrations/0001_users_sessions.up.sql",
		"../../migrations/0002_tenancy.up.sql",
		"../../migrations/0003_api_keys_events.up.sql",
		"../../migrations/0004_billing.up.sql",
		"../../migrations/0005_billing_admin.up.sql",
		"../../migrations/0006_routes.up.sql",
		"../../migrations/0007_usage_counters.up.sql",
		"../../migrations/0008_user_consent.up.sql",
	} {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil && !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("apply %s: %v", f, err)
		}
	}

	var ownerID, wsID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-e2e', 'e2e@congty.vn', true) RETURNING id`).Scan(&ownerID); err != nil {
		t.Fatalf("user: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO workspaces (name, created_by) VALUES ('e2e ws', $1) RETURNING id`, ownerID).Scan(&wsID); err != nil {
		t.Fatalf("workspace: %v", err)
	}

	b := NewBilling(pool)
	if err := b.EnsureTrialing(ctx, wsID, "flat-monthly"); err != nil {
		t.Fatalf("EnsureTrialing: %v", err)
	}

	cfg := SePayConfig{Username: user, Password: pass}
	if err := RunSandboxE2E(ctx, b, cfg, wsID, "flat-monthly"); err != nil {
		t.Fatal(err)
	}
}
