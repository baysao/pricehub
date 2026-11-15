package auth

import (
	"crypto/subtle"
	"net/http"

	"pricehub/core/internal/httpx"
)

// CSRF: the per-session token sits in a JS-readable cookie and must be echoed
// in the X-CSRF-Token header on every state-changing request. Comparison is
// against the server-side session row, constant-time.
func RequireCSRF(store *SessionStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sess, err := store.FromRequest(r.Context(), r)
			if err != nil {
				httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
					"Missing, expired, or revoked session.", nil)
				return
			}
			header := r.Header.Get("X-CSRF-Token")
			if header == "" {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"Missing X-CSRF-Token header for a state-changing request.", nil)
				return
			}
			if subtle.ConstantTimeCompare([]byte(header), []byte(sess.CSRFToken)) != 1 {
				httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
					"CSRF token does not match the session.", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
