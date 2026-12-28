package usecase

import (
	"context"

	"github.com/charmingruby/dune/internal/ticket/internal/customerr"
	"github.com/charmingruby/dune/internal/ticket/model"
)

func (u *Usecase) GetCheckout(ctx context.Context, id string) (*model.Checkout, error) {
	t, err := u.checkoutRepo.FindByID(ctx, id)
	if err != nil {
		return nil, customerr.Internal("failed to read ticket", err)
	}
	if t == nil {
		return nil, customerr.NotFound("ticket not found")
	}

	return t, nil
}
