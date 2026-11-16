// Session-plane key routes (create/list/revoke) + the key-plane usage route.
// Session writes wrap RequireCSRF and enforce the workspace role; the usage
// route is the API-key plane's activation surface (G3). Its §14 counters come
// from the mounted UsageEnricher when one is present; without one (or on
// enricher failure) the route reads honestly zero — best effort, never 500.
package apikeys

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/auth"
	"pricehub/core/internal/authz"
	"pricehub/core/internal/httpx"
	"pricehub/core/internal/tenancy"
)

func Mount(mux *http.ServeMux, sessions *auth.SessionStore, keys *KeyStore, tenants *tenancy.TenantStore, pool *pgxpool.Pool, enrichers ...UsageEnricher) {
	// projectRole resolves the caller's role in the workspace that owns the project.
	projectRole := func(w http.ResponseWriter, r *http.Request, projectID string) (authz.Role, bool) {
		sess, err := sessions.FromRequest(r.Context(), r)
		if err != nil {
			httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
				"Missing, expired, or revoked session.", nil)
			return "", false
		}
		wsID, err := keys.ProjectWorkspace(r.Context(), projectID)
		if err != nil {
			if errors.Is(err, ErrUnknownProj) {
				httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound,
					"Project not found.", nil)
			} else {
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Project lookup failed.", nil)
			}
			return "", false
		}
		role, err := tenants.WorkspaceRole(r.Context(), sess.UserID, wsID)
		if err != nil {
			if errors.Is(err, tenancy.ErrNotFound) {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"You are not a member of the project's workspace.", nil)
			} else {
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Role lookup failed.", nil)
			}
			return "", false
		}
		return role, true
	}

	// POST /v1/projects/{projectID}/keys: Admin/Owner; secret shown once.
	mux.Handle("POST /v1/projects/{projectID}/keys", auth.RequireCSRF(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := projectRole(w, r, r.PathValue("projectID"))
		if !ok || !authz.Allowed(role, authz.ActionAdmin) {
			if ok {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"Your role does not permit key management.", map[string]any{"required_action": "admin"})
			}
			return
		}
		wsID, err := keys.ProjectWorkspace(r.Context(), r.PathValue("projectID"))
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Project lookup failed.", nil)
			return
		}
		var body struct{ Label string }
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
				"Body must be JSON {label}.", nil)
			return
		}
		full, rec, err := keys.Create(r.Context(), r.PathValue("projectID"), wsID, body.Label)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Key creation failed.", nil)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{
			"key":     full,
			"warning": "This key is shown once. Store it now; it cannot be recovered.",
			"record":  rec,
		})
	})))

	// GET /v1/projects/{projectID}/keys: every member sees prefix/label/status.
	mux.HandleFunc("GET /v1/projects/{projectID}/keys", func(w http.ResponseWriter, r *http.Request) {
		role, ok := projectRole(w, r, r.PathValue("projectID"))
		if !ok || !authz.Allowed(role, authz.ActionAPIData) {
			if ok {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"Your role does not permit reading keys.", map[string]any{"required_action": "api_data"})
			}
			return
		}
		wsID, err := keys.ProjectWorkspace(r.Context(), r.PathValue("projectID"))
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Project lookup failed.", nil)
			return
		}
		list, err := keys.List(r.Context(), wsID)
		if list == nil {
			list = []KeyRecord{}
		}
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Listing failed.", nil)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"keys": list})
	})

	// DELETE /v1/keys/{keyID}: Admin/Owner of the key's workspace.
	mux.Handle("DELETE /v1/keys/{keyID}", auth.RequireCSRF(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, err := sessions.FromRequest(r.Context(), r)
		if err != nil {
			httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
				"Missing, expired, or revoked session.", nil)
			return
		}
		var wsID string
		err = pool.QueryRow(r.Context(),
			`SELECT workspace_id FROM api_keys WHERE id = $1`, r.PathValue("keyID")).Scan(&wsID)
		if err != nil {
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound,
				"Key not found.", nil)
			return
		}
		role, err := tenants.WorkspaceRole(r.Context(), sess.UserID, wsID)
		if err != nil || !authz.Allowed(role, authz.ActionAdmin) {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
				"Your role does not permit key management.", map[string]any{"required_action": "admin"})
			return
		}
		if err := keys.Revoke(r.Context(), r.PathValue("keyID"), wsID); err != nil {
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound,
				"Key not found or already revoked.", nil)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"revoked": r.PathValue("keyID")})
	})))

	// GET /v1/usage: the Market Data plane's key-authenticated surface (G3).
	// Enrichment is the mounted UsageEnricher's job (marketdata adapts it);
	// best effort — on failure or absence, the base payload serves zeros.
	mux.Handle("GET /v1/usage", RequireAPIKey(keys)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kc := APIKeyFrom(r.Context())
		data := map[string]any{
			"metering":     "call_count",
			"counters":     []any{},
			"scope":        kc.Scope,
			"key_prefix":   kc.Prefix,
			"workspace_id": kc.WorkspaceID,
		}
		if len(enrichers) > 0 {
			if err := enrichers[0].EnrichUsage(r.Context(), kc, data); err != nil {
				slog.Warn("usage enrichment failed; serving base payload", "err", err.Error())
			}
		}
		httpx.WriteJSON(w, r, http.StatusOK, data)
	})))
}
