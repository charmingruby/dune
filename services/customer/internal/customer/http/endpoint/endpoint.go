package endpoint

import (
	"github.com/charmingruby/dune/services/customer/internal/customer/usecase"
	"github.com/go-chi/chi/v5"
)

type Endpoint struct{ uc *usecase.Usecase }

func New(r chi.Router, uc *usecase.Usecase) *Endpoint {
	e := &Endpoint{uc: uc}
	r.Get("/v1/customers/{id}", e.GetCustomerV1)
	return e
}
