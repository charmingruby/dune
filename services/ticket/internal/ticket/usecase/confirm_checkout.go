package usecase

import (
	"context"

	"github.com/charmingruby/erebor/o11y/logging"

	"github.com/charmingruby/dune/services/ticket/internal/shared/customerr"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/client"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/model"
)

func (u *Usecase) ConfirmCheckout(ctx context.Context, id string) (*model.Checkout, error) {
	t, err := u.GetCheckout(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.Status != model.Paid {
		return nil, customerr.Conflict("ticket is not paid")
	}

	return u.recordConfirmation(ctx, t)
}

func (u *Usecase) recordConfirmation(ctx context.Context, t *model.Checkout) (*model.Checkout, error) {
	if t.ConfirmationStatus == model.Registered {
		return t, nil
	}
	err := u.confirmation.Register(
		ctx,
		client.ConfirmationInput{
			TicketID:   t.ID,
			CustomerID: t.CustomerID,
			Code:       *t.Code,
			Message:    "Ticket confirmation: " + *t.Code,
		},
	)
	if err != nil {
		logging.LoggerFromContext(ctx).Warn("confirmation remains pending", "ticket_id", t.ID, "error", err)
		return t, customerr.New(customerr.TypeUpstream, "notification unavailable; repeat confirmation", err)
	}
	if err := u.checkoutRepo.Confirm(ctx, t.ID); err != nil {
		return nil, customerr.Internal("failed to record confirmation", err)
	}
	t.ConfirmationStatus = model.Registered
	return t, nil
}
