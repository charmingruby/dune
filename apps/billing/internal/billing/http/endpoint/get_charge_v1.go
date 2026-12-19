package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"
	"github.com/google/uuid"

	"github.com/chairmanruby/dune/pkg/api"
)

func (e *Endpoint) GetChargeV1(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.GetPathParam(r, "id")
	if err != nil {
		httpx.WriteErrorResponse(w, http.StatusBadRequest, httpx.ErrorResponse{Message: "invalid charge id"})
		return
	}
	if _, err := uuid.Parse(id); err != nil {
		httpx.WriteErrorResponse(w, http.StatusBadRequest, httpx.ErrorResponse{Message: "invalid charge id"})
		return
	}

	charge, err := e.uc.GetCharge(r.Context(), id)
	if err != nil {
		handleError(w, r, err, "failed to get charge")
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
