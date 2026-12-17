package usecase

import (
	"github.com/charmingruby/dune/services/ticket/internal/ticket/client"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/repository"
)

type Usecase struct {
	checkoutRepo *repository.CheckoutRepository
	billing      client.Billing
	confirmation client.ConfirmationRecorder
	ticketRepo   *repository.TicketRepository
	txManager    *repository.TransactionManager
	notifier     client.Notifier
}

func New(
	ticketRepo *repository.TicketRepository,
	txManager *repository.TransactionManager,
	notifier client.Notifier,
) *Usecase {
	return &Usecase{
		ticketRepo: ticketRepo,
		txManager:  txManager,
		notifier:   notifier,
	}
}

func NewCheckout(
	repo *repository.CheckoutRepository,
	billing client.Billing,
	confirmation client.ConfirmationRecorder,
) *Usecase {
	return &Usecase{checkoutRepo: repo, billing: billing, confirmation: confirmation}
}
