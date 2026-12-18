package usecase

import (
	"context"
	"errors"

	"github.com/charmingruby/dune/services/notification/internal/notification/model"
)

type CreateNotificationInput struct {
	TicketID   string
	CustomerID string
	Code       string
	Message    string
}

func (u *Usecase) Create(ctx context.Context, in CreateNotificationInput) (*model.Notification, bool, error) {
	old, err := u.repo.Find(ctx, in.TicketID)
	if err != nil {
		return nil, false, internalError("find existing notification", err)
	}
	if old != nil {
		return old, false, err
	}
	c, err := u.customers.Read(ctx, in.CustomerID)
	if err != nil {
		return nil, false, mapCustomerError(err)
	}
	n := model.Notification{
		TicketID:   in.TicketID,
		CustomerID: in.CustomerID,
		Name:       c.Name,
		Email:      c.Email,
		Code:       in.Code,
		Message:    in.Message,
	}
	saved, err := u.repo.Insert(ctx, n)
	if err != nil {
		return nil, false, internalError("insert notification", err)
	}
	if saved != nil {
		return saved, true, nil
	}
	saved, err = u.repo.Find(ctx, n.TicketID)
	if err != nil {
		return nil, false, internalError("find notification after insert conflict", err)
	}
	if saved == nil {
		return nil, false, internalError(
			"find notification after insert conflict",
			errors.New("notification not found after insert conflict"),
		)
	}
	return saved, false, nil
}
