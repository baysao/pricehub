package streamtoken

import (
	"net/http"
	"time"

	"pricehub/core/internal/auth"
	"pricehub/core/internal/authz"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/tenancy"
)

// Mount registers POST /v1/stream-token on the root mux (same plane as
// GET /v1/usage). Session-authenticated and CSRF-protected: the dashboard
// calls it; the API-key plane never sees it. The minted token binds to the
// caller's first workspace where they hold Owner or Developer (streaming is
// a data-plane operation, not a viewer one).
func Mount(mux *http.ServeMux, tenants *tenancy.TenantStore, sessions *auth.SessionStore, reg *Registry, ttl time.Duration) {
	mux.Handle("POST /v1/stream-token", auth.RequireCSRF(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, err := sessions.FromRequest(r.Context(), r)
		if err != nil {
			httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated, "Missing or revoked session.", nil)
			return
		}
		wsList, err := tenants.ListWorkspaces(r.Context(), sess.UserID)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Could not resolve workspace.", nil)
			return
		}
		var wsID string
		for _, ws := range wsList {
			if ws.Role == authz.RoleOwner || ws.Role == authz.RoleDeveloper {
				wsID = ws.ID
				break
			}
		}
		if wsID == "" {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, "No workspace with streaming permission.", nil)
			return
		}
		token, expiresAt, err := reg.Mint(wsID, ttl)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Could not mint stream token.", nil)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{
			"token":        token,
			"expires_in":   int(time.Until(expiresAt).Seconds()),
			"single_use":   true,
			"max_sessions": DefaultMaxSessions,
		})
	})))
}
