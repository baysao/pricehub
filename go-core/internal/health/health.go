// Package health serves /healthz (liveness) and /readyz (db ping + config
// completeness) per the spec readiness rules: the core boots even when some
// config is incomplete; readyz tells the operator what is missing.
package health

import (
	"context"
	"net/http"
	"time"

	"pricehub/core/internal/httpx"
)

type DBPinger interface{ Ping(ctx context.Context) error }

// Mount registers the health routes. db may be nil in tests;
// configComplete is usually internal/config.Complete.
func Mount(mux *http.ServeMux, db DBPinger, configComplete func() bool) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, http.StatusOK, map[string]string{"status": "live"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		dbState, cfgState := "ok", "ok"
		var problems []string
		if db != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := db.Ping(ctx); err != nil {
				dbState = "unreachable"
				problems = append(problems, "db: "+err.Error())
			}
		} else {
			dbState = "no_db"
		}
		if !configComplete() {
			cfgState = "incomplete"
			problems = append(problems, "config: required env vars missing")
		}
		if dbState != "ok" || cfgState != "ok" {
			httpx.WriteJSON(w, r, http.StatusOK, map[string]any{
				"status": "not_ready", "db": dbState, "config": cfgState, "problems": problems,
			})
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"status": "ready", "db": "ok", "config": "ok"})
	})
}
