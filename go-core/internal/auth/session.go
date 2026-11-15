// Package auth implements the dashboard identity plane (PLANNING.md Auth
// Strategy): Google OIDC login, revocable Postgres sessions, CSRF. Sessions
// are server-side truth: the cookie carries an opaque id only.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const sessionCookie = "ph_session"
const oauthCookie = "ph_oauth"
const csrfCookie = "ph_csrf"

type Session struct {
	ID        string
	UserID    string
	CSRFToken string
	ExpiresAt time.Time
}

type SessionStore struct {
	pool *pgxpool.Pool
	ttl  time.Duration
}

func NewSessionStore(pool *pgxpool.Pool, ttl time.Duration) *SessionStore {
	return &SessionStore{pool: pool, ttl: ttl}
}

// randToken returns a URL-safe random string with n bytes of entropy.
func randToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error()) // unreachable in practice
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func (s *SessionStore) TTL() time.Duration { return s.ttl }

// Create inserts a session for user and returns (session id, csrf token).
func (s *SessionStore) Create(ctx context.Context, userID string) (string, string, error) {
	id := randToken(32)
	csrf := randToken(32)
	exp := time.Now().Add(s.ttl)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (id, user_id, csrf_token, expires_at) VALUES ($1, $2, $3, $4)`,
		id, userID, csrf, exp)
	if err != nil {
		return "", "", err
	}
	return id, csrf, nil
}

// Get returns the session only when it exists, is unexpired, and unrevoked.
func (s *SessionStore) Get(ctx context.Context, id string) (Session, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT id, user_id, csrf_token, expires_at FROM sessions
		 WHERE id = $1 AND revoked_at IS NULL AND expires_at > now()`, id)
	var sess Session
	err := row.Scan(&sess.ID, &sess.UserID, &sess.CSRFToken, &sess.ExpiresAt)
	if err == pgx.ErrNoRows {
		return Session{}, ErrNoSession
	}
	return sess, err
}

// Revoke revokes server-side: later Gets fail (CONTRACT.md 401 unauthenticated).
func (s *SessionStore) Revoke(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE id = $1`, id)
	return err
}

// PurgeExpired deletes expired rows; callers may run it on an interval.
func (s *SessionStore) PurgeExpired(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ErrNoSession is returned by Get when the session is absent, expired, or revoked.
var ErrNoSession = pgx.ErrNoRows

// FromRequest resolves the session from the cookie; ErrNoSession when absent/invalid.
func (s *SessionStore) FromRequest(ctx context.Context, r *http.Request) (Session, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return Session{}, ErrNoSession
	}
	return s.Get(ctx, c.Value)
}

// SetSessionCookie writes the opaque session id. Host-only (no Domain), Secure,
// HttpOnly, SameSite=Lax per PLANNING.md Auth Strategy.
func SetSessionCookie(w http.ResponseWriter, id string, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: id, Path: "/",
		MaxAge: int(ttl.Seconds()), Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

// SetCSRFCookie writes the per-session CSRF token in a JS-readable cookie
// (double-submit companion to the X-CSRF-Token header).
func SetCSRFCookie(w http.ResponseWriter, token string, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: token, Path: "/",
		MaxAge: int(ttl.Seconds()), Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

func ClearOAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: oauthCookie, Value: "", Path: "/v1/auth/", MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func ClearCSRFCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: "", Path: "/", MaxAge: -1,
		Secure: true, SameSite: http.SameSiteLaxMode,
	})
}
