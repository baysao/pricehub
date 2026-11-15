// Package authz holds the five-role decision table and the server-side
// RequireRole middleware (PLANNING.md Auth Strategy; spec item 20). Deny by
// default: an unknown role or unknown action always denies.
package authz

import (
	"context"
	"net/http"

	"pricehub/core/internal/httpx"
)

type Role string

const (
	RoleOwner        Role = "owner"
	RoleAdmin        Role = "admin"
	RoleBillingAdmin Role = "billing_admin"
	RoleDeveloper    Role = "developer"
	RoleViewer       Role = "viewer"
)

type Action string

const (
	ActionBilling  Action = "billing"   // checkout, invoices, reconcile
	ActionAdmin    Action = "admin"     // staff routes, reconcile queue, feed health
	ActionSettings Action = "settings"  // workspace settings, members
	ActionAPIData  Action = "api_data"  // market-data plane reads
	ActionAuthed   Action = "authed"    // any authenticated session
)

// Allowed is the decision table. Server-side only; the client never supplies a role.
func Allowed(role Role, action Action) bool {
	switch action {
	case ActionAuthed:
		return role != ""
	case ActionAPIData:
		return role == RoleOwner || role == RoleAdmin || role == RoleBillingAdmin ||
			role == RoleDeveloper || role == RoleViewer
	case ActionSettings:
		return role == RoleOwner
	case ActionBilling:
		return role == RoleOwner || role == RoleBillingAdmin
	case ActionAdmin:
		return role == RoleOwner || role == RoleAdmin
	}
	return false // deny by default: unknown action
}

// RoleResolver returns the caller's role, or an error when unauthenticated.
// Resolvers are supplied by the plane that owns the role source (tenancy owns
// memberships; the admin plane uses any-admin semantics, reserved per OQ18).
type RoleResolver func(r *http.Request) (Role, error)

// RequireRole denies with the CONTRACT.md 403 forbidden envelope unless
// Allowed(role, action). Unauthenticated callers get 401 unauthenticated.
func RequireRole(resolve RoleResolver, action Action) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, err := resolve(r)
			if err != nil {
				httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
					"Missing, expired, or revoked session.", nil)
				return
			}
			if !Allowed(role, action) {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"Your role does not permit this action.", map[string]any{"required_action": string(action)})
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxRole{}, role)))
		})
	}
}

type ctxRole struct{}

// RoleFromCtx returns the role attached by RequireRole ("" outside it).
func RoleFromCtx(ctx context.Context) Role {
	role, _ := ctx.Value(ctxRole{}).(Role)
	return role
}

// Mount registers the wiring-proof route: a real admin-plane endpoint replaces
// it when the reconcile queue lands (03-03); it exists so the middleware is
// proven end to end behind an authenticated session.
func Mount(mux *http.ServeMux, resolve RoleResolver) {
	mux.Handle("GET /v1/admin/ping", RequireRole(resolve, ActionAdmin)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"pong": true, "role": string(RoleFromCtx(r.Context()))})
	})))
}
