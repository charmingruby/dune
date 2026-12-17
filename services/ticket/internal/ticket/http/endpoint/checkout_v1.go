package endpoint

import (
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"net"
	"net/http"
	"uuid"

	"github.com/charmingruby/erebor/httpx"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/dune/services/ticket/internal/shared/customerr"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/model"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/usecase"
)

type ReserveCheckoutRequest struct {
	EventID    string `json:"event_id"    validate:"required,uuid"`
	LotID      string `json:"lot_id"      validate:"required,uuid"`
	CustomerID string `json:"customer_id" validate:"required,uuid"`
}

// UnmarshalJSON keeps the frozen request shape strict while ParseRequest owns decoding and validation.
func (r *ReserveCheckoutRequest) UnmarshalJSON(data []byte) error {
	type payload ReserveCheckoutRequest
	return jsonv2.Unmarshal(data, (*payload)(r), jsonv2.RejectUnknownMembers(true))
}

type CheckoutResponse struct {
	Code         *string            `json:"code"`
	Payment      *model.Payment     `json:"payment"`
	ID           string             `json:"id"`
	EventID      string             `json:"event_id"`
	LotID        string             `json:"lot_id"`
	CustomerID   string             `json:"customer_id"`
	Status       string             `json:"status"`
	Currency     string             `json:"currency"`
	Confirmation model.Confirmation `json:"confirmation"`
	PriceCents   int64              `json:"price_cents"`
}

func checkoutResponse(t *model.Checkout) CheckoutResponse {
	result := CheckoutResponse{
		ID:           t.ID,
		EventID:      t.EventID,
		LotID:        t.LotID,
		CustomerID:   t.CustomerID,
		Status:       t.Status,
		PriceCents:   t.PriceCents,
		Currency:     t.Currency,
		Code:         t.Code,
		Confirmation: model.Confirmation{Status: t.ConfirmationStatus},
	}
	if t.ChargeID != nil && t.StateAtPay != nil {
		result.Payment = &model.Payment{ChargeID: *t.ChargeID, StateAtPay: *t.StateAtPay}
	}

	return result
}

func NewCheckout(r chi.Router, uc *usecase.Usecase) *Endpoint {
	e := &Endpoint{uc: uc}
	r.Route("/v1/tickets", func(r chi.Router) {
		r.Post("/", e.ReserveCheckoutV1)
		r.Get("/{id}", e.ReadCheckoutV1)
		r.Post("/{id}/pay", e.PayCheckoutV1)
		r.Post("/{id}/cancel", e.CancelCheckoutV1)
		r.Post("/{id}/confirmation", e.ConfirmCheckoutV1)
	})
	return e
}

// contractWriter adapts Erebor's validation response to this application's frozen error envelope.
type contractWriter struct {
	http.ResponseWriter
	status int
}

func (w *contractWriter) WriteHeader(status int) { w.status = status }

func (w *contractWriter) Write(body []byte) (int, error) {
	if w.status >= 400 {
		checkoutError(w.ResponseWriter, customerr.Validation("invalid request"))
		return len(body), nil
	}
	w.ResponseWriter.WriteHeader(w.status)
	return w.ResponseWriter.Write(body)
}

func checkoutID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, err := httpx.GetPathParam(r, "id")
	if err != nil {
		checkoutError(w, customerr.Validation("invalid ticket id"))
		return "", false
	}
	if _, err := uuid.Parse(id); err != nil || len(id) != 36 {
		checkoutError(w, customerr.Validation("invalid ticket id"))
		return "", false
	}

	return id, true
}

func checkoutError(w http.ResponseWriter, err error) {
	status, code, message := 500, "internal_error", "Internal Server Error"
	var app *customerr.Error
	if errors.As(err, &app) {
		switch app.Type {
		case customerr.TypeValidation:
			status, code, message = 400, "invalid_request", app.Message
		case customerr.TypeNotFound:
			status, code, message = 404, "not_found", app.Message
		case customerr.TypeConflict:
			status, code, message = 409, "conflict", app.Message
		case customerr.TypeUpstream:
			status, code, message = 502, "upstream_failure", app.Message
			var timeout net.Error
			if !errors.Is(app.Err, context.Canceled) &&
				(errors.Is(app.Err, context.DeadlineExceeded) || (errors.As(app.Err, &timeout) && timeout.Timeout())) {
				status = http.StatusGatewayTimeout
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{code, message})
}
