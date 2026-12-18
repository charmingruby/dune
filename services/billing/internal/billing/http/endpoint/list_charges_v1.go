package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"
)

func (e *Endpoint) ListChargesV1(w http.ResponseWriter, r *http.Request) {
	charges, err := e.uc.ListCharges(r.Context())
	if err != nil {
		handleError(w, r, err, "failed to list charges")
		return
	}
	httpx.WriteOKResponse(w, charges)
}
