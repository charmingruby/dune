package endpoint

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/dune/services/billing/internal/billing/model"
	"github.com/charmingruby/dune/services/billing/internal/billing/usecase"
)

type createRequest struct {
	TicketID    string `json:"ticket_id"`
	Currency    string `json:"currency"`
	AmountCents int64  `json:"amount_cents"`
}

func (e *Endpoint) createCharge(w http.ResponseWriter, r *http.Request) {
	in, ok := parseBody[createRequest](w, r)
	if !ok {
		return
	}
	if in.TicketID == "" || in.AmountCents < 1 || len(in.Currency) != 3 || in.Currency != strings.ToUpper(in.Currency) {
		writeError(w, 400, "invalid_request", "ticket_id, positive amount_cents, and uppercase currency are required")
		return
	}
	c, err := e.uc.CreateCharge(
		r.Context(),
		usecase.CreateChargeInput{TicketID: in.TicketID, AmountCents: in.AmountCents, Currency: in.Currency},
	)
	if err != nil {
		writeError(w, 500, "internal_error", "failed to create charge")
		return
	}
	writeJSON(w, c)
}
func (e *Endpoint) listCharges(w http.ResponseWriter, r *http.Request) {
	cs, err := e.uc.ListCharges(r.Context())
	if err != nil {
		writeError(w, 500, "internal_error", "failed to list charges")
		return
	}
	if cs == nil {
		cs = []model.Charge{}
	}
	writeJSON(w, cs)
}
func (e *Endpoint) getCharge(w http.ResponseWriter, r *http.Request) {
	c, err := e.uc.GetCharge(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, usecase.ErrNotFound) {
		writeError(w, 404, "not_found", "charge not found")
		return
	}
	if err != nil {
		writeError(w, 500, "internal_error", "failed to get charge")
		return
	}
	writeJSON(w, c)
}

type refundRequest struct {
	ChargeID string `json:"charge_id"`
}

func (e *Endpoint) refundCharge(w http.ResponseWriter, r *http.Request) {
	in, ok := parseBody[refundRequest](w, r)
	if !ok {
		return
	}
	if in.ChargeID == "" {
		writeError(w, 400, "invalid_request", "charge_id is required")
		return
	}
	c, err := e.uc.RefundCharge(r.Context(), in.ChargeID)
	if errors.Is(err, usecase.ErrNotFound) {
		writeError(w, 404, "not_found", "charge not found")
		return
	}
	if errors.Is(err, usecase.ErrConflict) {
		writeError(w, 409, "conflict", "charge already refunded")
		return
	}
	if err != nil {
		writeError(w, 500, "internal_error", "failed to refund charge")
		return
	}
	writeJSON(w, c)
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(v)
}
