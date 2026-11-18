package main

// DB_ENGINE=pgsqlite: dev-only backend. core talks to pgsqlite
// (https://github.com/erans/pgsqlite), a PostgreSQL wire-protocol server over a
// SQLite file, so the dev stack needs no container. Production keeps
// PostgreSQL and golang-migrate; nothing here runs unless DB_ENGINE=pgsqlite.
//
// Gaps worked around (measured against pgsqlite v0.0.22):
//   - pgx's "-- ping" is answered with "Empty query": no pool pings, /readyz
//     uses SELECT 1.
//   - no pg_advisory_lock, which golang-migrate needs: a small runner below
//     applies the embedded migrations and records them in schema_migrations.
//   - server-side prepared statements break pgx's statement cache after an
//     error ("Deallocate: received unexpected message type"): exec mode.
//   - some PostgreSQL DDL reaches SQLite unchanged: pgsqliteRewrite.
//   - FOR UPDATE is a syntax error: internal/sqlcompat drops it.

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	core "pricehub/core"
	"pricehub/core/internal/health"
	"pricehub/core/internal/sqlcompat"
)

func pgsqliteTune(cfg *pgxpool.Config) {
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec
	cfg.ShouldPing = func(context.Context, pgxpool.ShouldPingParams) bool { return false }
	sqlcompat.UsePgsqlite()
}

// selectOnePinger replaces pgxpool's Ping, which pgsqlite rejects.
type selectOnePinger struct{ pool *pgxpool.Pool }

func (p selectOnePinger) Ping(ctx context.Context) error {
	_, err := p.pool.Exec(ctx, "SELECT 1")
	return err
}

var _ health.DBPinger = selectOnePinger{}

// pgsqliteRewrites turn the PostgreSQL DDL in migrations/ into what pgsqlite
// and SQLite accept. Order matters: the UNIQUE constraint rewrite must run
// before the generic ADD CONSTRAINT drop.
var pgsqliteRewrites = []struct {
	re *regexp.Regexp
	to string
}{
	// SQLite needs parentheses around a function-call DEFAULT.
	{regexp.MustCompile(`(?i)DEFAULT\s+([a-z_]+\([^()]*\))`), "DEFAULT ($1)"},
	// No sequences: invoice numbers become unique, not sequential.
	{regexp.MustCompile(`(?i)CREATE SEQUENCE[^;]*;`), ""},
	{regexp.MustCompile(`(?i)nextval\('inv_seq'\)`), "gen_random_uuid()"},
	{regexp.MustCompile(`(?i)DROP COLUMN IF EXISTS`), "DROP COLUMN"},
	// SQLite cannot add constraints to an existing table: a UNIQUE becomes a
	// unique index; foreign keys added late are dropped (dev loses them).
	{regexp.MustCompile(`(?is)ALTER TABLE\s+(\w+)\s+ADD CONSTRAINT\s+(\w+)\s+UNIQUE\s*\(([^)]*)\)\s*;`), "CREATE UNIQUE INDEX $2 ON $1 ($3);"},
	{regexp.MustCompile(`(?is)ALTER TABLE\s+\w+\s+ADD CONSTRAINT[^;]*;`), ""},
	{regexp.MustCompile(`(?i)BIGINT\s+GENERATED\s+(ALWAYS|BY DEFAULT)\s+AS\s+IDENTITY`), "BIGSERIAL"},
	{regexp.MustCompile(`(?i)(INTEGER|INT)\s+GENERATED\s+(ALWAYS|BY DEFAULT)\s+AS\s+IDENTITY`), "SERIAL"},
}

func pgsqliteRewrite(sql string) string {
	for _, r := range pgsqliteRewrites {
		sql = r.re.ReplaceAllString(sql, r.to)
	}
	return sql
}

// hasStatements reports whether sql holds anything besides comments: pgsqlite
// answers an empty query with an error.
func hasStatements(sql string) bool {
	for _, line := range strings.Split(sql, "\n") {
		l := strings.TrimSpace(line)
		if l != "" && !strings.HasPrefix(l, "--") {
			return true
		}
	}
	return false
}

// runPgsqliteMigrations applies every embedded *.up.sql newer than the highest
// recorded version. Not transactional: a failed file leaves a partial schema;
// fix it and rebuild the dev database (scripts/dev.sh db reset).
func runPgsqliteMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version BIGINT PRIMARY KEY)`); err != nil {
		return fmt.Errorf("schema_migrations: %w", err)
	}
	var current int64
	if err := pool.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&current); err != nil {
		return fmt.Errorf("schema_migrations: %w", err)
	}
	files, err := fs.Glob(core.MigrationsFS, "migrations/*.up.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		name := path.Base(f)
		v, err := strconv.ParseInt(strings.SplitN(name, "_", 2)[0], 10, 64)
		if err != nil {
			return fmt.Errorf("%s: no numeric version prefix", name)
		}
		if v <= current {
			continue
		}
		b, err := fs.ReadFile(core.MigrationsFS, f)
		if err != nil {
			return err
		}
		if sql := pgsqliteRewrite(string(b)); hasStatements(sql) {
			if _, err := pool.Exec(ctx, sql); err != nil {
				return fmt.Errorf("%s: %w (reset the dev db: scripts/dev.sh db reset)", name, err)
			}
		}
		if _, err := pool.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, v); err != nil {
			return fmt.Errorf("%s: record version: %w", name, err)
		}
	}
	return nil
}
