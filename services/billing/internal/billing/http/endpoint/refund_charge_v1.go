package endpoint

import (
	jsonv2 "encoding/json/v2"
	"net/http"

	"github.com/charmingruby/erebor/httpx"
)

type RefundChargeV1Request struct {
	ChargeID string `json:"charge_id" validate:"required,uuid"`
}

func (r *RefundChargeV1Request) UnmarshalJSON(data []byte) error {
	type payload RefundChargeV1Request
	return jsonv2.Unmarshal(data, (*payload)(r), jsonv2.RejectUnknownMembers(true))
}

func (e *Endpoint) RefundChargeV1(w http.ResponseWriter, r *http.Request) {
	request, ok := parseBody[RefundChargeV1Request](w, r)
	if !ok {
		return
	}

	charge, err := e.uc.RefundCharge(r.Context(), request.ChargeID)
	if err != nil {
		handleError(w, r, err, "failed to refund charge")
		return
	}
	httpx.WriteOKResponse(w, charge)
}
