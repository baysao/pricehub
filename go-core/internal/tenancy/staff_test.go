package tenancy

// Staff gate tests (OQ18, DEBT-021(a)). Gated on TEST_POSTGRES_DSN.

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func staffPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; staff tests skip")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	for _, f := range []string{
		"../../migrations/0001_users_sessions.up.sql",
		"../../migrations/0002_tenancy.up.sql",
		"../../migrations/0009_operator_staff.up.sql",
	} {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil && !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), "TRUNCATE operator_staff, projects, memberships, workspaces, sessions, users CASCADE")
		pool.Close()
	})
	return pool
}

func TestIsOperatorStaff(t *testing.T) {
	pool := staffPool(t)
	store := NewTenantStore(pool)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, email_verified) VALUES ('sub-staff', 'staff@congty.vn', true) RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}

	// No staff record -> false (workspace Owner without staff record is NOT an operator).
	isStaff, err := store.IsOperatorStaff(ctx, userID)
	if err != nil {
		t.Fatalf("IsOperatorStaff: %v", err)
	}
	if isStaff {
		t.Errorf("expected false without operator_staff row, got true")
	}

	// Add staff record -> true.
	if _, err := pool.Exec(ctx, `INSERT INTO operator_staff (user_id) VALUES ($1)`, userID); err != nil {
		t.Fatal(err)
	}
	isStaff, err = store.IsOperatorStaff(ctx, userID)
	if err != nil {
		t.Fatalf("IsOperatorStaff: %v", err)
	}
	if !isStaff {
		t.Errorf("expected true with operator_staff row, got false")
	}

	// Unknown user -> false (no panic).
	isStaff, err = store.IsOperatorStaff(ctx, "00000000-0000-0000-0000-000000000000")
	if err != nil {
		t.Fatalf("IsOperatorStaff unknown: %v", err)
	}
	if isStaff {
		t.Errorf("expected false for unknown user, got true")
	}
}
