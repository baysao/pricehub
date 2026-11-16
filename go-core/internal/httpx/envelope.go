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
	"strconv"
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

// WriteEnvelope emits a 200 partial-success envelope (CONTRACT.md section 4):
// served items in data, per-item failures in errors, never a plain error body.
func WriteEnvelope(w http.ResponseWriter, r *http.Request, data any, errs []Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(Envelope{Data: data, Errors: errs, Meta: meta(r)})
}

// PageMeta is the section 8 list meta: next_cursor null on the last page.
type PageMeta struct {
	Meta
	NextCursor *string `json:"next_cursor"`
}

type pageEnvelope struct {
	Data   any      `json:"data"`
	Errors []Error  `json:"errors"`
	Meta   PageMeta `json:"meta"`
}

// WriteJSONPage emits a list envelope carrying meta.next_cursor (section 8).
func WriteJSONPage(w http.ResponseWriter, r *http.Request, status int, data any, nextCursor *string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(pageEnvelope{Data: data, Errors: []Error{}, Meta: PageMeta{Meta: meta(r), NextCursor: nextCursor}})
}

// PageRequest parses ?cursor + ?limit for section 8 lists, clamping limit to
// [1, cap] (server-clamped, never errored unless above the hard cap) and
// rejecting non-numeric or out-of-cap limits with 400 invalid_parameter.
func PageRequest(w http.ResponseWriter, r *http.Request, def, cap int) (cursor string, limit int, ok bool) {
	q := r.URL.Query()
	cursor = q.Get("cursor")
	limit = def
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n <= 0 {
			WriteError(w, r, http.StatusBadRequest, CodeInvalidParam, "limit must be a positive integer.", map[string]any{"limit": s})
			return "", 0, false
		}
		if n > cap {
			WriteError(w, r, http.StatusBadRequest, CodeInvalidParam, "limit above the page-size cap.", map[string]any{"limit": s, "cap": cap})
			return "", 0, false
		}
		limit = n
	}
	return cursor, limit, true
}
