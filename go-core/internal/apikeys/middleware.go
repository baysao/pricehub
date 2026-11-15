package apikeys

import (
	"context"
	"net/http"
	"strings"

	"pricehub/core/internal/httpx"
)

// APIKeyContext carries the resolved key through the request.
type APIKeyContext struct {
	KeyID       string
	ProjectID   string
	WorkspaceID string
	Scope       string
	Prefix      string
}

type ctxAPIKey int

const apiKeyCtxKey ctxAPIKey = 0

// RequireAPIKey authenticates the Market Data plane (CONTRACT.md section 1:
// Bearer ph_<keyid>_<secret>). On success it touches last_used_at and records
// the first_api_call funnel event once per workspace (G3). Failures are 401
// envelopes; no key material is ever logged.
func RequireAPIKey(store *KeyStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
					"Missing API key. Send it as: Authorization: Bearer ph_...", nil)
				return
			}
			rec, err := store.Resolve(r.Context(), strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
			if err != nil {
				httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
					"Missing, invalid, or revoked API key.", nil)
				return
			}
			// last_used + funnel events are control-plane writes; failures are
			// non-fatal (log-quiet by design: no key material in errors).
			store.TouchLastUsed(r.Context(), rec.ID)
			if err := store.RecordEvent(r.Context(), rec.WorkspaceID, "first_api_call", &rec.ID); err != nil {
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Could not record usage state.", nil)
				return
			}
			kc := APIKeyContext{KeyID: rec.ID, ProjectID: rec.ProjectID, WorkspaceID: rec.WorkspaceID, Scope: rec.Scope, Prefix: rec.Prefix}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), apiKeyCtxKey, kc)))
		})
	}
}

// APIKeyFrom returns the resolved key context ("" fields outside the middleware).
func APIKeyFrom(ctx context.Context) APIKeyContext {
	kc, _ := ctx.Value(apiKeyCtxKey).(APIKeyContext)
	return kc
}
