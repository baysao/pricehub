// Admin reconcile routes: AuditEvent-mandatory mutations (the machine writes
// P8's audit), refund actions stay 403 reserved per OQ9, queue views are
// admin-plane reads. Every response is the CONTRACT.md envelope.
package billing

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"pricehub/core/internal/auth"
	"pricehub/core/internal/authz"
	"pricehub/core/internal/httpx"
)

func MountAdmin(mux *http.ServeMux, sessions *auth.SessionStore, b *Billing, resolveAdmin authz.RoleResolver) {
	admin := authz.RequireRole(resolveAdmin, authz.ActionAdmin)

	// GET /v1/admin/reconcile-queue: needs_reconciliation + unmatched, oldest first.
	mux.Handle("GET /v1/admin/reconcile-queue", admin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		items, err := b.ListReconcileQueue(r.Context())
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Queue listing failed.", nil)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"queue": items})
	})))

	// POST /v1/admin/payments/{id}/resolve: action=paid applies P8 (audit +
	// grant + S8) and issues the invoice; refund actions are reserved (OQ9).
	mux.Handle("POST /v1/admin/payments/{id}/resolve", auth.RequireCSRF(sessions)(admin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, err := sessions.FromRequest(r.Context(), r)
		if err != nil {
			httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated, "No session.", nil)
			return
		}
		var body struct {
			Action   string `json:"action"`
			Evidence string `json:"evidence"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil || body.Action == "" {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
				"Body must be JSON {action, evidence}.", nil)
			return
		}
		switch body.Action {
		case "paid":
			if err := b.AdminResolvePaid(r.Context(), r.PathValue("id"), sess.UserID); err != nil {
				switch {
				case errors.Is(err, ErrNotFound):
					httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound,
						"Payment not found.", nil)
				case errors.Is(err, ErrTransitionConflict):
					httpx.WriteError(w, r, http.StatusConflict, httpx.CodeValidation,
						"The payment already moved past this state.", nil)
				default:
					httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Resolve failed.", nil)
				}
				return
			}
			number, err := b.CreateInvoiceForIntent(r.Context(), r.PathValue("id"))
			if err != nil {
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "Invoice issuance failed.", nil)
				return
			}
			httpx.WriteJSON(w, r, http.StatusOK, map[string]any{
				"status": "paid", "invoice_number": number,
			})
		case "refund_pending", "refunded":
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden,
				"Refund actions are reserved pending the refund-policy ruling (OQ9).",
				map[string]any{"reserved_pending_OQ9": true})
		default:
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidParam,
				"Unknown resolve action.", map[string]any{"action": body.Action})
		}
	}))))

	// GET /v1/admin/payments/{id}/invoice: admin read of the issued invoice.
	mux.Handle("GET /v1/admin/payments/{id}/invoice", admin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		number, err := b.InvoiceForIntent(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound,
				"No invoice issued for this payment.", nil)
			return
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]any{"invoice_number": number})
	})))

	// context used by the resolve route's session lookup beyond the middleware:
	_ = context.Background
}
