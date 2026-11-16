package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"github.com/jackc/pgx/v5/pgxpool"

	"pricehub/core/internal/httpx"
)

// Endpoints are parameterized so tests can run a mock issuer; GoogleDefaults()
// is what production uses.
type Endpoints struct {
	AuthURL   string
	TokenURL  string
	Issuer    string
	JWKSURL   string
	UserAgent string
}

func GoogleDefaults() Endpoints {
	return Endpoints{
		AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL: "https://oauth2.googleapis.com/token",
		Issuer:   "https://accounts.google.com",
		JWKSURL:  "https://www.googleapis.com/oauth2/v3/certs",
	}
}

// Flow carries the login wiring; construct with NewFlow. Provision, when set,
// runs after user upsert on a fresh signup (CUJ1: default workspace + Owner
// membership + first project) — it is owned by the tenancy plane, injected as
// a func so auth does not import tenancy.
type Flow struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	StateKey     []byte
	Store        *SessionStore
	Pool         *pgxpool.Pool
	EP           Endpoints
	JWKS         *jwksCache
	Now          func() time.Time
	Provision    func(ctx context.Context, userID, email string) error
}

func NewFlow(clientID, clientSecret, redirectURL, stateKey string, store *SessionStore, pool *pgxpool.Pool, ep Endpoints) *Flow {
	return &Flow{
		ClientID: clientID, ClientSecret: clientSecret, RedirectURL: redirectURL,
		StateKey: []byte(stateKey), Store: store, Pool: pool, EP: ep,
		JWKS: newJWKSCache(ep.JWKSURL), Now: time.Now,
	}
}

// oauthState is the signed login-attempt cookie: state, nonce, PKCE verifier.
type oauthState struct {
	State    string `json:"state"`
	Nonce    string `json:"nonce"`
	Verifier string `json:"verifier"`
	Expires  int64  `json:"expires"`
}

func (f *Flow) sign(b []byte) []byte {
	m := hmac.New(sha256.New, f.StateKey)
	m.Write(b)
	return m.Sum(nil)
}

func (f *Flow) encodeState(s oauthState) string {
	raw, _ := json.Marshal(s)
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := base64.RawURLEncoding.EncodeToString(f.sign([]byte(payload)))
	return payload + "." + mac
}

