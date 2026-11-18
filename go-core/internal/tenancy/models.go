// Package tenancy owns workspaces, memberships, and projects: the isolation
// boundary every later module keys on. Every query is workspace-scoped.
package tenancy

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/authz"
	"pricehub/core/internal/sqlcompat"
)

var (
	ErrUnknownMemberEmail = errors.New("no user with that email")
	ErrLastOwner          = errors.New("cannot demote or remove the sole owner")
	ErrOwnerProtected     = errors.New("admins cannot change owner memberships")
	ErrDuplicateProject   = errors.New("project name already exists in this workspace")
	ErrNotFound           = errors.New("not found")
)

type Workspace struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"created_at"`
	Role      authz.Role `json:"role"`
}

type Member struct {
	UserID    string     `json:"user_id"`
	Email     string     `json:"email"`
	Role      authz.Role `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
}

type Project struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type TenantStore struct{ pool *pgxpool.Pool }

func NewTenantStore(pool *pgxpool.Pool) *TenantStore { return &TenantStore{pool: pool} }

// ProvisionSignup creates the default workspace + Owner membership + default
// project for a fresh user, in one transaction. Idempotent: a user who already
// has a membership (re-login) returns created=false untouched.
func (s *TenantStore) ProvisionSignup(ctx context.Context, userID, email string) (Workspace, Project, bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM memberships WHERE user_id = $1)`, userID).Scan(&exists)
	if err != nil {
		return Workspace{}, Project{}, false, err
	}
	if exists {
		return Workspace{}, Project{}, false, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Workspace{}, Project{}, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	wsName := emailLocalPart(email) + "'s workspace"
	var ws Workspace
	err = tx.QueryRow(ctx,
		`INSERT INTO workspaces (name, created_by) VALUES ($1, $2) RETURNING id, name, created_at`,
		wsName, userID).Scan(&ws.ID, &ws.Name, &ws.CreatedAt)
	if err != nil {
		return Workspace{}, Project{}, false, err
	}
	if _, err = tx.Exec(ctx,
		`INSERT INTO memberships (workspace_id, user_id, role) VALUES ($1, $2, 'owner')`,
		ws.ID, userID); err != nil {
		return Workspace{}, Project{}, false, err
	}
	var pr Project
	err = tx.QueryRow(ctx,
		`INSERT INTO projects (workspace_id, name) VALUES ($1, 'default') RETURNING id, name, created_at`,
		ws.ID).Scan(&pr.ID, &pr.Name, &pr.CreatedAt)
	if err != nil {
		return Workspace{}, Project{}, false, err
	}
	// G3 funnel: the signup event is atomic with provisioning (first-only per
	// workspace; the events table is shared funnel infra written by tenancy for
	// signup and by the key plane for first_api_call).
	if _, err = tx.Exec(ctx,
		`INSERT INTO events (workspace_id, kind) VALUES ($1, 'signup')
		 ON CONFLICT (workspace_id, kind) DO NOTHING`, ws.ID); err != nil {
		return Workspace{}, Project{}, false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Workspace{}, Project{}, false, err
	}
	ws.Role = authz.RoleOwner
	return ws, pr, true, nil
}

func emailLocalPart(email string) string {
	if i := strings.IndexByte(email, '@'); i > 0 {
		return email[:i]
	}
	return email
}

// ListWorkspaces returns the caller's workspaces with their role in each.
func (s *TenantStore) ListWorkspaces(ctx context.Context, userID string) ([]Workspace, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT w.id, w.name, w.created_at, m.role
		FROM workspaces w JOIN memberships m ON m.workspace_id = w.id
		WHERE m.user_id = $1 ORDER BY w.created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Workspace
	for rows.Next() {
		var w Workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.CreatedAt, &w.Role); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// WorkspaceRole resolves the caller's role in one workspace ("", ErrNotFound
// when no membership).
func (s *TenantStore) WorkspaceRole(ctx context.Context, userID, workspaceID string) (authz.Role, error) {
	var role string
	err := s.pool.QueryRow(ctx,
		`SELECT role FROM memberships WHERE workspace_id = $1 AND user_id = $2`,
		workspaceID, userID).Scan(&role)
	if err == pgx.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return authz.Role(role), nil
}

// AnyAdminRole reports whether the user holds admin or owner in ANY workspace.
// Retained for compatibility; new code should prefer IsOperatorStaff.
func (s *TenantStore) AnyAdminRole(ctx context.Context, userID string) (authz.Role, error) {
	var role string
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE((SELECT role FROM memberships
		                 WHERE user_id = $1 AND role IN ('admin', 'owner') LIMIT 1), '')`,
		userID).Scan(&role)
	if err != nil {
		return "", err
	}
	return authz.Role(role), nil
}

