// The ingest gateway (CONTRACT.md data plane): collector batches arrive over
// POST /ingest/v1/batch with a shared secret (constant-time compare), a
// versioned batch shape (N-1 window), and per-quote validation with a
// partial-success response. This is a trust boundary: the body is size-capped,
// unknown fields are rejected, and nothing quoted, priced, or secret is logged.
package ingest

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"pricehub/core/internal/httpx"
	"pricehub/core/internal/quotes"
)

const maxBatchBytes = 1 << 20 // 1 MiB

// protocolCurrent is the current batch schema version; current-1 also accepted.
const protocolCurrent = 1

// decimalRe validates decimal strings without ever parsing a float:
// optional integer part, optional fraction, no exponent, no sign.
var decimalRe = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// QuoteInput is a single quote as the collector sends it.
type QuoteInput struct {
	Symbol       string `json:"symbol"`
	SourceSymbol string `json:"source_symbol"`
	Bid          string `json:"bid"`
	Ask          string `json:"ask"`
	Last         string `json:"last,omitempty"`
	Mid          string `json:"mid,omitempty"`
	Spread       string `json:"spread,omitempty"`
	BrokerTs     string `json:"broker_ts,omitempty"`
}

type batchRequest struct {
	V                int          `json:"v"`
	FeedID           string       `json:"feed_id"`
	SourceInstanceID string       `json:"source_instance_id"`
	Generation       int          `json:"generation"`
	ObservedAt       string       `json:"observed_at"`
	BatchID          string       `json:"batch_id"`
	Quotes           []QuoteInput `json:"quotes"`
}

type rejectedQuote struct {
	Symbol string `json:"symbol"`
	Reason string `json:"reason"`
}

type batchResponse struct {
	BatchID  string          `json:"batch_id"`
	Accepted []string        `json:"accepted"`
	Rejected []rejectedQuote `json:"rejected"`
}

// BatchHook runs once per authenticated batch whose route update succeeded
// (the collector last-seen signal behind the section 7 "collector" field). It
// runs inline after routes.Ingest succeeds, even when zero quotes were
// accepted, so it must be cheap and non-blocking.
type BatchHook func(feedID string, at time.Time)

// Mount registers POST /ingest/v1/batch on mux. The route only exists when a
// shared secret is configured; there is no public ingest.
func Mount(mux *http.ServeMux, cache *quotes.QuoteCache, routes *RouteTracker, secret string, hooks ...BatchHook) {
	mux.HandleFunc("POST /ingest/v1/batch", func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-Ingest-Secret")
		if subtle.ConstantTimeCompare([]byte(got), []byte(secret)) != 1 {
			httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated,
				"Missing or invalid ingest secret.", nil)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxBatchBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var batch batchRequest
		if err := dec.Decode(&batch); err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
				"Malformed batch body.", nil)
			return
		}

		if batch.V != protocolCurrent && batch.V != protocolCurrent-1 {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
				"Unsupported batch version.", map[string]any{"supported": []int{protocolCurrent - 1, protocolCurrent}})
			return
		}

		batchID := batch.BatchID
		if batchID == "" {
			batchID = "batch_" + strconv.FormatInt(time.Now().UnixNano(), 36)
		}

		accepted := make([]quotes.Quote, 0, len(batch.Quotes))
		var acceptedSymbols []string
		var rejected []rejectedQuote
		now := time.Now().UTC()
		receivedAt := now.Format("2006-01-02T15:04:05.000Z07:00")
		for i := range batch.Quotes {
			in := batch.Quotes[i]
			if reason := validateQuoteInput(in); reason != "" {
				rejected = append(rejected, rejectedQuote{Symbol: in.Symbol, Reason: reason})
				continue
			}
			q := quotes.Quote{
				Symbol:       in.Symbol,
				SourceSymbol: in.SourceSymbol,
				Bid:          in.Bid,
				Ask:          in.Ask,
				Last:         in.Last,
				Mid:          in.Mid,
				Spread:       in.Spread,
			}
			if in.BrokerTs != "" {
				q.Timestamps.SourceTimeUTC = in.BrokerTs
			}
			q.Timestamps.ReceivedAt = receivedAt
			accepted = append(accepted, q)
			acceptedSymbols = append(acceptedSymbols, in.Symbol)
		}

		// The tracker is the only authority on generation; the collector's
		// declared generation field is informational and is not validated.
		generation, changed, err := routes.Ingest(r.Context(), batch.FeedID, batch.SourceInstanceID)
		if err != nil {
			if errors.Is(err, ErrUnknownFeed) {
				httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
					"Unknown feed.", map[string]any{"feed_id": batch.FeedID})
				return
			}
			slog.Error("ingest route update failed", "feed_id", batch.FeedID, "err", err.Error())
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal,
				"Route update failed.", nil)
			return
		}

		if len(accepted) > 0 {
			cache.Set(batch.FeedID, batch.SourceInstanceID, generation, accepted)
		}
		for _, hook := range hooks {
			hook(batch.FeedID, now)
		}
		slog.Debug("ingest batch", "batch_id", batchID, "feed_id", batch.FeedID,
			"accepted", len(acceptedSymbols), "rejected", len(rejected), "route_changed", changed)

		if acceptedSymbols == nil {
			acceptedSymbols = []string{}
		}
		if rejected == nil {
			rejected = []rejectedQuote{}
		}
		httpx.WriteJSON(w, r, http.StatusOK, batchResponse{
			BatchID:  batchID,
			Accepted: acceptedSymbols,
			Rejected: rejected,
		})
	})
}

// validateQuoteInput returns "" when the quote is acceptable, else the reason
// it was rejected. Decimals are validated by format only; no float parsing.
func validateQuoteInput(in QuoteInput) string {
	if strings.TrimSpace(in.Symbol) == "" {
		return "empty symbol"
	}
	if reason := checkPositiveDecimal(in.Bid, "bid"); reason != "" {
		return reason
	}
	if reason := checkPositiveDecimal(in.Ask, "ask"); reason != "" {
		return reason
	}
	for _, f := range []struct {
		name, val string
		nonNeg    bool
	}{{"last", in.Last, true}, {"mid", in.Mid, true}, {"spread", in.Spread, true}} {
		if f.val == "" {
			continue
		}
		if reason := checkNonNegativeDecimal(f.val, f.name); reason != "" {
			return reason
		}
	}
	return ""
}

// checkPositiveDecimal: format check then digit-integer comparison (> 0).
func checkPositiveDecimal(val, field string) string {
	if !decimalRe.MatchString(val) {
		return "invalid " + field + " decimal"
	}
	if isZeroDecimal(val) {
		return field + " must be positive"
	}
	return ""
}

// checkNonNegativeDecimal: format check then digit-integer comparison (>= 0).
func checkNonNegativeDecimal(val, field string) string {
	if !decimalRe.MatchString(val) {
		return "invalid " + field + " decimal"
	}
	return ""
}

// isZeroDecimal reports whether a format-valid decimal equals zero, comparing
// digit fields as integers: all zero digits before and after the point.
func isZeroDecimal(val string) bool {
	intPart, fracPart, _ := strings.Cut(val, ".")
	return allZeros(intPart) && allZeros(fracPart)
}

func allZeros(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '0' {
			return false
		}
	}
	return true
}
