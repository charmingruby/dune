package endpoint

import (
	"net/http"
	"regexp"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/dune/services/billing/internal/billing/usecase"
)

type CreateChargeV1Request struct {
	TicketID    string `json:"ticket_id"    validate:"required,uuid"`
	Currency    string `json:"currency"     validate:"required,len=3,uppercase"`
	AmountCents int64  `json:"amount_cents" validate:"required,min=1"`
}

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func (e *Endpoint) CreateChargeV1(w http.ResponseWriter, r *http.Request) {
	request, ok := parseBody[CreateChargeV1Request](w, r)
	if !ok {
		return
	}
	if !currencyCode.MatchString(request.Currency) {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"ticket_id, positive amount_cents, and uppercase currency are required",
		)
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
	httpx.WriteOKResponse(w, charge)
}