// IsOperatorStaff reports whether userID is an operator staff member (OQ18).
// Staff are identified outside workspace memberships, so a workspace Owner is
// NOT automatically an operator. Seeded via env (OPERATOR_STAFF_EMAILS) or
// admin bootstrap.
func (s *TenantStore) IsOperatorStaff(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM operator_staff WHERE user_id = $1)`, userID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *TenantStore) ListMembers(ctx context.Context, wsID string) ([]Member, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.email, m.role, m.created_at
		FROM memberships m JOIN users u ON u.id = m.user_id
		WHERE m.workspace_id = $1 ORDER BY m.created_at`, wsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.UserID, &m.Email, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func validRole(r string) bool {
	switch authz.Role(r) {
	case authz.RoleOwner, authz.RoleAdmin, authz.RoleBillingAdmin, authz.RoleDeveloper, authz.RoleViewer:
		return true
	}
	return false
}

// AddMember attaches an existing user (by email) to a workspace with a role.
// No rows inserted means the email belongs to nobody: ErrUnknownMemberEmail.
func (s *TenantStore) AddMember(ctx context.Context, wsID, email, role string) (Member, error) {
	if !validRole(role) || authz.Role(role) == authz.RoleOwner {
		return Member{}, ErrOwnerProtected // owners are created by provisioning only
	}
	var m Member
	err := s.pool.QueryRow(ctx, `
		WITH u AS (SELECT id, email FROM users WHERE lower(email) = lower($2))
		INSERT INTO memberships (workspace_id, user_id, role)
		SELECT $1, u.id, $3 FROM u
		RETURNING user_id,
		          (SELECT email FROM users WHERE id = memberships.user_id),
		          role, created_at`,
		wsID, email, role).Scan(&m.UserID, &m.Email, &m.Role, &m.CreatedAt)
	if err == pgx.ErrNoRows {
		return Member{}, ErrUnknownMemberEmail
	}
	return m, err
}

// ChangeMemberRole moves a member to a new role with the last-owner guard.
func (s *TenantStore) ChangeMemberRole(ctx context.Context, wsID, targetUserID, newRole string) error {
	if !validRole(newRole) {
		return ErrOwnerProtected
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var current string
	err = tx.QueryRow(ctx,
		`SELECT role FROM memberships WHERE workspace_id = $1 AND user_id = $2`,
		wsID, targetUserID).Scan(&current)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if authz.Role(current) == authz.RoleOwner && authz.Role(newRole) != authz.RoleOwner {
		// Lock the owner rows for the workspace so two concurrent demotions or a
		// concurrent demote+remove cannot orphan the workspace (SEC-012 fix).
		if _, err := tx.Exec(ctx,
			`SELECT id FROM memberships WHERE workspace_id = $1 AND role = 'owner'`+sqlcompat.ForUpdate,
			wsID); err != nil {
			return err
		}
		var owners int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM memberships WHERE workspace_id = $1 AND role = 'owner'`,
			wsID).Scan(&owners); err != nil {
			return err
		}
		if owners <= 1 {
			return ErrLastOwner
		}
	}
	if _, err = tx.Exec(ctx,
		`UPDATE memberships SET role = $3 WHERE workspace_id = $1 AND user_id = $2`,
		wsID, targetUserID, newRole); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RemoveMember deletes a membership with the last-owner guard.
func (s *TenantStore) RemoveMember(ctx context.Context, wsID, targetUserID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var current string
	err = tx.QueryRow(ctx,
		`SELECT role FROM memberships WHERE workspace_id = $1 AND user_id = $2`,
		wsID, targetUserID).Scan(&current)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if authz.Role(current) == authz.RoleOwner {
		if _, err := tx.Exec(ctx,
			`SELECT id FROM memberships WHERE workspace_id = $1 AND role = 'owner'`+sqlcompat.ForUpdate,
			wsID); err != nil {
			return err
		}
		var owners int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM memberships WHERE workspace_id = $1 AND role = 'owner'`,
			wsID).Scan(&owners); err != nil {
			return err
		}
		if owners <= 1 {
			return ErrLastOwner
		}
	}
	if _, err = tx.Exec(ctx,
		`DELETE FROM memberships WHERE workspace_id = $1 AND user_id = $2`,
		wsID, targetUserID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *TenantStore) CreateProject(ctx context.Context, wsID, name string) (Project, error) {
	var pr Project
	err := s.pool.QueryRow(ctx,
		`INSERT INTO projects (workspace_id, name) VALUES ($1, $2) RETURNING id, name, created_at`,
		wsID, strings.TrimSpace(name)).Scan(&pr.ID, &pr.Name, &pr.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "23505") {
			return Project{}, ErrDuplicateProject
		}
		return Project{}, err
	}
	return pr, nil
}

func (s *TenantStore) ListProjects(ctx context.Context, wsID string) ([]Project, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, created_at FROM projects WHERE workspace_id = $1 ORDER BY created_at`, wsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var pr Project
		if err := rows.Scan(&pr.ID, &pr.Name, &pr.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, pr)
	}
	return out, rows.Err()
}
