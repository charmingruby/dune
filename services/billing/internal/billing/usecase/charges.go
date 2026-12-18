package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/charmingruby/dune/services/billing/internal/billing/model"
)

var (
	ErrNotFound = errors.New("charge not found")
	ErrConflict = errors.New("charge already refunded")
)

type CreateChargeInput struct {
	TicketID    string
	Currency    string
	AmountCents int64
}

func (u *Usecase) CreateCharge(ctx context.Context, in CreateChargeInput) (*model.Charge, error) {
	c := model.NewCharge(
		model.NewChargeInput{TicketID: in.TicketID, AmountCents: in.AmountCents, Currency: in.Currency},
	)
	if err := u.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	charge, err := u.repo.FindByTicket(ctx, in.TicketID)
	if err != nil {
		return nil, err
	}
	if charge == nil {
		return nil, ErrNotFound
	}
	return charge, nil
}
func (u *Usecase) GetCharge(ctx context.Context, id string) (*model.Charge, error) {
	c, e := u.repo.FindByID(ctx, id)
	if e != nil {
		return nil, e
	}
	if c == nil {
		return nil, ErrNotFound
	}
	return c, nil
}
func (u *Usecase) ListCharges(ctx context.Context) ([]model.Charge, error) { return u.repo.List(ctx) }
func (u *Usecase) RefundCharge(ctx context.Context, id string) (*model.Charge, error) {
	c, e := u.repo.Refund(ctx, id, time.Now().UTC())
	if e != nil {
		return nil, e
	}
	if c != nil {
		return c, nil
	}
	c, e = u.repo.FindByID(ctx, id)
	if e != nil {
		return nil, e
	}
	if c == nil {
		return nil, ErrNotFound
	}
	return nil, ErrConflict
}
