package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func sha256Raw(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:]
}

var cryptoSHA = crypto.SHA256

// A mock issuer with its own RSA key serves /token (id_token) and /jwks so
// VerifyIDToken exercises real RS256 + JWKS code paths without network.
type mockIssuer struct {
	srv      *httptest.Server
	key      *rsa.PublicKey
	priv     *rsa.PrivateKey
	issuer   string
	nonce    string
	emailVer bool
}

func newMockIssuer(t *testing.T, nonce string, emailVerified bool) *mockIssuer {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	m := &mockIssuer{key: &priv.PublicKey, priv: priv, issuer: "https://accounts.google.com", nonce: nonce, emailVer: emailVerified}
	mux := http.NewServeMux()
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{
				"kty": "RSA", "kid": "test-key", "alg": "RS256",
				"n": base64.RawURLEncoding.EncodeToString(m.key.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(m.key.E)).Bytes()),
			}},
		})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.FormValue("code_verifier") == "" {
			t.Errorf("token exchange missing code_verifier (PKCE)")
		}
		now := time.Now().Unix()
		hdr := b64json(map[string]any{"alg": "RS256", "kid": "test-key"})
		cl := b64json(map[string]any{
			"iss": m.issuer, "aud": "test-client", "sub": "google-sub-123",
			"email": "dev@congty.vn", "email_verified": m.emailVer,
			"nonce": m.nonce, "exp": now + 300,
		})
		sig := signRS256(priv, hdr+"."+cl)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "at_test", "token_type": "Bearer", "id_token": hdr + "." + cl + "." + sig,
		})
	})
	m.srv = httptest.NewServer(mux)
	t.Cleanup(m.srv.Close)
	return m
}

func b64json(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}

func signRS256(priv *rsa.PrivateKey, payload string) string {
	h := sha256Raw(payload)
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, cryptoSHA, h)
	if err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(sig)
}

func TestVerifyIDToken(t *testing.T) {
	m := newMockIssuer(t, "nonce-abc", true)
	cache := newJWKSCache(m.srv.URL + "/jwks")
	now := time.Now()

	t.Run("happy path", func(t *testing.T) {
		raw := m.idToken("nonce-abc", now)
		cl, err := cache.VerifyIDToken(context.Background(), raw, "test-client", m.issuer, now)
		if err != nil {
			t.Fatalf("verify: %v", err)
		}
		if cl.Sub != "google-sub-123" || cl.Email != "dev@congty.vn" || !cl.EmailVerified {
			t.Errorf("claims wrong: %+v", cl)
		}
	})

	t.Run("tampered signature rejected", func(t *testing.T) {
		raw := m.idToken("nonce-abc", now)
		parts := strings.Split(raw, ".")
		sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
		sig[0] ^= 0xff
		tampered := parts[0] + "." + parts[1] + "." + base64.RawURLEncoding.EncodeToString(sig)
		if _, err := cache.VerifyIDToken(context.Background(), tampered, "test-client", m.issuer, now); err == nil {
			t.Fatal("tampered token accepted")
		}
	})

	t.Run("expired rejected", func(t *testing.T) {
		raw := m.idToken("nonce-abc", now.Add(-10*time.Minute))
		if _, err := cache.VerifyIDToken(context.Background(), raw, "test-client", m.issuer, now); err == nil {
			t.Fatal("expired token accepted")
		}
	})

	t.Run("wrong aud rejected", func(t *testing.T) {
		raw := m.idToken("nonce-abc", now)
		if _, err := cache.VerifyIDToken(context.Background(), raw, "other-client", m.issuer, now); err == nil {
			t.Fatal("wrong aud accepted")
		}
	})

	t.Run("wrong iss rejected", func(t *testing.T) {
		raw := m.idToken("nonce-abc", now)
		if _, err := cache.VerifyIDToken(context.Background(), raw, "test-client", "https://evil.example", now); err == nil {
			t.Fatal("wrong iss accepted")
		}
	})
}

func (m *mockIssuer) idToken(nonce string, now time.Time) string {
	hdr := b64json(map[string]any{"alg": "RS256", "kid": "test-key"})
	cl := b64json(map[string]any{
		"iss": m.issuer, "aud": "test-client", "sub": "google-sub-123",
		"email": "dev@congty.vn", "email_verified": m.emailVer,
		"nonce": nonce, "exp": now.Unix() + 300,
	})
	return hdr + "." + cl + "." + signRS256(m.priv, hdr+"."+cl)
}

