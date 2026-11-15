package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Minimal RS256 JWT verification against Google's JWKS: header kid -> cached
// key, signature, exp (with leeway), iss, aud, then the caller checks nonce.
// No third-party JWT dependency; stdlib only.

var (
	errBadToken = errors.New("id_token invalid")
	errExpired  = errors.New("id_token expired")
	errNonce    = errors.New("id_token nonce mismatch")
	errEmailNotVerified = errors.New("email_verified is false")
)

type IDClaims struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Nonce         string `json:"nonce"`
	Exp           int64  `json:"exp"`
	Aud           string `json:"aud"`
	Iss           string `json:"iss"`
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type jwksCache struct {
	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
	url     string
	client  *http.Client
}

func newJWKSCache(url string) *jwksCache {
	return &jwksCache{keys: map[string]*rsa.PublicKey{}, url: url, client: &http.Client{Timeout: 10 * time.Second}}
}

func (c *jwksCache) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.keys[kid] != nil && time.Since(c.fetched) < time.Hour {
		return c.keys[kid], nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jwks fetch: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var set struct {
		Keys []jwk `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&set); err != nil {
		return nil, fmt.Errorf("jwks decode: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		if k.Kty != "RSA" {
			continue
		}
		n, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		e, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	if len(keys) == 0 {
		return nil, errors.New("jwks empty")
	}
	c.keys = keys
	c.fetched = time.Now()
	if c.keys[kid] == nil {
		return nil, fmt.Errorf("jwks has no kid %q", kid)
	}
	return c.keys[kid], nil
}

// VerifyIDToken checks signature + exp + iss + aud, then returns the claims.
// The caller MUST also verify nonce (single-use binding to the login attempt).
func (c *jwksCache) VerifyIDToken(ctx context.Context, raw, clientID, issuer string, now time.Time) (IDClaims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return IDClaims{}, errBadToken
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	hb, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return IDClaims{}, errBadToken
	}
	if err := json.Unmarshal(hb, &hdr); err != nil || hdr.Alg != "RS256" {
		return IDClaims{}, errBadToken
	}
	key, err := c.key(ctx, hdr.Kid)
	if err != nil {
		return IDClaims{}, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return IDClaims{}, errBadToken
	}
	sum := []byte(parts[0] + "." + parts[1])
	h := sha256.Sum256(sum)
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, h[:], sig); err != nil {
		return IDClaims{}, errBadToken
	}
	cb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return IDClaims{}, errBadToken
	}
	var cl IDClaims
	if err := json.Unmarshal(cb, &cl); err != nil {
		return IDClaims{}, errBadToken
	}
	if cl.Exp != 0 && now.After(time.Unix(cl.Exp, 0).Add(30*time.Second)) {
		return IDClaims{}, errExpired
	}
	if cl.Iss != issuer {
		return IDClaims{}, fmt.Errorf("%w: iss %q", errBadToken, cl.Iss)
	}
	if cl.Aud != clientID {
		return IDClaims{}, fmt.Errorf("%w: aud %q", errBadToken, cl.Aud)
	}
	return cl, nil
}
