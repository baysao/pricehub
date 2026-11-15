package authz

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"pricehub/core/internal/httpx"
)

// Decision-table coverage: every role x action group, plus deny-by-default.
func TestAllowedDecisionTable(t *testing.T) {
	cases := []struct {
		role   Role
		action Action
		want   bool
	}{
		{RoleOwner, ActionBilling, true},
		{RoleBillingAdmin, ActionBilling, true},
		{RoleAdmin, ActionBilling, false},
		{RoleDeveloper, ActionBilling, false},
		{RoleViewer, ActionBilling, false},
		{RoleOwner, ActionAdmin, true},
		{RoleAdmin, ActionAdmin, true},
		{RoleBillingAdmin, ActionAdmin, false},
		{RoleOwner, ActionSettings, true},
		{RoleAdmin, ActionSettings, false},
		{RoleDeveloper, ActionSettings, false},
		{RoleOwner, ActionAPIData, true},
		{RoleDeveloper, ActionAPIData, true},
		{RoleViewer, ActionAPIData, true},
		{RoleBillingAdmin, ActionAPIData, true},
		{RoleViewer, ActionAuthed, true},
		{RoleOwner, ActionAuthed, true},
	}
	for _, c := range cases {
		if got := Allowed(c.role, c.action); got != c.want {
			t.Errorf("Allowed(%q, %q) = %v, want %v", c.role, c.action, got, c.want)
		}
	}
	// Deny by default: unknown role, unknown action, empty role.
	if Allowed(Role("superuser"), ActionAdmin) {
		t.Error("unknown role must deny")
	}
	if Allowed(RoleOwner, Action("everything")) {
		t.Error("unknown action must deny")
	}
	if Allowed(Role(""), ActionAuthed) {
		t.Error("empty role must deny authed")
	}
}

// Billing vs admin separation (PLANNING.md: billing vs API-key permission separation).
func TestPermissionSeparation(t *testing.T) {
	if Allowed(RoleBillingAdmin, ActionAdmin) {
		t.Error("billing_admin must not reach admin plane")
	}
	if Allowed(RoleAdmin, ActionBilling) {
		t.Error("admin must not reach billing plane")
	}
}

// The middleware denies through the CONTRACT.md envelope: 401 unauthenticated
// when unresolvable, 403 forbidden with the required_action detail when denied,
// 200 with the role attached when allowed.
func TestRequireRoleMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"role": string(RoleFromCtx(r.Context()))})
	})
	resolver := func(r *http.Request) (Role, error) {
		if r.Header.Get("X-Test-Role") == "" {
			return "", errors.New("no session")
		}
		return Role(r.Header.Get("X-Test-Role")), nil
	}
	handler := httpx.RequestID(RequireRole(resolver, ActionAdmin)(next))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/v1/admin/ping", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("no role: want 401, got %d", rec.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["data"] != nil {
		t.Error("401 envelope must have null data")
	}

	rec = httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/admin/ping", nil)
	req.Header.Set("X-Test-Role", "developer")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("developer on admin: want 403, got %d", rec.Code)
	}
	var env struct {
		Errors []struct{ Code string } `json:"errors"`
		Meta   struct {
			RequestID string `json:"request_id"`
		} `json:"meta"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	if len(env.Errors) != 1 || env.Errors[0].Code != "forbidden" {
		t.Errorf("403 envelope must carry forbidden code, got %+v", env.Errors)
	}
	if env.Meta.RequestID == "" {
		t.Error("403 envelope must carry request_id")
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/v1/admin/ping", nil)
	req.Header.Set("X-Test-Role", "admin")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("admin on admin: want 200, got %d", rec.Code)
	}
}

// Mount registers the wiring-proof route behind the resolver: covered here
// with a test resolver (the DB-backed resolvers live in the tenancy package).
func TestMountAdminPing(t *testing.T) {
	resolver := func(r *http.Request) (Role, error) {
		if r.Header.Get("X-Test-Role") == "" {
			return "", errors.New("no session")
		}
		return Role(r.Header.Get("X-Test-Role")), nil
	}
	mux := http.NewServeMux()
	Mount(mux, resolver)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/admin/ping", nil)
	req.Header.Set("X-Test-Role", "owner")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner ping: want 200, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	data, _ := body["data"].(map[string]any)
	if data == nil || data["pong"] != true {
		t.Errorf("ping body wrong: %s", rec.Body.String())
	}
}
