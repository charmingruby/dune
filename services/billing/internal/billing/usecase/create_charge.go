package usecase

import (
	"context"
	"errors"

	"github.com/charmingruby/dune/services/billing/internal/billing/model"
)

type CreateChargeInput struct {
	TicketID    string
	Currency    string
	AmountCents int64
}

func (u *Usecase) CreateCharge(ctx context.Context, in CreateChargeInput) (*model.Charge, error) {
	charge, err := model.NewCharge(model.NewChargeInput{
		TicketID:    in.TicketID,
		Currency:    in.Currency,
		AmountCents: in.AmountCents,
	})
	if err != nil {
		return nil, internalError("generate charge id", err)
	}

	if err := u.repo.Create(ctx, charge); err != nil {
		return nil, internalError("create charge", err)
	}
	charge, err = u.repo.FindByTicket(ctx, in.TicketID)
	if err != nil {
		return nil, internalError("find charge by ticket", err)
	}
	if charge == nil {
		return nil, internalError("created charge was not readable", errors.New("charge not found after create"))
	}

	return charge, nil
}
