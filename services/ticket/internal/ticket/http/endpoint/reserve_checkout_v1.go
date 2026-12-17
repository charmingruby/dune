package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/dune/services/ticket/internal/ticket/usecase"
)

func (e *Endpoint) ReserveCheckoutV1(w http.ResponseWriter, r *http.Request) {
	request, err := httpx.ParseRequest[ReserveCheckoutRequest](&contractWriter{ResponseWriter: w}, r)
	if err != nil {
		return
	}
	t, err := e.uc.ReserveCheckout(
		r.Context(),
		usecase.ReserveCheckoutInput{EventID: request.EventID, LotID: request.LotID, CustomerID: request.CustomerID},
	)
	if err != nil {
		checkoutError(w, err)
		return
	}
	httpx.WriteCreatedResponse(w, checkoutResponse(t))
}
