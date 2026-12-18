package customer

import (
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/dune/services/customer/internal/customer/http/endpoint"
	"github.com/charmingruby/dune/services/customer/internal/customer/repository"
	"github.com/charmingruby/dune/services/customer/internal/customer/usecase"
)

func New(r chi.Router, db *sqlx.DB) error {
	customers, err := repository.NewCustomerRepository(db)
	if err != nil {
		return err
	}
	endpoint.New(r, usecase.New(customers))
	return nil
}
