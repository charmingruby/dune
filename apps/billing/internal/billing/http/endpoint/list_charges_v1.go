package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/api"
)

func (e *Endpoint) ListChargesV1(w http.ResponseWriter, r *http.Request) {
	charges, err := e.uc.ListCharges(r.Context())
	if err != nil {
		handleError(w, r, err, "failed to list charges")
		return
	}
	responses := make([]api.ChargeResponse, 0, len(charges))
	for i := range charges {
		responses = append(responses, api.ChargeResponse{
			ID:          charges[i].ID,
			TicketID:    charges[i].TicketID,
			AmountCents: charges[i].AmountCents,
			Currency:    charges[i].Currency,
			Status:      string(charges[i].Status),
			CreatedAt:   charges[i].CreatedAt,
		})
	}
	httpx.WriteOKResponse(w, responses)
}
