package usecase

import (
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/client"
	"github.com/charmingruby/dune/apps/ticket/internal/ticket/repository"
)

type Usecase struct {
	checkoutRepo *repository.CheckoutRepository
	billing      client.Billing
	confirmation client.ConfirmationRecorder
}

func New(
	repo *repository.CheckoutRepository,
	billing client.Billing,
	confirmation client.ConfirmationRecorder,
) *Usecase {
	return &Usecase{checkoutRepo: repo, billing: billing, confirmation: confirmation}
}
