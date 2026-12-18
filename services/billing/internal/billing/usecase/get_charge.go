package usecase

import (
	"context"

	"github.com/charmingruby/dune/services/billing/internal/billing/model"
)

func (u *Usecase) GetCharge(ctx context.Context, id string) (*model.Charge, error) {
	charge, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, internalError("find charge by id", err)
	}
	if charge == nil {
		return nil, ErrNotFound
	}

	return charge, nil
}
