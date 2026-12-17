package usecase

import (
	"context"

	"github.com/charmingruby/dune/services/ticket/internal/shared/core"
	"github.com/charmingruby/dune/services/ticket/internal/shared/customerr"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/client"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/model"
)

func (u *Usecase) PayCheckout(ctx context.Context, id string) (*model.Checkout, error) {
	t, err := u.GetCheckout(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.Status == model.Paid {
		return t, nil
	}
	if t.Status != model.Reserved {
		return nil, customerr.Conflict("ticket is not reserved")
	}

	charge, err := u.billing.Charge(
		ctx,
		client.ChargeInput{TicketID: t.ID, AmountCents: t.PriceCents, Currency: t.Currency},
	)
	if err != nil {
		return nil, customerr.New(customerr.TypeUpstream, "billing unavailable; repeat pay to reconcile", err)
	}

	// No transaction spans the external charge. A losing transition may leave an orphan charge.
	t, err = u.checkoutRepo.Pay(ctx, id, charge.ID, charge.Status, core.NewID())
	if err != nil {
		return nil, customerr.Internal("failed to record payment", err)
	}
	if t == nil {
		return nil, customerr.Conflict("ticket transition lost")
	}

	t, err = u.recordConfirmation(ctx, t)
	if customerr.IsType(err, customerr.TypeUpstream) {
		return t, nil
	}

	return t, err
}
