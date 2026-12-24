package notification

import (
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/dune/apps/notification/internal/notification/client/customer"
	"github.com/charmingruby/dune/apps/notification/internal/notification/http/endpoint"
	"github.com/charmingruby/dune/apps/notification/internal/notification/repository"
	"github.com/charmingruby/dune/apps/notification/internal/notification/usecase"
)

func New(r chi.Router, db *sqlx.DB, base string) error {
	repo, err := repository.NewNotificationRepository(db)
	if err != nil {
		return err
	}
	endpoint.New(r, usecase.New(repo, customer.New(base)))
	return nil
}
