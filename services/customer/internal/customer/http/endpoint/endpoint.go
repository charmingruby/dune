package endpoint

import (
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/dune/services/customer/internal/customer/usecase"
)

type Endpoint struct{ uc *usecase.Usecase }

func New(r chi.Router, uc *usecase.Usecase) *Endpoint {
	e := &Endpoint{uc: uc}
	r.Get("/v1/customers/{id}", e.GetCustomerV1)
	return e
}
