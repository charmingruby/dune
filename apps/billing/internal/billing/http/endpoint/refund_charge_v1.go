package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/api"
)

func (e *Endpoint) RefundChargeV1(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	request, err := httpx.ParseRequest[api.RefundChargeRequest](w, r)
	if err != nil {
		return
	}

	charge, err := e.uc.RefundCharge(r.Context(), request.ChargeID)
	if err != nil {
		handleError(w, r, err, "failed to refund charge")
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