func (f *Flow) decodeState(v string) (oauthState, error) {
	var s oauthState
	parts := strings.Split(v, ".")
	if len(parts) != 2 {
		return s, errors.New("oauth state malformed")
	}
	if !hmac.Equal(f.sign([]byte(parts[0])), mustB64(parts[1])) {
		return s, errors.New("oauth state bad signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return s, err
	}
	if f.Now().Unix() > s.Expires {
		return s, errors.New("oauth state expired")
	}
	return s, nil
}

func mustB64(s string) []byte {
	b, _ := base64.RawURLEncoding.DecodeString(s)
	return b
}

// Login starts the flow: signed state cookie, then 303 to Google with PKCE S256.
// Auth endpoints redirect rather than return envelopes: they are browser navigations.
func (f *Flow) Login(w http.ResponseWriter, r *http.Request) {
	state := randToken(16)
	nonce := randToken(16)
	verifier := randToken(48)
	expires := f.Now().Add(10 * time.Minute).Unix()
	http.SetCookie(w, &http.Cookie{
		Name: oauthCookie, Value: f.encodeState(oauthState{state, nonce, verifier, expires}),
		Path: "/v1/auth/", MaxAge: 600, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	challenge := b64sha(verifier)
	q := fmt.Sprintf(
		"response_type=code&client_id=%s&redirect_uri=%s&scope=%s&state=%s&nonce=%s&code_challenge=%s&code_challenge_method=S256&access_type=online",
		urlEscape(f.ClientID), urlEscape(f.RedirectURL), urlEscape("openid email profile"),
		urlEscape(state), urlEscape(nonce), urlEscape(challenge))
	http.Redirect(w, r, f.EP.AuthURL+"?"+q, http.StatusSeeOther)
}

// Callback completes the flow: state check, PKCE exchange, ID-token verification
// (signature, exp, iss, aud, nonce), email_verified required, user upsert keyed
// by google_sub, session created server-side.
func (f *Flow) Callback(w http.ResponseWriter, r *http.Request) {
	if e := r.URL.Query().Get("error"); e != "" {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam, "OAuth provider returned an error: "+e, nil)
		return
	}
	sc, err := r.Cookie(oauthCookie)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam, "Missing login attempt cookie. Start again at /v1/auth/login.", nil)
		return
	}
	st, err := f.decodeState(sc.Value)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam, "Login attempt cookie invalid or expired. Start again at /v1/auth/login.", nil)
		return
	}
	if !hmac.Equal([]byte(r.URL.Query().Get("state")), []byte(st.State)) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam, "OAuth state mismatch.", nil)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam, "Missing authorization code.", nil)
		return
	}
	ctx := r.Context()
	ocfg := &oauth2.Config{
		ClientID: f.ClientID, ClientSecret: f.ClientSecret, RedirectURL: f.RedirectURL,
		Endpoint: oauth2.Endpoint{AuthURL: f.EP.AuthURL, TokenURL: f.EP.TokenURL},
	}
	tok, err := ocfg.Exchange(ctx, code, oauth2.SetAuthURLParam("code_verifier", st.Verifier))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam, "Token exchange failed.", nil)
		return
	}
	rawID, _ := tok.Extra("id_token").(string)
	if rawID == "" {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam, "Provider returned no id_token.", nil)
		return
	}
	claims, err := f.JWKS.VerifyIDToken(ctx, rawID, f.ClientID, f.EP.Issuer, f.Now())
	if err != nil {
		// Generic message on purpose: the upstream reason (iss/aud/exp specifics)
		// is a verification oracle for a probing attacker. It goes to logs, not the client.
		slog.Warn("id_token verification failed", "err", err.Error(), "request_id", httpx.RequestIDFrom(ctx))
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeUnauthenticated, "ID token verification failed.", nil)
		return
	}
	if !hmac.Equal([]byte(claims.Nonce), []byte(st.Nonce)) {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeUnauthenticated, "ID token nonce mismatch.", nil)
		return
	}
	if !claims.EmailVerified {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeUnauthenticated, errEmailNotVerified.Error(), nil)
		return
	}
	userID, err := upsertUser(ctx, f.Pool, claims.Sub, claims.Email, true)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Could not persist user.", nil)
		return
	}
	if f.Provision != nil {
		if err := f.Provision(ctx, userID, claims.Email); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Could not provision the default workspace.", nil)
			return
		}
	}
	sid, csrf, err := f.Store.Create(ctx, userID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Could not create session.", nil)
		return
	}
	SetSessionCookie(w, sid, f.Store.TTL())
	SetCSRFCookie(w, csrf, f.Store.TTL())
	ClearOAuthCookie(w)
	// Session fixation: a fresh opaque id is minted per login; no pre-auth session
	// exists to fixate, and the row is created only after full verification.
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout revokes server-side; later requests 401 per CONTRACT.md.
func (f *Flow) Logout(w http.ResponseWriter, r *http.Request) {
	sess, err := f.Store.FromRequest(r.Context(), r)
	if err == nil {
		_ = f.Store.Revoke(r.Context(), sess.ID)
	}
	ClearSessionCookie(w)
	ClearCSRFCookie(w)
	httpx.WriteJSON(w, r, http.StatusOK, map[string]string{"status": "logged_out"})
}

// Me returns the session identity (envelope).
func (f *Flow) Me(w http.ResponseWriter, r *http.Request) {
	sess, err := f.Store.FromRequest(r.Context(), r)
	if err != nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated, "Missing, expired, or revoked session.", nil)
		return
	}
	// Roles are per-workspace since 02-02 (memberships table): /v1/me returns the
	// identity without a role; clients read roles per workspace via /v1/workspaces.
	var email string
	err = f.Pool.QueryRow(r.Context(),
		`SELECT email FROM users WHERE id = $1`, sess.UserID).Scan(&email)
	if err != nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated, "Session user no longer exists.", nil)
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, map[string]any{
		"user_id": sess.UserID, "email": email,
		"csrf_token": sess.CSRFToken, "expires_at": sess.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

// Mount registers the /v1/auth routes. Production passes GoogleDefaults().
// Logout is CSRF-wrapped: it is a state-changing route (SEC-007/DEBT-007).
func Mount(mux *http.ServeMux, clientID, clientSecret, redirectURL, stateKey string, store *SessionStore, pool *pgxpool.Pool, ep Endpoints, provision func(ctx context.Context, userID, email string) error) {
	f := NewFlow(clientID, clientSecret, redirectURL, stateKey, store, pool, ep)
	f.Provision = provision
	mux.HandleFunc("GET /v1/auth/login", f.Login)
	mux.HandleFunc("GET /v1/auth/callback", f.Callback)
	mux.Handle("POST /v1/auth/logout", RequireCSRF(store)(http.HandlerFunc(f.Logout)))
	mux.HandleFunc("GET /v1/me", f.Me)
}

// upsertUser keys the account by google_sub; an email change never re-keys it.
func upsertUser(ctx context.Context, pool *pgxpool.Pool, sub, email string, verified bool) (string, error) {
	var id string
	err := pool.QueryRow(ctx, `
		INSERT INTO users (google_sub, email, email_verified, last_login_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (google_sub) DO UPDATE
		  SET email = $2, email_verified = $3, last_login_at = now()
		RETURNING id`, sub, email, verified).Scan(&id)
	return id, err
}

func b64sha(s string) string {
	sum := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func urlEscape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
