package endpoint

import (
	"context"
	"errors"
	"net"
	"net/http"
	"uuid"

	"github.com/charmingruby/erebor/httpx"
	"github.com/go-chi/chi/v5"

	"github.com/chairmanruby/dune/pkg/api"

	"github.com/charmingruby/dune/apps/ticket/internal/shared/customerr"
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/model"
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/usecase"
)

func checkoutResponse(t *model.Checkout) api.TicketResponse {
	result := api.TicketResponse{
		ID:           t.ID,
		EventID:      t.EventID,
		LotID:        t.LotID,
		CustomerID:   t.CustomerID,
		Status:       t.Status,
		PriceCents:   t.PriceCents,
		Currency:     t.Currency,
		Code:         t.Code,
		Confirmation: api.Confirmation{Status: t.ConfirmationStatus},
	}
	if t.ChargeID != nil && t.StateAtPay != nil {
		result.Payment = &api.Payment{ChargeID: *t.ChargeID, StateAtPay: *t.StateAtPay}
	}

	return result
}

type Endpoint struct{ uc *usecase.Usecase }

func New(r chi.Router, uc *usecase.Usecase) *Endpoint {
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
	status, message := http.StatusInternalServerError, "Internal Server Error"
	var app *customerr.Error
	if errors.As(err, &app) {
		switch app.Type {
		case customerr.TypeValidation:
			status, message = http.StatusBadRequest, app.Message
		case customerr.TypeNotFound:
			status, message = http.StatusNotFound, app.Message
		case customerr.TypeConflict:
			status, message = http.StatusConflict, app.Message
		case customerr.TypeUpstream:
			status, message = http.StatusBadGateway, app.Message
			var timeout net.Error
			if !errors.Is(app.Err, context.Canceled) &&
				(errors.Is(app.Err, context.DeadlineExceeded) || (errors.As(app.Err, &timeout) && timeout.Timeout())) {
				status = http.StatusGatewayTimeout
			}
		}
	}
	httpx.WriteErrorResponse(w, status, httpx.ErrorResponse{Message: message})
}
