package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"
)

func (e *Endpoint) CancelCheckoutV1(w http.ResponseWriter, r *http.Request) {
	id, ok := checkoutID(w, r)
	if !ok {
		return
	}
	t, err := e.uc.CancelCheckout(r.Context(), id)
	if err != nil {
		checkoutError(w, err)
		return
	}
	httpx.WriteOKResponse(w, checkoutResponse(t))
}
