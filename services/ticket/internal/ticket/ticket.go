package ticket

import (
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"github.com/charmingruby/dune/services/ticket/config"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/client/billing"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/client/confirmation"

	"github.com/charmingruby/dune/services/ticket/internal/ticket/client/notifier"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/http/endpoint"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/public"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/repository"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/usecase"
)

func New(
	r chi.Router,
	db *sqlx.DB,
) error {
	txManager := repository.NewTransactionManager(db)

	ticketRepo, err := repository.NewTicketRepository(db)
	if err != nil {
		return err
	}

	uc := usecase.New(ticketRepo, txManager, notifier.NewConsole())

	endpoint.New(r, uc)

	return nil
}

func NewTicketReader(db *sqlx.DB) (*public.TicketReader, error) {
	ticketRepo, err := repository.NewTicketRepository(db)
	if err != nil {
		return nil, err
	}

	uc := usecase.New(ticketRepo, repository.NewTransactionManager(db), notifier.NewConsole())

	return public.NewTicketReader(uc), nil
}

func NewCheckout(r chi.Router, db *sqlx.DB, cfg *config.Config) error {
	repo, err := repository.NewCheckoutRepository(db)
	if err != nil {
		return err
	}
	uc := usecase.NewCheckout(
		repo,
		billing.NewHTTP(cfg.BillingURL, cfg.BillingToken),
		confirmation.NewHTTP(cfg.NotificationURL),
	)
	endpoint.NewCheckout(r, uc)
	return nil
}
