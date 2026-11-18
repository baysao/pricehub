// Command core is the pricehub core API entrypoint (spec target file 8).
// Wiring order: config -> pgx pool -> migrations (embedded, ordered,
// schema_migrations-recorded; startup fails on a migration error) -> mux -> serve.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	core "pricehub/core"
	"pricehub/core/internal/apikeys"
	"pricehub/core/internal/auth"
	"pricehub/core/internal/authz"
	"pricehub/core/internal/billing"
	"pricehub/core/internal/catalog"
	"pricehub/core/internal/config"
	"pricehub/core/internal/entitlement"
	"pricehub/core/internal/health"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/ingest"
	"pricehub/core/internal/marketdata"
	"pricehub/core/internal/quotes"
	"pricehub/core/internal/ratelimit"
	"pricehub/core/internal/sse"
	"pricehub/core/internal/streamtoken"
	"pricehub/core/internal/tenancy"
	"pricehub/core/internal/usage"
)

func main() {
	cfg, err := config.Parse()
	if err != nil {
		slog.Error("config", "err", err.Error())
		os.Exit(1)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel(cfg.LogLevel)}))
	slog.SetDefault(logger)

	pgsqlite := cfg.DBEngine == "pgsqlite"
	poolCfg, err := pgxpool.ParseConfig(cfg.PostgresDSN)
	if err != nil {
		slog.Error("pgx pool", "err", err.Error())
		os.Exit(1)
	}
	if pgsqlite {
		pgsqliteTune(poolCfg)
		slog.Warn("DB_ENGINE=pgsqlite: dev-only SQLite backend, not for production")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	cancel()
	if err != nil {
		slog.Error("pgx pool", "err", err.Error())
		os.Exit(1)
	}
	defer pool.Close()

	migrate := func() error { return runMigrations(cfg.PostgresDSN) }
	if pgsqlite {
		migrate = func() error { return runPgsqliteMigrations(context.Background(), pool) }
	}
	if err := migrate(); err != nil {
		slog.Error("migrations", "err", err.Error())
		os.Exit(1)
	}
	slog.Info("migrations applied")

	// Operator-staff seeding (DEBT-027 / OQ18): comma-separated emails in
	// OPERATOR_STAFF_EMAILS upsert existing users into operator_staff. Users
	// must already exist (they sign in via OIDC first); unknown emails are
	// logged and skipped, not created.
	if emails := os.Getenv("OPERATOR_STAFF_EMAILS"); emails != "" {
		// Own context: the pool-creation ctx above is already cancelled.
		seedCtx, seedCancel := context.WithTimeout(context.Background(), 30*time.Second)
		for _, e := range strings.Split(emails, ",") {
			e = strings.ToLower(strings.TrimSpace(e))
			if e == "" {
				continue
			}
			tag, err := pool.Exec(seedCtx, `INSERT INTO operator_staff (user_id)
				SELECT id FROM users WHERE lower(email) = $1
				ON CONFLICT (user_id) DO NOTHING`, e)
			if err != nil {
				slog.Error("operator staff seed", "email", e, "err", err.Error())
				continue
			}
			if tag.RowsAffected() == 0 {
				slog.Warn("operator staff seed: user not found (must sign in first)", "email", e)
			} else {
				slog.Info("operator staff seeded", "email", e)
			}
		}
		seedCancel()
	}

	mux := http.NewServeMux()
	var pinger health.DBPinger = pool
	if pgsqlite {
		pinger = selectOnePinger{pool}
	}
	health.Mount(mux, pinger, config.Complete)

	sessions := auth.NewSessionStore(pool, cfg.SessionTTL)
	tenants := tenancy.NewTenantStore(pool)
	keys := apikeys.NewKeyStore(pool)
	quoteCache := quotes.New(cfg.QuoteTTL, cfg.QuoteStale)
	lastSeen := marketdata.NewLastSeen()

	// The market-data plane: API-key auth -> entitlement -> rate limit ->
	// catalog + marketdata routes, all under /v1/. Built before apikeys.Mount
	// so its usage enricher can be handed over; apikeys.Mount owns
	// GET /v1/usage on the root mux directly (most-specific wins, so this
	// subtree handler never shadows it). The ingest gateway below stays
	// secret-gated; it is never public.
	entRes := entitlement.NewResolver(pool)
	rate := ratelimit.New(ratelimit.NewDBPlans(pool), usage.NewCounter(pool))
	md := http.NewServeMux()
	catalog.Mount(md, entRes, quoteCache)
	marketdataEnricher := marketdata.Mount(md, pool, quoteCache, lastSeen)
	mux.Handle("/v1/", apikeys.RequireAPIKey(keys)(entRes.Middleware(rate.Middleware(md))))

	// The stream plane (CONTRACT.md section 6): the mint route lives on the
	// session plane (dashboard flow, CUJ 3); GET /v1/stream authenticates ONLY
	// with a minted single-use token and re-checks entitlement per poll tick.
	// Stream concurrency is bounded by the token registry's per-workspace
	// session cap, not the rate limiter (section 3).
	streamTokens := streamtoken.New()
	streamtoken.Mount(mux, tenants, sessions, streamTokens, streamtoken.DefaultTTL)
	streamHub := ingest.NewHub()
	sse.Mount(mux, sse.Deps{
		Registry:    streamTokens,
		Cache:       quoteCache,
		Entitlement: entRes,
		Hub:         streamHub,
		LastSeen:    lastSeen,
	}, sse.Config{
		PollInterval: cfg.SSEPollInterval,
		Keepalive:    cfg.SSEKeepalive,
		IdleResend:   cfg.SSEIdleResend,
		Saturation:   cfg.SSESaturation,
	})
	billingOps := billing.NewBilling(pool)
	auth.Mount(mux, cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.OAuthRedirectURL, cfg.OAuthStateKey, sessions, pool, auth.GoogleDefaults(),
		func(ctx context.Context, userID, email string) error {
			// The signup event is recorded inside ProvisionSignup's transaction;
			// S1 lands here: the workspace's subscription opens as trialing.
			ws, _, created, err := tenants.ProvisionSignup(ctx, userID, email)
			if err != nil {
				return err
			}
			if created {
				return billingOps.EnsureTrialing(ctx, ws.ID, "flat-monthly")
			}
			return nil
		})
	apikeys.Mount(mux, sessions, keys, tenants, pool, marketdataEnricher)
	billing.MountWebhook(mux, billingOps, billing.SePayConfig{
		Username: cfg.SepayWebhookUsername, Password: cfg.SepayWebhookPassword,
	})
	resolveAdmin := func(r *http.Request) (authz.Role, error) {
		sess, err := sessions.FromRequest(r.Context(), r)
		if err != nil {
			return "", err
		}
		isStaff, err := tenants.IsOperatorStaff(r.Context(), sess.UserID)
		if err != nil {
			return "", err
		}
		if !isStaff {
			return "", errors.New("not operator staff")
		}
		return authz.RoleAdmin, nil
	}
	authz.Mount(mux, resolveAdmin)
	billing.MountAdmin(mux, sessions, billingOps, resolveAdmin)
	tenancy.Mount(mux, sessions, tenants)
	if cfg.IngestSharedSecret != "" {
		tracker := &ingest.RouteTracker{Pool: pool}
		ingest.Mount(mux, quoteCache, tracker, cfg.IngestSharedSecret, streamHub, lastSeen.Record)
		slog.Info("ingest mounted", "ttl_ms", cfg.QuoteTTL.Milliseconds(), "stale_ms", cfg.QuoteStale.Milliseconds())
	} else {
		slog.Info("ingest not mounted: INGEST_SHARED_SECRET unset")
	}

	// Reconcile sweep (DEBT-011): cron edges P3/P6 (PLANNING.md payment
	// machine) run in-process on the configured cadence instead of a separate
	// reconcile binary.
	if cfg.ReconcileInterval > 0 {
		go func(interval time.Duration) {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for range ticker.C {
				sctx, scancel := context.WithTimeout(context.Background(), 2*time.Minute)
				n, err := billingOps.SweepExpired(sctx)
				scancel()
				if err != nil {
					slog.Error("reconcile sweep", "err", err.Error())
					continue
				}
				if n > 0 {
					slog.Info("reconcile sweep", "expired_intents", n)
				}
			}
		}(cfg.ReconcileInterval)
		slog.Info("reconcile sweep wired", "interval", cfg.ReconcileInterval.String())
	}

	handler := httpx.RequestID(mux)
	srv := &http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	slog.Info("core listening", "addr", ":8080", "annex", cfg.AnnexVersion)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("serve", "err", err.Error())
		os.Exit(1)
	}
}

func runMigrations(dsn string) error {
	src, err := iofs.New(core.MigrationsFS, "migrations")
	if err != nil {
		return err
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, "pgx5://"+dsnAfterScheme(dsn))
	if err != nil {
		return err
	}
	defer func() { _, _ = m.Close() }()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

// dsnAfterScheme rewrites postgres:// to the pgx5 driver form migrate expects.
func dsnAfterScheme(dsn string) string {
	for _, p := range []string{"postgres://", "postgresql://"} {
		if len(dsn) >= len(p) && dsn[:len(p)] == p {
			return dsn[len(p):]
		}
	}
	return dsn
}

func logLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