// State cookie: signature + expiry are enforced by decodeState.
func TestOAuthStateCookie(t *testing.T) {
	f := &Flow{StateKey: []byte("0123456789abcdef0123456789abcdef"), Now: func() time.Time { return time.Unix(1000, 0) }}
	s := oauthState{State: "st", Nonce: "no", Verifier: "ve", Expires: 2000}
	enc := f.encodeState(s)
	got, err := f.decodeState(enc)
	if err != nil || got.State != "st" || got.Nonce != "no" || got.Verifier != "ve" {
		t.Fatalf("roundtrip failed: %v %+v", err, got)
	}
	if _, err := f.decodeState(enc[:len(enc)-4] + "AAAA"); err == nil {
		t.Error("tampered payload accepted")
	}
	f2 := &Flow{StateKey: []byte("different-key-0123456789abcd"), Now: f.Now}
	if _, err := f2.decodeState(enc); err == nil {
		t.Error("cross-key state accepted")
	}
	s.Expires = 500
	if _, err := f.decodeState(f.encodeState(s)); err == nil {
		t.Error("expired state accepted")
	}
}

// Login issues the signed state cookie and redirects with PKCE S256 params.
func TestLoginIssuesPKCE(t *testing.T) {
	f := &Flow{ClientID: "test-client", RedirectURL: "http://localhost:8080/v1/auth/callback",
		StateKey: []byte("0123456789abcdef0123456789abcdef"), Now: time.Now}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/auth/login", nil)
	f.Login(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("login: want 303, got %d", rec.Code)
	}
	var attempt *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == oauthCookie {
			attempt = c
		}
	}
	if attempt == nil {
		t.Fatal("no ph_oauth cookie")
	}
	st, err := f.decodeState(attempt.Value)
	if err != nil {
		t.Fatalf("cookie undecodable: %v", err)
	}
	u, _ := url.Parse(rec.Header().Get("Location"))
	q := u.Query()
	if q.Get("state") != st.State || q.Get("nonce") != st.Nonce || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		t.Errorf("PKCE/state/nonce params missing: %v", q)
	}
	if q.Get("scope") != "openid email profile" {
		t.Errorf("scopes wrong: %q", q.Get("scope"))
	}
}

// Callback rejection branches that need no database: a token whose nonce does
// not match the login attempt, and a token from the wrong issuer. Both must
// return the 403 unauthenticated envelope with the GENERIC message (no
// verification detail leaks to the client).
func TestCallbackRejections(t *testing.T) {
	m := newMockIssuer(t, "nonce-from-login", true)
	f := NewFlow("test-client", "secret", "http://localhost:8080/v1/auth/callback",
		"0123456789abcdef0123456789abcdef", nil, nil,
		Endpoints{AuthURL: m.srv.URL + "/auth", TokenURL: m.srv.URL + "/token", Issuer: m.issuer, JWKSURL: m.srv.URL + "/jwks"})

	rec := httptest.NewRecorder()
	f.Login(rec, httptest.NewRequest("GET", "/v1/auth/login", nil))
	var attempt *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == oauthCookie {
			attempt = c
		}
	}
	if attempt == nil {
		t.Fatal("no ph_oauth cookie")
	}
	st, _ := f.decodeState(attempt.Value)

	t.Run("nonce mismatch", func(t *testing.T) {
		m.nonce = "nonce-different"
		req := httptest.NewRequest("GET", "/v1/auth/callback?state="+urlQueryEscape(st.State)+"&code=abc", nil)
		req.AddCookie(&http.Cookie{Name: oauthCookie, Value: attempt.Value})
		rec := httptest.NewRecorder()
		f.Callback(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("want 403, got %d", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "verification failed: ") {
			t.Error("verification detail leaked to the client")
		}
	})

	t.Run("wrong issuer", func(t *testing.T) {
		m.nonce = st.Nonce
		f.EP.Issuer = "https://evil.example"
		req := httptest.NewRequest("GET", "/v1/auth/callback?state="+urlQueryEscape(st.State)+"&code=abc", nil)
		req.AddCookie(&http.Cookie{Name: oauthCookie, Value: attempt.Value})
		rec := httptest.NewRecorder()
		f.Callback(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("want 403, got %d", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "iss") {
			t.Error("issuer detail leaked to the client")
		}
	})
}
