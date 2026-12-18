package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"
	"github.com/google/uuid"
)

func (e *Endpoint) GetChargeV1(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.GetPathParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid charge id")
		return
	}
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid charge id")
		return
	}

	charge, err := e.uc.GetCharge(r.Context(), id)
	if err != nil {
		handleError(w, r, err, "failed to get charge")
		return
	}
	httpx.WriteOKResponse(w, charge)
}
