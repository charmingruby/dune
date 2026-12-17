package usecase

import (
	"context"

	"github.com/charmingruby/dune/services/ticket/internal/shared/customerr"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/model"
)

func (u *Usecase) CancelCheckout(ctx context.Context, id string) (*model.Checkout, error) {
	if _, err := u.GetCheckout(ctx, id); err != nil {
		return nil, err
	}
	t, err := u.checkoutRepo.Cancel(ctx, id)
	if err != nil {
		return nil, customerr.Internal("failed to cancel ticket", err)
	}
	if t == nil {
		return nil, customerr.Conflict("ticket is not reserved or transition lost")
	}

	return t, nil
}
