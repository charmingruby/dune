package usecase

import (
	"context"

	"github.com/charmingruby/dune/services/ticket/internal/shared/core"
	"github.com/charmingruby/dune/services/ticket/internal/shared/customerr"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/model"
)

type ReserveCheckoutInput struct{ EventID, LotID, CustomerID string }

func (u *Usecase) ReserveCheckout(ctx context.Context, input ReserveCheckoutInput) (*model.Checkout, error) {
	// INSERT ... SELECT freezes the lot's price and event association in one statement.
	t, err := u.checkoutRepo.Reserve(ctx, input.EventID, input.LotID, input.CustomerID, core.NewID())
	if err != nil {
		return nil, customerr.Internal("failed to reserve ticket", err)
	}
	if t == nil {
		return nil, customerr.NotFound("lot not found for event")
	}

	return t, nil
}
