package billing

import (
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/dune/internal/billing/http/endpoint"
	"github.com/charmingruby/dune/internal/billing/repository"
	"github.com/charmingruby/dune/internal/billing/usecase"
)

func New(r chi.Router, db *sqlx.DB) error {
	charges, err := repository.NewChargeRepository(db)
	if err != nil {
		return err
	}

	endpoint.New(r, usecase.New(charges))
	return nil
}
