package ticket

import (
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/dune/apps/ticket/config"
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/client/billing"
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/client/confirmation"
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/http/endpoint"
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/repository"
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/usecase"
)

func New(r chi.Router, db *sqlx.DB, cfg *config.Config) error {
	repo, err := repository.NewCheckoutRepository(db)
	if err != nil {
		return err
	}
	uc := usecase.New(
		repo,
		billing.NewHTTP(cfg.BillingURL, cfg.BillingToken),
		confirmation.NewHTTP(cfg.NotificationURL),
	)
	endpoint.New(r, uc)
	return nil
}
