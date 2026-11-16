// Package apikeys owns the Market Data plane credential: keys are minted once
// (the full secret is returned exactly once), stored as SHA-256 hashes, and
// resolved per request by keyid + constant-time compare. No plaintext secret
// is ever persisted or logged (CONTRACT.md section 1/11).
package apikeys

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const keyPrefixConstant = "ph_"

var (
	ErrNotFound     = errors.New("not found")
	ErrNoKey        = errors.New("missing or invalid key")
	ErrUnknownProj  = errors.New("project not found")
	ErrMalformedKey = errors.New("key malformed")
)

type KeyRecord struct {
	ID          string     `json:"id"`
	ProjectID   string     `json:"project_id"`
	WorkspaceID string     `json:"workspace_id"`
	KeyID       string     `json:"key_id"`
	Prefix      string     `json:"prefix"`
	Label       string     `json:"label"`
	Scope       string     `json:"scope"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
}

type KeyStore struct{ pool *pgxpool.Pool }

func NewKeyStore(pool *pgxpool.Pool) *KeyStore { return &KeyStore{pool: pool} }

func randB64(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func sha256hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// Mint returns the full key (shown once) and its parsed parts. The keyid must
// not contain '_' (base64url can emit it): Resolve splits keyid from secret on
// the first '_' and would otherwise lose part of the keyid (~12% of mints).
func mint() (full, keyid, secret string) {
	secret = randB64(32)
	for {
		keyid = randB64(6)
		if !strings.Contains(keyid, "_") {
			break
		}
	}
	return keyPrefixConstant + keyid + "_" + secret, keyid, secret
}

// Create mints + persists (hash only) and returns the full key exactly once.
func (s *KeyStore) Create(ctx context.Context, projectID, workspaceID, label string) (string, KeyRecord, error) {
	full, keyid, secret := mint()
	rec := KeyRecord{ProjectID: projectID, WorkspaceID: workspaceID, KeyID: keyid, Prefix: "ph_" + keyid, Label: label, Scope: "quotes:read"}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO api_keys (project_id, workspace_id, keyid, secret_hash, prefix, label)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`,
		projectID, workspaceID, keyid, sha256hex(secret), rec.Prefix, label).
		Scan(&rec.ID, &rec.CreatedAt)
	if err != nil {
		return "", KeyRecord{}, err
	}
	return full, rec, nil
}

// List returns the workspace's keys WITHOUT hash or secret.
func (s *KeyStore) List(ctx context.Context, wsID string) ([]KeyRecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, keyid, prefix, label, scope, created_at, last_used_at, revoked_at
		FROM api_keys WHERE workspace_id = $1 ORDER BY created_at DESC`, wsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KeyRecord
	for rows.Next() {
		var k KeyRecord
		if err := rows.Scan(&k.ID, &k.ProjectID, &k.KeyID, &k.Prefix, &k.Label, &k.Scope, &k.CreatedAt, &k.LastUsedAt, &k.RevokedAt); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// Revoke is workspace-scoped: ErrNotFound when the key is not in this workspace.
func (s *KeyStore) Revoke(ctx context.Context, keyID, wsID string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND workspace_id = $2 AND revoked_at IS NULL`,
		keyID, wsID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Resolve parses a full Bearer value, looks the keyid up, and compares hashes
// constant-time. Only active keys resolve; err is ErrNoKey on any failure.
func (s *KeyStore) Resolve(ctx context.Context, full string) (KeyRecord, error) {
	var rec KeyRecord
	if !strings.HasPrefix(full, keyPrefixConstant) {
		return rec, ErrNoKey
	}
	rest := strings.TrimPrefix(full, keyPrefixConstant)
	parts := strings.SplitN(rest, "_", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return rec, ErrMalformedKey
	}
	keyid, secret := parts[0], parts[1]
	var hash string
	err := s.pool.QueryRow(ctx, `
		SELECT id, project_id, workspace_id, secret_hash, prefix, label, scope, created_at, last_used_at
		FROM api_keys WHERE keyid = $1 AND revoked_at IS NULL`, keyid).
		Scan(&rec.ID, &rec.ProjectID, &rec.WorkspaceID, &hash, &rec.Prefix, &rec.Label, &rec.Scope, &rec.CreatedAt, &rec.LastUsedAt)
	if err == pgx.ErrNoRows {
		return rec, ErrNoKey
	}
	if err != nil {
		return rec, err
	}
	if subtle.ConstantTimeCompare([]byte(sha256hex(secret)), []byte(hash)) != 1 {
		return rec, ErrNoKey
	}
	return rec, nil
}

// TouchLastUsed updates the hot-path timestamp; errors are non-fatal to the request.
func (s *KeyStore) TouchLastUsed(ctx context.Context, keyID string) {
	_, _ = s.pool.Exec(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, keyID)
}

// RecordEvent writes a first-only funnel event (G3). kind: signup | first_api_call.
func (s *KeyStore) RecordEvent(ctx context.Context, wsID, kind string, keyID *string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO events (workspace_id, api_key_id, kind)
		VALUES ($1, $2, $3)
		ON CONFLICT (workspace_id, kind) DO NOTHING`, wsID, keyID, kind)
	return err
}

// HasEvent reports whether the workspace already recorded a kind (for tests).
func (s *KeyStore) HasEvent(ctx context.Context, wsID, kind string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM events WHERE workspace_id = $1 AND kind = $2)`,
		wsID, kind).Scan(&exists)
	return exists, err
}

// ProjectWorkspace resolves the owning workspace of a project; ErrUnknownProj
// when absent (the projects table belongs to the tenancy plane).
func (s *KeyStore) ProjectWorkspace(ctx context.Context, projectID string) (string, error) {
	var wsID string
	err := s.pool.QueryRow(ctx,
		`SELECT workspace_id FROM projects WHERE id = $1`, projectID).Scan(&wsID)
	if err == pgx.ErrNoRows {
		return "", ErrUnknownProj
	}
	return wsID, err
}

