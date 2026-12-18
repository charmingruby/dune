package usecase

import (
	"context"

	"github.com/charmingruby/dune/apps/billing/internal/billing/model"
)

func (u *Usecase) ListCharges(ctx context.Context) ([]model.Charge, error) {
	charges, err := u.repo.List(ctx)
	if err != nil {
		return nil, internalError("list charges", err)
	}

	return charges, nil
}
