package httpx

import "net/http"

// Error codes from CONTRACT.md section 3. The six constants above (envelope.go)
// are part of this same vocabulary; the seven below complete it.
const (
	CodeEntitlementMissing = "entitlement_missing"
	CodeEntitlementExpired = "entitlement_expired"
	CodeRateLimited        = "rate_limited"
	CodeSymbolNotFound     = "symbol_not_found"
	CodeFeedUnavailable    = "feed_unavailable"
	CodeConflict           = "conflict"
	CodeSlowConsumer       = "slow_consumer"
)

// codeTable is the one place a section-3 code becomes an HTTP status, a stable
// English message and the section-3 retryable flag. Call sites never pass a
// status (GRAFT 3): WriteCode looks it up, so a code can never be written
// under the wrong status.
var codeTable = map[string]struct {
	status    int
	message   string
	retryable bool
}{
	CodeUnauthenticated:    {http.StatusUnauthorized, "Missing, malformed, or revoked credential.", false},
	CodeForbidden:          {http.StatusForbidden, "Authenticated but not permitted.", false},
	CodeEntitlementMissing: {http.StatusForbidden, "No entitlement for this feed.", false},
	CodeEntitlementExpired: {http.StatusForbidden, "Entitlement expired.", false},
	CodeRateLimited:        {http.StatusTooManyRequests, "Rate limit exceeded for this plan.", true},
	CodeInvalidParam:       {http.StatusBadRequest, "Malformed parameter.", false},
	CodeSymbolNotFound:     {http.StatusNotFound, "Symbol not found for this feed.", false},
	CodeFeedUnavailable:    {http.StatusNotFound, "Feed exists but is unavailable.", true},
	CodeNotFound:           {http.StatusNotFound, "Resource does not exist.", false},
	CodeConflict:           {http.StatusConflict, "Idempotent replay with a different payload, or a state conflict.", false},
	CodeValidation:         {http.StatusBadRequest, "Cross-field validation failed.", false},
	CodeInternal:           {http.StatusInternalServerError, "Internal server error.", true},
	// Slow consumer is stream-lane only (section 3): a stream closure, never an
	// HTTP status.
	CodeSlowConsumer: {0, "Stream closed: consumer too slow.", false},
}

// WriteCode writes the failure envelope for one section-3 code. The status
// comes from the code table, never from the caller.
func WriteCode(w http.ResponseWriter, r *http.Request, code string, details map[string]any) {
	entry, ok := codeTable[code]
	if !ok {
		// An untabled code is a programming error, not a client error.
		entry = codeTable[CodeInternal]
		code = CodeInternal
	}
	WriteError(w, r, entry.status, code, entry.message, details)
}
