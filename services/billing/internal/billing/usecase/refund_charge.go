package usecase

import (
	"context"
	"time"

	"github.com/charmingruby/dune/services/billing/internal/billing/model"
)

func (u *Usecase) RefundCharge(ctx context.Context, id string) (*model.Charge, error) {
	charge, err := u.repo.Refund(ctx, id, time.Now().UTC())
	if err != nil {
		return nil, internalError("refund charge", err)
	}
	if charge != nil {
		return charge, nil
	}

	charge, err = u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, internalError("find charge after refund", err)
	}
	if charge == nil {
		return nil, ErrNotFound
	}

	return nil, ErrConflict
}
