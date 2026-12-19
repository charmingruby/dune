package endpoint

import (
	"net/http"
	"regexp"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/api"

	"github.com/charmingruby/dune/apps/billing/internal/billing/usecase"
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func (e *Endpoint) CreateChargeV1(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	request, err := httpx.ParseRequest[api.CreateChargeRequest](w, r)
	if err != nil {
		return
	}
	if !currencyCode.MatchString(request.Currency) {
		httpx.WriteErrorResponse(w, http.StatusBadRequest, httpx.ErrorResponse{
			Message: "ticket_id, positive amount_cents, and uppercase currency are required",
		})
		return
	}

	charge, err := e.uc.CreateCharge(r.Context(), usecase.CreateChargeInput{
		TicketID:    request.TicketID,
		Currency:    request.Currency,
		AmountCents: request.AmountCents,
	})
	if err != nil {
		handleError(w, r, err, "failed to create charge")
		return
	}
	httpx.WriteOKResponse(w, api.ChargeResponse{
		ID:          charge.ID,
		TicketID:    charge.TicketID,
		AmountCents: charge.AmountCents,
		Currency:    charge.Currency,
		Status:      string(charge.Status),
		CreatedAt:   charge.CreatedAt,
	})
}
