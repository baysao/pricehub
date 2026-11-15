// Package httpx owns the one response envelope (CONTRACT.md sections 1-3) and
// the request-id middleware. Every handler writes through this package; there
// is no second response-formatting path.
package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"
)

type Meta struct {
	GeneratedAt string `json:"generated_at"`
	RequestID   string `json:"request_id"`
}

type Error struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type Envelope struct {
	Data   any     `json:"data"`
	Errors []Error `json:"errors"`
	Meta   Meta    `json:"meta"`
}

// Code vocabulary (CONTRACT.md section 3).
const (
	CodeUnauthenticated = "unauthenticated"
	CodeForbidden       = "forbidden"
	CodeNotFound        = "not_found"
	CodeInvalidParam    = "invalid_parameter"
	CodeValidation      = "validation_failed"
	CodeInternal        = "internal"
)

type ctxKey int

const requestIDKey ctxKey = 0

// RequestID middleware: echoes X-Request-ID or mints req_<hex>. The id is in
// every envelope's meta and in logs.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			var b [8]byte
			_, _ = rand.Read(b[:])
			id = "req_" + hex.EncodeToString(b[:])
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	if id == "" {
		return "req_unknown"
	}
	return id
}

func meta(r *http.Request) Meta {
	return Meta{GeneratedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000Z07:00"), RequestID: RequestIDFrom(r.Context())}
}

// WriteJSON emits a success envelope.
func WriteJSON(w http.ResponseWriter, r *http.Request, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{Data: data, Errors: []Error{}, Meta: meta(r)})
}

// WriteError emits a failure envelope; code is from the section 3 vocabulary.
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string, details map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{Data: nil, Errors: []Error{{Code: code, Message: message, Details: details}}, Meta: meta(r)})
}
