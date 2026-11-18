// Tenancy HTTP routes: member/role/project management, workspace-scoped.
// Every write wraps RequireCSRF (DEBT-007/SEC-007); every handler resolves the
// caller's workspace role before touching data; every response is the
// CONTRACT.md envelope.
package tenancy

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"pricehub/core/internal/auth"
	"pricehub/core/internal/authz"
	"pricehub/core/internal/httpx"
)

func Mount(mux *http.ServeMux, sessions *auth.SessionStore, store *TenantStore) {
	// sessionUser resolves the caller or writes the 401 envelope; ok=false stops.
	sessionUser := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		sess, err := sessions.FromRequest(r.Context(), r)
		if err != nil {
			httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
				"Missing, expired, or revoked session.", nil)
			return "", false
		}
		return sess.UserID, true
	}

	// callerRole resolves the caller's role in the addressed workspace, writing
	// 403 forbidden when the caller is not a member (no cross-tenant leak).
	callerRole := func(w http.ResponseWriter, r *http.Request, wsID string) (authz.Role, bool) {
		userID, ok := sessionUser(w, r)
		if !ok {
			return "", false
		}
		role, err := store.WorkspaceRole(r.Context(), userID, wsID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"You are not a member of this workspace.", nil)
				return "", false
			}
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Role lookup failed.", nil)
			return "", false
		}
		return role, true
	}

	// require writes the deny envelope when Allowed fails; ok=false stops.
	require := func(w http.ResponseWriter, r *http.Request, role authz.Role, action authz.Action) bool {
		if !authz.Allowed(role, action) {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
				"Your role does not permit this action.", map[string]any{"required_action": string(action)})
			return false
		}
		return true
	}

	// writeErr maps store sentinel errors to the envelope.
	writeErr := func(w http.ResponseWriter, r *http.Request, err error) {
		switch {
		case errors.Is(err, ErrUnknownMemberEmail):
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound,
				"No signed-up user has that email.", nil)
		case errors.Is(err, ErrLastOwner):
			httpx.WriteError(w, r, http.StatusConflict, httpx.CodeValidation,
				"The sole owner of a workspace cannot be demoted or removed.", nil)
		case errors.Is(err, ErrDuplicateProject):
			httpx.WriteError(w, r, http.StatusConflict, httpx.CodeValidation,
				"A project with that name already exists in this workspace.", nil)
		case errors.Is(err, ErrOwnerProtected):
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
				"Owner memberships are managed by provisioning only.", nil)
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound,
				"Member not found in this workspace.", nil)
		default:
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Operation failed.", nil)
		}
	}

	// GET /v1/workspaces: everything the caller belongs to.
	mux.HandleFunc("GET /v1/workspaces", func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessionUser(w, r)
		if !ok {
			return
		}
		ws, err := store.ListWorkspaces(r.Context(), userID)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Listing failed.", nil)
			return
		}
		if ws == nil {
			ws = []Workspace{}
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"workspaces": ws})
	})

	// GET /v1/workspaces/{wsID}/members: Owner/Admin.
	mux.HandleFunc("GET /v1/workspaces/{wsID}/members", func(w http.ResponseWriter, r *http.Request) {
		role, ok := callerRole(w, r, r.PathValue("wsID"))
		if !ok || !require(w, r, role, authz.ActionAdmin) {
			return
		}
		members, err := store.ListMembers(r.Context(), r.PathValue("wsID"))
		if err != nil {
			writeErr(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"members": members})
	})

	// POST /v1/workspaces/{wsID}/members: Owner/Admin; role != owner in store.
	mux.Handle("POST /v1/workspaces/{wsID}/members", auth.RequireCSRF(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessionUser(w, r)
		if !ok {
			return
		}
		wsID := r.PathValue("wsID")
		role, err := store.WorkspaceRole(r.Context(), userID, wsID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"You are not a member of this workspace.", nil)
			} else {
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Role lookup failed.", nil)
			}
			return
		}
		if !require(w, r, role, authz.ActionAdmin) {
			return
		}
		var body struct{ Email, Role string }
		if err := jsonDecode(w, r, &body); err != nil || body.Email == "" || body.Role == "" {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
				"Body must be JSON {email, role}.", nil)
			return
		}
		m, err := store.AddMember(r.Context(), wsID, body.Email, body.Role)
		if err != nil {
			writeErr(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"member": m})
	})))

	// PATCH /v1/workspaces/{wsID}/members/{userID}: role change with guards.
	mux.Handle("PATCH /v1/workspaces/{wsID}/members/{userID}", auth.RequireCSRF(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callerID, ok := sessionUser(w, r)
		if !ok {
			return
		}
		wsID, target := r.PathValue("wsID"), r.PathValue("userID")
		role, err := store.WorkspaceRole(r.Context(), callerID, wsID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"You are not a member of this workspace.", nil)
			} else {
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Role lookup failed.", nil)
			}
			return
		}
		if !require(w, r, role, authz.ActionAdmin) {
			return
		}
		var body struct{ Role string }
		if err := jsonDecode(w, r, &body); err != nil || body.Role == "" {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
				"Body must be JSON {role}.", nil)
			return
		}
		var targetRole string
		if err := store.pool.QueryRow(r.Context(),
			`SELECT role FROM memberships WHERE workspace_id = $1 AND user_id = $2`,
			wsID, target).Scan(&targetRole); err != nil {
			writeErr(w, r, ErrNotFound)
			return
		}
		// Guard: an Admin cannot touch an Owner row (Owner guardrails).
		if authz.Role(targetRole) == authz.RoleOwner && role != authz.RoleOwner {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
				"Admins cannot change owner memberships.", nil)
			return
		}
		// Guard: only an Owner can grant the owner role (transfer-of-ownership lands later).
		if authz.Role(body.Role) == authz.RoleOwner && role != authz.RoleOwner {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
				"Only an owner can grant the owner role.", nil)
			return
		}
		if err := store.ChangeMemberRole(r.Context(), wsID, target, body.Role); err != nil {
			writeErr(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"user_id": target, "role": body.Role})
	})))

	// DELETE /v1/workspaces/{wsID}/members/{userID}: guards per the table.
	mux.Handle("DELETE /v1/workspaces/{wsID}/members/{userID}", auth.RequireCSRF(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callerID, ok := sessionUser(w, r)
		if !ok {
			return
		}
		wsID, target := r.PathValue("wsID"), r.PathValue("userID")
		role, err := store.WorkspaceRole(r.Context(), callerID, wsID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"You are not a member of this workspace.", nil)
			} else {
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Role lookup failed.", nil)
			}
			return
		}
		if !require(w, r, role, authz.ActionAdmin) {
			return
		}
		if role == authz.RoleAdmin && target == callerID {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
				"Admins cannot remove themselves; ask an owner.", nil)
			return
		}
		var targetRole string
		if err := store.pool.QueryRow(r.Context(),
			`SELECT role FROM memberships WHERE workspace_id = $1 AND user_id = $2`,
			wsID, target).Scan(&targetRole); err != nil {
			writeErr(w, r, ErrNotFound)
			return
		}
		if authz.Role(targetRole) == authz.RoleOwner && role != authz.RoleOwner {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
				"Admins cannot remove owner memberships.", nil)
			return
		}
		if err := store.RemoveMember(r.Context(), wsID, target); err != nil {
			writeErr(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"removed": target})
	})))

	// Projects: read for every member; write Owner/Admin.
	mux.HandleFunc("GET /v1/workspaces/{wsID}/projects", func(w http.ResponseWriter, r *http.Request) {
		role, ok := callerRole(w, r, r.PathValue("wsID"))
		if !ok || !require(w, r, role, authz.ActionAPIData) {
			return
		}
		projects, err := store.ListProjects(r.Context(), r.PathValue("wsID"))
		if err != nil {
			writeErr(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"projects": projects})
	})
	mux.Handle("POST /v1/workspaces/{wsID}/projects", auth.RequireCSRF(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessionUser(w, r)
		if !ok {
			return
		}
		wsID := r.PathValue("wsID")
		role, err := store.WorkspaceRole(r.Context(), userID, wsID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"You are not a member of this workspace.", nil)
			} else {
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Role lookup failed.", nil)
			}
			return
		}
		if !require(w, r, role, authz.ActionAdmin) {
			return
		}
		var body struct{ Name string }
		if err := jsonDecode(w, r, &body); err != nil || body.Name == "" {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
				"Body must be JSON {name}.", nil)
			return
		}
		pr, err := store.CreateProject(r.Context(), wsID, body.Name)
		if err != nil {
			writeErr(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"project": pr})
	})))

	// GET /v1/me/consent: the caller's ToS/privacy acceptance (plan 05-01 T3).
	mux.HandleFunc("GET /v1/me/consent", func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessionUser(w, r)
		if !ok {
			return
		}
		version, acceptedAt, accepted, err := store.TOSStatus(r.Context(), userID)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Consent lookup failed.", nil)
			return
		}
		resp := map[string]any{"accepted": accepted, "tos_version": version}
		if acceptedAt != nil {
			resp["accepted_at"] = acceptedAt.Format(time.RFC3339)
		}
		httpx.WriteJSON(w, r, http.StatusOK, resp)
	})

	// POST /v1/me/consent: record acceptance of the current TOSVersion. The
	// version comes from the server constant; the client cannot dictate it.
	mux.Handle("POST /v1/me/consent", auth.RequireCSRF(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessionUser(w, r)
		if !ok {
			return
		}
		if err := store.AcceptTOS(r.Context(), userID, TOSVersion); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Consent write failed.", nil)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"accepted": true, "tos_version": TOSVersion})
	})))
}

// jsonDecode is the single body decoder: strict, small, closed.
func jsonDecode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
